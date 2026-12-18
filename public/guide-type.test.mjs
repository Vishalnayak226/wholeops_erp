// Checks how Guide reads along while a job is typed (items 557.1-557.3): what it
// offers at the caret, which slips it puts right and which words it never
// touches, and what it says it understood. Run: node --test public/guide-type.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { slips, nearWord, nearNames } from './guide-spell.js';
import { slotAt, complete, correct, reading, rank, nameFor } from './guide-type.js';
import { noRight, notReady, notFound, failed, notRead, noFit, takes, broke, noDocument, noStore, notOffered } from './guide-why.js';

globalThis.formatDay = d => d.split('-').reverse().join('/'); // app.js's own, in the default date order (564.2)

const CUSTOMER = [{ name: 'name', label: 'Name', type: 'Data' }, { name: 'phone', label: 'Phone', type: 'Data' }, { name: 'city', label: 'City', type: 'Data' },
  { name: 'status', label: 'Status', type: 'Select', options: ['Active', 'Inactive'] }, { name: 'credit_limit', label: 'Credit Limit', type: 'Float' }];
const known = {
  stores: [{ code: 'HO', name: 'Head Office' }, { code: 'BLR-HSR', name: 'BLR HSR' }, { code: 'BLR-JAY', name: 'BLR Jayanagar' }],
  types: [{ name: 'PurchaseOrder', label: 'Purchase Order' }, { name: 'GRN', label: 'Goods Receipt' }, { name: 'Customer', label: 'Customer', master: true }, { name: 'Item', label: 'Item', master: true }],
  fields: () => CUSTOMER, today: '2026-12-16',
  words: 'stock on hand ledger payroll run vendor list sales register short codes goods receipt trial balance'.split(' '),
};
const NAMES = { Vendor: [{ code: 'V1', name: 'Acme Traders' }, { code: 'V2', name: 'Bata, India' }], Item: [{ code: 'SKU-1', name: 'Silver Ring' }, { code: 'SKU-2', name: 'Salt and Pepper' }], Customer: [{ code: 'C1', name: 'Ravi Kumar' }] };
const src = {
  types: () => [{ word: 'purchase order' }, { word: 'goods receipt' }, { word: 'customer', master: true }, { word: 'item', master: true }],
  names: async (type, q) => (NAMES[type] || []).filter(r => r.name.toLowerCase().includes(q.toLowerCase()) || r.code.toLowerCase().includes(q.toLowerCase())),
  docs: async (type, q) => [{ no: 'PO/HO/26-27/00042', hint: 'Approved · Acme Traders' }].filter(r => r.no.includes(q)),
  values: async (type, field) => (field.toLowerCase() === 'status' ? [{ label: 'Active' }, { label: 'Inactive' }] : []),
  places: (q, kinds) => [['Stock on Hand', 'Screen'], ['Stock Ledger', 'Report'], ['Run payroll', 'Button'], ['Short codes', 'Setting']].filter(([l, k]) => kinds.includes(k) && rank(l, q) >= 0).map(([label, k]) => ({ label, insert: `${label} `, hint: k })),
  asks: async () => [{ label: 'sales today', insert: 'sales today', hint: 'answer' }],
  helps: q => [{ title: 'Returns and refunds' }].filter(h => rank(h.title, q) >= 0),
};
const offers = async text => { const c = complete(text, known, src); return (await c.later || c.now).map(x => x.label); };
// What the box holds after the first offer is taken.
const take = async text => { const c = complete(text, known, src), x = (await c.later || c.now)[0]; return x ? text.slice(0, x.at) + x.insert : text; };
const fixed = (t, o) => correct(t, known, o).text;

test('slips between two words', () => {
  assert.equal(slips('recieve', 'receive'), 1);
  assert.equal(slips('ordr', 'order'), 1);
  assert.equal(slips('cat', 'transfer'), 3); // past the most it counts
  assert.equal(nearWord('cancle', ['cancel', 'change', 'close']), 'cancel');
  assert.equal(nearWord('bend', ['send', 'lend']), ''); // two fit: left alone
  assert.deepEqual(nearNames('Ravi Kumr', [{ name: 'Ravi Kumar' }, { name: 'Rani Mukherji' }]).map(x => x.row.name), ['Ravi Kumar']);
  assert.deepEqual(nearNames('SKU-12', [{ name: 'SKU-13' }]), []); // a number is never guessed
});

test('each part of an order is offered in turn', async () => {
  assert.ok((await offers('ord')).includes('order'));
  assert.equal(await take('order 10 sil'), 'order 10 Silver Ring ');
  assert.ok((await offers('order 10 Silver Ring ')).includes('from'));
  assert.equal(await take('order 10 Silver Ring fr'), 'order 10 Silver Ring from ');
  assert.equal(await take('order 10 Silver Ring from ac'), 'order 10 Silver Ring from Acme Traders ');
  assert.equal(await take('order 10 Silver Ring from Acme Traders for jay'), 'order 10 Silver Ring from Acme Traders for BLR Jayanagar ');
  assert.equal(slotAt('order 10 Silver Ring and 5 sa', known).type, 'Item');
  assert.deepEqual(await offers('order 10'), []); // still the number
});

