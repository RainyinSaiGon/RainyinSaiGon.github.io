package renderer

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHomeUsesVersionedAssets(t *testing.T) {
	dir := t.TempDir()
	r, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.CopyStaticFiles(); err != nil {
		t.Fatal(err)
	}
	if err := r.RenderHome(nil, nil); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"portfolio.css", "style.css", "portfolio.js"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		want := fmt.Sprintf(`"/%s?v=%x"`, name, sum[:8])
		if !strings.Contains(string(page), want) {
			t.Errorf("missing asset URL %s", want)
		}
	}
}
