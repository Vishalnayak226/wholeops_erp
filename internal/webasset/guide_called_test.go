package webasset

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// guideCalledLimit is the fixed size of Guide's word box (item 631.4): the owner's rule is that the
// ERP's own Guide does not grow, so the box stays at its size on 2026-12-22 (514 bytes) and may
// learn a new word only by letting a less-used one go. The owner's Guide desk (outside this repo)
// keeps to the same number.
const guideCalledLimit = 514

// public/guide-called.json is what people call a screen or a button ("stocktake" for Cycle Count),
// which the in-app Guide reads beside each screen's own name. The owner's Guide desk teaches it from
// time to time. It must stay within its fixed size, hold lower-case words only (no numbers, names or
// signs, so no customer data can ride along), and every screen and button it names must still exist.
func TestGuideWordBoxStaysSmallAndTrue(t *testing.T) {
	public := filepath.Join("..", "..", "public")
	body, err := os.ReadFile(filepath.Join(public, "guide-called.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(body) > guideCalledLimit {
		t.Fatalf("guide-called.json is %d bytes; its fixed size is %d (item 631.4): let the least-used words go", len(body), guideCalledLimit)
	}
	var box map[string]string
	if err := json.Unmarshal(body, &box); err != nil {
		t.Fatalf("guide-called.json: %v", err)
	}
	if len(box) == 0 {
		t.Fatal("guide-called.json is empty; Guide reads it for what people call a screen")
	}
	words := regexp.MustCompile(`^[a-z]+( [a-z]+)*$`)
	source := appSource(t, public)
	for key, said := range box {
		if !words.MatchString(said) {
			t.Errorf("%s: %q - lower-case words only, one space apart", key, said)
		}
		id, button, _ := strings.Cut(key, "|")
		if !strings.HasPrefix(id, "menu-") || !strings.Contains(source, `"`+id+`"`) {
			t.Errorf("%s: no screen has the id %q", key, id)
		}
		if button != "" && !strings.Contains(source, button) {
			t.Errorf("%s: no screen says %q", key, button)
		}
	}
}

// appSource is the browser app's own scripts and pages, Guide's files and tests left out: where a
// screen id or a button's words must still stand.
func appSource(t *testing.T, public string) string {
	t.Helper()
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
	return strings.ReplaceAll(code.String(), "&amp;", "&")
}
