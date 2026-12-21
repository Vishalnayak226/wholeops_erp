// 622.1: Clear all on the Progress button's list. It takes finished work off
// that list only: running work stays, work that ends later shows again, and the
// Progress page and a screen's own bar (the watchers) still get every row.
// Run: node --test public/task-progress.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';

const store = new Map([['erp_tenant_id', 'default'], ['erp_username', 'asha']]);
let answer = [];
globalThis.localStorage = {
  getItem: k => (store.has(k) ? store.get(k) : null),
  setItem: (k, v) => store.set(k, v),
  removeItem: k => store.delete(k),
};
globalThis.document = { addEventListener() {}, querySelector() { return null; }, getElementById() { return null; } };
globalThis.window = globalThis;
globalThis.addEventListener = () => {};
globalThis.apiFetch = async () => ({ ok: true, json: async () => ({ tasks: answer }) });

const tp = await import('./task-progress.js');
const ids = () => tp.tasksInList().map(t => t.id);
const ended = (id, at, state = 'done') => ({ id, state, label: id, created_at: '2026-12-21T04:00:00Z', finished_at: at });
const poll = async list => {
  answer = list;
  const seen = new Promise(done => {
    let calls = 0;
    const stop = tp.tasksWatch(all => { if (calls++) { stop(); done(all); } }); // the first call is the old answer
  });
  tp.tasksPulse();
  return seen;
};

test('Clear all takes finished work off, running work stays', async () => {
  const going = { id: 'job:3', state: 'running', label: 'Import', created_at: '2026-12-21T03:00:00Z' };
  const list = [going, ended('job:1', '2026-12-21T05:00:00Z'), ended('job:2', '2026-12-21T05:10:00+05:30', 'failed')];
  await poll(list);
  assert.deepEqual(ids().sort(), ['job:1', 'job:2', 'job:3']);
  tp.tasksClear();
  assert.deepEqual(ids(), ['job:3']);

  // The next answer has them again: still cleared here, still there for the page.
  const all = await poll(list);
  assert.deepEqual(ids(), ['job:3']);
  assert.equal(all.length, 3);

  // The running one started before the clear and ends after it: it shows.
  await poll([ended('job:3', '2026-12-21T05:00:01Z'), ...list.slice(1)]);
  assert.deepEqual(ids(), ['job:3']);
  tp.tasksClear();
  assert.deepEqual(ids(), []);
});

test('another person on the same browser has their own list', async () => {
  await poll([ended('job:9', '2026-12-21T04:30:00Z')]);
  assert.deepEqual(ids(), []);
  store.set('erp_username', 'ravi');
  assert.deepEqual(ids(), ['job:9']);
  store.set('erp_username', 'asha');
});

test("this tab's own work clears too, and leaves after its day", async () => {
  await poll([]);
  const now = new Date().toISOString();
  tp.tasksLocal({ id: 'tab:1', state: 'done', keep: true, created_at: now, finished_at: now });
  tp.tasksLocal({ id: 'tab:2', state: 'running', created_at: now });
  tp.tasksLocal({ id: 'tab:3', state: 'done', keep: true, created_at: '2026-01-01T04:00:00Z', finished_at: '2026-01-01T04:00:00Z' });
  assert.deepEqual(ids().sort(), ['tab:1', 'tab:2']);
  tp.tasksClear();
  assert.deepEqual(ids(), ['tab:2']);
  tp.tasksLocal({ id: 'tab:2', state: 'gone' });
});
