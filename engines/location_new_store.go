// engines: what a new location sets right for its client - home stores that name no location,
// and untouched number series too long for its short code.

package engines

import (
	"database/sql"
	"fmt"
	"strings"
	"wholeops_erp/db"

	"github.com/lib/pq"
)

// defaultHomeStore is users.location_code's column default. A new client has
// no location called HO, so until its first one is saved its administrator's
// home store names nothing.
const defaultHomeStore = "HO"

// minSeriesDigits is the fewest digits a series is shortened to (130.6).
const minSeriesDigits = 3

// SettleNewLocations (553.1, 553.2: found by walking an empty client to its
// first sale) runs after new locations are saved, by the form or by an import:
//
//   - The client's first store becomes the home store of every user whose
//     home names no location. A new client's administrator was left at HO,
//     which did not exist, and the first purchase order was refused with
//     "location 'HO' is not a registered Location".
//   - A number series nobody has saved or used loses digits until its number
//     fits the country's cap at the new stores (user, 2026-10-22: "Shorten
//     new + unused"). The shipped series fit a two-letter store, and a short
//     code is three or four letters (Stage 108), so SI/MSH/2627/00001 was 17
//     characters against GST's 16.
func SettleNewLocations(tenantID, actor string, created []string) error {
	if len(created) == 0 {
		return nil
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	if err := homeUsersAtFirstStore(tenantID, schema, actor, created); err != nil {
		return err
	}
	return shortenUntouchedSeries(tenantID, schema, actor, created)
}

// homeUsersAtFirstStore moves users only when every location the client has is
// one of created. A later store never moves anyone. Of several imported at
// once it takes a Store before a warehouse or office.
func homeUsersAtFirstStore(tenantID, schema, actor string, created []string) error {
	var store string
	err := db.DB.QueryRow(fmt.Sprintf(`
		SELECT id FROM %[1]s.documents
		 WHERE doctype = 'Location' AND deleted_at IS NULL AND status = 'Active' AND id = ANY($1)
		   AND NOT EXISTS (SELECT 1 FROM %[1]s.documents o WHERE o.doctype = 'Location' AND NOT (o.id = ANY($1)))
		 ORDER BY (COALESCE(data->>'type', '') = 'Store') DESC, array_position($1::text[], id::text)
		 LIMIT 1`, schema), pq.Array(created)).Scan(&store)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	rows, err := db.DB.Query(fmt.Sprintf(`
		UPDATE %[1]s.users u SET location_code = $1
		 WHERE NOT EXISTS (SELECT 1 FROM %[1]s.documents d
		                    WHERE d.doctype = 'Location' AND (d.id = u.location_code OR d.data->>'code' = u.location_code))
		RETURNING username`, schema), store)
	if err != nil {
		return err
	}
	defer rows.Close()
	var moved []string
	for rows.Next() {
		var username string
		if err := rows.Scan(&username); err != nil {
			return err
		}
		moved = append(moved, username)
	}
	if err := rows.Err(); err != nil || len(moved) == 0 {
		return err
	}
	InvalidateLiveUserStatesForTenant(tenantID)
	LogAuditEvent(tenantID, actor, "USER_MANAGEMENT", "USER_LOCATION_CHANGED",
		fmt.Sprintf("The first store, %s, is now the home store of %s", store, strings.Join(moved, ", ")))
	return nil
}

// shortenUntouchedSeries holds 130.6's rules for which series it may touch:
// shipped in the XX/<store>/2627/00001 form, never saved by an administrator,
// never used. One that would not fit even at three digits is left alone.
func shortenUntouchedSeries(tenantID, schema, actor string, created []string) error {
	series, err := ListNumberSeries(tenantID)
	if err != nil {
		return err
	}
	all, err := loadSeriesStores(schema)
	if err != nil {
		return err
	}
	isNew := map[string]bool{}
	for _, id := range created {
		isNew[id] = true
	}
	var stores []seriesStore
	for _, s := range all {
		if isNew[s.Code] && !s.Deleted {
			stores = append(stores, s)
		}
	}
	if len(stores) == 0 {
		return nil
	}
	maxLen, _ := seriesNumberRules(TenantPhoneCountry(tenantID))
	var changed []string
	for _, s := range series {
		if s.confirmed || s.RecordCode || counterSeries[s.DocType] || !s.IncludeStore || s.YearFormat != "FY_COMPACT" ||
			s.ResetFrequency != "ANNUAL" || len(s.StoreOverrides) > 0 || s.PaddingWidth <= minSeriesDigits {
			continue
		}
		width := s.PaddingWidth
		for _, sample := range seriesSampleNumbers(s, nil, stores) {
			if fit := s.PaddingWidth - (len(sample.Number) - maxLen); fit >= minSeriesDigits && fit < width {
				width = fit
			}
		}
		if width == s.PaddingWidth {
			continue
		}
		res, err := db.DB.Exec(fmt.Sprintf(`
			UPDATE %[1]s.prefix_configs SET padding_width = $2
			 WHERE doc_type = $1 AND confirmed_at IS NULL
			   AND NOT EXISTS (SELECT 1 FROM %[1]s.sequence_counters WHERE doc_type = $1 AND current_val > 0)`, schema), s.DocType, width)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			changed = append(changed, fmt.Sprintf("%s %d digits", s.DocType, width))
		}
	}
	if len(changed) > 0 {
		LogAuditEvent(tenantID, actor, "CONFIGURATION", "NUMBER_SERIES_SHORTENED",
			fmt.Sprintf("Unused series shortened to %d characters for the new store: %s", maxLen, strings.Join(changed, ", ")))
	}
	return nil
}
