// Asset Counts (646.13): start a count of one place, scan its tags blind, then
// settle what does not match. Loaded by view-assets.js (assets:counts).
const V = new URL(import.meta.url).search;
const { txnPagedSection, txnRestorePane } = await import('./txn-screen.js' + V);
const { documentSearchLink } = await import('./view-document-links.js' + V);
const esc = v => escapeHTMLText(v == null ? '' : String(v));

const COUNTING = ['Counting', 'Second count'];
const badge = s => `<span class="badge ${s === 'Closed' ? 'badge-success' : s === 'Investigating' ? 'badge-danger' : COUNTING.includes(s) ? 'badge-warning' : 'badge-secondary'}">${esc(s)}</span>`;
const url = (id, step = '') => `/api/v1/asset-counts/${encodeURIComponent(id)}${step && '/' + step}`;

async function post(path, body, title) {
  const res = await apiFetch(path, { method: 'POST', body: JSON.stringify(body || {}) });
  if (!res) return null;
  if (!res.ok) { await showApiError(res, 'Not saved.', title); return null; }
  return res.json();
}

export async function renderAssetCounts(container) {
  const res = await apiFetch('/api/v1/asset-counts');
  if (!res) return;
  if (!res.ok) { container.innerHTML = `<div class="login-error">${esc(await getErrorMessage(res, 'Could not load the counts.'))}</div>`; return; }
  const counts = await res.json();

  const form = document.createElement('div');
  form.className = 'table-panel';
  form.style.padding = '24px';
  form.innerHTML = `<form class="s-608a43">
      <div class="form-group s-50435f"><label class="form-label" for="ac-location">Location</label>
        <input type="text" id="ac-location" class="form-input" autocomplete="off"></div>
      <button type="submit" class="btn btn-primary">Start</button>
    </form>`;
  const list = document.createElement('div');
  list.className = 'table-panel';
  list.innerHTML = `<div class="table-wrapper"><table><thead><tr><th>Count</th><th>Location</th><th>Started</th><th>By</th><th>Status</th><th>To settle</th><th></th></tr></thead><tbody>
    ${counts.length ? counts.map(c => `<tr><td>${copyableCell(c.code, c.code)}</td><td>${esc(c.location)}</td><td>${esc(c.started_at)}</td><td>${esc(c.started_by)}</td>
      <td>${badge(c.status)}</td><td>${c.open || ''}</td><td><button type="button" class="action-btn" data-count-open="${esc(c.id)}">Open</button></td></tr>`).join('')
    : '<tr><td colspan="7" class="s-306094">No counts.</td></tr>'}</tbody></table></div>`;

  const forms = canDo('create', 'AssetCount') ? { new: ['New count', form] } : {};
  const section = txnPagedSection({ id: 'asset-counts', title: 'Asset Counts', count: counts.length, newLabel: 'New Count', forms, list });
  container.appendChild(section);
  txnRestorePane('asset-counts');

  attachLinkTypeahead(form.querySelector('#ac-location'), 'Location', { noSetupHint: true });
  const start = form.querySelector('form');
  start.addEventListener('submit', event => {
    event.preventDefault();
    guardAgainstDoubleSubmit(start.querySelector('button'), 'Working...', async () => {
      const made = await post('/api/v1/asset-counts', { location: form.querySelector('#ac-location').value.trim() }, 'New count');
      if (!made) return;
      window.txnShowPane('asset-counts:list');
      openCount(section, made.id);
    });
  });
  list.addEventListener('click', event => {
    const btn = event.target.closest('[data-count-open]');
    if (btn) openCount(section, btn.dataset.countOpen);
  });
}

const assetLink = f => f.asset ? documentSearchLink('Asset', f.asset, f.code) : esc(f.code);

function findingsTable(view) {
  const settle = view.status === 'Investigating';
  return `<div class="table-panel"><h2 data-css="margin:16px;font-size:16px;">${view.status === 'Second count' ? 'Look again' : 'Differences'}</h2><div class="table-wrapper"><table>
    <thead><tr><th>Asset</th><th>Tag</th><th>Name</th><th>Difference</th><th>Result</th></tr></thead><tbody>
    ${view.findings.map((f, i) => `<tr><td>${assetLink(f)}</td><td>${esc(f.tag)}</td><td>${esc(f.name)}</td><td>${esc(f.kind)}</td>
      <td>${settle && f.state === 'Open' ? `<div class="s-608a43">
          <select class="form-input" aria-label="Result" data-outcome="${i}"><option value="">Choose</option>${(f.outcomes || []).map(o => `<option>${esc(o)}</option>`).join('')}</select>
          <input type="text" class="form-input hidden" placeholder="Moved to" aria-label="Moved to" autocomplete="off" data-to="${i}">
          <input type="text" class="form-input" placeholder="Note" aria-label="Note" autocomplete="off" data-note="${i}">
          <button type="button" class="btn btn-primary btn-sm" data-decide="${i}">Save</button></div>`
      : f.state === 'Open' ? '' : esc([f.outcome || 'Found on second count', f.to_location, f.note, f.decided_by].filter(Boolean).join(' · '))}</td></tr>`).join('')}
    </tbody></table></div></div>`;
}

