package reviewer

import (
	"context"
	"fmt"
	"log"
	"os"

	"google.golang.org/genai"
)

const MODEL = "gemini-3.5-flash-lite"

func GetLLMResponse(ctx context.Context) error {
	APIKEY := os.Getenv("GOOGLE_API_KEY")
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  APIKEY,
		Backend: genai.BackendGeminiAPI,
	})
	log.Println("Initialized client")
	if err != nil {
		return err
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
	}

	resp, err := client.Models.GenerateContent(ctx, MODEL, genai.Text("just testing, return an integer between 1 and 10, provide a reason for choosing it."),
		config,
	)
	log.Println("Got response")
	if err != nil {
		return err
	}
	fmt.Println(resp.Text())
	return nil
}
