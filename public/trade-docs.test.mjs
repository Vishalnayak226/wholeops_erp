// 586.1: a till bill on roll paper flows to what it prints. minn's 1-item bill
// on 4x6 labels ran 183 mm - every block kept a box sized for its longest
// case - so the printer cut it at 152.4 mm and the GSTIN, words and thank-you
// came out on a second label. These check flowRoll, the placing rule: a block
// is as tall as what it holds, a blank one gives up its room and the gap above
// it, the designed gap between blocks stays, side-by-side blocks move
// together, and on a label roll nothing straddles a label's edge - a block
// moves to the next label, the items table breaks between rows.
// Run: node --test public/trade-docs.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';

// The module hangs its print entry point on window when it loads.
globalThis.window ??= {};
const { withBillQR, flowRoll, rollLabelMM, printContext, rollBillLayout, elementHTML, cellHTML, billLines, addressLine, smartTable, fitLayoutToPaper, defaultLayout, defaultPrintChoice, PAGE_SIZES } = await import('./trade-docs.js');

const box = (key, y, h, natural = h, extra = {}) => ({ key, y, h, natural, ...extra });
const at = (plan, key) => plan.get(key);

test('a block prints as tall as its content and the designed gap stays', () => {
  const plan = flowRoll([box('title', 10, 15, 4.5), box('bill', 25.5, 4, 4)]);
  assert.deepEqual(at(plan, 'title'), { y: 10, h: 4.5 });
  assert.deepEqual(at(plan, 'bill'), { y: 15, h: 4 }); // 0.5 mm designed gap kept
});

test('a blank block takes no room, nor the gap above it', () => {
  const plan = flowRoll([box('customer', 34.5, 4), box('buyer_gstin', 38.5, 4, 0, { blank: true }), box('rule', 43, 0.3)]);
  assert.equal(at(plan, 'buyer_gstin'), undefined);
  assert.deepEqual(at(plan, 'rule'), { y: 39, h: 0.3 }); // 38.5 + the 0.5 mm the design leaves above the rule
});

test('blocks side by side in the design move together', () => {
  const plan = flowRoll([box('store', 10, 15, 5), box('bill', 30.5, 4, 4), box('date', 30.5, 4, 4)]);
  assert.equal(at(plan, 'bill').y, at(plan, 'date').y);
  assert.equal(at(plan, 'bill').y, 20.5);
});

test('the items table takes the height of its rows', () => {
  const rows = { headMM: 5, rowsMM: [10, 10] };
  const plan = flowRoll([box('table', 40, 30, 27, { rows }), box('totals', 75, 35, 20)]);
  assert.deepEqual(at(plan, 'table').pieces, [{ y: 40, h: 27, from: 0, to: 2 }]);
  assert.equal(at(plan, 'totals').y, 40 + 27 + 5); // the 5 mm designed between them
});

test('on a label roll a block that would straddle the edge starts on the next label', () => {
  const plan = flowRoll([box('top', 3, 140, 140), box('gstin', 144, 5, 5), box('words', 150, 6, 6)], { labelMM: 152.4, margin: 3 });
  assert.equal(at(plan, 'gstin').y, 144); // ends at 149, clear of 152.4 - 1
  assert.ok(Math.abs(at(plan, 'words').y - 155.4) < 1e-9); // 150..156 would cross: 152.4 + 3
});

test('on a continuous roll nothing moves for an edge', () => {
  const plan = flowRoll([box('top', 3, 140, 140), box('words', 150, 6, 6)]);
  assert.equal(at(plan, 'words').y, 150);
});

test('the items table breaks between rows at a label edge, headings repeated', () => {
  const rows = { headMM: 5, rowsMM: Array(14).fill(12) };
  const natural = 5 + 14 * 12 + 2;
  const plan = flowRoll([box('table', 40, 30, natural, { rows })], { labelMM: 152.4, margin: 3 });
  const pieces = at(plan, 'table').pieces;
  assert.ok(pieces.length >= 2);
  pieces.forEach(pc => {
    const label = Math.floor(pc.y / 152.4);
    assert.ok(pc.y + pc.h <= (label + 1) * 152.4 - 1 + 1e-9, `piece at ${pc.y} runs over its label`);
    assert.ok(pc.h >= 5 + 2, 'each piece carries its headings');
  });
  assert.equal(pieces[0].from, 0);
  assert.equal(pieces[pieces.length - 1].to, 14);
  for (let i = 1; i < pieces.length; i++) assert.equal(pieces[i].from, pieces[i - 1].to);
  assert.ok(Math.abs(pieces[1].y - (152.4 + 3)) < 1e-9);
});

