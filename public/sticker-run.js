// Sticker runs (639.4): a long sticker run is sent in parts, each part only after the one before
// it has gone out, so a stop leaves an exact count to resume from. Pure: no page, no network.

// A part is this many labels: small enough that a stopped part costs few
// labels and the browser never holds a whole 10,000-label run as pages, large
// enough that PrintBridge is not asked once per label.
export const RUN_PART = 25;

// labelCount is how many labels a run's segments ([{ t, items }]) hold.
export function labelCount(segments) {
  return (segments || []).reduce((n, s) => n + ((s && s.items) ? s.items.length : 0), 0);
}

// sliceSegments is labels from (inclusive) to (exclusive) of a run, still
// grouped by template, in the run's order.
export function sliceSegments(segments, from, to) {
  const out = [];
  let at = 0;
  for (const seg of segments || []) {
    const n = seg.items.length;
    const a = Math.max(from, at), b = Math.min(to, at + n);
    if (a < b) out.push(Object.assign({}, seg, { items: seg.items.slice(a - at, b - at) }));
    at += n;
    if (at >= to) break;
  }
  return out;
}

// runInChunks sends labels startAt..total in parts of `part`. send(from, to)
// resolves true once that part has gone out and false when it did not; the
// run then stops there, and done says how many labels went out in all, so a
// Resume passes it back as startAt and nothing is sent twice. onProgress(done)
// is awaited after each part. stopped() is asked before each part: the user's
// Stop ends the run between parts, never inside one.
export async function runInChunks({ total, startAt = 0, part = RUN_PART, send, onProgress, stopped }) {
  const size = Math.max(1, Math.floor(part) || RUN_PART);
  let done = Math.max(0, Math.min(Math.floor(startAt) || 0, total));
  while (done < total) {
    if (stopped && stopped()) return { done, total, finished: false, stopped: true };
    const end = Math.min(total, done + size);
    let ok = false;
    try { ok = await send(done, end); } catch (_) { ok = false; }
    if (!ok) return { done, total, finished: false, stopped: false };
    done = end;
    if (onProgress) await onProgress(done);
  }
  return { done, total, finished: true, stopped: false };
}
