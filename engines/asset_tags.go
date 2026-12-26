// Asset tags: the number on store equipment, its label and Asset Lookup (646.12).

package engines

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	"wholeops_erp/db"
)

// Asset tags and Asset Lookup (646.12; BRD BR-18, BR-19).
//
// A tag is the label stuck on store equipment. It comes from its own number
// series (FA-000123), never from an item's barcode, and the server alone says
// what it means: the item lookup every sale, return, order and upload goes
// through (resolveItemBySKUHops) answers a tag with "Store equipment", so no
// screen has to guess from the letters. A tag is given when it is first
// printed. A lost or damaged one is replaced, and the old number stays on the
// asset, so an old sticker still finds it.

const (
	assetTagSeries  = "FA"
	assetTagCode    = "ASSET-1731"
	assetTagMessage = "Store equipment. Open Asset Lookup."
	assetTagsAtOnce = 200
)

// AssetTagError is the item lookup's answer for a code that belongs to an
// asset. It is still ErrItemNotFound, because no item has that code.
type AssetTagError struct {
	Refusal *ValidationError
	AssetID string
}

func (e *AssetTagError) Error() string   { return e.Refusal.Message }
func (e *AssetTagError) Unwrap() []error { return []error{ErrItemNotFound, e.Refusal} }

// AssetTagRefusal is the plain refusal inside err, or nil when err is not
// about an asset's tag.
func AssetTagRefusal(err error) error {
	var tag *AssetTagError
	if errors.As(err, &tag) {
		return tag.Refusal
	}
	return nil
}

func cleanTag(code string) string { return strings.ToUpper(strings.TrimSpace(code)) }

// assetTagHolder is the asset that has, or ever had, this tag. A deleted
// asset counts: its sticker may still be on the chair.
func assetTagHolder(schema, code string) (string, error) {
	tag := cleanTag(code)
	if tag == "" {
		return "", nil
	}
	var id string
	err := db.DB.QueryRow(fmt.Sprintf(`SELECT id FROM %s.documents WHERE doctype = 'Asset'
		AND (data @> jsonb_build_object('tag_no', $1::text) OR data @> jsonb_build_object('old_tags', jsonb_build_array($1::text)))
		ORDER BY deleted_at NULLS FIRST LIMIT 1`, schema), tag).Scan(&id)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return id, err
}

// assetCodeError is what the item lookup returns for a code no item has.
func assetCodeError(schema, code string) error {
	id, err := assetTagHolder(schema, code)
	if err == nil && id == "" {
		err = db.DB.QueryRow(fmt.Sprintf(`SELECT id FROM %s.documents WHERE doctype = 'Asset' AND deleted_at IS NULL
			AND (id = $1 OR data @> jsonb_build_object('code', $1::text)) LIMIT 1`, schema), code).Scan(&id)
		if err == sql.ErrNoRows {
			return ErrItemNotFound
		}
	}
	if err != nil {
		return err
	}
	return &AssetTagError{AssetID: id, Refusal: &ValidationError{Code: assetTagCode, Message: assetTagMessage}}
}

// checkCodeIsNoAssetTag keeps an item from taking a code or barcode printed on
// store equipment.
func checkCodeIsNoAssetTag(tenantID string, payload map[string]interface{}) error {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	for _, f := range []string{"code", "barcode"} {
		id, err := assetTagHolder(schema, strField(payload, f))
		if err != nil {
			return err
		}
		if id != "" {
			return &ValidationError{Code: "ASSET-1732", SubFor: f, Message: fmt.Sprintf("%s is the tag of asset %s", strField(payload, f), id)}
		}
	}
	return nil
}

// AssetTagLabel is one tag ready to print.
type AssetTagLabel struct {
	ID         string `json:"id"`
	Code       string `json:"code"`
	TagNo      string `json:"tag_no"`
	Name       string `json:"name"`
	Location   string `json:"location"`
	BarcodeSVG string `json:"barcode_svg"`
}

func assetTagLabel(id string, data map[string]interface{}) (AssetTagLabel, error) {
	l := AssetTagLabel{ID: id, Code: firstNonEmpty(strField(data, "code"), id), TagNo: strField(data, "tag_no"),
		Name: firstNonEmpty(strField(data, "category"), strField(data, "item_code")), Location: strField(data, "location")}
	var err error
	l.BarcodeSVG, err = RenderCode128SVG(l.TagNo)
	return l, err
}