test('a row taller than a whole label still prints, and the flow ends', () => {
  const rows = { headMM: 5, rowsMM: [200] };
  const plan = flowRoll([box('table', 140, 10, 207, { rows })], { labelMM: 152.4, margin: 3 });
  const pieces = at(plan, 'table').pieces;
  assert.equal(pieces.length, 1);
  assert.deepEqual([pieces[0].from, pieces[0].to], [0, 1]);
  assert.ok(Math.abs(pieces[0].y - 155.4) < 1e-9); // moved to a fresh label first
});

test('only a label roll is cut into labels', () => {
  assert.equal(rollLabelMM({ size: '4 inch roll (4x6 label)' }), 152.4);
  assert.equal(rollLabelMM({ size: '80 mm roll (3 inch)' }), 0);
  assert.equal(rollLabelMM({ size: 'A4' }), 0);
});

// 620.1 (owner, minn's bill): company name, the store's address on one row,
// customer and mobile a row each, tax once (the HSN table), one Item discount
// and one Bill discount row.
const bill = (over = {}) => ({ transaction: 'POSTaxInvoice', store: { name: 'BLR HSR', legal_name: 'Minn' },
  party: { name: 'divya', phone: '9444731456' }, fields: { tenders: 'UPI 527.00', cashier: 'admin' }, totals: {}, ...over });

test("the store's address is 'address, city, State - PIN', and blank until the store has one", () => {
  const nb = '\u00a0-\u00a0'; // the PIN stays with its State when the row wraps
  assert.equal(addressLine({ address: '27th Main', city: 'Bengaluru', state: 'Karnataka (29)', pincode: '560102' }), `27th Main, Bengaluru, Karnataka${nb}560102`);
  assert.equal(addressLine({ address: '27th Main, Bengaluru 560102', city: 'Bengaluru', state: 'Karnataka (29)', pincode: '560102' }), '27th Main, Bengaluru 560102, Karnataka');
  assert.equal(addressLine({ name: 'BLR HSR', legal_name: 'Minn', state: 'Karnataka (29)' }), '');
  const row = rollBillLayout('POSTaxInvoice').elements.find(e => e.text === '{store.address_line}');
  assert.equal(row.keep, true); // its space stays on the bill
});

test('the mobile prints its last four digits, and no row without a real number', () => {
  const row = (phone) => elementHTML({ type: 'text', text: 'Mobile: {party.mobile_masked}' }, printContext(bill({ party: { name: 'divya', phone } })));
  assert.equal(row('9444731456'), 'Mobile: ******1456');
  assert.equal(row('+91 94447 31456'), 'Mobile: ********1456');
  assert.equal(row(''), '');
  assert.equal(row('12345'), '');
});

test('the discount types fold into Item discount and Bill discount', () => {
  const f = (fields, over) => { const c = printContext(bill({ fields, ...over })).fields; return [c.discount_item, c.discount_bill]; };
  assert.deepEqual(f({ discount_manual_item: 5, discount_offer_item: 10.1, discount_manual_bill: 58.5, discount_offer_bill: 2, discount_coupon: 1, discount_voucher: 0.4 }), [15.1, 61.9]);
  assert.deepEqual(f({ discount_offers: 40 }), [undefined, 40]); // a bill made before the types
  assert.deepEqual(f({}, { totals: { discount: 58.5 } }), [undefined, undefined]); // the till's offer share is not an item discount
  assert.deepEqual(f({}, { transaction: 'SalesInvoice', lines: [{ qty: 1, gst_rate: 18, discount: 12, amount: 106 }] }), [12, undefined]);
});

