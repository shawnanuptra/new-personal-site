package markdownstore

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestStore_LoadsMarkdownAndNormalizesWikiLinks(t *testing.T) {
	root := t.TempDir()
	blogs := filepath.Join(root, "blogs")
	projects := filepath.Join(root, "projects")
	if err := os.MkdirAll(blogs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(projects, 0o755); err != nil {
		t.Fatal(err)
	}

	blog := "---\n" +
		"title: A New Beginning\n" +
		"slug: a-new-beginning\n" +
		"description: hi\n" +
		"publishedAt: 2025-01-10\n" +
		"---\n\n" +
		"See [[new-personal-site|my project]].\n"
	if err := os.WriteFile(filepath.Join(blogs, "a-new-beginning.md"), []byte(blog), 0o644); err != nil {
		t.Fatal(err)
	}

	project := "---\n" +
		"title: New Personal Site\n" +
		"slug: new-personal-site\n" +
		"description: desc\n" +
		"publishedAt: 2026-01-01\n" +
		"thumbnail: cover.png\n" +
		"---\n\n" +
		"Back to [[a-new-beginning]].\n\n" +
		"![[cover.png]]\n"
	if err := os.WriteFile(filepath.Join(projects, "new-personal-site.md"), []byte(project), 0o644); err != nil {
		t.Fatal(err)
	}

	store := New(blogs, projects)
	gotBlog, err := store.GetBlog(context.Background(), "a-new-beginning")
	if err != nil {
		t.Fatalf("GetBlog: %v", err)
	}
	want := "See [my project](/projects/new-personal-site)."
	if gotBlog.Content != want {
		t.Fatalf("blog content = %q, want %q", gotBlog.Content, want)
	}

	gotProject, err := store.GetProject(context.Background(), "new-personal-site")
	if err != nil {
		t.Fatalf("GetProject: %v", err)
	}
	if gotProject.ThumbnailURL != "/images/cover.png" {
		t.Fatalf("thumbnail = %q", gotProject.ThumbnailURL)
	}
	if gotProject.Content == "" || !contains(gotProject.Content, "[a-new-beginning](/blogs/a-new-beginning)") {
		t.Fatalf("project content not normalized: %q", gotProject.Content)
	}
	if !contains(gotProject.Content, "![](/images/cover.png)") {
		t.Fatalf("image embed not normalized: %q", gotProject.Content)
	}
}

func contains(s, sub string) bool { return len(s) >= len(sub) && (index(s, sub) >= 0) }
func index(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
