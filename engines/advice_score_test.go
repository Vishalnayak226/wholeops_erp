// Tests for the advice score (647.6): each kind of advice is counted as taken or
// ignored, right or wrong, and advice people keep refusing is shown less.

package engines

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"wholeops_erp/db"
)

func TestAdviceIsScoredAndShownLess(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, schema := uniqueLifecycleTenant(t)
	defer dropLifecycleTenant(tenantID, schema)
	if _, err := ProvisionTenantSchema(tenantID, schema, "0.1.0-test"); err != nil {
		t.Fatalf("ProvisionTenantSchema: %v", err)
	}
	exec := func(q string, args ...interface{}) {
		t.Helper()
		if _, err := db.DB.Exec(q, args...); err != nil {
			t.Fatalf("%s: %v", leftN(q, 80), err)
		}
	}
	insert := func(id, doctype, status string, daysAgo int, data map[string]interface{}) {
		t.Helper()
		raw, _ := json.Marshal(data)
		exec("INSERT INTO "+schema+".documents (id, doctype, data, status, created_by, created_at, updated_at) VALUES ($1, $2, $3, $4, 'system', now() - make_interval(days => $5), now() - make_interval(days => $5))",
			id, doctype, raw, status, daysAgo)
	}
	today := BusinessToday()
	at := func(daysAgo int) string { return time.Now().AddDate(0, 0, -daysAgo).UTC().Format(time.RFC3339) }
	insert("LOC-A1", "Location", "Active", 300, map[string]interface{}{"code": "A1", "name": "Store A1", "type": "Store"})

	line := func(id, sku, status string, created, decided int, extra map[string]interface{}) {
		d := map[string]interface{}{"source": "Reorder", "sku": sku, "location": "A1", "action": ProposalPurchase, "suggested_qty": 10}
		if decided >= 0 {
			d["decided_at"] = at(decided)
		}
		for k, v := range extra {
			d[k] = v
		}
		insert(id, "SupplyProposal", status, created, d)
	}
	sale := func(sku string, daysAgo int, qty float64) {
		exec("INSERT INTO "+schema+".planning_demand_daily (day, sku, location_code, sales) VALUES ($1::date, $2, 'LOC-A1', $3)", dayPlus(today, -daysAgo), sku, qty)
	}
	stock := func(sku string, daysAgo int, available float64) {
		exec("INSERT INTO "+schema+".inventory_daily_position (day, sku, location_code, on_hand, available, source) VALUES ($1::date, $2, 'A1', $3, $3, 'test')", dayPlus(today, -daysAgo), sku, available)
	}
	// Taken: half of it sold is right, too little is wrong, and a young one waits.
	line("SP-RIGHT", "S-RIGHT", ProposalConverted, 101, 100, map[string]interface{}{"approved_qty": 8})
	sale("S-RIGHT", 90, 4)
	line("SP-WRONG", "S-WRONG", ProposalConverted, 101, 100, nil)
	sale("S-WRONG", 90, 4)
	sale("S-WRONG", 20, 90) // after the 60 days: not its doing
	line("SP-EARLY", "S-EARLY", ProposalConverted, 11, 10, nil)
	// Refused: it ran out (the advice was right), or it never did.
	line("SP-OUT", "S-OUT", ProposalRejected, 101, 100, nil)
	stock("S-OUT", 80, 0)
	line("SP-FINE", "S-FINE", ProposalRejected, 101, 100, nil)
	stock("S-FINE", 80, 12)
	// A later run no longer needed it: nobody ignored it.
	line("SP-GONE", "S-GONE", ProposalRejected, 101, 100, map[string]interface{}{"reason": "Not needed in run R1"})
	// Turned down three times, and offered again next to a line nobody refused.
	for i := 0; i < 3; i++ {
		line(fmt.Sprintf("SP-NO%d", i), "S-NO", ProposalRejected, 50-10*i, 49-10*i, nil)
	}
	line("SP-NEW", "S-NEW", ProposalOpen, 2, -1, nil)
	line("SP-AGAIN", "S-NO", ProposalOpen, 1, -1, map[string]interface{}{"location": "LOC-A1"})
	sale("S-DAY", 0, 1) // the history reaches today

	run := func(from string) map[string]map[string]interface{} {
		t.Helper()
		rows, err := adviceScoreReport(tenantID, map[string]string{"from": from})
		if err != nil {
			t.Fatalf("adviceScoreReport: %v", err)
		}
		out := map[string]map[string]interface{}{}
		for _, r := range rows {
			out[r["advice"].(string)] = r
		}
		return out
	}
	want := func(name string, r map[string]interface{}, shown, waiting, taken, ignored, right, wrong, early int, less string) {
		t.Helper()
		if r == nil || r["shown"] != shown || r["waiting"] != waiting || r["taken"] != taken || r["ignored"] != ignored || r["right"] != right ||
			r["wrong"] != wrong || r["early"] != early || r["less"] != less {
			t.Errorf("%s: want shown %d, waiting %d, taken %d, ignored %d, right %d, wrong %d, early %d, less %q; got %v", name, shown, waiting, taken, ignored, right, wrong, early, less, r)
		}
	}

	t.Run("reorder lines", func(t *testing.T) {
		want("Buy", run("")["Buy"], 10, 2, 3, 5, 2, 2, 4, "1 put last")
		if got := run("")["Buy"]["right_pct"]; got != "50%" {
			t.Errorf("right %%: %v", got)
		}
		list, err := ListSupplyProposals(tenantID, "", ProposalOpen)
		if err != nil || len(list) != 2 {
			t.Fatalf("open lines: %v, %+v", err, list)
		}
		if list[0].Sku != "S-NEW" || list[0].Doubts != 0 || list[1].Sku != "S-NO" || list[1].Doubts != 3 {
			t.Errorf("the refused item goes last with its count, though it is newer: %+v", list)
		}
		// Taken again and not wrong: the count starts over.
		line("SP-YES", "S-NO", ProposalConverted, 6, 5, nil)
		if list, _ = ListSupplyProposals(tenantID, "", ProposalOpen); len(list) != 2 || list[0].Sku != "S-NO" || list[0].Doubts != 0 {
			t.Errorf("a line taken since clears the count: %+v", list)
		}
		cases, err := adviceScoreCases(tenantID, "Buy", nil)
		if err != nil || len(cases) != 11 || cases[0]["record_doctype"] != "SupplyProposal" || cases[0]["record_id"] != "SP-AGAIN" || cases[0]["answer"] != adviceWaiting {
			t.Errorf("drill-down, newest first: %v, %d rows, %v", err, len(cases), cases)
		}
	})

	t.Run("markdown drafts", func(t *testing.T) {
		plan := func(id, status string, daysAgo int, items string, start, end int) {
			insert(id, "MarkdownPlan", status, daysAgo, map[string]interface{}{"name": id, "source": AgedMarkdownSource, "items": items, "stores": "LOC-A1", "percent_off": 20,
				"start_date": dayPlus(today, -start), "end_date": dayPlus(today, -end), "status": status})
		}
		plan("MD-GOOD", "Completed", 60, "M-GOOD", 40, 31)
		sale("M-GOOD", 45, 1)
		sale("M-GOOD", 35, 3)
		plan("MD-BAD", "Completed", 60, "M-BAD", 40, 31)
		sale("M-BAD", 45, 3)
		sale("M-BAD", 35, 1)
		plan("MD-NO1", MarkdownCancelled, 20, "M-NO, M-OTHER", 19, 5)
		want("Markdown", run("")["Markdown"], 3, 0, 2, 1, 1, 1, 1, "")
		if no, err := markdownDoubts(schema); err != nil || len(no) != 0 {
			t.Errorf("one cancellation is no pattern: %v, %v", err, no)
		}
		plan("MD-NO2", MarkdownCancelled, 10, "M-NO", 9, 1)
		no, err := markdownDoubts(schema)
		if err != nil || len(no) != 1 || !no[adviceKey("A1", "M-NO", "")] {
			t.Errorf("cancelled twice: left out of the next drafts: %v, %v", err, no)
		}
		if got := run("")["Markdown"]["less"]; got != "1 left out" {
			t.Errorf("less: %v", got)
		}
	})

	t.Run("an item cancelled twice is left out of the next drafts", func(t *testing.T) {
		insert("IT-NO", "Item", "Active", 400, map[string]interface{}{"code": "M-NO", "category": "Tees"})
		insert("SLE-NO", "StockLedgerEntry", "Submitted", 200, map[string]interface{}{"warehouse_id": "A1", "item_id": "M-NO", "qty": 40, "voucher_type": "GRN"})
		exec("INSERT INTO " + schema + ".inventory_availability (sku, location_code, on_hand, available) VALUES ('M-NO', 'A1', 40, 40)")
		res, err := DraftAgedStockMarkdowns(tenantID, "system", StoreAccess{Home: "A1", Stores: map[string]bool{"A1": true}})
		if err != nil || res.Refused != 1 || len(res.Drafts) != 0 {
			t.Errorf("want it counted as refused and not drafted: %v, %+v", err, res)
		}
	})

	t.Run("save warnings", func(t *testing.T) {
		ask := func(user, doctype, field string) string {
			t.Helper()
			id, err := RecordUnusualWarnings(tenantID, user, doctype, "D1", []UnusualValue{{Field: field}, {Field: field, Line: 2}})
			if err != nil || id == "" {
				t.Fatalf("RecordUnusualWarnings: %q, %v", id, err)
			}
			return id
		}
		answer := func(user, id string, saved bool) {
			t.Helper()
			if err := AnswerUnusualWarnings(tenantID, user, id, saved); err != nil {
				t.Fatalf("AnswerUnusualWarnings: %v", err)
			}
		}
		if id, err := RecordUnusualWarnings(tenantID, "u1", "GRN", "", nil); id != "" || err != nil {
			t.Errorf("no warning, nothing kept: %q, %v", id, err)
		}
		mine := ask("u1", "GRN", "qty")
		answer("u2", mine, true) // another person's answer changes nothing
		answer("u1", mine, false)
		answer("u1", mine, true) // and an answer is given once
		want("GRN qty", run("")[warningKind("GRN", "qty")], 1, 0, 1, 0, 1, 0, 0, "")

		for i := 0; i < unusualQuietAnswers; i++ {
			answer("u3", ask("u3", "PurchaseOrder", "rate"), true)
			answer("u3", ask("u3", "VendorInvoice", "amount"), true)
			answer("u3", ask("u3", "JournalVoucher", "account_code"), i%2 == 0)
		}
		quiet, err := quietUnusual(schema, "")
		if err != nil || len(quiet) != 1 || !quiet["PurchaseOrder rate"] {
			t.Errorf("only the PO rate goes quiet: never a bill entered twice, nor one people act on: %v, %v", err, quiet)
		}
		want("PO rate", run("")[warningKind("PurchaseOrder", "rate")], unusualQuietAnswers, 0, 0, unusualQuietAnswers, 0, unusualQuietAnswers, 0, "Yes")

		// A quiet rate still warns when it is far enough out; qty is as before.
		for i := 0; i < 6; i++ {
			insert(fmt.Sprintf("AS-PO%d", i), "PurchaseOrder", "Approved", 10+i, map[string]interface{}{"vendor": "V1",
				"items": []map[string]interface{}{{"sku": "W-TEE", "qty": 20 + i, "rate": 100 + i}}})
		}
		fields := func(qty, rate float64) string {
			t.Helper()
			out, err := CheckUnusualValues(tenantID, "u3", "PurchaseOrder", "", map[string]interface{}{"vendor": "V1",
				"items": []interface{}{map[string]interface{}{"sku": "W-TEE", "qty": qty, "rate": rate}}})
			if err != nil {
				t.Fatalf("CheckUnusualValues: %v", err)
			}
			s := ""
			for _, w := range out {
				s += w.Field + " "
			}
			return s
		}
		if got := fields(100, 400); got != "qty " {
			t.Errorf("four times the rate is quiet, four times the qty is not: %q", got)
		}
		if got := fields(20, 5000); got != "rate " {
			t.Errorf("fifty times the rate still warns: %q", got)
		}
	})
}
