// Checks that the embedded help keeps one copy of each heading (591.1, 591.2):
// index.json stores none and the server reads them back from each article, and
// no article stores the "Copy link" mark the help page draws.

package kb

import (
	"strings"
	"testing"
)

func TestIndexHeadingsReadBackFromArticles(t *testing.T) {
	raw, err := contentFS.ReadFile("content/index.json")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"headings"`) {
		t.Fatal(`content/index.json stores headings again; each article's HTML holds them and load() reads them back (591.1)`)
	}
	index, err := ContentIndex()
	if err != nil {
		t.Fatal(err)
	}
	withHeadings := 0
	for _, section := range index.Sections {
		for _, article := range section.Articles {
			_, body, err := ArticleHTML(article.Slug)
			if err != nil {
				t.Fatalf("%s: %v", article.Slug, err)
			}
			want := extractHeadings(body)
			if len(article.Headings) != len(want) {
				t.Errorf("%s: the index serves %d headings, its HTML has %d", article.Slug, len(article.Headings), len(want))
				continue
			}
			for i := range want {
				if article.Headings[i] != want[i] {
					t.Errorf("%s: heading %d is %+v, its HTML has %+v", article.Slug, i, article.Headings[i], want[i])
				}
			}
			if len(want) > 0 {
				withHeadings++
			}
			if strings.Contains(body, `class="kb-anchor"`) {
				t.Errorf(`%s stores a "Copy link" mark; view-help.js draws it on each heading (591.2)`, article.Slug)
			}
		}
	}
	if withHeadings == 0 {
		t.Fatal("no article serves any heading, so the help sidebar and contents would be empty")
	}
}
