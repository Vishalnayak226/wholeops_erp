package webasset

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A screen calls the shell's functions as window.<name>(...). When the function
// is deleted, the call fails only when somebody presses it: opening a document
// from the search box was dead from 0.25.0 until item 550.2 found it. So every
// name called that way must still be defined in some script.
func TestEveryWindowCallIsDefined(t *testing.T) {
	// The browser's own, plus bridges a phone app or an add-on puts on window.
	browser := map[string]bool{}
	for _, n := range strings.Fields(`addEventListener removeEventListener dispatchEvent setTimeout clearTimeout setInterval
		clearInterval requestAnimationFrame cancelAnimationFrame requestIdleCallback cancelIdleCallback queueMicrotask
		structuredClone open close print stop focus blur alert confirm prompt fetch postMessage scroll scrollTo scrollBy
		matchMedia getComputedStyle getSelection atob btoa createImageBitmap AudioContext webkitAudioContext`) {
		browser[n] = true
	}
	files, err := filepath.Glob(filepath.Join("..", "..", "public", "*"))
	if err != nil || len(files) == 0 {
		t.Fatalf("public/: %d files, %v", len(files), err)
	}
	call := regexp.MustCompile(`\bwindow\.([A-Za-z_$][\w$]*)(?:\?\.)?\(`)
	calledIn := map[string]string{}
	var code strings.Builder
	for _, f := range files {
		ext := filepath.Ext(f)
		if (ext != ".js" && ext != ".mjs" && ext != ".html") || strings.Contains(filepath.Base(f), ".test.") {
			continue
		}
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if Strippable(f) {
			if raw, err = Strip(f, raw); err != nil {
				t.Fatalf("%s: %v", f, err)
			}
		}
		src := string(raw)
		for _, m := range call.FindAllStringSubmatch(src, -1) {
			if calledIn[m[1]] == "" {
				calledIn[m[1]] = filepath.Base(f)
			}
		}
		code.WriteString(call.ReplaceAllString(src, "("))
		code.WriteByte('\n')
	}
	all := code.String()
	defined := map[string]bool{}
	for _, re := range []string{`function\s*\*?\s*([\w$]+)\s*\(`, `(?:const|let|var|class)\s+([\w$]+)`, `window\.([\w$]+)\s*=[^=]`, `\[['"]([\w$]+)['"]\]`} {
		for _, m := range regexp.MustCompile(re).FindAllStringSubmatch(all, -1) {
			defined[m[1]] = true
		}
	}
	name := regexp.MustCompile(`[\w$]+`)
	for _, list := range regexp.MustCompile(`(?:export\s*|Object\.assign\(window,\s*)\{([^}]*)\}`).FindAllStringSubmatch(all, -1) {
		for _, n := range name.FindAllString(list[1], -1) {
			defined[n] = true
		}
	}
	for n, file := range calledIn {
		if !browser[n] && !defined[n] {
			t.Errorf("public/%s calls window.%s(), which no script defines", file, n)
		}
	}
}