test('a name the reader would cut goes in as its code', async () => {
  assert.equal(await take('order 3 salt'), 'order 3 SKU-2 ');
  assert.equal(await take('order 3 SKU-1 from bata'), 'order 3 SKU-1 from V2 ');
  assert.equal(nameFor({ code: 'A', name: 'Asha' }, [{ code: 'B', name: 'Asha' }]), 'A'); // two of one name
});

test('stores for a move, documents for an action', async () => {
  assert.deepEqual(await offers('move 5 SKU-1 from '), ['Head Office', 'BLR HSR', 'BLR Jayanagar']);
  assert.ok((await offers('move 5 SKU-1 from Head Office ')).includes('to'));
  assert.deepEqual(await offers('transfer all '), ['from', 'to']); // 579.1: no item is called "all"
  assert.deepEqual(await offers('move all silver'), ['Silver Ring']);
  assert.equal(await take('receive po 42'), 'receive po PO/HO/26-27/00042 ');
  assert.equal(slotAt('cancel purchase order ', known).type, 'PurchaseOrder');
  assert.ok((await offers('cancel pur')).includes('purchase order'));
});

test('a change: the detail, the record, its value', async () => {
  assert.ok((await offers('change ph')).includes('phone'));
  assert.equal(slotAt('change phone of customer Ra', known).type, 'Customer');
  assert.equal(await take('change status of customer ra'), 'change status of customer Ravi Kumar ');
  assert.deepEqual(await offers('change status of customer Ravi Kumar to '), ['Active', 'Inactive']);
  assert.ok((await offers('new customer Asha ci')).includes('city'));
});

test('screens, reports, settings, help and questions', async () => {
  assert.equal(await take('open stock on'), 'open Stock on Hand ');
  assert.equal(await take('turn on short'), 'turn on Short codes ');
  assert.equal(await take('run pay'), 'Run payroll ');
  assert.equal(await take('how do i return'), 'Explain Returns and refunds');
  assert.ok((await offers('run stock ledger last m')).includes('last month'));
  assert.ok((await offers('sales to')).includes('sales today'));
  assert.deepEqual((await offers('stock ledger report ')).slice(0, 2), ['today', 'this month']); // its name is whole: its dates
});

test('command words are put right', () => {
  assert.equal(fixed('recieve PO 42', { finished: true }), 'receive PO 42');
  assert.equal(fixed('cancle purchse order 42'), 'cancel purchase order 42');
  assert.equal(fixed('ordr 10 SKU-1 frm Acme '), 'order 10 SKU-1 from Acme ');
  assert.equal(fixed('trun on short codes'), 'turn on short codes');
  assert.equal(fixed('pirnt stikers for GRN 7'), 'print stickers for GRN 7');
  assert.equal(fixed('open stok on hand'), 'open stock on hand');
  assert.equal(fixed('chnage phoen of custmer Ravi to 98450 12345'), 'change phone of customer Ravi to 98450 12345');
  assert.equal(fixed('chang phone of customer Ravi to 1', { finished: true }), 'change phone of customer Ravi to 1');
  assert.equal(fixed('mov 5 SKU-1 from HO to HSR'), 'move 5 SKU-1 from HO to HSR');
  assert.equal(fixed('trun of short codes'), 'turn off short codes');
  assert.equal(fixed('ORDR 10 SKU-1 FRM ACME', { finished: true }), 'ORDER 10 SKU-1 FROM ACME');
  assert.deepEqual(correct('Recieve PO 42', known).fixes, [{ from: 'Recieve', to: 'Receive' }]);
});

test('names, codes, real words and words put back are never changed', () => {
  for (const t of ['order 12 kurti red xl from lakshmi textiles', 'set reorder level of item SKU-1 to 5', 'find anand', 'change address of vendor lakshmi textiles to 12 mg road', 'move 3 saree from jayanagar to hsr',
    'new customer Recieve Kumr phone 98450 12345', 'order 10 ordr from Acmee', 'order 10 SKU-1 from Chnage Traders', 'open ORDR', 'cancel PO PO/HO/26-27/00042', 'find customer Opne', 'sales today at jaynagar', 'customers older than 60 days', 'how do i recieve goods'])
    assert.equal(fixed(t, { finished: true }), t);
  assert.equal(fixed('recieve PO 42', { keep: new Set(['recieve']) }), 'recieve PO 42');
  assert.equal(fixed('recie'), 'recie'); // still being typed
  assert.equal(fixed('order 10 order form '), 'order 10 order form '); // a real word while typing
  assert.equal(fixed('order 10 SKU-1 form Acme', { finished: true }), 'order 10 SKU-1 from Acme');
  assert.equal(fixed('change logo', { finished: true }), 'change logo'); // 581.2: a word, not "log" mistyped
});

