package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shawnanuptra/new-personal-site/backend/internal/content"
)

type fakeStore struct {
	blogs    []content.Blog
	blog     *content.Blog
	projects []content.Project
	project  *content.Project
	entries  []content.Entry
	entry    *content.Entry
	err      error

	lastLimit int
	lastSlug  string
}

func (f *fakeStore) ListProjects(ctx context.Context, limit int) ([]content.Project, error) {
	f.lastLimit = limit
	return f.projects, f.err
}
func (f *fakeStore) GetProject(ctx context.Context, slug string) (*content.Project, error) {
	f.lastSlug = slug
	if f.err != nil {
		return nil, f.err
	}
	return f.project, nil
}
func (f *fakeStore) ListBlogs(ctx context.Context, limit int) ([]content.Blog, error) {
	f.lastLimit = limit
	return f.blogs, f.err
}
func (f *fakeStore) GetBlog(ctx context.Context, slug string) (*content.Blog, error) {
	f.lastSlug = slug
	if f.err != nil {
		return nil, f.err
	}
	return f.blog, nil
}
func (f *fakeStore) ListEntries(ctx context.Context, limit int) ([]content.Entry, error) {
	f.lastLimit = limit
	return f.entries, f.err
}
func (f *fakeStore) GetEntry(ctx context.Context, slug string) (*content.Entry, error) {
	f.lastSlug = slug
	if f.err != nil {
		return nil, f.err
	}
	return f.entry, nil
}

func TestPing(t *testing.T) {
	api := New(&fakeStore{})
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	w := httptest.NewRecorder()
	api.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	if got := w.Body.String(); got != `{"message":"pong"}` {
		t.Fatalf("body = %s", got)
	}
}

func TestListBlogs_BadCount(t *testing.T) {
	store := &fakeStore{}
	api := New(store)
	req := httptest.NewRequest(http.MethodGet, "/blogs?count=abc", nil)
	w := httptest.NewRecorder()
	api.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d body=%s", w.Code, w.Body.String())
	}
	if store.lastLimit != 0 {
		t.Fatalf("store should not be called, lastLimit=%d", store.lastLimit)
	}
}

func TestGetBlog_NotFound(t *testing.T) {
	api := New(&fakeStore{err: content.ErrNotFound})
	req := httptest.NewRequest(http.MethodGet, "/blogs/missing", nil)
	w := httptest.NewRecorder()
	api.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d body=%s", w.Code, w.Body.String())
	}
}

func TestListBlogs_Success(t *testing.T) {
	api := New(&fakeStore{blogs: []content.Blog{{Title: "A", Slug: "a"}}})
	req := httptest.NewRequest(http.MethodGet, "/blogs?count=2", nil)
	w := httptest.NewRecorder()
	api.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", w.Code, w.Body.String())
	}
}

func TestListEntries_Success(t *testing.T) {
	api := New(&fakeStore{entries: []content.Entry{{Title: "T", Slug: "t"}}})
	req := httptest.NewRequest(http.MethodGet, "/today-i-learned?count=3", nil)
	w := httptest.NewRecorder()
	api.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", w.Code, w.Body.String())
	}
}

func TestGetEntry_NotFound(t *testing.T) {
	api := New(&fakeStore{err: content.ErrNotFound})
	req := httptest.NewRequest(http.MethodGet, "/today-i-learned/missing", nil)
	w := httptest.NewRecorder()
	api.Routes().ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d body=%s", w.Code, w.Body.String())
	}
}
