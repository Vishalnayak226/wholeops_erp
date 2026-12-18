// engines: the 4x6-inch shipping label PDF.

package engines

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

// GenerateShippingLabelPDF returns a self-contained 4x6-inch PDF. It calls
// GenerateShippingLabel first so invoice-before-label enforcement and the
// label_generated_at stamp remain in their existing shared choke point.
func GenerateShippingLabelPDF(tenantID, bookingID string) ([]byte, error) {
	// 402.5: an Easy Ship parcel carries Amazon's own label.
	if pdf, ok, err := easyShipLabelPDF(tenantID, bookingID); ok || err != nil {
		return pdf, err
	}
	page, err := shippingLabelPage(tenantID, bookingID)
	if err != nil {
		return nil, err
	}
	return buildPagesPDF(288, 432, []string{page}), nil
}

// GenerateShippingLabelsPDF (556.2) is the labels of many bookings, one 4x6
// page each, for one print. own lists the bookings whose courier gives its own
// label (Amazon Easy Ship), and failed the ones that have none yet.
func GenerateShippingLabelsPDF(tenantID string, bookingIDs []string) (pdf []byte, own []string, failed map[string]string) {
	failed = map[string]string{}
	var pages []string
	for taskAt, id := range bookingIDs {
		TaskProgress(taskAt, len(bookingIDs))
		if _, ok, err := easyShipLabelPDF(tenantID, id); ok {
			own = append(own, id)
			continue
		} else if err != nil {
			failed[id] = err.Error()
			continue
		}
		page, err := shippingLabelPage(tenantID, id)
		if err != nil {
			failed[id] = err.Error()
			continue
		}
		pages = append(pages, page)
	}
	if len(pages) > 0 {
		pdf = buildPagesPDF(288, 432, pages)
	}
	return pdf, own, failed
}

// shippingLabelPage draws one label: who it goes to, what the courier collects,
// and the AWB as a barcode.
func shippingLabelPage(tenantID, bookingID string) (string, error) {
	if _, err := GenerateShippingLabel(tenantID, bookingID); err != nil {
		return "", err
	}
	schema, data, _, err := fetchLogisticsBooking(tenantID, bookingID)
	if err != nil {
		return "", err
	}
	awb := courierDataString(data, "awb_number")
	if awb == "" {
		return "", fmt.Errorf("booking %s has no AWB", bookingID)
	}
	var stream strings.Builder
	text := func(size, y int, line string) {
		fmt.Fprintf(&stream, "BT /F1 %d Tf 24 %d Td (%s) Tj ET\n", size, y, pdfEscape(pdfLatin(line)))
	}
	stream.WriteString("0 0 0 rg\n")
	text(18, 405, "SHIPPING LABEL")
	y := 384
	_, order, errO := fetchSalesOrder(tenantID, courierDataString(data, "order_id"))
	if errO == nil {
		text(12, y, strField(order, "customer_name"))
		y -= 15
		for _, line := range wrapWords(ShippingAddressText(order), 46, 4) {
			text(10, y, line)
			y -= 13
		}
		if phone := strField(order, "customer_phone"); phone != "" {
			text(10, y, "Ph: "+phone)
			y -= 13
		}
	}
	y -= 4
	number := firstNonEmpty(strField(order, "code"), courierDataString(data, "order_id")) // the number people know the order by
	for _, line := range []string{
		"SHIP TO PIN: " + courierDataString(data, "destination_pincode"),
		"CARRIER: " + courierDataString(data, "carrier"),
		"AWB: " + awb,
		"ORDER: " + number,
		"BOOKING: " + bookingID,
	} {
		text(10, y, line)
		y -= 13
	}
	if errO == nil {
		text(14, 108, labelPaymentLine(schema, order, data))
	}
	stream.WriteString(code128PDFCommands(awb, 24, 150, 240, 64))
	text(12, 134, awb)
	return stream.String(), nil
}

// labelPaymentLine is what the courier collects at the door: the rest of the
// bill on a COD order, nothing on a paid one.
func labelPaymentLine(schema string, order, booking map[string]interface{}) string {
	due, err := parcelCOD(schema, order, booking)
	if err != nil {
		return "COD - collect what the bill says" // never a wrong amount
	}
	if due <= 0 {
		return "PREPAID - collect nothing"
	}
	return fmt.Sprintf("COD - collect Rs %.2f", due)
}

