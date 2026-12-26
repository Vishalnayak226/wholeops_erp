package engines

import (
	"strings"
	"sync"
	"testing"

	"wholeops_erp/db"
)

// 646.11 (BR-15): a stock piece the business keeps for its own use. The tests
// check that it leaves saleable stock once, at its own cost, into the store's
// expense or a Draft asset; that an order, a hold or a sale wins over it; and
// that bringing it back undoes all of it.

type ownUse struct {
	*mc1481
	dept string
}

func newOwnUse(t *testing.T) *ownUse {
	o := &ownUse{mc1481: newMC1481(t)}
	o.dept = o.id("DEPT")
	o.doc(o.dept, "Department", "Active", map[string]interface{}{"code": o.dept, "name": o.dept})
	return o
}

func (o *ownUse) request(use, sku string, qty int, serials ...string) (string, error) {
	o.t.Helper()
	id, _, err := CreateMaterialRequest(o.tenant, MaterialRequestInput{Location: o.loc, Department: o.dept, Purpose: "Staff handheld", UseAs: use,
		Lines: []MaterialRequestLine{{SKU: sku, Qty: qty, Serials: serials}}}, "cashier1", "Super Admin")
	if id != "" {
		o.docs = append(o.docs, id)
	}
	return id, err
}

func (o *ownUse) mustRequest(use, sku string, qty int, serials ...string) string {
	o.t.Helper()
	id, err := o.request(use, sku, qty, serials...)
	if err != nil {
		o.t.Fatalf("request %s: %v", sku, err)
	}
	return id
}

func (o *ownUse) issue(id string) []string {
	o.t.Helper()
	if err := IssueMaterial(o.tenant, id, "manager1"); err != nil {
		o.t.Fatalf("issue %s: %v", id, err)
	}
	assets := MaterialIssueAssets(o.tenant, id)
	o.docs = append(o.docs, assets...)
	return assets
}

func (o *ownUse) giveBack(issue, sku string, serials ...string) (string, error) {
	mr, err := ReturnMaterial(o.tenant, issue, []MaterialReturnLine{{SKU: sku, Qty: 1, Serials: serials}}, "manager1")
	if mr != "" {
		o.docs = append(o.docs, mr)
	}
	return mr, err
}

func (o *ownUse) status(id string) (s string) {
	o.t.Helper()
	if err := db.DB.QueryRow("SELECT status FROM "+o.schema+".documents WHERE id = $1", id).Scan(&s); err != nil {
		o.t.Fatalf("status of %s: %v", id, err)
	}
	return s
}

// refused checks that err says want and that nothing moved.
func (o *ownUse) refused(err error, want, sku string, onHand float64) {
	o.t.Helper()
	if err == nil {
		o.t.Fatalf("allowed; want a refusal saying %q", want)
	}
	if !strings.Contains(err.Error(), want) {
		o.t.Errorf("refused with %q, want it to say %q", err, want)
	}
	if got := o.onHand(sku); got != onHand {
		o.t.Errorf("on hand %v after a refusal, want %v", got, onHand)
	}
}

