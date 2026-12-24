// Checks how Guide reads a typed job (items 551.1, 555.1-555.3): the right
// job, vendor, stores, lines, record, field, dates and steps for the ways
// people type it, nothing guessed when two stores fit, and a screen or button
// found by words that mean the same (guide-know.js). Run: node --test public/guide-read.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readJob, readLines, findStore, readDoc, readSteps, readPeriod, readDate, readFields, findField, fieldValue, isAction, readAll, pickAll } from './guide-read.js';
import { knowledge } from './guide-know.js';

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

test('"all" is what the store has, not an item by that name (579.1)', () => {
  for (const t of ['transfer all from HO to HSR', 'move everything from HO to HSR', 'send all stock from HO to HSR', 'transfer all the items from HO to HSR', 'shift the whole stock from HO to HSR',
    'move full stock to HSR from HO', 'transfer all available stock from HO to HSR', 'transfer stock all from HO to HSR', 'move all the stock in HO to HSR']) {
    const j = read(t);
    assert.deepEqual([j.job, j.all, j.of, j.from?.code, j.to?.code, j.lines.length], ['transfer', true, '', 'HO', 'BLR-HSR', 0], t);
  }
  for (const t of ['move all earrings from HO to HSR', 'move all of the earrings to HSR from HO', 'move earrings all from HO to HSR', 'move all earrings in HO to HSR']) assert.deepEqual([read(t).of, read(t).from?.code], ['earrings', 'HO'], t);
  assert.equal(read('transfer all SKU-1 from HO to HSR').of, 'SKU-1');
  // Not "all": a number of something, and names that only begin like it.
  for (const t of ['move 5 All Season Jacket from HO to HSR', 'move 5 SKU-1 from HO to HSR', 'move full sleeve shirt from HO to HSR', 'move Allen key from HO to HSR', 'move all-weather mat from HO to HSR']) assert.equal(read(t).all, undefined, t);
  assert.equal(readAll(''), null);
});

