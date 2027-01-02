package main

import (
	"context"
	"log"

	"github.com/GrayMan124/paper-agent/internal/checker"
	"github.com/GrayMan124/paper-agent/internal/contract"
	"github.com/GrayMan124/paper-agent/internal/sources/openalex"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type InputSearch struct {
	SearchQuery string `json:"query" jsonschema:"Query used for searching papers"`
	Limit       int    `json:"limit" jsonschema:"Limit how many papers returned for a query"`
}

type InputSearchReview struct {
	UserPrompt  string `json:"user_prompt" jsonschema:"Pass the original User prompt"`
	SearchQuery string `json:"query" jsonschema:"Query used for searching papers"`
	Limit       int    `json:"limit" jsonschema:"Limit how many papers returned for a query"`
}

type Output struct {
	Candidates []contract.Candidate `json:"candidate_results" jsonschema:"Results of searching via OpenAlex"`
}

type OutputReview struct {
	Results []contract.Result `json:"review_results" jsonschema:"Results of search and relevance check"`
}

func SearchOpenAlex(ctx context.Context, req *mcp.CallToolRequest, input InputSearch) (*mcp.CallToolResult, Output, error) {
	if input.SearchQuery == "" {
		log.Fatalf("The query is empty!")
	}
	alexResp, err := openalex.OpenAlexSearch(input.SearchQuery, input.Limit)
	if err != nil {
		return nil, Output{}, err
	}
	cands, err := contract.TranslateAlexResults(alexResp)
	if err != nil {
		return nil, Output{}, err
	}

	return nil, Output{Candidates: cands}, nil
}

func SearchReview(ctx context.Context, req *mcp.CallToolRequest, input InputSearchReview) (*mcp.CallToolResult, OutputReview, error) {
	if input.SearchQuery == "" {
		log.Fatalf("The query is empty!")
	}
	alexResp, err := openalex.OpenAlexSearch(input.SearchQuery, input.Limit)
	if err != nil {
		return nil, OutputReview{}, err
	}
	cands, err := contract.TranslateAlexResults(alexResp)
	if err != nil {
		return nil, OutputReview{}, err
	}

	results, err := checker.CheckScholarResults(cands, semSearch, input.SearchQuery, ctx)

	if err != nil {
		return nil, OutputReview{}, err
	}

	return nil, OutputReview{Results: results}, nil
}

func runMCPServer() {
	ctx := context.Background()

	server := mcp.NewServer(&mcp.Implementation{Name: "paper-agent", Version: "v0.0.1"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "Search", Description: "Search for academic papers using OpenAlex"}, SearchOpenAlex)

	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}

}
