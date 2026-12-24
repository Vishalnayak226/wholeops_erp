// Guide's hands (items 555.1, 555.2): opens a screen, finds a record's row,
// presses a button by its words and fills boxes by their labels - the presses
// a person would make, so every right, check, confirmation and approval stays
// the screen's own. A button that is not there for this person is said to be
// missing, never worked around. view-guide.js decides what to press.

const V = new URL(import.meta.url).search;
const { knowledge } = await import('./guide-know.js' + V);
const root = () => document.getElementById('view-root');
const tidy = s => String(s || '').replace(/\s+/g, ' ').trim();
const same = s => tidy(s).toLowerCase().replace(/^[^a-z0-9]+|[^a-z0-9)]+$/g, '').replace(/\s*\(?\d+\)?$/, '');
const shown = el => !!el && el.offsetParent !== null;

/** Waits for f() to give something, at most ms. */
export async function until(f, ms = 6000) {
  const end = performance.now() + ms;
  for (;;) {
    const got = f();
    if (got) return got;
    if (performance.now() > end) return null;
    await new Promise(r => setTimeout(r, 80));
  }
}
const idle = () => root() && root().getAttribute('aria-busy') !== 'true';
// The screen has stopped redrawing: nothing in it changed for a moment.
async function still(ms = 5000) {
  const el = root(), end = performance.now() + ms;
  let at = performance.now();
  const seen = new MutationObserver(() => { at = performance.now(); });
  seen.observe(el, { childList: true, subtree: true });
  while (performance.now() < end && (performance.now() - at < 260 || !idle())) await new Promise(r => setTimeout(r, 60));
  seen.disconnect();
}

// Its words; an icon's title or spoken name; a menu line without its effect line.
const nameOfButton = el => tidy(el.querySelector('.row-menu-effect') ? [...el.childNodes].filter(n => n.nodeType === 3).map(n => n.textContent).join(' ') : el.value || el.textContent) || tidy(el.title) || tidy(el.getAttribute('aria-label'));
/** The buttons in a part of the page, a row's "..." menu too. */
export function buttonsIn(part) {
  if (!part) return [];
  return [...part.querySelectorAll('button, a.btn, a[data-act], [role=menuitem], input[type=submit]')]
    .filter(b => (shown(b) || b.closest('.row-menu')) && !b.matches('.row-menu-btn, .copy-chip') && !b.closest('.sc-keys, .guide-strip'))
    .map(el => ({ el, label: nameOfButton(el), off: el.disabled || el.getAttribute('aria-disabled') === 'true' }))
    .filter(b => b.label && b.label.length < 60);
}

// What people say for a button that says it another way.
const VERBS = { send: 'email whatsapp share', cancel: 'void', void: 'cancel', edit: 'amend change', change: 'edit amend', amend: 'edit', copy: 'duplicate', duplicate: 'copy', remove: 'delete',
  dispatch: 'ship', ship: 'dispatch', pay: 'settle', settle: 'pay', complete: 'finish done close', finish: 'complete', close: 'complete', hold: 'block', block: 'hold', open: 'view', view: 'open', submit: 'approval' };
// 604.3: an action inside a dialog that a row button opens. Guide opens it and
// brings the person to the action; the reason and the press stay theirs. The
// row's Close or Cancel is never taken for it: Cancel ends the whole order.
const INSIDE = { PurchaseOrder: { 'short close': { opens: 'Balance', dialog: '#po-balance-dialog', button: '#po-sc-btn', first: '#po-sc-reason' } } };
const insideOf = (doctype, verb) => INSIDE[doctype]?.[same(verb).replace(/^short[ -]?close$/, 'short close')] || null;
async function openInside(step, b) {
  b.el.click();
  const box = await until(() => document.querySelector(step.dialog), 8000);
  if (!box) return { ok: true, inside: 'missing' };
  const go = box.querySelector(step.button);
  if (!go) return { ok: true, inside: 'missing' };
  (box.querySelector(step.first) || go).focus();
  go.scrollIntoView?.({ block: 'center' });
  return { ok: true, inside: 'ready' };
}
/** The button a verb means, among these; null when none does. */
export function pickButton(list, verb) {
  const exact = list.find(b => same(b.label) === same(verb));
  if (exact) return exact;
  const ask = v => knowledge(list.map(b => ({ label: b.label, b }))).search(v, { limit: 1, min: 0.62 })[0]?.entry.b;
  const hit = ask(verb);
  if (hit) return hit;
  for (const w of (VERBS[same(verb)] || '').split(' ').filter(Boolean)) { const b = list.find(x => same(x.label).split(/\W+/)[0] === w); if (b) return b; }
  return null;
}

