// engines: the live guides Guide walks a person through, step by step (item 648.4).

package engines

import (
	_ "embed"
	"encoding/json"
	"sort"
	"sync"
)

// guide_tours.json holds the guides. A step says what to do, why, where the
// control is ("at") and what proves it was done ("done"): a box filled, a
// window open, a save the server accepted, or the record's own status. A
// press is never proof by itself. "when" is the status a step belongs to.
//
// Two tests keep it true: guide_assistant_test.go here (shape, links, statuses)
// and TestGuideToursPointAtRealControls in internal/webasset (every button, id
// and menu still stands in the app).

//go:embed guide_tours.json
var guideToursJSON []byte

// GuideStep is one instruction.
type GuideStep struct {
	ID   string `json:"id"`
	Do   string `json:"do"`
	Why  string `json:"why,omitempty"`
	Menu string `json:"menu,omitempty"` // when it is on another screen than the guide's
	At   struct {
		CSS    string `json:"css,omitempty"`
		Button string `json:"button,omitempty"`
		Row    string `json:"row,omitempty"`    // a button on the record's own row
		RowCSS string `json:"rowcss,omitempty"` // the same, by selector
	} `json:"at"`
	Done struct {
		See     string   `json:"see,omitempty"`
		Filled  string   `json:"filled,omitempty"`
		Enabled string   `json:"enabled,omitempty"`
		Write   string   `json:"write,omitempty"` // a saved request's path, as a regular expression
		Status  []string `json:"status,omitempty"`
	} `json:"done"`
	When []string `json:"when,omitempty"`
}

// GuidePractice is an exercise on made-up data. It never reaches a record.
type GuidePractice struct {
	Facts [][2]string `json:"facts"`
	Tasks []struct {
		Ask     string `json:"ask"`
		Choices []struct {
			Text string `json:"t"`
			OK   bool   `json:"ok,omitempty"`
			Why  string `json:"why"`
		} `json:"choices"`
	} `json:"tasks"`
}

// GuideTour is one live guide. Its id never changes; a changed step raises
// Version, and a guide someone left half way in an older version starts again.
type GuideTour struct {
	ID       string         `json:"id"`
	Version  int            `json:"version"`
	Title    string         `json:"title"`
	Module   string         `json:"module"`
	Owner    string         `json:"owner"`
	Menu     string         `json:"menu"`
	Doctype  string         `json:"doctype,omitempty"`
	Needs    string         `json:"needs"` // read or create, on Doctype
	Query    string         `json:"query,omitempty"`
	Words    string         `json:"words"`
	Purpose  string         `json:"purpose"`
	Before   string         `json:"before"`
	Result   string         `json:"result"`
	Recover  string         `json:"recover"`
	Replaced string         `json:"replaced_by,omitempty"`
	Steps    []GuideStep    `json:"steps"`
	Related  []string       `json:"related"`
	Practice *GuidePractice `json:"practice,omitempty"`
}

var guideTours = sync.OnceValues(func() ([]GuideTour, error) {
	var out []GuideTour
	err := json.Unmarshal(guideToursJSON, &out)
	return out, err
})

// GuideTours lists the live guides.
func GuideTours() ([]GuideTour, error) { return guideTours() }

// GuideExplained lists the record types with reasons of their own.
func GuideExplained() []string {
	out := make([]string, 0, len(guideExplainers))
	for d := range guideExplainers {
		out = append(out, d)
	}
	sort.Strings(out)
	return out
}