// The Rs 300 piece becomes an asset: Rs 300 once from 1200 to 1450, then 1400;
// the piece keeps its item, receipt and serial, and the other is still for sale.
func TestStockPieceBecomesAnAssetOnce(t *testing.T) {
	o := newOwnUse(t)
	sku, cheap, dear, receipts := o.serialStock()
	before := o.pieceData("SerialNumber", "serial_no", dear)
	id := o.mustRequest(MaterialUseAsset, sku, 1, dear)
	assets := o.issue(id)
	if len(assets) != 1 {
		t.Fatalf("%d assets raised, want 1", len(assets))
	}
	if again := o.issue(id); len(again) != 1 || again[0] != assets[0] {
		t.Errorf("issuing twice gave %v, want the same %v", again, assets)
	}
	o.wantGL(id, "1200", -30000)
	o.wantGL(id, cwipAccount, 30000)
	o.wantBalanced(id)
	o.wantAvg(sku, 10000, "only the Rs 100 piece is left")
	o.wantStockEqualsGL(sku, append(receipts, id)...)
	if got := o.onHand(sku); got != 1 {
		t.Errorf("on hand %v, want 1", got)
	}
	piece := o.pieceData("SerialNumber", "serial_no", dear)
	if strField(piece, "status") != SerialShipped || strField(piece, "own_use_issue") == "" || strField(piece, "item") != sku {
		t.Errorf("piece after issue: %v", piece)
	}
	for k, v := range before {
		if k != "status" && piece[k] != v {
			t.Errorf("the piece's %s changed from %v to %v", k, v, piece[k])
		}
	}
	if _, _, err := o.sell(sku, 1, map[string]interface{}{"serial_nos": []string{dear}}); err == nil {
		t.Error("a piece in our own use was sold")
	}
	if err := CheckAssetDelete(o.tenant, assets[0]); err == nil {
		t.Error("an asset raised from stock may be deleted")
	}
	if err := CapitalizeAssetWithLife(o.tenant, assets[0], 5); err != nil {
		t.Fatalf("capitalise: %v", err)
	}
	o.wantGL(assets[0], cwipAccount, -30000)
	o.wantGL(assets[0], "1400", 30000)
	o.wantGL(assets[0], "2100", 0)
	_, err := o.giveBack(id, sku, dear)
	o.refused(err, "dispose of the asset", sku, 1)
	if _, cost := o.mustSell(sku, 1, map[string]interface{}{"serial_nos": []string{cheap}}); cost != 100 {
		t.Errorf("the piece left sold at cost %v, want 100", cost)
	}
}

// Bringing it back cancels the Draft asset and puts the piece and its cost in stock.
func TestStockPieceReturnedFromOwnUse(t *testing.T) {
	o := newOwnUse(t)
	sku, cheap, dear, receipts := o.serialStock()
	id := o.mustRequest(MaterialUseAsset, sku, 2, cheap, dear)
	assets := o.issue(id)
	if len(assets) != 2 {
		t.Fatalf("%d assets raised, want 2", len(assets))
	}
	_, err := o.giveBack(id, sku)
	o.refused(err, "which of them", sku, 0)
	_, err = o.giveBack(id, sku, "NOT-ON-IT")
	o.refused(err, "coming back", sku, 0)
	mr, err := o.giveBack(id, sku, dear)
	if err != nil {
		t.Fatalf("return: %v", err)
	}
	o.wantGL(mr, "1200", 30000)
	o.wantGL(mr, cwipAccount, -30000)
	o.wantAvg(sku, 30000, "the Rs 300 piece is back")
	o.wantStockEqualsGL(sku, append(receipts, id, mr)...)
	if left := MaterialIssueAssets(o.tenant, id); len(left) != 1 {
		t.Errorf("assets still held: %v, want one", left)
	}
	cancelled := 0
	for _, a := range assets {
		if o.status(a) == "Cancelled" {
			cancelled++
			if err := CapitalizeAssetWithLife(o.tenant, a, 5); err == nil {
				t.Error("a cancelled asset was capitalised")
			}
		}
	}
	if cancelled != 1 {
		t.Errorf("%d assets cancelled, want 1", cancelled)
	}
	_, err = o.giveBack(id, sku, dear)
	o.refused(err, "coming back", sku, 1)
	if _, cost := o.mustSell(sku, 1, map[string]interface{}{"serial_nos": []string{dear}}); cost != 300 {
		t.Errorf("the returned piece sold at cost %v, want 300", cost)
	}
}

