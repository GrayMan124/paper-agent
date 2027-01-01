package openalex

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
)

const OPENALEXURL = "https://api.openalex.org/works"

func OpenAlexSearch(query string, limit int) (AlexResponse, error) {

	alex_key := os.Getenv("OPENALEX_API_KEY")
	params := url.Values{}
	params.Add("search.title", query)
	params.Add("per_page", fmt.Sprintf("%v", limit))
	params.Add("api_key", alex_key)
	queryUrl := fmt.Sprintf("%s?%s", OPENALEXURL, params.Encode())

	client := &http.Client{}
	req, err := http.NewRequest("GET", queryUrl, nil)
	if err != nil {
		log.Fatalf("Failed to create request with error: %v", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Failed to send the request due to error: %v", err)
		return AlexResponse{}, err
	}
	if resp.StatusCode != 200 {
		log.Printf("Retrieved code: {%v} from semanticScholar request", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Failed to read the body due to error: %v", err)
		return AlexResponse{}, err
	}

	var response AlexResponse
	if err := json.Unmarshal(body, &response); err != nil {
		log.Fatalf("Failed to Unmarshall response with error: %v", err)
		return AlexResponse{}, err
	}
	return response, nil
}
