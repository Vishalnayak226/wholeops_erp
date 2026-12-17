// engines: the City master - a built-in list of cities plus the client's own.

package engines

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"wholeops_erp/db"
)

// Ask 563 (the owner, 2026-12-17: "I want city maser. Everywhere"). Every City
// box in the ERP picks from one list, before or after State is chosen; a pick
// fills State and narrows PIN Code.
//
// The list is the built-in one (cities.json, about 6,500 Indian cities and
// towns, biggest first) with the client's City records over it. A City record
// is a new city, or - when its "builtin" field names a built-in one - that
// city renamed, moved or switched off. So a client edits the master like any
// other, and nothing is written to a client's data to give it the list.
//
// It is a list to pick from, not a rule: a place nobody listed is still typed
// and saved (261.1), because a customer's village must not stop a bill. A save
// only puts an exact match into the master's spelling ("MUMBAI" -> "Mumbai").

//go:embed cities.json
var citiesJSON []byte

// CityDoctype is the client's own part of the master.
const CityDoctype = "City"

// City is one line of the master.
type City struct {
	Key      string `json:"key"`          // built-in key, "" for the client's own
	ID       string `json:"id,omitempty"` // the client's record, "" while untouched
	Name     string `json:"name"`
	State    string `json:"state"`
	District string `json:"district,omitempty"`
	Also     string `json:"also,omitempty"` // other names it is searched by
	Status   string `json:"status"`
}

type builtinCities struct {
	list  []City
	byKey map[string]int
	// byName holds each spelling's indexes: a name may be in several states.
	byName map[string][]int
	err    error
}

var cityMaster = sync.OnceValue(func() builtinCities {
	var file struct {
		Cities [][4]string `json:"cities"`
	}
	out := builtinCities{byKey: map[string]int{}, byName: map[string][]int{}}
	if out.err = json.Unmarshal(citiesJSON, &file); out.err != nil {
		return out
	}
	for _, c := range file.Cities {
		key := c[0] + "|" + c[1]
		if _, taken := out.byKey[key]; taken {
			key += "|" + c[2]
		}
		i := len(out.list)
		out.byKey[key] = i
		n := cityName(c[0])
		out.byName[n] = append(out.byName[n], i)
		out.list = append(out.list, City{Key: key, Name: c[0], State: c[1], District: c[2], Also: c[3], Status: "Active"})
	}
	return out
})

// cityName folds case and spacing, for comparing two spellings.
func cityName(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

// ownCities reads the client's City records.
func ownCities(tenantID string) ([]City, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT id, COALESCE(data->>'builtin', ''), COALESCE(data->>'name', ''), COALESCE(data->>'state', ''),
			COALESCE(data->>'district', ''), COALESCE(data->>'also', ''), COALESCE(data->>'status', 'Active')
		FROM %s.documents WHERE doctype = 'City' AND deleted_at IS NULL ORDER BY data->>'name', id`, schema))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []City{}
	for rows.Next() {
		var c City
		if err := rows.Scan(&c.ID, &c.Key, &c.Name, &c.State, &c.District, &c.Also, &c.Status); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ListCities is the whole master for a client, its own new cities first, then
// the built-in ones biggest first. all includes the ones switched off.
func ListCities(tenantID string, all bool) ([]City, error) {
	own, err := ownCities(tenantID)
	if err != nil {
		return nil, err
	}
	base := builtinCities{}
	if TenantPhoneCountry(tenantID) == "IN" {
		if base = cityMaster(); base.err != nil {
			return nil, base.err
		}
	}
	changed := map[string]City{}
	out := make([]City, 0, len(own)+len(base.list))
	for _, c := range own {
		if _, ok := base.byKey[c.Key]; ok && c.Key != "" {
			changed[c.Key] = c
		} else if all || c.Status != "Inactive" {
			out = append(out, c)
		}
	}
	for _, c := range base.list {
		if over, ok := changed[c.Key]; ok {
			c = over
		}
		if all || c.Status != "Inactive" {
			out = append(out, c)
		}
	}
	return out, nil
}

// CityPage is the Cities screen's list: matching rows, best match first.
func CityPage(tenantID, q, state, status string, offset, limit int) ([]City, int, error) {
	list, err := ListCities(tenantID, true)
	if err != nil {
		return nil, 0, err
	}
	q = cityName(q)
	type hit struct {
		c    City
		rank int
	}
	hits := []hit{}
	for _, c := range list {
		if state != "" && c.State != state || status != "" && c.Status != status {
			continue
		}
		rank := 0
		if q != "" {
			switch name := cityName(c.Name); {
			case strings.HasPrefix(name, q):
			case strings.Contains(name, q) || strings.Contains(cityName(c.Also), q):
				rank = 1
			case strings.Contains(cityName(c.District), q):
				rank = 2
			default:
				continue
			}
		}
		hits = append(hits, hit{c, rank})
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].rank < hits[j].rank })
	total := len(hits)
	offset = min(max(offset, 0), total)
	out := []City{}
	for _, h := range hits[offset:min(offset+limit, total)] {
		out = append(out, h.c)
	}
	return out, total, nil
}

// validateCityRules: a City is named once in a state, and a change to a
// built-in city is one record.
func validateCityRules(tenantID, docID string, payload map[string]interface{}) error {
	name, state, district := strField(payload, "name"), strField(payload, "state"), strField(payload, "district")
	key := strField(payload, "builtin")
	if key != "" {
		if _, ok := cityMaster().byKey[key]; !ok {
			return &ValidationError{SubFor: "City", Message: "This is not a built-in city."}
		}
	}
	list, err := ListCities(tenantID, true)
	if err != nil {
		return err
	}
	for _, c := range list {
		if c.ID != "" && c.ID == docID || key != "" && c.Key == key && c.ID == "" {
			continue // this record, or the built-in city it changes
		}
		same := cityName(c.Name) == cityName(name) && c.State == state &&
			(district == "" || c.District == "" || cityName(c.District) == cityName(district))
		if key != "" && c.Key == key || same {
			return &ValidationError{SubFor: "City", Message: fmt.Sprintf("%s, %s is already in the list.", c.Name, c.State)}
		}
	}
	return nil
}

func isCityField(f FieldMeta) bool {
	n := strings.ToLower(strings.TrimSpace(f.Fieldname))
	return f.Fieldtype == "Data" && (n == "city" || strings.HasSuffix(n, "_city"))
}

// applyDocumentCities puts a master's city into the list's own spelling when
// the typed text is the same name ("MUMBAI", "navi  mumbai"), so a report by
// city has one line for it. Anything else is kept as typed, and the State is
// never set here: it decides the GST, so a person sees it filled.
func applyDocumentCities(country string, fields []FieldMeta, docData map[string]interface{}) {
	if country != "IN" {
		return
	}
	for _, f := range fields {
		if !isCityField(f) {
			continue
		}
		raw := strField(docData, f.Fieldname)
		if raw == "" {
			continue
		}
		m := cityMaster()
		if at := m.byName[cityName(raw)]; len(at) > 0 {
			docData[f.Fieldname] = m.list[at[0]].Name
		}
	}
}
