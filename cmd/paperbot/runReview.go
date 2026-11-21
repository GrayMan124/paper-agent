package main

import (
	"context"
	"log"

	"github.com/GrayMan124/paper-agent/internal/checker/reviewer"
)

func runReview(ctx context.Context, args []string) error {
	log.Printf("Running Review with: %v", args)
	err := reviewer.GetLLMResponse(ctx)
	if err != nil {
		return err
	}
	return nil

}
