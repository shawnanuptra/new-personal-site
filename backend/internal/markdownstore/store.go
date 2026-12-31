package markdownstore

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/shawnanuptra/new-personal-site/backend/internal/content"
)

type Store struct {
	blogsDir    string
	projectsDir string
	entriesDir  string
}

type linkIndex struct {
	blogSlugs    map[string]string // key: normalized name/slug -> canonical slug
	projectSlugs map[string]string
	entrySlugs   map[string]string
}

func New(blogsDir, projectsDir, entriesDir string) *Store {
	return &Store{blogsDir: blogsDir, projectsDir: projectsDir, entriesDir: entriesDir}
}

func (s *Store) ListProjects(ctx context.Context, limit int) ([]content.Project, error) {
	items, _, err := s.loadAll(ctx)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = len(items.projects)
	}
	if limit > len(items.projects) {
		limit = len(items.projects)
	}
	out := make([]content.Project, 0, limit)
	for i := 0; i < limit; i++ {
		p := items.projects[i]
		p.Content = "" // list endpoint doesn't need body
		out = append(out, p)
	}
	return out, nil
}

func (s *Store) GetProject(ctx context.Context, slug string) (*content.Project, error) {
	items, _, err := s.loadAll(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range items.projects {
		if p.Slug == slug {
			cp := p
			return &cp, nil
		}
	}
	return nil, content.ErrNotFound
}

func (s *Store) ListBlogs(ctx context.Context, limit int) ([]content.Blog, error) {
	items, _, err := s.loadAll(ctx)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = len(items.blogs)
	}
	if limit > len(items.blogs) {
		limit = len(items.blogs)
	}
	out := make([]content.Blog, 0, limit)
	for i := 0; i < limit; i++ {
		b := items.blogs[i]
		b.Content = "" // list endpoint doesn't need body
		out = append(out, b)
	}
	return out, nil
}

func (s *Store) GetBlog(ctx context.Context, slug string) (*content.Blog, error) {
	items, _, err := s.loadAll(ctx)
	if err != nil {
		return nil, err
	}
	for _, b := range items.blogs {
		if b.Slug == slug {
			cp := b
			return &cp, nil
		}
	}
	return nil, content.ErrNotFound
}

func (s *Store) ListEntries(ctx context.Context, limit int) ([]content.Entry, error) {
	items, _, err := s.loadAll(ctx)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = len(items.entries)
	}
	if limit > len(items.entries) {
		limit = len(items.entries)
	}
	out := make([]content.Entry, 0, limit)
	for i := 0; i < limit; i++ {
		e := items.entries[i]
		e.Content = "" // list endpoint doesn't need body
		out = append(out, e)
	}
	return out, nil
}

func (s *Store) GetEntry(ctx context.Context, slug string) (*content.Entry, error) {
	items, _, err := s.loadAll(ctx)
	if err != nil {
		return nil, err
	}
	for _, e := range items.entries {
		if e.Slug == slug {
			cp := e
			return &cp, nil
		}
	}
	return nil, content.ErrNotFound
}

type loadedContent struct {
	blogs    []content.Blog
	projects []content.Project
	entries  []content.Entry
}

func (s *Store) loadAll(ctx context.Context) (loadedContent, linkIndex, error) {
	blogs, blogIndex, err := s.loadBlogs(ctx)
	if err != nil {
		return loadedContent{}, linkIndex{}, err
	}
	projects, projectIndex, err := s.loadProjects(ctx)
	if err != nil {
		return loadedContent{}, linkIndex{}, err
	}
	entries, entryIndex, err := s.loadEntries(ctx)
	if err != nil {
		return loadedContent{}, linkIndex{}, err
	}

	idx := linkIndex{
		blogSlugs:    blogIndex,
		projectSlugs: projectIndex,
		entrySlugs:   entryIndex,
	}

	// normalize wikilinks with full index
	for i := range blogs {
		blogs[i].Content = normalizeWikiLinks(blogs[i].Content, "blogs", idx)
	}
	for i := range projects {
		projects[i].Content = normalizeWikiLinks(projects[i].Content, "projects", idx)
	}
	for i := range entries {
		entries[i].Content = normalizeWikiLinks(entries[i].Content, "today-i-learned", idx)
	}

	sort.Slice(blogs, func(i, j int) bool { return blogLess(blogs[i], blogs[j]) })
	sort.Slice(projects, func(i, j int) bool { return projectLess(projects[i], projects[j]) })
	sort.Slice(entries, func(i, j int) bool { return entryLess(entries[i], entries[j]) })

	return loadedContent{blogs: blogs, projects: projects, entries: entries}, idx, nil
}

