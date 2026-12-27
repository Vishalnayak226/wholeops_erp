// Stage 62/63: transaction prints and the Print Template Studio's renderer.
//
// One renderer draws a PrintTemplate layout (mm-positioned elements) over the
// print data the server assembles (GET /api/v1/print/document/{txn}/{id}) -
// the same code paints the studio canvas, the print dialog preview and the
// printed pages, so what is designed is what prints. A line-items table flows
// across pages with its column headings repeated. Around it the position
// decides: the header above it prints on the first page only, the tax
// summary, totals, words, signatures and anything else under it on the last
// page only; a page number, and an element beside the table, keep their own
// "Prints on". The brand always prints on the first page.
//
// Loaded on demand (with the calling view's ?v=) and kept out of the
// cold-core app.js/styles.css, which have a release budget. Shell services
// (apiFetch, escapeHTMLText, showApiError, ...) are the classic-script globals.

const VERSION_QUERY = new URL(import.meta.url).search;

export const tradeStylesReady = (() => {
  if (typeof document === 'undefined') return Promise.resolve(); // node tests (trade-docs.test.mjs)
  const id = 'trade-docs-css';
  if (document.getElementById(id)) return Promise.resolve();
  return new Promise(resolve => {
    const link = document.createElement('link');
    link.id = id;
    link.rel = 'stylesheet';
    link.href = '/trade-docs.css' + VERSION_QUERY;
    link.onload = () => resolve();
    link.onerror = () => resolve();
    document.head.appendChild(link);
  });
})();

const esc = (s) => window.escapeHTMLText ? window.escapeHTMLText(String(s ?? '')) : String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));

// Stage 75.2.8a: a QR element (the e-invoice's IRP-signed QR) is drawn with
// sticker-engine.js's encoder, fetched only when a layout has one. Callers
// await qrEncoderReady(layout) before renderPages.
let encodeQR = null;
export function qrEncoderReady(layout) {
  if (encodeQR || !(layout?.elements || []).some(el => el.type === 'qr')) return Promise.resolve();
  return import('./sticker-engine.js' + VERSION_QUERY).then(m => { encodeQR = m.encodeQR; }).catch(() => {});
}

function qrHTML(text) {
  const qr = encodeQR && encodeQR(text, 'M');
  if (!qr) return '';
  const n = qr.size, q = 4, cells = [];
  qr.modules.forEach((row, y) => row.forEach((on, x) => { if (on) cells.push(`M${x + q},${y + q}h1v1h-1z`); }));
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${n + 2 * q} ${n + 2 * q}" width="100%" height="100%" preserveAspectRatio="xMinYMin meet" shape-rendering="crispEdges"><rect width="100%" height="100%" fill="#fff"/><path d="${cells.join('')}" fill="#000"/></svg>`;
}

// Stage 106.3: a roll (till receipt paper) is one page whose length follows
// the bill - the height here is only the designer's canvas.
// 509.1: a 4x6 label roll for the till bill - a roll, so the bill is as long
// as it needs (a TSPL printer cuts it into labels, 509.2).
export const PAGE_SIZES = { A4: [210, 297], A5: [148, 210], Letter: [215.9, 279.4], '80 mm roll (3 inch)': [80, 200], '58 mm roll (2 inch)': [58, 200],
  '4 inch roll (4x6 label)': [101.6, 152.4] };
export const PX_PER_MM = 96 / 25.4;
export const isRollPage = (page) => /roll/i.test(page?.size || '');

export function pageDims(page) {
  const [w, h] = PAGE_SIZES[page?.size] || PAGE_SIZES.A4;
  return page?.orientation === 'landscape' && !isRollPage(page) ? [h, w] : [w, h];
}

// A rendered page's own height in mm - a roll's is the bill's length.
export const renderedHeightMM = (page, layout) => parseFloat(page?.style.height) || pageDims(layout.page)[1];

export const TRANSACTIONS = [
  { key: 'PurchaseOrder', label: 'Purchase Order', doctype: 'PurchaseOrder' },
  { key: 'VendorPO', label: 'Vendor PO (copy for the vendor)', doctype: 'PurchaseOrder' },
  { key: 'GRN', label: 'Goods Receipt Note', doctype: 'GRN' },
  { key: 'TransferOut', label: 'Transfer Out (dispatch challan)', doctype: 'TransferOrder' },
  { key: 'TransferIn', label: 'Transfer In (receipt)', doctype: 'TransferOrder' },
  { key: 'DebitNote', label: 'Debit Note', doctype: 'DebitNote' },
  { key: 'VendorCreditNote', label: 'Credit Note (to vendor)', doctype: 'VendorCreditNote' },
  // Stage 71: the standard print formats pack.
  { key: 'GRNVendorCopy', label: 'Vendor Copy (goods receipt acknowledgement)', doctype: 'GRN' },
  { key: 'PurchaseReturn', label: 'Purchase Return (return to vendor)', doctype: 'PurchaseReturn' },
  { key: 'CreditNote', label: 'Credit Note (to customer)', doctype: 'CreditNote' },
  { key: 'SalesReturn', label: 'Sales Return', doctype: 'ReturnRequest' },
  // Stage 85.D2: a till sale to a GSTIN buyer.
  { key: 'POSTaxInvoice', label: 'Tax Invoice (GST bill from the till)', doctype: 'POSCart' },
  // Stage 98.1: order and package bills.
  { key: 'SalesInvoice', label: 'Sales Invoice', doctype: 'SalesInvoice' },
  // Stage 88: the OMS bill made at Pack (the customer's GST invoice) and the
  // pick list of one fulfillment task.
  { key: 'OMSBill', label: 'OMS Bill', doctype: 'OMSBill' },
  { key: 'PickList', label: 'Pick List', doctype: 'FulfillmentTask' },
  // Stage 130.16 (74.3.1): goods out without a sale.
  { key: 'DeliveryChallan', label: 'Delivery Challan', doctype: 'DeliveryChallan' },
  // Stage 130.17 (127.3.2): printed from their invoice's payments, or a party.
  { key: 'ReceiptVoucher', label: 'Receipt Voucher', doctype: 'SalesInvoice', only: true },
  { key: 'PaymentVoucher', label: 'Payment Voucher', doctype: 'VendorInvoice', only: true },
  { key: 'CustomerStatement', label: 'Customer Statement', doctype: 'Customer', only: true },
  { key: 'VendorStatement', label: 'Vendor Statement', doctype: 'Vendor', only: true }
];
// Stage 127.3: a transaction with no format of its own prints by its doctype
// ("JournalVoucher" reads "Journal Voucher").
export const txnLabel = (k) => (TRANSACTIONS.find(t => t.key === k) || {}).label || String(k || '').replace(/([a-z])([A-Z])/g, '$1 $2');

// ---------------------------------------------------------------------------
// Values
// ---------------------------------------------------------------------------

export function resolvePath(obj, path) {
  if (!obj || !path) return undefined;
  let cur = obj;
  for (const part of String(path).split('.')) {
    if (cur == null) return undefined;
    cur = cur[part];
  }
  return cur;
}

