// engines: a stock piece put to the business's own use (item 646.11, BR-15).

package engines

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
)

// The same model is bought for sale and for staff. A Material Issue takes the
// piece out of saleable stock once, on one approved document: for Store use
// its cost goes to the department's expense; as a Fixed asset it waits in
// Capital Work in Progress (1450) as a Draft asset until Capitalise. The
// piece keeps its item, barcode, receipt and sale history: only its serial's
// state changes, inside the transaction that moves the stock, so a sale and an
// issue of the same piece have one winner.

const (
	MaterialUseStore = "Store use"
	MaterialUseAsset = "Fixed asset"
)

func materialIsAsset(data map[string]interface{}) bool {
	return strField(data, "use_as") == MaterialUseAsset
}

// materialUnit is one unit a line issued: its piece, what it cost, the asset
// raised from it and whether it came back.
type materialUnit struct {
	Serial    string `json:"serial,omitempty"`
	CostPaise int64  `json:"cost_paise"`
	Own       bool   `json:"own_cost,omitempty"` // the piece's receipt cost, not the average
	AssetID   string `json:"asset_id,omitempty"`
	Returned  bool   `json:"returned,omitempty"`
}

func materialUnits(line map[string]interface{}) []materialUnit {
	raw, _ := json.Marshal(line["units"])
	var out []materialUnit
	_ = json.Unmarshal(raw, &out)
	return out
}

func materialSerials(line map[string]interface{}) []string {
	raw, _ := json.Marshal(line["serials"])
	var out []string
	_ = json.Unmarshal(raw, &out)
	return out
}

