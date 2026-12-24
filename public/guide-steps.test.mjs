// The rules of a live guide and of what Guide offers (items 648.1-648.4),
// against the shipped guides. Run: node --test public/guide-steps.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { nextStep, startAt, shows, proven, resumeAt, pathOf } from './guide-steps.js';
import { askOf, pickTours, inPlainWords, offersHere, weekTasks } from './guide-assist.js';

const tours = JSON.parse(readFileSync(new URL('../engines/guide_tours.json', import.meta.url), 'utf8'));
const by = id => tours.find(t => t.id === id);

test('every guide is complete and its proof can be read', () => {
  for (const t of tours) {
    for (const k of ['id', 'title', 'module', 'owner', 'menu', 'before', 'result', 'recover']) assert.ok(t[k], `${t.id}: ${k}`);
    assert.equal(new Set(t.steps.map(s => s.id)).size, t.steps.length, t.id);
    assert.ok(t.related.every(r => by(r)), `${t.id}: a related guide is missing`);
    for (const s of t.steps) { assert.ok(s.do && s.at && s.done, `${t.id}/${s.id}`); if (s.done.write) new RegExp(s.done.write); }
    if (t.practice) for (const p of t.practice.tasks) { assert.equal(p.choices.filter(c => c.ok).length, 1, t.id); assert.ok(p.choices.every(c => c.why)); }
  }
});
test('every status a guide branches on leads to its end', () => {
  for (const t of tours) for (const st of new Set(t.steps.flatMap(s => s.when || []))) {
    let i = startAt(t, st), n = 0;
    assert.ok(i >= 0, `${t.id} ${st}`);
    while (i < t.steps.length) { assert.ok(++n < 50); i = nextStep(t, i, st); }
  }
});
test('a step is done only on the ERP\'s word', () => {
  const save = { done: { write: '^/api/v1/doc/JournalVoucher$' } };
  assert.equal(shows(save, { see: true }), false);
  assert.equal(shows(save, { wrote: '/api/v1/doc/Item' }), false);
  assert.equal(shows(save, { wrote: '/api/v1/doc/JournalVoucher' }), true);
  const ok = { done: { status: ['Approved'] }, when: ['Draft'] };
  assert.equal(shows(ok, { status: 'Draft', wrote: '/x' }), false); // saved is not approved
  assert.equal(shows(ok, { status: 'Approved' }), true);
  assert.equal(shows({ done: { filled: '#a' } }, { value: '5', before: '5' }), false); // there already: Next says so
  assert.equal(shows({ done: { filled: '#a' } }, { value: '6', before: '5' }), true);
  assert.ok(proven(save) && !proven({ done: { filled: '#a' } }));
  assert.equal(pathOf('https://x.test/api/v1/doc/Item?a=1'), '/api/v1/doc/Item');
});
test('going on with a paused guide', () => {
  const t = by('buying.receive');
  assert.deepEqual(resumeAt(t, { v: t.version, step: t.steps[1].id }), { i: 1 });
  assert.deepEqual(resumeAt(t, { v: t.version - 1, step: t.steps[1].id }), { i: 0, changed: true });
  assert.deepEqual(resumeAt(t, null), { i: 0, changed: false });
});
test('what a sentence asks for', () => {
  const is = (q, a) => assert.equal(askOf(q)?.ask || null, a, q);
  for (const q of ["why can't I post this voucher?", 'why cannot I apply for leave', "why isn't this product ready to publish", 'can I return this item?', "why can't I receive this PO line", 'track online return', "what's next", 'explain this', 'what does Net Sales include', 'why are points unavailable', 'merge duplicate customer']) is(q, 'why');
  for (const q of ['guide me to post a voucher', 'walk me through receiving', 'teach me transfers', 'show me how to pay a bill']) is(q, 'tour');
  is('practice returns', 'practice'); is('first week', 'week'); for (const q of ['all features', 'show all features', 'list features']) is(q, 'features'); is('explain this field', 'field'); is('continue guide', 'resume'); is('clear my habits', 'learning');
  // Jobs stay jobs.
  for (const q of ['Order 10 SKU from Acme', 'Receive PO 42', 'New customer Asha 98450 12345', 'Sales today', 'Cancel PO 42', 'How do I return goods?', 'what is GRN', 'print this', 'open items', 'what can I do on Goods Receipt?', 'return bill 7']) is(q, null);
});
// Not one of these was used to choose the guides' search words.
const HELD = [['finance.post-voucher', 'post journal'], ['finance.post-voucher', 'journal voucher'], ['finance.post-voucher', 'submit jv'], ['sales.return', 'take back goods'], ['sales.return', 'refund a customer'], ['sales.return', 'exchange item'],
  ['oms.ship-order', 'ship an online order'], ['oms.ship-order', 'pack orders'], ['oms.ship-order', 'dispatch online order'], ['pim.publish', 'publish product'], ['pim.publish', 'put a product live'], ['pim.publish', 'list on channel'],
  ['buying.order', 'purchase order'], ['buying.order', 'order from supplier'], ['buying.order', 'raise po'], ['buying.receive', 'receive goods'], ['buying.receive', 'make grn'], ['buying.receive', 'goods receipt'],
  ['stock.transfer', 'transfer stock'], ['stock.transfer', 'move stock between stores'], ['stock.transfer', 'send goods to another store'], ['finance.pay-bill', 'pay supplier'], ['finance.pay-bill', 'pay vendor bill'], ['finance.pay-bill', 'supplier payment'],
  ['hr.apply-leave', 'apply leave'], ['hr.apply-leave', 'day off'], ['hr.apply-leave', 'request holiday'], ['stock.stickers', 'print stickers'], ['stock.stickers', 'print labels'], ['stock.stickers', 'barcode stickers'],
  ['crm.new-customer', 'add customer'], ['crm.new-customer', 'create custmer'], ['stock.transfer', 'tranfer goods'], ['buying.receive', 'recieve goods'], ['stock.stickers', 'stiker printing'],
  // A second set, written after the matcher was last changed.
  ['finance.post-voucher', 'accounting voucher entry'], ['sales.return', 'customer wants money back for item'], ['sales.return', 'returning a sold item'], ['oms.ship-order', 'website order packing'], ['pim.publish', 'publishing items'], ['buying.order', 'new po for vendor'], ['buying.order', 'buy stock'],
  ['buying.receive', 'receiving a delivery'], ['stock.transfer', 'transfering stock to shop'], ['finance.pay-bill', 'paying a vendor'], ['hr.apply-leave', 'leave request'], ['stock.stickers', 'price tags'], ['crm.new-customer', 'register a customer']];
