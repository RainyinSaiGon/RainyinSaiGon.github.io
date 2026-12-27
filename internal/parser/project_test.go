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
