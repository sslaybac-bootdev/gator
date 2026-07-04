package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"gator/internal/database"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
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

func parseDate(dateStr string) (time.Time, error) {
	formats := []string{
		time.RFC1123Z,
		time.RFC1123,
		// add more if you encounter them
	}
	for _, format := range formats {
		t, err := time.Parse(format, dateStr)
		if err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("could not parse date: %s", dateStr)
}

func storePost(s *state, post RSSItem, f database.Feed) error {

	id := uuid.New()
	timestamp := time.Now()
	title := post.Title
	url := post.Link
	desc := post.Description

	pub_time := sql.NullTime{}
	pub, err := parseDate(post.PubDate)
	if err == nil {
		pub_time = sql.NullTime{
			Time:  pub,
			Valid: true,
		}
	}

	params := database.CreatePostParams{
		ID:          id,
		CreatedAt:   timestamp,
		UpdatedAt:   timestamp,
		Title:       sql.NullString{String: title, Valid: true},
		Url:         url,
		Description: sql.NullString{String: desc, Valid: true},
		PublishedAt: pub_time,
		FeedID:      f.ID,
	}

	s.db.CreatePost(context.Background(), params)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			// duplicate URL, ignore it
		} else {
			return err
		}
	}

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
		err = storePost(s, item, feed)
		if err != nil {
			return err
		}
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

func handlerBrowse(s *state, cmd command, user database.User) error {
	var err error
	limit := 2
	if len(cmd.args) == 1 {
		limit, err = strconv.Atoi(cmd.args[0])
		if err != nil {
			return err
		}
	}

	params := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	}

	posts, err := s.db.GetPostsForUser(context.Background(), params)
	if err != nil {
		return err
	}

	for _, p := range posts {
		fmt.Printf("%+v\n", p)
	}
	return nil
}
