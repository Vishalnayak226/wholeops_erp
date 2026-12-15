// Every click answers at once (item 550.1). Four things, for every screen:
// - A screen opened again shows its last copy straight away, then the fresh
//   one swaps in; what changed is marked (renderView's "keep" path).
// - The reads a screen made last time start together as the menu entry is
//   pressed, not one after another once its code has run. A read nobody used
//   is forgotten, so this adds no calls.
// - A screen's code loads while the pointer rests on its menu entry, and the
//   most used screens' code loads while the page is idle.
// - A pressed button shows it is working until its call answers, and one that
//   is saving takes no second press.
// A copy is dropped after any save (apiWriteSeq), so it never shows a status
// the person has just changed. What is learned is addresses only, never data,
// kept per sign-in in this browser. Loaded once signed in (app.js).

const COPIES = 8;            // screens kept, newest first
const COPY_NODES = 5000;     // a bigger screen is drawn again, not kept
const COPY_AGE = 10 * 60000;
const READ_AGE = 5000;       // an early read is used within this, or not at all
const ASKED = 1000;          // two parts of one screen asking the same thing share it
const READS = 12;            // early reads per screen
const SCREENS = 120;         // screens remembered
const NEVER = /^(pos|rf-|doctype-builder|profile)/; // the till and the floor keep their own state
const PRIVATE = /[?&](q|search|phone|mobile|email|name|customer)=[^&]/i;

const copies = new Map();    // screen -> { nodes, at, seq, who }
const early = new Map();     // apiFetch key -> { p, at, seq, screen, url }
let opening = null;          // the screen being drawn: { key, reads, done, code }
let answers = new Map();     // apiFetch key -> { p, at, seq }, answers of the screen drawn or on show
let shownKey = '';           // the screen on show, '' while one is drawn
let pressed = null;          // the menu entry last pressed: { id, at }

const who = () => keepWho();
const lsName = () => `erp_quick:${who()}`;
let learned = null;
function known() {
  if (learned && learned.who === who()) return learned;
  learned = { who: who(), s: {}, m: {} };
  try {
    const k = JSON.parse(localStorage.getItem(lsName()) || 'null');
    if (k && k.s && k.m) { learned.s = k.s; learned.m = k.m; }
  } catch (_) { /* storage off: learned afresh */ }
  return learned;
}
addEventListener('pagehide', () => {
  if (!learned) return;
  const keys = Object.keys(learned.s).sort((a, b) => (learned.s[b].n || 0) - (learned.s[a].n || 0));
  keys.slice(SCREENS).forEach(k => delete learned.s[k]);
  try { localStorage.setItem(`erp_quick:${learned.who}`, JSON.stringify({ s: learned.s, m: learned.m })); } catch (_) { /* storage off */ }
});

// Reset: nothing kept, nothing learned.
export function quickForget() {
  copies.clear();
  early.clear();
  answers.clear();
  shownKey = '';
  learned = { who: who(), s: {}, m: {} };
}

// The screen a renderView(view) call opens: a list is its record type, search
// and page; a screen with something open inside it is that too.
function keyOf(view) {
  if (view === 'doctype-table') return `${view}/${currentDoctype}${currentSearchQuery || currentTablePage > 1 ? `?${currentTablePage}&${currentSearchQuery}` : ''}`;
  return viewQuery.route === view && viewQuery.query ? `${view}?${viewQuery.query}` : view;
}
const plain = key => !key.includes('?');

// --- Copies ------------------------------------------------------------------

// A form being filled, an open editor or an embedded page is never kept.
function canCopy(root, key) {
  if (!key || NEVER.test(key) || root.getAttribute('aria-busy') === 'true') return false;
  if (root.querySelector('[data-landing]:not(.txn-on-landing), iframe, video, .state-error, .state-denied')) return false;
  return root.childElementCount > 0 && root.getElementsByTagName('*').length <= COPY_NODES;
}
function putAway(root) {
  const key = shownKey;
  if (!canCopy(root, key)) { copies.delete(key); return; }
  const nodes = [...root.childNodes];
  copies.delete(key);
  copies.set(key, { nodes, at: Date.now(), seq: apiWriteSeq, who: who() });
  if (copies.size > COPIES) copies.delete(copies.keys().next().value);
}
function copyOf(key) {
  const c = copies.get(key);
  if (!c) return null;
  copies.delete(key); // used once: the fresh screen is the next copy
  return c.seq === apiWriteSeq && c.who === who() && Date.now() - c.at < COPY_AGE ? c.nodes : null;
}

