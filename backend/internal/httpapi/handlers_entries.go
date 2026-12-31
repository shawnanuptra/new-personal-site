package httpapi

import "net/http"

func (a *API) handleListEntries(w http.ResponseWriter, r *http.Request) {
	count, err := parseCount(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	entries, err := a.store.ListEntries(r.Context(), count)
	if err != nil {
		writeStoreError(w, err)
		return
	}

	writeData(w, http.StatusOK, map[string]any{"entries": entries})
}

func (a *API) handleGetEntry(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("entry")
	entry, err := a.store.GetEntry(r.Context(), slug)
	if err != nil {
		writeStoreError(w, err)
		return
	}

	writeData(w, http.StatusOK, map[string]any{"entry": entry})
}
