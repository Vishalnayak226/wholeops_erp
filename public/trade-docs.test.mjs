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
const { flowRoll, rollLabelMM } = await import('./trade-docs.js');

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
