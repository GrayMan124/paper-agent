package main

import (
	"context"
	"flag"
	"fmt"

	"github.com/GrayMan124/paper-agent/internal/checker"
	semanticscholar "github.com/GrayMan124/paper-agent/internal/checker/semanticScholar"
	"github.com/GrayMan124/paper-agent/internal/contract"
)

func runCheck(ctx context.Context, args []string, candidates []contract.Candidate, semSearch *semanticscholar.SemanticScholarConfig) ([]contract.Result, error) {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	query := fs.String("oq", "", "Original user Prompt")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	if *query == "" {
		return nil, fmt.Errorf("Missing required flag -op (Original Prompt)")
	}

	results, err := checker.CheckScholarResults(candidates, semSearch, *query, ctx)

	if err != nil {
		return nil, err
	}

	return results, nil
}
