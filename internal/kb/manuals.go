// kb: builds the printable user and admin manuals in docs/manuals from the same help topics, so
// there is no second book to edit.

package kb

// Manuals reuse the KB renderer and content. They are repository reading/print
// projections, never additional embedded server assets or independently edited books.
import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path"
	"regexp"
	"strings"
)

type Manual struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Audience string   `json:"audience"`
	Owner    string   `json:"owner"`
	Intro    string   `json:"intro,omitempty"`
	Topics   []string `json:"topics"`
}

type ManualSelection struct {
	SchemaVersion int      `json:"schema_version"`
	Manuals       []Manual `json:"manuals"`
}

// BuildManuals returns HTML filenames relative to docs/manuals. Every selected
// topic must exist exactly once. No approval or verification date is inferred.
func BuildManuals(result *BuildResult, sourceRoot, selectionPath, release string) (map[string][]byte, error) {
	// Keep documentation-only regular expressions out of server package init.
	manualID := regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	manualAttr := regexp.MustCompile(`\b(id|href|src)="([^"]*)"`)
	manualHeading := regexp.MustCompile(`</?h([1-6])\b`)
	manualSteps := regexp.MustCompile(`(?s)<pre><code class="language-steps">(.*?)</code></pre>`)
	manualSourceLink := regexp.MustCompile(`\]\(([^)]+)\)`)
	data, err := os.ReadFile(selectionPath)
	if err != nil {
		return nil, err
	}
	var selection ManualSelection
	if err := json.Unmarshal(data, &selection); err != nil {
		return nil, err
	}
	if selection.SchemaVersion != 1 || len(selection.Manuals) == 0 {
		return nil, fmt.Errorf("manual selection must have schema_version 1 and at least one manual")
	}
	bySlug := map[string]Article{}
	for _, article := range result.Articles {
		bySlug[article.Slug] = article
	}
	files := map[string][]byte{}
	for _, manual := range selection.Manuals {
		if !manualID.MatchString(manual.ID) || manual.Title == "" || manual.Audience == "" || manual.Owner == "" || len(manual.Topics) == 0 {
			return nil, fmt.Errorf("manual needs a safe id, title, audience, owner and topics")
		}
		name := manual.ID + ".html"
		if _, exists := files[name]; exists {
			return nil, fmt.Errorf("duplicate manual %s", manual.ID)
		}
		selected := map[string]bool{}
		for _, slug := range manual.Topics {
			if _, exists := bySlug[slug]; !exists {
				return nil, fmt.Errorf("manual %s: unknown topic %s", manual.ID, slug)
			}
			if selected[slug] {
				return nil, fmt.Errorf("manual %s: repeated topic %s", manual.ID, slug)
			}
			selected[slug] = true
		}
		var out strings.Builder
		out.WriteString("<!doctype html>\n<html lang=\"en\"><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\"><title>" + html.EscapeString(manual.Title) + "</title><style>" + manualCSS + "</style></head><body>\n")
		out.WriteString("<a class=\"skip\" href=\"#manual-content\">Skip to topics</a><header><h1>" + html.EscapeString(manual.Title) + "</h1>\n")
		if manual.Intro != "" {
			out.WriteString("<p class=\"intro\">" + html.EscapeString(manual.Intro) + "</p>\n")
		}
		out.WriteString("<p class=\"provenance\"><strong>Draft reading and print edition.</strong> For: " + html.EscapeString(manual.Audience) + ". Version " + html.EscapeString(strings.TrimSpace(release)) + ". Kept by: " + html.EscapeString(manual.Owner) + ". Made from the help pages inside the ERP; each topic shows the day it was last checked. What is switched on for you may differ: see the <a href=\"../generated/capability-catalog.md\">capability catalog</a>.</p></header>\n<nav aria-label=\"Manual contents\"><h2>Contents</h2>\n")
		// The contents list is split wherever the help section changes, so the
		// easy chapters stand apart from the detailed pages.
		part, section := 0, ""
		for i, slug := range manual.Topics {
			if i == 0 || bySlug[slug].Section != section {
				if i > 0 {
					out.WriteString("</ol>\n")
				}
				part++
				section = bySlug[slug].Section
				out.WriteString(fmt.Sprintf("<h3>Part %d: %s</h3><ol start=\"%d\">\n", part, html.EscapeString(section), i+1))
			}
			out.WriteString("<li><a href=\"#topic-" + slug + "\">" + html.EscapeString(bySlug[slug].Title) + "</a></li>\n")
		}
		out.WriteString("</ol></nav><main id=\"manual-content\">\n")
		for _, slug := range manual.Topics {
			article := bySlug[slug]
			raw, err := os.ReadFile(path.Join(sourceRoot, article.SourcePath))
			if err != nil {
				return nil, err
			}
			// Resolve links outside the KB from their actual authored path. The KB
			// renderer normalizes all Markdown links to /help/<basename>.
			sourceLinks := map[string]string{}
			for _, match := range manualSourceLink.FindAllStringSubmatch(string(raw), -1) {
				u := safeURL(match[1])
				if strings.HasPrefix(articleURL(u), "/help/") {
					sourceLinks[articleURL(u)] = path.Clean(path.Join("../kb", path.Dir(article.SourcePath), u))
				}
			}
			body := manualAttr.ReplaceAllStringFunc(article.HTML, func(attr string) string {
				parts := manualAttr.FindStringSubmatch(attr)
				key, value := parts[1], html.UnescapeString(parts[2])
				switch {
				case key == "id":
					value = slug + "--" + value
				case key == "href" && strings.HasPrefix(value, "#"):
					value = "#" + slug + "--" + strings.TrimPrefix(value, "#")
				case key == "href" && strings.HasPrefix(value, "/help/"):
					dest, anchor, _ := strings.Cut(strings.TrimPrefix(value, "/help/"), "#")
					if selected[dest] {
						value = "#topic-" + dest
						if anchor != "" {
							value = "#" + dest + "--" + anchor
						}
					} else if target, ok := bySlug[dest]; ok {
						value = "../kb/" + target.SourcePath
						if anchor != "" {
							value += "#" + anchor
						}
					} else if original, ok := sourceLinks[value]; ok {
						value = original
					}
				case key == "src" && !strings.Contains(value, ":") && !strings.HasPrefix(value, "/"):
					value = path.Clean(path.Join("../kb", path.Dir(article.SourcePath), value))
				}
				return key + "=\"" + html.EscapeString(value) + "\""
			})
			body = manualHeading.ReplaceAllStringFunc(body, func(tag string) string {
				level := tag[len(tag)-1]
				if level < '6' {
					level++
				}
				return tag[:len(tag)-1] + string(level)
			})
			// In the app a picture loads when it scrolls into view and a step story
			// plays box by box. Paper can do neither: show the picture, and print
			// the story as its boxes and numbered steps.
			body = strings.ReplaceAll(body, "<img data-kb-img=\"", "<img src=\"../kb/img/")
			body = manualSteps.ReplaceAllStringFunc(body, func(block string) string {
				return manualStory(html.UnescapeString(manualSteps.FindStringSubmatch(block)[1]))
			})
			// Wide tables and code blocks remain reachable with a keyboard.
			body = strings.ReplaceAll(body, "<table>", "<table tabindex=\"0\" aria-label=\""+html.EscapeString(article.Title)+" reference table\">")
			body = strings.ReplaceAll(body, "<pre>", "<pre tabindex=\"0\">")
			out.WriteString("<article id=\"topic-" + slug + "\"><p class=\"provenance\"><a href=\"../kb/" + html.EscapeString(article.SourcePath) + "\">Help page</a> · Last checked: " + html.EscapeString(article.LastVerified) + "</p>\n" + body + "</article>\n")
		}
		out.WriteString("</main></body></html>\n")
		files[name] = []byte(out.String())
	}
	return files, nil
}

