package main

import (
	"database/sql"
	"gator/internal/config"
	"gator/internal/database"
	"log"
	"os"

	_ "github.com/lib/pq"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

func main() {
	//Create new state manager
	st := state{}

	//Load configuration
	c, err := config.Read()
	if err != nil {
		log.Fatal("Error reading initial configuration.")
	}
	st.cfg = &c

	//build a database shim
	dbURL := st.cfg.DBURL
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Error opening database.")
	}
	dbQueries := database.New(db)
	st.db = dbQueries

	// Populate the commands list
	cmds := commands{
		handlers: make(map[string]func(*state, command) error),
	}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerGetUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("feeds", handlerListFeed)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowList))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	//Collect CLI arguments
	args := os.Args
	if len(args) < 2 {
		log.Fatal("No command specified")
	}

	//Run a command
	action := command{
		name: args[1],
		args: args[2:],
	}

	err = cmds.run(&st, action)
	if err != nil {
		log.Fatalf("Error running command: %v", err)
	}
}
