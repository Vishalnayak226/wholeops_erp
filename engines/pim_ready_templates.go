// engines: ready PIM templates, and a file's headings turned into a template.

package engines

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode"

	"wholeops_erp/db"
	"wholeops_erp/internal/formula"
)

// 573.5 (owner, 2026-12-17: "build some template for me"). Each business calls
// its colour or polish by its own name, so a ready template is written with
// words in curly brackets - {color} - and this file puts the business's own
// name there. What it does not keep is left blank, and says so; nothing is
// created. The same words read the headings of a file someone already has.

//go:embed pim_ready_templates.json
var readyTemplatesJSON []byte

type readyTemplate struct {
	Code    string        `json:"code"`
	Side    string        `json:"side"` // export or import
	Name    string        `json:"name"`
	For     string        `json:"for"`
	Site    bool          `json:"site"`    // it needs the website's address
	Compare bool          `json:"compare"` // the marketplace's own file may name columns otherwise
	All     bool          `json:"all"`     // and a column for every property
	Columns [][2]string   `json:"columns"`
	Sample  *TemplateFile `json:"sample"`
}

type readyBook struct {
	Tokens map[string]struct {
		Label string   `json:"label"`
		Names []string `json:"names"`
	} `json:"tokens"`
	Templates []readyTemplate `json:"templates"`
	Words     []struct {
		Is     []string `json:"is"`
		Export string   `json:"export"`
		Import string   `json:"import"`
		First  bool     `json:"first"` // meant before the business's own field of that name
	} `json:"words"`
}

var readTheReadyBook = sync.OnceValues(func() (*readyBook, error) {
	var b readyBook
	if err := json.Unmarshal(readyTemplatesJSON, &b); err != nil {
		return nil, fmt.Errorf("the ready templates do not read: %w", err)
	}
	return &b, nil
})

// ReadyTemplate is one on the list; Columns and Sample only when it is opened.
type ReadyTemplate struct {
	Code    string                `json:"code"`
	Side    string                `json:"side"`
	Name    string                `json:"name"`
	For     string                `json:"for"`
	Count   int                   `json:"count"`
	Site    bool                  `json:"site"`
	Compare bool                  `json:"compare"`
	Added   bool                  `json:"added"`
	Columns []TemplateColumnDraft `json:"columns,omitempty"`
	Sample  *TemplateFile         `json:"sample,omitempty"`
}

// TemplateColumnDraft is a column written for someone to look at and save.
type TemplateColumnDraft struct {
	Header  string `json:"header,omitempty"` // export: the column's heading; import: the file's column
	Target  string `json:"target,omitempty"` // import: what it fills
	Formula string `json:"formula"`
	Need    string `json:"need,omitempty"` // why it is blank
}

func templateDoctype(side string) string {
	if side == "import" {
		return "PIMImportTemplate"
	}
	return "PIMExportTemplate"
}

