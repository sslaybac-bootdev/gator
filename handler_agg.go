package main

import (
	"context"
	"fmt"
)

func handlerFetchFeed(s *state, cmd command) error {
	defaultUrl := "https://www.wagslane.dev/index.xml"

	feed, err := fetchFeed(context.Background(), defaultUrl)
	if err != nil {
		return err
	}

	fmt.Printf("%v\n", feed)
	return nil
}
