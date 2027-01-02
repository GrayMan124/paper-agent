package main

import (
	"flag"
	"log"

	"github.com/GrayMan124/paper-agent/internal/contract"
	"github.com/GrayMan124/paper-agent/internal/sources/openalex"
)

func runAlex(args []string) ([]contract.Candidate, error) {
	log.Printf("Running Search with: %v", args)
	fs := flag.NewFlagSet("search_alex", flag.ContinueOnError)

	query := fs.String("q", "", "Search Query")
	limit := fs.Int("limit", 5, "Max results")
	fs.Parse(args)

	if *query == "" {
		log.Fatalf("The query is empty!")
	}
	alexResp, err := openalex.OpenAlexSearch(*query, *limit)
	if err != nil {
		return nil, err
	}
	cands, err := contract.TranslateAlexResults(alexResp)
	if err != nil {
		return nil, err
	}

	return cands, nil
}
