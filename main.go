package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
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

// Helper Functions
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

	user_input := os.Args
	if len(user_input) < 2 {
		fmt.Println(" Enter a command")
		os.Exit(1)
	}
	command_name := user_input[1]
	command_args := user_input[2:]
	err =cmds.run(&programState, command{
		Name:      command_name,
		Arguments: command_args,
	})
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
