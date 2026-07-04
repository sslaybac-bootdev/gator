# gator

A CLI tool for aggregating RSS feeds.

## Prerequisites

Before running this program, make sure you have installed:

- [Go](https://go.dev/doc/install)
- [PostgreSQL](https://www.postgresql.org/download/)
### Optional
- Goose (`go install github.com/pressly/goose/v3/cmd/goose@latest`)

## Preparation
The database needs to be prepared using the migration files, located in
`sql/schema` This can be done manually, or, if Goose is installed, run
```bash
goose -dir ./sql/schema/ postgres "postgres://USERNAME:PASSWORD@localhost:5432/gator" up
```

## Installation

Install the `gator` CLI with:

```bash
go install github.com/your-username/gator@latest
```

## Configuration

Create a config file at `~/.gatorconfig.json`
The contents should be:
```json
{
  "db_url": "postgres://USERNAME:PASSWORD@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```
Substitute the USERNAME and PASSWORD using values from your own database configuration

## Usage

Some basic commands
gator register <name>: Create a new user (automatically logs in)
gator login <name>: Log in an existing user
gator addfeed <name> <url>: Add a new feed to the database for future tracking
	(current logged in user automatically follows)
gator follow <url>: Currently logged-in user starts following a previously added feed
gator unfollow <url>: Currently logged-in user stops following a feed
gator agg <interval>: Watch the feeds and record new posts to the database.
	(queries the feed immediately on start, and once every interval until program termination. ctrl-c terminates)
gator browse [limit]: views latest posts on feeds followed by current logged-in user.
	(limit is optional integer value. Default is 2)