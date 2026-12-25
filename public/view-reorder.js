// Re-order (619.1, ask 619: "Easy way. Most it happens everywhere with re-order
// same vendor"): pick a vendor and a store and see every item bought from that
// vendor - what the store has, what Planning says to order, the last PO's qty
// and rate - then tick and Make PO. The PO opens in the purchase order screen
// (prices, terms and approval as usual). Order again on a PO row opens this
// page with that PO's lines ticked. It reads only routes the app already has:
// the PO list, Planning's open proposals and availability.

const PO_COMPANY_USE = 'Company use';
const LAST_POS = 50; // the vendor's latest POs read for its items
const ATS_BATCH = 100; // engines.MaxATSBatch
const DONE = ['Approved', 'Partially Received', 'Received', 'Closed'];

const num = v => { const n = Number(v); return Number.isFinite(n) ? n : 0; };
const q = (v) => encodeURIComponent(v);

async function getJSON(path) {
  const res = await apiFetch(path);
  if (!res || !res.ok) return null;
  return res.json().catch(() => null);
}

// The vendor's items, newest PO first: each item's last qty, rate and PO.
async function vendorItems(vendor, kind) {
  const p = new URLSearchParams({ vendor, sort: 'recent', limit: String(LAST_POS) });
  DONE.forEach(s => p.append('status', s));
  p.set(kind === PO_COMPANY_USE ? 'po_kind' : 'po_kind__not', PO_COMPANY_USE);
  const pos = await getJSON(`/api/v1/doc/PurchaseOrder?${p}`);
  if (!pos) return null;
  const items = new Map();
  for (const po of pos) {
    let lines = [];
    try { lines = JSON.parse(po.items || '[]'); } catch (_) { lines = []; }
    for (const l of lines) {
      if (!l.sku || items.has(l.sku)) continue;
      items.set(l.sku, { sku: l.sku, name: l.item_name || l.name || '', lastQty: num(l.qty), lastRate: num(l.rate),
        lastPO: po.po_number || po.code || po.id, lastDate: String(po.order_date || po.created_at || '').slice(0, 10) });
    }
  }
  return items;
}

// Planning's open proposals at the store, by item.
async function storeNeeds(store) {
  const rows = await getJSON(`/api/v1/planning/proposals?location=${q(store)}&status=Proposed`);
  const out = new Map();
  for (const r of Array.isArray(rows) ? rows : []) {
    if (r.sku && (r.action || 'Purchase') !== 'Transfer') out.set(r.sku, r);
  }
  return out;
}

// What the store has now, for the items Planning did not cover.
async function storeStock(store, skus) {
  const out = new Map();
  for (let i = 0; i < skus.length; i += ATS_BATCH) {
    const part = skus.slice(i, i + ATS_BATCH);
    const got = await getJSON(`/api/v1/availability?location=${q(store)}&skus=${q(part.join(','))}`);
    const ats = (got && got.ats) || {}; // {location_code, ats: {sku: qty}}
    for (const s of part) if (s in ats) out.set(s, num(ats[s]));
  }
  return out;
}

