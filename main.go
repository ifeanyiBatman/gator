package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"

	"html"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/ifeanyibatman/gator/internal/config"
	"github.com/ifeanyibatman/gator/internal/database"
	_ "github.com/lib/pq"
)

// Type Definitions
type state struct {
	db  *database.Queries
	cfg *config.Config
}
type command struct {
	Name      string
	Arguments []string
}

// Global Variables

type commands struct {
	commands_map map[string]func(*state, command) error
}

// commands Methods
func (c *commands) run(s *state, cmd command) error {
	handler, ok := c.commands_map[cmd.Name]
	if ok {
		err := handler(s, cmd)
		if err != nil {
			return err
		}
		return nil
	}
	return errors.New("no commands found")
}
func (c *commands) register(name string, f func(*state, command) error) {
	c.commands_map[name] = f
}

// Middlewares
func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		current_user := s.cfg.Current_user_name
		user, err := s.db.GetUser(context.Background(), current_user)
		if err != nil {
			return err
		}
		return handler(s, cmd, user)
	}
}

// Helper Functions
func parseTime(s string) (time.Time, error) {
	layout := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC3339,
		time.RFC822,
		time.RFC822Z,
	}
	for _, l := range layout {
		t, err := time.Parse(l, s)
		if err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("could not parse date: %s", s)
}

func scrapeFeeds(s *state) error {
	next_feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	args := database.MarkFeedFetchedParams{
		LastFetchedAt: sql.NullTime{Time: time.Now(), Valid: true},
		UpdatedAt:     time.Now(),
		ID:            next_feed.ID,
	}
	err = s.db.MarkFeedFetched(context.Background(), args)
	if err != nil {
		return err
	}
	feed, err := fetchFeed(context.Background(), next_feed.Url)
	if err != nil {
		return err
	}
	for _, item := range feed.Channel.Items {
		pubDate, err := parseTime(item.PubDate)
		if err != nil {
			fmt.Printf("Could not parse date %v: %v\n", item.PubDate, err)
		}
		s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       sql.NullString{String: item.Title, Valid: true},
			Url:         sql.NullString{String: item.Link, Valid: true},
			Description: sql.NullString{String: item.Description, Valid: true},
			PublishedAt: sql.NullTime{Time: pubDate, Valid: err == nil},
			FeedID:      next_feed.ID,
		})
		fmt.Println(item.Title)
	}
	return nil

}

// Handler Functions
func handlerLogin(s *state, cmd command) error {
	if len(cmd.Arguments) == 0 {
		return errors.New("no username provided")
	}
	_, err := s.db.GetUser(context.Background(), cmd.Arguments[0])
	if err != nil {
		return err
	}
	s.cfg.SetUser(cmd.Arguments[0])
	fmt.Printf("User `%s` logged in successfully", cmd.Arguments[0])
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Arguments) == 0 {
		return errors.New("no username provided")
	}
	_, err := s.db.GetUser(context.Background(), cmd.Arguments[0])
	if err == nil {
		return errors.New("user already exists")

	}

	args := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Arguments[0],
	}

	user, err := s.db.CreateUser(context.Background(), args)
	if err != nil {
		return fmt.Errorf("couldn't create user: %w", err)
	}

	s.cfg.SetUser(user.Name)
	fmt.Printf("User `%s` registered successfully\n", user.Name)
	fmt.Printf("%#v\n", user)
	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		fmt.Println("Failed to reset database")
		return err
	}
	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for _, user := range users {
		if user.Name == s.cfg.Current_user_name {
			fmt.Printf("%s (current)\n", user.Name)
		} else {
			fmt.Printf("%s\n", user.Name)
		}

	}
	return nil
}

func handlerAggregator(s *state, cmd command) error {

	if len(cmd.Arguments) != 1 {
		fmt.Println("Enter a time frequency for in-betweeen requests eg. 1h, 1m , 1h0m10s...")
		return errors.New("Wrong time input for aggregator")
	}
	timeBetweenRequests, err := time.ParseDuration(cmd.Arguments[0])
	if err != nil {
		return err
	}
	ticker := time.NewTicker(timeBetweenRequests)
	fmt.Printf("Collecting feeds every %s\n", timeBetweenRequests)

	for ; ; <-ticker.C {
		err := scrapeFeeds(s)
		if err != nil {
			fmt.Println(err)
		}
	}

}

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.Arguments) < 2 {
		return errors.New("Enter a name and url to add to your feed")
	}
	current_user := s.cfg.Current_user_name
	user, err := s.db.GetUser(context.Background(), current_user)
	if err != nil {
		fmt.Println("error getting user from DB")
		return err
	}

	args := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Arguments[0],
		Url:       cmd.Arguments[1],
		UserID:    user.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), args)
	if err != nil {
		return err
	}

	feed_follow_args := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}
	_, err = s.db.CreateFeedFollow(context.Background(), feed_follow_args)
	if err != nil {
		fmt.Println("error creating feed follow")
		return err
	}
	fmt.Printf("%v FEED ADDED and FOLLOWED", feed)

	return nil

}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		user, err := s.db.GetUserByID(context.Background(), feed.UserID)
		if err != nil {
			return err
		}
		fmt.Printf("Name: %s, URL: %s, Feed added by %s\n", feed.Name, feed.Url, user.Name)
	}

	return nil
}