test('"all earrings" picks by whole words (579.1)', () => {
  const rows = [{ sku: 'I00008', name: 'CZ Earring gold balli/stud' }, { sku: 'I00009', name: 'Silver Ring' }, { sku: 'I00010', name: 'Glass bangle' }, { sku: 'SKU-1' }, { sku: 'SKU-10', name: 'SKU-1 refill' }];
  const got = of => pickAll(rows, of).map(r => r.sku);
  assert.equal(got('').length, 5);
  assert.deepEqual(got('earrings'), ['I00008']);
  assert.deepEqual(got('rings'), ['I00009']); // never the earrings
  assert.deepEqual(got('gold earring'), ['I00008']);
  assert.deepEqual(got('bangles'), ['I00010']);
  assert.deepEqual(got('sku-1'), ['SKU-1']); // its own code before names holding it
  assert.deepEqual(got('kurti'), []);
  assert.deepEqual(got('(('), []);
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
  assert.deepEqual(read('create a coupon'), { job: 'new', doctype: 'Voucher', fields: {}, text: '' });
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

test('an action on a document or a record', () => {
  assert.deepEqual(read('cancel po 42'), { job: 'act', verb: 'cancel', doctype: 'PurchaseOrder', ref: '42' });
  assert.deepEqual(read('send PO 42 to vendor'), { job: 'act', verb: 'send', doctype: 'PurchaseOrder', ref: '42' });
  assert.deepEqual(read('short close po 42'), { job: 'act', verb: 'short close', doctype: 'PurchaseOrder', ref: '42' });
  assert.deepEqual(read('short-close PO 42'), { job: 'act', verb: 'short-close', doctype: 'PurchaseOrder', ref: '42' });
  assert.deepEqual(read('generate e-way bill for sales invoice 12'), { job: 'act', verb: 'generate e-way bill', doctype: 'SalesInvoice', ref: '12' });
  assert.deepEqual(read('delete customer Ravi Kumar'), { job: 'act', verb: 'delete', doctype: 'Customer', name: 'Ravi Kumar' });
  assert.deepEqual(read('status of po 42'), { job: 'open', doctype: 'PurchaseOrder', ref: '42' });
  assert.equal(read('send 5 SKU-1 to HSR').job, 'transfer');
});

test('a change to one field, and to a setting', () => {
  assert.deepEqual(read('change phone of customer Ravi Kumar to 98450 12345'), { job: 'change', doctype: 'Customer', target: 'Ravi Kumar', field: 'phone', value: '98450 12345' });
  assert.deepEqual(read('deactivate item SKU-1'), { job: 'change', doctype: 'Item', target: 'SKU-1', field: 'status', value: 'Inactive' });
  assert.deepEqual(read('rename customer Ravi to Ravi Kumar'), { job: 'change', doctype: 'Customer', target: 'Ravi', field: 'name', value: 'Ravi Kumar' });
  const p = read('change price of SKU-1 to 500');
  assert.deepEqual([p.job, p.doctype, p.target, p.field, p.value], ['change', '', 'SKU-1', 'price', '500']);
  assert.deepEqual(read('turn on short codes'), { job: 'setting', q: 'short codes', value: 'true' });
  assert.deepEqual(read('switch whatsapp receipts off'), { job: 'setting', q: 'whatsapp receipts', value: 'false' });
  assert.deepEqual(read('set account lockout duration to 30'), { job: 'setting', q: 'account lockout duration', value: '30' });
});

test('a report by name, and what a screen can do', () => {
  assert.deepEqual(read('stock ledger report last month for HSR'), { job: 'report', q: 'stock ledger last month for HSR', out: '' });
  assert.equal(read('export gst report for november').out, 'export');
  assert.deepEqual(read('what can I do on the payroll screen'), { job: 'about', q: 'payroll' });
});

test('several jobs in one sentence', () => {
  assert.deepEqual(readSteps('receive PO 42 and print stickers then move 5 SKU-1 from HO to HSR; approve it'), ['receive PO 42', 'print stickers', 'move 5 SKU-1 from HO to HSR', 'approve it']);
  assert.deepEqual(readSteps('order 10 SKU-1 and 5 SKU-2 from Acme'), ['order 10 SKU-1 and 5 SKU-2 from Acme']);
  assert.deepEqual(readSteps('new customer Cut and Print Works'), ['new customer Cut and Print Works']);
});

test('dates: one day, a range, a month, the April year', () => {
  const at = (q, today = '2026-12-16') => { const p = readPeriod(q, today); return p && [p.from, p.to, p.rest]; };
  assert.equal(readDate('5/12', '2026-12-16'), '2026-12-05');
  assert.equal(readDate('1st Dec 2025', '2026-12-16'), '2025-12-01');
  assert.equal(readDate('31/2/2026', '2026-12-16'), '');
  assert.deepEqual(at('stock ledger last month'), ['2026-11-01', '2026-11-30', 'stock ledger']);
  assert.deepEqual(at('sales 1 dec to 10 dec'), ['2026-12-01', '2026-12-10', 'sales']);
  assert.deepEqual(at('sales this year', '2027-02-03'), ['2026-04-01', '2027-02-03', 'sales']);
  assert.deepEqual(at('gst for november', '2027-02-03'), ['2026-11-01', '2026-11-30', 'gst']);
  assert.equal(at('margin report'), null); // "mar" is not March
  assert.equal(at('may sell'), null);
});

test('the fields of any record type by their labels', () => {
  const fields = [{ name: 'employee_name', label: 'Name', type: 'Data' }, { name: 'department', label: 'Department', type: 'Link' }, { name: 'salary', label: 'Salary', type: 'Float' },
    { name: 'joining_date', label: 'Joining Date', type: 'Date' }, { name: 'status', label: 'Status', type: 'Select', options: ['Active', 'Inactive'] }];
  const r = readFields('Asha Rao department Sales, salary 25,000 joining date 1 dec 2026 status inact', fields, '2026-12-16');
  assert.deepEqual(r.values, { department: 'Sales', salary: 25000, joining_date: '2026-12-01', status: 'Inactive' });
  assert.equal(r.rest, 'Asha Rao');
  assert.equal(findField('joining', fields).name, 'joining_date');
  assert.equal(findField('shoe size', fields), null);
  assert.equal(fieldValue(fields[4], 'sleeping'), undefined);
  assert.equal(fieldValue(fields[2], 'lots'), undefined);
});

test('what is meant, among everything the ERP has', () => {
  const k = knowledge([{ kind: 'Button', label: 'Run payroll', context: 'Payroll' }, { kind: 'Screen', label: 'Payroll', context: 'HR' }, { kind: 'Screen', label: 'E-Way Bills', context: 'Accounting' },
    { kind: 'Screen', label: 'Vendor Invoice', context: 'Financial Accounting' }, { kind: 'Report', label: 'Stock Ledger', context: 'Inventory' }, { kind: 'Setting', label: 'Account lockout duration', context: 'Security' }]);
  const top = q => k.search(q)[0]?.entry.label;
  assert.equal(top('run payroll'), 'Run payroll');
  assert.equal(top('salary'), 'Payroll');
  assert.equal(top('supplier bills'), 'Vendor Invoice');
  assert.equal(top('eway bill'), 'E-Way Bills');
  assert.equal(top('stock ledgr'), 'Stock Ledger'); // one letter short
  assert.equal(top('paint the fridge door'), undefined);
  assert.ok(isAction('run payroll') && isAction('please close the session') && !isAction('sales today'));
});

test('a field with no value yet', () => {
  assert.deepEqual(readJob('change phone of customer Ravi Kumar'), { job: 'change', doctype: 'Customer', target: 'Ravi Kumar', field: 'phone', value: '' });
  assert.notEqual(readJob('edit po 42').job, 'change');
});

test('many records from a file', () => {
  assert.deepEqual(readJob('import items from excel'), { job: 'import', doctype: 'Item' });
  assert.equal(readJob('upload vendors').doctype, 'Vendor');
  assert.notEqual(readJob('upload the photo').job, 'import');
});

test('a place or a name after customers is a search, a month is a question', () => {
  assert.equal(readJob('customers in Mumbai').job, 'screen');
  assert.equal(readJob('vendors named Asha').job, 'screen');
  assert.equal(readJob('customers in March').job, 'ask');
  assert.equal(readJob('customers this month').job, 'ask');
});

// 581.2: sentences people type, each read as the job it means.
test('a transfer said in any order, with or without items', () => {
  const two = { stores: [{ code: 'GTS', name: 'Guide Test Store' }, { code: 'GTS2', name: 'Guide Test Store 2' }, { code: 'HO', name: 'HO' }] };
  const m = t => readJob(t, two);
  assert.equal(m('transfer all from HO to Guide Test Store').to.code, 'GTS'); // not "Guide Test Store 2"
  assert.equal(m('transfer all from HO to Guide Test Store 2').to.code, 'GTS2');
  const first = m('HO to Guide Test Store transfer all');
  assert.equal(first.job, 'transfer'); assert.equal(first.from.code, 'HO'); assert.equal(first.all, true);
  assert.deepEqual(m('send 2 pcs each of SKU-1, SKU-2 from HO to Guide Test Store').lines.map(l => [l.qty, l.item]), [[2, 'SKU-1'], [2, 'SKU-2']]);
  assert.equal(m('send half stock from HO to Guide Test Store').share, 0.5);
  const bare = m('transfer to Guide Test Store from HO');
  assert.deepEqual([bare.from.code, bare.to.code, bare.lines.length], ['HO', 'GTS', 0]);
});

test('balances, payments and one detail of a record', () => {
  assert.deepEqual(read('how much do I owe Acme'), { job: 'party', side: 'vendor', name: 'Acme' });
  assert.deepEqual(read('pay 5000 to Acme'), { job: 'party', side: 'vendor', name: 'Acme', pay: 5000 });
  assert.deepEqual(read('received 5000 from Ravi'), { job: 'party', side: 'customer', name: 'Ravi', pay: 5000 });
  assert.equal(read('Acme balance').job, 'party');
  assert.notEqual(read('opening balance').job, 'party');
  assert.deepEqual(read('price of SKU-1'), { job: 'tell', field: 'price', target: 'SKU-1' });
  assert.equal(read('unpaid bills').job, 'whose');
});

test('receiving, bills, greetings and words that name a screen', () => {
  assert.deepEqual(read('receive transfers'), { job: 'receive', doctype: 'TransferOrder', ref: '' });
  assert.equal(read('receive TO/HO/26-27/00007').doctype, ''); // the number says which kind
  assert.equal(read('receive goods from Acme').vendorText, 'Acme');
  assert.deepEqual(read('reprint the last bill'), { job: 'print', doctype: 'POSCart', ref: 'last' });
  assert.equal(read('change phone of customer Ravi to 98450 12345').value, '98450 12345'); // "to" is not part of the name
  assert.equal(read('set mrp of SKU-1 500').value, '500');
  assert.equal(read('hello').job, 'hello');
  assert.equal(read('what is waiting for me').job, 'approve');
  assert.equal(read('open till').q, 'open session');
  assert.equal(read('cash in hand').q, 'cash book');
  assert.deepEqual(read('what is grn'), { job: 'help', q: 'what is grn', or: true });
  assert.equal(read('po for Acme').vendorText, 'Acme');
  const tags = read('print 5 stickers of SKU-1');
  assert.deepEqual([tags.item, tags.copies], ['SKU-1', 5]);
});
