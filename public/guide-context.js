// Where the person is (item 648.1): the screen that is open and its module, the
// record they opened or pointed at, and the box they were last in. Guide reads
// it to put what fits here first and to know what "this" means. Reads only: a
// number seen on the screen counts as a record once the ERP says it is one
// this person may open.

const NUMBER = /(?<![\w/-])[A-Za-z]{1,12}(?:[/-][A-Za-z0-9]+){1,6}(?![\w/-])/g;
/** What looks like record numbers in a text, in order, each once. */
export const numbersIn = text => [...new Set((String(text || '').match(NUMBER) || []).filter(n => /\d/.test(n)))];

const view = () => document.getElementById('view-root');
const shown = el => !!el && el.offsetParent !== null;
const words = el => (el ? el.innerText || el.textContent || '' : '');

let pointed = null; // { view, numbers }: the list row last pressed
let field = null;   // the box last used on the screen

/** Follows the row and the box in use. Called once. */
export function watchScreen() {
  const root = document.getElementById('app-root') || document.body;
  root.addEventListener('pointerdown', e => {
    const row = e.target.closest?.('#view-root tbody tr, #view-root [data-row], #view-root .record-card');
    if (!row) return;
    const numbers = numbersIn(words(row));
    if (numbers.length) pointed = { view: currentView, numbers };
  }, true);
  document.addEventListener('focusin', e => {
    if (e.target.matches?.('input, select, textarea') && !e.target.closest('.guide-dock, .guide-panel, .app-header')) field = e.target;
  });
}
export const forget = () => { pointed = null; field = null; };

/** The box last used, while it is still on the screen. */
export const lastField = () => (field && field.isConnected && shown(field) ? field : null);
export function fieldLabel(el) {
  const own = el.id && document.querySelector(`label[for="${CSS.escape(el.id)}"]`);
  return words(own || el.closest('.form-group')?.querySelector('label')).replace(/[*:]\s*$/, '').replace(/\s+/g, ' ').trim() || el.getAttribute('aria-label') || el.placeholder || '';
}

/** The open screen: { view, menu, label, module, doctype }. */
export function here() {
  const active = document.querySelector('#app-sidebar .submenu-item.active, #app-sidebar .menu-item.active:not(.menu-item-group)');
  const name = el => (el ? (el.querySelector('span') || el).textContent.replace(/\s+/g, ' ').trim() : '');
  const dialog = topDialog();
  return { view: currentView, menu: active?.id || '', label: name(active), module: name(active?.closest('.has-flyout')?.querySelector('.menu-item-group')),
    doctype: currentView === 'doctype-table' ? currentDoctype || '' : '', dialog: dialog ? words(dialog.querySelector('h1, h2, h3')).trim() : '' };
}
function topDialog() {
  const open = [...document.querySelectorAll('.modal-overlay.open, [role=dialog], dialog[open]')].filter(el => !el.closest('.guide-dock') && (shown(el) || el.matches('.modal-overlay.open')) && el.id !== 'guide-dock');
  return open[open.length - 1] || null;
}

/**
 * The record "this" means: { doctype, id, no }, or null. In this order: the open
 * dialog, the screen's address, the row last pressed, the screen's heading, then
 * `saved`, the record saved last. find(number) asks the ERP what it is.
 */
export async function openRecord(find, saved = '') {
  const dialog = topDialog(), q = decodeURIComponent((location.hash.split('?')[1] || '').replace(/\+/g, ' '));
  const heads = part => (part ? [...part.querySelectorAll('h1, h2, h3, .page-title, [data-doc-id]')].filter(shown).slice(0, 6).map(h => `${h.dataset.docId || ''} ${words(h)}`).join(' ') : '');
  const from = [dialog && heads(dialog), q, pointed && pointed.view === currentView ? pointed.numbers.join(' ') : '', heads(view()), saved];
  let asked = 0;
  for (const text of from) {
    for (const no of numbersIn(text)) {
      if (asked++ >= 5) return null;
      const got = await find(no);
      if (got) return { doctype: got.doctype, id: got.id, no };
    }
  }
  return null;
}
/** The numbers of the first records on the open list, one a row. */
export function listed(most = 6) {
  const out = [];
  for (const row of view()?.querySelectorAll('tbody tr, .record-card') || []) {
    const no = shown(row) && numbersIn(words(row))[0];
    if (no && !out.includes(no)) out.push(no);
    if (out.length >= most) break;
  }
  return out;
}
