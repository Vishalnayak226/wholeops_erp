// Checks how Guide reads a typed job (item 551.1): the right job, the right
// vendor, stores, lines and record for the ways people type it, and nothing
// guessed when two stores fit. Run: node --test public/guide-read.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readJob, readLines, findStore, readDoc } from './guide-read.js';

const known = {
  stores: [{ code: 'HO', name: 'Head Office' }, { code: 'BLR-HSR', name: 'BLR HSR' }, { code: 'BLR-JAY', name: 'BLR Jayanagar' }, { code: 'DC1', name: 'Central Warehouse' }],
  types: [{ name: 'Voucher', label: 'Coupon' }, { name: 'GRN', label: 'Goods Receipt' }],
};
const read = t => readJob(t, known);

test('a purchase order with its vendor, store, quantities and prices', () => {
  const j = read('order 10 x SKU-1 at 250 and 5 22KT-RING @ 1,200 from Acme Traders for HSR');
  assert.equal(j.job, 'po');
  assert.equal(j.vendorText, 'Acme Traders');
  assert.equal(j.store.code, 'BLR-HSR');
  assert.deepEqual(j.lines, [{ qty: 10, item: 'SKU-1', rate: 250 }, { qty: 5, item: '22KT-RING', rate: 1200 }]);
});

test('the same job in other words', () => {
  for (const t of ['please make a PO for 10 SKU-1 from Acme', 'buy 10 pcs of SKU-1 from Acme', 'i need 10 SKU-1 from Acme', 'Create purchase order 10 SKU-1 from Acme', 'po 10 SKU-1 to Acme']) {
    const j = read(t);
    assert.equal(j.job, 'po', t);
    assert.equal(j.vendorText, 'Acme', t);
    assert.deepEqual(j.lines, [{ qty: 10, item: 'SKU-1', rate: '' }], t);
  }
});

test('an item name with "and", "for" or a comma stays whole', () => {
  assert.deepEqual(read('order 3 Salt and Pepper from Acme').lines, [{ qty: 3, item: 'Salt and Pepper', rate: '' }]);
  assert.deepEqual(read('order 3 shirt for men from Acme').lines, [{ qty: 3, item: 'shirt for men', rate: '' }]);
  assert.deepEqual(readLines('SKU-9 x 4'), [{ qty: 4, item: 'SKU-9', rate: '' }]);
});

test('a transfer between stores', () => {
  const j = read('move 5 SKU-1, 2 SKU-2 from head office to jaynagar');
  assert.equal(j.job, 'transfer');
  assert.equal(j.from.code, 'HO');
  assert.equal(j.to.code, 'BLR-JAY'); // one letter short
  assert.equal(j.lines.length, 2);
  const s = read('send 5 SKU-1 to HSR');
  assert.equal(s.job, 'transfer');
  assert.equal(s.from, null);
  assert.equal(s.to.code, 'BLR-HSR');
  const unknown = read('transfer 5 SKU-1 to Mysore');
  assert.equal(unknown.to, null);
  assert.equal(unknown.toText, 'Mysore');
});

test('two stores that fit equally are left to the person', () => {
  assert.equal(findStore('BLR', known.stores), null);
  assert.equal(findStore('warehouse DC1', known.stores).code, 'DC1');
});

test('a new customer, supplier and item with their details', () => {
  assert.deepEqual(read('new customer Ravi Kumar 98450 12345 ravi@example.com').fields, { name: 'Ravi Kumar', phone: '9845012345', email: 'ravi@example.com' });
  const v = read('add supplier Acme Traders gst 29ABCDE1234F1Z5');
  assert.equal(v.doctype, 'Vendor');
  assert.deepEqual(v.fields, { gstin: '29ABCDE1234F1Z5', name: 'Acme Traders' });
  assert.deepEqual(read('add item Silver Ring mrp 1,500').fields, { price: 1500, name: 'Silver Ring' });
  assert.deepEqual(read('create a coupon'), { job: 'new', doctype: 'Voucher', fields: {} });
});

test('documents by number: open, receive, approve, print, stickers', () => {
  assert.deepEqual(read('open po 42'), { job: 'open', doctype: 'PurchaseOrder', ref: '42' });
  assert.deepEqual(read('PO 42'), { job: 'open', doctype: 'PurchaseOrder', ref: '42' });
  assert.deepEqual(read('receive PO 42'), { job: 'receive', doctype: 'PurchaseOrder', ref: '42' });
  assert.equal(read('receive PO/HO/26-27/00103').ref, 'PO/HO/26-27/00103');
  assert.deepEqual(read('approve po 42'), { job: 'approve', doctype: 'PurchaseOrder', ref: '42' });
  assert.equal(read('approvals').job, 'approve');
  assert.deepEqual(read('print stickers for GRN 7'), { job: 'stickers', doctype: 'GRN', ref: '7' });
  assert.deepEqual(read('print grn 7'), { job: 'print', doctype: 'GRN', ref: '7' });
  assert.equal(readDoc('GRN/HO/26-27/00007', known).doctype, 'GRN');
});

test('a question goes to Ask, a how-to to Help, a screen by name', () => {
  assert.equal(read('sales today').job, 'ask');
  assert.equal(read('how much stock of SKU-1 at HSR').job, 'ask');
  assert.equal(read('how do i return goods').job, 'help');
  assert.deepEqual(read('open stock on hand'), { job: 'screen', q: 'stock on hand', ask: 'open stock on hand' });
  assert.equal(read('find customer Ravi').name, 'Ravi');
  assert.equal(read('').job, '');
  assert.equal(read('help').job, '');
});

test('odd input never throws', () => {
  for (const t of ['((((', 'order', 'transfer', 'from to from to', '10', 'po from', '₹₹', 'x'.repeat(3000), 'move 5 to', 'new', 'order 10 from', '10 from Acme']) assert.ok(read(t), t);
});