test('95 of 100 phrases find their guide in the first three', () => {
  const missed = HELD.filter(([id, q]) => !pickTours(tours, q).slice(0, 3).some(h => h.tour.id === id)).map(x => x.join(': '));
  assert.ok(missed.length / HELD.length <= 0.05, `missed ${missed.length} of ${HELD.length}: ${missed.join(', ')}`);
});
test('the same letters offer what fits the open screen', () => {
  const inv = { tours, at: { menu: 'menu-returns', module: 'Sales' }, rec: { doctype: 'SalesInvoice', no: 'INV-7', reasons: [] } };
  assert.match(offersHere('ret', inv)[0].label, /^Return this/);
  assert.equal(offersHere('ret', inv)[1].label, 'Explain eligibility');
  const jv = { tours, at: {}, rec: { doctype: 'JournalVoucher', no: 'JV-7', reasons: [{ text: 'Debit and credit differ by 10.' }] } };
  assert.deepEqual([offersHere('post', jv)[0].label, offersHere('post', jv)[0].hint], ["Why can't I post this voucher?", 'Debit and credit differ by 10.']);
  jv.rec.reasons = [];
  assert.equal(offersHere('post', jv)[0].label, 'Post this voucher');
  const oms = offersHere('ret', { tours, at: { module: 'Online' }, screens: [{ id: 'a', label: 'Sales Returns', module: 'Sales' }, { id: 'b', label: 'Return Orders', module: 'Online' }] });
  assert.deepEqual([oms[0].label, oms[0].hint], ['Return Orders', 'Online']);
  assert.ok(offersHere('e', inv).length === 0 && offersHere('return', { tours: [], at: {} }).length === 0); // nothing this person may not use
});
test('the client\'s own words', () => {
  assert.equal(inPlainWords('new challan for Acme', { challan: 'transfer' }), 'new transfer for Acme');
  assert.equal(inPlainWords('new challans', { challan: 'transfer' }), 'new challans');
  assert.equal(inPlainWords('delivery challan', { challan: 'transfer', 'delivery challan': 'invoice' }), 'invoice');
});
test('first week: what the role uses comes first', () => {
  const w = weekTasks(tours, { shared: ['tour:hr.apply-leave'], done: ['buying.order'] });
  assert.equal(w[0].tour.id, 'hr.apply-leave');
  assert.ok(w.length <= 7);
});