// renderView, before it clears the old screen. True when the new screen's last
// copy (or the same screen, drawn again) is on show and stays until the swap.
export function quickOpen(view, root) {
  const key = keyOf(view);
  const same = key.split('?')[0] === shownKey.split('?')[0] && !!shownKey && !NEVER.test(key) && root.childElementCount > 0;
  if (!same) putAway(root);
  shownKey = '';
  answers = new Map();
  opening = { key, reads: new Set(), done: answers, code: new Set(loadedViewModules.keys()) };
  if (pressed && Date.now() - pressed.at < 1500 && plain(key)) known().m[pressed.id] = key;
  pressed = null;
  readEarly(key, {});
  if (same) return true;
  const nodes = copyOf(key);
  if (!nodes) return false;
  root.replaceChildren(...nodes);
  root.scrollTop = 0;
  return true;
}

// renderView, once the new screen is on show.
export function quickShown() {
  const o = opening;
  if (!o) return;
  opening = null;
  shownKey = o.key;
  if (!plain(o.key)) return;
  const s = known().s, l = s[o.key] || (s[o.key] = { n: 0, u: [], c: [] });
  l.n++;
  l.u = [...new Set([...o.reads, ...l.u])].slice(0, READS); // unused ones go when they expire (readEarly)
  for (const c of loadedViewModules.keys()) if (!o.code.has(c) && !l.c.includes(c) && l.c.length < 6) l.c.push(c);
}

// --- Early reads --------------------------------------------------------------

// Started by the press, a read outlives the old screen (keepAcrossViews);
// started by the screen change, it ends with the new one like any of its reads.
function readEarly(key, options) {
  const l = known().s[key];
  if (!l) return;
  for (const url of l.u) {
    const k = `${url}|{}`;
    const had = early.get(k);
    if (fresh(had)) { had.screen = key; continue; }
    const p = apiFetchOnce(url, options);
    p.catch(() => {}); // the screen that takes it reports it
    const e = { p, at: Date.now(), seq: apiWriteSeq, screen: key, ends: options.keepAcrossViews ? null : viewAbort.signal };
    early.set(k, e);
    setTimeout(() => { // nobody asked for it: read out, so it holds no connection, and not made again
      if (early.get(k) === e) early.delete(k);
      if (e.used) return;
      if (shownKey === e.screen) l.u = l.u.filter(u => u !== url);
      p.then(r => r?.arrayBuffer()).catch(() => {});
    }, READ_AGE);
  }
}
// A read that ended with the screen that started it is no answer for the next.
const fresh = e => e && !e.ends?.aborted && Date.now() - e.at < READ_AGE && e.seq === apiWriteSeq;
// apiFetch, for a read not already on its way: the early one, or the answer
// another part of this screen got while it was drawn or in the last second.
// Like any read of a screen, it answers null once the screen is left.
let reused = '';             // the key just answered from `answers`: its age is not renewed
export function quickTake(key) {
  const e = early.get(key), had = answers.get(key);
  early.delete(key);
  if (fresh(e)) e.used = true;
  reused = !fresh(e) && fresh(had) && (opening || Date.now() - had.got < ASKED) ? key : '';
  const p = reused ? had.p : fresh(e) ? e.p : null;
  if (!p) return undefined;
  const gone = viewAbort.signal;
  return Promise.race([p, new Promise(done => gone.addEventListener('abort', () => done(null), { once: true }))]);
}
// apiFetch, for every read: learned while a screen is drawn, once it answered.
export function quickSaw(key, url, options, p) {
  quickBusy(p, 'read');
  const o = opening, on = answers, again = reused === key;
  reused = '';
  if (Object.keys(options).some(k => k !== 'keepAcrossViews') || url.length > 300 || PRIVATE.test(url) || !url.startsWith('/api/')) return;
  const at = Date.now(), seq = apiWriteSeq;
  p.then(r => {
    if (!r || !r.ok) return;
    if (on === answers && !again) {
      const a = { p, at, seq, got: Date.now() };
      on.set(key, a);
      setTimeout(() => { if (on.get(key) === a) on.delete(key); }, READ_AGE);
    }
    if (!o) return;
    o.reads.add(url);
    const u = opening !== o && shownKey === o.key && plain(o.key) && known().s[o.key]?.u;
    if (u && u.length < READS && !u.includes(url)) u.push(url);
  }).catch(() => {});
}

