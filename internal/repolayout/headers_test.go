package repolayout

// Item 292.3 (owner, 2026-11-26 and 2026-12-14): every source file opens with
// a short comment saying what it does and why it exists. Every file was given
// one on 2026-12-14, so there is no list of exceptions.

import (
	"bufio"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// headerChecked reports whether p is a source file the header rule covers.
// Test files are left out: each test already says what it checks in its own
// comment. Vendored libraries are someone else's files.
func headerChecked(p string) bool {
	if strings.HasPrefix(p, "public/vendor/") || strings.Contains(p, "/testdata/") || strings.Contains(p, "/node_modules/") {
		return false
	}
	switch path.Ext(p) {
	case ".go":
		return !strings.HasSuffix(p, "_test.go")
	case ".js", ".cjs", ".mjs":
		return strings.HasPrefix(p, "public/") || strings.HasPrefix(p, "docs/sop-video/tools/")
	case ".ps1", ".sh", ".py":
		return true
	}
	return false
}

// opensWithComment reports whether the file's first line that is not blank,
// a shebang or a tool directive is a comment.
func opensWithComment(p string, content string) bool {
	ext := path.Ext(p)
	sc := bufio.NewScanner(strings.NewReader(content))
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\ufeff"))
		switch {
		case line == "",
			strings.HasPrefix(line, "#!"),
			strings.HasPrefix(line, "//go:"),
			strings.HasPrefix(line, "// +build"),
			strings.HasPrefix(strings.ToLower(line), "#requires"),
			line == "'use strict';", line == `"use strict";`:
			continue
		}
		switch ext {
		case ".go", ".js", ".cjs", ".mjs":
			return strings.HasPrefix(line, "//") || strings.HasPrefix(line, "/*")
		case ".py":
			return strings.HasPrefix(line, "#") || strings.HasPrefix(line, `"""`) || strings.HasPrefix(line, "'''")
		default: // .ps1, .sh
			return strings.HasPrefix(line, "#") || strings.HasPrefix(line, "<#")
		}
	}
	return false // an empty file says nothing
}

func TestSourceFilesOpenWithAHeaderComment(t *testing.T) {
	root := repoRoot(t)
	var problems []string
	for _, p := range listFiles(t, root) {
		if !headerChecked(p) {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			t.Fatal(err)
		}
		if !opensWithComment(p, string(b)) {
			problems = append(problems, p+": open the file with a short comment saying what it does and why it exists (item 292.3)")
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		t.Errorf("%d file(s) with no header comment:\n  %s", len(problems), strings.Join(problems, "\n  "))
	}
}

// TestHeaderRules pins what counts as a header, so a later edit cannot
// quietly loosen it.
func TestHeaderRules(t *testing.T) {
	for _, c := range []struct {
		path, content string
		want          bool
	}{
		{"engines/a.go", "// Package engines holds...\npackage engines\n", true},
		{"engines/a.go", "//go:build windows\n\n// Windows only: ...\npackage engines\n", true},
		{"engines/a.go", "//go:build windows\n\npackage engines\n", false},
		{"engines/a.go", "package engines\n// late comment\n", false},
		{"engines/a.go", "", false},
		{"public/app.js", "/* the shell */\nimport x from './x.js';\n", true},
		{"public/app.js", "'use strict';\n// the shell\n", true},
		{"public/app.js", "import x from './x.js';\n", false},
		{"scripts/a.ps1", "#Requires -Version 7\n<#\n.SYNOPSIS\n#>\n", true},
		{"scripts/a.ps1", "param([string]$x)\n", false},
		{"deploy/a.sh", "#!/bin/bash\n# backs up the database\nset -e\n", true},
		{"deploy/a.sh", "#!/bin/bash\nset -e\n", false},
		{"scripts/a.py", "\"\"\"Builds the catalog.\"\"\"\nimport os\n", true},
	} {
		if got := opensWithComment(c.path, c.content); got != c.want {
			t.Errorf("opensWithComment(%q, %q) = %v, want %v", c.path, c.content, got, c.want)
		}
	}
	for p, want := range map[string]bool{
		"engines/inventory.go":          true,
		"engines/inventory_test.go":     false,
		"public/app.js":                 true,
		"public/vendor/lib.js":          false,
		"docs/sop-video/tools/seed.cjs": true,
		"release/scripts/Set-Card.ps1":  true,
		"internal/x/testdata/a.go":      false,
		"docs/README.md":                false,
	} {
		if got := headerChecked(p); got != want {
			t.Errorf("headerChecked(%q) = %v, want %v", p, got, want)
		}
	}
}
