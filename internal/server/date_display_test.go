package server

import (
	"regexp"
	"strings"
	"testing"
)

// TestStage47142DatesDisplayUnambiguously is the static half of 47.14.2 and
// ask 564 (dd/mm/yyyy everywhere): the one shared formatDay helper builds
// "03/02/2026" from the ISO parts in the client's order (never
// toLocaleDateString, which reads month first on a US-locale browser), the
// record list's Date cells and a batch's expiry go through it, and every
// browser date box becomes one that shows and takes that order too.
func TestStage47142DatesDisplayUnambiguously(t *testing.T) {
	app := moduleSource(t, "../../public/app.js")
	body := regexp.MustCompile(`(?s)function formatDay\(value\) \{(.*?)\n\}`).FindStringSubmatch(app)
	if body == nil {
		t.Fatal("public/app.js has no formatDay(value) helper")
	}
	if strings.Contains(body[1], "toLocale") {
		t.Error("formatDay uses a locale formatter - build it from the ISO parts")
	}
	if !strings.Contains(body[1], "`${m[3]}/${m[2]}/${m[1]}`") {
		t.Error("formatDay must read dd/mm/yyyy for a day-first client")
	}
	if !strings.Contains(app, `querySelectorAll('input[type="date"], input[type="datetime-local"]').forEach(enhanceDateInput)`) {
		t.Error("a date box is left to the browser, which draws it in the PC's language")
	}
	batch := regexp.MustCompile(`(?s)function batchCellHTML\(line\) \{(.*?)\n\}`).FindStringSubmatch(app)
	if batch == nil || !strings.Contains(batch[1], "formatDay(expiry)") {
		t.Error("batchCellHTML does not show the expiry through formatDay")
	}
	docs := moduleSource(t, "../../public/view-documents.js")
	if !strings.Contains(docs, "f.fieldtype === 'Date' && val) {") || !strings.Contains(docs, "copyableCell(formatDay(val), val)") {
		t.Error("the record list does not show Date fields through formatDay")
	}
}
