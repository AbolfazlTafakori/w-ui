package api

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// docsLanguages are the translations beside the English pages, each in a
// directory of its own.
var docsLanguages = []string{"fa", "ru", "tr", "zh"}

// The documentation's shape: every page in English has its twin in every
// other language and the other way round, every page can be reached from its
// sidebar, and the pages about how the project is run name only files that
// exist -- a checklist pointing at a test that was renamed is a checklist
// nobody can follow.
func TestTheDocsAreWholeInEveryLanguage(t *testing.T) {
	root := filepath.Join("..", "..", "docs")
	config, err := os.ReadFile(filepath.Join(root, ".vitepress", "config.mjs"))
	if err != nil {
		t.Skip("docs not checked out")
	}
	// The sidebars of the later languages are files of their own.
	sidebars, _ := filepath.Glob(filepath.Join(root, ".vitepress", "locales", "*.mjs"))
	for _, f := range sidebars {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		config = append(config, raw...)
	}
	pages := map[string]bool{}
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "node_modules" || d.Name() == ".vitepress" || d.Name() == "public") {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(path, ".md") {
			rel, _ := filepath.Rel(root, path)
			pages[filepath.ToSlash(rel)] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for p := range pages {
		if lang, page, _ := strings.Cut(p, "/"); slices.Contains(docsLanguages, lang) {
			if !pages[page] {
				t.Errorf("docs/%s has no English page", p)
			}
		} else {
			for _, lang := range docsLanguages {
				if !pages[lang+"/"+p] {
					t.Errorf("docs/%s is not translated (docs/%s/%s)", p, lang, p)
				}
			}
		}
		// Each page is in its sidebar; an index is reached from the nav.
		if strings.HasSuffix(p, "index.md") {
			continue
		}
		link := "'/" + strings.TrimSuffix(p, ".md") + "'"
		if !strings.Contains(string(config), link) {
			t.Errorf("docs/%s is in no sidebar (no link %s in config.mjs)", p, link)
		}
	}

	// The paths the development pages name, in backticks, exist.
	repo := filepath.Join("..", "..")
	path := regexp.MustCompile("`((?:internal|cmd|scripts|tools|\\.github|docs)/[^`\\s]+)`")
	development := []string{"development"}
	for _, lang := range docsLanguages {
		development = append(development, lang+"/development")
	}
	for _, page := range development {
		files, _ := filepath.Glob(filepath.Join(root, page, "*.md"))
		if len(files) == 0 {
			t.Errorf("docs/%s has no pages", page)
		}
		for _, f := range files {
			raw, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range path.FindAllStringSubmatch(string(raw), -1) {
				if _, err := os.Stat(filepath.Join(repo, filepath.FromSlash(m[1]))); err != nil {
					t.Errorf("%s names %s, which does not exist", filepath.ToSlash(f), m[1])
				}
			}
		}
	}
}

// A reader looks an error up by the sentence on their screen, and the panel
// says it in English whatever the page's language: each translation of the
// errors reference quotes the same messages as the English one.
func TestEveryLanguageQuotesTheSameErrors(t *testing.T) {
	root := filepath.Join("..", "..", "docs")
	row := regexp.MustCompile("(?m)^\\| (`[^|]+`) \\|")
	code := regexp.MustCompile("`([^`]+)`")
	quoted := func(page string) map[string]bool {
		raw, err := os.ReadFile(page)
		if os.IsNotExist(err) {
			t.Skipf("%s not checked out", page)
		}
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]bool{}
		for _, m := range row.FindAllStringSubmatch(string(raw), -1) {
			for _, c := range code.FindAllStringSubmatch(m[1], -1) {
				out[c[1]] = true
			}
		}
		return out
	}
	english := quoted(filepath.Join(root, "reference", "errors.md"))
	for _, lang := range docsLanguages {
		theirs := quoted(filepath.Join(root, lang, "reference", "errors.md"))
		for m := range english {
			if !theirs[m] {
				t.Errorf("docs/%s/reference/errors.md is missing %q", lang, m)
			}
		}
		for m := range theirs {
			if !english[m] {
				t.Errorf("docs/%s/reference/errors.md has %q, which the English page does not", lang, m)
			}
		}
	}
}
