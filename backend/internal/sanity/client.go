package sanity

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/shawnanuptra/new-personal-site/backend/internal/config"
	"github.com/shawnanuptra/new-personal-site/backend/internal/content"
)

const (
	defaultLimit = 4
	maxLimit     = 100
)

type Client struct {
	http     *http.Client
	queryURL string
}

type responseEnvelope[T any] struct {
	Result T `json:"result"`
}

type errorEnvelope struct {
	Error QueryError `json:"error"`
}

func New(cfg config.Config) (*Client, error) {
	queryURL, err := cfg.SanityQueryURL()
	if err != nil {
		return nil, err
	}

	timeout := cfg.RequestTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	return &Client{
		http: &http.Client{
			Timeout: timeout,
		},
		queryURL: queryURL,
	}, nil
}

func (c *Client) ListProjects(ctx context.Context, limit int) ([]content.Project, error) {
	limit = normalizeLimit(limit)
	query := fmt.Sprintf("*[_type=='project'] | order(_updatedAt desc)[0...%d] | {title, 'slug':slug.current, description, 'thumbnailUrl':thumbnail.asset->url}", limit)

	projects, err := executeQuery[[]content.Project](ctx, c, query, nil)
	if err != nil {
		return nil, err
	}
	if projects == nil {
		return []content.Project{}, nil
	}
	return projects, nil
}

func (c *Client) GetProject(ctx context.Context, slug string) (*content.Project, error) {
	if strings.TrimSpace(slug) == "" {
		return nil, content.ErrNotFound
	}
	query := "*[_type=='project' && slug.current==$slug][0]{title, markdownContent, publishedAt, series, entry, 'slug':slug.current, description, 'thumbnailUrl':thumbnail.asset->url}"

	project, err := executeQuery[*content.Project](ctx, c, query, map[string]string{"slug": slug})
	if err != nil {
		return nil, err
	}
	if project == nil {
		return nil, content.ErrNotFound
	}
	return project, nil
}

func (c *Client) ListBlogs(ctx context.Context, limit int) ([]content.Blog, error) {
	limit = normalizeLimit(limit)
	query := fmt.Sprintf("*[_type=='blog'] | order(_updatedAt desc)[0...%d] | {title, 'slug':slug.current, description, publishedAt}", limit)

	blogs, err := executeQuery[[]content.Blog](ctx, c, query, nil)
	if err != nil {
		return nil, err
	}
	if blogs == nil {
		return []content.Blog{}, nil
	}
	return blogs, nil
}

func (c *Client) GetBlog(ctx context.Context, slug string) (*content.Blog, error) {
	if strings.TrimSpace(slug) == "" {
		return nil, content.ErrNotFound
	}
	query := "*[_type=='blog' && slug.current==$slug][0]{title, markdownContent, publishedAt, series, entry, 'slug':slug.current, description}"

	blog, err := executeQuery[*content.Blog](ctx, c, query, map[string]string{"slug": slug})
	if err != nil {
		return nil, err
	}
	if blog == nil {
		return nil, content.ErrNotFound
	}
	return blog, nil
}

func executeQuery[T any](ctx context.Context, c *Client, query string, params map[string]string) (T, error) {
	var zero T

	endpoint, err := url.Parse(c.queryURL)
	if err != nil {
		return zero, fmt.Errorf("parse sanity query url: %w", err)
	}

	q := endpoint.Query()
	q.Set("query", query)
	for k, v := range params {
		encoded, err := json.Marshal(v)
		if err != nil {
			return zero, fmt.Errorf("encode sanity query param %s: %w", k, err)
		}
		// Sanity GROQ HTTP params use keys like "$slug" with JSON-encoded values.
		q.Set("$"+strings.TrimPrefix(k, "$"), string(encoded))
	}
	endpoint.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return zero, fmt.Errorf("create sanity request: %w", err)
	}

	res, err := c.http.Do(req)
	if err != nil {
		return zero, fmt.Errorf("sanity request failed: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return zero, fmt.Errorf("read sanity response: %w", err)
	}

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		apiErr := &APIError{
			StatusCode: res.StatusCode,
			Body:       truncate(string(body), 300),
		}
		var env errorEnvelope
		if err := json.Unmarshal(body, &env); err == nil && (env.Error.Type != "" || env.Error.Description != "") {
			apiErr.Type = env.Error.Type
			apiErr.Message = env.Error.Description
			apiErr.Query = env.Error.Query
		}
		if apiErr.Message == "" {
			apiErr.Message = strings.TrimSpace(string(body))
		}
		return zero, apiErr
	}

	var env responseEnvelope[T]
	if err := json.Unmarshal(body, &env); err != nil {
		return zero, fmt.Errorf("decode sanity response: %w", err)
	}

	return env.Result, nil
}

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return defaultLimit
	}
	if limit > maxLimit {
		return maxLimit
	}
	return limit
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
