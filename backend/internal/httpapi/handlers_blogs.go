package httpapi

import "net/http"

func (a *API) handleListBlogs(w http.ResponseWriter, r *http.Request) {
	count, err := parseCount(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	blogs, err := a.store.ListBlogs(r.Context(), count)
	if err != nil {
		writeStoreError(w, err)
		return
	}

	writeData(w, http.StatusOK, map[string]any{"blogs": blogs})
}

func (a *API) handleGetBlog(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("blog")
	blog, err := a.store.GetBlog(r.Context(), slug)
	if err != nil {
		writeStoreError(w, err)
		return
	}

	writeData(w, http.StatusOK, map[string]any{"blog": blog})
}
