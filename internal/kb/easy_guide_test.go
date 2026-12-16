// Keeps the Easy Guide complete and easy (ask 558): every entry in the ERP's
// side menu has its line in that module's chapter, every sentence is short
// enough for a 15-year-old, and the chapters open the Help and the user manual.

package kb

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// easyChapters says which chapter explains each menu module. The entries above
// the first module (Home, Guide) are in "Find your way".
var easyChapters = map[string]string{
	"":                     "easy-screens",
	"module-pos":           "easy-selling",
	"module-crm":           "easy-customers",
	"module-fulfillment":   "easy-online-orders",
	"module-procurement":   "easy-buying",
	"module-inventory":     "easy-stock",
	"module-wms":           "easy-warehouse",
	"module-pim":           "easy-products",
	"module-manufacturing": "easy-making",
	"module-finance":       "easy-money",
	"module-hr":            "easy-people",
	"module-reports":       "easy-reports",
	"module-admin":         "easy-settings",
}

func readEasyChapter(t *testing.T, slug string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "kb", "easy-guide", slug+".md"))
	if err != nil {
		t.Fatal(err)
	}
	_, body, err := parseFrontmatter(string(data))
	if err != nil {
		t.Fatal(slug, err)
	}
	return body
}

func TestEasyGuideHasALineForEveryMenuScreen(t *testing.T) {
	page, err := os.ReadFile(filepath.Join("..", "..", "public", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	module, entries := "", 0
	chapters := map[string]string{}
	menu := regexp.MustCompile(`id="(module-[a-z-]+)"|class="menu-item"[^>]*>((?:\s*<[^>]*>)*)\s*([^<]*)`)
	for _, match := range menu.FindAllStringSubmatch(string(page), -1) {
		if match[1] != "" {
			module = match[1]
			continue
		}
		label := strings.TrimSpace(html.UnescapeString(match[3]))
		slug, known := easyChapters[module]
		if !known {
			t.Errorf("menu module %s has no Easy Guide chapter: write docs/kb/easy-guide/easy-<name>.md and add it to easyChapters", module)
			continue
		}
		if chapters[slug] == "" {
			chapters[slug] = readEasyChapter(t, slug)
		}
		entries++
		if !strings.Contains(chapters[slug], "**"+label+"**") {
			t.Errorf("menu entry %q (%s) has no line in docs/kb/easy-guide/%s.md: add a row to its \"Every screen\" table, in easy words", label, module, slug)
		}
	}
	// A changed menu pattern must not pass by finding nothing.
	if entries < 200 {
		t.Fatalf("found only %d menu entries in public/index.html; the pattern no longer fits the menu", entries)
	}
}

func TestEasyGuideStaysEasyToRead(t *testing.T) {
	const longest, average = 21, 8.0
	files, err := filepath.Glob(filepath.Join("..", "..", "docs", "kb", "easy-guide", "*.md"))
	if err != nil || len(files) < 16 {
		t.Fatalf("easy chapters: %d, %v", len(files), err)
	}
	stepField := regexp.MustCompile("(?m)^(```.*|diagram:.*|links:.*|show:.*)$")
	newBlock := regexp.MustCompile(`^\s*([-|#>]|\d+\.\s)`)
	marks := regexp.MustCompile(`\[!\w+\]|\]\([^)]*\)|[*\[\]!|>#]`)
	sentenceEnd := regexp.MustCompile(`[.!?:]["')]*\s+`)
	word := regexp.MustCompile(`[\p{L}\p{N}]`)
	for _, file := range files {
		slug := strings.TrimSuffix(filepath.Base(file), ".md")
		body := readEasyChapter(t, slug)
		if slug != "easy-start" && slug != "easy-screens" && !strings.Contains(body, "\n## Check yourself\n") {
			t.Errorf("%s: no \"Check yourself\" questions at the end", slug)
		}
		// One block is a paragraph, a list line or a table cell; a wrapped line
		// belongs to the block above it.
		var blocks []string
		joined := false
		for _, line := range strings.Split(stepField.ReplaceAllString(body, ""), "\n") {
			switch {
			case strings.TrimSpace(line) == "":
				joined = false
			case strings.HasPrefix(line, "|"):
				blocks = append(blocks, strings.Split(line, "|")...)
				joined = false
			case joined && (!newBlock.MatchString(line) || strings.HasPrefix(line, ">")):
				blocks[len(blocks)-1] += " " + line
			default:
				blocks = append(blocks, line)
				joined = true
			}
		}
		sentences, words := 0, 0
		for _, block := range blocks {
			for _, sentence := range sentenceEnd.Split(marks.ReplaceAllString(block, "")+" ", -1) {
				count := 0
				for _, part := range strings.Fields(sentence) {
					if word.MatchString(part) {
						count++
					}
				}
				if count == 0 {
					continue
				}
				sentences++
				words += count
				if count > longest {
					t.Errorf("%s: a sentence of %d words (at most %d): %q", slug, count, longest, strings.TrimSpace(sentence))
				}
			}
		}
		if sentences == 0 || float64(words)/float64(sentences) > average {
			t.Errorf("%s: %d words in %d sentences; keep the average at %.0f or less", slug, words, sentences, average)
		}
	}
}

func TestEasyGuideOpensHelpAndTheUserManual(t *testing.T) {
	root := filepath.Join("..", "..")
	source := filepath.Join(root, "docs", "kb")
	result, err := Build(source)
	if err != nil {
		t.Fatal(err)
	}
	first := result.Index.Sections[0]
	if first.Name != "Easy Guide" || first.Articles[0].Slug != "easy-start" {
		t.Errorf("Help opens on %s / %s, want Easy Guide / easy-start", first.Name, first.Articles[0].Slug)
	}
	selection := filepath.Join(root, "docs", "governance", "manual-selection.json")
	data, err := os.ReadFile(selection)
	if err != nil {
		t.Fatal(err)
	}
	var chosen ManualSelection
	if err := json.Unmarshal(data, &chosen); err != nil {
		t.Fatal(err)
	}
	var topics []string
	for _, manual := range chosen.Manuals {
		if manual.ID == "user-manual" {
			topics = manual.Topics
		}
	}
	for i, article := range first.Articles {
		if i >= len(topics) || topics[i] != article.Slug {
			t.Errorf("chapter %d of the user manual is not %s: the easy chapters come first, in order", i+1, article.Slug)
		}
	}
	files, err := BuildManuals(result, source, selection, "test")
	if err != nil {
		t.Fatal(err)
	}
	manual := string(files["user-manual.html"])
	for _, broken := range []string{"data-kb-img=", `class="language-steps"`} {
		if strings.Contains(manual, broken) {
			t.Errorf("the printed manual still holds %s: a picture or a step story would not show", broken)
		}
	}
	pictures := regexp.MustCompile(`<img src="\.\./kb/img/([^"]+)"`).FindAllStringSubmatch(manual, -1)
	if len(pictures) == 0 {
		t.Error("the printed manual shows no pictures")
	}
	for _, picture := range pictures {
		if _, err := os.Stat(filepath.Join(source, "img", picture[1])); err != nil {
			t.Error(fmt.Errorf("the printed manual shows a missing picture: %w", err))
		}
	}
}

func TestManualStoryPrintsBoxesAndSteps(t *testing.T) {
	story := manualStory("diagram: PO=Order, GRN=Receipt, STOCK=Stock, BILL=Bill <x>\nlinks: PO>GRN, GRN>STOCK, GRN>BILL\n\n## Receive\nCount the\nbox.\nTip: Count twice.\nshow: PO>GRN, GRN")
	for _, want := range []string{
		`<span class="box">Order</span> → <span class="box">Receipt</span> → <span class="box">Stock</span></p>`,
		`<p class="flow"><span class="box">Receipt</span> → <span class="box">Bill &lt;x&gt;</span></p>`,
		`<li><strong>Receive</strong> <span class="box">Receipt</span><br>Count the box.<br><em>Tip: Count twice.</em></li>`,
	} {
		if !strings.Contains(story, want) {
			t.Errorf("missing %s in\n%s", want, story)
		}
	}
}
