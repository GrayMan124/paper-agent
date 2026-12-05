package main

import (
	"context"
	"log"
)

func runReview(ctx context.Context, args []string) error {
	log.Printf("Running Review with: %v", args)
	// err := reviewer.GetLLMResponse(ctx, "", "")
	var err error
	err = nil
	if err != nil {
		return err
	}
	return nil

}