/** Opens a sidebar screen (and a tab in it) and waits for it to be drawn. */
export async function openScreen(menuId, tab = '') {
  const el = document.getElementById(menuId);
  if (!el || el.closest('.perm-hidden, .module-hidden')) return false;
  window.closeSubmenus?.();
  el.click();
  await until(() => currentView !== 'guide' && idle(), 8000);
  await still();
  if (!tab) return true;
  const t = await until(() => [...root().querySelectorAll('[role=tab], [data-tab], button[class*="-tab"], a[class*="-tab"], .tab, .tabs > *')].find(x => shown(x) && same(x.textContent) === same(tab)), 4000);
  if (!t) return false;
  t.click();
  await still();
  return true;
}

/** Presses a screen's button by its words. 'done', 'off' or 'missing'. */
export async function pressOn({ menu, tab, label }) {
  if (!await openScreen(menu, tab)) return 'missing';
  const b = await until(() => buttonsIn(root()).find(x => same(x.label) === same(label)), 3000);
  if (!b) return 'missing';
  if (b.off) return 'off';
  b.el.click();
  return 'done';
}

const esc = s => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
// A row's words with a gap between cells: textContent runs "C00001" into "Asha".
function wordsIn(el) {
  const walk = document.createTreeWalker(el, NodeFilter.SHOW_TEXT), out = [];
  while (walk.nextNode()) out.push(walk.currentNode.data);
  return tidy(out.join(' '));
}
function rowWith(names) {
  const rows = [...root().querySelectorAll('tbody tr, [data-row], .list-row, .record-card, li')].filter(shown);
  for (const n of names.filter(Boolean)) {
    const re = new RegExp(`(?:^|[^A-Za-z0-9/-])${esc(String(n))}(?![A-Za-z0-9/-])`, 'i');
    const hit = rows.find(r => re.test(wordsIn(r)));
    if (hit) return hit;
  }
  return null;
}
async function searchList(text) {
  const q = [...root().querySelectorAll('[data-txl-q], #doc-table-search, #doc-search-input, input[type=search]')].find(shown);
  if (!q) return false;
  q.value = text;
  for (const e of [new Event('input', { bubbles: true }), new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }), new Event('search', { bubbles: true })]) if (q.isConnected) q.dispatchEvent(e);
  await still(4000);
  return true;
}
/** The row of one record on the screen that is open, searched for when it is not on this page. */
export async function findRow(names) {
  let row = rowWith(names);
  if (!row && await searchList(names.find(Boolean))) row = await until(() => rowWith(names), 3000);
  return row;
}

/**
 * Does one action on one record: its own screen first, then its record list.
 * { ok }, or { has: [buttons it does have], opened } when the action is not offered.
 */
