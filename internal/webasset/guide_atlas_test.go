package webasset

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Guide presses a screen's button by the words guide-atlas.json gives it
// (item 555.2). A button renamed or deleted in a screen would leave Guide
// offering something that is not there, so every word it lists must still stand
// in our own scripts, and every screen in the sidebar.
func TestGuideAtlasMatchesTheScreens(t *testing.T) {
	const fix = "run: node scripts/build-guide-atlas.mjs"
	public := filepath.Join("..", "..", "public")
	body, err := os.ReadFile(filepath.Join(public, "guide-atlas.json"))
	if err != nil {
		t.Fatal(err)
	}
	type buttons struct {
		ID   string   `json:"id"`
		Name string   `json:"name"`
		Page []string `json:"page"`
		Row  []string `json:"row"`
	}
	var atlas struct {
		Screens []struct {
			buttons
			Tabs []buttons `json:"tabs"`
		} `json:"screens"`
	}
	if err := json.Unmarshal(body, &atlas); err != nil {
		t.Fatal(err)
	}
	if len(atlas.Screens) < 100 {
		t.Fatalf("guide-atlas.json lists %d screens; the ERP has over 200", len(atlas.Screens))
	}
	files, _ := filepath.Glob(filepath.Join(public, "*"))
	var code strings.Builder
	for _, f := range files {
		name := filepath.Base(f)
		if strings.HasPrefix(name, "guide-") || strings.Contains(name, ".test.") || (filepath.Ext(f) != ".js" && filepath.Ext(f) != ".html") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		code.Write(b)
		code.WriteByte('\n')
	}
	source := strings.ReplaceAll(code.String(), "&amp;", "&")
	gone := func(words, where string) {
		if words != "" && !strings.Contains(source, words) {
			t.Errorf("%s: no screen says %q any more; %s", where, words, fix)
		}
	}
	for _, s := range atlas.Screens {
		gone(`"`+s.ID+`"`, s.ID)
		for _, part := range append(s.Tabs, s.buttons) {
			gone(part.Name, s.ID)
			for _, l := range append(append([]string{}, part.Page...), part.Row...) {
				gone(l, s.ID)
			}
		}
	}
}
