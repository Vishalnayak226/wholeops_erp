// Ask 625: POS > Bulk Billing. Many till bills from one Excel file. The list
// of past files comes first; a file opens as its own page: checked, then
// billed on the server one bill after another, some seconds apart. Before
// billing it asks whether to print. Closing the page stops neither the check
// nor the billing. Server: internal/server/pos_bulk_bills.go.

const V = new URL(import.meta.url).search;
const API = '/api/v1/pos/bulk-bills';
const SCREEN = 'pbb-screen';
const esc = (s) => window.escapeHTMLText(s == null ? '' : String(s));
const money = (v) => (typeof window.formatMoney === 'function' ? window.formatMoney(Number(v) || 0) : (Number(v) || 0).toFixed(2));

const STATES = {
  ready: ['badge-secondary', 'Not billed'],
  problem: ['badge-danger', 'Problem'],
  already: ['badge-secondary', 'Already billed'],
  billed: ['badge-success', 'Billed'],
  approval: ['badge-warning', 'Approval'],
  failed: ['badge-danger', 'Failed']
};
const FIRST = ['failed', 'problem', 'approval']; // what needs someone comes first

let checkId = '';
let runId = '';
let followed = ''; // the run this page saw billing: it prints when that one ends
let timer = null;
let store = '';

const badge = ([cls, text]) => `<span class="badge ${cls}">${esc(text)}</span>`;
const runBadge = (s) => badge([s === 'Completed' ? 'badge-success' : s === 'Running' ? 'badge-secondary' : 'badge-warning', s === 'Running' ? 'Billing' : s || '']);
const plural = (n, one) => `${n} ${one}${n === 1 ? '' : 's'}`;

// Bills are seconds apart, so their time shows seconds.
export function billTime(ts) {
  const d = new Date(ts);
  if (!ts || isNaN(d)) return '';
  return `${window.formatDateTime(d)}:${String(d.getSeconds()).padStart(2, '0')}`;
}

// howLong is the wait for n bills gap seconds apart, in a few words. The gap
// starts when a bill is made, and making one takes about half a second.
export function howLong(n, gap) {
  const s = Math.max(1, Math.round(Math.max(0, n - 1) * gap + n / 2));
  if (s < 60) return `about ${s} sec`;
  const m = Math.round(s / 60);
  return m < 60 ? `about ${m} min` : `about ${Math.floor(m / 60)} h ${m % 60} min`;
}

// inOrder puts the bills that need someone first, the rest as in the file.
export function inOrder(bills) {
  const rank = (b) => (FIRST.includes(b.state) ? FIRST.indexOf(b.state) : FIRST.length);
  return bills.map((b, i) => [b, i]).sort((a, b) => rank(a[0]) - rank(b[0]) || a[1] - b[1]).map(([b]) => b);
}

export async function renderBulkBillsView(container) {
  const { txnPageTitle, txnRestorePane, txnPageOf, sessionStore } = await import('./txn-screen.js' + V);
  store = sessionStore();
  container.innerHTML = `
    <div id="${SCREEN}" class="txn-paged txn-on-landing" data-landing="list">
      <div class="page-section-bar">
        ${txnPageTitle({ screen: SCREEN, title: 'Bulk Billing', page: '<span id="pbb-page-title"></span>', count: '', landing: 'list' })}
        <span class="page-section-actions txn-landing-only">
          <button type="button" class="btn btn-outline" data-pbb="template">Download template</button>
          <label class="btn btn-primary s-a633c1">Upload
            <input type="file" hidden id="pbb-file" accept=".xlsx,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet">
          </label>
        </span>
      </div>
      <div data-pane="list">
        <div class="table-panel s-987eb2">
          <table>
            <thead><tr><th>When</th><th>File</th><th>Store</th><th>By</th><th class="s-30489c">Billed</th><th class="s-30489c">Amount</th><th class="s-30489c">Problems</th><th>Status</th></tr></thead>
            <tbody id="pbb-rows"><tr><td colspan="8" class="text-muted">Loading…</td></tr></tbody>
          </table>
        </div>
      </div>
      <div data-pane="bills" class="hidden"><div id="pbb-bills"></div></div>
    </div>`;
  const screen = container.querySelector(`#${SCREEN}`);
  screen.querySelector('#pbb-file').addEventListener('change', (e) => {
    const file = e.target.files && e.target.files[0];
    e.target.value = '';
    if (file) upload(file);
  });
  screen.addEventListener('click', onClick);
  txnRestorePane(SCREEN);
  if (txnPageOf(SCREEN, 'list') === 'bills') {
    if (runId) { followRun(); return; }
    if (checkId) { followCheck(); return; }
    window.txnShowPane(`${SCREEN}:list`);
  }
  await loadRuns();
}

