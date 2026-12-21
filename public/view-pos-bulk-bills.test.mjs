// Ask 625: Bulk Billing's own small rules - a bill's time shows its seconds
// (bills are seconds apart), the wait is said in a few words, and the bills
// that need someone come first. Run: node --test public/view-pos-bulk-bills.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';

globalThis.window = globalThis;
globalThis.document = { getElementById() { return null; }, querySelector() { return null; } };
globalThis.formatDateTime = (d) => `${d.getHours()}:${String(d.getMinutes()).padStart(2, '0')}`;
const { billTime, howLong, inOrder } = await import('./view-pos-bulk-bills.js');

test('a bill time shows its seconds', () => {
  assert.equal(billTime('2026-12-21T09:05:07'), '9:05:07');
  assert.equal(billTime(''), '');
  assert.equal(billTime('nonsense'), '');
});

test('the wait counts the gaps between bills and the making of each', () => {
  assert.equal(howLong(1, 60), 'about 1 sec');
  assert.equal(howLong(3, 2), 'about 6 sec');
  assert.equal(howLong(1000, 2), 'about 42 min');
  assert.equal(howLong(1000, 60), 'about 16 h 47 min');
});

test('refused bills come first, the rest stay in file order', () => {
  const states = ['ready', 'problem', 'billed', 'approval', 'failed', 'ready'];
  assert.deepEqual(inOrder(states.map((state, i) => ({ state, i }))).map(b => b.i), [4, 1, 3, 0, 2, 5]);
});
