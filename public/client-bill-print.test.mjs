// 626.2: what the operator's bill to a client and its receipt print, before
// and after the operator has a GSTIN.
// Run: node --test public/client-bill-print.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { billPrint, receiptPrint } from './client-bill-print.js';

const line = (o) => ({ description: 'ERP subscription - Dec 2026', sac: '', qty: 1, rate: 1000, gst_rate: 0, amount: 1000, cgst: 0, sgst: 0, igst: 0, ...o });
const bill = (o = {}) => ({
  bill_no: 'INV/26-27/0001', bill_date: '2026-12-21', due_date: '', title: 'Invoice', state: 'Unpaid', notes: '',
  client: { name: 'Minn', address: '1 Park Street\nKolkata, West Bengal', state: 'West Bengal', gstin: '' },
  seller: { name: 'Owner Software', address: '12 MG Road', state: 'Karnataka', gstin: '' },
  lines: [line()], place_of_supply: '', interstate: false, taxable: 1000, cgst: 0, sgst: 0, igst: 0, total: 1000,
  amount_in_words: 'Rupees One Thousand Only', paid: 0, balance: 1000, payments: [], ...o
});
const table = (p) => p.layout.elements.find(e => e.type === 'table').columns.map(c => c.key);
const totals = (p) => p.layout.elements.find(e => e.type === 'totals').rows.map(r => r.label);

test('no GSTIN: nothing about GST is printed', () => {
  const p = billPrint(bill());
  assert.equal(p.doc.title, 'Invoice');
  assert.deepEqual(table(p), ['sr', 'description', 'amount']);
  assert.deepEqual(totals(p), ['Total (₹)']);
  assert.equal(p.doc.fields.seller, '12 MG Road\nKarnataka');
  assert.equal(p.doc.fields.client, '1 Park Street\nKolkata, West Bengal', 'the state is not repeated');
  assert.equal(p.doc.fields.reverse_charge, '');
  assert.ok(!p.layout.elements.some(e => e.type === 'taxSummary'));
});

test('a quantity shows Qty and Rate', () => {
  assert.deepEqual(table(billPrint(bill({ lines: [line({ qty: 120, rate: 5 }), line()] }))), ['sr', 'description', 'qty', 'rate', 'amount']);
});

test('with a GSTIN: SAC, the rate and the split for the state', () => {
  const seller = { name: 'Owner Software', address: '12 MG Road', state: 'Karnataka', gstin: '29AAPFU0939F1ZR' };
  const same = billPrint(bill({ title: 'Tax Invoice', seller, lines: [line({ sac: '997331', gst_rate: 18, cgst: 90, sgst: 90 }), line({ sac: '997331', gst_rate: 18, cgst: 90, sgst: 90 })], cgst: 180, sgst: 180, total: 2360 }));
  assert.deepEqual(table(same), ['sr', 'description', 'sac', 'gst_rate', 'amount']);
  assert.deepEqual(totals(same), ['Taxable value', 'CGST', 'SGST', 'Total (₹)']);
  assert.deepEqual(same.doc.tax_summary, [{ hsn_code: '997331', gst_rate: 18, taxable: 2000, cgst: 180, sgst: 180, igst: 0, tax: 360 }]);
  assert.match(same.doc.fields.seller, /GSTIN: 29AAPFU0939F1ZR/);
  const other = billPrint(bill({ title: 'Tax Invoice', seller, interstate: true, lines: [line({ sac: '997331', gst_rate: 18, igst: 180 })], igst: 180, total: 1180 }));
  assert.deepEqual(totals(other), ['Taxable value', 'IGST', 'Total (₹)']);
});

test('money received, and what is stamped', () => {
  assert.deepEqual(totals(billPrint(bill({ paid: 400, balance: 600, state: 'Part paid' }))), ['Total (₹)', 'Received', 'Balance due']);
  assert.equal(billPrint(bill({ paid: 1000, balance: 0, state: 'Paid' })).doc.fields.stamp, 'PAID');
  assert.equal(billPrint(bill({ state: 'Cancelled', balance: 0 })).doc.fields.stamp, 'CANCELLED');
});

test('a receipt keeps the balance of its own day', () => {
  const pay = (id, amount, status = 'received') => ({ id, receipt_no: `RCT/26-27/000${id}`, paid_on: '2026-12-21', amount, amount_in_words: '', mode: 'UPI', reference: '', status });
  const b = bill({ payments: [pay(1, 100, 'cancelled'), pay(2, 400), pay(3, 600)], paid: 1000, balance: 0, state: 'Paid' });
  assert.equal(receiptPrint(b, b.payments[1]).doc.fields.balance, 600);
  assert.equal(receiptPrint(b, b.payments[2]).doc.fields.balance, 0);
  assert.equal(receiptPrint(b, b.payments[0]).doc.fields.stamp, 'CANCELLED');
  assert.equal(receiptPrint(b, b.payments[1]).doc.fields.against, 'Invoice INV/26-27/0001');
});
