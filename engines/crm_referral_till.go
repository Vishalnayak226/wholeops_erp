// engines: a referral code typed in the till's coupon box (item 663.3).

package engines

import (
	"fmt"
	"strings"
	"wholeops_erp/db"
)

// A referral code is not a coupon: it takes nothing off by itself. The quote
// only says that it is one and whether this customer can use it; the till then
// records the referral (RecordCRMReferral) and swaps the code for the friend's
// welcome coupon. The quote never writes, so pricing a bill again and again
// records nothing.

// tillReferralCode answers why a typed code that is a customer's referral code
// gave nothing. usable means the till may record the referral for this
// customer. why is "" when the code is not a referral code at all.
func tillReferralCode(tenantID, customerID, code string) (why string, usable bool) {
	if on, err := IsModuleEnabled(tenantID, "crm_loyalty"); err != nil || !on {
		return "", false
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return "", false
	}
	var referrer string
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT customer_id FROM %s.crm_referral_codes WHERE code = $1`, schema),
		strings.ToUpper(strings.TrimSpace(code))).Scan(&referrer); err != nil {
		return "", false
	}
	if customerID == "" || IsWalkInCustomer(tenantID, customerID) {
		return "referral code: add the customer first", false
	}
	if customerID == referrer {
		return "is this customer's own referral code", false
	}
	var referred, shopped bool
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %[1]s.crm_referrals WHERE friend_id = $1),
		EXISTS (SELECT 1 FROM %[1]s.documents WHERE doctype = 'POSCart' AND status = 'Paid' AND data->>'customer_id' = $1)`, schema), customerID).Scan(&referred, &shopped); err != nil {
		return "referral code: could not be checked, try again", false
	}
	switch {
	case referred:
		return "referral code: this customer was already referred", false
	case shopped:
		return "referral code: for a new customer's first bill", false
	}
	return "referral code", true
}