function onClick(e) {
  const tr = e.target.closest('tr[data-pbb-run]');
  if (tr) { runId = tr.dataset.pbbRun; checkId = ''; window.txnShowPane(`${SCREEN}:bills`); followRun(); return; }
  if (e.target.closest('.txn-crumb')) { later(null); loadRuns(); return; }
  const btn = e.target.closest('[data-pbb]');
  if (!btn || btn.disabled) return;
  const act = { template: downloadTemplate, bill: startBilling, stop: stopRun, again: continueRun, print: () => printRun(btn) }[btn.dataset.pbb];
  if (act) act(btn);
}

function later(fn, ms) {
  clearTimeout(timer);
  timer = fn ? setTimeout(fn, ms) : null;
}

const billsBox = () => document.getElementById('pbb-bills');
function setTitle(text) {
  const el = document.getElementById('pbb-page-title');
  if (el) el.textContent = text || '';
}
function showError(text) {
  const box = billsBox();
  if (box) box.innerHTML = `<div class="s-b9cceb" role="alert">${esc(text)}</div>`;
}

async function loadRuns() {
  const body = document.getElementById('pbb-rows');
  if (!body) return;
  const res = await window.apiFetch(API);
  if (!res || !res.ok) {
    body.innerHTML = '<tr><td colspan="8" class="text-muted">The files could not be loaded.</td></tr>';
    return;
  }
  const runs = ((await res.json()) || {}).runs || [];
  const count = document.querySelector(`#${SCREEN} .txn-count`);
  if (count) count.textContent = runs.length;
  body.innerHTML = runs.length ? runs.map(r => {
    const t = r.totals || {};
    return `<tr data-pbb-run="${esc(r.id)}" class="s-74fa97">
      <td class="s-1cd2ee">${esc(window.formatDateTime(r.started_at))}</td><td>${esc(r.file_name)}</td><td>${esc(r.store)}</td><td>${esc(r.by)}</td>
      <td class="s-30489c">${esc(t.billed || 0)}</td><td class="s-30489c">${esc(money(t.billed_amount))}</td>
      <td class="s-30489c">${esc((t.problems || 0) + (t.failed || 0))}</td><td>${runBadge(r.status)}</td></tr>`;
  }).join('') : '<tr><td colspan="8" class="text-muted">No files yet.</td></tr>';
}

