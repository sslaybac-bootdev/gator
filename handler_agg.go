package main

import (
	"context"
	"errors"
	"fmt"
	"gator/internal/database"
	"time"

	"github.com/google/uuid"
)

func handlerListFeed(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	for _, f := range feeds {
		fmt.Printf("Feed: %+v\n", f)
	}
	return nil
}

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.args) != 2 {
		return errors.New("addfeed: must provide '<name> <url>'")
	}

	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	id := uuid.New()
	timestamp := time.Now()
	name := cmd.args[0]
	url := cmd.args[1]

	params := database.CreateFeedParams{
		ID:        id,
		CreatedAt: timestamp,
		UpdatedAt: timestamp,
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), params)
	if err != nil {
		return err
	}

	id = uuid.New()
	follow_params := database.CreateFeedFollowParams{
		ID:        id,
		CreatedAt: timestamp,
		UpdatedAt: timestamp,
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	s.db.CreateFeedFollow(context.Background(), follow_params)

	fmt.Printf("Created new feed:\n\t%v\n", feed)

	return nil
}

func handlerFetchFeed(s *state, cmd command) error {
	defaultUrl := "https://www.wagslane.dev/index.xml"

	feed, err := fetchFeed(context.Background(), defaultUrl)
	if err != nil {
		return err
	}

	fmt.Printf("%v\n", feed)
	return nil
}

func handlerFollow(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return errors.New("follow: must provide url")
	}

	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	feed, err := s.db.GetFeedByUrl(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	id := uuid.New()
	timestamp := time.Now()

	params := database.CreateFeedFollowParams{
		ID:        id,
		CreatedAt: timestamp,
		UpdatedAt: timestamp,
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	resp, err := s.db.CreateFeedFollow(context.Background(), params)
	if err != nil {
		return err
	}

	fmt.Printf("User %s now following %s\n", resp.UserName, resp.FeedName)
	return nil
}

func handlerFollowList(s *state, cmd command) error {
	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}
	for _, f := range feeds {
		fmt.Printf("%s\n", f.FeedName)
	}
	return nil

}