// checkMaterialSerials is the request's own check of the pieces it names. A
// department may ask for Store use without knowing the piece; an asset is
// always one known piece when the item is kept by serial.
func checkMaterialSerials(tenantID, sku string, named []string, qty int, asset bool) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	for _, s := range named {
		if s = strings.TrimSpace(s); s == "" {
			continue
		}
		if seen[s] {
			return nil, materialFail(sku, fmt.Sprintf("serial %s is named twice", s))
		}
		seen[s] = true
		out = append(out, s)
	}
	tracking, err := GetItemTracking(tenantID, sku)
	if err != nil {
		return nil, err
	}
	switch {
	case !tracking.TracksSerial() && len(out) > 0:
		return nil, materialFail(sku, fmt.Sprintf("%s is not kept by serial number - leave the serials blank", sku))
	case !tracking.TracksSerial() || (len(out) == 0 && !asset):
		return nil, nil
	case len(out) != qty:
		return nil, materialFail(sku, fmt.Sprintf("%s: name %d serial(s), one for each piece (%d named)", sku, qty, len(out)))
	}
	for _, s := range out {
		if err := ValidateSerialForIssue(tenantID, sku, s); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// takeMaterialUnitsTx runs after the line's stock has moved, in the order a
// sale locks: stock, then pieces. A named piece leaves at what it cost, and
// the average of what stays moves with it, as a sale of that piece does.
func takeMaterialUnitsTx(tx *sql.Tx, schema, location, number string, line map[string]interface{}, avgPaise int64) ([]materialUnit, error) {
	sku, qty := strField(line, "sku"), int(numFromInterface(line["qty"]))
	serials := materialSerials(line)
	units := make([]materialUnit, 0, qty)
	if len(serials) == 0 {
		for i := 0; i < qty; i++ {
			units = append(units, materialUnit{CostPaise: avgPaise})
		}
		return units, nil
	}
	var total int64
	stamped := false
	for _, no := range serials {
		docID, piece, err := lockSerialTx(tx, schema, sku, no)
		if err != nil {
			return nil, err
		}
		switch {
		case piece.Status == SerialAllocated:
			return nil, materialFail(sku, fmt.Sprintf("serial %s of %s is kept for an order", no, sku))
		case piece.Status != SerialInStock:
			return nil, materialFail(sku, fmt.Sprintf("serial %s of %s is %s, not in stock", no, sku, piece.Status))
		case piece.Owner != "":
			return nil, materialFail(sku, fmt.Sprintf("serial %s of %s belongs to %s, not to us", no, sku, piece.Owner))
		case piece.LocationCode != "" && piece.LocationCode != location:
			return nil, materialFail(sku, fmt.Sprintf("serial %s of %s is at %s, not %s", no, sku, piece.LocationCode, location))
		}
		if err := pieceHoldRefusal(piece, ""); err != nil {
			return nil, err
		}
		u := materialUnit{Serial: no, CostPaise: avgPaise}
		if truthy(line["valuated"]) && piece.ReceiptCostPaise > 0 {
			u.CostPaise, u.Own, stamped = piece.ReceiptCostPaise, true, true
		}
		total += u.CostPaise
		units = append(units, u)
		if err := patchSerialTx(tx, schema, docID, SerialShipped, map[string]interface{}{"own_use_issue": number}); err != nil {
			return nil, err
		}
	}
	if !stamped {
		return units, nil
	}
	_, rate, err := lockItemCostTx(tx, schema, sku)
	if err != nil {
		return nil, err
	}
	held, err := stockInHandForCost(tx, schema, sku)
	if err != nil {
		return nil, err
	}
	newRate := rateAfterTakingOutPaise(held, rate, float64(qty), total)
	return units, writeItemCostTx(tx, schema, sku, newRate, 0, 0,
		costRoundingPaise(held, poolPaise(held+float64(qty), rate, -total), newRate))
}

func materialUnitsCost(units []materialUnit) int64 {
	var total int64
	for _, u := range units {
		total += u.CostPaise
	}
	return total
}

// raiseMaterialAssetsTx makes one Draft asset for each unit issued as a Fixed
// asset, at the cost that left stock. The employee is its custodian only when
// they are on file: the asset's Custodian is a link.
func raiseMaterialAssetsTx(tx *sql.Tx, tenantID, schema, issueID, userID string, data, line map[string]interface{}, units []materialUnit) error {
	sku, location := strField(line, "sku"), strField(data, "location")
	item, _, _ := fetchDocData(tenantID, "Item", sku)
	custodian := strField(data, "employee")
	if custodian != "" {
		if emp, _, err := fetchDocData(tenantID, "Employee", custodian); err != nil || emp == nil {
			custodian = ""
		}
	}
	for i := range units {
		if units[i].CostPaise <= 0 {
			return materialFail(sku, fmt.Sprintf("%s has no cost, so it cannot become an asset - set its cost first", sku))
		}
		id, err := GenerateSequence(tenantID, "AST", location, documentFinancialYear(time.Now()))
		if err != nil {
			return fmt.Errorf("could not number the asset for %s: %w", sku, err)
		}
		asset := map[string]interface{}{"code": id, "category": firstNonEmpty(strField(item, "category"), strField(item, "name"), sku),
			"acquisition_date": BusinessToday(), "cost": PaiseToRupees(units[i].CostPaise), "location": location, "department": strField(data, "department"),
			"item_code": sku, "source_issue": issueID, "source_cost_paise": units[i].CostPaise}
		if custodian != "" {
			asset["custodian"] = custodian
		}
		if units[i].Serial != "" {
			asset["serial_number"] = units[i].Serial
		}
		raw, err := json.Marshal(asset)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, 'Asset', $2, 'Draft', $3)`, schema), id, raw, userID); err != nil {
			return fmt.Errorf("could not raise the asset for %s: %w", sku, err)
		}
		units[i].AssetID = id
	}
	return nil
}

// MaterialIssueAssets lists the assets an issue raised that are still held.
func MaterialIssueAssets(tenantID, issueID string) []string {
	out := []string{}
	data, _, err := fetchDocData(tenantID, MaterialIssueDoctype, issueID)
	if err != nil {
		return out
	}
	for _, l := range jsonLines(data["items"]) {
		for _, u := range materialUnits(l) {
			if u.AssetID != "" && !u.Returned {
				out = append(out, u.AssetID)
			}
		}
	}
	return out
}

// pickReturnedUnits chooses which issued units come back: the serials named,
// or every open one, or - when the units carry no serial and no asset - any.
func pickReturnedUnits(r MaterialReturnLine, units []materialUnit) ([]int, error) {
	var open []int
	named := map[string]bool{}
	for _, s := range r.Serials {
		if s = strings.TrimSpace(s); s != "" {
			named[s] = true
		}
	}
	identified := false
	var picked []int
	for i, u := range units {
		if u.Returned {
			continue
		}
		open = append(open, i)
		identified = identified || u.Serial != "" || u.AssetID != ""
		if named[u.Serial] || named[u.AssetID] {
			picked = append(picked, i)
		}
	}
	switch {
	case len(named) > 0 && (len(picked) != r.Qty || len(named) != r.Qty):
		return nil, materialFail(r.SKU, fmt.Sprintf("%s: name the %d serial(s) coming back from this issue", r.SKU, r.Qty))
	case len(named) > 0:
		return picked, nil
	case r.Qty == len(open) || (!identified && r.Qty < len(open)):
		return open[:r.Qty], nil
	}
	return nil, materialFail(r.SKU, fmt.Sprintf("%s: say which of them come back, by serial or asset number", r.SKU))
}

// takeBackMaterialUnitsTx runs after a return's stock has moved: each piece is
// in stock again (a damaged one waits as Returned), the Draft asset raised
// from it is cancelled, and a piece that left at its own cost goes back into
// the average at that cost.
func takeBackMaterialUnitsTx(tx *sql.Tx, schema, location, sku string, units []materialUnit, picked []int, damaged bool) error {
	var total int64
	own := false
	status := SerialInStock
	if damaged {
		status = SerialReturned
	}
	for _, i := range picked {
		u := &units[i]
		if u.AssetID != "" {
			asset, st, err := lockDocTx(tx, schema, "Asset", u.AssetID)
			if err != nil {
				return err
			}
			if st != "Draft" {
				return materialFail(sku, fmt.Sprintf("asset %s is %s, so its piece cannot come back - dispose of the asset instead", u.AssetID, st))
			}
			if err := writeDocTx(tx, schema, "Asset", u.AssetID, asset, "Cancelled"); err != nil {
				return err
			}
		}
		if u.Serial != "" {
			docID, piece, err := lockSerialTx(tx, schema, sku, u.Serial)
			if err != nil {
				return err
			}
			if piece.Status != SerialShipped {
				return materialFail(sku, fmt.Sprintf("serial %s of %s is %s, not out on this issue", u.Serial, sku, piece.Status))
			}
			if err := patchSerialTx(tx, schema, docID, status, map[string]interface{}{"location_code": location, "own_use_issue": ""}); err != nil {
				return err
			}
		}
		u.Returned = true
		own = own || u.Own
		total += u.CostPaise
	}
	if !own {
		return nil
	}
	n := float64(len(picked))
	return blendIntoCostTx(tx, schema, sku, n, total, n, false)
}

// setLedgerRate puts what a line's units really cost on its stock ledger rows.
func setLedgerRate(ledger []PostedStockLine, sku string, costPaise int64, qty int) {
	if qty <= 0 {
		return
	}
	rate := math.Round(float64(costPaise)/float64(qty)) / 100
	for i := range ledger {
		if ledger[i].SKU == sku {
			ledger[i].ValuationRate = rate
		}
	}
}

// CheckAssetDelete refuses deleting an asset the ledger knows: one capitalised
// or disposed, one with cost collected in 1450, or one raised from stock, whose
// piece is out of stock until the issue takes it back.
func CheckAssetDelete(tenantID, assetID string) error {
	data, status, err := fetchDocData(tenantID, "Asset", assetID)
	if err != nil {
		return err
	}
	if issue := strField(data, "source_issue"); issue != "" && status != "Cancelled" {
		return cwipRefused(cwipStepCode, "Asset", "This asset came from stock. Return it on Material Issue %s instead.", issue)
	}
	switch status {
	case "Capitalised", "Disposed":
		return cwipRefused(cwipStepCode, "Asset", "This asset is in the accounts, so it cannot be deleted. Dispose of it instead.")
	case "CWIP":
		collected, err := CWIPCollectedPaise(tenantID, assetID)
		if err != nil {
			return err
		}
		if collected != 0 {
			return cwipRefused(cwipStepCode, "Asset", "This asset has costs charged to it, so it cannot be deleted. Capitalise it instead.")
		}
	}
	return nil
}