// Takes the place of `from`, the part of this screen now showing: screens are
// built off the page, so the container they were given is not where they sit.
async function openCount(from, id) {
  const res = await apiFetch(url(id));
  if (!res) return;
  if (!res.ok) { await showApiError(res, 'Could not open the count.', 'Asset Counts'); return; }
  const view = await res.json();
  const counting = COUNTING.includes(view.status);
  const scans = view.scans || [];
  const screen = document.createElement('div');
  screen.id = 'asset-count';
  screen.innerHTML = `<div class="txn-bar"><div class="txn-titlebox"><h1 class="page-title txn-title">${esc(view.code)}</h1>${badge(view.status)}</div>
      <button type="button" class="btn btn-outline" data-back>Back</button>
      ${counting ? '<button type="button" class="btn btn-outline" data-cancel>Cancel count</button><button type="button" class="btn btn-primary" data-finish>Finish</button>' : ''}</div>
    <div class="s-623b5e">${esc([view.location, view.started_at, view.started_by, view.reason].filter(Boolean).join(' · '))}</div>
    ${counting ? `<div class="table-panel" data-css="padding:24px;margin-bottom:24px;"><form class="s-608a43" data-scan>
      <div class="form-group s-50435f"><label class="form-label" for="ac-code">Scan tag</label>
        <input type="text" id="ac-code" class="form-input" autocomplete="off"></div>
      <button type="submit" class="btn btn-primary">Add</button><div data-scan-note role="status" aria-live="polite"></div></form></div>` : ''}
    ${(view.findings || []).length ? findingsTable(view) : ''}
    ${counting ? `<div class="table-panel"><h2 data-css="margin:16px;font-size:16px;">My scans (<span data-scan-count>${scans.length}</span>)</h2><div class="table-wrapper"><table>
      <thead><tr><th>Tag</th><th>Name</th><th></th></tr></thead><tbody data-scans></tbody></table></div></div>` : ''}
    ${view.status === 'Closed' && !(view.findings || []).length ? '<div class="table-panel"><p class="text-muted">All matched.</p></div>' : ''}`;
  if (!from.isConnected) return; // moved to another screen meanwhile
  from.replaceWith(screen);

  screen.querySelector('[data-back]').addEventListener('click', () => { const place = document.createElement('div'); screen.replaceWith(place); renderAssetCounts(place); });
  const again = () => openCount(screen, id);

  if (counting) {
    const box = screen.querySelector('#ac-code'), note = screen.querySelector('[data-scan-note]'), body = screen.querySelector('[data-scans]');
    const rowHTML = s => `<tr><td>${esc(s.code)}</td><td>${s.known ? esc(s.name) : 'Not on the register'}</td><td>${s.again ? '<span class="badge badge-warning">Scanned before</span>' : ''}</td></tr>`;
    body.innerHTML = scans.map(rowHTML).join('');
    // One scan at a time, in order: a fast scanner never loses a tag.
    let queue = Promise.resolve();
    const send = async code => {
      const r = await apiFetch(url(id, 'scan'), { method: 'POST', body: JSON.stringify({ code }) });
      if (!r || !r.ok) { note.className = 'login-error'; note.textContent = `${code}: ${r ? await getErrorMessage(r, 'Not recorded.') : 'Not recorded.'}`; return; }
      const s = await r.json();
      note.className = '';
      note.textContent = `${s.code}${s.again ? ' scanned before' : ' added'}`;
      body.insertAdjacentHTML('afterbegin', rowHTML(s));
      screen.querySelector('[data-scan-count]').textContent = body.children.length;
    };
    screen.querySelector('[data-scan]').addEventListener('submit', event => {
      event.preventDefault();
      const code = box.value.trim();
      box.value = '';
      box.focus();
      if (code) queue = queue.then(() => send(code)).catch(() => { note.className = 'login-error'; note.textContent = `${code}: Not recorded.`; });
    });
    const finish = screen.querySelector('[data-finish]');
    finish.addEventListener('click', () => guardAgainstDoubleSubmit(finish, 'Working...', async () => {
      await queue;
      if (!await showCustomConfirm(body.children.length ? 'Has everyone finished scanning?' : 'You scanned nothing. Finish?', 'Finish count')) return;
      const done = await post(url(id, 'finish'), {}, 'Finish count');
      if (!done) return;
      showToast(done.status === 'Closed' ? 'All matched.' : done.status, { variant: done.status === 'Closed' ? 'success' : 'warning' });
      await again();
    }));
    screen.querySelector('[data-cancel]').addEventListener('click', async () => {
      const reason = await showCustomPrompt('Reason', '', 'Cancel count');
      if (reason && String(reason).trim() && await post(url(id, 'cancel'), { reason }, 'Cancel count')) await again();
    });
    box.focus();
    return;
  }

  screen.querySelectorAll('[data-to]').forEach(el => attachLinkTypeahead(el, 'Location', { noSetupHint: true }));
  screen.addEventListener('change', event => {
    const i = event.target.dataset.outcome;
    if (i !== undefined) screen.querySelector(`[data-to="${i}"]`).classList.toggle('hidden', event.target.value !== 'Moved');
  });
  screen.addEventListener('click', event => {
    const btn = event.target.closest('[data-decide]');
    if (!btn) return;
    const i = btn.dataset.decide, get = name => screen.querySelector(`[data-${name}="${i}"]`).value.trim();
    guardAgainstDoubleSubmit(btn, 'Working...', async () => {
      const outcome = get('outcome');
      const done = await post(url(id, 'decide'), { key: view.findings[i].key, outcome, note: get('note'), to_location: outcome === 'Moved' ? get('to') : '' }, 'Result');
      if (done) await again();
    });
  });
}
