package builder

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"portfolio/internal/model"
)

func TestProjectDiscovery(t *testing.T) {
	cfg := Config{ContentDir: t.TempDir(), OutputDir: t.TempDir()}
	dir := filepath.Join(cfg.ContentDir, "projects")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for slug, fields := range map[string]string{
		"a": "title: Private work\nstack: Go\n---\n## Overview",
		"b": "title: Live\ndemo: https://example.org",
		"c": "title: Featured\nfeatured: true",
	} {
		if err := os.WriteFile(filepath.Join(dir, slug+".md"), []byte(fields), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := Build(cfg); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(cfg.OutputDir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if !strings.Contains(read("index.html"), "/works/c/") || !strings.Contains(read("works/a/index.html"), "<h2>Overview</h2>") {
		t.Fatal("missing feature or detail page for project without links")
	}
	gallery := read("works/index.html")
	if !strings.Contains(gallery, "/works/a/") || strings.Index(gallery, "/works/c/") > strings.Index(gallery, "/works/b/") || strings.Index(gallery, "/works/b/") > strings.Index(gallery, "/works/a/") {
		t.Fatal("expected featured projects, demos, then other projects")
	}
	var entries []model.SearchEntry
	if err := json.Unmarshal([]byte(read("search.json")), &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("got %d entries", len(entries))
	}
	sitemap := read("sitemap.xml")
	for _, entry := range entries {
		if entry.Kind != "Project" || !strings.Contains(sitemap, entry.URL) {
			t.Fatalf("project missing from search or sitemap: %+v", entry)
		}
	}
}
