// 626.2 (ask 626): what the operator's bill to a client and its receipt print.
// This file only says what goes where on the page; trade-docs.js draws the
// pages, prints them and makes the PDF, as it does for every other document.
// billPrint and receiptPrint take a bill as GET
// /api/v1/platform/billing/bills/{id} sends it and return { layout, doc }.

const FONT = 'Inter, Arial, sans-serif';
const money = 'money';
const col = (key, label, width, align, format) => ({ key, label, width, align, format });
const rows = (...v) => v.filter(Boolean).join('\n');
const named = (label, v) => (v ? `${label}: ${v}` : '');

// partyLines is an address block: the address as typed, then each number.
function partyLines(p) {
  const inAddress = p.state && String(p.address || '').toLowerCase().includes(p.state.toLowerCase());
  return rows(p.address, inAddress ? '' : p.state, named('GSTIN', p.gstin), named('PAN', p.pan), [p.phone, p.email].filter(Boolean).join(' · '));
}

let nextId = 1;
const el = (o) => ({ id: `cb${nextId++}`, fontSize: 9, align: 'left', pages: 'first', ...o });

// letterhead is the seller on the left, the document's name and numbers right.
function letterhead(right) {
  return [
    el({ type: 'field', key: 'brand.name', x: 12, y: 10, w: 112, h: 9, fontSize: 16, bold: true }),
    el({ type: 'text', text: '{fields.seller}', x: 12, y: 19, w: 112, h: 27, fontSize: 8.5 }),
    el({ type: 'field', key: 'title', x: 124, y: 10, w: 74, h: 9, fontSize: 16, bold: true, align: 'right' }),
    ...right.map((text, i) => el({ type: 'text', text, x: 124, y: 20 + i * 5, w: 74, h: 5, align: 'right' })),
    el({ type: 'text', text: '{fields.stamp}', x: 124, y: 38, w: 74, h: 7, fontSize: 13, bold: true, align: 'right' }),
    el({ type: 'line', x: 13, y: 47, w: 184, h: 0.4, thickness: 0.4 })
  ];
}

// taxSummary groups the lines by SAC and rate, as a tax invoice shows them.
function taxSummary(lines) {
  const by = new Map();
  lines.forEach(l => {
    const k = `${l.sac}|${l.gst_rate}`;
    const r = by.get(k) || { hsn_code: l.sac, gst_rate: l.gst_rate, taxable: 0, cgst: 0, sgst: 0, igst: 0, tax: 0 };
    r.taxable += l.amount; r.cgst += l.cgst; r.sgst += l.sgst; r.igst += l.igst; r.tax += l.cgst + l.sgst + l.igst;
    by.set(k, r);
  });
  return [...by.values()];
}