export async function actOn({ doctype, menu, names, verb }) {
  let has = [], opened = false;
  const step = insideOf(doctype, verb);
  for (const where of menu ? ['own', 'list'] : ['list']) {
    const there = where === 'own' ? await openScreen(menu)
      : await window.navigateToDeepLink({ kind: 'setup', doctype, search: names.find(Boolean) });
    if (!there) continue;
    if (where === 'list') await still();
    let row = await findRow(names);
    if (!row) continue;
    opened = true;
    let list = buttonsIn(row);
    let b = step ? list.find(x => same(x.label) === same(step.opens)) : pickButton(list, verb);
    if (!b && !step) {
      // Some actions sit on the record's own page: open it and look there.
      const before = new Set(buttonsIn(document.body).map(x => x.el));
      const link = [...row.querySelectorAll('a, button.link, [data-open]')].find(x => shown(x) && names.some(n => n && x.textContent.includes(n)));
      if (link) {
        link.click();
        await until(() => buttonsIn(document.body).some(x => !before.has(x.el)), 2500);
        await still(2500);
        const fresh = buttonsIn(document.body).filter(x => !before.has(x.el));
        b = pickButton(fresh, verb);
        list = list.concat(fresh);
      }
    }
    if (b && !b.off && step) return openInside(step, b);
    if (b && !b.off) { b.el.click(); return { ok: true }; }
    if (b) return { off: b.label, why: b.el.title || '', has: [], opened };
    has = has.concat(list.filter(x => !x.off && !has.some(y => same(y.label) === same(x.label))));
  }
  return { has, opened };
}

// --- Boxes ------------------------------------------------------------------------

const labelOf = el => tidy((el.id && document.querySelector(`label[for="${CSS.escape(el.id)}"]`)?.textContent) || el.closest('.form-group')?.querySelector('label')?.textContent || el.getAttribute('aria-label') || el.placeholder);
/** The boxes of a form as fields { name, label, type, options, link, el }. */
export function boxes(part) {
  return [...part.querySelectorAll('input, select, textarea')]
    .filter(el => shown(el) && !el.disabled && !el.readOnly && !/^(?:hidden|search|file|button|submit|reset|password)$/.test(el.type) && !el.closest('tbody'))
    .map(el => ({ el, name: el.name || el.id, label: labelOf(el), link: el.dataset.linkDoctype || '', type: el.tagName === 'SELECT' ? 'select' : el.dataset.linkDoctype ? 'link' : el.type === 'checkbox' ? 'check' : el.type,
      options: el.tagName === 'SELECT' ? [...el.options].map(o => tidy(o.textContent)).filter(Boolean) : [] }))
    .filter(f => f.label);
}
/** Puts a value in a box the way typing it would. */
export function setBox(el, value) {
  if (el.type === 'checkbox') { if (el.checked !== !!value) el.click(); return true; }
  if (el.tagName === 'SELECT') {
    const o = [...el.options].find(x => x.value === String(value) || tidy(x.textContent).toLowerCase() === String(value).toLowerCase());
    if (!o) return false;
    el.value = o.value;
  } else el.value = String(value);
  el.dispatchEvent(new Event('input', { bubbles: true }));
  el.dispatchEvent(new Event('change', { bubbles: true }));
  const mark = el.closest('.form-group') || el;
  mark.classList.add('guide-filled');
  setTimeout(() => mark.classList.remove('guide-filled'), 6000);
  return true;
}

// --- The strip ---------------------------------------------------------------------

/** A line at the foot of any screen: what Guide says there, and buttons. */
export function strip(text, acts = [], { onClose } = {}) {
  let el = document.querySelector('.guide-strip');
  if (!el) {
    el = document.createElement('div');
    el.className = 'guide-strip';
    el.setAttribute('role', 'status');
    document.body.appendChild(el);
  }
  const line = document.createElement('span');
  line.textContent = text;
  const close = document.createElement('button');
  close.type = 'button'; close.className = 'guide-strip-x'; close.textContent = '×'; close.setAttribute('aria-label', 'Close');
  close.addEventListener('click', () => { el.remove(); onClose?.(); });
  el.replaceChildren(line, ...acts.map(a => {
    const b = document.createElement('button');
    b.type = 'button'; b.className = `btn btn-sm ${a.primary ? 'btn-primary' : 'btn-outline'}`; b.textContent = a.label;
    b.addEventListener('click', () => { el.remove(); a.run(); });
    return b;
  }), close);
  return el;
}
export const stripOff = () => document.querySelector('.guide-strip')?.remove();
