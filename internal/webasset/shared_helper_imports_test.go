package webasset

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The shell publishes most screen modules' functions as globals, but these
// helper files are only ever imported by name. A screen that calls one without
// importing it opens fine and breaks when the line runs: loading receipts for a
// vendor bill did that until 646.10's browser check.
func TestSharedScreenHelpersAreImported(t *testing.T) {
	pub := filepath.Join("..", "..", "public")
	comment := regexp.MustCompile(`(?m)^\s*//.*$`)
	exported := regexp.MustCompile(`(?m)^export (?:(?:async )?function (\w+)|\{([^}]*)\})`)
	screens, err := filepath.Glob(filepath.Join(pub, "*.js"))
	if err != nil || len(screens) == 0 {
		t.Fatalf("public/: %d scripts, %v", len(screens), err)
	}
	code := map[string]string{}
	for _, f := range screens {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		code[filepath.Base(f)] = comment.ReplaceAllString(string(raw), "")
	}
	for _, helper := range []string{"txn-screen.js", "view-document-links.js"} {
		var names []string
		for _, m := range exported.FindAllStringSubmatch(code[helper], -1) {
			names = append(names, strings.FieldsFunc(m[1]+","+m[2], func(r rune) bool { return strings.ContainsRune(", \r\n", r) })...)
		}
		if len(names) == 0 {
			t.Fatalf("%s exports nothing; is it still the shared helper?", helper)
		}
		for _, name := range names {
			call := regexp.MustCompile(`(?:^|[^\w.$])` + name + `\(`)
			// Brought in by name (an import or a destructured one), or its own.
			has := regexp.MustCompile(`\{[^{}()]*\b` + name + `\b[^{}()]*\}|(?:function|const|let|var)\s+` + name + `\b`)
			for file, src := range code {
				if file == helper || strings.Contains(file, ".test.") || !strings.Contains(src, name+"(") {
					continue
				}
				if call.MatchString(src) && !has.MatchString(src) {
					t.Errorf("%s calls %s() but never imports it from %s", file, name, helper)
				}
			}
		}
	}
}