export function billPrint(b) {
  const taxed = b.cgst + b.sgst + b.igst > 0;
  const registered = !!b.seller.gstin;
  // One of each: the bill needs only the amount.
  const counted = b.lines.some(l => l.qty !== 1);
  // One SAC and rate is already on the line and in the totals.
  const summary = taxed ? taxSummary(b.lines) : [];
  const columns = [col('sr', '#', 5, 'center', 'text'), col('description', 'Description', 50, 'left', 'text'),
    ...(registered ? [col('sac', 'SAC', 11, 'left', 'text')] : []),
    ...(counted ? [col('qty', 'Qty', 8, 'right', 'qty'), col('rate', 'Rate', 14, 'right', money)] : []),
    ...(taxed ? [col('gst_rate', 'GST', 8, 'right', 'percent')] : []),
    col('amount', 'Amount (₹)', 16, 'right', money)];
  const total = (key, label, extra = {}) => ({ key: `totals.${key}`, label, format: money, ...extra });
  const totals = [
    ...(taxed ? [total('taxable', 'Taxable value')] : []),
    ...(taxed && !b.interstate ? [total('cgst', 'CGST'), total('sgst', 'SGST')] : []),
    ...(taxed && b.interstate ? [total('igst', 'IGST')] : []),
    total('total', 'Total (₹)', { strong: true }),
    ...(b.paid > 0 ? [total('paid', 'Received'), total('balance', 'Balance due', { strong: true })] : [])
  ];
  const s = b.seller;
  const bank = rows(named('Bank', s.bank_name), named('Account no.', s.bank_account), named('IFSC', s.bank_ifsc), named('UPI', s.upi));
  const layout = {
    version: 1, page: { size: 'A4', orientation: 'portrait', margin: 12, font: FONT },
    elements: [
      ...letterhead(['No: {number}', 'Date: {date|date}', 'Due: {fields.due_date|date}']),
      el({ type: 'text', text: 'BILL TO', x: 12, y: 50, w: 100, h: 5, fontSize: 7.5 }),
      el({ type: 'field', key: 'party.name', x: 12, y: 54, w: 112, h: 6, fontSize: 11, bold: true }),
      el({ type: 'text', text: '{fields.client}', x: 12, y: 60, w: 112, h: 21, fontSize: 8.5 }),
      el({ type: 'text', text: 'Place of supply: {fields.place_of_supply}', x: 124, y: 54, w: 74, h: 5, fontSize: 8.5, align: 'right' }),
      el({ type: 'text', text: 'Reverse charge: {fields.reverse_charge}', x: 124, y: 59, w: 74, h: 5, fontSize: 8.5, align: 'right' }),
      el({ type: 'table', x: 12, y: 83, w: 186, h: 118, columns, fontSize: 9, headerBg: '#f1f3f5', pages: 'all' }),
      ...(summary.length > 1 ? [el({ type: 'taxSummary', x: 12, y: 205, w: 108, h: 36, fontSize: 8, pages: 'last' })] : []),
      el({ type: 'totals', x: 126, y: 205, w: 72, h: 36, fontSize: 9.5, pages: 'last', rows: totals }),
      el({ type: 'text', text: '{amount_in_words}', x: 12, y: 243, w: 186, h: 6, bold: true, pages: 'last' }),
      el({ type: 'text', text: 'Note: {fields.notes}', x: 12, y: 249, w: 186, h: 9, fontSize: 8.5, pages: 'last' }),
      el({ type: 'text', text: '{fields.bank}', x: 12, y: 259, w: 108, h: 17, fontSize: 8.5, pages: 'last' }),
      el({ type: 'text', text: 'For {brand.name}', x: 126, y: 259, w: 72, h: 5, fontSize: 8.5, align: 'right', pages: 'last' }),
      el({ type: 'text', text: 'Authorised signatory', x: 126, y: 272, w: 72, h: 5, fontSize: 8.5, align: 'right', pages: 'last' }),
      el({ type: 'text', text: '{fields.terms}', x: 12, y: 278, w: 186, h: 8, fontSize: 7.5, pages: 'last' }),
      el({ type: 'pageNo', x: 12, y: 288, w: 186, h: 5, fontSize: 7, align: 'center', pages: 'all' })
    ]
  };
  const doc = {
    title: b.title, number: b.bill_no, date: b.bill_date, brand: { name: s.name }, party: { name: b.client.name },
    fields: {
      seller: partyLines(s), client: partyLines(b.client), due_date: b.due_date, place_of_supply: b.place_of_supply, reverse_charge: registered ? 'No' : '',
      notes: b.notes, bank, terms: s.terms, stamp: b.state === 'Cancelled' ? 'CANCELLED' : b.state === 'Paid' ? 'PAID' : ''
    },
    interstate: b.interstate, tax_summary: summary,
    totals: { taxable: b.taxable, cgst: b.cgst, sgst: b.sgst, igst: b.igst, total: b.total, paid: b.paid, balance: b.balance },
    amount_in_words: b.amount_in_words, lines: b.lines.map((l, i) => ({ ...l, sr: i + 1 }))
  };
  return { layout, doc };
}

// receiptPrint is one payment's receipt, half a sheet. The balance is what the
// bill owed once this payment was in, so a later one does not change it.
export function receiptPrint(b, p) {
  const upTo = b.payments.filter(x => x.id <= p.id && (x.status === 'received' || x.id === p.id)).reduce((n, x) => n + x.amount, 0);
  const text = (t, y, o = {}) => el({ type: 'text', text: t, x: 12, y, w: 186, h: 7, fontSize: 10, ...o });
  const layout = {
    version: 1, page: { size: 'A5', orientation: 'landscape', margin: 12, font: FONT },
    elements: [
      ...letterhead(['No: {number}', 'Date: {date|date}']),
      text('Received from: {party.name}', 54, { bold: true }),
      text('{amount_in_words}', 62),
      text('Paid by: {fields.mode}', 70),
      text('Reference: {fields.reference}', 78),
      text('Against: {fields.against}', 86),
      text('Balance due: {fields.balance|money}', 94),
      el({ type: 'text', text: '₹ {fields.amount|money}', x: 12, y: 108, w: 70, h: 12, fontSize: 18, bold: true, border: true }),
      el({ type: 'text', text: 'For {brand.name}', x: 126, y: 108, w: 72, h: 5, align: 'right' }),
      el({ type: 'text', text: 'Authorised signatory', x: 126, y: 125, w: 72, h: 5, align: 'right' })
    ]
  };
  const doc = {
    title: 'Receipt', number: p.receipt_no, date: p.paid_on, brand: { name: b.seller.name }, party: { name: b.client.name },
    fields: {
      seller: partyLines(b.seller), mode: p.mode, reference: p.reference, against: `${b.title} ${b.bill_no}`, amount: p.amount,
      balance: Math.max(0, Math.round((b.total - upTo) * 100) / 100), stamp: p.status === 'cancelled' ? 'CANCELLED' : ''
    },
    amount_in_words: p.amount_in_words, totals: {}, lines: []
  };
  return { layout, doc };
}
