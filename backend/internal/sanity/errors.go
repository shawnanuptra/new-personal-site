package sanity

import "fmt"

type QueryError struct {
	Description string `json:"description"`
	Query       string `json:"query"`
	Type        string `json:"type"`
}

type APIError struct {
	StatusCode int
	Type       string
	Message    string
	Query      string
	Body       string
}

func (e *APIError) Error() string {
	if e == nil {
		return "sanity api error"
	}
	if e.Type != "" && e.Query != "" {
		return fmt.Sprintf("sanity api error (%d): %s, query: %s", e.StatusCode, e.Type, e.Query)
	}
	if e.Message != "" {
		return fmt.Sprintf("sanity api error (%d): %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("sanity api error (%d)", e.StatusCode)
}
