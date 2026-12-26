package engines

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"wholeops_erp/db"
)

// 646.12: an asset's tag is its own number, never sells, and always finds the
// asset, also after it is replaced.

type assetTagWorld struct{ *mc1481 }

func (w assetTagWorld) asset(status string, extra map[string]interface{}) string {
	w.t.Helper()
	id := w.id("AST")
	data := map[string]interface{}{"code": id, "category": "Chair", "location": w.loc, "status": status, "cost": 100.0}
	for k, v := range extra {
		data[k] = v
	}
	w.doc(id, "Asset", status, data)
	return id
}

func (w assetTagWorld) tag(id string) string {
	w.t.Helper()
	labels, err := AssetTags(w.tenant, []string{id}, "tester")
	if err != nil || len(labels) != 1 || labels[0].TagNo == "" || !strings.Contains(labels[0].BarcodeSVG, "<svg") {
		w.t.Fatalf("tag %s: %+v %v", id, labels, err)
	}
	return labels[0].TagNo
}

func wantTagCode(t *testing.T, what string, err error, code string) {
	t.Helper()
	var v *ValidationError
	if !errors.As(err, &v) || v.Code != code {
		t.Errorf("%s: got %v, want %s", what, err, code)
	}
}

func TestAssetTagIsGivenOnceAndNeverSells(t *testing.T) {
	w := assetTagWorld{newMC1481(t)}
	a, b := w.asset("Draft", nil), w.asset("Capitalised", nil)
	ta, tb := w.tag(a), w.tag(b)
	if ta == tb || !strings.HasPrefix(ta, "FA") {
		t.Fatalf("tags %q and %q", ta, tb)
	}
	if again := w.tag(a); again != ta {
		t.Errorf("printing again gave %s, not %s", again, ta)
	}

	// Replaced: the old number still finds it, and is never drawn again.
	if _, err := RetagAsset(w.tenant, a, "  ", "tester"); err == nil {
		t.Error("replaced without a reason")
	} else {
		wantTagCode(t, "no reason", err, "ASSET-1735")
	}
	l, err := RetagAsset(w.tenant, a, "Torn off", "tester")
	if err != nil || l.TagNo == ta || l.TagNo == "" {
		t.Fatalf("retag: %+v %v", l, err)
	}
	for code, old := range map[string]bool{l.TagNo: false, ta: true, strings.ToLower(l.TagNo): false, a: false} {
		rows, err := AssetLookup(w.tenant, code)
		if err != nil || len(rows) != 1 || rows[0].ID != a || rows[0].OldTag != old || rows[0].Use != "Store equipment" {
			t.Errorf("lookup %s: %+v %v", code, rows, err)
		}
	}

	// Every way a code is read for a sale, an order, an upload or a sticker.
	for _, code := range []string{l.TagNo, ta, strings.ToLower(ta), a} {
		_, err := ResolveItemBySKU(w.tenant, code)
		wantTagCode(t, "item lookup "+code, err, "ASSET-1731")
		if !errors.Is(err, ErrItemNotFound) {
			t.Errorf("%s: a tag must still read as no item", code)
		}
		wantTagCode(t, "sale line "+code, RejectNonSellableItem(w.tenant, code), "ASSET-1731")
		_, err = GetItemTaxInfo(w.tenant, code)
		wantTagCode(t, "tax "+code, err, "ASSET-1731")
		_, _, err = ResolveUploadedItem(w.tenant, code)
		wantTagCode(t, "upload "+code, err, "ASSET-1731")
	}
	if err := RejectNonSellableItem(w.tenant, "NO-SUCH-"+w.run); err != nil {
		t.Errorf("an unknown code: %v", err)
	}

	// An item cannot take a printed tag as its code or barcode.
	for _, f := range []string{"code", "barcode"} {
		wantTagCode(t, "item "+f, checkCodeIsNoAssetTag(w.tenant, map[string]interface{}{f: strings.ToLower(ta)}), "ASSET-1732")
	}
	if err := checkCodeIsNoAssetTag(w.tenant, map[string]interface{}{"code": "NEW-" + w.run}); err != nil {
		t.Errorf("a free code: %v", err)
	}
}

func TestAssetTagNeedsALiveAssetAndOneWinner(t *testing.T) {
	w := assetTagWorld{newMC1481(t)}
	for _, id := range []string{w.asset("Disposed", nil), w.asset("Cancelled", nil), "NO-" + w.run} {
		_, err := AssetTags(w.tenant, []string{id}, "tester")
		wantTagCode(t, id, err, "ASSET-1734")
	}

	// Two people print the same new asset at once: one tag, on both labels.
	id := w.asset("Draft", nil)
	got := make([]string, 4)
	var wg sync.WaitGroup
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if l, err := AssetTags(w.tenant, []string{id}, "tester"); err == nil && len(l) == 1 {
				got[i] = l[0].TagNo
			}
		}()
	}
	wg.Wait()
	for _, g := range got {
		if g == "" || g != got[0] {
			t.Errorf("tags at once: %v", got)
			break
		}
	}

	// The database itself refuses a second asset with the same tag.
	other := w.asset("Draft", nil)
	if _, err := db.DB.Exec("UPDATE "+w.schema+".documents SET data = data || jsonb_build_object('tag_no', $1::text) WHERE id = $2", got[0], other); err == nil {
		t.Error("two assets share a tag")
	}

	// A plain save can neither make up a tag nor drop one.
	for _, f := range []string{"tag_no", "old_tags"} {
		found := false
		for _, e := range engineOnlyFields["Asset"] {
			found = found || e == f
		}
		if !found {
			t.Errorf("%s can be typed on a plain save", f)
		}
	}
}

func TestAssetLookupFindsStockAndSerials(t *testing.T) {
	w := assetTagWorld{newMC1481(t)}
	sku := w.item(nil)
	rows, err := AssetLookup(w.tenant, sku)
	if err != nil || len(rows) != 1 || rows[0].Kind != "stock" || rows[0].Use != "Stock for sale" {
		t.Errorf("stock item: %+v %v", rows, err)
	}
	id := w.asset("Capitalised", map[string]interface{}{"serial_number": "SN-" + w.run})
	rows, err = AssetLookup(w.tenant, "SN-"+w.run)
	if err != nil || len(rows) != 1 || rows[0].ID != id || rows[0].State != "In use" {
		t.Errorf("serial: %+v %v", rows, err)
	}
	if rows, err = AssetLookup(w.tenant, "NOTHING-"+w.run); err != nil || len(rows) != 0 {
		t.Errorf("unknown: %+v %v", rows, err)
	}
}