// Store use of a named piece books that piece's own cost to the expense; an
// item with no serials still raises its asset, at the average.
func TestStockToStoreUseAndPlainItems(t *testing.T) {
	o := newOwnUse(t)
	sku, _, dear, receipts := o.serialStock()
	id := o.mustRequest(MaterialUseStore, sku, 1, dear)
	if got := o.issue(id); len(got) != 0 {
		t.Errorf("store use raised assets %v", got)
	}
	o.wantGL(id, "1200", -30000)
	o.wantGL(id, AccountConsumablesExpense, 30000)
	o.wantStockEqualsGL(sku, append(receipts, id)...)

	plain := o.item(nil)
	grn, _ := o.receive(plain, 4, 50)
	mi := o.mustRequest(MaterialUseAsset, plain, 2)
	if got := o.issue(mi); len(got) != 2 {
		t.Errorf("%d assets for two units, want 2", len(got))
	}
	o.wantGL(mi, "1200", -10000)
	o.wantGL(mi, cwipAccount, 10000)
	o.wantAvg(plain, 5000, "a plain item keeps its average")
	o.wantStockEqualsGL(plain, grn, mi)

	rows, err := consumptionByCostCentre(o.tenant, map[string]string{})
	if err != nil {
		t.Fatalf("consumption report: %v", err)
	}
	var used float64
	for _, r := range rows {
		if strings.Contains(strField(r, "department")+strField(r, "cost_center"), o.dept) {
			used += numFromInterface(firstNonNil(r["net"], r["issued"]))
		}
	}
	if used != 300 {
		t.Errorf("consumption shows %v for the department, want 300: an asset is not consumed", used)
	}
}

// What is promised to a customer, or needs a second person, is refused whole.
func TestStockToOwnUseRefusals(t *testing.T) {
	o := newOwnUse(t)
	sku, cheap, dear, _ := o.serialStock()
	_, err := o.request(MaterialUseAsset, sku, 1)
	o.refused(err, "one for each piece", sku, 2)
	_, err = o.request(MaterialUseAsset, sku, 2, cheap, cheap)
	o.refused(err, "named twice", sku, 2)
	_, err = o.request("Gift", sku, 1, cheap)
	o.refused(err, "Store use or Fixed asset", sku, 2)

	id := o.mustRequest(MaterialUseAsset, sku, 1, dear)
	o.refused(IssueMaterial(o.tenant, id, "cashier1"), "second person", sku, 2)

	if _, err := db.DB.Exec("UPDATE "+o.schema+`.documents SET data = data || '{"hold_customer":"CUST-1","hold_until":"2999-01-01"}'::jsonb
		WHERE doctype = 'SerialNumber' AND data->>'serial_no' = $1`, dear); err != nil {
		t.Fatal(err)
	}
	o.refused(IssueMaterial(o.tenant, id, "manager1"), "held for another customer", sku, 2)

	both := o.mustRequest(MaterialUseAsset, sku, 1, cheap)
	for i := 0; i < 2; i++ {
		if _, err := CreateReservation(o.tenant, sku, o.loc, 1, "Online", 0); err != nil {
			t.Fatalf("reserve: %v", err)
		}
	}
	err = IssueMaterial(o.tenant, both, "manager1")
	o.refused(err, "", sku, 2)
	if got := strField(o.pieceData("SerialNumber", "serial_no", cheap), "status"); got != SerialInStock {
		t.Errorf("the refused piece is %s, want in stock", got)
	}
	if n := o.gl(both, "1200"); n != 0 {
		t.Errorf("a refused issue posted %d", n)
	}
}

// A sale and a change of use of the same piece: exactly one of them happens.
func TestSaleRacesChangeOfUse(t *testing.T) {
	o := newOwnUse(t)
	for round := 0; round < 4; round++ {
		sku, _, dear, _ := o.serialStock()
		id := o.mustRequest(MaterialUseAsset, sku, 1, dear)
		var wg sync.WaitGroup
		var sold, issued error
		wg.Add(2)
		go func() {
			defer wg.Done()
			_, _, sold = o.sell(sku, 1, map[string]interface{}{"serial_nos": []string{dear}})
		}()
		go func() { defer wg.Done(); issued = IssueMaterial(o.tenant, id, "manager1") }()
		wg.Wait()
		o.docs = append(o.docs, MaterialIssueAssets(o.tenant, id)...)
		if (sold == nil) == (issued == nil) {
			t.Fatalf("round %d: sale said %v and change of use said %v; want one winner", round, sold, issued)
		}
		if got := o.onHand(sku); got != 1 {
			t.Errorf("round %d: on hand %v, want 1", round, got)
		}
	}
}