func handlerFollow(s *state, cmd command) error {
	if len(cmd.Arguments) < 1 {
		return errors.New("Enter a url for the feed you want to follow")
	}
	current_user := s.cfg.Current_user_name
	feed, err := s.db.GetFeedByURL(context.Background(), cmd.Arguments[0])
	if err != nil {
		return err
	}
	user, err := s.db.GetUser(context.Background(), current_user)
	if err != nil {
		return err
	}

	args := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}
	insertedFeed, err := s.db.CreateFeedFollow(context.Background(), args)
	if err != nil {
		return err
	}
	fmt.Printf("You (%s) started following 'The %s feed'\n", insertedFeed.UserName, insertedFeed.FeedName)

	return nil
}

func handlerFollowing(s *state, cmd command) error {
	current_user := s.cfg.Current_user_name
	user, err := s.db.GetUser(context.Background(), current_user)
	if err != nil {
		return err
	}
	user_id := user.ID
	following, err := s.db.GetFeedFollowsForUser(context.Background(), user_id)
	if err != nil {
		return err
	}
	fmt.Printf("User %s's follow list: \n", user.Name)
	for _, feed := range following {
		fmt.Println(feed.FeedName)
	}

	return nil

}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	feed_url := cmd.Arguments[0]
	feed, err := s.db.GetFeedByURL(context.Background(), feed_url)
	if err != nil {
		return err
	}
	args := database.DeleteFeedFollowParams{
		FeedID: feed.ID,
		UserID: user.ID,
	}
	err = s.db.DeleteFeedFollow(context.Background(), args)
	if err != nil {
		return err
	}
	fmt.Printf("You unfollowed %s", feed.Name)
	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.Arguments) >= 1 {

		parsed_limit, err := strconv.Atoi(cmd.Arguments[0])
		if err != nil {
			return err
		}
		limit = parsed_limit
	}
	verbose := false
	if len(cmd.Arguments) >= 2 {
		if cmd.Arguments[1] == "--verbose" {
	verbose = true }
	}
	args := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	}

	posts, err := s.db.GetPostsForUser(context.Background(), args)
	if err != nil {
		return err
	}

	fmt.Printf("Found %d posts for user %s:\n", len(posts), user.Name)
	for _, post := range posts {
		fmt.Printf("Title: %s\n", post.Title.String)
		if verbose {
			fmt.Printf("Description: %s\n", post.Description.String)
		}
		fmt.Printf("URL: %s\n", post.Url.String)
		fmt.Printf("Published: %v\n", post.PublishedAt.Time)
		fmt.Println("---")
	}

	return nil
}

// RSS feed type definition
type RSSFeed struct {
	Channel struct {
		Title       string `xml:"title"`
		Link        string `xml:"link"`
		Description string `xml:"description"`
		Items       []Item `xml:"item"`
	} `xml:"channel"`
}

type Item struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

// Fetch feed
func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gator")
	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var v RSSFeed
	err = xml.Unmarshal(data, &v)
	if err != nil {
		return nil, err
	}
	v.Channel.Title = html.UnescapeString(v.Channel.Title)
	v.Channel.Description = html.UnescapeString(v.Channel.Description)
	for _, item := range v.Channel.Items {
		item.Title = html.UnescapeString(item.Title)
		item.Description = html.UnescapeString(item.Description)
	}

	defer res.Body.Close()

	return &v, nil
}

// Main function
func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Println(err)
	}
	dbURL := cfg.DB_URL
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Printf("Error opening database: %v\n", err)
		os.Exit(1)
	}
	dbQueries := database.New(db)

	programState := state{
		db:  dbQueries,
		cfg: &cfg,
	}
	cmds := commands{
		commands_map: make(map[string]func(*state, command) error),
	}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAggregator)
	cmds.register("addfeed", handlerAddFeed)
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", handlerFollow)
	cmds.register("following", handlerFollowing)
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	user_input := os.Args
	if len(user_input) < 2 {
		fmt.Println(" Enter a command")
		os.Exit(1)
	}
	command_name := user_input[1]
	command_args := user_input[2:]
	err = cmds.run(&programState, command{
		Name:      command_name,
		Arguments: command_args,
	})
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
