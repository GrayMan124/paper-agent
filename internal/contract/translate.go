package contract

import (
	"errors"
	"regexp"
	"strconv"
	"strings"

	"github.com/GrayMan124/paper-agent/internal/sources/openalex"
)

func clearTitle(title string) string {
	cleaned := strings.TrimSpace(title)

	bracketRegex := regexp.MustCompile(`\[.*?\]`)
	cleaned = bracketRegex.ReplaceAllString(cleaned, "")

	chineseRegex := regexp.MustCompile(`\p{Han}+`)
	cleaned = chineseRegex.ReplaceAllString(cleaned, "")

	cleaned = strings.Join(strings.Fields(cleaned), " ")
	return cleaned
}

func TranslateAlexResults(alexResults openalex.AlexResponse) ([]Candidate, error) {
	var translatedResults []Candidate
	if len(alexResults.Results) <= 0 {
		return translatedResults, errors.New("Retrieved 0 results for AlexSearch")
	}
	for id, result := range alexResults.Results {
		var authors []string
		for _, author := range result.Authors {
			authors = append(authors, author.Name)
		}
		year := int(result.Year)
		cand := Candidate{
			ResultId:   strconv.Itoa(id),
			Title:      clearTitle(result.Title),
			AuthorsRaw: authors,
			Year:       &year,
			Doi:        &result.Doi,
		}
		translatedResults = append(translatedResults, cand)
	}
	return translatedResults, nil

}
