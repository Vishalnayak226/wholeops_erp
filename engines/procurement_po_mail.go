// engines: an approved purchase order mails itself to its vendor, with the link to confirm it.

package engines

import (
	"fmt"
	"log"
	"strings"
	"wholeops_erp/db"
)

// Item 619.2 (ask 619, the owner's "Don't expect vendor will have our software.
// It will be go through mainly mail. I need that mail mechnaism"): with
// procurement.po_mail_on_approval on, the moment a PO is approved it goes to
// the vendor's email (Vendor.contact_email) through the outbox, as every other
// mail does - the lines with quantities and rates, the delivery address and
// date, the total and the terms. When the vendor link is on too
// (procurement.vendor_link) the mail carries it: the vendor confirms, or
// proposes a quantity and date per line, in any browser with no login, and the
// buyer sees it on the PO. A plain reply reaches the mailbox the server sends
// from (SMTP_FROM). The PO is then stamped sent, as Send to Vendor stamps it.
//
// The server makes no PDF (the vendor template's PDF is made in the browser,
// engines/document_mail.go), so this mail is text; Send to Vendor still sends
// the PDF by hand. It never fails the approval: the hook runs after the
// decision has committed, and a vendor with no email is noted in the audit log
// for the buyer to send by hand. With no mail account the outbox records
// "Not sent" rather than pretending (engines/outbox_email.go).

// SettingPOMailOnApproval turns the mail on, per client.
const SettingPOMailOnApproval = "procurement.po_mail_on_approval"

func init() {
	RegisterSetting(SettingDefinition{
		Key: SettingPOMailOnApproval, Module: "Procurement",
		Label: "Email approved POs to the vendor", Type: SettingTypeBool, Default: "false",
		Description: "On: an approved purchase order is emailed to the vendor's email at once, with its lines, delivery and terms, and with the vendor link when that is on. Needs the server's mail account.",
	})
	RegisterApprovalDecisionHook("PurchaseOrder", false, func(tenantID, docID, decision, actorUserID string) {
		if decision != "Approved" {
			return
		}
		if err := MailApprovedPO(tenantID, docID, actorUserID); err != nil {
			log.Printf("[PO-MAIL] %s/%s: %v", tenantID, docID, err)
		}
	})
}

// MailApprovedPO queues the vendor's mail for an approved PO, when the setting
// is on. A vendor with no email is noted in the audit log, not an error.
func MailApprovedPO(tenantID, poID, actorUserID string) error {
	if !GetSettingBool(tenantID, SettingPOMailOnApproval) {
		return nil
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	po, status, err := vlLoadPO(schema, poID)
	if err != nil {
		return err
	}
	if status != "Approved" {
		return nil
	}
	doc, err := BuildPurchaseOrderPrint(tenantID, poID)
	if err != nil {
		return err
	}
	vendorID := vlVendorID(po)
	to := strings.TrimSpace(firstNonEmpty(strField(vlVendor(tenantID, vendorID), "contact_email"), doc.Vendor.Email))
	if _, err := MailRecipients(to); to == "" || err != nil {
		LogAuditEvent(tenantID, actorUserID, "PURCHASE_ORDER_MAIL", "SKIPPED",
			fmt.Sprintf("po=%s vendor=%s: the vendor has no valid email - send it with Send to Vendor", doc.PONumber, vendorID))
		return nil
	}
	link, until := "", ""
	if GetSettingBoolForSchema(schema, SettingVendorLink) {
		if l, e := vlLiveLink(schema, poID, vendorID); e == nil {
			link, until = crmPublicLink(schema, "/p/vendor.html", vlToken(tenantID, *l)), vlFmtDay(tenantID, l.expires)
		} else {
			log.Printf("[PO-MAIL] vendor link for %s: %v", poID, e)
		}
	}
	subject, body := approvedPOMail(doc, po, link, until)

	tx, err := db.DB.Begin()
	if err != nil {
		return err
	}
	if err := PublishEvent(tx, schema, "email.send", map[string]interface{}{"to": to, "subject": subject, "body": body}); err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = MarkPurchaseOrderSent(tenantID, poID, actorUserID)
	return err
}

// approvedPOMail is the mail's subject and text.
func approvedPOMail(doc POPrint, po map[string]interface{}, link, until string) (string, string) {
	var b strings.Builder
	fmt.Fprintf(&b, "Hello %s,\n\nPlease supply our purchase order %s", firstNonEmpty(doc.Vendor.Name, "there"), doc.PONumber)
	if doc.OrderDate != "" {
		fmt.Fprintf(&b, " dated %s", doc.OrderDate)
	}
	b.WriteString(".\n\n")
	if doc.ShipTo != "" {
		fmt.Fprintf(&b, "Deliver to: %s\n", doc.ShipTo)
	}
	if d := strField(po, "expected_delivery_date"); d != "" {
		fmt.Fprintf(&b, "Deliver by: %s\n", d)
	}
	b.WriteString("\nItems:\n")
	for i, l := range doc.Lines {
		name := firstNonEmpty(l.ItemName, l.SKU)
		if l.ItemName != "" && l.SKU != "" && l.ItemName != l.SKU {
			name = l.ItemName + " (" + l.SKU + ")"
		}
		fmt.Fprintf(&b, "%d. %s - %d %s at %.2f = %.2f\n", i+1, name, l.Qty, firstNonEmpty(l.UOM, "pcs"), l.Rate, l.LineTotal)
	}
	fmt.Fprintf(&b, "\nTotal: %.2f\n", doc.GrandTotal)
	for _, t := range [][2]string{{"Payment terms", firstNonEmpty(strField(po, "payment_terms"), strField(po, "payment_term"))}, {"Delivery terms", strField(po, "delivery_terms")}} {
		if t[1] != "" {
			fmt.Fprintf(&b, "%s: %s\n", t[0], t[1])
		}
	}
	if link != "" {
		fmt.Fprintf(&b, "\nPlease confirm the quantities and dates, or tell us what you can supply, here (no login needed):\n%s\n", link)
		if until != "" {
			fmt.Fprintf(&b, "The link works until %s.\n", until)
		}
	} else {
		b.WriteString("\nPlease reply to confirm the quantities and the delivery date.\n")
	}
	fmt.Fprintf(&b, "\nThank you,\n%s\n", firstNonEmpty(doc.Buyer.Name, "Purchasing"))
	for _, s := range []string{doc.Buyer.Address, doc.Buyer.Phone, doc.Buyer.Email} {
		if s != "" {
			fmt.Fprintf(&b, "%s\n", s)
		}
	}
	return fmt.Sprintf("Purchase order %s from %s", doc.PONumber, firstNonEmpty(doc.Buyer.Name, "us")), b.String()
}
