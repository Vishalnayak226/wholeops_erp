// 641.1, 641.2: the bill breakdown the till, the completed bill and Sales History share
// adds up - items at list price, less every discount, plus charges and round off, less
// what pays part of it, is exactly what is left to pay - and a saved bill reads the same.
// Run: node --test public/pos-bill-summary.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { billBreakdown, storedBillParts, billRows, billRailHTML, billListHTML, gstText } from './pos-bill-summary.js';

const esc = (s) => String(s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));

// A paid minn bill (ask 641): list 6,865, item discount 942.05, GST inside, round off 0.05.
const minnBill = {
  items: [{ sku: 'I01087', qty: 1, sale_price: 1709.1, reference_price: 1899 }, { sku: 'I01101', qty: 2, sale_price: 2106.92, reference_price: 2483 }],
  applied_offers: [],
  gst_breakdown: { cgst: 86.27, sgst: 86.24, igst: 0, interstate: false, total_tax: 172.51, taxable_amount: 5750.44, total_amount: 5922.94 },
  round_off: 0.06,
  redeem_points: 0,
  paid_by_kind: { Cash: 5923 },
};

test('a saved bill: items at list price, item discount, round off, GST inside', () => {
  const b = billBreakdown(storedBillParts(minnBill));
  assert.equal(b.qty, 3);
  assert.equal(b.gross, 6865);
  assert.equal(b.itemDisc, 942.06);
  assert.equal(b.bill, 5923);
  assert.equal(b.toPay, 5923);
  assert.deepEqual(b.gst.parts, [['CGST', 86.27], ['SGST', 86.24]]);
  assert.equal(b.gst.taxable, 5750.44);
  assert.deepEqual(billRows(b).map(r => r[0]), ['Items (3)', 'Item discount', 'Round off', 'To pay']);
});

test('every part: bill discount, offers, charges, points, gift card, advance add up', () => {
  const b = billBreakdown({
    lines: [{ qty: 2, price: 900, ref: 1000 }, { qty: 1, price: 500, ref: 500 }, { qty: 1, price: 50, ref: 50, charge: true }],
    offers: [{ offer_type: 'Manual', name: 'Bill discount', discount: 100 }, { offer_type: 'Percent', name: 'Festive', discount: 120.4 },
      { offer_type: 'Flat', name: 'Welcome', coupon_code: 'HELLO', discount: 50 }],
    gst: { cgst: 50, sgst: 50, taxable_amount: 1879.6 },
    paid: [{ key: 'points', label: 'Points (40)', amount: 40 }, { key: 'gift', label: 'Gift card GC1', amount: 200 }, { key: 'advance', label: 'Advance / credit', amount: 0 }],
  });
  assert.equal(b.gross, 2500); // 2 x 1000 + 500; the charge is not an item
  assert.equal(b.itemDisc, 200);
  assert.equal(b.billDisc, 100);
  assert.equal(b.offerDisc, 170.4);
  assert.equal(b.charges, 50);
  assert.equal(b.roundOff, 0.4); // 2079.6 to the rupee
  assert.equal(b.bill, 2080);
  assert.equal(b.toPay, 1840);
  assert.equal(b.saved, 510.4); // discounts and points, not the gift card
  assert.equal(r2sum(b), b.toPay);
  assert.deepEqual(billRows(b).map(r => r[0]), ['Items (3)', 'Item discount', 'Bill discount', 'Festive', 'Welcome (HELLO)', 'Charges',
    'Round off', 'Bill total', 'Points (40)', 'Gift card GC1', 'To pay']);
});

// The rows read top to bottom add up to the last one.
function r2sum(b) {
  const rows = billRows(b).filter(r => r[2] === '');
  return Math.round(rows.reduce((t, r) => t + Number(r[1]), 0) * 100) / 100;
}

