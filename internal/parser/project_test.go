package parser

import (
	"slices"
	"strings"
	"testing"
)

func TestProjectMarkdown(t *testing.T) {
	raw := "title: Seat map\r\nstack: Go, Next.js, \r\nsummary: Pick a seat\r\ndemo: https://example.org\r\nprototype: true\r\n---\r\n## Example\r\n\r\ntitle: Other"
	p := parseProject("seat-map", raw)
	if p.Title != "Seat map" || p.URLPath() != "/works/seat-map/" || p.LiveDemo() || !p.Prototype {
		t.Fatalf("unexpected metadata: %+v", p)
	}
	if !slices.Equal(p.Stack, []string{"Go", "Next.js"}) || !strings.Contains(string(p.Content), "<h2>Example</h2>") {
		t.Fatalf("unexpected stack or content: %+v", p)
	}
}

func TestLegacyProject(t *testing.T) {
	p := parseProject("archive", "title: Archive\ndescription: Original summary\ndemo: https://example.org")
	if p.Summary != "Original summary" || p.Category != "Other" || !p.LiveDemo() || p.Content != "" {
		t.Fatalf("legacy project: %+v", p)
	}
}

func TestProjectScreens(t *testing.T) {
	p := parseProject("sample", "title: Sample\nthumbnail: /card.webp\nalt: Overview\nscreen: /a.webp | First\nscreen: incomplete\nscreen: /b.webp | Second\n---\n## Details")
	if p.Thumbnail != "/card.webp" || p.ImageAlt != "Overview" || len(p.Screens) != 2 || p.Screens[0].Image != "/a.webp" || p.Screens[1].Caption != "Second" {
		t.Fatalf("unexpected project previews: %+v", p)
	}
}

func TestPortfolioTitles(t *testing.T) {
	projects, err := ReadProjects("../../content/projects")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range projects {
		if p.Title == "" || p.Title == "---" {
			t.Errorf("%s has no display title", p.Slug)
		}
	}
}