test('what it understood, and what is missing', () => {
  assert.deepEqual(reading('order 10 SKU-1 at 250 from Acme for HSR', known), { says: 'Order · 10 × SKU-1 at ₹250 · from Acme · for BLR HSR', needs: [], jobs: 1 });
  assert.deepEqual(reading('order SKU-1', known).needs, ['a quantity', 'a supplier']);
  assert.deepEqual(reading('order 5', known), { says: 'Order · 5 × ?', needs: ['an item', 'a supplier'], jobs: 1 });
  assert.deepEqual(reading('move 5 SKU-1 from HO', known).needs, ['the store it goes to']);
  assert.deepEqual(reading('transfer all from HO to HSR', known), { says: 'Move stock · everything in stock · from Head Office · to BLR HSR', needs: [], jobs: 1 }); // 579.1
  // 581.1: no item named is not something missing - the store's stock is listed to pick from.
  assert.deepEqual(reading('transfer from HO to HSR', known), { says: 'Move stock · pick from stock · from Head Office · to BLR HSR', needs: [], jobs: 1 });
  assert.equal(reading('send half stock from HO to HSR', known).says, 'Move stock · half of everything in stock · from Head Office · to BLR HSR');
  assert.equal(reading('how much do I owe Acme', known).says, 'What you owe · Acme'); // 581.2
  assert.equal(reading('received 5000 from Ravi', known).says, 'Received from · Ravi · ₹5000');
  assert.deepEqual(reading('receive transfers', known).needs, []);
  assert.equal(reading('print 5 stickers of SKU-1', known).says, 'Print stickers · 5 × SKU-1');
  assert.equal(reading('move all earrings from HO to HSR', known).says, 'Move stock · all earrings · from Head Office · to BLR HSR');
  assert.equal(reading('receive PO 42 then print stickers', known).jobs, 2);
  assert.equal(reading('stock ledger report last month for HSR', known).says, 'Run report · stock ledger · 01/11/2026 to 30/11/2026 · BLR HSR');
  assert.deepEqual(reading('change phone of customer Ravi', known).needs, ['the new value']);
  assert.equal(reading('', known).says, '');
});

test('odd input never throws', async () => {
  for (const t of ['((((', 'from to from to ', ' ', 'change of of to to ', 'new customer (((', 'order 10 ', 'a'.repeat(3000), '₹₹ ', 'move 5 to', 'then then ', 'PO', 'turn ', 'mark item x as ']) { await offers(t); correct(t, known, { finished: true }); reading(t, known); }
});

test('why it cannot, in plain words, with what to do', () => {
  assert.equal(noRight('cancel a purchase order', 'Cashier'), 'Your role (Cashier) cannot cancel a purchase order. An admin can allow it in Settings › Roles.');
  assert.equal(notReady('PO 42', 'received', 'Draft'), 'PO 42 cannot be received: it is still a draft. Submit it first.');
  assert.equal(notReady('PO 42', 'received', 'Pending Approval'), 'PO 42 cannot be received: it is waiting for approval. Approve it first.');
  assert.equal(notFound('Customer', 'Ravi', { add: true }), 'No customer is called “Ravi”. Check the spelling, or add it as new.');
  assert.equal(notFound('Customer', 'Ravi', { near: true }), 'No customer is called “Ravi”. Did you mean one of these?');
  assert.match(failed(0), /did not answer/);
  assert.match(failed(503), /Try again in a minute/);
  assert.equal(failed(403, 'This supplier account is not linked yet.'), 'This supplier account is not linked yet.');
  // The app's own general refusal says nothing; the missing right does.
  assert.match(failed(403, 'You do not have permission to perform this action. Please contact your administrator.', { what: 'see purchase order records', role: 'Cashier' }), /^Your role \(Cashier\) cannot see purchase order records\. An admin can allow it/);
  assert.equal(notRead('paint fridge', ['paint', 'fridge']), 'I do not know these words: “paint”, “fridge”. Start with what to do, like “order”, “receive” or “open”.');
  assert.equal(noFit('lots', 'Credit Limit', takes({ type: 'Float' })), '“lots” does not fit Credit Limit. It takes a number.');
  // No code, number or technical word reaches the person.
  for (const t of [failed(0), failed(403), failed(404), failed(409), failed(500), broke, noDocument('Purchase Order', '42'), noStore('Mysore'), notOffered('cancel', 'PO 42', { status: 'Closed' })]) assert.doesNotMatch(t, /error|null|undefined|\b[45]\d\d\b|request|server/i, t);
});