test('every roll prints the tax once, by HSN with the rate of each tax', () => {
  for (const paper of ['', '58 mm roll (2 inch)', '4 inch roll (4x6 label)']) {
    for (const txn of ['POSTaxInvoice', 'SalesInvoice', 'OMSBill']) {
      const els = rollBillLayout(txn, paper).elements;
      const rows = els.find(e => e.type === 'totals').rows.map(r => r.key);
      assert.ok(!rows.some(k => /taxable|cgst|sgst|igst/.test(k)), `${txn} ${paper}`);
      assert.equal(els.filter(e => e.type === 'taxSummary').length, 1);
      assert.ok(!els.some(e => /legal_name/.test(JSON.stringify(e))));
    }
  }
  const tax = rollBillLayout('POSTaxInvoice').elements.find(e => e.type === 'taxSummary');
  const one = { hsn_code: '7117', gst_rate: 3, taxable: 1196.12, cgst: 17.94, sgst: 17.94, igst: 0, tax: 35.88 };
  const html = elementHTML(tax, { tax_summary: [one] });
  assert.match(html, /CGST @\u00a01\.5%.*SGST @\u00a01\.5%/);
  assert.match(html, /<td>7117<\/td><td>1,196\.12<\/td><td>17\.94<\/td><td>17\.94<\/td><td>35\.88<\/td>/);
  const two = elementHTML(tax, { tax_summary: [one, { hsn_code: '4202', gst_rate: 18, taxable: 100, cgst: 9, sgst: 9, igst: 0, tax: 18 }] });
  assert.match(two, /1\.5% 17\.94.*9% 9\.00.*<td>Total<\/td><td>1,296\.12<\/td>/);
  // Narrow paper and long figures: Total Tax goes, then the type shrinks.
  const narrow = rollBillLayout('POSTaxInvoice', '58 mm roll (2 inch)').elements.find(e => e.type === 'taxSummary');
  const big = [{ hsn_code: '7117', gst_rate: 3, taxable: 1078747.86, cgst: 16181.22, sgst: 16181.22, tax: 32362.44 }, { hsn_code: '4202', gst_rate: 18, taxable: 1016.1, cgst: 91.45, sgst: 91.45, tax: 182.9 }];
  assert.doesNotMatch(elementHTML(narrow, { tax_summary: big }), /Total Tax/);
  assert.match(elementHTML(narrow, { tax_summary: [one] }), /Total Tax/);
  assert.match(elementHTML({ ...narrow, w: 30 }, { tax_summary: big }), /font-size:0\.\d+em/);
  assert.match(elementHTML(tax, { interstate: true, tax_summary: [{ ...one, igst: 35.88 }] }), /IGST @\u00a03%/);
});

test('the bill says its prices include GST only when it has GST', () => {
  const note = (tax_summary) => printContext(bill({ tax_summary })).fields.gst_note;
  assert.equal(note([{ hsn_code: '7117', taxable: 100, tax: 3 }]), '(Prices inclusive of GST)');
  assert.equal(note([{ hsn_code: '7117', taxable: 100, tax: 0 }]), undefined);
  assert.equal(note([]), undefined);
});

// 620.2: the shop owner's own example bill, to the paisa.
test("minn's example adds up: MRP 1,369.00, discount 136.90, net 1,232.10, round off -0.10, total 1,232.00", () => {
  const lines = [{ qty: 1, mrp: 580, rate: 580, discount: 58, disc_amount: 58, amount: 522 }, { qty: 1, mrp: 789, rate: 789, discount: 78.9, disc_amount: 78.9, amount: 710.1 }];
  assert.deepEqual(billLines(lines).map(l => [l.list_rate, l.disc_pct, l.disc_amount, l.amount]), [[580, 10, 58, 522], [789, 10, 78.9, 710.1]]);
  const totals = rollBillLayout('POSTaxInvoice').elements.find(e => e.type === 'totals');
  const print = (over) => elementHTML(totals, printContext(bill({ lines, fields: { discount_offer_item: 136.9 }, totals: { round_off: -0.1, grand_total: 1232 }, ...over })))
    .replace(/<\/td><td[^>]*>/g, ' ').replace(/<\/tr>/g, '|').replace(/<[^>]+>/g, '');
  assert.equal(print(), 'Total MRP ₹1,369.00|Item Discount ₹136.90|Net Amount ₹1,232.10|Round Off -₹0.10|GRAND TOTAL ₹1,232.00|');
  assert.match(print({ fields: { discount_offer_item: 100, discount_manual_bill: 36.9 } }), /Item Discount ₹100\.00\|Bill Discount ₹36\.90\|Total Discount ₹136\.90/);
  assert.match(print({ lines: lines.map(l => ({ ...l, mrp: 999 })) }), /^Total ₹1,369\.00/); // sold below MRP: not called MRP
  assert.equal(print({ fields: {}, lines: [{ qty: 1, mrp: 585, amount: 585 }], totals: { round_off: 0, grand_total: 585 } }), 'GRAND TOTAL ₹585.00|');
});

