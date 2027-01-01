package openalex

type AlexResponse struct {
	Meta struct {
		Count   int     `json:"count"`
		Page    int     `json:"page"`
		PerPage int     `json:"per_page"`
		CostUsd float64 `json:"cost_usd"`
	} `json:"meta"`
	Results []struct {
		ID      string `json:"id"`
		Title   string `json:"title"`
		Doi     string `json:"doi"`
		Year    int64  `json:"publication_year"`
		Authors []struct {
			Name        string   `json:"raw_author_name"`
			Affiliation []string `json:"raw_affiliation_strings"`
		} `json:"authorships"`
		Location struct {
			Name        string `json:"raw_source_name"`
			IsPublished bool   `json:"is_published"`
			IsAccepted  bool   `json:"is_accepted"`
		} `json:"primary_location"`
	} `json:"results"`
	GroupBy []interface{} `json:"group_by"`
}
