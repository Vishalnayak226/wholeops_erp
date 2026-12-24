// engines: the signed link behind the QR on a till bill, which opens the bill's digital copy.

package engines

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"wholeops_erp/db"
)

// 620.3 (ask 620, "smart billing"): a QR on the bill opens its digital copy.
// Off by default (pos.bill_qr), because it opens a page to people with no login.
//
// Nothing is stored: the token is the bill's id, the day it ends and a
// signature over client + bill + end under the session tokens' key ring, so it
// cannot be guessed or moved to another bill or client. The end is counted from
// the bill's own day, so a reprint years later does not open it again. The page
// never shows who bought: a printed bill is often left at the counter.

const (
	SettingBillQR     = "pos.bill_qr"
	SettingBillQRDays = "pos.bill_qr_days"
	billLinkSigBytes  = 16 // 128 bits: past guessing, and the QR stays small
)

func init() {
	RegisterSetting(SettingDefinition{Key: SettingBillQR, Module: "Point of Sale",
		Label: "QR on the bill for its digital copy", Type: SettingTypeBool, Default: "false",
		Description: "On: a till bill printed on a roll carries a QR. Anyone who scans it sees that bill without a login: store, items, tax, total and how it was paid, never the customer's name or mobile. Off: no QR prints, and the links already printed stop opening."})
	RegisterSetting(SettingDefinition{Key: SettingBillQRDays, Module: "Point of Sale",
		Label: "Digital copy opens for", Type: SettingTypeInt, Default: "90", Unit: "days", Min: settingBound(1), Max: settingBound(3650),
		Description: "Days after the bill's date that its QR still opens. A new number applies to bills printed from then on."})
}

func billBadLink() error {
	return &ValidationError{Code: "POSOFF-0885", Message: "this link is not valid or has expired"}
}

func billLinkSign(secret []byte, tenantID, billID string, ends int64) string {
	m := hmac.New(sha256.New, secret)
	fmt.Fprintf(m, "bill1|%s|%s|%d", tenantID, billID, ends)
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil)[:billLinkSigBytes])
}

func billLinkToken(tenantID, billID string, ends int64) string {
	return base64.RawURLEncoding.EncodeToString([]byte(billID)) + "." + strconv.FormatInt(ends, 36) + "." +
		billLinkSign(jwtSigningKey.secret, tenantID, billID, ends)
}

// billLinkResolve is the bill a token opens. Every refusal is the same error:
// nothing says whether the bill exists, the link ended or the QR is off.
func billLinkResolve(tenantID, token string, now time.Time) (string, time.Time, error) {
	parts := strings.Split(strings.TrimSpace(token), ".")
	if !GetSettingBool(tenantID, SettingBillQR) || len(token) > 400 || len(parts) != 3 {
		return "", time.Time{}, billBadLink()
	}
	id, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil || len(id) == 0 {
		return "", time.Time{}, billBadLink()
	}
	ends, err := strconv.ParseInt(parts[1], 36, 64)
	if err != nil || now.Unix() >= ends {
		return "", time.Time{}, billBadLink()
	}
	for _, k := range jwtKeys {
		if len(k.secret) > 0 && hmac.Equal([]byte(billLinkSign(k.secret, tenantID, string(id), ends)), []byte(parts[2])) {
			return string(id), time.Unix(ends, 0), nil
		}
	}
	return "", time.Time{}, billBadLink()
}

