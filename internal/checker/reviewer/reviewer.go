package reviewer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/GrayMan124/paper-agent/internal/contract"
	"google.golang.org/genai"
)

type GeminiResponse struct {
	RelevanceScore int    `json:"relevance_score"`
	Reason         string `json:"reason"`
}

const MODEL = "gemini-3.5-flash-lite"

func getLLMResponse(ctx context.Context, initialPrompt, abstract string) (GeminiResponse, error) {
	fmt.Printf("Got prompt: %s and abstact:\n%s", initialPrompt, abstract)
	APIKEY := os.Getenv("GOOGLE_API_KEY")
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  APIKEY,
		Backend: genai.BackendGeminiAPI,
	})
	log.Println("Initialized client")
	if err != nil {
		return GeminiResponse{}, err
	}

	config := &genai.GenerateContentConfig{
		ResponseMIMEType: "application/json",
		ResponseSchema: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"relevance_score": {Type: genai.TypeInteger},
				"reason":          {Type: genai.TypeString},
			},
			Required: []string{"relevance_score", "reason"},
		},
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{
				{Text: "You are a relevance reviewer for scientific papers search. You will be presented with the initial prompt and a paper abstract. Return a relevance score between 1-10 and a reason behind the score. Please be strict in your judgment"},
			},
		},
	}

	resp, err := client.Models.GenerateContent(ctx, MODEL, genai.Text(fmt.Sprintf("Initial prompt: %s\nPaper Abstract:%s", initialPrompt, abstract)),
		config,
	)
	if err != nil {
		return GeminiResponse{}, err
	}

	var geminiResponse GeminiResponse
	if err := json.Unmarshal([]byte(resp.Text()), &geminiResponse); err != nil {
		return GeminiResponse{}, err
	}
	fmt.Printf("Returned:\nRelevance Score: %v\nReason: %s", geminiResponse.RelevanceScore, geminiResponse.Reason)
	return geminiResponse, nil
}

func GetRelevance(ctx context.Context, intialPromopt string, checkResult *contract.Result) error {
	llmRel, err := getLLMResponse(ctx, intialPromopt, *checkResult.Canonical.Abstract)
	if err != nil {
		return err
	}
	checkResult.Relevance = llmRel.RelevanceScore
	checkResult.RelevanceReason = llmRel.Reason
	return nil
}