// manualStory turns a steps block (public/view-help-steps.js has its format)
// into plain HTML: the boxes joined by arrows, then every step with the box it
// is about, its text and its tip.
func manualStory(source string) string {
	label := map[string]string{}
	var links [][2]string
	var steps strings.Builder
	open := false
	title, text, tip, place := "", "", "", ""
	flush := func() {
		if !open {
			return
		}
		steps.WriteString("<li><strong>" + html.EscapeString(title) + "</strong>")
		if place != "" {
			steps.WriteString(" <span class=\"box\">" + html.EscapeString(place) + "</span>")
		}
		steps.WriteString("<br>" + html.EscapeString(text))
		if tip != "" {
			steps.WriteString("<br><em>Tip: " + html.EscapeString(tip) + "</em>")
		}
		steps.WriteString("</li>\n")
	}
	for _, line := range strings.Split(source, "\n") {
		line = strings.TrimSpace(line)
		key, value, _ := strings.Cut(line, ":")
		value = strings.TrimSpace(value)
		switch {
		case line == "":
		case strings.HasPrefix(line, "## "):
			flush()
			open, title, text, tip, place = true, strings.TrimSpace(line[3:]), "", "", ""
		case !open && key == "diagram":
			for _, pair := range strings.Split(value, ",") {
				id, name, named := strings.Cut(strings.TrimSpace(pair), "=")
				if !named {
					name = id
				}
				label[strings.TrimSpace(id)] = strings.TrimSpace(name)
			}
		case !open && key == "links":
			for _, pair := range strings.Split(value, ",") {
				if from, to, ok := strings.Cut(pair, ">"); ok {
					links = append(links, [2]string{strings.TrimSpace(from), strings.TrimSpace(to)})
				}
			}
		case open && key == "show":
			// The last plain box lit is where the step ends up.
			for _, id := range strings.Split(value, ",") {
				if name := label[strings.TrimSpace(id)]; name != "" {
					place = name
				}
			}
		case open && strings.EqualFold(key, "tip"):
			tip = value
		case open:
			text = strings.TrimSpace(text + " " + line)
		}
	}
	flush()
	// Each row of boxes follows the arrows as far as they go; an arrow that
	// branches off starts its own row.
	var flow strings.Builder
	used := make([]bool, len(links))
	for i := range links {
		if used[i] {
			continue
		}
		flow.WriteString("<p class=\"flow\"><span class=\"box\">" + html.EscapeString(label[links[i][0]]) + "</span>")
		for next := i; next >= 0; {
			used[next] = true
			end := links[next][1]
			flow.WriteString(" → <span class=\"box\">" + html.EscapeString(label[end]) + "</span>")
			next = -1
			for j := range links {
				if !used[j] && links[j][0] == end {
					next = j
					break
				}
			}
		}
		flow.WriteString("</p>\n")
	}
	return "<div class=\"story\">" + flow.String() + "<ol>\n" + steps.String() + "</ol></div>"
}

