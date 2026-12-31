package httpapi

import (
	"errors"
	"net/http"

	"github.com/shawnanuptra/new-personal-site/backend/internal/content"
)

func (a *API) handleListProjects(w http.ResponseWriter, r *http.Request) {
	count, err := parseCount(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	projects, err := a.store.ListProjects(r.Context(), count)
	if err != nil {
		writeStoreError(w, err)
		return
	}

	writeData(w, http.StatusOK, map[string]any{"projects": projects})
}

func (a *API) handleGetProject(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("project")
	project, err := a.store.GetProject(r.Context(), slug)
	if err != nil {
		writeStoreError(w, err)
		return
	}

	writeData(w, http.StatusOK, map[string]any{"project": project})
}

func writeStoreError(w http.ResponseWriter, err error) {
	if errors.Is(err, content.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	writeError(w, http.StatusBadGateway, "upstream content service error")
}
