// engines: the fixed asset register - each asset with its accumulated depreciation and net block.

package engines

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"
	"wholeops_erp/db"
)

// AssetRegisterEntry is one asset with its depreciation and net block added
// on top of the stored fields. Stage 55.16 (Batch D): depreciation is now
// posted monthly (engines/asset_depreciation.go), so AccumulatedDepreciation
// is what the books hold - the asset's 1410 credits - and
// CalculatedDepreciation is what the schedule says should be posted through
// the last month that has ended; a gap between the two is a lag the next run
// clears.
type AssetRegisterEntry struct {
	ID                      string  `json:"id"`
	Code                    string  `json:"code"`
	Category                string  `json:"category"`
	Cost                    float64 `json:"cost"`
	Location                string  `json:"location"`
	Custodian               string  `json:"custodian"`
	Department              string  `json:"department"` // 646.4
	UsefulLifeYears         int     `json:"useful_life_years"`
	CapitalisationDate      string  `json:"capitalisation_date"`
	Status                  string  `json:"status"`
	ItemCode                string  `json:"item_code,omitempty"`
	SourceGRN               string  `json:"source_grn,omitempty"`
	SourceIssue             string  `json:"source_issue,omitempty"` // 646.11: raised from stock
	TagNo                   string  `json:"tag_no,omitempty"`       // 646.12
	AccumulatedDepreciation float64 `json:"accumulated_depreciation"`
	CalculatedDepreciation  float64 `json:"calculated_depreciation"`
	NetBlock                float64 `json:"net_block"`
	CwipCollected           float64 `json:"cwip_collected,omitempty"` // 170.6: status CWIP only
	ITC                     string  `json:"itc,omitempty"`            // 646.15: Eligible or Blocked
	GSTAmount               float64 `json:"gst_amount,omitempty"`
	GSTRate                 float64 `json:"gst_rate,omitempty"`
	ITCDate                 string  `json:"itc_date,omitempty"`
	TaxDepreciationOnGST    string  `json:"tax_depreciation_on_gst,omitempty"`
}

