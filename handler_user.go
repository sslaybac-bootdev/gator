package main

import (
	"context"
	"errors"
	"fmt"
	"gator/internal/database"
	"time"

	"github.com/google/uuid"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("Login: no username provided")
	}

	_, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	err = s.cfg.SetUser(cmd.args[0])
	if err != nil {
		return err
	}
	fmt.Printf("User %s logged in\n", cmd.args[0])
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("Register: no username provided")
	}

	id := uuid.New()
	timestamp := time.Now()
	name := cmd.args[0]

	userParams := database.CreateUserParams{
		ID:        id,
		CreatedAt: timestamp,
		UpdatedAt: timestamp,
		Name:      name,
	}
	user, err := s.db.CreateUser(context.Background(), userParams)
	if err != nil {
		return err
	}

	s.cfg.SetUser(name)
	fmt.Printf("Sucesfully registered user %s\n", name)
	fmt.Printf("%v\n", user)

	return nil
}

func handlerGetUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for _, u := range users {
		status := ""
		if u.Name == s.cfg.CurrentUserName {
			status = " (current)"
		}
		fmt.Printf("* %s%s\n", u.Name, status)
	}

	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.Reset(context.Background())
	if err != nil {
		return err
	}

	return nil
}
