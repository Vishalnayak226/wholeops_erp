package engines

import (
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
	"wholeops_erp/db"
)

// TestCutText (item 678.1): a cut never ends inside a character, stays within
// its size, and what comes back can be stored.
func TestCutText(t *testing.T) {
	for _, c := range []struct {
		in   string
		max  int
		want string
	}{
		{"short", 60, "short"},
		{"exactly5", 8, "exactly5"},
		{"plain text", 5, "plain"},
		{"ab“cd", 4, "ab"}, // the quote is 3 bytes; 4 would keep two of them
		{"ab“cd", 5, "ab“"},
		{"नमस्ते", 4, "न"},
		{"नमस्ते", 2, ""},
		{"a\x00b", 60, "ab"},
		{"bad\xe2\x80 byte", 60, "bad byte"}, // cut by its caller already
		{"", 5, ""},
	} {
		if got := CutText(c.in, c.max); got != c.want {
			t.Errorf("CutText(%q, %d) = %q, want %q", c.in, c.max, got, c.want)
		}
	}
	long := strings.Repeat("“₹न", 50)
	for max := 0; max < 40; max++ {
		if got := CutText(long, max); len(got) > max || !utf8.ValidString(got) || !strings.HasPrefix(long, got) {
			t.Fatalf("CutText(…, %d) = %q", max, got)
		}
	}
}

// TestCutsThatLeaveTheApp (item 678.1): text sent to the tax portal and to
// Shopify, and the values kept with an edited sale, are cut at a character. An
// e-invoice address loses nothing: what the first line cannot hold goes on in
// the second.
func TestCutsThatLeaveTheApp(t *testing.T) {
	addr := strings.Repeat("a", 99) + "é, MG Road, Bengaluru" // byte 100 is inside the é
	party := irpPartyFrom(PrintStore{Name: "Test 678", Address: addr})
	if party.Addr1 != strings.Repeat("a", 99) || party.Addr1+party.Addr2 != addr {
		t.Errorf("address split = %q + %q", party.Addr1, party.Addr2)
	}
	if short := irpPartyFrom(PrintStore{Address: "12 MG Road"}); short.Addr1 != "12 MG Road" || short.Addr2 != "" {
		t.Errorf("short address = %q + %q", short.Addr1, short.Addr2)
	}
	for max := 1; max < 12; max++ {
		if got := shopifyPlainText("<p>Sa“ree” ₹</p>", max); len(got) > max || !utf8.ValidString(got) {
			t.Errorf("shopifyPlainText(…, %d) = %q", max, got)
		}
	}
	for n := 190; n < 205; n++ {
		if got := editValueText([]string{strings.Repeat("a", n) + "₹₹₹₹"}); !utf8.ValidString(got) {
			t.Errorf("editValueText with %d letters = %q", n, got)
		}
	}
}

// TestBrokenTextIsStillAudited (item 678.1): a settings value cut mid-character
// lost its audit entry at a client on 2026-12-23, and the same text in evidence
// written with a change would have undone the change.
func TestBrokenTextIsStillAudited(t *testing.T) {
	db.InitDB(testConnStr())
	const tenant = "default"
	mark := fmt.Sprintf("TEST-678-%d", time.Now().UnixNano())
	broken := mark + " " + "“"[:2] + ".\x00 end"
	want := mark + " . end"
	stored := func(action string) string {
		t.Helper()
		var details string
		if err := db.DB.QueryRow(`SELECT details FROM tenant_default.audit_logs WHERE action = $1 AND details LIKE $2 || '%'`, action, mark).Scan(&details); err != nil {
			t.Fatalf("%s: no audit row for a text with a broken character: %v", action, err)
		}
		return details
	}

	LogAuditEvent(tenant, "admin", "TEST_678_LOG", "Success", broken)
	if got := stored("TEST_678_LOG"); got != want {
		t.Errorf("audit details = %q, want %q", got, want)
	}

	tx, err := db.DB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := WriteAuditEvidenceTx(tx, "tenant_default", tenant, AuditEvidence{UserID: "admin", Action: "TEST_678_TX", Status: "Success", Details: broken}); err != nil {
		t.Fatalf("evidence with a broken character undoes the change it belongs to: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if got := stored("TEST_678_TX"); got != want {
		t.Errorf("evidence details = %q, want %q", got, want)
	}
}
