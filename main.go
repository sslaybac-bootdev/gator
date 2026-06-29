package main

import (
	"fmt"
	"gator/internal/config"
	"log"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatal("Error reading initial configuration.")
	}

	err = cfg.SetUser("mike")
	if err != nil {
		log.Fatal("Error configuring username")
	}

	cfg, err = config.Read()
	if err != nil {
		log.Fatal("Error reading updated configuration.")
	}

	fmt.Printf("%v\n", cfg)
}
