
<h1 align="center">🐊 Gator</h1>

<p align="center">
  <strong>An RSS feed aggregator for your terminal</strong>
</p>

<p align="center">
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go&logoColor=white" alt="Go Version"></a>
  <a href="https://www.postgresql.org/"><img src="https://img.shields.io/badge/PostgreSQL-15+-4169E1?style=flat&logo=postgresql&logoColor=white" alt="PostgreSQL"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-green.svg" alt="License"></a>
</p>

<p align="center">
  <a href="#-quick-start">Quick Start</a> •
  <a href="#-features">Features</a> •
  <a href="#-commands">Commands</a> •
  <a href="#-configuration">Configuration</a>
</p>

---

## 🎬 Demo

<!-- Add a demo GIF here -->
```
$ gator register alice
User `alice` registered successfully

$ gator addfeed "Go Blog" "https://go.dev/blog/feed.atom"
FEED ADDED and FOLLOWED

$ gator browse 3
Found 3 posts for user alice:
Title: Go 1.22 Released
URL: https://go.dev/blog/go1.22
Published: 2024-02-06
---
```

---

## ⚡ Quick Start

> **Prerequisites:** [Go 1.21+](https://go.dev/doc/install) and [PostgreSQL](https://www.postgresql.org/download/)

### 1️⃣ Set up the database

```bash
# Create database
sudo -u postgres createdb gator

# Install Goose & run migrations
go install github.com/pressly/goose/v3/cmd/goose@latest
git clone https://github.com/ifeanyibatman/Gator.git && cd Gator
goose -dir sql/schema postgres "postgres://postgres:postgres@localhost:5432/gator" up
```

### 2️⃣ Create config file

```bash
cat > ~/.gatorconfig.json << 'EOF'
{
  "db_url": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable"
}
EOF
```

> ⚠️ **Edit the connection string** if your PostgreSQL username/password differs from `postgres:postgres`

### 3️⃣ Install & run

```bash
go install github.com/ifeanyibatman/gator@latest
gator register yourname
gator addfeed "Hacker News" "https://hnrss.org/frontpage"
gator agg 5m &    # Start aggregating in background
gator browse 10   # View posts
```

---

## ✨ Features

| Feature | Description |
|---------|-------------|
| 📡 **Multi-Feed Tracking** | Follow unlimited RSS/Atom feeds |
| 🔄 **Background Aggregation** | Auto-fetch posts at configurable intervals |
| 👥 **Multi-User** | Shared installation with per-user follows |
| 🔍 **Browse** | View latest posts with optional verbose mode |
| ⚡ **Lightweight** | Single binary, minimal dependencies |

---

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                         CLI (main.go)                       │
├─────────────────────────────────────────────────────────────┤
│  Commands: register │ login │ addfeed │ follow │ browse    │
└────────────────────────────┬────────────────────────────────┘
                             │
              ┌──────────────┴──────────────┐
              │                             │
              ▼                             ▼
    ┌─────────────────┐          ┌─────────────────┐
    │   Config File   │          │   PostgreSQL    │
    │ ~/.gatorconfig  │          │   (gator db)    │
    └─────────────────┘          └─────────────────┘
                                         │
                    ┌────────────────────┼────────────────────┐
                    │                    │                    │
                    ▼                    ▼                    ▼
              ┌──────────┐        ┌──────────┐        ┌──────────┐
              │  users   │◄──────►│  feeds   │◄──────►│  posts   │
              └──────────┘        └──────────┘        └──────────┘
                    │                    │
                    └────────┬───────────┘
                             ▼
                    ┌─────────────────┐
                    │  feed_follows   │
                    └─────────────────┘
```

---

## 📖 Commands

### User Management

| Command | Usage | Description |
|---------|-------|-------------|
| `register` | `gator register <name>` | Create new user & log in |
| `login` | `gator login <name>` | Switch to existing user |
| `users` | `gator users` | List all users (★ = current) |

### Feed Management

| Command | Usage | Description |
|---------|-------|-------------|
| `addfeed` | `gator addfeed "<name>" "<url>"` | Add & auto-follow feed |
| `feeds` | `gator feeds` | List all available feeds |
| `follow` | `gator follow "<url>"` | Follow existing feed |
| `following` | `gator following` | List your followed feeds |
| `unfollow` | `gator unfollow "<url>"` | Stop following feed |

### Reading & Aggregating

| Command | Usage | Description |
|---------|-------|-------------|
| `agg` | `gator agg <interval>` | Fetch feeds continuously (e.g., `30s`, `5m`, `1h`) |
| `browse` | `gator browse [limit] [--verbose]` | View latest posts (default: 2) |

### Admin

| Command | Usage | Description |
|---------|-------|-------------|
| `reset` | `gator reset` | ⚠️ Delete all users & data |

---

## ⚙️ Configuration

Config file: `~/.gatorconfig.json`

```json
{
  "db_url": "postgres://user:pass@localhost:5432/gator?sslmode=disable",
  "current_user_name": "alice"
}
```

### Connection String Format

```
postgres://USERNAME:PASSWORD@HOST:PORT/DATABASE?sslmode=disable
         └────┬────┘└───┬───┘ └─┬─┘└─┬─┘└───┬───┘
              │         │       │    │      └── Your database name
              │         │       │    └── Default: 5432
              │         │       └── Default: localhost
              │         └── Your PostgreSQL password
              └── Your PostgreSQL username
```

**Common connection strings:**

```bash
# Default postgres user (no password)
postgres://postgres:@localhost:5432/gator?sslmode=disable

# With password
postgres://postgres:mypassword@localhost:5432/gator?sslmode=disable

# Custom user
postgres://gatoruser:secretpass@localhost:5432/gator?sslmode=disable
```

---

## 🔧 Troubleshooting

<details>
<summary><strong>❌ "connection refused" error</strong></summary>

PostgreSQL isn't running. Start it:
```bash
sudo systemctl start postgresql
```
</details>

<details>
<summary><strong>❌ "password authentication failed"</strong></summary>

Wrong credentials in your connection string. Verify your PostgreSQL password:
```bash
sudo -u postgres psql -c "ALTER USER postgres PASSWORD 'newpassword';"
```
Then update `~/.gatorconfig.json`.
</details>

<details>
<summary><strong>❌ "relation does not exist"</strong></summary>

Migrations haven't run. Run them:
```bash
goose -dir sql/schema postgres "YOUR_CONNECTION_STRING" up
```
</details>

<details>
<summary><strong>❌ "no such file: .gatorconfig.json"</strong></summary>

Create the config file:
```bash
echo '{"db_url": "postgres://postgres:@localhost:5432/gator?sslmode=disable"}' > ~/.gatorconfig.json
```
</details>

---

## 🛠️ Development

```bash
# Clone
git clone https://github.com/ifeanyibatman/Gator.git
cd Gator

# Install dependencies
go mod download

# Run locally
go run . register testuser

# Build
go build -o gator .
```

### Tech Stack

- **Language:** Go
- **Database:** PostgreSQL
- **SQL Generator:** [SQLC](https://sqlc.dev/)
- **Migrations:** [Goose](https://github.com/pressly/goose)

---

## 📄 License

MIT © [ifeanyiBatman](https://github.com/ifeanyiBatman)

---

<p align="center">
  <sub>Built with ❤️ and Go</sub>
</p>
