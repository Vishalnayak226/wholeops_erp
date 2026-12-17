// server: the City master behind every City box, and the Cities screen's list.

package server

import (
	"net/http"
	"strconv"
	"strings"
	"wholeops_erp/engines"
)

// handleCities (563.1) answers two callers:
//
//   - a City box: every active city as [name, state, district, other names],
//     read once per sign-in and searched in the browser, so a pick needs no
//     request per letter. Any signed-in user: they are place names, and a
//     cashier who may not open the master still types addresses.
//   - the Cities screen (?page_size=): one page of the master with its record
//     ids and the ones switched off, for a role that may read City.
func handleCities(w http.ResponseWriter, r *http.Request) {
	tenantID := r.Header.Get("Resolved-Tenant-ID")
	q := r.URL.Query()
	size, _ := strconv.Atoi(q.Get("page_size"))
	if size <= 0 {
		list, err := engines.ListCities(tenantID, false)
		if err != nil {
			writeAPIErrorGeneric(w, r, http.StatusInternalServerError, err.Error())
			return
		}
		out := make([][4]string, len(list))
		for i, c := range list {
			out[i] = [4]string{c.Name, c.State, c.District, c.Also}
		}
		writeJSONRevalidated(w, r, out)
		return
	}
	allowed, err := checkPermission(tenantID, r.Header.Get("Resolved-Role"), engines.CityDoctype, "read")
	if err != nil {
		writeAPIErrorGeneric(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	if !allowed {
		writeAPIError(w, r, "GLOBAL-0011", "")
		return
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	rows, total, err := engines.CityPage(tenantID, strings.TrimSpace(q.Get("q")), q.Get("state"), q.Get("status"), offset, min(size, 200))
	if err != nil {
		writeAPIErrorGeneric(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSONRevalidated(w, r, map[string]interface{}{"rows": rows, "total": total})
}