func (s *Store) loadEntries(ctx context.Context) ([]content.Entry, map[string]string, error) {
	files, err := listMarkdownFiles(s.entriesDir)
	if err != nil {
		return nil, nil, fmt.Errorf("list entries dir %q: %w", s.entriesDir, err)
	}
	index := map[string]string{}
	entries := make([]content.Entry, 0, len(files))
	for _, path := range files {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		e, err := readEntryFile(path)
		if err != nil {
			return nil, nil, err
		}
		if e == nil {
			continue
		}
		index[normalizeKey(e.Slug)] = e.Slug
		index[normalizeKey(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))] = e.Slug
		entries = append(entries, *e)
	}
	return entries, index, nil
}

func (s *Store) loadBlogs(ctx context.Context) ([]content.Blog, map[string]string, error) {
	files, err := listMarkdownFiles(s.blogsDir)
	if err != nil {
		return nil, nil, fmt.Errorf("list blogs dir %q: %w", s.blogsDir, err)
	}
	index := map[string]string{}
	blogs := make([]content.Blog, 0, len(files))
	for _, path := range files {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		b, err := readBlogFile(path)
		if err != nil {
			return nil, nil, err
		}
		if b == nil {
			continue // draft/skipped
		}
		index[normalizeKey(b.Slug)] = b.Slug
		index[normalizeKey(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))] = b.Slug
		blogs = append(blogs, *b)
	}
	return blogs, index, nil
}

func (s *Store) loadProjects(ctx context.Context) ([]content.Project, map[string]string, error) {
	files, err := listMarkdownFiles(s.projectsDir)
	if err != nil {
		return nil, nil, fmt.Errorf("list projects dir %q: %w", s.projectsDir, err)
	}
	index := map[string]string{}
	projects := make([]content.Project, 0, len(files))
	for _, path := range files {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		p, err := readProjectFile(path)
		if err != nil {
			return nil, nil, err
		}
		if p == nil {
			continue
		}
		index[normalizeKey(p.Slug)] = p.Slug
		index[normalizeKey(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))] = p.Slug
		projects = append(projects, *p)
	}
	return projects, index, nil
}

func listMarkdownFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	paths := []string{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(strings.ToLower(name), ".md") {
			paths = append(paths, filepath.Join(dir, name))
		}
	}
	sort.Strings(paths)
	return paths, nil
}

func readBlogFile(path string) (*content.Blog, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read blog %q: %w", path, err)
	}
	meta, body, err := parseFrontmatter(string(raw))
	if err != nil {
		return nil, fmt.Errorf("parse blog %q: %w", path, err)
	}
	if isDraft(meta) || !isPublished(meta) {
		return nil, nil
	}

	slug := firstNonEmpty(meta["slug"], slugFromFilename(path))
	title := firstNonEmpty(meta["title"], humanizeSlug(slug))
	description := meta["description"]
	publishedAt := firstNonEmpty(meta["publishedat"], meta["published_at"], meta["date"], meta["createdat"], meta["created_at"], meta["created"])
	series := meta["series"]
	entry := parseInt(meta["entry"])

	return &content.Blog{
		Title:       title,
		Slug:        slug,
		Description: description,
		PublishedAt: publishedAt,
		Series:      series,
		Entry:       entry,
		Content:     strings.TrimSpace(body),
	}, nil
}

func readEntryFile(path string) (*content.Entry, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read entry %q: %w", path, err)
	}
	meta, body, err := parseFrontmatter(string(raw))
	if err != nil {
		return nil, fmt.Errorf("parse entry %q: %w", path, err)
	}
	if isDraft(meta) || !isPublished(meta) {
		return nil, nil
	}

	slug := firstNonEmpty(meta["slug"], slugFromFilename(path))
	title := firstNonEmpty(meta["title"], humanizeSlug(slug))
	description := meta["description"]
	publishedAt := firstNonEmpty(meta["publishedat"], meta["published_at"], meta["date"], meta["createdat"], meta["created_at"], meta["created"])

	return &content.Entry{
		Title:       title,
		Slug:        slug,
		Description: description,
		PublishedAt: publishedAt,
		Content:     strings.TrimSpace(body),
	}, nil
}