// GetAssetRegister lists every Asset document with its posted and calculated
// depreciation.
func GetAssetRegister(tenantID string) ([]AssetRegisterEntry, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	postedPaise, err := postedAccumulatedDepreciation(schema)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT id, data, status FROM %s.documents WHERE doctype = 'Asset' AND deleted_at IS NULL ORDER BY id`, schema))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []AssetRegisterEntry
	var cwipTotals map[string]int64 // 170.6: read once, only if a CWIP asset shows up
	for rows.Next() {
		var id, dataStr, status string
		if err := rows.Scan(&id, &dataStr, &status); err != nil {
			return nil, err
		}
		var data map[string]interface{}
		if err := json.Unmarshal([]byte(dataStr), &data); err != nil {
			log.Printf("[ASSETS] corrupt Asset %s: %v", id, err)
			continue
		}

		entry := AssetRegisterEntry{ID: id, Status: status}
		if v, ok := data["code"].(string); ok {
			entry.Code = v
		}
		if v, ok := data["category"].(string); ok {
			entry.Category = v
		}
		if v, ok := data["location"].(string); ok {
			entry.Location = v
		}
		if v, ok := data["custodian"].(string); ok {
			entry.Custodian = v
		}
		entry.Department = strField(data, "department")
		if v, ok := data["capitalisation_date"].(string); ok {
			entry.CapitalisationDate = v
		}
		entry.ItemCode, _ = data["item_code"].(string)
		entry.SourceGRN, _ = data["source_grn"].(string)
		entry.SourceIssue = strField(data, "source_issue")
		entry.TagNo = strField(data, "tag_no")
		entry.ITC, entry.ITCDate, entry.TaxDepreciationOnGST = strField(data, "itc"), strField(data, "itc_date"), strField(data, "tax_depreciation_on_gst")
		entry.GSTAmount, entry.GSTRate = numFromInterface(data["gst_amount"]), numFromInterface(data["gst_rate"])
		data["status"] = status
		cost := assetCostPaise(data)
		entry.Cost = PaiseToRupees(cost)
		usefulLife := 0
		if v, ok := data["useful_life_years"].(float64); ok {
			usefulLife = int(v)
		}
		entry.UsefulLifeYears = usefulLife

		switch status {
		case "Capitalised":
			if plan, ok := assetDepreciationPlan(data, ""); ok {
				var due int64
				for i := 1; i <= plan.monthsDue(now); i++ {
					due += plan.amount(i)
				}
				entry.CalculatedDepreciation = PaiseToRupees(due)
			}
			entry.AccumulatedDepreciation = PaiseToRupees(postedPaise[id])
			entry.NetBlock = PaiseToRupees(cost - postedPaise[id])
		case "Disposed":
			// Written off - DisposeAsset already posted the GL entry for
			// whatever the net book value was at disposal time; the
			// register should now show it has no remaining book value,
			// not its original cost.
			entry.AccumulatedDepreciation = entry.Cost
			entry.CalculatedDepreciation = entry.Cost
			entry.NetBlock = 0
		case "CWIP":
			if cwipTotals == nil {
				cwipTotals, _ = cwipCollectedByAsset(schema)
			}
			entry.CwipCollected = PaiseToRupees(cwipTotals[id])
			entry.NetBlock = 0
		case "Cancelled": // 646.11: its piece went back to stock
			entry.NetBlock = 0
		default: // Draft
			entry.NetBlock = entry.Cost
		}
		results = append(results, entry)
	}
	return results, nil
}

func fetchAssetData(tenantID, assetID string) (data map[string]interface{}, status string, err error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, "", err
	}
	var dataStr string
	err = db.DB.QueryRow(fmt.Sprintf(`SELECT data, status FROM %s.documents WHERE doctype = 'Asset' AND id = $1`, schema), assetID).Scan(&dataStr, &status)
	if err != nil {
		return nil, "", err
	}
	if err := json.Unmarshal([]byte(dataStr), &data); err != nil {
		return nil, "", err
	}
	return data, status, nil
}

// CapitalizeAsset moves an asset from Draft to Capitalised: sets the
// capitalisation date (today, if not already set - MB 16.1 explicitly notes
// this may differ from the invoice date) and posts the acquisition GL
// entry (Debit Fixed Assets, Credit GRN Suspense - the same "goods/asset
// received, payment tracked elsewhere" liability account GRNs already use).
func CapitalizeAsset(tenantID, assetID string) error {
	return CapitalizeAssetWithLife(tenantID, assetID, 0)
}

// CapitalizeAssetWithLife is CapitalizeAsset with a useful life supplied at
// capitalisation (Stage 57.8): an asset raised from a GRN arrives without
// one, and the Fixed Assets screen asks for it on Capitalise. A positive
// usefulLifeYears is stored on the asset; zero keeps what the asset has.
func CapitalizeAssetWithLife(tenantID, assetID string, usefulLifeYears float64) error {
	return CapitalizeAssetWithGST(tenantID, assetID, usefulLifeYears, AssetGSTInput{})
}

// CapitalizeAssetWithGST is CapitalizeAssetWithLife with the asset's GST
// claimed as credit or kept in its cost (646.15).
func CapitalizeAssetWithGST(tenantID, assetID string, usefulLifeYears float64, gst AssetGSTInput) error {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	// Stage 135.21: read under the asset's row lock, posted and saved in this
	// one transaction, so a second capitalisation waits, then finds it
	// Capitalised and is refused - read outside it, the second also saved over
	// the first (its own useful life and date) behind the one keyed journal.
	tx, err := db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := SetAuditActorTx(tx, gst.Actor); err != nil {
		return err
	}
	var dataStr, status string
	if err := tx.QueryRow(fmt.Sprintf(`SELECT data, status FROM %s.documents WHERE doctype = 'Asset' AND id = $1 FOR UPDATE`, schema), assetID).Scan(&dataStr, &status); err != nil {
		return fmt.Errorf("asset not found: %v", err)
	}
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(dataStr), &data); err != nil {
		return err
	}
	if status != "Draft" {
		return fmt.Errorf("only a Draft asset can be capitalised (current status: %s)", status)
	}
	cost := assetCostPaise(data) // a Draft: the cost to the paisa
	clearing := "2100"
	if strField(data, "source_issue") != "" {
		// 646.11: raised from stock, its cost waits in 1450 exactly as it left stock.
		cost, clearing = int64(numFromInterface(data["source_cost_paise"])), cwipAccount
		data["cost"] = PaiseToRupees(cost)
	}
	if cost <= 0 {
		return fmt.Errorf("asset cost must be a positive number to capitalise")
	}
	debits, credits := map[string]int64{assetAccFixed: cost}, map[string]int64{clearing: cost}
	total, gstDebits, gstCredits, err := applyAssetGST(data, cost, gst)
	if err != nil {
		return err
	}
	addPaise(debits, gstDebits)
	addPaise(credits, gstCredits)
	if total != cost {
		cost = total
		data["cost"] = PaiseToRupees(cost)
	}
	data["capitalised_paise"] = cost
	// ASSET-0271: useful_life_years drives the depreciation plan - without
	// it, depreciation silently computes as zero forever (see
	// assetDepreciationPlan's own months <= 0 short-circuit) rather than
	// erroring where the missing input actually is.
	if usefulLifeYears > 0 {
		data["useful_life_years"] = usefulLifeYears
	}
	usefulLife, _ := data["useful_life_years"].(float64)
	if usefulLife <= 0 {
		return &ValidationError{Code: "ASSET-0271", Message: "useful_life_years must be a positive number to capitalise - depreciation cannot be calculated without it"}
	}
	if _, ok := data["capitalisation_date"].(string); !ok || data["capitalisation_date"] == "" {
		data["capitalisation_date"] = BusinessToday()
	}
	stampAssetDepreciationMethod(tenantID, data, cost) // 618.3, 618.4

	if err := PostDoubleEntryTx(tx, tenantID, schema, "Asset", assetID, debits, credits, "", fmt.Sprintf("Asset:%s:CAPITALIZE", assetID)); err != nil {
		return fmt.Errorf("failed to post capitalisation GL entry: %v", err)
	}
	data["status"] = "Capitalised"
	marshaled, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(fmt.Sprintf(`UPDATE %s.documents SET data = $1, status = 'Capitalised', updated_at = CURRENT_TIMESTAMP WHERE doctype = 'Asset' AND id = $2`, schema), marshaled, assetID); err != nil {
		return err
	}
	return tx.Commit()
}

// TransferAsset moves a Capitalised asset between locations/custodians and
// logs it to the audit trail (MB 16.1's "Transfer" requirement).
//
// 495.27: the asset row is locked as disposal and depreciation lock it, and
// only location and custodian change, so a transfer racing either one can
// neither put a disposed asset back to Capitalised nor drop their figures.
func TransferAsset(tenantID, assetID, newLocation, newCustodian, actorUsername string) error {
	return TransferAssetTo(tenantID, assetID, newLocation, newCustodian, "", actorUsername)
}

// assetLocatedFormat writes an asset's located_at, when it last came to its
// place. It sorts as text, and is the clock documents.created_at uses.
const assetLocatedFormat = `YYYY-MM-DD"T"HH24:MI:SS.US`

// assetMove is where an asset goes. A blank Department keeps the one it has;
// AnyLive also moves one not capitalised yet (a count found it elsewhere).
// Actor is who moves it, for the audit row.
type assetMove struct {
	Location, Custodian, Department, Actor string
	KeepCustodian, AnyLive                 bool
}

// moveAssetTx is the one place an asset changes its place (646.13), so
// located_at is always stamped. It returns where the asset was.
func moveAssetTx(tx *sql.Tx, schema, assetID string, m assetMove) (assetMove, error) {
	var was assetMove
	if err := SetAuditActorTx(tx, m.Actor); err != nil {
		return was, err
	}
	var dataStr, status string
	if err := tx.QueryRow(fmt.Sprintf(`SELECT data, status FROM %s.documents WHERE doctype = 'Asset' AND id = $1 FOR UPDATE`, schema), assetID).Scan(&dataStr, &status); err != nil {
		return was, fmt.Errorf("asset not found: %v", err)
	}
	if status != "Capitalised" && !(m.AnyLive && assetIsLive(status)) {
		return was, &ValidationError{Code: "ASSET-0270", Message: fmt.Sprintf("only a Capitalised asset can be transferred (current status: %s)", status)}
	}
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(dataStr), &data); err != nil {
		return was, err
	}
	was = assetMove{Location: strField(data, "location"), Custodian: strField(data, "custodian"), Department: strField(data, "department")}
	if m.KeepCustodian {
		m.Custodian = was.Custodian
	}
	_, err := tx.Exec(fmt.Sprintf(`UPDATE %s.documents SET data = data || jsonb_build_object('location', $1::text, 'custodian', $2::text, 'department', $4::text,
		'located_at', CASE WHEN data->>'location' = $1::text AND data ? 'located_at' THEN data->>'located_at' ELSE to_char(CURRENT_TIMESTAMP::timestamp, $5::text) END),
		updated_at = CURRENT_TIMESTAMP WHERE doctype = 'Asset' AND id = $3`, schema),
		m.Location, m.Custodian, assetID, firstNonEmpty(m.Department, was.Department), assetLocatedFormat)
	return was, err
}

// TransferAssetTo is TransferAsset with the department the asset moves to
// (646.4), blank to keep the one it has.
func TransferAssetTo(tenantID, assetID, newLocation, newCustodian, newDepartment, actorUsername string) error {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	if newDepartment, err = ResolveDepartmentReference(tenantID, newDepartment); err != nil {
		return err
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	was, err := moveAssetTx(tx, schema, assetID, assetMove{Location: newLocation, Custodian: newCustodian, Department: newDepartment, Actor: actorUsername})
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	LogAuditEvent(tenantID, actorUsername, "ASSET_TRANSFER", "SUCCESS",
		fmt.Sprintf("Asset %s transferred: location %s -> %s, custodian %s -> %s, department %s -> %s", assetID, was.Location, newLocation, was.Custodian, newCustodian, was.Department, firstNonEmpty(newDepartment, was.Department)))
	return nil
}

// DisposeAsset disposes of a Capitalised asset with no proceeds, kept for
// existing callers. Stage 55.16 (Batch D): it is DisposeAssetWithProceeds
// with zero proceeds - the depreciation due is posted first, and the entry
// clears 1400 and 1410 with the remaining book value as the loss. (Before
// this, depreciation was never posted and only the calculated net block was
// written off to 5300; assets disposed that way keep that entry.)
func DisposeAsset(tenantID, assetID, disposalType string) error {
	_, err := DisposeAssetWithProceeds(tenantID, assetID, disposalType, 0, "")
	return err
}