// ReadyTemplates lists the ready templates of one side.
func ReadyTemplates(tenantID, side string) ([]ReadyTemplate, error) {
	b, err := readTheReadyBook()
	if err != nil {
		return nil, err
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	have := map[string]bool{}
	if err := scanRows(db.DB, fmt.Sprintf(`SELECT UPPER(id), UPPER(COALESCE(data->>'code', '')) FROM %s.documents WHERE doctype = $1 AND deleted_at IS NULL`, schema), func(scan func(...interface{}) error) error {
		var id, code string
		err := scan(&id, &code)
		have[id], have[code] = true, true
		return err
	}, templateDoctype(side)); err != nil {
		return nil, err
	}
	out := []ReadyTemplate{}
	for _, t := range b.Templates {
		if t.Side == side {
			out = append(out, ReadyTemplate{Code: t.Code, Side: t.Side, Name: t.Name, For: t.For, Count: len(t.Columns), Site: t.Site, Compare: t.Compare, Added: have[t.Code]})
		}
	}
	return out, nil
}

// OpenReadyTemplate writes a ready template in the business's own names.
func OpenReadyTemplate(tenantID, role, code, site string) (*ReadyTemplate, error) {
	b, err := readTheReadyBook()
	if err != nil {
		return nil, err
	}
	for _, t := range b.Templates {
		if !strings.EqualFold(t.Code, strings.TrimSpace(code)) {
			continue
		}
		out := &ReadyTemplate{Code: t.Code, Side: t.Side, Name: t.Name, For: t.For, Site: t.Site, Compare: t.Compare, Sample: t.Sample}
		w, err := newTemplateWords(tenantID, role, t.Side, "")
		if err != nil {
			return nil, err
		}
		w.site = websiteAddress(site)
		for _, col := range t.Columns {
			d := TemplateColumnDraft{Header: col[0]}
			if t.Side == "import" {
				d = TemplateColumnDraft{Target: col[0], Formula: col[1]}
				if d.Target, d.Need = w.target(col[0]); d.Target == "" && d.Need == "" {
					d.Need = "This business has no " + col[0]
				}
			} else {
				d.Formula, d.Need = w.fill(col[1])
			}
			out.Columns = append(out.Columns, d)
		}
		if t.All {
			out.Columns = append(out.Columns, w.everything()...)
		}
		out.Count = len(out.Columns)
		return out, nil
	}
	return nil, &ValidationError{Code: "META-0198", SubFor: "Template", Message: fmt.Sprintf("there is no ready template %q", truncateRunes(code, 40))}
}

// websiteAddress is what someone typed, as an address a link can start with.
func websiteAddress(s string) string {
	s = strings.TrimRight(strings.TrimSpace(s), "/")
	if s == "" || strings.ContainsAny(s, "\"{} \t\r\n") {
		return ""
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	return s
}

// templateWords turns the ready book's words into the business's own names.
type templateWords struct {
	book    *readyBook
	catalog *ruleCatalog      // export
	names   map[string]string // export: a name or label, to how a formula writes it
	targets map[string]string // import: a name or label, to what it fills
	site    string
}

func newTemplateWords(tenantID, role, side, channel string) (*templateWords, error) {
	b, err := readTheReadyBook()
	if err != nil {
		return nil, err
	}
	w := &templateWords{book: b, names: map[string]string{}, targets: map[string]string{}}
	put := func(m map[string]string, name, value string) {
		if k := plainWord(name); k != "" && m[k] == "" {
			m[k] = value
		}
	}
	if side != "import" {
		if w.catalog, err = templateCatalog(tenantID, role, channel); err != nil {
			return nil, err
		}
		for _, f := range w.catalog.fields {
			put(w.names, f.Name, writtenName(f.Name))
		}
		for _, f := range w.catalog.fields {
			put(w.names, f.Label, writtenName(f.Name))
		}
		return w, nil
	}
	targets, err := ImportTemplateTargets(tenantID, role, "Item")
	if err != nil {
		return nil, err
	}
	// A colour is an option of the item before it is anything else.
	for _, options := range []bool{true, false} {
		for _, label := range []bool{false, true} {
			for _, f := range targets {
				if strings.HasPrefix(f.Target, optionTarget+":") != options {
					continue
				}
				if label {
					put(w.targets, f.Label, f.Target)
				} else {
					put(w.targets, f.Name, f.Target)
				}
			}
		}
	}
	for _, f := range targets { // a target written out: content:title
		put(w.targets, f.Target, f.Target)
	}
	return w, nil
}

// plainWord is a heading without its case, spaces and signs: "Colour Name*"
// is colourname.
func plainWord(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

var readyToken = regexp.MustCompile(`\{([a-z]+)\}`)

// own is the business's name for a word; "" when it has none.
func (w *templateWords) own(token string) string {
	for _, n := range w.book.Tokens[token].Names {
		if name := w.names[plainWord(n)]; name != "" {
			// The item's own field and the property of the same name.
			if twin := w.names[plainWord(pimNamePrefix+n)]; twin != "" && twin != name {
				return "first(" + name + ", " + twin + ")"
			}
			return name
		}
	}
	return ""
}

var firstOfOne = regexp.MustCompile(`\bfirst\(([^(),]+)\)`)

// fill writes an export formula in the business's own names. A word it does
// not keep is dropped from a list; a formula left with nothing to read comes
// back blank, with what it needs.
func (w *templateWords) fill(text string) (written, need string) {
	if strings.Contains(text, "{site}") {
		if w.site == "" {
			return "", "Needs the website address"
		}
		text = strings.ReplaceAll(text, "{site}", w.site)
	}
	var missing []string
	found := false
	for _, m := range readyToken.FindAllStringSubmatch(text, -1) {
		token := m[0]
		if own := w.own(m[1]); own != "" {
			text, found = strings.ReplaceAll(text, token, own), true
			continue
		}
		if !strings.Contains(text, token) { // dropped already
			continue
		}
		text = strings.ReplaceAll(text, ", "+token, "")
		text = strings.ReplaceAll(text, token+", ", "")
		if strings.Contains(text, token) {
			missing = append(missing, w.book.Tokens[m[1]].Label)
		}
	}
	if len(missing) > 0 && !found {
		return "", "Needs " + strings.Join(missing, ", ")
	}
	text = readyToken.ReplaceAllString(text, "EMPTY")
	text = firstOfOne.ReplaceAllString(text, "$1")
	if _, _, p := compileTemplateFormula(w.catalog, text); p != nil {
		return "", p.Message
	}
	return text, ""
}

// target is what an import column fills.
func (w *templateWords) target(word string) (target, need string) {
	if m := readyToken.FindStringSubmatch(word); m != nil {
		for _, n := range w.book.Tokens[m[1]].Names {
			if t := w.targets[plainWord(n)]; t != "" {
				return t, ""
			}
		}
		return "", "Needs " + w.book.Tokens[m[1]].Label
	}
	return w.targets[plainWord(word)], ""
}

// everything is a column for each property, option and website text, headed so
// the Product sheet takes the file back.
func (w *templateWords) everything() []TemplateColumnDraft {
	var out []TemplateColumnDraft
	for _, f := range w.catalog.fields {
		head := ""
		switch f.source.kind {
		case rulePropertyTarget:
			head = "attr:" + f.source.key
		case "design":
			head = "option:" + f.Name
		case ruleContentTarget:
			head = "content:" + ruleContentLanguage + ":" + f.source.key
		default:
			continue
		}
		out = append(out, TemplateColumnDraft{Header: head, Formula: writtenName(f.Name)})
	}
	return out
}

var headingBracket = regexp.MustCompile(`\s*[\(\[][^\)\]]*[\)\]]`)

// SuggestTemplateColumns writes a template from a file's headings: what it can
// tell from the words, the rest blank.
func SuggestTemplateColumns(tenantID, role, side, channel string, headers []string) ([]TemplateColumnDraft, error) {
	w, err := newTemplateWords(tenantID, role, side, channel)
	if err != nil {
		return nil, err
	}
	return w.suggest(side, headers), nil
}

func (w *templateWords) suggest(side string, headers []string) []TemplateColumnDraft {
	meaning, first := map[string]int{}, map[string]bool{}
	for i, word := range w.book.Words {
		for _, is := range word.Is {
			if k := plainWord(is); k != "" {
				if _, taken := meaning[k]; !taken {
					meaning[k], first[k] = i, word.First
				}
			}
		}
	}
	out := make([]TemplateColumnDraft, len(headers))
	used := map[string]bool{}
	for i, h := range headers {
		out[i].Header = h
		for _, k := range []string{plainWord(h), plainWord(headingBracket.ReplaceAllString(h, ""))} {
			if k == "" {
				continue
			}
			if side == "import" {
				t := ""
				// The business's own name for it comes first, then the word. Not for
				// "Item Name": that field is a pick from a list, the name a file has is not.
				if t = w.targets[k]; t == "" || first[k] {
					if at, ok := meaning[k]; ok {
						t, _ = w.target(w.book.Words[at].Import)
					}
				}
				if t != "" && !used[t] {
					out[i].Target, used[t] = t, true
				}
			} else if name := w.names[k]; name != "" && !first[k] && !strings.HasPrefix(name, "[channel.") {
				out[i].Formula = name
			} else if at, ok := meaning[k]; ok && w.book.Words[at].Export != "" {
				out[i].Formula, _ = w.fill(w.book.Words[at].Export)
			}
			if out[i].Formula != "" || out[i].Target != "" {
				break
			}
		}
	}
	return out
}

// ImportTemplateHelp lists what an import may fill and the functions a
// formula has; what it may read is the file's own columns.
func ImportTemplateHelp(tenantID, role, doctype string) (*TemplateHelp, error) {
	targets, err := ImportTemplateTargets(tenantID, role, doctype)
	if err != nil {
		return nil, err
	}
	return &TemplateHelp{Fields: []RuleField{}, Functions: formula.Functions(), Targets: targets}, nil
}

// readyTemplateCodes is for the checks.
func readyTemplateCodes() []string {
	b, err := readTheReadyBook()
	if err != nil {
		return nil
	}
	var out []string
	for _, t := range b.Templates {
		out = append(out, t.Code)
	}
	sort.Strings(out)
	return out
}
