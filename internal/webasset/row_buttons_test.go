package webasset

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A list row shows its next step as a button and keeps the rest behind "⋯"
// (rowActions() in public/row-actions.js, item 659.1). Rows that drew every
// action as its own button stacked five deep and pushed the list off the page.
// So one table cell may write at most two buttons itself.
func TestListRowsKeepExtraActionsInTheMenu(t *testing.T) {
	// Cells that name three or four buttons but show one or two at a time,
	// because each belongs to another status. This list may only shrink.
	byStatus := map[string]int{
		"print-template-studio.js":        1,
		"view-admin.js":                   1,
		"view-data-quality.js":            1,
		"view-finance.js":                 1,
		"view-integration-credentials.js": 1,
		"view-inventory-erp.js":           1,
		"view-oms-steps.js":               1,
		"view-oms.js":                     2,
		"view-pim-stewardship.js":         1,
		"view-procurement.js":             2,
		"view-security-notify.js":         1,
		"view-tds-returns.js":             1,
	}
	files, err := filepath.Glob(filepath.Join("..", "..", "public", "*.js"))
	if err != nil || len(files) == 0 {
		t.Fatalf("public/: %d files, %v", len(files), err)
	}
	cell := regexp.MustCompile(`<td\b`)
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src, name := string(raw), filepath.Base(f)
		var crowded []int
		starts := cell.FindAllStringIndex(src, -1)
		for i, at := range starts {
			body := src[at[1]:]
			if i+1 < len(starts) {
				body = src[at[1]:starts[i+1][0]]
			}
			end := strings.Index(body, "</td>")
			if end >= 0 && strings.Count(body[:end], "<button") > 2 {
				crowded = append(crowded, strings.Count(src[:at[0]], "\n")+1)
			}
		}
		if len(crowded) > byStatus[name] {
			t.Errorf("%s: cells at lines %v write more than two buttons (%d allowed): use rowActions() from row-actions.js", name, crowded, byStatus[name])
		}
		if len(crowded) < byStatus[name] {
			t.Errorf("%s: %d crowded cells left, %d allowed: lower its number here", name, len(crowded), byStatus[name])
		}
	}
}

// The Clients list keeps what needs a look (status, errors, backup) in its
// first columns: the pinned buttons cover the last ones on a laptop, and hid
// Backup and Errors there (item 668.1).
func TestClientsListLeadsWithHealth(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "public", "view-control-panel.js"))
	if err != nil {
		t.Fatal(err)
	}
	at := -1
	for _, head := range []string{"<th>Client</th>", "<th>Status</th>", ">Errors (24h)</th>", "<th>Backup</th>", "<th>Last activity</th>", "<th>Address</th>"} {
		i := strings.Index(string(raw), head)
		if i <= at {
			t.Fatalf("%s is missing or out of order", head)
		}
		at = i
	}
}
