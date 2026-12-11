package main

import (
	"context"
	"flag"
	"log"

	"github.com/GrayMan124/paper-agent/internal/sources/openalex"
)

func runAlex(ctx context.Context, args []string) error {
	log.Printf("Running Search with: %v", args)
	fs := flag.NewFlagSet("search_alex", flag.ContinueOnError)

	query := fs.String("q", "", "Search Query")
	limit := fs.Int("limit", 5, "Max results")
	fs.Parse(args)

	log.Printf("Searching query: %s\nLimit:%v", *query, *limit)
	if *query == "" {
		log.Fatalf("The query is empty!")
	}
	alexResp, err := openalex.OpenAlexSearch(*query, *limit)
	if err != nil {
		return err
	}
	log.Printf("Retrieved Response from alex:\n\n%v", alexResp)
	return nil
}
