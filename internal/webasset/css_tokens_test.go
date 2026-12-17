package webasset

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// A colour or size is written var(--name). When no sheet defines that name the
// browser drops the whole rule without a word, and a fallback written beside it
// is one fixed light colour that stays light in the dark theme. Item 560.2 found
// 21 such names on 11 files: the RF scanner's text, the OMS tables' lines, the
// Data Healer strip. So every name used must be defined somewhere in public/.
func TestEveryStyleTokenIsDefined(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "public", "*"))
	if err != nil || len(files) == 0 {
		t.Fatalf("public/: %d files, %v", len(files), err)
	}
	comment := regexp.MustCompile(`(?s)/\*.*?\*/`)
	use := regexp.MustCompile(`var\(\s*(--[\w-]+)`)
	// `--name:` in a sheet or a style string, or setProperty('--name', ...).
	define := regexp.MustCompile(`(--[\w-]+)['"]?\s*[:,]`)
	defined := map[string]bool{}
	usedIn := map[string]map[string]bool{}
	for _, f := range files {
		switch filepath.Ext(f) {
		case ".css", ".js", ".html":
		default:
			continue
		}
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src := comment.ReplaceAllString(string(raw), "")
		for _, m := range use.FindAllStringSubmatch(src, -1) {
			if usedIn[m[1]] == nil {
				usedIn[m[1]] = map[string]bool{}
			}
			usedIn[m[1]][filepath.Base(f)] = true
		}
		// A use is not a definition, though "var(--x, red)" looks like one.
		for _, m := range define.FindAllStringSubmatch(use.ReplaceAllString(src, "var("), -1) {
			defined[m[1]] = true
		}
	}
	var missing []string
	for name, in := range usedIn {
		if defined[name] {
			continue
		}
		var where []string
		for f := range in {
			where = append(where, f)
		}
		sort.Strings(where)
		missing = append(missing, name+" in "+strings.Join(where, ", "))
	}
	sort.Strings(missing)
	for _, m := range missing {
		t.Errorf("style token never defined: %s (use one from the token block in styles.css)", m)
	}
}

// A comment or a block left open takes every rule after it along: a comment that
// lost its closing mark once swallowed the print styles whole, with no error
// anywhere (560.4). So every sheet must close what it opens.
func TestEveryStylesheetClosesWhatItOpens(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "public", "*.css"))
	if err != nil || len(files) == 0 {
		t.Fatalf("public/*.css: %d files, %v", len(files), err)
	}
	comment := regexp.MustCompile(`(?s)/\*.*?\*/`)
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		name, whole := filepath.Base(f), string(raw)
		// A comment opened inside a comment means the first one never closed.
		for _, c := range comment.FindAllString(whole, -1) {
			if strings.Contains(c[2:], "/*") {
				t.Errorf("%s: a comment is not closed: %.80q", name, c)
			}
		}
		src := comment.ReplaceAllString(whole, "")
		if strings.Contains(src, "/*") {
			t.Errorf("%s: the last comment is not closed", name)
		}
		if open, shut := strings.Count(src, "{"), strings.Count(src, "}"); open != shut {
			t.Errorf("%s: %d blocks open, %d close", name, open, shut)
		}
	}
}
