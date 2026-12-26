package engines

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// strictOwners gives a test client the first client's rule that a record's
// owner is one of its users. A record the CRM made under a made-up name was
// refused there and nowhere else (ask 663): no referral or campaign coupon.
// Like the first client it has a 'system' user; people are the test's own.
func (e *crmTestEnv) strictOwners(people ...string) {
	e.t.Helper()
	for _, id := range append(people, "system", "test") {
		e.exec(`INSERT INTO {s}.users (id, username, password_hash, role, status, location_code) VALUES ($1, $2, 'x', $3, 'Active', 'HO') ON CONFLICT DO NOTHING`, id, id, RoleSuperAdmin)
	}
	e.exec(`ALTER TABLE {s}.documents ADD CONSTRAINT strict_owner FOREIGN KEY (created_by) REFERENCES {s}.users(id) NOT VALID`)
}

var (
	documentInsert = regexp.MustCompile(`(?is)INSERT INTO \S+\.documents\s*\(([^)]*)\)\s*VALUES\s*\(([^` + "`" + `]*)`)
	quotedOwner    = regexp.MustCompile(`^'([^']*)'\)?`)
)

// madeUpOwner is the fixed created_by a source text writes on a record when it
// is not 'system', the one user every client has; blank when there is none.
func madeUpOwner(src string) string {
	for _, m := range documentInsert.FindAllStringSubmatch(src, -1) {
		at := -1
		for i, c := range strings.Split(m[1], ",") {
			if strings.TrimSpace(c) == "created_by" {
				at = i
			}
		}
		depth, quoted, col, from := 0, false, 0, 0
		for i, r := range m[2] + "," {
			switch {
			case r == '\'':
				quoted = !quoted
			case quoted:
			case r == '(':
				depth++
			case r == ')' && depth > 0:
				depth--
			case (r == ',' || r == ')') && depth == 0:
				if col == at {
					if q := quotedOwner.FindStringSubmatch(strings.TrimSpace(m[2][from:i])); q != nil && q[1] != "system" {
						return q[1]
					}
				}
				col, from = col+1, i+1
			}
		}
	}
	return ""
}

// TestNoRecordHasAMadeUpOwner: the first client refuses a record whose
// created_by is not one of its users, so a job writes ownerSQL(...) and never
// a name of its own.
func TestNoRecordHasAMadeUpOwner(t *testing.T) {
	for src, want := range map[string]string{
		"INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, 'Voucher', $2, 'Active', 'crm')":                                       "crm",
		"INSERT INTO %s.documents (id, doctype, data, created_by, status) VALUES ($1, 'Item', jsonb_build_object('a', 'b, c'), 'job', 'Active') ON CONFLICT": "job",
		"INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, 'Voucher', $2, 'Active', 'system')":                                    "",
		"INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, 'Voucher', $2, 'Active', %s)":                                          "",
	} {
		if got := madeUpOwner(src); got != want {
			t.Fatalf("the check reads %q as %q, want %q", src, got, want)
		}
	}
	seen := 0
	for _, dir := range []string{".", "../internal/server"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			seen += len(documentInsert.FindAllString(string(src), -1))
			if who := madeUpOwner(string(src)); who != "" {
				t.Errorf("%s: a record is owned by '%s', which is not a user: write ownerSQL(schema, \"'%s'\")", f, who, who)
			}
		}
	}
	if seen < 50 {
		t.Fatalf("only %d record inserts read: the check has gone blind", seen)
	}
}
