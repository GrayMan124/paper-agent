package openalex

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
)

const OPENALEXURL = "https://api.openalex.org/works"

func OpenAlexSearch(query string) error {

	params := url.Values{}
	params.Add("search.title", query)
	queryUrl := fmt.Sprintf("%s?%s", OPENALEXURL, params.Encode())
	log.Printf("Seraching for %s using the URL:\n%s", query, queryUrl)

	client := &http.Client{}
	req, err := http.NewRequest("GET", queryUrl, nil)
	if err != nil {
		log.Fatalf("Failed to create request with error: %v", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Failed to send the request due to error: %v", err)
		return err
	}
	if resp.StatusCode != 200 {
		log.Printf("Retrieved code: {%v} from semanticScholar request", resp.StatusCode)
	}

	// var response SemanticResult
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Failed to read the body due to error: %v", err)
		return err
	}
	var response any
	if err := json.Unmarshal(body, &response); err != nil {
		log.Fatalf("Failed to Unmarshall response with error: %v", err)
		return err
	}
	log.Printf("%v", response)
	return nil
}
