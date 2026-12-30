package httpserver

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestRepoHasNoLegacyBrandPlaceholders(t *testing.T) {
	root := repoRoot(t)
	needles := []*regexp.Regexp{
		regexp.MustCompile(`\[` + `PRODUCT_NAME` + `\]`),
		regexp.MustCompile(`\[` + `DOMAIN` + `\]`),
		regexp.MustCompile(`\[` + `CHECKOUT_URL` + `\]`),
		regexp.MustCompile(`example` + `\.com`),
		regexp.MustCompile(`Go` + `SaaS`),
	}
	skipDir := map[string]bool{
		".git": true,
		"bin":  true,
		"tmp":  true,
	}
	textExt := map[string]bool{
		".go": true, ".templ": true, ".md": true, ".yml": true, ".yaml": true,
		".sh": true, ".svg": true, ".txt": true, ".example": true, ".css": true,
		".js": true, ".html": true, ".json": true,
	}
	textName := map[string]bool{
		"Makefile": true, "Dockerfile": true, "Caddyfile": true, "LICENSE": true,
		".env.example": true, ".dockerignore": true, ".gitignore": true, "go.mod": true,
	}

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skipDir[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if !textExt[ext] && !textName[name] {
			return nil
		}
		if name == "htmx.min.js" {
			return nil
		}
		body, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		rel, _ := filepath.Rel(root, path)
		for _, needle := range needles {
			if loc := needle.FindIndex(body); loc != nil {
				t.Errorf("%s contains forbidden brand/placeholder %q", rel, body[loc[0]:loc[1]])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