// kindFixed is Company buying's own Re-order page (646.9): the type is not a choice there.
async function renderReorderView(container, kindFixed = '') {
  let preset = null;
  try { preset = JSON.parse(sessionStorage.getItem('erp-reorder-preset') || 'null'); sessionStorage.removeItem('erp-reorder-preset'); } catch (_) { /* storage can be disabled */ }
  const store0 = (preset && preset.store) || (window.erpWorkingStore || {}).code || '';

  const screen = document.createElement('div');
  screen.id = 'reorder-screen';
  screen.innerHTML = `<div class="txn-bar"><div class="txn-titlebox"><h1 class="page-title txn-title">${kindFixed ? 'Company re-order' : 'Re-order'}</h1></div></div>
    <div class="table-panel">
      <div class="ro-head">
        <div class="form-group"><label class="form-label" for="ro-vendor">Vendor</label><input id="ro-vendor" class="form-input" autocomplete="off" value="${escapeHTMLText((preset && preset.vendor) || '')}"></div>
        <div class="form-group"><label class="form-label" for="ro-store">Store</label><input id="ro-store" class="form-input" autocomplete="off" value="${escapeHTMLText(store0)}"></div>
        <div class="form-group${kindFixed ? ' hidden' : ''}"><label class="form-label" for="ro-kind">Type</label><select id="ro-kind" class="form-input">
          <option value="">Goods</option><option value="${PO_COMPANY_USE}"${(kindFixed || (preset && preset.kind)) === PO_COMPANY_USE ? ' selected' : ''}>Company use</option></select></div>
      </div>
      <div class="table-wrapper"><table><thead><tr><th><input type="checkbox" id="ro-all" aria-label="Tick all"></th><th>Item</th><th class="num">Available</th>
        <th class="num">Reorder at</th><th>Last PO</th><th class="num">Last qty</th><th class="num">Last rate</th><th class="num">Order qty</th></tr></thead>
        <tbody id="ro-rows"><tr><td colspan="8" class="text-muted">Pick a vendor.</td></tr></tbody></table></div>
      <div class="pc-actions"><button class="btn btn-primary" id="ro-make" type="button" disabled>Make PO</button></div>
    </div>`;
  container.appendChild(screen);

  const vendorEl = screen.querySelector('#ro-vendor');
  const storeEl = screen.querySelector('#ro-store');
  const kindEl = screen.querySelector('#ro-kind');
  const body = screen.querySelector('#ro-rows');
  const make = screen.querySelector('#ro-make');
  attachLinkTypeahead(vendorEl, 'Vendor');
  attachLinkTypeahead(storeEl, 'Location');
  let rows = [];
  let seq = 0;

  const ticked = () => [...body.querySelectorAll('input[data-ro-tick]:checked')].map(c => c.dataset.roTick);
  const sync = () => { make.disabled = ticked().length === 0; };

  async function load() {
    const vendor = vendorEl.value.trim(), store = storeEl.value.trim(), kind = kindEl.value;
    const my = ++seq;
    if (!vendor || !store) { body.innerHTML = `<tr><td colspan="8" class="text-muted">${vendor ? 'Pick a store.' : 'Pick a vendor.'}</td></tr>`; rows = []; sync(); return; }
    body.innerHTML = '<tr><td colspan="8" class="text-muted">Loading…</td></tr>';
    const items = await vendorItems(vendor, kind);
    if (my !== seq) return;
    if (!items) { body.innerHTML = '<tr><td colspan="8" class="text-muted">Not loaded.</td></tr>'; rows = []; sync(); return; }
    const needs = await storeNeeds(store);
    const stock = await storeStock(store, [...items.keys()].filter(s => !needs.has(s)));
    if (my !== seq) return;
    const fromPO = (preset && preset.vendor === vendor && preset.lines) || null;
    rows = [...items.values()].map(it => {
      const need = needs.get(it.sku);
      const order = fromPO ? num(fromPO[it.sku]) : need ? Math.ceil(num(need.suggested_qty)) : 0;
      return { ...it, name: it.name || (need && need.item_name) || '', available: need ? num(need.available) : (stock.get(it.sku) ?? null),
        reorderAt: need ? num(need.reorder_point) : null, order: order || it.lastQty, tick: fromPO ? order > 0 : !!need };
    }).sort((a, b) => (b.tick - a.tick) || a.sku.localeCompare(b.sku));
    preset = null;
    body.innerHTML = rows.length === 0
      ? `<tr><td colspan="8" class="text-muted">No ${kind === PO_COMPANY_USE ? 'Company use ' : ''}POs from this vendor yet.</td></tr>`
      : rows.map(r => `<tr>
          <td><input type="checkbox" data-ro-tick="${escapeHTMLText(r.sku)}"${r.tick ? ' checked' : ''} aria-label="Order ${escapeHTMLText(r.sku)}"></td>
          <td>${escapeHTMLText(r.sku)}${r.name ? ` <span class="text-muted">${escapeHTMLText(r.name)}</span>` : ''}</td>
          <td class="num">${r.available == null ? '' : r.available}</td>
          <td class="num">${r.reorderAt == null ? '' : r.reorderAt}</td>
          <td class="nowrap">${escapeHTMLText(r.lastPO)}${r.lastDate ? ` <span class="text-muted">${escapeHTMLText(r.lastDate)}</span>` : ''}</td>
          <td class="num">${r.lastQty}</td>
          <td class="num">${r.lastRate ? formatMoney(r.lastRate) : ''}</td>
          <td class="num"><input type="number" min="1" step="1" class="form-input ro-qty" data-ro-qty="${escapeHTMLText(r.sku)}" value="${r.order}" aria-label="Order qty for ${escapeHTMLText(r.sku)}"></td>
        </tr>`).join('');
    sync();
  }

  body.addEventListener('change', sync);
  screen.querySelector('#ro-all').addEventListener('change', (e) => {
    body.querySelectorAll('input[data-ro-tick]').forEach(c => { c.checked = e.target.checked; });
    sync();
  });
  for (const el of [vendorEl, storeEl]) el.addEventListener('change', load);
  kindEl.addEventListener('change', load);

  make.addEventListener('click', async () => {
    const pick = new Set(ticked());
    const lines = rows.filter(r => pick.has(r.sku)).map(r => {
      const qty = Math.trunc(num(body.querySelector(`input[data-ro-qty="${CSS.escape(r.sku)}"]`)?.value));
      return { sku: r.sku, qty: String(qty), rate: r.lastRate ? String(r.lastRate) : '', mrp: '' };
    }).filter(l => num(l.qty) > 0);
    if (!lines.length) { showToast('Set a quantity on the ticked items.', { variant: 'warning' }); return; }
    const store = storeEl.value.trim();
    await window.newPOWith({ vendor: vendorEl.value.trim(), location: store, target_warehouse: store, po_kind: kindEl.value, lines });
  });

  if (vendorEl.value.trim()) load();
}

const renderCompanyReorder = container => renderReorderView(container, PO_COMPANY_USE);

export { renderReorderView, renderCompanyReorder };