const moneyFmt = new Intl.NumberFormat('en-IN', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
const qtyFmt = new Intl.NumberFormat('en-IN', { maximumFractionDigits: 3 });

export function formatValue(v, fmt) {
  if (v === undefined || v === null || v === '') return '';
  if (typeof v === 'object') return '';
  switch (fmt) {
    case 'money': return isNaN(Number(v)) ? String(v) : moneyFmt.format(Number(v));
    case 'inr': return isNaN(Number(v)) ? String(v) : `${Number(v) < 0 ? '-' : ''}₹${moneyFmt.format(Math.abs(Number(v)))}`; // 620.2
    // Stage 94.15: an MRP is a whole rupee; one saved with paise keeps them.
    case 'rupee': return isNaN(Number(v)) ? String(v) : (Number.isInteger(Number(v)) ? qtyFmt.format(Number(v)) : moneyFmt.format(Number(v)));
    case 'qty': return isNaN(Number(v)) ? String(v) : qtyFmt.format(Number(v));
    case 'percent': return isNaN(Number(v)) ? String(v) : `${qtyFmt.format(Number(v))}%`;
    case 'date': {
      // Ask 564: dd/mm/yyyy, or the client's own date order (47.14.2a).
      const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(String(v));
      if (!m) return String(v);
      const order = typeof state !== 'undefined' ? state.localization?.date_order : '';
      return order === 'MDY' ? `${m[2]}/${m[3]}/${m[1]}` : order === 'YMD' ? `${m[1]}/${m[2]}/${m[3]}` : `${m[3]}/${m[2]}/${m[1]}`;
    }
    default:
      return typeof v === 'boolean' ? (v ? 'Yes' : 'No') : String(v);
  }
}

// guessFormat picks a sensible format for a key when the template set none.
export function guessFormat(key) {
  const k = String(key || '').split('.').pop();
  if (/^(mrp|old_mrp|current_mrp|suggested_mrp)$/.test(k)) return 'rupee';
  if (/^(rate|mrp|taxable|cgst|sgst|igst|tax|amount|grand_total|round_off|po_rate|invoice_rate|rate_difference|po_value|invoice_value|invoice_gst|invoice_total|vendor_invoice_amount|invoice_amount_difference|total_amount|standard_cost|sale_price|gst_amount|total_with_gst|original_taxable|original_disc|discount|list_rate|disc_amount)$/.test(k)) return 'money';
  if (/(^|_)qty$|^qty|line_count/.test(k)) return 'qty';
  if (/gst_rate$/.test(k)) return 'percent';
  if (/date$|^date$/.test(k)) return 'date';
  return 'text';
}

// fillTokens replaces {path} or {path|format} in text from ctx.
export function fillTokens(text, ctx) {
  return String(text || '').replace(/\{([a-zA-Z0-9_.]+)(?:\|([a-z]+))?\}/g, (_, path, fmt) => formatValue(resolvePath(ctx, path), fmt || guessFormat(path)));
}

function tokensAllBlank(text, ctx) {
  const toks = [...String(text || '').matchAll(/\{([a-zA-Z0-9_.]+)(?:\|[a-z]+)?\}/g)];
  return toks.length > 0 && toks.every(m => formatValue(resolvePath(ctx, m[1])) === '');
}

// ---------------------------------------------------------------------------
// Built-in standard layouts (Stage 62.4: the "std print profile")
// ---------------------------------------------------------------------------

let nextId = 1;
export const newElementId = () => `e${Date.now().toString(36)}${(nextId++).toString(36)}`;

const col = (key, label, width, extra = {}) => ({ key, label, width, align: extra.align || (['text', 'image'].includes(extra.format || guessFormat(key)) && key !== 'sr' ? 'left' : 'right'), format: extra.format || guessFormat(key), ...extra });

// Stage 71: columns, header fields, totals and signatures follow the user's
// "Standard ERP Transaction Print Formats" pack. Fields the ERP does not hold
// (bin per line, cess, vehicle / LR, payment terms...; IRN outside the credit
// note, Stage 75.2.8a) are left out
// rather than printed empty.
const TXN_COLUMNS = {
  PurchaseOrder: [col('sr', 'Ln', 4, { align: 'center' }), col('item_code', 'Item / Barcode', 20), col('description', 'Description / Variant', 38), col('hsn_code', 'HSN', 9), col('uom', 'UOM', 7), col('qty', 'Qty', 8), col('rate', 'Unit Price', 12), col('gst_rate', 'Tax %', 7), col('amount', 'Line Total', 14)],
  VendorPO: [col('sr', 'Ln', 4, { align: 'center' }), col('image', 'Image', 16, { format: 'image', align: 'center' }), col('item_code', 'Item / Barcode', 18), col('description', 'Description / Variant', 32), col('hsn_code', 'HSN', 9), col('uom', 'UOM', 7), col('qty', 'Qty', 8), col('rate', 'Unit Price', 12), col('gst_rate', 'Tax %', 7), col('amount', 'Line Total', 14)],
  GRN: [col('sr', 'Ln', 4, { align: 'center' }), col('item_code', 'Barcode / Item', 17), col('description', 'Design / Variant', 20), col('po_qty', 'PO Qty', 10), col('qty', 'Received', 10), col('accepted_qty', 'Accepted', 10), col('rejected_qty', 'Rejected', 10), col('damaged_qty', 'Damaged', 10), col('qc_status', 'QC Status', 11, { align: 'left' }), col('variance_reason', 'Variance Reason', 12)], // 132.25: quantity headings 10 wide so they never break mid-word
  GRNVendorCopy: [col('sr', 'Ln', 4, { align: 'center' }), col('item_code', 'Item / Barcode', 18), col('description', 'Description', 27), col('po_qty', 'Ordered Qty', 10), col('qty', 'Delivered Qty', 10), col('accepted_qty', 'Accepted Qty', 10), col('rejected_qty', 'Rejected Qty', 10), col('damaged_qty', 'Damaged Qty', 11), col('variance_reason', 'Remarks', 18)],
  PurchaseReturn: [col('sr', 'Ln', 4, { align: 'center' }), col('item_code', 'Barcode / Item', 16), col('description', 'Description', 27), col('received_qty', 'Received Qty', 9), col('return_qty', 'Return Qty', 9), col('uom', 'UOM', 6), col('rate', 'Rate', 11), col('gst_rate', 'Tax %', 7), col('taxable', 'Return Value', 13), col('reason', 'Reason', 16)],
  DeliveryChallan: [col('sr', 'Ln', 4, { align: 'center' }), col('item_code', 'Item', 16), col('description', 'Description', 30), col('hsn_code', 'HSN', 9), col('batch_no', 'Lot', 10), col('uom', 'UOM', 7), col('qty', 'Qty', 8), col('taxable', 'Value', 13), col('expected_return', 'Expected back', 12)],
  TransferOut: [col('sr', 'Ln', 4, { align: 'center' }), col('item_code', 'Barcode / Combination', 18), col('description', 'Description', 31), col('hsn_code', 'HSN', 9), col('uom', 'UOM', 7), col('requested_qty', 'Requested Qty', 10), col('shipped_qty', 'Shipped Qty', 10), col('rate', 'Value / Unit', 11), col('taxable', 'Value', 13)],
  TransferIn: [col('sr', 'Ln', 4, { align: 'center' }), col('item_code', 'Barcode / Combination', 20), col('description', 'Description', 36), col('shipped_qty', 'Shipped Qty', 11), col('received_qty', 'Received Qty', 11), col('short_qty', 'Short', 9), col('reason', 'Reason', 22)],
  DebitNote: [col('sr', 'Ln', 4, { align: 'center' }), col('item_code', 'Item', 15), col('hsn_code', 'HSN', 8), col('description', 'Description / Reason', 28), col('original_taxable', 'Original Taxable', 13), col('taxable', 'Debit Taxable', 13), col('cgst', 'CGST', 10), col('sgst', 'SGST', 10), col('igst', 'IGST', 10), col('amount', 'Debit Total', 13)],
  CreditNote: [col('sr', 'Ln', 5, { align: 'center' }), col('description', 'Description / Reason', 120), col('amount', 'Credit Amount', 30)],
  POSTaxInvoice: [col('sr', 'Ln', 4, { align: 'center' }), col('item_code', 'Item / Barcode', 16), col('description', 'Description', 30), col('hsn_code', 'HSN', 9), col('qty', 'Qty', 7), col('rate', 'Rate (incl. GST)', 12), col('discount', 'Discount', 10), col('taxable', 'Taxable', 12), col('gst_rate', 'GST %', 7), col('amount', 'Amount', 13)],
  SalesReturn: [col('sr', 'Ln', 4, { align: 'center' }), col('item_code', 'Barcode', 16), col('description', 'Item / Description', 28), col('original_qty', 'Original Qty', 9), col('return_qty', 'Return Qty', 9), col('mrp', 'MRP', 11), col('original_disc', 'Original Disc.', 11), col('tax', 'Tax', 10), col('amount', 'Refund Value', 13), col('condition', 'Condition', 12)]
};
TXN_COLUMNS.VendorCreditNote = TXN_COLUMNS.DebitNote.map(c => ({ ...c,
  label: { taxable: 'Credit Taxable', amount: 'Credit Total' }[c.key] || c.label }));

// The field grid under the parties: [text, column, row]. column 0 / 1 is the
// left / right half, 2 the full width. A piece whose fields are all blank
// drops out instead of printing a label with nothing after it.
const TXN_INFO = {
  // Stage 130.16 (74.3.2): the commercial terms, and the GRN's challan and transport.
  PurchaseOrder: [['Ship to: {ship_to.name}, {ship_to.address} {ship_to.city}', 2, 0], ['Price basis: {fields.gst_mode} of GST', 0, 1], ['Currency: {fields.currency}', 1, 1], ['Buyer: {audit.created_by}', 0, 2],
    ['Payment term: {fields.payment_terms}', 1, 2], ['Delivery terms: {fields.delivery_terms}', 0, 3], ['Expected delivery: {fields.expected_delivery_date|date}', 1, 3],
    ['Freight paid by: {fields.freight_by}', 0, 4], ['Vendor contact: {fields.vendor_contact}', 1, 4], ['Quote valid until: {fields.quote_valid_until|date}', 0, 5]],
  GRN: [['PO No.: {fields.po_numbers}', 0, 0], ['Vendor invoice: {fields.vendor_invoice_no}', 1, 0], ['ASN: {fields.asn_id}', 0, 1], ['Invoice date: {fields.vendor_invoice_date|date}', 1, 1],
    ['Vendor challan: {fields.vendor_challan_no}', 0, 2], ['Challan date: {fields.vendor_challan_date|date}', 1, 2], ['LR / AWB: {fields.lr_awb_no}', 0, 3], ['Vehicle: {fields.vehicle_no}', 1, 3],
    ['Transporter: {fields.transporter}', 0, 4], ['Packages: {fields.package_count}', 1, 4]],
  PurchaseReturn: [['Original PO: {fields.po_numbers}', 0, 0], ['Original GRN: {fields.grn_id}', 1, 0], ['Vendor invoice: {fields.vendor_invoice_no}', 0, 1], ['Invoice date: {fields.vendor_invoice_date|date}', 1, 1], ['Return reason: {fields.reason}', 0, 2], ['Linked debit note: {fields.debit_note_id}', 1, 2]],
  DeliveryChallan: [['Purpose: {fields.purpose}', 0, 0], ['{fields.returnable_text}', 1, 0], ['Transport: {fields.transport_mode} {fields.vehicle_no}', 0, 1], ['LR / AWB: {fields.lr_awb_no}', 1, 1],
    ['Transporter: {fields.transporter} {fields.transporter_id}', 0, 2], ['Packages: {fields.package_count}', 1, 2], ['E-way bill: {fields.ewb_required} - {fields.ewb_reason}', 2, 3], ['Reference: {fields.reference}', 0, 4]],
  TransferOut: [['Master transfer order: {number}', 0, 0], ['Transfer type: {fields.supply_type}', 1, 0], ['Value basis: {fields.value_basis}', 0, 1], ['Stock status after posting: {fields.stock_status_after}', 1, 1]],
  TransferIn: [['Master transfer order: {number}', 0, 0], ['Receipt status: {fields.receipt_status}', 1, 0], ['Transfer type: {fields.supply_type}', 0, 1], ['Stock status after posting: {fields.stock_status_after}', 1, 1]],
  DebitNote: [['Original invoice no.: {fields.original_invoice_no}', 0, 0], ['Original invoice date: {fields.original_invoice_date|date}', 1, 0], ['Against GRN: {fields.grn_id}', 0, 1], ['PO: {fields.po_numbers}', 1, 1], ['Document direction: {fields.document_direction}', 0, 2], ['Place of supply: {fields.place_of_supply}', 1, 2], ['Reason: {fields.reason}', 2, 3]],
  CreditNote: [['Original invoice no.: {fields.original_invoice_no}', 0, 0], ['Original invoice date: {fields.original_invoice_date|date}', 1, 0], ['Reason: {fields.reason}', 2, 1]],
  POSTaxInvoice: [['Buyer GSTIN: {fields.buyer_gstin}', 0, 0], ['Place of supply: {fields.place_of_supply}', 1, 0], ['Supply: {fields.supply_type} · Reverse charge: {fields.reverse_charge}', 0, 1], ['Payment: {fields.payment_mode}', 1, 1],
    ['Buyer PO: {fields.po_number}', 0, 2], ['PO date: {fields.po_date|date}', 1, 2], ['Ship to: {ship_to.name}, {ship_to.address} {ship_to.city} {ship_to.pincode} {ship_to.state}', 2, 3],
    ['Remarks: {fields.remarks}', 2, 4]], // ask 260.3
  SalesReturn: [['Original bill no.: {fields.original_order}', 0, 0], ['Original bill date: {fields.original_invoice_date|date}', 1, 0], ['Refund method: {fields.refund_method}', 0, 1], ['Refund no.: {fields.refund_no}', 1, 1], ['Return type: {fields.return_type}', 0, 2]]
};
TXN_INFO.VendorPO = TXN_INFO.PurchaseOrder;
TXN_INFO.GRNVendorCopy = TXN_INFO.GRN;
TXN_INFO.VendorCreditNote = TXN_INFO.DebitNote;

const tot = (key, label, extra = {}) => ({ key: `totals.${key}`, label, ...extra });
const TAX_ROWS = [tot('cgst', 'CGST', { when: 'intra', hideZero: true }), tot('sgst', 'SGST', { when: 'intra', hideZero: true }), tot('igst', 'IGST', { when: 'inter', hideZero: true })];
const TXN_TOTALS = {
  PurchaseOrder: [tot('taxable', 'Subtotal'), ...TAX_ROWS, tot('round_off', 'Round off', { hideZero: true }), tot('grand_total', 'PO Total', { strong: true })],
  GRN: [tot('po_qty', 'Total PO qty'), tot('qty', 'Total received'), tot('accepted_qty', 'Accepted', { strong: true }), tot('rejected_qty', 'Rejected'), tot('damaged_qty', 'Damaged', { hideZero: true })],
  GRNVendorCopy: [tot('po_qty', 'Total ordered'), tot('qty', 'Total delivered'), tot('accepted_qty', 'Accepted', { strong: true }), tot('rejected_qty', 'Rejected'), tot('damaged_qty', 'Damaged', { hideZero: true })],
  PurchaseReturn: [tot('return_qty', 'Total returned qty'), tot('taxable', 'Taxable return value'), tot('tax', 'Tax adjustment'), tot('round_off', 'Round off', { hideZero: true }), tot('grand_total', 'Total return value', { strong: true })],
  DeliveryChallan: [tot('qty', 'Total pieces'), tot('taxable', 'Declared value', { strong: true })],
  TransferOut: [tot('shipped_qty', 'Total pieces'), tot('taxable', 'Value'), ...TAX_ROWS, tot('grand_total', 'Total value', { strong: true })],
  TransferIn: [tot('shipped_qty', 'Total shipped'), tot('received_qty', 'Total received', { strong: true }), tot('short_qty', 'Short')],
  DebitNote: [tot('taxable', 'Taxable amount debited'), tot('tax', 'Tax debited'), tot('round_off', 'Round off', { hideZero: true }), tot('grand_total', 'Total debit note', { strong: true })],
  VendorCreditNote: [tot('taxable', 'Taxable amount credited'), tot('tax', 'Tax credited'), tot('round_off', 'Round off', { hideZero: true }), tot('grand_total', 'Total credit note', { strong: true })],
  CreditNote: [tot('round_off', 'Round off', { hideZero: true }), tot('grand_total', 'Total credit note', { strong: true })],
  POSTaxInvoice: [tot('taxable', 'Taxable value'), ...TAX_ROWS, tot('round_off', 'Round off', { hideZero: true }), tot('grand_total', 'Invoice total', { strong: true })],
  SalesReturn: [tot('taxable', 'Return subtotal'), tot('tax', 'Tax reversal'), tot('round_off', 'Round off', { hideZero: true }), tot('grand_total', 'Net refund / credit', { strong: true })]
};
TXN_TOTALS.VendorPO = TXN_TOTALS.PurchaseOrder;

const TXN_SIGNATURES = {
  PurchaseOrder: ['Prepared By', 'Approved By', 'Supplier Acceptance'],
  GRN: ['Received By', 'QC / Verification', 'Posted By / Approver'],
  GRNVendorCopy: ['Vendor / Driver', 'Received By', 'Security / Gate'],
  PurchaseReturn: ['Prepared / Packed By', 'Approved By', 'Vendor / Transporter'],
  TransferOut: ['Picked / Packed By', 'Dispatched By', 'Transporter / Handover'],
  TransferIn: ['Received By', 'Verified By', 'Posted / Approved By'],
  DebitNote: ['Prepared By', 'Approved By', 'Authorised Signatory'],
  SalesReturn: ['Processed By', 'Verified / Approved By', 'Customer Acknowledgement'],
  POSTaxInvoice: ['Prepared By', "Customer's Signature", 'Authorised Signatory']
};
TXN_SIGNATURES.VendorPO = TXN_SIGNATURES.PurchaseOrder;
TXN_SIGNATURES.VendorCreditNote = TXN_SIGNATURES.CreditNote = TXN_SIGNATURES.DebitNote;
// Stage 98.1: a Sales Invoice is laid out like the till's tax invoice.
TXN_COLUMNS.SalesInvoice = TXN_COLUMNS.POSTaxInvoice;
TXN_INFO.SalesInvoice = [['Buyer GSTIN: {fields.buyer_gstin}', 0, 0], ['Sales order: {fields.sales_order}', 1, 0], ['Customer reference: {fields.customer_reference}', 0, 1], ['Place of supply: {fields.place_of_supply}', 1, 1], ['{fields.export_declaration}', 0, 2], ['{fields.export_details}', 0, 3]];
TXN_TOTALS.SalesInvoice = TXN_TOTALS.POSTaxInvoice;
TXN_SIGNATURES.SalesInvoice = TXN_SIGNATURES.POSTaxInvoice;
TXN_COLUMNS.OMSBill = TXN_COLUMNS.SalesInvoice;
TXN_INFO.OMSBill = TXN_INFO.SalesInvoice;
TXN_TOTALS.OMSBill = TXN_TOTALS.SalesInvoice;
TXN_SIGNATURES.OMSBill = TXN_SIGNATURES.SalesInvoice;
TXN_COLUMNS.PickList = [col('sr', 'Ln', 4, { align: 'center' }), col('image', 'Image', 14, { format: 'image', align: 'center' }), col('item_code', 'Barcode / Item', 22), col('description', 'Description', 30), col('bin_location', 'Bin (zone/aisle/rack)', 26, { format: 'text' }), col('uom', 'UOM', 8), col('qty', 'To pick', 12), col('picked_mark', 'Picked', 14, { format: 'text' })];
TXN_INFO.PickList = [['Order: {fields.sales_order}', 0, 0], ['Customer: {fields.customer}', 1, 0]];
TXN_TOTALS.PickList = [tot('qty', 'Total pieces', { strong: true })];
TXN_SIGNATURES.PickList = ['Picked By', 'Checked By', 'Packed By'];

// Prints that carry no money (quantities only) have no tax summary and no
// amount in words.
const QTY_ONLY = { GRN: 1, GRNVendorCopy: 1, TransferIn: 1, CreditNote: 1, PickList: 1 };
// The one note the pack prints on the document itself.
const TXN_NOTE = {
  GRNVendorCopy: 'This acknowledges the quantity received at this location. It is not a confirmation of invoice acceptance, payment approval, final QC acceptance or agreed valuation.'
};

// Stage 87: a PO whose lines carry attributes (Colour, Size...) prints one
// column per attribute beside the item name, instead of "name · values".
function withAttributeColumns(columns, txn, doc) {
  const attrs = (doc && doc.attribute_columns) || [];
  const i = columns.findIndex(c => c.key === 'description');
  if (!attrs.length || i < 0 || !(txn === 'PurchaseOrder' || txn === 'VendorPO')) return columns;
  return [...columns.slice(0, i), col('item_name', 'Description', Math.max(14, columns[i].width - 7 * attrs.length)),
    ...attrs.map(a => col(`attributes.${a.code}`, a.label, 7, { format: 'text' })), ...columns.slice(i + 1)];
}

export function defaultLayout(txn, doc) {
  const blockTitle = { PurchaseOrder: 'Bill to', VendorPO: 'Bill to', GRN: 'Received at', GRNVendorCopy: 'Received at', PurchaseReturn: 'Dispatched from', TransferOut: 'From location', TransferIn: 'To location', DebitNote: 'Issuer', VendorCreditNote: 'Issuer', CreditNote: 'Issuer', SalesReturn: 'Store', POSTaxInvoice: 'Supplier', SalesInvoice: 'Supplier', OMSBill: 'Supplier', PickList: 'Pick at' }[txn] || 'From';
  const E = (o) => ({ id: newElementId(), fontSize: 9, align: 'left', pages: 'first', ...o });
  // Stage 127.3: a transaction with no format of its own - the server sends
  // its header rows, line columns and totals (engines/print_generic.go).
  const G = !TXN_COLUMNS[txn] && doc && doc.fields && doc.fields.generic_print;
  const info = G ? (G.header || []).slice(0, 16).map((h, i) => [`${h.label}: {fields.${h.key}}`, i % 2, Math.floor(i / 2)]) : (TXN_INFO[txn] || []);
  // 683.3: the coupon a till bill earned and its customer's referral code, a
  // row each under the header - no row, and nothing moves, when it has neither.
  const visitRows = txn === 'POSTaxInvoice' ? String((doc && doc.fields && doc.fields.next_coupon) || '').split('\n').filter(Boolean).length : 0;
  const infoRows = info.reduce((n, i) => Math.max(n, i[2] + 1), 0) + visitRows;
  const tableY = 63 + infoRows * 5 + 2;
  const noMoney = G ? !(G.columns || []).some(c => c.key === 'amount') : !!QTY_ONLY[txn];
  const genericColumns = () => {
    const cs = G.columns || [];
    const share = Math.max(8, Math.floor((96 - (cs.some(c => c.key === 'item_name') ? 28 : 0)) / Math.max(1, cs.filter(c => c.key !== 'sr' && c.key !== 'item_name').length)));
    return cs.map(c => col(c.key, c.label, c.key === 'sr' ? 4 : (c.key === 'item_name' ? 28 : share)));
  };
  const note = TXN_NOTE[txn];
  const signs = TXN_SIGNATURES[txn] || TXN_SIGNATURES.DebitNote;
  // Stage 130.16 (74.3.4): the legal entity's approved logo, left of the brand.
  const logo = doc && doc.brand && doc.brand.logo;
  return {
    version: 1,
    page: { size: 'A4', orientation: 'portrait', margin: 10, font: 'Inter, Arial, sans-serif' },
    elements: [
      ...(logo ? [E({ type: 'image', src: logo, x: 10, y: 6, w: 18, h: 12 })] : []),
      E({ type: 'field', key: 'brand.name', x: logo ? 30 : 10, y: 8, w: logo ? 85 : 105, h: 9, fontSize: 16, bold: true }),
      E({ type: 'text', text: 'Financial year: {fields.financial_year}', x: 10, y: 17, w: 80, h: 4.5, fontSize: 8 }),
      E({ type: 'text', text: 'Status: {status}', x: 10, y: 21.5, w: 80, h: 4.5, fontSize: 8 }),
      E({ type: 'field', key: 'title', x: 105, y: 8, w: 95, h: 7, fontSize: 12, bold: true, align: 'right' }),
      E({ type: 'text', text: 'No: {number}', x: 125, y: 15, w: 75, h: 5, align: 'right' }),
      E({ type: 'text', text: 'Date: {date|date}', x: 125, y: 20, w: 75, h: 5, align: 'right' }),
      E({ type: 'line', x: 10, y: 27, w: 190, h: 0.4, thickness: 0.4 }),
      E({ type: 'block', block: 'store', title: blockTitle, x: 10, y: 30, w: 93, h: 30, border: true }),
      E({ type: 'block', block: 'party', title: '{party_title}', x: 107, y: 30, w: 93, h: 30, border: true }),
      ...info.map(([text, c, r]) => E({ type: 'text', text, x: c === 1 ? 107 : 10, y: 62 + r * 5, w: c === 2 ? 190 : 93, h: 5, fontSize: 8 })),
      ...(visitRows ? [E({ type: 'text', text: '{fields.next_coupon}', x: 10, y: 62 + (infoRows - visitRows) * 5, w: 190, h: visitRows * 5, fontSize: 8, bold: true })] : []),
      E({ type: 'table', x: 10, y: tableY, w: 190, h: 218 - tableY, columns: G ? genericColumns() : withAttributeColumns(TXN_COLUMNS[txn] || TXN_COLUMNS.PurchaseOrder, txn, doc), fontSize: 8, headerBg: '#f1f3f5', imageSize: 14, pages: 'all' }),
      ...(noMoney || G ? [] : [E({ type: 'taxSummary', x: 10, y: 222, w: 112, h: 30, fontSize: 8, pages: 'last' })]),
      ...(G && !(G.totals || []).length ? [] : [E({ type: 'totals', x: 128, y: 222, w: 72, h: 32, fontSize: 9, pages: 'last', rows: G ? G.totals.map(t => ({ key: t.key, label: t.label, format: t.format })) : (TXN_TOTALS[txn] || TXN_TOTALS.PurchaseOrder) })]),
      ...(noMoney ? [] : [E({ type: 'text', text: 'Amount in words: {amount_in_words}', x: 10, y: 255, w: 190, h: 6, fontSize: 8.5, italic: true, pages: 'last' })]),
      // Stage 127.4: a bill carries the seller's bank and terms (its Legal
      // Entity's), and every print its profile's footer line - each blank,
      // so nothing prints, until they are set.
      ...(['SalesInvoice', 'OMSBill', 'POSTaxInvoice'].includes(txn) ? [
        E({ type: 'text', text: 'Bank: {store.bank}', x: 10, y: 262, w: 190, h: 4, fontSize: 7.5, pages: 'last' }),
        E({ type: 'text', text: '{store.terms}', x: 10, y: 266, w: 190, h: 4, fontSize: 7.5, pages: 'last' })
      ] : []),
      E({ type: 'text', text: '{fields.profile_footer}', x: 10, y: 270, w: 190, h: 4, fontSize: 7.5, align: 'center', pages: 'last' }),
      ...(note ? [E({ type: 'text', text: note, x: 10, y: 222, w: 112, h: 18, fontSize: 8, italic: true, border: true, pages: 'last' })] : []),
      // Stage 75.2.8a: an e-invoiced credit note's IRN, Ack and signed QR
      // (all blank, so nothing prints, for a note that is not e-invoiced);
      // "IRN PENDING" in the same place while it is on its way.
      ...(txn === 'CreditNote' || txn === 'SalesInvoice' || txn === 'OMSBill' || txn === 'POSTaxInvoice' ? [ // 215.19: a B2B till bill too
        E({ type: 'qr', key: 'fields.irn_signed_qr', x: 10, y: 222, w: 30, h: 30, pages: 'last' }),
        E({ type: 'text', text: '{fields.irn_status}', x: 42, y: 222, w: 80, h: 6, fontSize: 10, bold: true, pages: 'last' }),
        E({ type: 'text', text: 'IRN: {fields.irn}', x: 42, y: 222, w: 80, h: 12, fontSize: 7.5, pages: 'last' }),
        E({ type: 'text', text: 'Ack No: {fields.irn_ack_no}', x: 42, y: 234.5, w: 80, h: 5, fontSize: 8, pages: 'last' }),
        E({ type: 'text', text: 'Ack Date: {fields.irn_ack_date}', x: 42, y: 239.5, w: 80, h: 5, fontSize: 8, pages: 'last' })
      ] : []),
      ...signs.flatMap((label, i) => [
        E({ type: 'line', x: 10 + i * 65, y: 275, w: 55, h: 0.3, thickness: 0.3, pages: 'last' }),
        E({ type: 'text', text: label, x: 10 + i * 65, y: 276, w: 55, h: 5, fontSize: 8, align: 'center', pages: 'last' })
      ]),
      E({ type: 'text', text: 'Created: {audit.created_by} {audit.created_at}', x: 10, y: 283, w: 62, h: 4, fontSize: 6.5, pages: 'last' }),
      E({ type: 'text', text: 'Approved: {audit.approved_by} {audit.approved_at}', x: 72, y: 283, w: 62, h: 4, fontSize: 6.5, pages: 'last' }),
      E({ type: 'text', text: 'Printed: {audit.printed_by} {audit.printed_at}', x: 134, y: 283, w: 66, h: 4, fontSize: 6.5, align: 'right', pages: 'last' }),
      E({ type: 'pageNo', x: 10, y: 288, w: 190, h: 5, fontSize: 7, align: 'center', pages: 'all' })
    ]
  };
}

// Stage 106.3: the till's bill on 80 mm receipt paper - shop header, one
// row per item with its barcode, HSN and design under the name, totals, the
// HSN-wise GST table and a thank-you line. Every piece is an ordinary element,
// so a copy saved in the Print Template Studio can be changed freely (logo,
// website, CIN, terms...). ROLL_TEMPLATE_ID is how the print dialog offers it.
export const ROLL_TEMPLATE_ID = 'builtin-roll-80';
// 346.4: a till bill's discounts, a row for each type it has (BuildReceiptPayload's
// words); "Offer discount" only for a bill whose offers were not kept by type.
const POS_DISCOUNT_ROWS = [['manual_item', 'Manual item (in price)'], ['manual_bill', 'Manual bill discount'],
  ['offer_bill', 'Offer bill discount'], ['offer_item', 'Offer item discount'], ['coupon', 'Coupon discount'],
  ['voucher', 'Issued coupon discount'], ['offers', 'Offer discount']]
  .map(([k, label]) => ({ key: `fields.discount_${k}`, label, format: 'money', hideZero: true }));
// 346.5: an online order's bill names the channel's discounts the same way.
TXN_TOTALS.SalesInvoice = TXN_TOTALS.OMSBill = [...POS_DISCOUNT_ROWS, ...TXN_TOTALS.POSTaxInvoice];
export const offersRollBill = (txn) => txn === 'POSTaxInvoice' || txn === 'SalesInvoice';
export function rollBillLayout(txn, paper = '') {
  const E = (o) => ({ id: newElementId(), fontSize: 7.5, align: 'left', pages: 'first', ...o });
  const W = 72, X = 4;
  const c = (key, label, width, extra) => col(key, label, width, extra);
  // Stage 130.16 (74.3.4): a 58 mm roll when the print profile says so - the
  // same receipt, narrowed.
  if (/^58/.test(String(paper))) {
    const k = 50 / 72;
    const wide = rollBillLayout(txn);
    wide.page.size = '58 mm roll (2 inch)';
    // 620.2: the totals take the whole width, with the quantity on a line above.
    wide.elements = wide.elements.map(el => (el.type === 'totals' ? { ...el, x: X, w: W, y: el.y + 4, h: el.h - 4 }
      : /Total Qty/.test(el.text) ? { ...el, w: W, h: 3.5, text: el.text.replace('\n', '  ') } : el))
      .map(el => ({ ...el, x: X + (el.x - X) * k, w: el.w * k, fontSize: (el.fontSize || 7.5) * 0.9,
      columns: el.columns && el.columns.map(cl => ({ ...cl, width: cl.width * k })) }));
    return wide;
  }
  // 509.1: a 4x6 label roll - the same receipt, 88 mm of print across the
  // 101.6 mm label (6.8 mm a side), type and spacing 15% larger.
  if (/^4 inch/.test(String(paper))) {
    const k = 88 / 72, v = 1.15, X4 = 6.8;
    const four = rollBillLayout(txn);
    four.page.size = '4 inch roll (4x6 label)';
    four.elements = four.elements.map(el => ({ ...el, x: X4 + (el.x - X) * k, w: el.w * k, y: el.y * v,
      h: el.type === 'line' ? el.h : el.h * v, fontSize: (el.fontSize || 7.5) * v,
      columns: el.columns && el.columns.map(cl => ({ ...cl, width: cl.width * k })) }));
    return four;
  }
  return {
    version: 1,
    page: { size: '80 mm roll (3 inch)', orientation: 'portrait', margin: 3, font: 'Arial, sans-serif', dense: true, foot: 'bottom' },
    elements: [
      // 620.1, 620.2 (owner): each thing once and in the order Rule 46 lists it.
      // Seller and address; bill, customer and mobile; the items; and, at the
      // foot of a label, the totals, the tax by HSN and the closing lines.
      E({ type: 'field', key: 'brand.name', x: X, y: 3, w: W, h: 6, fontSize: 13, bold: true, align: 'center' }),
      E({ type: 'text', text: '{store.address_line}', x: X, y: 9, w: W, h: 4, align: 'center', keep: true }),
      E({ type: 'text', text: 'Ph: {store.phone}', x: X, y: 13, w: W, h: 4, align: 'center' }),
      E({ type: 'text', text: 'GSTIN: {store.gstin}', x: X, y: 17, w: W, h: 4, bold: true, align: 'center' }),
      E({ type: 'field', key: 'title', x: X, y: 21, w: W, h: 4.5, fontSize: 9, bold: true, align: 'center' }),
      E({ type: 'text', text: 'Bill: {number}', x: X, y: 25.5, w: 38, h: 4 }),
      E({ type: 'text', text: '{fields.bill_datetime}', x: 42, y: 25.5, w: 34, h: 4, align: 'right' }),
      E({ type: 'text', text: 'Customer: {party.name}', x: X, y: 29.5, w: W, h: 4 }),
      E({ type: 'text', text: 'Mobile: {party.mobile_masked}', x: X, y: 33.5, w: W, h: 4 }),
      E({ type: 'text', text: 'Buyer GSTIN: {fields.buyer_gstin}', x: X, y: 37.5, w: W, h: 4 }),
      E({ type: 'table', x: X, y: 42, w: W, h: 30, fontSize: 7, headerBg: '', pages: 'all', smart: true, columns: [
        c('sr', 'S.No', 7, { align: 'center' }),
        c('item_name', 'Item', 20, { format: 'text', flex: true, under: ['{barcode}[  HSN {hsn_code}][  {design}]'] }),
        c('qty', 'Qty', 6),
        c('list_rate', 'Rate', 11, { format: 'money', align: 'right' }),
        c('disc_pct', 'Disc', 7, { format: 'percent', align: 'right', hideBlank: true, drop: 1 }),
        c('disc_amount', 'Disc ₹', 9, { format: 'money', align: 'right', hideBlank: true, drop: 2, under_col: 'list_rate' }),
        c('amount', 'Amount', 12)
      ] }),
      E({ type: 'text', text: 'Total Qty: {totals.qty}\n{fields.gst_note}', x: X, y: 72.5, w: 24, h: 10, fontSize: 7, pages: 'last' }),
      E({ type: 'totals', x: 28, y: 72.5, w: 48, h: 26, fontSize: 8, pages: 'last', rows: [
        ...[['total_mrp', 'Total MRP'], ['total_before', 'Total'], ['discount_item', 'Item Discount'], ['discount_bill', 'Bill Discount'],
          ['discount_total', 'Total Discount'], ['net_amount', 'Net Amount']].map(([k, label]) => ({ key: `fields.${k}`, label, format: 'inr', hideZero: true })),
        tot('round_off', 'Round Off', { format: 'inr', hideZero: true }), tot('grand_total', 'GRAND TOTAL', { format: 'inr', strong: true })] }),
      E({ type: 'taxSummary', x: X, y: 99, w: W, h: 12, fontSize: 6.5, align: 'center', rates: true, pages: 'last' }),
      // Stage 130.16 (74.3.4): every tender, the change, the return policy.
      E({ type: 'text', text: '{fields.paid_line}', x: X, y: 111.5, w: W, h: 4, align: 'center', pages: 'last' }),
      E({ type: 'text', text: '{fields.change_text}', x: X, y: 115.5, w: W, h: 4, bold: true, align: 'center', pages: 'last' }),
      E({ type: 'text', text: '{amount_in_words}', x: X, y: 119.5, w: W, h: 7, fontSize: 7, italic: true, align: 'center', pages: 'last' }),
      E({ type: 'text', text: '{fields.return_policy}', x: X, y: 126.5, w: W, h: 8, fontSize: 6.5, italic: true, align: 'center', pages: 'last' }),
      E({ type: 'text', text: 'Remarks: {fields.remarks}', x: X, y: 134.5, w: W, h: 8, align: 'center', pages: 'last' }), // ask 260.3
      E({ type: 'text', text: '{fields.thank_you}', x: X, y: 142.5, w: W, h: 12, bold: true, align: 'center', pages: 'last' }),
      E({ type: 'text', text: '{fields.next_coupon}', x: X, y: 155, w: W, h: 14, bold: true, align: 'center', pages: 'last' }) // 397.4: the coupon this bill earned; 683.3: the referral code
    ]
  };
}

export function parseLayout(raw, txn, doc) {
  if (raw && typeof raw === 'object') return raw;
  try {
    const l = JSON.parse(raw || '');
    if (l && Array.isArray(l.elements)) return l;
  } catch (e) { /* fall through */ }
  return defaultLayout(txn, doc);
}

export function layoutUsesImages(layout) {
  return (layout.elements || []).some(el =>
    (el.type === 'table' && (el.columns || []).some(c => c.key === 'image')) || (el.type === 'field' && el.key === 'image'));
}

// ---------------------------------------------------------------------------
// Element painting (mm everywhere; the page is a positioned box in mm)
// ---------------------------------------------------------------------------

function boxStyle(el) {
  const s = [`left:${el.x}mm`, `top:${el.y}mm`, `width:${el.w}mm`, `height:${el.h}mm`,
    `font-size:${el.fontSize || 9}pt`, `text-align:${el.align || 'left'}`];
  if (el.bold) s.push('font-weight:700');
  if (el.italic) s.push('font-style:italic');
  if (el.color) s.push(`color:${el.color}`);
  if (el.bg) s.push(`background:${el.bg}`);
  if (el.border) s.push(`border:0.25mm solid ${el.borderColor || '#333'}`);
  return s.join(';');
}

const STORE_LINES = [
  ['name', 'Name'], ['legal_name', 'Legal name'], ['address', 'Address'], ['city_pin', 'City / PIN'],
  ['state', 'State'], ['gstin', 'GSTIN'], ['phone', 'Phone'], ['email', 'Email']
];
export const BLOCK_LINE_OPTIONS = STORE_LINES;

function blockHTML(el, ctx) {
  const p = resolvePath(ctx, el.block || 'store') || {};
  const show = el.show || ['name', 'legal_name', 'address', 'city_pin', 'state', 'gstin', 'phone'];
  const rows = [];
  show.forEach(k => {
    let v = '';
    if (k === 'city_pin') v = [p.city, p.pincode].filter(Boolean).join(' - ');
    else if (k === 'state') v = p.state ? `State: ${p.state}` : '';
    else if (k === 'gstin') v = p.gstin ? `GSTIN: ${p.gstin}` : '';
    else if (k === 'phone') v = p.phone ? `Ph: ${p.phone}` : '';
    else if (k === 'legal_name') v = p.legal_name && p.legal_name !== p.name ? p.legal_name : '';
    else v = p[k] || '';
    if (v) rows.push(`<div class="${k === 'name' ? 'tdp-strong' : ''}">${esc(v)}</div>`);
  });
  const title = fillTokens(el.title || '', ctx);
  return `${title ? `<div class="tdp-block-title">${esc(title)}</div>` : ''}${rows.join('')}`;
}

// 620.1: a [part] whose tokens are all blank drops out of its line.
const underParts = (k, line) => k.replace(/\[([^\[\]]*)\]/g, (m, seg) => (!/\{/.test(seg) ? m : tokensAllBlank(seg, line) ? '' : seg));
export function cellHTML(colDef, line, el) {
  if (colDef.key === 'image') {
    const src = line.image;
    const size = el.imageSize || 14;
    return src ? `<img src="${esc(src)}" alt="" data-css="width:${esc(size)}mm;height:${esc(size)}mm;object-fit:contain;">` : '';
  }
  const main = esc(formatValue(resolvePath(line, colDef.key), colDef.format || guessFormat(colDef.key)));
  // Stage 106.3: more fields printed under the column's own, one per line -
  // a field key, or text with {tokens} ("HSN {hsn_code}  {design}"). A blank
  // one drops out.
  const under = (colDef.under || []).map(k => /\{/.test(k)
    ? (tokensAllBlank(k, line) ? '' : fillTokens(underParts(k, line), line).trim())
    : (Number(resolvePath(line, k)) === 0 && guessFormat(k) !== 'text' ? '' : formatValue(resolvePath(line, k), guessFormat(k))))
    .filter(v => String(v).trim() !== '');
  return main + under.map(v => `<div class="tdp-sub">${esc(v)}</div>`).join('');
}

// smartTable (620.2) fits a bill's columns to what they hold: a figure column
// is as wide as its longest figure and the item name takes the rest; a column
// with nothing in it (a bill with no discount) goes; on narrow paper Disc %
// goes first, then the discount prints under the rate. The line under the
// item runs across the row when nothing else is on it. A width set by hand in
// the Template studio (fixed) stays; a long text column wraps at COL_MAX_MM.
// Figures too long even so print in smaller type, down to PT_MIN.
const EM = (ch) => (/[0-9₹]/.test(ch) ? 0.556 : /[.,: ]/.test(ch) ? 0.278 : ch === '%' ? 0.889 : ch === '-' ? 0.333 : /[A-Z]/.test(ch) ? 0.72 : 0.56);
const textMM = (t, pt) => [...String(t)].reduce((n, ch) => n + EM(ch), 0) * pt * 0.3528;
const ITEM_MIN_MM = 17, COL_MAX_MM = 22, PT_MIN = 5;
export function smartTable(layout, lines, size = 0) {
  const el = (layout.elements || []).find(e => e.type === 'table' && e.smart);
  if (!el) return layout;
  const pt = size || el.fontSize || 8, inner = el.w - 2;
  const text = (c, l) => formatValue(resolvePath(l, c.key), c.format || guessFormat(c.key));
  let cols = (el.columns || []).filter(c => !c.hideBlank || !lines.length || lines.some(l => Number(resolvePath(l, c.key))))
    .map(c => {
      if (c.flex || c.fixed || c.key === 'image') return { ...c };
      const w = Math.max(textMM(c.label, pt) * 1.08, ...lines.map(l => textMM(text(c, l), pt))) * 1.04 + 1.4;
      return { ...c, width: Math.min(w, COL_MAX_MM), wrap: w > COL_MAX_MM };
    });
  const room = () => inner - cols.reduce((n, c) => n + (c.flex ? 0 : c.width), 0);
  let under = false;
  while (room() < ITEM_MIN_MM && cols.some(c => c.drop)) {
    const out = cols.filter(c => c.drop).sort((a, b) => a.drop - b.drop)[0];
    cols = cols.filter(c => c !== out);
    if (out.under_col) { under = true; cols = cols.map(c => (c.key === out.under_col ? { ...c, under: [out.key] } : c)); }
  }
  if (room() < ITEM_MIN_MM && cols.some(c => c.flex) && pt - 0.5 >= PT_MIN) return smartTable(layout, lines, pt - 0.5);
  const at = cols.findIndex(c => c.flex), across = inner - cols.slice(0, at).reduce((n, c) => n + c.width, 0) - 1.4;
  cols = cols.map(c => (c.flex ? { ...c, width: Math.max(ITEM_MIN_MM / 2, room()) } : c));
  const longest = Math.max(0, ...lines.flatMap(l => (cols[at]?.under || []).map(k => textMM(fillTokens(underParts(k, l), l), pt * 0.92))));
  const next = { ...el, fontSize: pt, columns: cols, span: !under && longest <= across };
  return { ...layout, elements: layout.elements.map(e => (e === el ? next : e)) };
}
const tableClass = (el) => `tdp-table${el.rowLines === false ? ' tdp-norules' : ''}${el.smart ? ` tdp-smart${el.span ? ' tdp-span' : ''}` : ''}`;

function tableHead(el) {
  const cols = el.columns || [];
  const total = cols.reduce((s, c) => s + (Number(c.width) || 1), 0) || 1;
  return `<colgroup>${cols.map(c => `<col data-css="width:${((Number(c.width) || 1) / total * 100).toFixed(3)}%">`).join('')}</colgroup>
    <thead><tr>${cols.map(c => `<th data-css="text-align:${esc(c.align || 'left')};${el.headerBg ? `background:${esc(el.headerBg)};` : ''}">${esc(c.label || '')}</th>`).join('')}</tr></thead>`;
}

function tableRowsHTML(el, lines) {
  const cols = el.columns || [];
  return lines.map(l => `<tr>${cols.map(c => `<td${c.flex || c.wrap ? ' class="tdp-flex"' : ''} data-css="text-align:${esc(c.align || 'left')}">${cellHTML(c, l, el)}</td>`).join('')}</tr>`).join('');
}

function taxSummaryHTML(el, ctx) {
  const rows = ctx.tax_summary || [];
  const inter = !!ctx.interstate;
  // Stage 85.D2: a tax invoice's summary is HSN-wise.
  const hsn = rows.some(r => r.hsn_code !== undefined);
  if (el.rates) return taxRatesHTML(el, rows, inter, hsn);
  const head = (hsn ? ['HSN'] : []).concat(inter ? ['GST %', 'Taxable', 'IGST', 'Total tax'] : ['GST %', 'Taxable', 'CGST', 'SGST', 'Total tax']);
  const body = rows.map(r => `<tr>${hsn ? `<td>${esc(r.hsn_code || '-')}</td>` : ''}<td>${formatValue(r.gst_rate, 'percent')}</td><td class="num">${formatValue(r.taxable, 'money')}</td>${inter ? `<td class="num">${formatValue(r.igst, 'money')}</td>` : `<td class="num">${formatValue(r.cgst, 'money')}</td><td class="num">${formatValue(r.sgst, 'money')}</td>`}<td class="num">${formatValue(r.tax, 'money')}</td></tr>`).join('');
  return `<table class="tdp-table tdp-tax${el.align === 'center' ? ' tdp-center' : ''}"><thead><tr>${head.map((h, i) => `<th${i ? ' class="num"' : ''}>${h}</th>`).join('')}</tr></thead><tbody>${body || `<tr><td colspan="${head.length}">No tax</td></tr>`}</tbody></table>`;
}

// taxRatesHTML (620.2): the tax once, each tax with its own rate as Rule 46
// asks - in the heading when the bill has one rate, else beside each amount.
function taxRatesHTML(el, rows, inter, hsn) {
  const taxes = inter ? [['IGST', 'igst', 1]] : [['CGST', 'cgst', 2], ['SGST', 'sgst', 2]];
  const pct = (r, part) => formatValue(r2(Number(r.gst_rate) / part * 10) / 10, 'percent');
  const one = rows.length > 0 && rows.every(r => Number(r.gst_rate) === Number(rows[0].gst_rate));
  const money = (r, k) => formatValue(r[k], 'money');
  const row = (r, name) => [...(hsn ? [name] : []), money(r, 'taxable'), ...taxes.map(([, k, part]) => `${one || r.gst_rate === undefined ? '' : `${pct(r, part)} `}${money(r, k)}`), money(r, 'tax')];
  let head = [...(hsn ? ['HSN'] : []), 'Taxable', ...taxes.map(([n, , part]) => (one ? `${n} @\u00a0${pct(rows[0], part)}` : n)), 'Total Tax'];
  let body = rows.map(r => row(r, r.hsn_code || '-'));
  if (rows.length > 1 && hsn) body.push(row(rows.reduce((t, r) => { ['taxable', 'cgst', 'sgst', 'igst', 'tax'].forEach(k => { t[k] = r2((t[k] || 0) + (Number(r[k]) || 0)); }); return t; }, {}), 'Total'));
  // A figure is never cut: on narrow paper Total Tax goes, then the type shrinks.
  const pt = (el.fontSize || 6.5) * 0.95, wide = (h) => Math.max(...h.split(' ').map(w => textMM(w, pt))) * 1.08;
  const over = () => (head.reduce((n, h, i) => n + Math.max(wide(h), ...body.map(r => textMM(r[i], pt))) * 1.04 + 1.3, 0)) / (el.w - 2);
  if (over() > 1) { head = head.slice(0, -1); body = body.map(r => r.slice(0, -1)); }
  const size = over() > 1 ? ` data-css="font-size:${Math.floor(97 / over()) / 100}em"` : '';
  return `<table class="tdp-table tdp-tax tdp-center"${size}><thead><tr>${head.map(h => `<th>${esc(h)}</th>`).join('')}</tr></thead><tbody>${body.map(r => `<tr>${r.map(v => `<td>${esc(v)}</td>`).join('')}</tr>`).join('') || `<tr><td colspan="${head.length}">No tax</td></tr>`}</tbody></table>`;
}

export const DEFAULT_TOTAL_ROWS = [
  { key: 'totals.taxable', label: 'Taxable value' },
  { key: 'totals.cgst', label: 'CGST', when: 'intra' },
  { key: 'totals.sgst', label: 'SGST', when: 'intra' },
  { key: 'totals.igst', label: 'IGST', when: 'inter' },
  { key: 'totals.round_off', label: 'Round off', hideZero: true },
  { key: 'totals.grand_total', label: 'Grand total', strong: true }
];

function totalsHTML(el, ctx) {
  const rows = (el.rows && el.rows.length ? el.rows : DEFAULT_TOTAL_ROWS).filter(r => {
    if (r.when === 'intra' && ctx.interstate) return false;
    if (r.when === 'inter' && !ctx.interstate) return false;
    if (r.hideZero && !Number(resolvePath(ctx, r.key))) return false;
    return true;
  });
  return `<table class="tdp-totals">${rows.map(r => `<tr class="${r.strong ? 'tdp-strong' : ''}"><td>${esc(r.label)}</td><td class="num">${esc(formatValue(resolvePath(ctx, r.key), r.format || guessFormat(r.key)))}</td></tr>`).join('')}</table>`;
}

// elementHTML paints one non-table element's inner HTML.
export function elementHTML(el, ctx, pageInfo) {
  switch (el.type) {
    case 'text': {
      if (tokensAllBlank(el.text, ctx)) return '';
      return esc(fillTokens(el.text, ctx)).replace(/\n/g, '<br>');
    }
    case 'field': {
      const v = formatValue(resolvePath(ctx, el.key), el.format || guessFormat(el.key));
      if (v === '' && el.key !== 'brand.name') return '';
      return `${el.label ? `<span class="tdp-label">${esc(el.label)}</span> ` : ''}${esc(v)}`;
    }
    case 'block': return blockHTML(el, ctx);
    case 'image': return el.src ? `<img src="${esc(el.src)}" alt="" data-css="width:100%;height:100%;object-fit:${esc(el.fit || 'contain')};">` : '';
    case 'line': return `<div data-css="position:absolute;inset:0;${el.w >= el.h ? `border-top:${esc(el.thickness || 0.3)}mm solid ${esc(el.color || '#333')}` : `border-left:${esc(el.thickness || 0.3)}mm solid ${esc(el.color || '#333')}`}"></div>`;
    case 'box': return '';
    case 'taxSummary': return taxSummaryHTML(el, ctx);
    case 'totals': return totalsHTML(el, ctx);
    case 'pageNo': return esc(fillTokens(el.text || 'Page {page} of {pages}', { ...ctx, page: pageInfo?.page ?? 1, pages: pageInfo?.pages ?? 1 }));
    case 'qr': {
      // Nothing prints until the value exists (an IRN still pending has no
      // QR); the studio shows where it will go.
      const v = String(resolvePath(ctx, el.key || 'fields.irn_signed_qr') ?? '');
      if (v && encodeQR) return qrHTML(v);
      return pageInfo?.design ? '<div class="tdp-qr-ph">QR</div>' : '';
    }
    default: return '';
  }
}

export function elementClass(el) {
  return `tdp-el tdp-${el.type}${el.type === 'box' ? ' tdp-boxed' : ''}`;
}

// ---------------------------------------------------------------------------
// Which page an element prints on, and where the items table sits on a page.
// ---------------------------------------------------------------------------

const zoneOf = (el, table) => {
  const mid = el.y + el.h / 2;
  return mid < table.y ? 'above' : mid > table.y + table.h ? 'below' : 'beside';
};

// pagesByPosition is the page an element's position fixes - 'first' above the
// items table, 'last' under it - or '' where its own setting applies (no
// table, a page number, beside the table).
export function pagesByPosition(el, table) {
  if (!table || el === table || el.type === 'table' || el.type === 'pageNo') return '';
  const z = zoneOf(el, table);
  return z === 'above' ? 'first' : z === 'below' ? 'last' : '';
}

// printsOn is 'first', 'last' or 'all' for an element of the layout.
export function printsOn(el, table) {
  if (el.type === 'table') return 'all';
  return pagesByPosition(el, table) || (el.pages === 'all' || el.pages === 'last' ? el.pages : 'first');
}

const itemsTable = (layout) => (layout.elements || []).find(el => el.type === 'table');
const printsOnPage = (el, table, first, last) => {
  const on = printsOn(el, table);
  return on === 'all' || (on === 'last' ? last : first);
};

// tableBox is the table's top and bottom on a page: its designed box on the
// first / last page; a later page starts at the top margin, and a page before
// the last runs to the bottom margin - or 2 mm clear of a page number or
// other element still printing there.
function tableBox(layout, table, first, last) {
  const ph = pageDims(layout.page)[1];
  const margin = layout.page?.margin ?? 10;
  const others = (layout.elements || []).filter(el => el !== table && !el.hidden && printsOnPage(el, table, first, last));
  let top = table.y, bottom = table.y + table.h;
  if (!first) top = Math.min(top, others.filter(el => zoneOf(el, table) === 'above').reduce((t, el) => Math.max(t, el.y + el.h + 2), margin));
  if (!last) bottom = Math.max(bottom, others.filter(el => zoneOf(el, table) === 'below').reduce((b, el) => Math.min(b, el.y - 2), ph - margin));
  return { top, bottom };
}

// ---------------------------------------------------------------------------
// Pagination: measure every row once, then fill each page's table box. The
// rows left go to the last page once they fit above its footer; a page that
// takes the final rows but leaves no room for the footer hands one row on.
// design: one page, every element, the designed box (the studio canvas).
// ---------------------------------------------------------------------------

function measureTable(el, lines, fontFamily) {
  const probe = document.createElement('div');
  probe.className = 'tdp-page tdp-measure';
  // Measured at the width it prints at: inside the element's 1 mm side padding
  // (.tdp-el), so a wrapped cell is counted at its real height.
  const inner = Math.max(1, el.w - 2);
  probe.style.cssText = `position:absolute;left:-10000px;top:0;width:${inner}mm;font-family:${fontFamily};`;
  probe.innerHTML = `<table class="${tableClass(el)}" data-css="width:${inner}mm;font-size:${esc(el.fontSize || 8)}pt">${tableHead(el)}<tbody>${tableRowsHTML(el, lines)}</tbody></table>`;
  document.body.appendChild(probe);
  applyDataCss(probe); // 49.4.3: measured in this task
  const head = probe.querySelector('thead');
  const headMM = head ? head.getBoundingClientRect().height / PX_PER_MM : 6;
  const rowsMM = [...probe.querySelectorAll('tbody tr')].map(tr => tr.getBoundingClientRect().height / PX_PER_MM);
  probe.remove();
  return { headMM, rowsMM };
}

export function paginate(layout, doc, opts = {}) {
  const table = itemsTable(layout);
  const lines = doc.lines || [];
  if (!table || (isRollPage(layout.page) && !opts.design)) return [lines];
  const { headMM, rowsMM } = measureTable(table, lines, layout.page?.font || 'Arial');
  const cap = (first, last) => {
    if (opts.design) return table.h - headMM;
    const b = tableBox(layout, table, first, last);
    return b.bottom - b.top - headMM;
  };
  const h = (i) => rowsMM[i] || 5;
  const rest = [];
  for (let i = lines.length - 1, s = 0; i >= 0; i--) rest[i] = (s += h(i));
  const pages = [];
  let i = 0;
  for (;;) {
    const first = !pages.length;
    if (i >= lines.length || rest[i] <= cap(first, true) + 0.01) {
      pages.push(lines.slice(i));
      return pages;
    }
    const room = cap(first, false);
    let j = i, used = 0;
    while (j < lines.length && (j === i || used + h(j) <= room + 0.01)) used += h(j++);
    if (j === lines.length && j - i > 1) j--;
    pages.push(lines.slice(i, j));
    i = j;
  }
}

// 620.1, 620.2: what the till bill prints, worked out here so a reprint of a
// bill issued before today gets it too. Every price is GST inclusive.
const maskMobile = (p) => {
  const d = String(p || '').replace(/\D/g, '');
  return d.length < 8 ? '' : '*'.repeat(d.length - 4) + d.slice(-4);
};
const r2 = (n) => Math.round((Number(n) || 0) * 100) / 100;

// billLines gives each line its price before any discount (list_rate), what
// came off it (disc_amount, disc_pct) and so Rate x Qty - Disc = Amount.
export function billLines(lines) {
  return (lines || []).map(l => {
    const off = r2(l.disc_amount ?? l.discount), full = r2(Number(l.amount) + off), qty = Number(l.qty) || 1;
    return { ...l, list_rate: r2(full / qty), disc_amount: off, disc_pct: full > 0 ? Math.round(off / full * 1000) / 10 : 0 };
  });
}

// addressLine is "address, city, State - PIN" on one line; '' until the store
// has one. A part the address already says is not said again.
export function addressLine(st) {
  if (!st || !(st.address || st.city || st.pincode)) return '';
  const said = String(st.address || '').toLowerCase();
  const parts = [st.city, String(st.state || '').replace(/\s*\([^)]*\)$/, '')].filter(v => v && !said.includes(String(v).toLowerCase()));
  const pin = st.pincode && !said.includes(String(st.pincode)) ? st.pincode : '';
  return [[st.address, ...parts].filter(Boolean).join(', '), pin].filter(Boolean).join('\u00a0-\u00a0');
}

// billRows: Item Discount is what lowered single items, Bill Discount what
// came off the whole bill. A row that would repeat another is left out: Total
// Discount when only one kind was given, Net Amount when nothing is rounded.
function billRows(doc) {
  const f = doc.fields || {}, lines = billLines(doc.lines), out = {};
  const sum = (...keys) => r2(keys.reduce((t, k) => t + (Number(f[`discount_${k}`]) || 0), 0));
  let item = sum('manual_item', 'offer_item');
  const bill = sum('manual_bill', 'offer_bill', 'coupon', 'voucher', 'offers');
  // What came off the lines decides, so the rows always add up to the total.
  const onLines = r2(lines.reduce((t, l) => t + l.disc_amount, 0));
  if (onLines > 0) item = r2(Math.max(0, onLines - bill));
  const net = r2(lines.reduce((t, l) => t + (Number(l.amount) || 0), 0)), off = r2(item + bill);
  if (item > 0) out.discount_item = item;
  if (bill > 0) out.discount_bill = bill;
  if (item > 0 && bill > 0) out.discount_total = off;
  // "MRP" only when that is what the prices are.
  if (off > 0) out[lines.length && lines.every(l => Math.abs(Number(l.mrp) - l.list_rate) < 0.01) ? 'total_mrp' : 'total_before'] = r2(net + off);
  if (Number(doc.totals?.round_off)) out.net_amount = net;
  if ((doc.tax_summary || []).some(r => Number(r.tax) > 0)) out.gst_note = '(Prices inclusive of GST)'; // not on a Bill of Supply
  out.paid_line = [f.tenders && `Paid: ${f.tenders}`, f.cashier && `Cashier: ${f.cashier}`].filter(Boolean).join(' · ');
  out.thank_you = String(f.receipt_footer || '').split('|').map(v => v.trim()).filter(Boolean).join('\n') || 'Thank you for shopping with us';
  return out;
}

// printContext is what tokens and field keys resolve against.
export function printContext(doc) {
  return {
    ...doc,
    brand: doc.brand || {},
    store: { ...(doc.store || {}), address_line: addressLine(doc.store) }, party: { ...(doc.party || {}), mobile_masked: maskMobile(doc.party?.phone) }, ship_to: doc.ship_to || {},
    fields: { ...billRows(doc), ...(doc.fields || {}) }, totals: doc.totals || {},
    // Stage 71: who printed it and when, beside the server's created /
    // approved audit fields.
    // Stage 130.16 (74.1.4): who and when from the server; a reprint of an
    // issued document says so.
    audit: { ...(doc.audit || {}), printed_by: (doc.issue?.printed_by || printedBy()) + (doc.reprint || doc.issue?.reprint ? ' - REPRINT' : ''), printed_at: doc.issue?.printed_at || printedAt() }
  };
}

// logPrint (Stage 127.6) records a print for Setup > Printing > Reprint. Best
// effort: a log that fails never stops a print.
async function logPrint(txn, id, doc, action, reason = '', extra = {}) {
  try {
    // Stage 130.16 (74.1.4): the run's copies, the template and how it went out.
    const labels = doc.fields?.print_profile?.copy_labels || [];
    let channel = '';
    try { const r = await window.loadViewModule('./print-routing.js'); channel = r.lastPrint.channel; r.lastPrint.channel = ''; } catch (e) { /* unknown */ }
    // 589.1: which PrintBridge release printed it (the server keeps it for an agent print only).
    const agentVersion = channel === 'agent' && window.PrintAgent?.releaseWithin ? await window.PrintAgent.releaseWithin(1500) : '';
    await window.apiFetch(`/api/v1/print/document/${encodeURIComponent(txn)}/${encodeURIComponent(id)}/log`, {
      method: 'POST', keepalive: true,
      body: JSON.stringify({ action, number: doc.number || '', title: doc.title || '', store: doc.store?.code || '', reprint_reason: reason,
        copies: Math.max(1, labels.length), copy_labels: labels, template_id: extra.templateId || '', channel, approval_id: doc.issue?.approved_request || '',
        agent_version: agentVersion })
    });
  } catch (e) {
    console.debug('[print] could not record the print', e);
  }
}

// reprintAllowed (Stage 130.16, 74.1.4): with reprint control on, a reprint
// says why, is checked by the server before anything prints, and past the
// free reprints goes to its approver first. Returns the reason, or ''.
async function reprintAllowed(txn, id, doc) {
  const issue = doc.issue || {};
  if (issue.needs_approval && !issue.approved_request) {
    if (issue.pending_request) { await window.showCustomAlert('A request to print this again is waiting for approval. Print it once it is approved.', 'Reprint'); return ''; }
    const why = String((await window.showCustomPrompt('This reprint needs approval. Why is it being printed again?', '', 'Reprint request')) || '').trim();
    if (!why) return '';
    const res = await window.apiFetch(`/api/v1/print/document/${encodeURIComponent(txn)}/${encodeURIComponent(id)}/reprint-request`, { method: 'POST', body: JSON.stringify({ reason: why }) });
    if (!res) return '';
    if (!res.ok) { await window.showApiError(res, 'The reprint request was not sent.'); return ''; }
    window.showToast('Reprint request sent for approval. Print again once it is approved.', { variant: 'success' });
    return '';
  }
  const reason = String((await window.showCustomPrompt('Why is this being printed again?', '', 'Reprint')) || '').trim();
  if (!reason) return '';
  const res = await window.apiFetch(`/api/v1/print/document/${encodeURIComponent(txn)}/${encodeURIComponent(id)}/log`, { method: 'POST',
    body: JSON.stringify({ action: 'Reprint', check: true, store: doc.store?.code || '', reprint_reason: reason, approval_id: issue.approved_request || '' }) });
  if (!res) return '';
  if (!res.ok) { await window.showApiError(res, 'This document cannot be printed again yet.'); return ''; }
  return reason;
}

function printedBy() {
  try { return localStorage.getItem('erp_username') || ''; } catch (e) { return ''; }
}

function printedAt() {
  const d = new Date();
  const p = n => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`;
}

// renderPages returns page elements (not yet attached) for the layout;
// opts.design paints the studio's one design page.
// ---------------------------------------------------------------------------
// 586.1: a roll flows to what it prints. Stage 106.3 let the items table take
// the height its lines need and moved what was under it; every other block
// kept the box it was designed with, sized for its longest case, so a short
// bill printed long gaps and a 1-item bill on a 4x6 label ran onto a second
// label. Now every block is as tall as what it holds (a blank one takes no
// room), the gap designed between two blocks stays, and on a label roll
// nothing is cut at a label's edge: a block that would straddle it starts on
// the next label, and the items table breaks between rows there with its
// headings repeated. Blocks side by side in the design move together.
// ---------------------------------------------------------------------------

// rollLabelMM is the label length a roll is cut into (a 4x6 label roll's
// 152.4 mm), 0 for a continuous roll.
export const rollLabelMM = (page) => (isRollPage(page) && /label/i.test(page?.size || '') ? pageDims(page)[1] : 0);

// flowRoll places roll blocks. items: { key, y, h (designed box), natural
// (the height it prints at), blank, rows ({ headMM, rowsMM } for the items
// table) }. Returns a Map key -> { y, h, pieces? } - pieces, for a table, are
// { y, h, from, to } runs of its rows. margin is where a new label's content
// starts; guard keeps a block that far clear of a label's edge.
// footY (620.2): on a label roll the blocks designed from there down, the
// totals and what follows, print together at the foot of the last label, the
// spare space left above them; when they do not fit under the items they go to
// the next label with the last item. strip is the room kept on a bill of
// several labels for its number and page.
export function flowRoll(items, { labelMM = 0, margin = 3, guard = 1, footY = Infinity, strip = 0 } = {}) {
  const bands = [];
  [...items].sort((a, b) => a.y - b.y || a.h - b.h).forEach(it => {
    const b = bands[bands.length - 1];
    if (b && it.y < b.bottom - 0.01) { b.items.push(it); b.bottom = Math.max(b.bottom, it.y + it.h); }
    else bands.push({ top: it.y, bottom: it.y + it.h, items: [it] });
  });
  const edgeAfter = (y) => (Math.floor(y / labelMM + 1e-9) + 1) * labelMM;
  const topOfNext = (y) => edgeAfter(y) + margin + strip;
  const atLabelTop = (y) => { const start = edgeAfter(y) - labelMM; return Math.abs(y - start - margin - (start > 0 ? strip : 0)) < 0.01; };
  const at = labelMM ? bands.findIndex(b => b.top >= footY - 0.01) : -1;
  const foot = at < 0 ? [] : bands.splice(at);
  const out = new Map();
  let cursor = null, prevBottom = null, split = null;
  const bandHeight = (b) => Math.max(...b.items.filter(it => !it.blank).map(it => it.y - b.top + it.natural));
  bands.forEach(b => {
    const live = b.items.filter(it => !it.blank);
    // A blank band gives up its room and the gap above it.
    if (!live.length) { if (prevBottom !== null) prevBottom = b.bottom; return; }
    let top = cursor === null ? b.top : cursor + Math.max(0, b.top - prevBottom);
    const height = bandHeight(b);
    const table = live.length === 1 && live[0].rows ? live[0] : null;
    if (table) {
      const { headMM, rowsMM } = table.rows;
      const pad = table.natural - headMM - rowsMM.reduce((s, h) => s + h, 0);
      const pieces = [];
      let y0 = top, i = 0;
      while (i < rowsMM.length || !pieces.length) {
        const room = labelMM ? edgeAfter(y0) - (strip ? margin + strip : guard) - y0 - headMM - pad : Infinity;
        let j = i, used = 0;
        while (j < rowsMM.length && used + rowsMM[j] <= room + 0.01) used += rowsMM[j++];
        if (j === i && i < rowsMM.length) {
          // Not one more row fits on this label: the next one, unless this
          // label is fresh - a row taller than a whole label prints as it is.
          if (!atLabelTop(y0)) { y0 = topOfNext(y0); continue; }
          used = rowsMM[j++];
        }
        pieces.push({ y: y0, h: headMM + used + pad, from: i, to: j });
        i = j;
        if (i < rowsMM.length) y0 = topOfNext(y0);
      }
      const last = pieces[pieces.length - 1];
      out.set(table.key, { y: pieces[0].y, h: last.y + last.h - pieces[0].y, pieces });
      cursor = last.y + last.h;
      split = { key: table.key, pieces, headMM, rowsMM, pad };
    } else {
      if (labelMM && top + height > edgeAfter(top) - guard && height <= labelMM - margin - strip - guard) top = topOfNext(top);
      live.forEach(it => out.set(it.key, { y: top + it.y - b.top, h: it.natural }));
      cursor = top + height;
    }
    prevBottom = b.bottom;
  });
  if (foot.length) {
    const rel = [];
    let h = 0, prev = foot[0].top;
    foot.forEach(b => {
      if (b.items.some(it => !it.blank)) { h += Math.max(0, b.top - prev); rel.push(h); h += bandHeight(b); } else rel.push(h);
      prev = b.bottom;
    });
    let end = cursor ?? margin;
    if (end + h > edgeAfter(end) - margin && h <= labelMM - 2 * margin - strip) {
      const last = split && split.pieces[split.pieces.length - 1];
      let y = topOfNext(end);
      if (last && last.to - last.from > 1) { // the totals never print without an item beside them
        const mm = split.rowsMM[last.to - 1], hh = split.headMM + mm + split.pad;
        if (hh + h <= labelMM - 2 * margin - strip) {
          last.to--; last.h -= mm;
          split.pieces.push({ y, h: hh, from: last.to, to: last.to + 1 });
          out.set(split.key, { y: split.pieces[0].y, h: y + hh - split.pieces[0].y, pieces: split.pieces });
          y += hh;
        }
      }
      end = y;
    }
    const fits = end + h <= edgeAfter(end) - margin;
    const start = fits ? edgeAfter(end) - margin - h : end;
    foot.forEach((b, i) => b.items.filter(it => !it.blank).forEach(it => out.set(it.key, { y: start + rel[i] + it.y - b.top, h: it.natural })));
  }
  return out;
}

const STRIP_MM = 5;
// rollPlan measures a roll layout's blocks over this bill and flows them.
function rollPlan(layout, ctx, lines, pw) {
  const font = layout.page?.font || 'Arial';
  const items = [], inner = new Map(), measure = [];
  (layout.elements || []).forEach(el => {
    if (el.hidden) return;
    if (el.type === 'table') {
      const rows = measureTable(el, lines, font);
      // + the element's own top / bottom padding and a hair to spare.
      items.push({ key: el, y: el.y, h: el.h, rows, natural: rows.headMM + rows.rowsMM.reduce((s, h) => s + h, 0) + 2 });
      return;
    }
    const html = elementHTML(el, ctx, { page: 1, pages: 1 });
    inner.set(el, html);
    if (html === '' && el.keep) items.push({ key: el, y: el.y, h: el.h, natural: el.h }); // 620.2: its space stays
    else if (html === '' && !['box', 'line'].includes(el.type)) items.push({ key: el, y: el.y, h: el.h, blank: true });
    else if (['line', 'box', 'image', 'qr'].includes(el.type)) items.push({ key: el, y: el.y, h: el.h, natural: el.h });
    else measure.push(el);
  });
  if (measure.length) {
    const probe = document.createElement('div');
    probe.className = `tdp-page tdp-measure${layout.page?.dense ? ' tdp-dense' : ''}`;
    probe.style.cssText = `position:absolute;left:-10000px;top:0;width:${pw}mm;font-family:${font};`;
    probe.innerHTML = measure.map(el => `<div class="${esc(elementClass(el))}" data-css="${esc(boxStyle(el))};top:0;height:auto">${inner.get(el)}</div>`).join('');
    document.body.appendChild(probe);
    applyDataCss(probe);
    [...probe.children].forEach((node, i) => {
      const el = measure[i];
      items.push({ key: el, y: el.y, h: el.h, natural: Math.ceil(node.getBoundingClientRect().height / PX_PER_MM * 10) / 10 });
    });
    probe.remove();
  }
  const table = itemsTable(layout), pin = layout.page?.foot === 'bottom' && table && rollLabelMM(layout.page);
  const at = flowRoll(items, { labelMM: rollLabelMM(layout.page), margin: layout.page?.margin ?? 3, ...(pin ? { footY: table.y + table.h, strip: STRIP_MM } : {}) });
  return { at, inner, end: Math.max(0, ...[...at.values()].map(p => p.y + p.h)) };
}

// 586.1: a bill a little too long for one label prints its type a step
// smaller rather than run onto a second label - down to 85%, about the
// 80 mm roll's own size; longer than that, it keeps its size and breaks
// cleanly between labels. A template can turn this off with page.fit false.
const LABEL_FIT_STEPS = [0.95, 0.9, 0.85];
const scaledType = (layout, s) => ({ ...layout, elements: (layout.elements || []).map(el =>
  (el.type === 'line' || el.type === 'box' || el.type === 'image' ? el : { ...el, fontSize: (el.fontSize || (el.type === 'table' ? 8 : 9)) * s })) });
function rollFit(layout, ctx, lines, pw) {
  const designed = layout;
  layout = smartTable(designed, lines);
  const plan = rollPlan(layout, ctx, lines, pw);
  const label = rollLabelMM(layout.page);
  if (!label || plan.end <= label - 1 || layout.page?.fit === false) return { layout, plan };
  for (const s of LABEL_FIT_STEPS) {
    const smaller = smartTable(scaledType(designed, s), lines);
    const p = rollPlan(smaller, ctx, lines, pw);
    if (p.end <= label - 1) return { layout: smaller, plan: p };
  }
  return { layout, plan };
}

export function renderPages(layout, doc, opts = {}) {
  const [pw, ph] = pageDims(layout.page);
  const ctx = printContext(doc);
  if (['POSTaxInvoice', 'SalesInvoice', 'OMSBill'].includes(doc.transaction)) doc = { ...doc, lines: billLines(doc.lines) }; // 620.2
  if (opts.design || !isRollPage(layout.page)) layout = smartTable(layout, doc.lines || []);
  const table = itemsTable(layout);
  const chunks = paginate(layout, doc, opts);
  const total = chunks.length;
  const hasBrand = (layout.elements || []).some(el =>
    (el.type === 'field' && el.key === 'brand.name') || (el.type === 'text' && /\{brand\.name\}/.test(el.text || '')));
  // A roll is one page that ends under the last thing printed (586.1: its
  // blocks flow, rollPlan).
  const roll = isRollPage(layout.page) && !opts.design;
  let plan = null;
  if (roll) ({ layout, plan } = rollFit(layout, ctx, doc.lines || [], pw));
  const tableHTML = (el, top, h, rows) => `<div class="${esc(elementClass(el))}" data-css="${esc(boxStyle({ ...el, y: top, h, border: false, bg: '' }))}"><table class="${tableClass(el)}" data-css="font-size:${esc(el.fontSize || 8)}pt">${tableHead(el)}<tbody>${tableRowsHTML(el, rows)}</tbody></table></div>`;
  return (opts.design ? chunks.slice(0, 1) : chunks).map((rows, i) => {
    const pageNo = i + 1;
    const first = opts.design || pageNo === 1, last = opts.design || pageNo === total;
    const page = document.createElement('div');
    page.className = `tdp-page${layout.page?.dense ? ' tdp-dense' : ''}`;
    page.style.width = `${pw}mm`;
    page.style.height = `${ph}mm`;
    let bottom = 0;
    page.style.fontFamily = layout.page?.font || 'Inter, Arial, sans-serif';
    let html = '';
    if (first && !hasBrand && ctx.brand.name) {
      html += `<div class="tdp-el tdp-brand-auto" data-css="left:${esc(layout.page?.margin ?? 10)}mm;top:3mm;width:${pw - 2 * (layout.page?.margin ?? 10)}mm;height:6mm;">${esc(ctx.brand.name)}</div>`;
    }
    (layout.elements || []).forEach(src => {
      if (src.hidden) return;
      if (plan) {
        const at = plan.at.get(src);
        if (!at) return; // blank: takes no room
        if (src.type === 'table') at.pieces.forEach(pc => { html += tableHTML(src, pc.y, pc.h, rows.slice(pc.from, pc.to)); });
        else html += `<div class="${esc(elementClass(src))}" data-css="${esc(boxStyle({ ...src, y: at.y, h: at.h }))}">${plan.inner.get(src)}</div>`;
        bottom = Math.max(bottom, at.y + at.h);
        return;
      }
      if (!printsOnPage(src, table, first, last)) return;
      const el = src;
      if (el.type === 'table') {
        const { top, bottom: end } = el === table && !opts.design ? tableBox(layout, el, first, last) : { top: el.y, bottom: el.y + el.h };
        bottom = Math.max(bottom, end);
        html += tableHTML(el, top, end - top, rows);
        return;
      }
      const inner = elementHTML(el, ctx, { page: pageNo, pages: total, design: !!opts.design });
      if (inner === '' && !['box', 'line'].includes(el.type)) return;
      bottom = Math.max(bottom, el.y + el.h);
      html += `<div class="${esc(elementClass(el))}" data-css="${esc(boxStyle(el))}">${inner}</div>`;
    });
    // 586.1: a label roll's page is whole labels, so the printer's cut falls
    // where the flow planned it.
    const label = roll ? rollLabelMM(layout.page) : 0;
    const labels = label ? Math.max(1, Math.ceil((bottom - 0.01) / label)) : 0;
    if (label) page.style.height = `${labels * label}mm`;
    else if (roll) page.style.height = `${Math.ceil(bottom + (layout.page?.margin ?? 3))}mm`;
    // 620.2: a bill of several labels says which bill and which page on each.
    if (labels > 1 && layout.page?.foot === 'bottom') {
      const m = layout.page?.margin ?? 3;
      const strip = (top, text) => `<div class="tdp-el tdp-text" data-css="left:${m}mm;top:${top}mm;width:${pw - 2 * m}mm;height:${STRIP_MM}mm;font-size:8pt;text-align:center">${esc(text)}</div>`;
      for (let k = 0; k < labels; k++) {
        if (k) html += strip(k * label + m, `Bill: ${ctx.number || ''} · Page ${k + 1} of ${labels}`);
        if (k < labels - 1) html += strip((k + 1) * label - m - STRIP_MM + 0.5, `Continued · Page ${k + 1} of ${labels}`);
      }
    }
    page.innerHTML = html;
    applyDataCss(page); // 49.4.3: now - the page may be rasterised before it is ever attached
    return page;
  });
}

// ---------------------------------------------------------------------------
// Printing
// ---------------------------------------------------------------------------

export async function printPages(pages, layout, height = 0) {
  await tradeStylesReady;
  const [pw] = pageDims(layout.page);
  const ph = height || renderedHeightMM(pages[0], layout);
  let area = document.getElementById('trade-print-area');
  if (!area) {
    area = document.createElement('div');
    area.id = 'trade-print-area';
    document.body.appendChild(area);
  }
  area.innerHTML = '';
  pages.forEach(p => area.appendChild(p));
  adoptCss('trade-page-style', `@page { size: ${pw}mm ${ph}mm; margin: 0; }`); // 49.4.3: a constructed sheet
  applyDataCss(area);
  // Wait for embedded images so none prints blank.
  await Promise.all([...area.querySelectorAll('img')].map(img => img.complete ? null : new Promise(r => { img.onload = img.onerror = r; })));
  document.body.classList.add('trade-printing');
  const done = () => {
    document.body.classList.remove('trade-printing');
    area.innerHTML = '';
    window.removeEventListener('afterprint', done);
  };
  window.addEventListener('afterprint', done);
  window.print();
  setTimeout(() => { if (document.body.classList.contains('trade-printing')) done(); }, 60000);
}

// quiet (213.3): a caller with its own fallback says nothing on failure.
async function fetchPrintData(txn, id, store, images, quiet = false) {
  const qs = new URLSearchParams();
  if (store) qs.set('store', store);
  if (images) qs.set('images', '1');
  const res = await window.apiFetch(`/api/v1/print/document/${encodeURIComponent(txn)}/${encodeURIComponent(id)}?${qs}`);
  if (!res) return null;
  if (!res.ok) { if (!quiet) await window.showApiError(res, 'Could not prepare this document for printing.'); return null; }
  return res.json();
}

// warmTillBill (621.2) fetches a bill just paid and gets its printer ready
// while the paid screen shows, so Print Receipt opens at once. Called again
// after the bill is corrected, and used once.
let warmBill = null;
export function warmTillBill(id, store = '') {
  warmBill = { id, at: Date.now(), data: fetchPrintData('POSTaxInvoice', id, '', false, true).catch(() => null) };
  window.loadViewModule('./print-routing.js').then(r => r.warmPrinting('Receipt', store)).catch(() => {});
  pdfModule().catch(() => {});
}
async function takeWarmBill(txn, id) {
  const w = warmBill;
  if (!w || txn !== 'POSTaxInvoice' || w.id !== id || Date.now() - w.at > 120000) return null;
  warmBill = null;
  return w.data;
}

// printTillBill (621.3) prints a bill just paid with no window: its default
// template on this computer's printer. False, and nothing printed, when the
// bill printed before or this computer has no printer set up for it - the
// cashier's Print Receipt does those.
export async function printTillBill(id, opts = {}) {
  const txn = 'POSTaxInvoice';
  await tradeStylesReady;
  let data = await takeWarmBill(txn, id) || await fetchPrintData(txn, id, '', false, true);
  if (!data || data.document.issue?.reprint) return false;
  const { templateId, paper } = defaultPrintChoice(data, txn, true);
  const layout = choiceLayout(data, txn, templateId, paper);
  const r = await window.loadViewModule('./print-routing.js');
  if (!await r.silentSetUp(isRollPage(layout.page) ? 'Receipt' : txn, data.document.store?.code || '')) return false;
  if (layoutUsesImages(layout)) data = await fetchPrintData(txn, id, '', true, true) || data;
  if (opts.cashTendered) addChangeText(data.document, opts.cashTendered);
  if (!await printLayout(txn, layout, data.document)) return false;
  logPrint(txn, id, data.document, 'Print', '', { templateId });
  await printExtras(data, txn);
  return true;
}

// --- 213.1 / 213.2: paper, template and their defaults -------------------
//
// User, 2026-11-15: "If user want to change the paper. They can change
// easily for that txn before print. choose the template ... It will default
// mapped and it can changed aswell while saving or printing". A print offers
// each template on its paper, the built-in standard layout and, on a bill,
// the built-in roll in both widths; the Print Profile says which it starts on.

const ROLL_PAPERS = ['80 mm roll (3 inch)', '58 mm roll (2 inch)', '4 inch roll (4x6 label)'];
// paperOf is a layout's paper: one of PAGE_SIZES, A4 when it names none.
const paperOf = (layout) => (PAGE_SIZES[layout?.page?.size] ? layout.page.size : 'A4');

// printChoices lists what a print can use: {id, name, recommended, paper}.
function printChoices(data, txn) {
  const doc = data.document;
  const list = (data.templates || []).map(t => ({ id: t.id, name: t.name, recommended: !!t.recommended, paper: paperOf(parseLayout(t.layout, txn, doc)) }));
  list.push({ id: '', name: 'Standard layout (built-in)', paper: paperOf(defaultLayout(txn, doc)) });
  // 628.6: a print profile's sheet that no template is on (A5) gets the
  // standard layout fitted to it, instead of the print starting on A4.
  const want = doc?.fields?.print_profile?.paper;
  if (sheetPaper(want) && !list.some(c => c.paper === want)) list.push({ id: '', name: 'Standard layout (built-in)', paper: want });
  if (offersRollBill(txn)) ROLL_PAPERS.forEach(paper => list.push({ id: ROLL_TEMPLATE_ID, name: 'Roll bill (built-in)', paper }));
  return list;
}

// bestForPaper is the template a paper starts on: the profile's, the best
// match, any saved one, then the built-in.
function bestForPaper(choices, paper, profile = {}) {
  const on = choices.filter(c => c.paper === paper);
  return on.find(c => c.id && c.id === profile.template_id) || on.find(c => c.recommended)
    || on.find(c => c.id && c.id !== ROLL_TEMPLATE_ID) || on[0] || null;
}

// defaultPrintChoice is where a print starts, {templateId, paper}: the print
// profile's template, then its paper, then - preferRoll, the till - a roll,
// then the best match, then the standard layout.
export function defaultPrintChoice(data, txn, preferRoll = false) {
  const choices = printChoices(data, txn);
  const profile = data.document?.fields?.print_profile || {};
  const roll = (c) => isRollPage({ size: c.paper });
  const c = choices.find(x => x.id && x.id !== ROLL_TEMPLATE_ID && x.id === profile.template_id)
    || (profile.paper && bestForPaper(choices, profile.paper, profile))
    || (preferRoll && (choices.find(x => x.recommended && roll(x)) || choices.find(x => x.id && x.id !== ROLL_TEMPLATE_ID && roll(x))
      || choices.find(x => x.id === ROLL_TEMPLATE_ID)))
    || choices.find(x => x.recommended) || choices.find(x => x.id === '');
  return { templateId: c.id, paper: c.paper };
}

// choiceLayout is the layout a choice prints with. 628.6: the built-in
// standard layout on another sheet (a print profile's A5) is fitted to it.
// withBillQR (620.3) ends a roll bill with the QR to its digital copy, only
// when the server put a link on it (Settings › QR on the bill, off by default).
export function withBillQR(layout, doc) {
  if (!doc?.fields?.bill_link) return layout;
  const [pw] = PAGE_SIZES[layout.page.size], side = Math.min(24, pw - 10);
  const y = Math.max(...layout.elements.map(el => el.y + el.h)) + 1;
  return { ...layout, elements: [...layout.elements,
    { id: 'bill-qr', type: 'qr', key: 'fields.bill_link', x: (pw - side) / 2, y, w: side, h: side, pages: 'last' },
    { id: 'bill-qr-text', type: 'text', text: 'Scan for your bill', x: (pw - 48) / 2, y: y + side + 0.5, w: 48, h: 4, fontSize: 7, align: 'center', pages: 'last' }] };
}

function choiceLayout(data, txn, templateId, paper) {
  if (templateId === ROLL_TEMPLATE_ID) return withBillQR(rollBillLayout(txn, paper), data?.document);
  const t = (data?.templates || []).find(x => x.id === templateId);
  const layout = parseLayout(t ? t.layout : '', txn, data?.document);
  return !t && sheetPaper(paper) && paper !== paperOf(layout) ? fitLayoutToPaper(layout, paper) : layout;
}

// sheetPaper: a cut sheet (A4, A5, Letter), not a roll.
const sheetPaper = (paper) => !!PAGE_SIZES[paper] && !isRollPage({ size: paper });

// fitLayoutToPaper (628.6) scales a layout to another sheet, every position,
// size and font by the same factor, as a printer's "fit to page" does.
export function fitLayoutToPaper(layout, paper) {
  const from = PAGE_SIZES[layout?.page?.size] || PAGE_SIZES.A4, to = PAGE_SIZES[paper];
  if (!to) return layout;
  const k = Math.min(to[0] / from[0], to[1] / from[1]);
  const sc = (v) => (typeof v === 'number' ? Math.round(v * k * 100) / 100 : v);
  return {
    ...layout,
    page: { ...layout.page, size: paper, margin: sc(layout.page?.margin ?? 10) },
    elements: (layout.elements || []).map(e => ({ ...e, x: sc(e.x), y: sc(e.y), w: sc(e.w), h: sc(e.h), fontSize: sc(e.fontSize), thickness: sc(e.thickness) }))
  };
}

// extraPrints (213.5) is the extra prints a print profile asks for beyond the
// main one: its "Extra prints" line, entries "<template or Roll 80 / Roll 58 /
// Standard> x<copies>", each as {name, templateId, paper, copies}. An entry
// that names nothing this print has is skipped. Each prints on the printer
// set up for its paper (213.1): a roll to Receipt, a page to the kind's.
function extraPrints(data, txn) {
  const raw = String(data?.document?.fields?.print_profile?.extra_prints || '');
  const choices = printChoices(data, txn);
  const out = [];
  raw.split(/[,;\n]/).forEach(part => {
    const m = /^\s*(.*?)\s*(?:[x×]\s*(\d+))?\s*$/i.exec(part);
    const key = (m && m[1] || '').trim().toLowerCase();
    if (!key) return;
    const copies = Math.min(9, Math.max(1, parseInt(m[2] || '1', 10)));
    let c = null;
    if (/^roll\s*-?\s*80/.test(key)) c = choices.find(x => x.id === ROLL_TEMPLATE_ID && x.paper === ROLL_PAPERS[0]);
    else if (/^roll\s*-?\s*58/.test(key)) c = choices.find(x => x.id === ROLL_TEMPLATE_ID && x.paper === ROLL_PAPERS[1]);
    else if (/^roll\s*-?\s*(4\b|4x6|101)/.test(key)) c = choices.find(x => x.id === ROLL_TEMPLATE_ID && x.paper === ROLL_PAPERS[2]);
    else if (key === 'standard') c = choices.find(x => x.id === '');
    else c = choices.find(x => x.id && x.id !== ROLL_TEMPLATE_ID && (x.id.toLowerCase() === key || String(x.name).toLowerCase() === key));
    if (c) out.push({ name: c.id === ROLL_TEMPLATE_ID ? `Roll bill (${c.paper})` : c.name, templateId: c.id, paper: c.paper, copies });
  });
  return out;
}

// printExtras (213.5) prints each extra print of the profile once the main
// one went out. One that fails is named and the others still print; the
// main print is never repeated.
async function printExtras(data, txn) {
  const failed = [];
  for (const x of extraPrints(data, txn)) {
    for (let i = 0; i < x.copies; i++) {
      try {
        if (!await printLayout(txn, choiceLayout(data, txn, x.templateId, x.paper), data.document)) { failed.push(x.name); break; }
      } catch (err) {
        console.error('[print] extra print failed', x.name, err);
        failed.push(x.name);
        break;
      }
    }
  }
  if (failed.length) await window.showCustomAlert?.(`The main print went out. These extra prints did not: ${failed.join(', ')}. Reprint them from Reprint.`, 'Print');
}

// addChangeText (Stage 130.16, 74.3.4) puts the change handed back on a till
// bill - the till's own arithmetic.
function addChangeText(doc, cashTendered) {
  const fields = doc.fields || (doc.fields = {});
  const cash = (fields.tender_list || []).filter(t => /cash/i.test(t.mode)).reduce((s, t) => s + Number(t.amount || 0), 0);
  if (Number(cashTendered) > cash && cash > 0) fields.change_text = `Cash given ${Number(cashTendered).toFixed(2)} · Change ${(Number(cashTendered) - cash).toFixed(2)}`;
}

// transactionsFor is which print transactions a document offers.
function transactionsFor(doctype, doc) {
  if (doctype === 'PurchaseOrder') return ['PurchaseOrder', 'VendorPO'];
  if (doctype === 'GRN') return ['GRN', 'GRNVendorCopy'];
  if (doctype === 'TransferOrder') return (doc && doc.status === 'Received') ? ['TransferIn', 'TransferOut'] : ['TransferOut', 'TransferIn'];
  const t = TRANSACTIONS.find(x => x.doctype === doctype);
  // Stage 127.3: any other transaction prints through the generic format.
  return t ? [t.key] : (doctype ? [doctype] : []);
}

// printTransactionDocument opens the print dialog: transaction (PO / Vendor
// PO, Transfer Out / In), paper and template (213.1: the print profile's
// first, else the best match), the store the print is generated from, the
// printer for this print, a live preview, Print, and for a PO the Excel
// download. opts.roll (the till, a till bill's reprint) starts on a roll when
// no profile says otherwise; opts.cashTendered adds the change line;
// opts.onUnavailable runs, quietly, instead of an error when the document
// cannot be printed this way.
export async function printTransactionDocument(doctype, id, opts = {}) {
  await tradeStylesReady;
  // Stage 130.17 (127.3.2): opts.only prints one transaction of the record
  // that its own list does not offer (a receipt voucher, a statement). So
  // does a transaction marked only (BLD-041: Reprint passes the voucher's
  // txn without opts.only, which printed the invoice format by the voucher's
  // id and failed with 404).
  const only = opts.only || TRANSACTIONS.some(t => t.key === opts.txn && t.only);
  const txns = only && opts.txn ? [opts.txn] : transactionsFor(doctype, opts.doc);
  if (!txns.length) { await window.showCustomAlert?.(`${doctype} has no print layout.`, 'Print'); return; }
  // templateId null: not chosen yet, so the default applies. printer: the
  // Printer record this one print goes to (213.1), null for this computer's
  // own choice for the kind.
  const S = { txn: opts.txn && txns.includes(opts.txn) ? opts.txn : txns[0], store: '', templateId: null, paper: '', choices: [], printer: null, data: null, images: false };

  const overlay = document.createElement('div');
  overlay.className = 'td-overlay';
  overlay.innerHTML = `
    <div class="td-dialog" role="dialog" aria-modal="true" aria-label="Print">
      <div class="td-dialog-head">
        <h2>${opts.reprint ? 'Reprint' : 'Print'}</h2>
        <button type="button" class="btn btn-ghost btn-sm" data-td="close" aria-label="Close">&times;</button>
      </div>
      <div class="td-dialog-controls">
        ${txns.length > 1 ? `<label class="form-label">Print as<select class="form-input" data-td="txn">${txns.map(t => `<option value="${t}"${t === S.txn ? ' selected' : ''}>${esc(txnLabel(t))}</option>`).join('')}</select></label>` : `<div class="td-txn">${esc(txnLabel(S.txn))}</div>`}
        <label class="form-label">Paper<select class="form-input" data-td="paper"></select></label>
        <label class="form-label">Template<select class="form-input" data-td="template"></select></label>
        <label class="form-label">Generating store<input type="text" class="form-input" data-td="store" placeholder="Document's own store" autocomplete="off"></label>
        <div class="td-printer hidden" data-td="printer"></div>
        <div class="td-dialog-actions">
          <button type="button" class="btn btn-outline btn-sm" data-td="design">Design templates</button>
          <button type="button" class="btn btn-outline btn-sm" data-td="csv">CSV</button>
          <button type="button" class="btn btn-outline btn-sm" data-td="xlsx">Excel</button>
          <button type="button" class="btn btn-outline btn-sm hidden" data-td="excel">Excel with pictures</button>
          <button type="button" class="btn btn-outline btn-sm" data-td="pdf">PDF</button>
          <button type="button" class="btn btn-outline btn-sm" data-td="send">Send</button>
          <button type="button" class="btn btn-primary btn-sm" data-td="print">Print</button>
        </div>
      </div>
      <div class="td-preview" data-td="preview"><div class="td-loading">Preparing…</div></div>
    </div>`;
  document.body.appendChild(overlay);
  const q = (k) => overlay.querySelector(`[data-td="${k}"]`);
  const close = () => { overlay.remove(); document.removeEventListener('keydown', onKey); opts.onClose?.(); };
  const onKey = (e) => { if (e.key === 'Escape') close(); };
  document.addEventListener('keydown', onKey);
  overlay.addEventListener('click', (e) => { if (e.target === overlay) close(); });
  q('close').addEventListener('click', close);
  if (window.attachLinkTypeahead) window.attachLinkTypeahead(q('store'), 'Location');

  const currentLayout = () => choiceLayout(S.data, S.txn, S.templateId, S.paper);
  const paint = async () => {
    const layout = currentLayout();
    await qrEncoderReady(layout);
    const pages = renderCopies(layout, S.data.document);
    const prev = q('preview');
    prev.innerHTML = '';
    const [pw] = pageDims(layout.page);
    const scale = Math.min(1, (prev.clientWidth - 32) / (pw * PX_PER_MM));
    pages.forEach(p => {
      const wrap = document.createElement('div');
      wrap.className = 'td-preview-page';
      wrap.style.width = `${pw * PX_PER_MM * scale}px`;
      wrap.style.height = `${renderedHeightMM(p, layout) * PX_PER_MM * scale}px`;
      p.style.transform = `scale(${scale})`;
      p.style.transformOrigin = 'top left';
      wrap.appendChild(p);
      prev.appendChild(wrap);
    });
    q('excel').classList.toggle('hidden', !(S.txn === 'VendorPO' || S.txn === 'PurchaseOrder'));
  };
  // renderPickers fills Paper (the papers this print has a layout for) and
  // Template (every template; picking one sets the paper).
  const renderPickers = () => {
    const papers = Object.keys(PAGE_SIZES).filter(p => S.choices.some(c => c.paper === p));
    q('paper').innerHTML = papers.map(p => `<option${p === S.paper ? ' selected' : ''}>${esc(p)}</option>`).join('');
    const seen = new Set();
    q('template').innerHTML = S.choices.filter(c => !seen.has(c.id) && seen.add(c.id))
      .map(c => `<option value="${esc(c.id)}"${c.id === S.templateId ? ' selected' : ''}>${esc(c.name)}${c.recommended ? ' (best match)' : ''}</option>`).join('');
  };
  let first = true;
  const load = async () => {
    q('preview').innerHTML = '<div class="td-loading">Preparing…</div>';
    // 213.3: the till's own receipt is its fallback, so a bill that cannot
    // print this way says nothing and hands over.
    const quiet = first && !!opts.onUnavailable;
    const fail = () => { close(); if (quiet) opts.onUnavailable(); };
    let data = (first && !S.store && !S.images && await takeWarmBill(S.txn, id)) || await fetchPrintData(S.txn, id, S.store, S.images, quiet);
    if (!data) { fail(); return; }
    S.choices = printChoices(data, S.txn);
    // 213.2: the print profile's choice until the user picks; a pick holds
    // across a store change while it still exists.
    if (S.templateId === null || !S.choices.some(c => c.id === S.templateId)) {
      ({ templateId: S.templateId, paper: S.paper } = defaultPrintChoice(data, S.txn, !!opts.roll));
    } else if (S.templateId !== ROLL_TEMPLATE_ID) {
      S.paper = S.choices.find(c => c.id === S.templateId).paper;
    }
    renderPickers();
    S.data = data;
    const needImages = layoutUsesImages(currentLayout());
    if (needImages && !S.images) {
      S.images = true;
      data = await fetchPrintData(S.txn, id, S.store, true, quiet);
      if (!data) { fail(); return; }
      S.data = data;
    }
    if (opts.cashTendered) addChangeText(S.data.document, opts.cashTendered);
    if (first) { first = false; q('print').focus(); }
    // 132.24: once printed, every print is the first copy (Stage 130.16),
    // store and all, so the store box is locked.
    const frozen = !!data.document.issue?.reprint;
    q('store').disabled = frozen;
    q('store').title = frozen ? 'Printed before: every print keeps the first copy' : '';
    if (frozen) { q('store').value = ''; S.store = ''; }
    if (!q('store').value) q('store').placeholder = `${data.document.store.name || 'Document store'} (${frozen ? 'as first printed' : "document's own"})`;
    paint();
  };
  // 213.1: a paper starts on its best template; a template brings its paper.
  // The printer follows the paper (a roll prints on the receipt printer).
  const picked = async () => {
    renderPickers();
    if (layoutUsesImages(currentLayout()) && !S.images) { S.images = true; await load(); } else paint();
    if (!q('printer').classList.contains('hidden')) showPrinter();
  };
  q('paper').addEventListener('change', () => {
    S.paper = q('paper').value;
    const c = bestForPaper(S.choices, S.paper, S.data?.document?.fields?.print_profile || {});
    if (c) S.templateId = c.id;
    picked();
  });
  q('template').addEventListener('change', () => {
    S.templateId = q('template').value;
    if (S.templateId !== ROLL_TEMPLATE_ID) S.paper = (S.choices.find(c => c.id === S.templateId) || {}).paper || S.paper;
    else if (!isRollPage({ size: S.paper })) S.paper = ROLL_PAPERS[0];
    picked();
  });
  const txnSel = q('txn');
  if (txnSel) txnSel.addEventListener('change', async () => { S.txn = txnSel.value; S.templateId = null; S.images = false; await load(); showPrinter(); });
  const storeChanged = () => { const v = q('store').value.trim(); if (v !== S.store) { S.store = v; load(); } };
  q('store').addEventListener('change', storeChanged);
  q('store').addEventListener('blur', storeChanged);
  q('print').addEventListener('click', () => busy(q('print'), async () => {
    if (!S.data) return;
    // Stage 127.6: a reprint says why before it prints, and the page says
    // it is a reprint.
    let reason = '';
    const issue = S.data.document.issue || {};
    if (issue.reprint && issue.control) {
      reason = await reprintAllowed(S.txn, id, S.data.document);
      if (!reason) return;
    } else if (opts.reprint) {
      reason = String((await window.showCustomPrompt('Why is this being printed again?', '', 'Reprint')) || '').trim();
      if (!reason) return;
    }
    if (opts.reprint || issue.reprint) S.data.document.reprint = true;
    // Stage 127.2: set up for silent print, a failure explains itself
    // instead of opening the browser's print dialog.
    if (await printLayout(S.txn, currentLayout(), S.data.document, { printer: S.printer })) {
      // 621.2: the window closes now; the log is written behind it.
      logPrint(S.txn, id, S.data.document, reason ? 'Reprint' : 'Print', reason, { templateId: S.templateId });
      const extras = S.data;
      close();
      await printExtras(extras, S.txn);
    }
  }));
  // Stage 98.4: with PrintBridge running, where this print goes on this
  // computer. 213.1: the kind follows the paper; the list is this computer's
  // printers, its choice for the kind first; another pick is for this print
  // only, and Change sets the computer's choice.
  let shownKind = '', shown = 0;
  const showPrinter = async () => {
    if (!S.data || !window.PrintAgent || !window.agentTryConnect || !await window.agentTryConnect()) return;
    const r = await window.loadViewModule('./print-routing.js');
    const kind = isRollPage({ size: S.paper }) ? 'Receipt' : r.printKindFor(S.txn), store = S.data.document.store?.code || '';
    if (kind !== shownKind) { S.printer = null; shownKind = kind; }
    const mine = ++shown;
    const [def, list] = await Promise.all([r.chosenPrinter(kind, store), r.computerPrinters()]);
    const el = q('printer');
    if (!el || mine !== shown) return;
    const name = (p) => p.os_printer_name || p.name || p.code;
    const others = list.filter(p => !def || p.code !== def.code);
    el.classList.remove('hidden');
    el.innerHTML = `<label class="form-label">${esc(kind)} printer<select class="form-input" data-td="printer-pick">
      <option value="">${esc(def ? name(def) : 'Choose at first print')}</option>
      ${others.map(p => `<option value="${esc(p.code)}"${S.printer?.code === p.code ? ' selected' : ''}>${esc(name(p))}</option>`).join('')}
      </select></label><button type="button" class="link-btn" data-td="change-printer" title="This computer's printer for ${esc(kind)}">Change</button>`;
    el.querySelector('[data-td="printer-pick"]').addEventListener('change', (e) => {
      S.printer = others.find(p => p.code === e.target.value) || null;
    });
    el.querySelector('[data-td="change-printer"]').addEventListener('click', async () => {
      if (await r.choosePrinter(kind, store, { ask: true })) { S.printer = null; showPrinter(); }
    });
  };
  q('excel').addEventListener('click', () => busy(q('excel'), () => downloadResponse(
    window.apiFetch(`/api/v1/procurement/purchase-order/${encodeURIComponent(id)}/excel${S.store ? `?store=${encodeURIComponent(S.store)}` : ''}`),
    'purchase-order.xlsx', 'Could not build the Excel file.')));
  // Stage 98.1: the lines as CSV / Excel, from the same print data.
  ['csv', 'xlsx'].forEach(fmt => q(fmt).addEventListener('click', () => busy(q(fmt), () => {
    const qs = new URLSearchParams({ format: fmt });
    if (S.store) qs.set('store', S.store);
    return downloadResponse(window.apiFetch(`/api/v1/print/document/${encodeURIComponent(S.txn)}/${encodeURIComponent(id)}?${qs}`),
      `lines.${fmt}`, 'Could not build the file.');
  })));
  // Stage 98.2 / 98.3: the PDF of what the preview shows, and sending it.
  const pdfNow = async () => {
    const layout = currentLayout();
    return { blob: await layoutPDF(layout, S.data.document), name: printFileName(S.data.document, 'pdf') };
  };
  q('pdf').addEventListener('click', () => busy(q('pdf'), async () => {
    const out = await pdfOrExplain(pdfNow);
    if (out) {
      (await pdfModule()).downloadBlob(out.blob, out.name);
      logPrint(S.txn, id, S.data.document, 'PDF');
    }
  }));
  q('send').addEventListener('click', () => S.data && openSendDocument(S.txn, id, { doc: S.data.document, store: S.store, makePDF: pdfNow,
    onDone: () => logPrint(S.txn, id, S.data.document, 'Send') }));
  q('design').addEventListener('click', async () => {
    const studio = await import('./print-template-studio.js' + VERSION_QUERY);
    close();
    const builtinRoll = S.templateId === ROLL_TEMPLATE_ID;
    studio.openPrintTemplateStudio({ txn: S.txn, templateId: builtinRoll ? '' : S.templateId, startLayout: builtinRoll ? rollBillLayout(S.txn, S.paper) : null, sample: { txn: S.txn, id } });
  });
  await load();
  showPrinter();
}

// busy disables a button while its action runs, so a double click does not
// download or send twice.
async function busy(btn, fn) {
  if (btn.disabled) return;
  btn.disabled = true;
  try { await fn(); } finally { btn.disabled = false; }
}

async function downloadResponse(resPromise, fallbackName, failMsg) {
  const res = await resPromise;
  if (!res) return;
  if (!res.ok) { await window.showApiError(res, failMsg); return; }
  const m = /filename="([^"]+)"/.exec(res.headers.get('Content-Disposition') || '');
  (await pdfModule()).downloadBlob(await res.blob(), m ? m[1] : fallbackName);
}

const pdfModule = () => import('./print-pdf.js' + VERSION_QUERY);

// layoutPDF is the PDF of a layout over print data (Stage 98.2).
// renderCopies (Stage 127.4) is renderPages once per copy label the
// document's print profile names - one print run is one set (Original for
// Recipient, Duplicate for Transporter...) - each page carrying its label at
// the top right unless the template places {copy_label} itself. A roll prints
// once.
export function renderCopies(layout, doc) {
  const labels = doc?.fields?.print_profile?.copy_labels || [];
  if (!labels.length || isRollPage(layout.page)) return renderPages(layout, doc);
  const placed = (layout.elements || []).some(e => String(e.text || e.key || '').includes('copy_label'));
  const [w] = pageDims(layout.page);
  const marked = placed ? layout : { ...layout, elements: [...(layout.elements || []),
    { id: 'copy-label', type: 'text', text: '{copy_label}', x: w - 80, y: 3, w: 70, h: 4.5, fontSize: 7.5, italic: true, bold: true, align: 'right', pages: 'all' }] };
  return labels.flatMap(label => renderPages(marked, { ...doc, copy_label: label }));
}

// place (506.1): the printer's { shiftMM, downMM } for a silent print.
export async function layoutPDF(layout, doc, place = {}) {
  await qrEncoderReady(layout);
  const [w] = pageDims(layout.page);
  const pages = renderCopies(layout, doc);
  return (await pdfModule()).pagesToPDF(pages, w, renderedHeightMM(pages[0], layout), place);
}

// placeOf (506.1) is a Printer record's alignment for a page: Shift right and
// Shift down, one shift per printer, the same its stickers take. A roll takes
// Shift right only - it has no fixed top.
const numOr = (v, d) => (Number.isFinite(parseFloat(v)) ? parseFloat(v) : d);
const placeOf = (printer, roll = false) => (printer
  ? { shiftMM: numOr(printer.shift_right_mm, 0), downMM: roll ? 0 : numOr(printer.shift_down_mm, 0) } : {});

// printLayout (Stage 127.2) prints a layout over print data the way every
// print does: silently when this computer is set up for that kind, the
// browser's print dialog only when it is not (or the user picks it after a
// failure). Returns false when the user gave up on a failed print.
// opts.printer (213.1) is a Printer record this one print goes to instead of
// this computer's choice for the kind.
export async function printLayout(txn, layout, doc, opts = {}) {
  await qrEncoderReady(layout);
  if (isRollPage(layout.page)) return printRollBill(layout, doc, opts);
  const make = async (place) => ({ blob: await layoutPDF(layout, doc, place), name: printFileName(doc, 'pdf') });
  const r = await window.loadViewModule('./print-routing.js');
  const [pw, ph] = pageDims(layout.page);
  return r.printNoDialog(r.printKindFor(txn), doc.store?.code || '',
    (why) => printSilently(txn, doc, make, why, opts.printer, { w: pw, h: ph }),
    () => printPages(renderCopies(layout, doc), layout));
}

// printMany (556.2) prints many documents of one kind as one job: each on its
// own default template, the pages of a paper size together.
export async function printMany(txn, ids) {
  await tradeStylesReady;
  const groups = new Map();
  for (const id of ids) {
    const data = await fetchPrintData(txn, id, '', false);
    if (!data) continue;
    const choice = defaultPrintChoice(data, txn);
    const layout = choiceLayout(data, txn, choice.templateId, choice.paper);
    await qrEncoderReady(layout);
    if (isRollPage(layout.page)) { await printRollBill(layout, data.document, {}); logPrint(txn, id, data.document, 'Print'); continue; }
    const key = `${pageDims(layout.page).join('x')}|${data.document.store?.code || ''}`;
    if (!groups.has(key)) groups.set(key, { layout, doc: data.document, pages: [], ids: [] });
    const g = groups.get(key);
    g.pages.push(...renderCopies(layout, data.document));
    g.ids.push([id, data.document]);
  }
  for (const g of groups.values()) {
    const [pw, ph] = pageDims(g.layout.page);
    const r = await window.loadViewModule('./print-routing.js');
    const make = async (place) => ({ blob: await (await pdfModule()).pagesToPDF(g.pages, pw, renderedHeightMM(g.pages[0], g.layout), place), name: `${txn}-${g.ids.length}.pdf` });
    const ok = await r.printNoDialog(r.printKindFor(txn), g.doc.store?.code || '',
      (why) => printSilently(txn, { ...g.doc, number: `${g.ids.length} bills` }, make, why, null, { w: pw, h: ph }),
      () => printPages(g.pages, g.layout));
    if (ok !== false) g.ids.forEach(([id, doc]) => logPrint(txn, id, doc, 'Print'));
  }
}

// printTillBills (ask 625) prints many till bills, each as the till prints one:
// its own paper, on this computer's printer, with no window. On a computer with
// no printer set up they go to the browser as one print, not one window a bill.
// A bill under reprint control is left out, as each needs its own reason. onEach
// hears the number it is on. Gives { done, left }; the rest were not printed
// because the user gave up on the printer.
export async function printTillBills(ids, onEach = () => {}) {
  const txn = 'POSTaxInvoice';
  await tradeStylesReady;
  const r = await window.loadViewModule('./print-routing.js');
  const done = [], left = [], silent = new Map(), sheets = new Map();
  const log = async (id, doc, templateId) => { await logPrint(txn, id, doc, 'Print', '', { templateId }); done.push(id); };
  for (const [i, id] of ids.entries()) {
    onEach(i + 1);
    let data = await fetchPrintData(txn, id, '', false);
    const issue = data?.document.issue || {};
    if (!data || (issue.reprint && issue.control)) { left.push(id); continue; }
    const { templateId, paper } = defaultPrintChoice(data, txn, true);
    let layout = choiceLayout(data, txn, templateId, paper);
    if (layoutUsesImages(layout)) {
      data = await fetchPrintData(txn, id, '', true) || data;
      layout = choiceLayout(data, txn, templateId, paper);
    }
    const doc = data.document, kind = isRollPage(layout.page) ? 'Receipt' : txn, at = `${kind}|${doc.store?.code || ''}`;
    doc.reprint = !!issue.reprint;
    if (!silent.has(at)) silent.set(at, await r.silentSetUp(kind, doc.store?.code || ''));
    if (silent.get(at)) {
      r.lastPrint.channel = '';
      await printLayout(txn, layout, doc);
      if (!r.lastPrint.channel) return { done, left };
      await log(id, doc, templateId);
      await printExtras(data, txn);
      continue;
    }
    await qrEncoderReady(layout);
    const size = pageDims(layout.page).join('x');
    if (!sheets.has(size)) sheets.set(size, { layout, pages: [], bills: [] });
    sheets.get(size).pages.push(...renderCopies(layout, doc));
    sheets.get(size).bills.push([id, doc, templateId]);
  }
  for (const s of sheets.values()) {
    await printPages(s.pages, s.layout, Math.max(...s.pages.map(p => renderedHeightMM(p, s.layout))));
    for (const b of s.bills) { r.lastPrint.channel = 'browser'; await log(...b); }
  }
  return { done, left };
}

// printPDFBlob (556.2) prints a PDF the server made (courier labels) on this
// computer's printer for its kind, else hands the file to the browser.
export async function printPDFBlob(kind, blob, name, store = '') {
  const r = await window.loadViewModule('./print-routing.js');
  return r.printNoDialog(kind, store, async (why) => {
    if (!window.PrintAgent || !window.agentTryPrint || !await window.agentTryConnect()) { why.reason = 'PrintBridge is not reachable.'; return false; }
    return window.agentTryPrint('Document', { documentRef: name, dataBase64: await (await pdfModule()).blobToBase64(blob), docFormat: 'pdf', printKind: r.printKindFor(kind), location: store, quiet: true, why });
  }, async () => (await pdfModule()).downloadBlob(blob, name));
}

// printFileName is "<title>-<number>.<ext>", as the server names its exports.
export function printFileName(doc, ext) {
  return `${`${doc.title || 'Document'}-${doc.number || doc.document_id || ''}`.replace(/[^A-Za-z0-9._-]+/g, '-').replace(/^-+|-+$/g, '')}.${ext}`;
}

// pdfOrExplain runs a PDF build; a browser that cannot draw the page (older
// Safari) is told to use Print → Save as PDF instead of failing silently.
async function pdfOrExplain(make) {
  try {
    return await make();
  } catch (err) {
    console.error('[print] PDF failed', err);
    await window.showCustomAlert?.('This browser could not make the PDF. Use Print and choose "Save as PDF" as the printer.', 'PDF');
    return null;
  }
}

// printSilently (Stage 98.4): with PrintBridge running, the print goes straight to
// this computer's printer for its kind - chosen once (print-routing.js) - as
// the PDF of these pages. false: no tray, or no printer was chosen; the
// caller opens the browser's print dialog as before. printer: this print's
// own Printer record (213.1), else the kind's. 506.1: the page is drawn moved
// by that printer's alignment; paper ({ w, h } mm) is what the first print
// asks about and the Fix after it checks (print-check.js).
async function printSilently(txn, doc, make, why = {}, printer = null, paper = null) {
  if (!window.PrintAgent || !window.agentTryPrint || !await window.agentTryConnect()) { why.reason = 'PrintBridge is not reachable.'; return false; }
  const r = await window.loadViewModule('./print-routing.js');
  const kind = r.printKindFor(txn), store = doc.store?.code || '';
  const target = printer || await r.chosenPrinter(kind, store).catch(() => null);
  const out = await pdfOrExplain(() => make(placeOf(target)));
  if (!out) { why.reason = 'The PDF could not be made.'; return false; }
  return window.agentTryPrint('Document', {
    documentRef: doc.number || out.name, dataBase64: await (await pdfModule()).blobToBase64(out.blob), docFormat: 'pdf',
    printKind: kind, printerCode: printer?.code, location: store, quiet: true, why,
    paper: paper && { ...paper, kind, store }
  });
}

// printCheckPage (506.3) prints Fix from photo's check page on a document
// printer, the way that printer's documents go: a bill roll or a 4x6 label
// like the bill (ESC-POS, TSPL or PDF), a sheet as a PDF moved by the
// printer's alignment. true when PrintBridge took it.
export async function printCheckPage(printer, paper, page) {
  const r = await window.loadViewModule('./print-routing.js');
  const store = paper.store || (window.erpWorkingStore || {}).code || '';
  const w = numOr(paper.w, 80), h = paper.roll ? 50 : numOr(paper.h, 297);
  const browserPrint = async () => { await window.showCustomAlert?.('The check page prints through PrintBridge only.', 'Fix from photo'); };
  if (paper.roll || paper.label) {
    await rollToReceipt([page], w, h, 'Check page', store, browserPrint, printer, true);
  } else {
    const kind = paper.kind || 'Other Documents';
    await r.printNoDialog(kind, store, async (why) => {
      if (!window.PrintAgent || !window.agentTryPrint || !await window.agentTryConnect()) { why.reason = 'PrintBridge is not reachable.'; return false; }
      const pdf = await pdfModule();
      return window.agentTryPrint('Document', { documentRef: 'Check page', dataBase64: await pdf.blobToBase64(await pdf.pagesToPDF([page], w, h, placeOf(printer))),
        docFormat: 'pdf', printKind: kind, printerCode: printer.code, location: store, quiet: true, why });
    }, browserPrint);
  }
  return r.lastPrint.channel === 'agent';
}

// printRollBill prints a roll layout (Stage 106.3). With PrintBridge running it
// goes to this computer's Receipt printer: an ESC-POS printer gets the page
// drawn as a raster image - the same picture the preview shows, logo and all -
// and a printer driven by its Windows driver gets it as a PDF. Otherwise, or
// if that fails, the browser's print dialog.
export async function printRollBill(layout, doc, opts = {}) {
  await qrEncoderReady(layout);
  const pages = renderPages(layout, doc);
  const [w] = pageDims(layout.page);
  const h = renderedHeightMM(pages[0], layout);
  await rollToReceipt(pages, w, h, doc.number, doc.store?.code || '', () => printPages(pages, layout), opts.printer);
  return true;
}

// rollToReceipt sends roll pages to this computer's Receipt printer through
// PrintBridge (Stage 127.2): ESC-POS raster for an ESC-POS printer, else the
// PDF. browserPrint only when this computer is not set up for receipts, or
// the user picks it after a failure. Handled either way: a print the user
// gave up on must not fall through to another path that opens the dialog.
// override (213.1): this print's own printer. 506.2: each bill carries its
// paper for the ask after the first print and the Fix after every one; a
// check page (Fix from photo's own print) does not.
async function rollToReceipt(pages, w, h, ref, store, browserPrint, override = null, check = false) {
  const r = await window.loadViewModule('./print-routing.js');
  const trySilent = async (why) => {
    if (!window.PrintAgent || !window.agentTryPrint || !window.agentTryConnect || !await window.agentTryConnect()) { why.reason = 'PrintBridge is not reachable.'; return false; }
    // Stage 127.2: the first bill on a new computer picks (or asks once
    // for) its receipt printer, as every other print does.
    const printer = override || await r.chosenPrinter('Receipt', store) || await r.choosePrinter('Receipt', store);
    if (!printer) { Object.assign(why, { setup: true, reason: 'No receipt printer is chosen for this computer. Retry to choose one.' }); return false; }
    const pdf = await pdfModule();
    const lang = String(printer.printer_language || '');
    const escpos = /ESC-?POS/i.test(lang), tspl = /^TSPL$/i.test(lang.trim());
    const num = (v, d) => (Number.isFinite(parseFloat(v)) ? parseFloat(v) : d);
    const paperMM = num(printer.label_width_mm, w), dpi = num(printer.dpi, 203), shiftMM = num(printer.shift_right_mm, 0);
    // 509.2: a TSPL label printer (the 4x6 Y468BT) gets the bill as labels,
    // each starting on a new one, the way a sticker goes.
    const dataBase64 = escpos
      ? await pdf.pageToESCPOS(pages[0], w, h, { paperMM, dpi, shiftMM })
      : tspl
        ? await pdf.pageToTSPL(pages[0], w, h, { labelMM: paperMM, labelHeightMM: num(printer.label_height_mm, 152.4), dpi, shiftMM,
          downMM: num(printer.shift_down_mm, 0), density: printer.darkness ?? '', speed: printer.print_speed ?? '' })
        : await pdf.blobToBase64(await pdf.pagesToPDF(pages, w, h, placeOf(printer, true)));
    const paper = tspl ? { w: paperMM, h: num(printer.label_height_mm, 152.4), label: true } : { w: escpos ? paperMM : w, roll: true };
    return window.agentTryPrint('Document', { documentRef: ref, dataBase64, docFormat: escpos ? 'ESC-POS' : tspl ? 'TSPL' : 'pdf',
      printKind: 'Receipt', printerCode: printer.code, location: store, quiet: true, why,
      paper: check ? null : { ...paper, kind: 'Receipt', store } });
  };
  return r.printNoDialog('Receipt', store, trySilent, browserPrint);
}

// printSlip (Stage 127.2) prints a small slip the till builds as HTML - an
// advance voucher, a gift-card receipt - on this computer's receipt printer,
// like the bill. browserPrint is how the slip printed before.
// 49.4.3: the slip's look is .tdp-slip in trade-docs.css - the one sheet the
// PDF / ESC-POS rasteriser embeds - not a <style> in the markup, which a
// strict style-src refuses. The page goes on as a node: the rasteriser clones
// it, and the string it used to get made every silent slip print fail.
export async function printSlip(html, ref, browserPrint) {
  await tradeStylesReady;
  const probe = document.createElement('div');
  probe.style.cssText = 'position:fixed; left:-10000px; top:0;';
  probe.innerHTML = `<div class="tdp-slip">${html}</div>`;
  document.body.appendChild(probe);
  applyDataCss(probe);
  const page = probe.firstElementChild;
  const h = Math.ceil(page.getBoundingClientRect().height / (96 / 25.4)) + 2;
  probe.remove();
  return rollToReceipt([page], 80, h, ref, (window.erpWorkingStore || {}).code || '', browserPrint);
}

// printPOSBill is the till's bill without the print dialog (Stage 106.3):
// the sale's tax invoice where the print profile says (213.2), else on the
// roll - the client's own roll template when there is one, else the built-in
// bill. Quiet on failure: false sends the till back to its older receipt.
export async function printPOSBill(cartNumber, cashTendered = 0) {
  await tradeStylesReady;
  const get = async (images) => {
    const res = await window.apiFetch(`/api/v1/print/document/POSTaxInvoice/${encodeURIComponent(cartNumber)}${images ? '?images=1' : ''}`);
    return res && res.ok ? res.json() : null;
  };
  let data = await get(false);
  if (!data) return false;
  const pick = defaultPrintChoice(data, 'POSTaxInvoice', true);
  let layout = choiceLayout(data, 'POSTaxInvoice', pick.templateId, pick.paper);
  if (layoutUsesImages(layout)) {
    data = (await get(true)) || data;
    layout = choiceLayout(data, 'POSTaxInvoice', pick.templateId, pick.paper);
  }
  // Stage 130.16 (74.1.4): a bill printed before is a reprint; under reprint
  // control it needs its reason (and approval) - handled here either way, so
  // the till never falls back to an unchecked receipt.
  const issue = data.document.issue || {};
  let reason = '';
  if (issue.reprint && issue.control) {
    reason = await reprintAllowed('POSTaxInvoice', cartNumber, data.document);
    if (!reason) return true;
  }
  data.document.reprint = !!issue.reprint;
  addChangeText(data.document, cashTendered);
  if (await printLayout('POSTaxInvoice', layout, data.document)) {
    logPrint('POSTaxInvoice', cartNumber, data.document, reason ? 'Reprint' : 'Print', reason, { templateId: pick.templateId }); // Stage 127.6
    await printExtras(data, 'POSTaxInvoice'); // 213.5
  }
  return true;
}

// previewLayout (Stage 143.4) shows a layout over print data as it will
// print - every copy, as printLayout prints them - with Close and Print;
// resolves true on Print. The template studio's Test print opens it.
export async function previewLayout(layout, doc, title) {
  await tradeStylesReady;
  await qrEncoderReady(layout);
  return previewPages(renderCopies(layout, doc), layout, title);
}

// previewPages shows rendered pages the way the print dialog's preview does,
// with Close and Print; resolves true on Print.
function previewPages(pages, layout, title) {
  return new Promise(resolve => {
    const overlay = document.createElement('div');
    overlay.className = 'td-overlay';
    overlay.innerHTML = `
      <div class="td-dialog s-970ccf" role="dialog" aria-modal="true" aria-label="${esc(title)}">
        <div class="td-dialog-head">
          <h2>${esc(title)}</h2>
          <button type="button" class="btn btn-ghost btn-sm" data-td="close" aria-label="Close">&times;</button>
        </div>
        <div class="td-dialog-controls">
          <div class="td-dialog-actions">
            <button type="button" class="btn btn-outline btn-sm" data-td="close">Close</button>
            <button type="button" class="btn btn-primary btn-sm" data-td="print">Print</button>
          </div>
        </div>
        <div class="td-preview" data-td="preview"></div>
      </div>`;
    document.body.appendChild(overlay);
    const prev = overlay.querySelector('[data-td="preview"]');
    const [pw] = pageDims(layout.page);
    const scale = Math.min(1.25, (prev.clientWidth - 32) / (pw * PX_PER_MM));
    pages.forEach(p => {
      const wrap = document.createElement('div');
      wrap.className = 'td-preview-page';
      wrap.style.width = `${pw * PX_PER_MM * scale}px`;
      wrap.style.height = `${renderedHeightMM(p, layout) * PX_PER_MM * scale}px`;
      p.style.transform = `scale(${scale})`;
      p.style.transformOrigin = 'top left';
      wrap.appendChild(p);
      prev.appendChild(wrap);
    });
    const done = (v) => { overlay.remove(); document.removeEventListener('keydown', onKey); resolve(v); };
    const onKey = (e) => { if (e.key === 'Escape') done(false); };
    document.addEventListener('keydown', onKey);
    overlay.addEventListener('click', (e) => { if (e.target === overlay) done(false); });
    overlay.querySelectorAll('[data-td="close"]').forEach(b => b.addEventListener('click', () => done(false)));
    const print = overlay.querySelector('[data-td="print"]');
    print.addEventListener('click', () => done(true));
    print.focus();
  });
}

// documentPDF builds a transaction's PDF with its best-match template, without
// opening the print dialog (Send to Vendor from the PO list).
export async function documentPDF(txn, id, store = '') {
  await tradeStylesReady;
  let data = await fetchPrintData(txn, id, store, false);
  if (!data) return null;
  // 628.6: the sent PDF starts where a print does (the print profile's
  // template and paper, then the recommended one), so both copies match.
  const choice = defaultPrintChoice(data, txn);
  const layout = choiceLayout(data, txn, choice.templateId, choice.paper);
  if (layoutUsesImages(layout)) data = (await fetchPrintData(txn, id, store, true)) || data;
  return { blob: await layoutPDF(layout, data.document), name: printFileName(data.document, 'pdf'), doc: data.document };
}

// openSendDocument (Stage 98.3) sends a print's PDF to the other party: the
// ERP emails it (the party's address filled in, editable), or the PDF is
// downloaded to send yourself - both always offered (decision D2). A PO is
// recorded as sent either way. opts: { doc, store, makePDF, onDone }.
export async function openSendDocument(txn, id, opts = {}) {
  await tradeStylesReady;
  let doc = opts.doc;
  if (!doc) {
    const data = await fetchPrintData(txn, id, opts.store || '', false);
    if (!data) return;
    doc = data.document;
  }
  const makePDF = opts.makePDF || (async () => documentPDF(txn, id, opts.store || ''));
  const isPO = doc.doctype === 'PurchaseOrder';
  const who = doc.party?.name || doc.party_title || '';
  const from = doc.brand?.name || doc.store?.name || '';
  const overlay = document.createElement('div');
  overlay.className = 'td-overlay';
  overlay.innerHTML = `
    <div class="td-dialog td-send" role="dialog" aria-modal="true" aria-label="Send">
      <div class="td-dialog-head">
        <h2>Send ${esc(doc.title || txnLabel(txn))} ${esc(doc.number || '')}</h2>
        <button type="button" class="btn btn-ghost btn-sm" data-sd="close" aria-label="Close">&times;</button>
      </div>
      <div class="td-send-body">
        <label class="form-label">To${who ? ` (${esc(who)})` : ''}<input type="email" multiple class="form-input" data-sd="to" value="${esc(doc.party?.email || '')}" placeholder="name@example.com" autocomplete="off"></label>
        <label class="form-label">Subject<input type="text" class="form-input" data-sd="subject" value="${esc(`${doc.title || txnLabel(txn)} ${doc.number || ''}${from ? ` from ${from}` : ''}`)}"></label>
        <label class="form-label">Message<textarea class="form-input" rows="5" data-sd="message">${esc(`Dear ${who || 'Sir / Madam'},\n\nPlease find attached ${doc.title || txnLabel(txn)} ${doc.number || ''}.\n\nRegards,\n${doc.store?.name || from}`)}</textarea></label>
        <div class="td-dialog-actions">
          <button type="button" class="btn btn-outline btn-sm" data-sd="download">Download PDF</button>
          <button type="button" class="btn btn-primary btn-sm" data-sd="send">Send email</button>
        </div>
      </div>
    </div>`;
  document.body.appendChild(overlay);
  const q = (k) => overlay.querySelector(`[data-sd="${k}"]`);
  const close = () => { overlay.remove(); document.removeEventListener('keydown', onKey, true); };
  const onKey = (e) => { if (e.key === 'Escape') { e.stopPropagation(); close(); } };
  document.addEventListener('keydown', onKey, true);
  q('close').addEventListener('click', close);
  (q('to').value ? q('message') : q('to')).focus();

  const recordPOSent = async () => {
    if (!isPO) return;
    const res = await window.apiFetch(`/api/v1/procurement/purchase-order/${encodeURIComponent(id)}/send`, { method: 'POST' });
    if (res && !res.ok) await window.showApiError(res, 'The PDF is downloaded, but the purchase order could not be marked as sent.');
  };
  const downloadInstead = async (out, note) => {
    (await pdfModule()).downloadBlob(out.blob, out.name);
    await recordPOSent();
    window.showToast?.(note, { variant: 'success' });
    close();
    opts.onDone?.();
  };
  q('download').addEventListener('click', () => busy(q('download'), async () => {
    const out = await pdfOrExplain(makePDF);
    if (out) await downloadInstead(out, `${out.name} downloaded${isPO ? ' and the PO marked as sent' : ''}.`);
  }));
  q('send').addEventListener('click', () => busy(q('send'), async () => {
    const to = q('to').value.trim();
    if (!to) {
      await window.showCustomAlert?.(`Add ${who ? `${who}'s` : 'an'} email address, or use Download PDF to send it yourself.`, 'Send');
      q('to').focus();
      return;
    }
    const out = await pdfOrExplain(makePDF);
    if (!out) return;
    const res = await window.apiFetch(`/api/v1/print/document/${encodeURIComponent(txn)}/${encodeURIComponent(id)}/send`, {
      method: 'POST',
      body: JSON.stringify({ to, subject: q('subject').value, message: q('message').value, file_name: out.name,
        pdf_base64: await (await pdfModule()).blobToBase64(out.blob), store: opts.store || '' })
    });
    if (!res) return;
    if (!res.ok) { await window.showApiError(res, 'The email could not be sent.'); return; }
    const data = await res.json();
    if (!data.sent) {
      await downloadInstead(out, 'This server has no mail account set up, so the PDF is downloaded - attach it to your own email or WhatsApp.');
      return;
    }
    window.showToast?.(`Sent to ${data.to || to}.`, { variant: 'success' });
    close();
    opts.onDone?.();
  }));
}

window.printTransactionDocument = (doctype, id, txn) => printTransactionDocument(doctype, id, { txn });

// Printing → Document templates tab (the gallery lives in the studio module).
export async function renderPrintTemplateGallery(container) {
  const studio = await import('./print-template-studio.js' + VERSION_QUERY);
  return studio.renderPrintTemplateGallery(container);
}