test('what pays part of the bill never takes it below zero', () => {
  const b = billBreakdown({ lines: [{ qty: 1, price: 300, ref: 300 }], paid: [{ key: 'exchange', label: 'Exchange credit', amount: 500 }, { key: 'advance', label: 'Advance', amount: 50 }] });
  assert.equal(b.toPay, 0);
  assert.deepEqual(b.paid, [{ key: 'exchange', label: 'Exchange credit', amount: 300 }]);
});

test('a price above the list price is no negative discount', () => {
  const b = billBreakdown({ lines: [{ qty: 1, price: 1200, ref: 1000 }] });
  assert.equal(b.gross, 1200);
  assert.equal(b.itemDisc, 0);
});

test('the till panel: zero parts hidden, the GST row keeps the tax id and words', () => {
  const b = billBreakdown({ lines: [{ qty: 1, price: 999, ref: 999 }], gst: { igst: 107.04, interstate: true, place_of_supply: '29', taxable_amount: 891.96 }, roundOff: 0.01 });
  const { top, tail } = billRailHTML(b, esc, { taxId: 'pos-tax-row', stateName: c => (c === '29' ? 'Karnataka' : c) });
  assert.match(top, /Items \(1\)<\/span><b>999\.00<\/b>/);
  assert.match(tail, /id="pos-tax-row"[^>]*><span>GST incl\.<\/span><b>IGST 107\.04 · to Karnataka<\/b>/);
  assert.match(tail, /Round off<\/span><b>\+0\.01/);
  assert.doesNotMatch(top + tail, /[Dd]iscount|Offer|Charges|pos-share/);
  // The bar's tax cell never names a discount (Guide offerdemo, 387.1).
  assert.doesNotMatch(gstText(b.gst), /offer|discount|saved/i);
});

test('the till panel: points stay with the savings, a gift card is a paid row, the bar adds up', () => {
  const b = billBreakdown({ lines: [{ qty: 2, price: 450, ref: 500 }, { qty: 1, price: 50, ref: 50, charge: true }], roundOff: 0,
    paid: [{ key: 'points', label: 'Points (30)', amount: 30 }, { key: 'gift', label: 'Gift card **1', amount: 200 }] });
  const { top, tail } = billRailHTML(b, esc);
  assert.match(top, /1000\.00/);
  assert.match(tail, /Charges<\/span><b>\+50\.00/);
  assert.match(tail, /Gift card \*\*1<\/span><b>-200\.00/);
  assert.doesNotMatch(tail, /Points/);
  const w = [...tail.matchAll(/pos-share-(\w+)" x="[\d.]+" width="([\d.]+)"/g)].map(m => [m[1], Number(m[2])]);
  assert.deepEqual(w.map(x => x[0]), ['saved', 'paid', 'due']); // 130 + 200 + 720 = 1050
  assert.ok(Math.abs(w.reduce((t, x) => t + x[1], 0) - 100) < 0.05);
});

test('the list for the completed bill and Sales History', () => {
  const b = billBreakdown(storedBillParts({ ...minnBill, redeem_points: 30, paid_by_kind: { Cash: 5893, 'Loyalty Points': 30 } }));
  const html = billListHTML(b, esc, { totalLabel: 'Paid' });
  assert.match(html, /Bill total<\/span><span>5923\.00/);
  assert.match(html, /Points \(30\)<\/span><span>-30\.00/);
  assert.match(html, /pos-bill-total"><span>Paid<\/span><span>5893\.00/);
  assert.match(html, /GST incl\. · CGST 86\.27 · SGST 86\.24<\/span><span>Taxable 5750\.44/);
  assert.match(html, /Saved<\/span><span>972\.06/);
  assert.doesNotMatch(billListHTML(b, esc, { totalLabel: null }), /pos-bill-total/);
});

test("a saved service line that is not stock shows under Charges", () => {
  const b = billBreakdown(storedBillParts({ items: [{ qty: 1, sale_price: 100, reference_price: 100 }, { qty: 1, sale_price: 30, reference_price: 30, not_stocked: true }] }));
  assert.equal(b.gross, 100);
  assert.equal(b.charges, 30);
  assert.equal(b.bill, 130);
});
