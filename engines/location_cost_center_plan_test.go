// The ledger posting's cost-center lookup keeps its plan (item 553.6): same
// answers as before, no wait for a second connection, and a bounded number of
// kept statements.

package engines

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
	"wholeops_erp/db"
)

func TestPostingDimensionLookupKeepsItsPlan(t *testing.T) {
	db.InitDB(testConnStr())
	schema, err := db.GetTenantSchema("default")
	if err != nil {
		t.Fatal(err)
	}
	tag := fmt.Sprintf("T553%d", time.Now().UnixNano()%1_000_000_000)
	t.Cleanup(func() { _, _ = db.DB.Exec("DELETE FROM "+schema+".documents WHERE id LIKE $1", tag+"%") })
	put := func(id, doctype, status string, data map[string]string) {
		t.Helper()
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec(`INSERT INTO `+schema+`.documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, $4, 'system')
			ON CONFLICT (id) DO UPDATE SET data = EXCLUDED.data, status = EXCLUDED.status`, id, doctype, raw, status); err != nil {
			t.Fatalf("save %s %s: %v", doctype, id, err)
		}
	}
	store, cc1, cc2, bill := tag+"-S", tag+"-C1", tag+"-C2", tag+"-B"
	put(cc1, "CostCenter", "Active", map[string]string{"name": tag + " one"})
	put(cc2, "CostCenter", "Active", map[string]string{"name": tag + " two"})
	put(store, "Location", "Active", map[string]string{"code": store, "name": store, "cost_center": cc1})
	put(bill, "POSCart", "Completed", map[string]string{"location": store})

	// inTx runs fn the way a posting does: the client's search path first.
	inTx := func(fn func(tx *sql.Tx)) {
		t.Helper()
		tx, err := db.DB.Begin()
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		if err := db.SetSearchPath(tx, schema); err != nil {
			t.Fatal(err)
		}
		fn(tx)
	}
	want := func(when, cc string) {
		t.Helper()
		inTx(func(tx *sql.Tx) {
			if got := postingDimensionsTx(tx, schema, bill).CostCenter; got != cc {
				t.Errorf("%s: cost center %q, want %q", when, got, cc)
			}
		})
	}
	ready := func() bool {
		dimensionStmts.Lock()
		defer dimensionStmts.Unlock()
		e := dimensionStmts.bySchema[schema]
		return e != nil && e.owner == db.DB && e.stmt != nil
	}

	// A running server has read the client's statement timeout already (settings
	// are cached, and SetSearchPath reads that one); start from that state.
	inTx(func(*sql.Tx) {})

	// With one connection in all, and the posting holding it, the lookup must
	// answer at once and leave the preparing for later.
	db.DB.SetMaxOpenConns(1)
	t.Cleanup(func() { db.InitDB(testConnStr()) }) // a fresh pool at its normal size
	done := make(chan struct{})
	go func() {
		defer close(done)
		want("first posting, no spare connection", cc1)
	}()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("the posting waited for a second connection")
	}
	for i := 0; i < 100 && !ready(); i++ {
		time.Sleep(50 * time.Millisecond)
	}
	if !ready() {
		t.Fatal("the lookup was not prepared after the first posting")
	}

	// Still on that one connection: after a few postings Postgres keeps one plan.
	for i := 0; i < 8; i++ {
		want("prepared", cc1)
	}
	var generic int
	if err := db.DB.QueryRow(`SELECT COALESCE(sum(generic_plans), 0) FROM pg_prepared_statements
		WHERE statement LIKE '%loc1 AS%' AND statement LIKE '%' || $1 || '.documents%'`, schema).Scan(&generic); err != nil {
		t.Fatal(err)
	}
	if generic == 0 {
		t.Error("the kept plan was never used")
	}

	// A kept plan is not a kept answer.
	put(store, "Location", "Active", map[string]string{"code": store, "name": store, "cost_center": cc2})
	want("after the store's cost center changed", cc2)
	put(cc2, "CostCenter", "Inactive", map[string]string{"name": tag + " two"})
	want("after the cost center went Inactive", "")

	// A statement that fails costs the posting nothing and is dropped.
	dimensionStmts.Lock()
	broken := dimensionStmts.bySchema[schema].stmt
	dimensionStmts.Unlock()
	other, err := sql.Open("postgres", testConnStr())
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	foreign, err := other.Prepare("SELECT $1::text, '', ''")
	if err != nil {
		t.Fatal(err)
	}
	dimensionStmts.Lock()
	dimensionStmts.bySchema[schema].stmt = foreign
	dimensionStmts.Unlock()
	broken.Close()
	put(cc2, "CostCenter", "Active", map[string]string{"name": tag + " two"})
	want("with a statement that cannot run", cc2)
	dimensionStmts.Lock()
	e := dimensionStmts.bySchema[schema]
	dimensionStmts.Unlock()
	if e != nil && e.stmt == foreign {
		t.Error("the failed statement was kept")
	}
}

func TestPostingDimensionStatementsAreBounded(t *testing.T) {
	db.InitDB(testConnStr())
	dimensionStmts.Lock()
	saved := dimensionStmts.bySchema
	dimensionStmts.bySchema = map[string]*dimensionStmt{}
	for i := 0; i < maxDimensionStmts; i++ {
		dimensionStmts.bySchema[fmt.Sprintf("t553_%d", i)] = &dimensionStmt{owner: db.DB, query: "SELECT 1", usedAt: time.Now()}
	}
	dimensionStmts.Unlock()
	t.Cleanup(func() {
		dimensionStmts.Lock()
		dimensionStmts.bySchema = saved
		dimensionStmts.Unlock()
	})
	has := func(schema string) (bool, int) {
		dimensionStmts.Lock()
		defer dimensionStmts.Unlock()
		_, ok := dimensionStmts.bySchema[schema]
		return ok, len(dimensionStmts.bySchema)
	}

	dimensionStmtFor("t553_new", "SELECT 2")
	if ok, n := has("t553_new"); ok || n != maxDimensionStmts {
		t.Errorf("with %d busy clients one more got a statement (kept %v, %d in all)", maxDimensionStmts, ok, n)
	}
	dimensionStmts.Lock()
	dimensionStmts.bySchema["t553_3"].usedAt = time.Now().Add(-2 * dimensionStmtIdle)
	dimensionStmts.Unlock()
	dimensionStmtFor("t553_new", "SELECT 2")
	if ok, n := has("t553_new"); !ok || n != maxDimensionStmts {
		t.Errorf("a quiet client's place was not reused (kept %v, %d in all)", ok, n)
	}
	if ok, _ := has("t553_3"); ok {
		t.Error("the quiet client's statement was kept")
	}
}

// The lookup must run after the posting sets its search path: Postgres drops a
// kept plan whenever the path differs from the one it was made under.
func TestPostingSetsSearchPathBeforeTheLookup(t *testing.T) {
	src, err := os.ReadFile("finance.go")
	if err != nil {
		t.Fatal(err)
	}
	_, body, _ := strings.Cut(string(src), "func PostDoubleEntryTx(")
	path, lookup := strings.Index(body, "db.SetSearchPath(tx, schema)"), strings.Index(body, "postingDimensionsTx(tx, schema, docID)")
	if path < 0 || lookup < 0 || lookup < path {
		t.Errorf("PostDoubleEntryTx looks up the cost center before it sets the search path (%d, %d)", lookup, path)
	}
}
