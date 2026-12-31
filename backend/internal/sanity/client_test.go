package sanity

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shawnanuptra/new-personal-site/backend/internal/config"
	"github.com/shawnanuptra/new-personal-site/backend/internal/content"
)

func testClient(t *testing.T, srv *httptest.Server) *Client {
	t.Helper()
	c, err := New(config.Config{
		SanityProjectID:  "projectid",
		SanityAPIVersion: "v2026-06-09",
		SanityDataset:    "production",
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	// point client at test server while preserving query path shape
	c.queryURL = srv.URL + "/v2026-06-09/data/query/production"
	c.http = srv.Client()
	return c
}

func TestListBlogs_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2026-06-09/data/query/production" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		q := r.URL.Query().Get("query")
		if q == "" || r.URL.Query().Get("$slug") != "" {
			t.Fatalf("unexpected query params: %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":[{"title":"Hello","slug":"hello","description":"desc","publishedAt":"2026-01-01"}]}`))
	}))
	defer srv.Close()

	c := testClient(t, srv)
	blogs, err := c.ListBlogs(context.Background(), 4)
	if err != nil {
		t.Fatalf("ListBlogs() error = %v", err)
	}
	if len(blogs) != 1 || blogs[0].Slug != "hello" {
		t.Fatalf("unexpected blogs: %+v", blogs)
	}
}

func TestGetBlog_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("$slug"); got != `"missing"` {
			t.Fatalf("$slug = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":null}`))
	}))
	defer srv.Close()

	c := testClient(t, srv)
	_, err := c.GetBlog(context.Background(), "missing")
	if err != content.ErrNotFound {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestGetBlog_Non200IsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"no Route matched with those values"}`))
	}))
	defer srv.Close()

	c := testClient(t, srv)
	blog, err := c.GetBlog(context.Background(), "hello")
	if err == nil {
		t.Fatalf("expected error, got blog=%+v", blog)
	}
}
