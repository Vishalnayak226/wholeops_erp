package webasset

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A live guide outlines a real button or box and moves on when a real route is
// called (item 648.7). Renamed in a screen, the guide would point at nothing,
// so each menu, id, data attribute, button and route in engines/guide_tours.json
// must still be in our own code.
func TestGuideToursPointAtRealControls(t *testing.T) {
	public := filepath.Join("..", "..", "public")
	body, err := os.ReadFile(filepath.Join("..", "..", "engines", "guide_tours.json"))
	if err != nil {
		t.Fatal(err)
	}
	var tours []struct {
		ID    string `json:"id"`
		Menu  string `json:"menu"`
		Steps []struct {
			ID   string            `json:"id"`
			Menu string            `json:"menu"`
			At   map[string]string `json:"at"`
			Done struct {
				See, Filled, Enabled, Write string
			} `json:"done"`
		} `json:"steps"`
	}
	if err := json.Unmarshal(body, &tours); err != nil {
		t.Fatal(err)
	}
	if len(tours) < 10 {
		t.Fatalf("%d live guides; want at least 10", len(tours))
	}
	source := appSource(t, public)
	routes, err := os.ReadFile(filepath.Join("..", "server", "routes.go"))
	if err != nil {
		t.Fatal(err)
	}
	// The ids and attributes a selector names: "#po-vendor", "[data-pending-act=\"process\"]".
	named := regexp.MustCompile(`#([\w-]+)|\[(data-[\w-]+)(?:="([^"]+)")?\]`)
	// Every route, with something in place of each {id}. The one route for all
	// record types stands once for each type the guides save.
	var paths []string
	gap := regexp.MustCompile(`\{[^}]*\}`)
	for _, m := range regexp.MustCompile(`"(?:[A-Z]+ )?(/api/v1/[^"]*)"`).FindAllStringSubmatch(string(routes), -1) {
		paths = append(paths, gap.ReplaceAllString(m[1], "X-1"))
		if strings.HasSuffix(m[1], "/") {
			paths = append(paths, m[1]+"X-1")
		}
		for _, kind := range regexp.MustCompile(`/api/v1/doc/([A-Za-z]+)`).FindAllStringSubmatch(string(body), -1) {
			paths = append(paths, gap.ReplaceAllString(strings.Replace(m[1], "/doc/{doctype}", "/doc/"+kind[1], 1), "X-1"))
		}
	}
	for _, tour := range tours {
		has := func(step, words string) {
			if words != "" && !strings.Contains(source, words) {
				t.Errorf("guide %s, step %s: no screen has %q any more; correct engines/guide_tours.json and raise its version", tour.ID, step, words)
			}
		}
		has("menu", `id="`+tour.Menu+`"`)
		for _, s := range tour.Steps {
			if s.Menu != "" {
				has(s.ID, `id="`+s.Menu+`"`)
			}
			has(s.ID, strings.TrimPrefix(s.At["button"], "+ ")) // the plus is drawn, not written
			for _, words := range strings.Split(s.At["row"], "|") {
				has(s.ID, words)
			}
			for _, css := range []string{s.At["css"], s.At["rowcss"], s.Done.See, s.Done.Filled, s.Done.Enabled} {
				for _, m := range named.FindAllStringSubmatch(css, -1) {
					has(s.ID, m[1])
					has(s.ID, m[2])
					has(s.ID, m[3])
				}
			}
			if s.Done.Write != "" {
				write, err := regexp.Compile(s.Done.Write)
				if err != nil {
					t.Errorf("guide %s, step %s: %v", tour.ID, s.ID, err)
					continue
				}
				found := false
				for _, path := range paths {
					if found = write.MatchString(path); found {
						break
					}
				}
				if !found {
					t.Errorf("guide %s, step %s: no route matches %s", tour.ID, s.ID, s.Done.Write)
				}
			}
		}
	}
}

// Guide costs a person who never opens it nothing, and at most 100 KB when they
// do (item 648.7), and asks no AI model: its answers are the ERP's own rules.
func TestGuideStaysSmallAndAsksNoModel(t *testing.T) {
	public := filepath.Join("..", "..", "public")
	files, _ := filepath.Glob(filepath.Join(public, "guide-*.js*"))
	files = append(files, filepath.Join(public, "view-guide.js"), filepath.Join(public, "view-guide.css"), filepath.Join("..", "..", "engines", "guide_tours.json"))
	model := regexp.MustCompile(`(?i)openrouter|openai|/api/v1/ai/|chat/completions`)
	total := 0
	for _, f := range files {
		if strings.Contains(f, ".test.") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if m := model.Find(b); m != nil {
			t.Errorf("%s names an AI model or service (%s)", filepath.Base(f), m)
		}
		switch filepath.Ext(f) {
		case ".js":
			if b, err = StripJS(b); err != nil {
				t.Fatalf("%s: %v", f, err)
			}
		case ".css":
			if b, err = StripCSS(b); err != nil {
				t.Fatalf("%s: %v", f, err)
			}
		}
		n := gzipLen(b)
		total += n
		t.Logf("%-24s %6d bytes compressed", filepath.Base(f), n)
	}
	t.Logf("Guide in all: %d bytes compressed", total)
	if total > 100*1024 {
		t.Errorf("Guide is %d bytes compressed; the budget is 102400", total)
	}
}
