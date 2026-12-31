package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/shawnanuptra/new-personal-site/backend/internal/content"
)

const (
	defaultCount = 4
	maxCount     = 100
)

type API struct {
	store content.Store
}

func New(store content.Store) *API {
	return &API{store: store}
}

func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ping", a.handlePing)
	mux.HandleFunc("GET /projects", a.handleListProjects)
	mux.HandleFunc("GET /projects/{project}", a.handleGetProject)
	mux.HandleFunc("GET /blogs", a.handleListBlogs)
	mux.HandleFunc("GET /blogs/{blog}", a.handleGetBlog)
	mux.HandleFunc("GET /today-i-learned", a.handleListEntries)
	mux.HandleFunc("GET /today-i-learned/{entry}", a.handleGetEntry)
	return mux
}

func parseCount(r *http.Request) (int, error) {
	raw := r.URL.Query().Get("count")
	if raw == "" {
		return defaultCount, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, errors.New("count must be an integer")
	}
	if n < 1 || n > maxCount {
		return 0, errors.New("count must be between 1 and 100")
	}
	return n, nil
}

func (a *API) handlePing(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"message":"pong"}`))
}
