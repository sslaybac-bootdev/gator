package main

import (
	"gator/internal/config"
	"log"
	"os"
)

type state struct {
	cfg *config.Config
}

func main() {
	st := state{}
	c, err := config.Read()
	if err != nil {
		log.Fatal("Error reading initial configuration.")
	}
	st.cfg = &c

	cmds := commands{
		handlers: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)

	args := os.Args
	if len(args) < 2 {
		log.Fatal("No command specified")
	}
	action := command{
		name: args[1],
		args: args[2:],
	}
	err = cmds.run(&st, action)
	if err != nil {
		log.Fatalf("Error running command: %v", err)
	}
}