const manualCSS = `:root{color-scheme:light dark;--line:#b8c0cc;--soft:#f3f6fb;--blue:#1d4ed8;--good:#15803d;--care:#b45309}@media (prefers-color-scheme:dark){:root{--line:#4b5563;--soft:#1f2733;--blue:#93b4ff;--good:#6ee7a0;--care:#fbbf6b}}body{font:1.0625rem/1.65 system-ui,sans-serif;max-width:54rem;margin:auto;padding:1.5rem;overflow-wrap:anywhere}h1,h2,h3,h4{line-height:1.25}a{color:var(--blue);text-underline-offset:.18em}a:focus-visible{outline:3px solid currentColor;outline-offset:3px}.skip{position:absolute;left:-99rem}.skip:focus{position:static}.intro{font-size:1.2rem}nav ol{columns:2 18rem}table{border-collapse:collapse;display:block;overflow-x:auto}td,th{border:1px solid var(--line);padding:.45rem .6rem;text-align:left;vertical-align:top}th{background:var(--soft)}pre{overflow:auto;padding:1rem;border:1px solid var(--line)}img{max-width:100%;height:auto;border:1px solid var(--line);border-radius:.4rem}.kb-snap{display:block;margin-block:1rem}.kb-snap-caption{display:block;font-size:.9rem}article{margin-block:3rem;border-top:3px solid var(--blue);padding-top:1rem}.provenance{font-size:.85rem}.kb-anchor{display:none}blockquote,.kb-admonition,.story{background:var(--soft);border-left:4px solid var(--blue);border-radius:.3rem;margin:1rem 0;padding:.6rem 1rem}.kb-admonition-tip{border-color:var(--good)}.kb-admonition-warning,.kb-admonition-important{border-color:var(--care)}.kb-admonition-title{font-weight:700;margin:0}.box{display:inline-block;border:2px solid var(--blue);border-radius:.4rem;padding:.05rem .55rem;font-size:.95rem}.story li{margin-block:.6rem}@media print{:root{--line:#888;--soft:#fff;--blue:#000;--good:#000;--care:#000}body{font-size:10.5pt;max-width:none;color:#000;background:#fff}article{break-before:page}h2,h3,h4{break-after:avoid}table{display:table;font-size:9pt}tr,img,.story li,.kb-admonition{break-inside:avoid}pre{white-space:pre-wrap;overflow-wrap:anywhere}.skip{display:none}}`
