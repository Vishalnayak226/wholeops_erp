// Item 679.1: a short code typed on the page itself opens its screen, with no Ctrl+K
// first. Runs shortcuts.js's own codeTyper() on the shipped codes with a clock this
// test moves, and checks what must open (SLH, PO beside POS, PO+, Enter) and what
// must not: words, scans, numbers, keys after a click, a code the role cannot open,
// and letters typed in a box.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import vm from 'node:vm';

const src = readFileSync(new URL('./shortcuts.js', import.meta.url), 'utf8');
const all = JSON.parse(readFileSync(new URL('./shortcut-codes.json', import.meta.url), 'utf8')).codes.map(c => c.code);
const cut = (from, to) => {
  const at = src.indexOf(from);
  assert.ok(at >= 0, `shortcuts.js has ${from}`);
  return src.slice(at, src.indexOf(to, at) + to.length);
};
const typer = cut('const CODE_REST', ';\n') + cut('function codeTyper(', '\n}\n');

// A page: press(keys, gap) types them gap ms apart, wait(ms) lets time pass.
function page({ closed = [], refuse = false } = {}) {
  let now = 5000, due = null;
  const opened = [];
  const isOpen = s => all.includes(s) && !closed.includes(s);
  const ctx = { setTimeout: (fn, ms) => { due = { fn, at: now + ms }; return 1; }, clearTimeout: () => { due = null; } };
  vm.runInNewContext(`${typer}\nthis.codeTyper = codeTyper;`, ctx);
  const t = ctx.codeTyper({
    starts: s => all.some(c => c.startsWith(s)), isOpen,
    longer: s => all.some(c => c.length > s.length && c.startsWith(s) && isOpen(c)),
    open: text => { if (!refuse) opened.push(text); return !refuse; },
  });
  const wait = ms => { now += ms; if (due && due.at <= now) { const { fn } = due; due = null; fn(); } };
  const press = (keys, gap = 150) => [...(Array.isArray(keys) ? keys : keys.split(''))].map(k => { wait(gap); return t.key(k, now); });
  return { opened, wait, press, stop: t.stop };
}
const after = (keys, gap, opts) => { const p = page(opts); p.press(keys, gap); p.wait(3000); return p.opened; };

test('every code opens its own screen, small letters too', () => {
  for (const c of all) assert.deepEqual(after(c), [c]);
  assert.deepEqual(after('slh'), ['SLH']);
});

test('a code that starts a longer one waits for it, and Enter does not wait', () => {
  assert.deepEqual(after('PO'), ['PO']);
  assert.deepEqual(after('POS', 400), ['POS']);
  assert.deepEqual(after('POSP', 400), ['POSP']);
  const p = page();
  p.press('PO');
  p.wait(600);
  assert.deepEqual(p.opened, []);
  assert.deepEqual(p.press(['Enter'], 10), [true]);
  assert.deepEqual(p.opened, ['PO']);
  p.wait(3000);
  assert.deepEqual(p.opened, ['PO'], 'once');
});

test('+ makes a new one, also when Shift comes slowly', () => {
  assert.deepEqual(after('PO+'), ['PO+']);
  assert.deepEqual(after(['G', 'R', 'N', 'Shift', '+'], 450), ['GRN+']);
});

test('words, numbers and scans open nothing', () => {
  for (const w of ['invoice', 'purchase order', 'po 42', 'new po', 'xpo', '8901234567890', 'BR0012-RED', 'PO/HO/26-27/00103', '+', 'polo shirt']) {
    assert.deepEqual(after(w), [], w);
    assert.deepEqual(after(w, 5), [], `${w}, scanned`);
  }
});

test('a rest starts a fresh code', () => {
  const p = page();
  p.press('xyz');
  p.wait(2000);
  p.press('SLH');
  p.wait(600);
  assert.deepEqual(p.opened, ['SLH']);
});

test('a page that freezes between two letters still gets the whole code', () => {
  const got = [], ctx = { typedCode: { stop() {}, key: (k, at) => { got.push([k, at]); return false; } }, takesText: () => false, performance: { now: () => 9000 }, scanBuf: '' };
  vm.runInNewContext(`${cut('function onKey(e) {', "scanBuf = ''; return; }\n")}}\nthis.onKey = onKey;`, ctx);
  for (const [key, timeStamp] of [['S', 5000], ['L', 5150], ['H', 5300]]) ctx.onKey({ key, timeStamp });
  assert.deepEqual(got, [['S', 5000], ['L', 5150], ['H', 5300]], 'by when each key was pressed');
});

test('another key or a click stops it, and leaves Enter alone', () => {
  for (const k of ['Escape', 'Tab', 'ArrowDown', 'Backspace', ' ']) assert.deepEqual(after(['S', 'L', 'H', k]), [], k);
  const p = page();
  p.press('SLH');
  p.stop();
  assert.deepEqual(p.press(['Enter']), [false]);
  p.wait(3000);
  assert.deepEqual(p.opened, []);
});

test('a code the role cannot open does nothing, nor holds up a shorter one', () => {
  assert.deepEqual(after('GRN', 150, { closed: ['GRN'] }), []);
  const p = page({ closed: all.filter(c => c !== 'PO' && c.startsWith('PO')) });
  p.press('PO');
  p.wait(550);
  assert.deepEqual(p.opened, ['PO']);
});

test('with a dialog over the page Enter stays the dialog\'s', () => {
  const p = page({ refuse: true });
  p.press('SLH');
  assert.deepEqual(p.press(['Enter']), [false]);
});

test('letters in a box are typing; a ticked box or a pressed button is not', () => {
  const ctx = {};
  vm.runInNewContext(`${cut('const typing = ', ';\n')}${cut('const takesText = ', ';\n')}this.f = takesText;`, ctx);
  for (const type of ['text', 'search', 'number', 'date', 'password', 'email']) assert.equal(ctx.f({ tagName: 'INPUT', type }), true, type);
  assert.equal(ctx.f({ tagName: 'TEXTAREA' }), true);
  assert.equal(ctx.f({ tagName: 'SELECT' }), true);
  assert.equal(ctx.f({ tagName: 'DIV', isContentEditable: true }), true);
  for (const type of ['checkbox', 'radio', 'button', 'submit']) assert.equal(ctx.f({ tagName: 'INPUT', type }), false, type);
  assert.equal(!!ctx.f({ tagName: 'BUTTON' }), false);
  assert.equal(!!ctx.f(null), false);
});