// --- The press and the pointer -------------------------------------------------

const entryOf = t => t?.closest?.('#app-sidebar a[id], #app-sidebar [data-go], #view-root [data-go]');
const idOf = el => el.id || `go:${el.dataset.go}`;
const routeOf = el => known().m[idOf(el)] || el.dataset.go || el.id.replace(/^menu-/, '');

function warmCode(route) {
  const view = route.split(/[:/?]/)[0];
  const m = LAZY_VIEW_MODULES[view];
  if (m) {
    loadViewModule(`/${m[0]}?v=1`).catch(() => {}); // as renderLazyView asks for it
    if (m[3]) loadViewStyles(m[3]);
  }
  (known().s[route]?.c || []).forEach(c => loadViewModule(c).catch(() => {}));
}

addEventListener('pointerdown', e => {
  const el = e.button === 0 && entryOf(e.target);
  if (!el || el.closest('.perm-hidden, .module-hidden')) return;
  pressed = { id: idOf(el), at: Date.now() };
  const key = known().m[pressed.id];
  warmCode(routeOf(el));
  if (key && !NEVER.test(key)) readEarly(key, { keepAcrossViews: true });
}, { capture: true, passive: true });

// A pointer passing over the menu loads nothing; one that rests does.
let restTimer = 0, restOn = null;
addEventListener('pointerover', e => {
  if (e.pointerType && e.pointerType !== 'mouse') return;
  const el = entryOf(e.target);
  if (el === restOn) return;
  restOn = el;
  clearTimeout(restTimer);
  if (el) restTimer = setTimeout(() => warmCode(routeOf(el)), 60);
}, { capture: true, passive: true });

// --- The pressed button ----------------------------------------------------------

// The button last pressed. One pressed in a question (Are you sure?) stands for
// the button that asked it. The bar is in styles.css and waits 150 ms, so a
// quick answer shows nothing.
let press = null;            // { el, at }
const working = new Map();   // button -> calls on their way
addEventListener('click', e => {
  const t = e.target.closest?.('.btn, .action-btn, #custom-dialog-container');
  if (!t) { press = null; return; }
  if (t.dataset.working === 'save') { e.preventDefault(); e.stopImmediatePropagation(); return; }
  if (!t.closest('#custom-dialog-container')) press = { el: t, at: performance.now() };
  else if (press) press.at = performance.now();
}, true);

// apiFetch, for every call. A button that guards itself is disabled by now.
export function quickBusy(p, kind) {
  const el = press?.el;
  if (!el?.isConnected || el.disabled || NEVER.test(shownKey) || performance.now() - press.at > (kind === 'save' ? 1500 : 300)) return;
  working.set(el, (working.get(el) || 0) + 1);
  if (el.dataset.working !== 'save') el.dataset.working = kind;
  const done = () => {
    if (press?.el === el) press.at = performance.now(); // a save that follows is the same press
    setTimeout(() => {
      const left = working.get(el) - 1;
      if (left > 0) { working.set(el, left); return; }
      working.delete(el);
      delete el.dataset.working;
    }, 120);
  };
  p.then(done, done);
}

// The five most used screens' code, one at a time while nothing else runs.
const idle = fn => (window.requestIdleCallback ? requestIdleCallback(fn, { timeout: 15000 }) : setTimeout(fn, 5000));
if (!navigator.connection?.saveData) {
  const most = Object.entries(known().s).sort((a, b) => b[1].n - a[1].n).slice(0, 5).map(([k]) => k);
  const next = () => { const k = most.shift(); if (k) { warmCode(k); setTimeout(() => idle(next), 1500); } };
  setTimeout(() => idle(next), 4000);
}