test('the items table fits its columns to the bill', () => {
  const line = (disc, over) => billLines([{ sr: 1, item_name: 'Kundan Ring', barcode: '20002091', hsn_code: '7117', design: 'D00208', qty: 1, mrp: 580, disc_amount: disc, amount: 580 - disc, ...over }]);
  const cols = (paper, lines) => smartTable(rollBillLayout('POSTaxInvoice', paper), lines).elements.find(e => e.type === 'table');
  const keys = (t) => t.columns.map(c => c.key).join();
  const four = '4 inch roll (4x6 label)', wide = cols(four, line(58));
  assert.equal(keys(wide), 'sr,item_name,qty,list_rate,disc_pct,disc_amount,amount');
  assert.equal(keys(cols(four, line(0))), 'sr,item_name,qty,list_rate,amount'); // no discount, no discount columns
  assert.equal(keys(cols('58 mm roll (2 inch)', line(58))), 'sr,item_name,qty,list_rate,amount');
  assert.deepEqual(cols('58 mm roll (2 inch)', line(58)).columns.find(c => c.key === 'list_rate').under, ['disc_amount']);
  for (const t of [wide, cols('', line(58)), cols('', line(1234.5, { amount: 98765.5, mrp: 100000 }))]) {
    assert.ok(Math.abs(t.columns.reduce((n, c) => n + c.width, 0) - (t.w - 2)) < 0.01, 'the columns fill the table');
    assert.ok(t.columns.find(c => c.flex).width >= 17, 'the name keeps its room');
  }
  // A figure column is as wide as its longest figure; a hand-set width stays.
  const w = (t, k) => t.columns.find(c => c.key === k).width;
  assert.ok(w(cols(four, line(0, { amount: 1234567.89 })), 'amount') > w(cols(four, line(0)), 'amount'));
  const byHand = rollBillLayout('POSTaxInvoice', four);
  Object.assign(byHand.elements.find(e => e.type === 'table').columns.find(c => c.key === 'qty'), { width: 15, fixed: true });
  assert.equal(w(smartTable(byHand, line(0)).elements.find(e => e.type === 'table'), 'qty'), 15);
});

const labels = { labelMM: 152.4, margin: 3, footY: 72, strip: 5 };
const stock = (n, mm = 8) => ({ headMM: 5, rowsMM: Array(n).fill(mm) });
const onLabel = (n, foot = 50) => { const rows = stock(n); return flowRoll([box('head', 3, 40), box('table', 43, 29, 7 + n * 8, { rows }), box('totals', 72, 20, foot), box('blank', 92, 10, 0, { blank: true }), box('thanks', 102, 10)], labels); };

test('a short bill is one label: totals at its foot, the spare space above them', () => {
  const plan = onLabel(2);
  assert.equal(at(plan, 'table').y, 43);
  assert.equal(Math.round((at(plan, 'thanks').y + 10) * 10) / 10, 149.4); // the label's bottom margin
  assert.equal(at(plan, 'totals').y, 149.4 - 60); // the blank part keeps no room
});

test('a longer bill goes to a second label, and the totals take an item with them', () => {
  const plan = onLabel(6), t = at(plan, 'table');
  assert.deepEqual(t.pieces.map(p => [p.from, p.to]), [[0, 5], [5, 6]]);
  assert.equal(t.pieces[1].y, 152.4 + 3 + 5); // under the bill and page number
  assert.equal(Math.round((at(plan, 'thanks').y + 10) * 10) / 10, 301.8);
  assert.ok(at(plan, 'totals').y >= t.pieces[1].y + t.pieces[1].h);
});

