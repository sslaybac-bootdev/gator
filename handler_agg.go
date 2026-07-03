package main

import (
	"context"
	"database/sql"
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

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 2 {
		return errors.New("addfeed: must provide '<name> <url>'")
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

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	timestamp := time.Now()
	ts_null := sql.NullTime{
		Time:  timestamp,
		Valid: true,
	}

	params := database.MarkFeedFetchedParams{
		UpdatedAt:     timestamp,
		LastFetchedAt: ts_null,
		ID:            feed.ID,
	}

	err = s.db.MarkFeedFetched(context.Background(), params)
	if err != nil {
		return err
	}

	feed_data, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return err
	}

	for _, item := range feed_data.Channel.Item {
		fmt.Printf("%s\n", item.Title)
	}

	return nil
}
func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return errors.New("follow: must provide feed refresh rate (eg 1m)")
	}
	timeBetweenReqs := cmd.args[0]
	refreshRate, err := time.ParseDuration(timeBetweenReqs)
	if err != nil {
		return err
	}

	ticker := time.NewTicker(refreshRate)
	for ; ; <-ticker.C {
		err = scrapeFeeds(s)
		if err != nil {
			return err
		}
	}
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return errors.New("follow: must provide url")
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

func handlerUnfollow(s *state, cmd command, user database.User) error {
	feed, err := s.db.GetFeedByUrl(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}
	params := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	s.db.DeleteFeedFollow(context.Background(), params)
	return nil
}

func handlerFollowList(s *state, cmd command, user database.User) error {
	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}
	for _, f := range feeds {
		fmt.Printf("%s\n", f.FeedName)
	}
	return nil

}