async function downloadTemplate(btn) {
  if (!store) { await window.showCustomAlert('Choose a store first.', 'Bulk Billing'); return; }
  btn.disabled = true;
  const res = await window.apiFetch(`${API}/template?store=${encodeURIComponent(store)}`, { timeoutMs: 60000 });
  btn.disabled = false;
  if (!res) return;
  if (!res.ok) { await window.showApiError(res, 'The template could not be made.'); return; }
  const url = URL.createObjectURL(await res.blob());
  const a = document.createElement('a');
  a.href = url;
  a.download = `bulk-billing-${store}.xlsx`;
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

// --- check -------------------------------------------------------------------

async function upload(file) {
  if (file.size > 8 * 1024 * 1024) { await window.showCustomAlert('The file is over 8 MB.', 'Bulk Billing'); return; }
  const fd = new FormData();
  fd.append('file', file, file.name);
  await beginCheck(() => window.apiUpload(`${API}/check`, fd), file.name);
}

function continueRun() {
  const id = runId;
  return beginCheck(() => window.apiFetch(`${API}/${encodeURIComponent(id)}/check`, { method: 'POST', body: '{}' }), '');
}

async function beginCheck(send, name) {
  later(null);
  window.txnShowPane(`${SCREEN}:bills`);
  setTitle(name);
  const box = billsBox();
  if (box) box.innerHTML = '<p class="text-muted">Reading…</p>';
  const res = await send();
  if (!res) { showError('No connection. Try again.'); return; }
  if (!res.ok) { showError(await window.getErrorMessage(res, 'The file could not be read.')); return; }
  checkId = (await res.json()).check_id;
  runId = '';
  followCheck();
}

async function followCheck() {
  const id = checkId;
  const res = await window.apiFetch(`${API}/check/${encodeURIComponent(id)}`);
  const box = billsBox();
  if (!box || id !== checkId) return;
  if (!res) { later(followCheck, 3000); return; }
  if (!res.ok) { checkId = ''; showError(await window.getErrorMessage(res, 'Upload the file again.')); return; }
  const c = await res.json();
  setTitle(c.file_name);
  if (c.error) { checkId = ''; showError(c.error); return; }
  if (!c.finished) {
    box.innerHTML = progressLine('Checking', c.done, c.total);
    later(followCheck, 1000);
    return;
  }
  const t = c.totals;
  box.innerHTML = `
    ${facts([['Store', esc(c.store)], ['Bills', t.bills], ['To bill', t.ready], ['Amount', esc(money(t.ready_amount))],
      ['New customers', t.new_customers], ['Already billed', t.already], ['Problems', t.problems], ['Approval', t.approval]])}
    ${!t.ready ? `<p id="pbb-none">${t.already ? 'Nothing to bill. For new bills, download a new template.' : 'Nothing to bill.'}</p>` : `<div class="s-8ed0b3 s-6075cf">
      <label for="pbb-gap">Seconds between bills</label>
      <input type="number" id="pbb-gap" class="form-input s-0a9e77" min="1" max="60" step="1" value="2">
      <button type="button" class="btn btn-primary" data-pbb="bill">Bill ${t.ready}</button>
    </div>`}
    ${billsTable(c.bills)}`;
  box.dataset.ready = t.ready;
  box.dataset.amount = t.ready_amount;
  box.dataset.belowCost = t.below_cost || 0;
}

// --- billing -----------------------------------------------------------------

async function startBilling(btn) {
  const box = billsBox();
  const gapEl = document.getElementById('pbb-gap');
  const gap = Number(gapEl.value);
  if (!Number.isInteger(gap) || gap < 1 || gap > 60) { gapEl.focus(); window.showToast('Seconds between bills is 1 to 60.', { variant: 'warning' }); return; }
  const n = Number(box.dataset.ready);
  const below = Number(box.dataset.belowCost);
  const ask = document.createElement('div');
  ask.innerHTML = `<p>${esc(money(box.dataset.amount))} · ${esc(howLong(n, gap))}${below ? ` · ${esc(below)} below cost` : ''}</p>
    <p><b>Print the bills?</b></p>
    <div class="s-e5b6bb">
      <label><input type="radio" name="pbb-print" value="no" checked> No</label>
      <label><input type="radio" name="pbb-print" value="yes"> Yes, when done</label>
    </div>`;
  if (!await window.showCustomConfirm(ask, `Bill ${plural(n, 'bill')}?`)) return;
  const print = ask.querySelector('input[value="yes"]').checked;
  btn.disabled = true;
  const res = await window.apiFetch(API, { method: 'POST', body: JSON.stringify({ check_id: checkId, gap_seconds: gap, print, below_cost_ok: below > 0 }) });
  btn.disabled = false;
  if (!res) return;
  if (!res.ok) { await window.showApiError(res, 'Billing did not start.'); return; }
  runId = (await res.json()).run_id;
  checkId = '';
  followRun();
}

async function followRun() {
  const id = runId;
  const res = await window.apiFetch(`${API}/${encodeURIComponent(id)}`);
  const box = billsBox();
  if (!box || id !== runId) return;
  if (!res) { later(followRun, 5000); return; }
  if (!res.ok) { showError(await window.getErrorMessage(res, 'The file could not be opened.')); return; }
  const r = await res.json();
  const t = r.totals || {};
  const live = r.status === 'Running';
  const rest = !live && ['Stopped', 'Interrupted', 'Failed'].includes(r.status);
  setTitle(r.file_name);
  box.innerHTML = `
    ${facts([['Status', runBadge(r.status)], ['Store', esc(r.store)], ['By', esc(r.by)], ['Billed', `${t.billed || 0} / ${(t.bills || 0) - (t.already || 0) - (t.problems || 0)}`],
      ['Amount', esc(money(t.billed_amount))], ['Approval', t.approval], ['Failed', t.failed], ['Problems', t.problems], ['Already billed', t.already], ['Note', esc(r.message)]])}
    ${live ? progressLine('Billing', r.progress_done, t.bills) : ''}
    <div class="s-8ed0b3 s-6075cf">
      ${live ? '<button type="button" class="btn btn-outline" data-pbb="stop">Stop</button>' : ''}
      ${rest ? '<button type="button" class="btn btn-primary" data-pbb="again">Continue</button>' : ''}
      ${!live && toPrint(r).length ? `<button type="button" class="btn btn-outline" data-pbb="print">Print ${plural(toPrint(r).length, 'bill')}</button>` : ''}
    </div>
    ${billsTable(r.bills || [], live)}`;
  finishedRun = live ? null : r;
  if (live) { followed = id; later(followRun, 2000); return; }
  later(null);
  if (followed === id) {
    followed = '';
    if (r.print && toPrint(r).length) await printRun(box.querySelector('[data-pbb="print"]'));
  }
}

async function stopRun(btn) {
  btn.disabled = true;
  btn.textContent = 'Stopping…';
  const res = await window.apiFetch(`${API}/${encodeURIComponent(runId)}/stop`, { method: 'POST', body: '{}' });
  if (res && !res.ok && res.status !== 404) await window.showApiError(res, 'It did not stop.');
  later(followRun, 500);
}

// --- print -------------------------------------------------------------------

let finishedRun = null;
let printed = { run: '', carts: new Set() }; // what this page printed of a run
const toPrint = (r) => (r.bills || []).filter(b => b.state === 'billed');

// printRun prints the run's bills as the till prints them. Stopped half way (a
// printer out of paper), the button prints the rest.
async function printRun(btn) {
  if (!finishedRun) return;
  if (printed.run !== finishedRun.id) printed = { run: finishedRun.id, carts: new Set() };
  const all = toPrint(finishedRun).map(b => b.cart);
  const rest = () => { const c = all.filter(x => !printed.carts.has(x)); return c.length ? c : all; };
  const carts = rest();
  if (btn) btn.disabled = true;
  try {
    const docs = await import('./trade-docs.js' + V);
    const r = await docs.printTillBills(carts, n => { if (btn) btn.textContent = `Printing ${n} / ${carts.length}`; });
    r.done.forEach(c => printed.carts.add(c));
    if (r.left.length) window.showToast(`${plural(r.left.length, 'bill')} not printed: use Reprint.`, { variant: 'warning' });
  } finally {
    if (btn) { btn.disabled = false; btn.textContent = `Print ${plural(rest().length, 'bill')}`; }
  }
}

// --- parts -------------------------------------------------------------------

function facts(list) {
  return `<div class="table-panel s-d4fd04">${list.filter(([, v]) => v !== '' && v != null && v !== 0)
    .map(([label, v]) => `<div><div class="text-muted s-11fcdc">${label}</div><div>${v}</div></div>`).join('')}</div>`;
}

function progressLine(word, done, total) {
  return `<div class="task-row s-6075cf"><p>${word} ${esc(done || 0)} / ${esc(total || 0)}</p><progress max="${Number(total) || 1}" value="${Number(done) || 0}"></progress></div>`;
}

function billsTable(bills, live = false) {
  if (!bills.length) return live ? '' : '<p class="text-muted">No bills.</p>';
  const rows = live ? bills : inOrder(bills);
  return `<div class="table-panel s-6075cf"><table>
    <thead><tr><th>Bill No</th><th>Customer</th><th>Payment</th><th class="s-30489c">Qty</th><th class="s-30489c">Total</th><th>Bill</th><th>Time</th><th>Status</th><th>Note</th></tr></thead>
    <tbody>${rows.map(b => `<tr>
      <td>${esc(b.no) || `<span class="text-muted">Row ${esc(b.row)}</span>`}</td><td>${esc(b.customer)}</td><td>${esc(b.payment)}</td>
      <td class="s-30489c">${esc(b.qty)}</td><td class="s-30489c">${b.total ? esc(money(b.total)) : ''}</td>
      <td class="s-1cd2ee">${esc(b.bill_number)}</td><td class="s-1cd2ee">${esc(billTime(b.billed_at))}</td>
      <td>${badge(STATES[b.state] || ['badge-secondary', b.state])}</td><td>${esc(b.message)}</td></tr>`).join('')}</tbody>
  </table></div>`;
}