func readProjectFile(path string) (*content.Project, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read project %q: %w", path, err)
	}
	meta, body, err := parseFrontmatter(string(raw))
	if err != nil {
		return nil, fmt.Errorf("parse project %q: %w", path, err)
	}
	if isDraft(meta) || !isPublished(meta) {
		return nil, nil
	}

	slug := firstNonEmpty(meta["slug"], slugFromFilename(path))
	title := firstNonEmpty(meta["title"], humanizeSlug(slug))
	description := meta["description"]
	publishedAt := firstNonEmpty(meta["publishedat"], meta["published_at"], meta["date"], meta["createdat"], meta["created_at"], meta["created"])
	thumbnail := firstNonEmpty(meta["thumbnailurl"], meta["thumbnail"], meta["image"], meta["cover"])

	return &content.Project{
		Title:        title,
		Slug:         slug,
		Description:  description,
		ThumbnailURL: normalizeAssetRef(thumbnail),
		PublishedAt:  publishedAt,
		Content:      strings.TrimSpace(body),
	}, nil
}

func slugFromFilename(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

func humanizeSlug(slug string) string {
	slug = strings.ReplaceAll(slug, "-", " ")
	slug = strings.ReplaceAll(slug, "_", " ")
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return "Untitled"
	}
	parts := strings.Fields(slug)
	for i, p := range parts {
		if len(p) == 0 {
			continue
		}
		parts[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	return strings.Join(parts, " ")
}

func normalizeKey(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.ReplaceAll(s, " ", "-")
	return s
}

func isDraft(meta map[string]string) bool {
	v := strings.ToLower(strings.TrimSpace(meta["draft"]))
	return v == "true" || v == "yes" || v == "1"
}

func isPublished(meta map[string]string) bool {
	v := strings.ToLower(strings.TrimSpace(meta["publish"]))
	if v == "" {
		return true
	}
	return !(v == "false" || v == "no" || v == "0")
}

func parseInt(s string) int {
	var n int
	_, _ = fmt.Sscanf(strings.TrimSpace(s), "%d", &n)
	return n
}

func normalizeAssetRef(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	// Obsidian embed style in frontmatter: ![[image.png]] or [[image.png]]
	if strings.HasPrefix(v, "![[") && strings.HasSuffix(v, "]]") {
		v = strings.TrimSuffix(strings.TrimPrefix(v, "![["), "]]")
	} else if strings.HasPrefix(v, "[[") && strings.HasSuffix(v, "]]") {
		v = strings.TrimSuffix(strings.TrimPrefix(v, "[["), "]]")
	}
	if strings.HasPrefix(v, "http://") || strings.HasPrefix(v, "https://") || strings.HasPrefix(v, "/") {
		return v
	}
	// Treat plain filename as static image path.
	return "/images/" + strings.TrimLeft(v, "./")
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func parseTime(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}
	layouts := []string{
		time.RFC3339,
		"2006-01-02",
		"2006-01-02 15:04",
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

func blogLess(a, b content.Blog) bool {
	ta, tb := parseTime(a.PublishedAt), parseTime(b.PublishedAt)
	if !ta.Equal(tb) {
		return ta.After(tb)
	}
	return a.Slug < b.Slug
}

func projectLess(a, b content.Project) bool {
	ta, tb := parseTime(a.PublishedAt), parseTime(b.PublishedAt)
	if !ta.Equal(tb) {
		return ta.After(tb)
	}
	return a.Slug < b.Slug
}

func entryLess(a, b content.Entry) bool {
	ta, tb := parseTime(a.PublishedAt), parseTime(b.PublishedAt)
	if !ta.Equal(tb) {
		return ta.After(tb)
	}
	return a.Slug < b.Slug
}

// ensure fs import is used? (not needed) but keep compile-safe helpers.
var _ fs.DirEntry
