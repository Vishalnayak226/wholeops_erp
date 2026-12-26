// Asset tags and Asset Lookup (646.12): print or replace the tag on store
// equipment, and find what a scanned code belongs to. Loaded by view-assets.js.
const V = new URL(import.meta.url).search;
const { documentSearchLink } = await import('./view-document-links.js' + V);
const esc = v => escapeHTMLText(v == null ? '' : String(v));

// printSheet prints one label a tag through the app's own label sheet.
function printSheet(labels) {
  const area = document.getElementById('sticker-print-area');
  area.innerHTML = labels.map(l => `
    <div class="sticker-label">
      <div class="sticker-name">${esc(l.name)}</div>
      <div class="sticker-barcode">${l.barcode_svg}</div>
      <div class="sticker-meta">${esc(l.tag_no)}${l.location ? ` &nbsp;|&nbsp; ${esc(l.location)}` : ''}</div>
    </div>`).join('');
  area.classList.add('printing');
  window.print();
  setTimeout(() => area.classList.remove('printing'), 500);
}

// printAssetTags tags these assets, or every asset without a tag when ids is
// empty, then prints. Returns whether anything was printed.
export async function printAssetTags(ids) {
  const res = await apiFetch('/api/v1/assets/tags', { method: 'POST', body: JSON.stringify({ ids }) });
  if (!res) return false;
  if (!res.ok) { await showApiError(res, 'The tags could not be printed.', 'Print tags'); return false; }
  const labels = await res.json();
  if (!labels.length) { showToast('Every asset has a tag.'); return false; }
  printSheet(labels);
  return true;
}

export async function replaceAssetTag(asset) {
  const reason = await showCustomPrompt('Reason', '', 'Replace tag');
  if (reason === null || reason === undefined || !String(reason).trim()) return false;
  const res = await apiFetch(`/api/v1/assets/${encodeURIComponent(asset.id)}/retag`, { method: 'POST', body: JSON.stringify({ reason }) });
  if (!res) return false;
  if (!res.ok) { await showApiError(res, 'The tag could not be replaced.', 'Replace tag'); return false; }
  printSheet([await res.json()]);
  return true;
}

// --- Asset Lookup -------------------------------------------------------------

const link = r => documentSearchLink(r.kind === 'asset' ? 'Asset' : 'Item', r.id, r.code);

export function renderAssetLookup(container) {
  const screen = document.createElement('div');
  screen.id = 'asset-lookup';
  screen.innerHTML = `<div class="txn-bar"><div class="txn-titlebox"><h1 class="page-title txn-title">Asset Lookup</h1></div></div>
    <div class="table-panel" data-css="padding:24px;margin-bottom:24px;"><form class="s-608a43" data-lookup>
      <div class="form-group s-50435f"><label class="form-label" for="asset-lookup-code">Tag, serial or number</label>
        <input type="text" id="asset-lookup-code" class="form-input" autocomplete="off"></div>
      <button type="submit" class="btn btn-primary">Find</button>
    </form></div>
    <div data-lookup-result aria-live="polite"></div>`;
  container.appendChild(screen);
  const box = screen.querySelector('#asset-lookup-code');
  const result = screen.querySelector('[data-lookup-result]');
  let asked = 0;
  screen.querySelector('[data-lookup]').addEventListener('submit', async event => {
    event.preventDefault();
    const code = box.value.trim();
    if (!code) return;
    const turn = ++asked;
    const res = await apiFetch(`/api/v1/assets/lookup?code=${encodeURIComponent(code)}`);
    if (!res || turn !== asked) return; // a later scan is already on its way
    if (!res.ok) { result.innerHTML = `<div class="login-error">${esc(await getErrorMessage(res, 'Could not look this up.'))}</div>`; return; }
    const rows = await res.json();
    result.innerHTML = rows.length ? `<div class="table-panel"><div class="table-wrapper"><table>
      <thead><tr><th>Number</th><th>Tag</th><th>Name</th><th>Use</th><th>Status</th><th>Serial</th><th>Location</th><th>Department</th><th>Custodian</th></tr></thead>
      <tbody>${rows.map(r => `<tr><td>${link(r)}</td><td>${esc(r.tag_no)}${r.old_tag ? ' <span class="badge badge-secondary">Old tag scanned</span>' : ''}</td><td>${esc(r.name)}</td><td>${esc(r.use)}</td>
        <td>${esc(r.state)}</td><td>${esc(r.serial)}</td><td>${esc(r.location)}</td><td>${esc(r.department)}</td><td>${esc(r.custodian)}</td></tr>`).join('')}</tbody></table></div></div>`
      : `<div class="table-panel"><p class="text-muted">Nothing found for ${esc(code)}.</p></div>`;
    box.select();
  });
  box.focus();
}