test('every item prints once however many there are, clear of the page number', () => {
  for (let n = 1; n <= 60; n++) {
    const plan = onLabel(n), t = at(plan, 'table');
    assert.deepEqual(t.pieces.flatMap(p => Array.from({ length: p.to - p.from }, (_, i) => p.from + i)), Array.from({ length: n }, (_, i) => i), `${n} items`);
    t.pieces.forEach(p => assert.ok((p.y % 152.4) + p.h <= 152.4 - 3 + 0.01, `${n} items`));
    assert.equal(Math.floor(at(plan, 'totals').y / 152.4), Math.floor((at(plan, 'thanks').y + 10) / 152.4));
  }
});

test('barcode, HSN and design share one line; a blank one drops out', () => {
  const col = rollBillLayout('POSTaxInvoice').elements.find(e => e.type === 'table').columns.find(c => c.key === 'item_name');
  const under = (line) => (/<div class="tdp-sub">(.*?)<\/div>/.exec(cellHTML(col, { item_name: 'Kundan Ring', ...line }, {})) || [])[1];
  assert.equal(under({ barcode: '20002091', hsn_code: '7117', design: 'D00208' }), '20002091  HSN 7117  D00208');
  assert.equal(under({ barcode: '20002091' }), '20002091');
  assert.equal(under({ hsn_code: '7117' }), 'HSN 7117');
  assert.equal(under({}), undefined);
});

// 628.6: a print profile on A5 with no A5 template started on A4. The built-in
// layout is now fitted to the sheet: everything inside it, in proportion.
test('the built-in layout fits an A5 sheet and stays inside it', () => {
  const a4 = defaultLayout('SalesInvoice', { fields: {} });
  const a5 = fitLayoutToPaper(a4, 'A5');
  const [w, h] = PAGE_SIZES.A5;
  assert.equal(a5.page.size, 'A5');
  for (const e of a5.elements) {
    assert.ok(e.x + e.w <= w + 0.01 && e.y + (e.h || 0) <= h + 0.01, `${e.type} at ${e.x},${e.y} runs off A5`);
  }
  const t4 = a4.elements.find(e => e.type === 'table'), t5 = a5.elements.find(e => e.type === 'table');
  assert.ok(Math.abs(t5.w / t4.w - 148 / 210) < 0.01 && t5.fontSize < t4.fontSize);
});

test('a profile on A5 with no A5 template starts on the standard layout on A5', () => {
  const data = { document: { fields: { print_profile: { paper: 'A5' } } }, templates: [{ id: 't1', name: 'Mine', recommended: true, layout: '' }] };
  assert.deepEqual(defaultPrintChoice(data, 'PurchaseOrder'), { templateId: '', paper: 'A5' });
  const none = { document: { fields: {} }, templates: data.templates };
  assert.equal(defaultPrintChoice(none, 'PurchaseOrder').templateId, 't1');
});

// 620.3: the QR to the bill's digital copy.
test('a roll bill ends with its QR only when the server gave it a link', () => {
  for (const paper of ['', '58 mm roll (2 inch)', '4 inch roll (4x6 label)']) {
    const plain = rollBillLayout('POSTaxInvoice', paper);
    assert.equal(withBillQR(plain, { fields: {} }), plain);
    const [pw] = PAGE_SIZES[plain.page.size];
    const out = withBillQR(plain, { fields: { bill_link: 'https://erp.example.com/p/bill.html?t=x' } });
    const qr = out.elements.find(e => e.type === 'qr'), text = out.elements.at(-1);
    assert.equal(out.elements.length, plain.elements.length + 2);
    assert.ok(plain.elements.every(e => e.y + e.h <= qr.y), paper);
    assert.equal(qr.w, qr.h);
    assert.ok(Math.abs(qr.x + qr.w / 2 - pw / 2) < 0.01 && qr.x >= 3 && text.x >= 3, paper);
    assert.ok(text.y >= qr.y + qr.h);
  }
});
