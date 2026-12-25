// engines: company buying is charged to the department that asked for it - the
// PO, its receipt, return and bill, and the assets it raises carry the department.

package engines

import "strings"

// Item 646.4 (ask 646, "Even our FA etc should easily manged"): a Company use
// purchase is charged to the department that asked for it.
//
//   - The PO takes the department of the requisition it came from (Convert,
//     Combine, RFQ award) or the one picked on its form.
//   - Its receipt, return and bill, and each Draft Asset the receipt raises,
//     take the PO's department (inheritPOKind, createAssetsFromReceipt).
//   - Their postings carry that department's cost centre, then the store's when
//     the department has none (postingDimensionsTx). Only a Company use
//     document or an Asset is read that way: sales, stock and cost of goods
//     sold keep the store's cost centre.

// companyUseCostCenterSQL tells postingDimensionsTx that the source document
// (alias s) is charged to its department's cost centre first.
const companyUseCostCenterSQL = `(s.doctype = 'Asset' OR lower(trim(COALESCE(s.data->>'po_kind', ''))) = 'company use')`

// requisitionDepartment is the department a requisition was raised under, for
// the PO made from it.
func requisitionDepartment(tenantID, requisitionID string) string {
	if strings.TrimSpace(requisitionID) == "" {
		return ""
	}
	d, _, err := fetchDocData(tenantID, "PurchaseRequisition", requisitionID)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(strField(d, "department"))
}

// stampPODepartment writes the requesting department on a Company use PO an
// engine builds. A Goods PO is left as it was: its stock belongs to a store. A
// requisition's department was free text once: one that names no Active
// department leaves the PO's blank, to be picked there, rather than stop the PO.
func stampPODepartment(tenantID string, po map[string]interface{}, kind, department string) {
	if normalPOKind(kind) != poKindCompanyUse {
		return
	}
	if id, err := ResolveDepartmentReference(tenantID, department); err == nil && id != "" {
		po["department"] = id
	}
}

// preparePODepartment stores a new or Draft Company use PO's department, typed
// as a code or name, as the Department's id, and refuses one not on the list. A
// PO already past Draft keeps what it was approved with.
func preparePODepartment(tenantID string, po map[string]interface{}) error {
	ref := strings.TrimSpace(strField(po, "department"))
	if status := strField(po, "status"); ref == "" || (status != "" && status != "Draft") || !POIsCompanyUse(po) {
		return nil
	}
	id, err := ResolveDepartmentReference(tenantID, ref)
	if err != nil {
		return err
	}
	po["department"] = id
	return nil
}