// drawAssetTag takes the next tag number nothing else is using.
func drawAssetTag(tenantID, schema string) (string, error) {
	for i := 0; i < 1000; i++ {
		n, err := GenerateSequence(tenantID, assetTagSeries, "", documentFinancialYear(time.Now()))
		if err != nil {
			return "", fmt.Errorf("could not number the asset tag: %w", err)
		}
		tag := cleanTag(n)
		holder, err := assetTagHolder(schema, tag)
		if err != nil {
			return "", err
		}
		if holder != "" {
			continue
		}
		if _, err := ResolveItemBySKU(tenantID, tag); errors.Is(err, ErrItemNotFound) {
			return tag, nil
		} else if err != nil {
			return "", err
		}
	}
	return "", &ValidationError{Code: "ASSET-1733", Message: "the next asset tag numbers are all in use"}
}

// setAssetTag puts a new tag on an asset under its row lock. Without replace,
// an asset that already has one keeps it.
func setAssetTag(tenantID, schema, assetID, userID string, replace bool) (data map[string]interface{}, old string, err error) {
	read := func(q interface {
		QueryRow(string, ...interface{}) *sql.Row
	}, lock string) error {
		var raw, status string
		err := q.QueryRow(fmt.Sprintf(`SELECT data, COALESCE(status, '') FROM %s.documents
			WHERE doctype = 'Asset' AND id = $1 AND deleted_at IS NULL %s`, schema, lock), assetID).Scan(&raw, &status)
		if err == sql.ErrNoRows {
			return &ValidationError{Code: "ASSET-1734", Message: fmt.Sprintf("asset %s was not found", assetID)}
		}
		if err != nil {
			return err
		}
		if status == "Disposed" || status == "Cancelled" {
			return &ValidationError{Code: "ASSET-1734", Message: fmt.Sprintf("asset %s is %s", assetID, strings.ToLower(status))}
		}
		data = map[string]interface{}{}
		return json.Unmarshal([]byte(raw), &data)
	}
	if err = read(db.DB, ""); err != nil {
		return nil, "", err
	}
	if strField(data, "tag_no") != "" && !replace {
		return data, "", nil
	}
	seen := strField(data, "tag_no")
	tag, err := drawAssetTag(tenantID, schema) // its own transaction, so before the lock
	if err != nil {
		return nil, "", err
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return nil, "", err
	}
	defer tx.Rollback()
	if err = read(tx, "FOR UPDATE"); err != nil {
		return nil, "", err
	}
	// Someone else tagged it meanwhile: their tag stands, this number is spent.
	if old = strField(data, "tag_no"); old != seen {
		return data, "", nil
	}
	change := map[string]interface{}{"tag_no": tag}
	if old != "" {
		kept, _ := data["old_tags"].([]interface{})
		change["old_tags"] = append(kept, old)
	}
	raw, err := json.Marshal(change)
	if err != nil {
		return nil, "", err
	}
	if err = SetAuditActorTx(tx, userID); err != nil {
		return nil, "", err
	}
	if _, err = tx.Exec(fmt.Sprintf(`UPDATE %s.documents SET data = data || $1::jsonb, updated_at = CURRENT_TIMESTAMP
		WHERE doctype = 'Asset' AND id = $2`, schema), raw, assetID); err != nil {
		return nil, "", err
	}
	for k, v := range change {
		data[k] = v
	}
	return data, old, tx.Commit()
}

// AssetTags gives each asset its tag, new or the one it has, ready to print.
// With no ids it takes the assets that have none yet, up to 200.
func AssetTags(tenantID string, ids []string, userID string) ([]AssetTagLabel, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	if len(ids) > assetTagsAtOnce {
		return nil, &ValidationError{Code: "GLOBAL-0002", Message: fmt.Sprintf("Print at most %d tags at a time.", assetTagsAtOnce)}
	}
	if len(ids) == 0 {
		rows, err := db.DB.Query(fmt.Sprintf(`SELECT id FROM %s.documents WHERE doctype = 'Asset' AND deleted_at IS NULL
			AND COALESCE(status, '') NOT IN ('Disposed', 'Cancelled') AND COALESCE(data->>'tag_no', '') = '' ORDER BY id LIMIT %d`, schema, assetTagsAtOnce))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return nil, err
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	labels, fresh := []AssetTagLabel{}, []string{}
	for _, id := range ids {
		before, _, _ := fetchDocData(tenantID, "Asset", id)
		data, _, err := setAssetTag(tenantID, schema, id, userID, false)
		if err != nil {
			return nil, err
		}
		if strField(before, "tag_no") == "" {
			fresh = append(fresh, id+" "+strField(data, "tag_no"))
		}
		l, err := assetTagLabel(id, data)
		if err != nil {
			return nil, err
		}
		labels = append(labels, l)
	}
	if len(fresh) > 0 {
		LogAuditEvent(tenantID, userID, "ASSET_TAG", "SUCCESS", fmt.Sprintf("Tagged %d asset(s): %s", len(fresh), strings.Join(fresh, ", ")))
	}
	return labels, nil
}

// RetagAsset replaces a lost or damaged tag. The old number still finds the
// asset and is never given to another.
func RetagAsset(tenantID, assetID, reason, userID string) (AssetTagLabel, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return AssetTagLabel{}, err
	}
	if reason = strings.TrimSpace(reason); reason == "" {
		return AssetTagLabel{}, &ValidationError{Code: "ASSET-1735", Message: "say why the tag is replaced"}
	}
	data, old, err := setAssetTag(tenantID, schema, assetID, userID, true)
	if err != nil {
		return AssetTagLabel{}, err
	}
	LogAuditEvent(tenantID, userID, "ASSET_RETAG", "SUCCESS",
		fmt.Sprintf("Asset %s tag %s -> %s: %s", assetID, firstNonEmpty(old, "none"), strField(data, "tag_no"), reason))
	return assetTagLabel(assetID, data)
}

