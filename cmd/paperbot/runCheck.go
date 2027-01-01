package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/GrayMan124/paper-agent/internal/checker"
	semanticscholar "github.com/GrayMan124/paper-agent/internal/checker/semanticScholar"
	"github.com/GrayMan124/paper-agent/internal/contract"
	"github.com/GrayMan124/paper-agent/internal/sources/openalex"
)

func runCheck(ctx context.Context, args []string, semSearch *semanticscholar.SemanticScholarConfig) error {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	log.Printf("%v", args)
	query := fs.String("q", "", "Search Query")
	limit := fs.Int("limit", 5, "Max results")
	fixture := fs.String("fixture", "", "Path to local fixture JSON")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *fixture != "" {
		//NOTE: Temporary solution, data is skipped for now it doesn't support fixtures
		_, err := os.ReadFile(*fixture)
		if err != nil {
			return err
		}
	}

	if *query == "" {
		return fmt.Errorf("Missing required flag -q (Query)")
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
	log.Printf("Number of candidates retrieved: %v", len(cands))
	for i, cand := range cands {
		log.Printf("Candidate: %v\nTitle:%s\nAuthors:%s\nYear:%v\nDOI:%s\n\n", i, cand.Title, cand.AuthorsRaw[0], *cand.Year, *cand.Doi)
	}
	//NOTE: I think it would be good if the LLM agent responsible for seraching could check the results here before passing them into contract checking

	results, err := checker.CheckScholarResults(cands, semSearch, *query, ctx)

	if err != nil {
		return err
	}

	for _, res := range results {
		log.Printf("ResultID: %v\nStatus:%s\nReason:%s\nTitle:%s\n\n", res.ResultID, res.Status, res.Reason, res.Canonical.Title)
	}
	return nil
}
