package server

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// 439.1: a record type with no form fields can never be saved on the generic
// form (META-0196 "This form is not configured"), so it must be on
// madeOnOwnScreen, which takes New off its list. AddonInstall (370.18) was
// missed and offered a blank New form.
func TestRecordTypesWithoutFieldsAreMadeOnOwnScreen(t *testing.T) {
	db.InitDB(testConnStr())
	rows, err := db.DB.Query(`SELECT m.name FROM tenant_default.doctype_meta m
		WHERE NOT EXISTS (SELECT 1 FROM tenant_default.doctype_fields f WHERE f.doctype_name = m.name)
		ORDER BY 1`)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()
	own := map[string]bool{}
	for _, d := range madeOnOwnScreen {
		own[d] = true
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan: %v", err)
		}
		if !own[name] {
			t.Errorf("%s has no form fields but is not in madeOnOwnScreen, so its list offers a New that cannot save", name)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
}

// 628.14: a record type whose plain save is refused because it is made on its
// own page must be on madeOnOwnScreen too, or Setup's list offers a New that
// always fails (Workflow, WorkflowTask and PIMValueRule did, from 556.5/556.6).
func TestRecordTypesSavedOnlyOnTheirPageAreMadeOnOwnScreen(t *testing.T) {
	own := map[string]bool{}
	for _, d := range madeOnOwnScreen {
		own[d] = true
	}
	for _, d := range []string{engines.WorkflowDoctype, engines.WorkflowTaskDoctype, engines.PIMValueRuleDoctype} {
		err := engines.ValidateParityFoundationDocument("default", d, map[string]interface{}{"name": "x"})
		if err == nil || !strings.Contains(err.Error(), "are made on") {
			t.Errorf("%s: a plain save should be refused as made on its own page, got %v", d, err)
		}
		if !own[d] {
			t.Errorf("%s is saved only on its own page but is not in madeOnOwnScreen, so Setup's list offers a New that always fails", d)
		}
	}
}

// 628.14: canCreateDoctype is false for every type on madeOnOwnScreen (it is
// Setup's New), so a page that makes one must ask canDo('create', ...). The
// OMS Raise claim and Carrier claim buttons asked canCreateDoctype('CarrierClaim')
// and were hidden from everyone.
func TestOwnScreenPagesDoNotHideTheirOwnNew(t *testing.T) {
	var files []string
	_ = filepath.WalkDir("../../public", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".js") && !strings.HasSuffix(p, ".test.mjs") {
			files = append(files, p)
		}
		return nil
	})
	if len(files) < 20 {
		t.Fatalf("found only %d scripts under public/", len(files))
	}
	for _, f := range files {
		body, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range madeOnOwnScreen {
			if regexp.MustCompile(`canCreateDoctype\(\s*['"]` + regexp.QuoteMeta(d) + `['"]\s*\)`).Match(body) {
				t.Errorf("%s asks canCreateDoctype('%s'), which is always false for a type made on its own screen: use canDo('create', '%s')", filepath.ToSlash(f), d, d)
			}
		}
	}
}