// AssetLookupRow is one thing a scanned or typed code stands for.
type AssetLookupRow struct {
	Kind       string `json:"kind"` // asset | stock
	ID         string `json:"id"`
	Code       string `json:"code"`
	TagNo      string `json:"tag_no"`
	OldTag     bool   `json:"old_tag"` // found by a replaced tag
	Name       string `json:"name"`
	Serial     string `json:"serial"`
	Location   string `json:"location"`
	Department string `json:"department"`
	Custodian  string `json:"custodian"`
	Use        string `json:"use"`
	State      string `json:"state"`
}

// assetState says in plain words where an asset of this status is.
func assetState(status string) string {
	switch status {
	case "Draft":
		return "Not in use yet"
	case "CWIP":
		return "Being set up"
	case "Capitalised":
		return "In use"
	case "Cancelled":
		return "Returned to stock"
	}
	return status
}

// AssetLookup finds what a code stands for: an asset by its tag, an old tag,
// its number or its serial, or a stock item, so one box answers for both.
func AssetLookup(tenantID, code string) ([]AssetLookupRow, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	out := []AssetLookupRow{}
	code = strings.TrimSpace(code)
	if code == "" {
		return out, nil
	}
	tag := cleanTag(code)
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT id, COALESCE(status, ''), data FROM %s.documents
		WHERE doctype = 'Asset' AND deleted_at IS NULL
		  AND (id = $1 OR data @> jsonb_build_object('code', $1::text) OR data @> jsonb_build_object('serial_number', $1::text)
		    OR data @> jsonb_build_object('tag_no', $2::text) OR data @> jsonb_build_object('old_tags', jsonb_build_array($2::text)))
		ORDER BY id LIMIT 20`, schema), code, tag)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, status, raw string
		if err := rows.Scan(&id, &status, &raw); err != nil {
			return nil, err
		}
		data := map[string]interface{}{}
		if err := json.Unmarshal([]byte(raw), &data); err != nil {
			log.Printf("[ASSETS] corrupt Asset %s: %v", id, err)
			continue
		}
		row := AssetLookupRow{Kind: "asset", ID: id, Code: firstNonEmpty(strField(data, "code"), id), TagNo: strField(data, "tag_no"),
			Name: firstNonEmpty(strField(data, "category"), strField(data, "item_code")), Serial: strField(data, "serial_number"),
			Location: strField(data, "location"), Department: strField(data, "department"), Custodian: strField(data, "custodian"),
			Use: "Store equipment", State: assetState(status)}
		if old, ok := data["old_tags"].([]interface{}); ok && row.TagNo != tag {
			for _, t := range old {
				row.OldTag = row.OldTag || t == tag
			}
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) > 0 {
		return out, nil
	}
	item, err := ResolveItemBySKU(tenantID, code)
	if errors.Is(err, ErrItemNotFound) {
		sku := pieceItemCode(tenantID, code)
		if sku == "" {
			return out, nil
		}
		item, err = ResolveItemBySKU(tenantID, sku)
		if errors.Is(err, ErrItemNotFound) {
			return out, nil
		}
	}
	if err != nil {
		return nil, err
	}
	use := "Stock for sale"
	if IsFixedAssetItem(tenantID, item.Data) {
		use = "Equipment item"
	}
	return append(out, AssetLookupRow{Kind: "stock", ID: item.ID, Code: firstNonEmpty(strField(item.Data, "code"), item.ID),
		Name: strField(item.Data, "name"), Use: use, State: item.Status}), nil
}
