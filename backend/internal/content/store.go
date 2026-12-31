package content

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("content not found")

type Store interface {
	ListProjects(ctx context.Context, limit int) ([]Project, error)
	GetProject(ctx context.Context, slug string) (*Project, error)
	ListBlogs(ctx context.Context, limit int) ([]Blog, error)
	GetBlog(ctx context.Context, slug string) (*Blog, error)
	ListEntries(ctx context.Context, limit int) ([]Entry, error)
	GetEntry(ctx context.Context, slug string) (*Entry, error)
}
