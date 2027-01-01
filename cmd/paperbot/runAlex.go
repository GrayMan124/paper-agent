package main

import (
	"context"
	"flag"
	"log"

	"github.com/GrayMan124/paper-agent/internal/contract"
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
	log.Printf("alexResponse: \n%v", alexResp)
	if err != nil {
		return err
	}
	cands, err := contract.TranslateAlexResults(alexResp)
	if err != nil {
		return err
	}
	for idx, cand := range cands {
		log.Printf("Result %v: %s\n", idx, cand.Title)
		for author_id, author := range cand.AuthorsRaw {
			log.Printf("Author %v: %s\n", author_id, author)
		}
		log.Printf("Year: %v\n", *cand.Year)
		log.Printf("DOI: %s\n", *cand.Doi)
	}

	return nil
}
