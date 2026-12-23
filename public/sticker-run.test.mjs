// 639.4: a 10,000-label sticker run that stops part way - PrintBridge refuses a part, the
// network drops, the user presses Stop - resumes from the next label and sends every label
// exactly once, in order; a finished run sends nothing again.
// Run: node --test public/sticker-run.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import { RUN_PART, labelCount, sliceSegments, runInChunks } from './sticker-run.js';

const TOTAL = 10000;
// Two templates, as a real run has (a category with its own template), and a
// store-name and blank label between stores, as an MRP change's run has.
function run10k() {
  const a = { name: 'A' }, b = { name: 'B' };
  const segs = [];
  let n = 0;
  while (n < TOTAL) {
    const t = segs.length % 2 ? b : a;
    const size = Math.min(TOTAL - n, 37 + (segs.length * 13) % 400);
    segs.push({ t, items: Array.from({ length: size }, (_, i) => ({ n: n + i, kind: i === 0 ? 'store' : i === 1 ? 'blank' : '' })) });
    n += size;
  }
  return segs;
}

// A printer that records every label it is sent, and can refuse one part.
function printer(segs, { failAt = -1, dropAt = -1 } = {}) {
  const sent = [];
  let parts = 0;
  const send = async (from, to) => {
    parts++;
    const part = sliceSegments(segs, from, to);
    if (from === failAt) return false;                       // PrintBridge refused the part
    if (from === dropAt) throw new Error('network dropped'); // the page lost its connection
    for (const s of part) for (const it of s.items) sent.push(it.n);
    return true;
  };
  return { sent, send, parts: () => parts };
}

const once = (sent) => {
  assert.equal(sent.length, TOTAL, 'every label sent');
  sent.forEach((n, i) => assert.equal(n, i, `label ${i} sent once, in order`));
};

test('the run is 10,000 labels in parts that keep their template', () => {
  const segs = run10k();
  assert.equal(labelCount(segs), TOTAL);
  const p = sliceSegments(segs, 30, 30 + RUN_PART);
  assert.equal(labelCount(p), RUN_PART);
  assert.equal(p[0].items[0].n, 30);
  for (const s of p) assert.ok(s.t === segs[0].t || s.t === segs[1].t);
  assert.equal(labelCount(sliceSegments(segs, TOTAL - 3, TOTAL + 50)), 3, 'the last part stops at the run end');
});

test('an unbroken run sends 10,000 labels once and reports each part', async () => {
  const segs = run10k();
  const pr = printer(segs);
  const seen = [];
  const r = await runInChunks({ total: TOTAL, send: pr.send, onProgress: d => { seen.push(d); } });
  assert.deepEqual(r, { done: TOTAL, total: TOTAL, finished: true, stopped: false });
  once(pr.sent);
  assert.equal(pr.parts(), TOTAL / RUN_PART);
  seen.forEach((d, i) => assert.ok(d > (seen[i - 1] || 0), 'progress only grows'));
  assert.equal(seen[seen.length - 1], TOTAL);
});

test('a refused part stops the run there; Resume sends the rest once', async () => {
  const segs = run10k();
  const pr = printer(segs, { failAt: 4100 });
  const first = await runInChunks({ total: TOTAL, send: pr.send });
  assert.equal(first.finished, false);
  assert.equal(first.done, 4100, 'stopped at the refused part');
  const again = printer(segs);
  again.sent.push(...pr.sent);
  const r = await runInChunks({ total: TOTAL, startAt: first.done, send: again.send });
  assert.equal(r.finished, true);
  once(again.sent);
});

test('a dropped connection counts as not sent and resumes from that part', async () => {
  const segs = run10k();
  const pr = printer(segs, { dropAt: 7775 });
  const first = await runInChunks({ total: TOTAL, send: pr.send });
  assert.deepEqual([first.done, first.finished], [7775, false]);
  const again = printer(segs);
  again.sent.push(...pr.sent);
  await runInChunks({ total: TOTAL, startAt: first.done, send: again.send });
  once(again.sent);
});

test('Stop ends the run between parts; Resume carries on from the next label', async () => {
  const segs = run10k();
  const pr = printer(segs);
  let progress = 0;
  const first = await runInChunks({ total: TOTAL, send: pr.send, onProgress: d => { progress = d; }, stopped: () => progress >= 2500 });
  assert.deepEqual([first.done, first.stopped, first.finished], [2500, true, false]);
  const again = printer(segs);
  again.sent.push(...pr.sent);
  await runInChunks({ total: TOTAL, startAt: first.done, send: again.send });
  once(again.sent);
});

test('stopping and resuming many times still sends each label once', async () => {
  const segs = run10k();
  const sent = [];
  let done = 0, rounds = 0;
  while (done < TOTAL) {
    rounds++;
    const pr = printer(segs, { failAt: done + RUN_PART * (3 + rounds % 7) });
    const r = await runInChunks({ total: TOTAL, startAt: done, send: pr.send });
    sent.push(...pr.sent);
    assert.ok(r.done >= done, 'a resume never goes back');
    done = r.done;
  }
  assert.ok(rounds > 20);
  once(sent);
});

test('a finished run, or a Resume past its end, sends nothing', async () => {
  const segs = run10k();
  const pr = printer(segs);
  const r = await runInChunks({ total: TOTAL, startAt: TOTAL, send: pr.send });
  assert.deepEqual([r.done, r.finished, pr.parts()], [TOTAL, true, 0]);
  const past = await runInChunks({ total: TOTAL, startAt: TOTAL + 99, send: pr.send });
  assert.deepEqual([past.done, pr.parts()], [TOTAL, 0]);
});