// labelAddressLines is the same for a label printer: name, address, phone and
// what is collected.
func labelAddressLines(tenantID string, booking map[string]interface{}) []string {
	schema, order, err := fetchSalesOrder(tenantID, courierDataString(booking, "order_id"))
	if err != nil {
		return nil // a booking with no order here keeps the short label
	}
	lines := nonEmpty(append([]string{strField(order, "customer_name")}, wrapWords(ShippingAddressText(order), 42, 4)...)...)
	if phone := strField(order, "customer_phone"); phone != "" {
		lines = append(lines, "Ph: "+phone)
	}
	return append(lines, labelPaymentLine(schema, order, booking))
}

// wrapWords breaks a line at words, at most max lines of width characters.
func wrapWords(s string, width, max int) []string {
	var out []string
	line := ""
	for _, w := range strings.Fields(s) {
		if line != "" && len(line)+1+len(w) > width {
			out = append(out, line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += w
	}
	if line != "" {
		out = append(out, line)
	}
	if len(out) > max {
		out = out[:max]
	}
	return out
}

// pdfLatin keeps what the built-in PDF font can draw; a letter it cannot is
// shown as "?" and never breaks the page.
func pdfLatin(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 {
			return ' '
		}
		if r > 126 {
			return '?'
		}
		return r
	}, s)
}

func pdfEscape(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "(", "\\(")
	return strings.ReplaceAll(s, ")", "\\)")
}

func buildSinglePagePDF(width, height int, content string) []byte {
	return buildPagesPDF(width, height, []string{content})
}

// buildPagesPDF writes one page per content stream, all of one size.
func buildPagesPDF(width, height int, contents []string) []byte {
	kids := make([]string, len(contents))
	for i := range contents {
		kids[i] = fmt.Sprintf("%d 0 R", 4+2*i)
	}
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(contents)),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	for i, content := range contents {
		objects = append(objects,
			fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %d %d] /Resources << /Font << /F1 3 0 R >> >> /Contents %d 0 R >>", width, height, 5+2*i),
			fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(content), content))
	}
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")
	offsets := make([]int, len(objects)+1)
	for i, object := range objects {
		offsets[i+1] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", i+1, object)
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for i := 1; i <= len(objects); i++ {
		fmt.Fprintf(&out, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&out, "trailer << /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return out.Bytes()
}

// Code 128-B covers ordinary courier AWBs without restricting them to digits.
// The checksum and stop symbol follow ISO/IEC 15417; the PDF draws each module
// as a vector rectangle, so the result stays sharp on a 203/300-DPI printer.
func code128PDFCommands(value string, x, y, width, height float64) string {
	value = strings.ToUpper(value)
	var codes []int
	checksum := 104 // Start B
	for i, r := range value {
		code := int(r) - 32
		if code < 0 || code > 95 {
			code = int('?') - 32
		}
		codes = append(codes, code)
		checksum += code * (i + 1)
	}
	codes = append([]int{104}, codes...)
	codes = append(codes, checksum%103, 106)
	modules := 0
	for _, code := range codes {
		for _, c := range code128Patterns[code] {
			n, _ := strconv.Atoi(string(c))
			modules += n
		}
	}
	moduleWidth := width / float64(modules)
	var b strings.Builder
	pos := x
	black := true
	for _, code := range codes {
		for _, c := range code128Patterns[code] {
			n, _ := strconv.Atoi(string(c))
			w := float64(n) * moduleWidth
			if black {
				b.WriteString(fmt.Sprintf("%.3f %.3f %.3f %.3f re f\n", pos, y, w, height))
			}
			pos += w
			black = !black
		}
	}
	return b.String()
}

var code128Patterns = []string{
	"212222", "222122", "222221", "121223", "121322", "131222", "122213", "122312", "132212", "221213", "221312", "231212",
	"112232", "122132", "122231", "113222", "123122", "123221", "223211", "221132", "221231", "213212", "223112", "312131",
	"311222", "321122", "321221", "312212", "322112", "322211", "212123", "212321", "232121", "111323", "131123", "131321",
	"112313", "132113", "132311", "211313", "231113", "231311", "112133", "112331", "132131", "113123", "113321", "133121",
	"313121", "211331", "231131", "213113", "213311", "213131", "311123", "311321", "331121", "312113", "312311", "332111",
	"314111", "221411", "431111", "111224", "111422", "121124", "121421", "141122", "141221", "112214", "112412", "122114",
	"122411", "142112", "142211", "241211", "221114", "413111", "241112", "134111", "111242", "121142", "121241", "114212",
	"124112", "124211", "411212", "421112", "421211", "212141", "214121", "412121", "111143", "111341", "131141", "114113",
	"114311", "411113", "411311", "113141", "114131", "311141", "411131", "211412", "211214", "211232", "2331112",
}