// AddBillLink puts the digital copy's link on a till bill about to print
// (fields.bill_link, which the roll's QR draws). It is added after the issued
// copy is read, so the frozen bill and its checksum never carry it. No link
// when the QR is off, the server knows no public address, or the days are over.
func AddBillLink(tenantID string, d *PrintDocument) {
	delete(d.Fields, "bill_link")
	if d.Transaction != PrintTxnPOSTaxInvoice || !GetSettingBool(tenantID, SettingBillQR) || len(jwtSigningKey.secret) == 0 {
		return
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return
	}
	var made int64
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT EXTRACT(EPOCH FROM created_at::timestamptz)::bigint FROM %s.documents
		WHERE doctype = 'POSCart' AND id = $1 AND deleted_at IS NULL`, schema), d.DocumentID).Scan(&made); err != nil {
		return
	}
	ends := time.Unix(made, 0).AddDate(0, 0, GetSettingInt(tenantID, SettingBillQRDays)).Unix()
	if ends <= time.Now().Unix() {
		return
	}
	if link := crmPublicLink(schema, "/p/bill.html", billLinkToken(tenantID, d.DocumentID, ends)); link != "" {
		if d.Fields == nil {
			d.Fields = map[string]interface{}{}
		}
		d.Fields["bill_link"] = link
	}
}

// PublicBillLine is one item on the digital copy.
type PublicBillLine struct {
	Item   string  `json:"item"`
	Qty    float64 `json:"qty"`
	Amount float64 `json:"amount"`
}

// PublicBillTender is one way the bill was paid.
type PublicBillTender struct {
	Mode   string  `json:"mode"`
	Amount float64 `json:"amount"`
}

// PublicBill is everything the digital copy shows. Fields are named one by one,
// never the print document itself, so nothing about the customer can slip in.
type PublicBill struct {
	Brand     string             `json:"brand"`
	Address   string             `json:"address"`
	Phone     string             `json:"phone,omitempty"`
	GSTIN     string             `json:"gstin,omitempty"`
	Number    string             `json:"number"`
	Date      string             `json:"date"`
	Cancelled bool               `json:"cancelled,omitempty"`
	Lines     []PublicBillLine   `json:"lines"`
	Tax       []PrintTaxRow      `json:"tax"`
	RoundOff  float64            `json:"round_off,omitempty"`
	Total     float64            `json:"total"`
	Tenders   []PublicBillTender `json:"tenders"`
	Terms     string             `json:"terms,omitempty"`
	Expires   string             `json:"expires"`
}

// PublicBillView is the digital copy a bill's QR opens: the bill as it was
// first printed.
func PublicBillView(tenantID, token string) (*PublicBill, error) {
	id, ends, err := billLinkResolve(tenantID, token, time.Now())
	if err != nil {
		return nil, err
	}
	data, status, err := fetchDocData(tenantID, "POSCart", id)
	if err != nil {
		return nil, billBadLink()
	}
	d, err := BuildPrintDocument(tenantID, PrintTxnPOSTaxInvoice, id, "", false)
	if err != nil {
		return nil, billBadLink()
	}
	if issued, err := IssuedPrint(tenantID, d, ""); err == nil {
		d = issued
	}
	gone, _ := data["bill_cancelled"].(bool)
	out := &PublicBill{Brand: firstNonEmpty(d.Brand["name"], d.Store.Name), Phone: d.Store.Phone, GSTIN: d.Store.GSTIN, Number: d.Number,
		Date: firstNonEmpty(strField(d.Fields, "bill_datetime"), d.Date), Cancelled: gone || status == "Cancelled",
		Lines: []PublicBillLine{}, Tax: d.TaxSummary, RoundOff: d.Totals["round_off"], Total: d.Totals["grand_total"], Tenders: []PublicBillTender{},
		Terms: strField(d.Fields, "return_policy"), Expires: ends.In(BusinessLocation()).Format(ClientDateLayout(tenantID))}
	var addr []string
	for _, p := range []string{d.Store.Address, d.Store.City, d.Store.Pincode} {
		if p = strings.TrimSpace(p); p != "" {
			addr = append(addr, p)
		}
	}
	out.Address = strings.Join(addr, ", ")
	if out.Tax == nil {
		out.Tax = []PrintTaxRow{}
	}
	for _, l := range d.Lines {
		out.Lines = append(out.Lines, PublicBillLine{Item: firstNonEmpty(strField(l, "item_name"), strField(l, "sku")),
			Qty: numFromInterface(l["qty"]), Amount: numFromInterface(l["amount"])})
	}
	tenders, _ := receiptTenders(data)
	for _, t := range tenders {
		out.Tenders = append(out.Tenders, PublicBillTender{Mode: strField(t, "mode"), Amount: numFromInterface(t["amount"])})
	}
	return out, nil
}
