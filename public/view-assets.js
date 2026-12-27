// Fixed Asset Management (Stage 13.13b, MB 16.1) - lifecycle:
// Draft -> Capitalised -> (Transfer any number of times) -> Disposed.
// Stage 55.16 (Batch D): depreciation is posted monthly by a job (Dr 5310 /
// Cr 1410), so the register's accumulated depreciation is what the books
// hold, with any not-yet-posted lag shown beside it; Dispose records the
// proceeds and previews the gain or loss before it posts.
//
// BLD-041: native ES module loaded with import() by the authorized view
// dispatcher. Shared services resolve from the classic app shell.
//
// Stage 69: the register is the page; + New Asset opens the form as a page of
// its own (txn-screen.js, the standard ERP shape).
const { txnPagedSection, txnRestorePane, txnDone } = await import('./txn-screen.js' + new URL(import.meta.url).search);
// Ask 170: CWIP, impairment/revaluation, meter readings and leases live in their own file.
const { rowActions } = await import('./row-actions.js' + new URL(import.meta.url).search);
const assetExtras = await import('./view-asset-extras.js' + new URL(import.meta.url).search);

const assetTags = () => import('./view-asset-tags.js' + new URL(import.meta.url).search); // 646.12

async function renderAssetsView(container) {
  // 288.2: leases are their own page (assets:leases).
  if (currentViewTab === 'leases') return assetExtras.renderLeaseSection(container);
  if (currentViewTab === 'lookup') return (await assetTags()).renderAssetLookup(container); // 646.12
  if (currentViewTab === 'counts') return (await import('./view-asset-count.js' + new URL(import.meta.url).search)).renderAssetCounts(container); // 646.13
  const res = await apiFetch('/api/v1/assets/register');
  if (!res) return;

  const assets = res.ok ? await res.json() : [];

  const formPanel = document.createElement('div');
  formPanel.className = 'table-panel';
  formPanel.style.padding = '24px';
  formPanel.style.marginBottom = '24px';
  formPanel.innerHTML = `
    <div class="s-608a43">
      <div class="form-group s-50435f">
        <label class="form-label" for="asset-code">Asset Number</label>
        <input type="text" id="asset-code" class="form-input s-0a9e77">
      </div>
      <div class="form-group s-50435f">
        <label class="form-label" for="asset-category">Category</label>
        <input type="text" id="asset-category" class="form-input s-27652d" autocomplete="off">
      </div>
      <div class="form-group s-50435f">
        <label class="form-label" for="asset-cost">Cost</label>
        <input type="number" id="asset-cost" class="form-input s-148b84">
      </div>
      <div class="form-group s-50435f">
        <label class="form-label" for="asset-useful-life">Useful Life (yrs)</label>
        <input type="number" id="asset-useful-life" class="form-input s-da190a">
      </div>
      <div class="form-group s-50435f">
        <label class="form-label" for="asset-location">Location</label>
        <input type="text" id="asset-location" class="form-input s-148b84">
      </div>
      <div class="form-group s-50435f">
        <label class="form-label" for="asset-custodian">Custodian</label>
        <input type="text" id="asset-custodian" class="form-input s-27652d">
      </div>
      <div class="form-group s-50435f">
        <label class="form-label" for="asset-department">Department</label>
        <input type="text" id="asset-department" class="form-input s-27652d" autocomplete="off">
      </div>
      <div class="form-group s-50435f">
        <label class="form-label" for="asset-acquisition-date">Acquisition Date</label>
        <input type="date" id="asset-acquisition-date" class="form-input">
      </div>
      <button class="btn btn-outline" id="asset-create-btn" data-does="create Asset">Save draft</button>
      <button class="btn btn-primary" id="asset-create-cap-btn" data-does="create Asset">Create and capitalise</button>
    </div>
    <div id="asset-form-error" class="login-error hidden s-4c0544"></div>
  `;

  const listPanel = document.createElement('div');
  listPanel.className = 'table-panel';
  let html = `
    <table>
      <thead>
        <tr>
          <th>Asset #</th><th>Category</th><th>Location</th><th>Department</th><th>Custodian</th>
          <th>Cost</th><th>Accum. Depreciation</th><th>Net Block</th><th>Status</th><th class="row-actions-cell"></th>
        </tr>
      </thead>
      <tbody>
  `;
  html += assets.length === 0
    ? `<tr><td colspan="10" class="s-306094">No assets yet.</td></tr>`
    : assets.map(a => `
        <tr>
          <td class="s-355794">${copyableCell(a.code || a.id, a.code || a.id)}${a.tag_no ? `<div class="s-623b5e">Tag ${copyableCell(a.tag_no, a.tag_no)}</div>` : ''}${a.source_grn ? `<div class="s-623b5e">${escapeHTMLText(a.item_code || '')} from GRN ${copyableCell(a.source_grn, a.source_grn)}</div>` : a.source_issue ? `<div class="s-623b5e">${escapeHTMLText(a.item_code || '')} from issue ${copyableCell(a.source_issue, a.source_issue)}</div>` : ''}</td>
          <td>${escapeHTMLText(a.category || '')}</td>
          <td>${escapeHTMLText(a.location || '')}</td>
          <td>${escapeHTMLText(a.department || '')}</td>
          <td>${escapeHTMLText(a.custodian || '')}</td>
          <td>${assetMoney(a.cost)}</td>
          <td>${assetMoney(a.accumulated_depreciation)}${a.status === 'Capitalised' && Number(a.calculated_depreciation) - Number(a.accumulated_depreciation) > 0.004
            ? `<div class="s-7bbe3a">${assetMoney(a.calculated_depreciation - a.accumulated_depreciation)} due, not posted</div>` : ''}</td>
          <td>${assetMoney(a.net_block)}</td>
          <td><span class="badge ${a.status === 'Capitalised' ? 'badge-success' : a.status === 'Disposed' || a.status === 'Cancelled' ? 'badge-danger' : 'badge-secondary'}">${escapeHTMLText(a.status)}</span></td>
          <td class="po-row-actions row-actions-cell">${renderAssetActions(a)}</td>
        </tr>
        <tr class="hidden" data-asset-detail="${escapeHTMLText(a.id)}"><td colspan="10"></td></tr>
      `).join('');
  html += `</tbody></table>`;
  listPanel.innerHTML = html;
  // Stage 55.16 (Batch D): Run depreciation is period-close work - offered to
  // an Accountant or a Super Admin only (the server enforces the same rule).
  const runButton = canRunAssetDepreciation()
    ? '<button class="btn btn-outline" type="button" data-asset-run-depreciation="1">Run depreciation</button>' : '';
  const tagButton = assets.some(a => !a.tag_no && isLiveAsset(a)) ? '<button class="btn btn-outline" type="button" data-asset-print-tags="1">Print new tags</button>' : '';
  container.appendChild(txnPagedSection({ id: 'asset-screen', title: 'Fixed Assets', page: 'New asset', count: assets.length,
    newLabel: 'New Asset', does: 'create Asset', form: formPanel, list: listPanel, extra: tagButton + runButton }));
  txnRestorePane('asset-screen');
  attachSuggestList(formPanel.querySelector('#asset-category'), [...new Set(assets.map(a => a.category).filter(Boolean))].sort()); // 294.1
  const runBtn = document.querySelector('#asset-screen [data-asset-run-depreciation]');
  if (runBtn) runBtn.addEventListener('click', () => guardAgainstDoubleSubmit(runBtn, 'Working...', runAssetDepreciation));
  const tagBtn = document.querySelector('#asset-screen [data-asset-print-tags]');
  if (tagBtn) tagBtn.addEventListener('click', () => guardAgainstDoubleSubmit(tagBtn, 'Working...', async () => {
    if (await (await assetTags()).printAssetTags([])) renderView('assets');
  }));
  listPanel.addEventListener('click', event => {
    const button = event.target.closest('[data-asset-action]');
    if (!button) return;
    const assetID = button.dataset.assetId;
    const asset = assets.find(a => a.id === assetID) || {};
    if (button.dataset.assetAction === 'capitalize') capitalizeAsset(assetID, Number(button.dataset.assetLife) || 0, asset);
    else if (button.dataset.assetAction === 'transfer') promptTransferAsset(assetID, asset);
    else if (button.dataset.assetAction === 'dispose') promptDisposeAsset(assetID, asset);
    else if (button.dataset.assetAction === 'tag') assetTags().then(m => m.printAssetTags([assetID])).then(done => { if (done && !asset.tag_no) renderView('assets'); });
    else if (button.dataset.assetAction === 'retag') assetTags().then(m => m.replaceAssetTag(asset)).then(done => { if (done) renderView('assets'); });
    else if (button.dataset.assetAction === 'details') toggleAssetLifecycle(assetID);
    else assetExtras.runAssetExtra(button.dataset.assetAction, asset, { openPanel: openAssetActionPanel, panelError: assetActionError, reload: () => renderView('assets') });
  });

  document.getElementById('asset-create-btn').addEventListener('click', () => createAsset());
  document.getElementById('asset-create-cap-btn').addEventListener('click', () => createAsset(true)); // 562.8
  attachLinkTypeahead(document.getElementById('asset-location'), 'Location');
  attachLinkTypeahead(document.getElementById('asset-custodian'), 'Employee');
  attachLinkTypeahead(document.getElementById('asset-department'), 'Department'); // 646.4
}

const isLiveAsset = asset => asset.status !== 'Disposed' && asset.status !== 'Cancelled';

function renderAssetActions(asset) {
  const step = (act, label, more = {}) => ({ label, attrs: `data-asset-action="${act}" data-asset-id="${escapeHTMLText(asset.id)}"${more.life ? ` data-asset-life="${more.life}"` : ''}`, danger: more.danger });
  const live = asset.status === 'Capitalised';
  return rowActions([
    asset.status === 'Draft' && step('capitalize', 'Capitalise', { life: String(Number(asset.useful_life_years) || 0) }),
    live && step('transfer', 'Transfer'),
    ...assetExtras.assetExtraSteps(asset).map(([act, label]) => step(act, label)),
    isLiveAsset(asset) && step('tag', 'Print tag'),
    isLiveAsset(asset) && asset.tag_no && step('retag', 'Replace tag'),
    step('details', 'Details'),
    live && step('dispose', 'Dispose', { danger: true }),
  ]);
}

async function createAsset(capitalise = false) {
  // BLD-036: guard against a double-click creating two Asset records.
  const both = ['asset-create-btn', 'asset-create-cap-btn'].map(id => document.getElementById(id));
  if (both.some(b => b?.disabled)) return;
  await guardAgainstDoubleSubmit(both[capitalise === true ? 1 : 0], 'Creating...', () => createAssetInner(capitalise === true));
}

// 562.8: capitalise posts the asset in the same press, after the question that
// shows its entry; No leaves it a Draft.
async function createAssetInner(capitalise = false) {
  const errorEl = document.getElementById('asset-form-error');
  errorEl.classList.add('hidden');

  const code = document.getElementById('asset-code').value.trim();
  const category = document.getElementById('asset-category').value.trim();
  const cost = parseFloat(document.getElementById('asset-cost').value);
  const usefulLife = parseFloat(document.getElementById('asset-useful-life').value);
  const location = document.getElementById('asset-location').value.trim();
  const custodian = document.getElementById('asset-custodian').value.trim();
  const department = document.getElementById('asset-department').value.trim();
  const acquisitionDate = document.getElementById('asset-acquisition-date').value;

  if (!code || !cost || !usefulLife || !location || !acquisitionDate) {
    errorEl.textContent = 'Asset Number, Cost, Useful Life, Location, and Acquisition Date are required.';
    errorEl.classList.remove('hidden');
    return;
  }

  const res = await apiFetch('/api/v1/doc/Asset', {
    method: 'POST',
    body: JSON.stringify({
      id: code, code, category, cost, useful_life_years: usefulLife,
      location, custodian, ...(department ? { department } : {}), acquisition_date: acquisitionDate, status: 'Draft'
    })
  });
  if (!res) return;
  const data = await res.json();
  if (!res.ok) {
    errorEl.textContent = data.error || 'Failed to create asset.';
    errorEl.classList.remove('hidden');
    return;
  }
  txnDone('asset-screen');
  await renderView('assets');
  if (capitalise) await capitalizeAsset(data.id || code, usefulLife, { code, cost });
}

export {
  renderAssetsView,
  renderAssetActions,
  createAsset,
  createAssetInner,
  capitalizeAsset,
  promptTransferAsset,
  promptDisposeAsset
};

// Stage 57.8, 646.15: the life depreciation needs and the asset's GST, then
// the exact entry before it posts.
async function capitalizeAsset(assetId, usefulLifeYears, asset = {}) {
  // 672.4: its company item says whether it loses value, gains it or keeps it.
  const now = await apiFetch(`/api/v1/assets/${encodeURIComponent(assetId)}/lifecycle`);
  const known = now && now.ok ? ((await now.json().catch(() => ({}))).asset || {}) : {};
  const held = assetHoldsValue(known);
  const panel = openAssetActionPanel(`Capitalise: ${asset.code || assetId}`, `
    ${held ? '' : `<div class="form-group s-50435f">
      <label class="form-label" for="asset-cap-life">Life (yrs)<span class="required">*</span></label>
      <input type="number" id="asset-cap-life" class="form-input s-21b277" min="0" value="${Number(usefulLifeYears) || Number(known.useful_life_years) || 5}">
    </div>`}
    ${assetExtras.assetGSTFields(asset)}
  `, async () => {
    const life = held ? 0 : Number(document.getElementById('asset-cap-life').value);
    if (!held && !(life > 0)) { assetActionError('Enter the life in years, for example 5.'); return; }
    const gst = assetExtras.assetGSTBody();
    if (await postAssetCapitalise(assetId, asset, life, gst)) renderView('assets');
  });
  panel.querySelector(held ? 'input, select' : '#asset-cap-life')?.focus();
}

// assetHoldsValue: no life and no depreciation (672.4).
const assetHoldsValue = a => a.value_change === 'Gains value' || a.value_change === 'Stays the same';

// postAssetCapitalise confirms and posts. true once it is capitalised.
async function postAssetCapitalise(assetId, asset, life, gst) {
  // Stage 55.16: what capitalising will post, before it is posted.
  const base = Number(asset.cost) || 0;
  const cost = Math.round((base + (gst.itc === 'Blocked' ? gst.gst_amount : 0)) * 100) / 100;
  const fmt = v => formatNumber(v);
  const months = Math.round(life * 12);
  // 618.3, 618.4: the server says which plan capitalising will stamp.
  let plan = {};
  const pre = cost > 0 ? await apiFetch(`/api/v1/assets/${encodeURIComponent(assetId)}/lifecycle?cost=${cost}`) : null;
  if (pre && pre.ok) plan = ((await pre.json().catch(() => ({}))).depreciation) || {};
  const from = asset.capitalisation_date || 'today';
  const monthly = plan.method === 'Stays the same' ? 'Its value stays the same: nothing posts monthly.'
    : plan.method === 'Appreciation'
      ? `Appreciation: ${plan.appreciation_rate}% a year, ${assetMoney(plan.monthly_amount)} in month 1 - posted monthly, Dr 1400 Fixed Assets / Cr 3500 Revaluation Reserve.`
      : '';
  const how = plan.method === 'Low value'
    ? `low value, all ${fmt(cost)} in the month of ${from}`
    : plan.method === 'WDV'
      ? `written down value, ${plan.wdv_rate}% a year, ${assetMoney(Math.floor(cost * plan.wdv_rate / 12) / 100)} in month 1, for ${months} months from the month of ${from}; the last month writes off the rest`
      : `straight line, ${assetMoney(Math.floor(cost * 100 / months) / 100)} a month for ${months} months from the month of ${from}`;
  const gstText = !gst.gst_amount ? '' : gst.itc === 'Blocked'
    ? `\nGST ${fmt(gst.gst_amount)} is in the cost. No credit is claimed.`
    : `\nGST ${fmt(gst.gst_amount)} is claimed as credit, 1500 GST Input Credit. It is not in the cost.`;
  if (cost > 0 && !await showCustomConfirm(
    `Capitalise ${asset.code || assetId}?\n\nPosts: Dr 1400 Fixed Assets ${fmt(cost)} / Cr ${asset.source_issue ? '1450 Capital Work in Progress' : '2100 GRN Suspense'} ${fmt(base)}${cost > base ? ` and GST ${fmt(gst.gst_amount)}` : ''}.${gstText}\n${monthly || `Depreciation: ${how} - posted monthly, Dr 5310 Depreciation Expense / Cr 1410 Accumulated Depreciation.`}`,
    'Capitalise asset')) return false;
  const res = await apiFetch('/api/v1/assets/capitalize', {
    method: 'POST',
    body: JSON.stringify({ asset_id: assetId, useful_life_years: life, ...gst })
  });
  if (!res) return false;
  if (!res.ok) { assetActionError(await getErrorMessage(res, 'Failed to capitalise asset.')); return false; }
  return true;
}

// 2026-10-09: Transfer and Dispose used plain text prompts - "New location:",
// "New custodian (optional):", "Disposal type (Sale, Scrap, or WriteOff):" -
// so the user had to type a location code, an employee code and an exact
// spelling from memory (Stage 57.1, names not codes). They now open one small
// panel above the register with name pickers and a fixed list; the requests
// they send are unchanged.
function openAssetActionPanel(title, bodyHTML, onConfirm) {
  document.getElementById('asset-action-panel')?.remove();
  const panel = document.createElement('div');
  panel.id = 'asset-action-panel';
  panel.className = 'table-panel';
  panel.style.cssText = 'padding: 20px 24px; margin-bottom: 24px;';
  panel.innerHTML = `
    <h2 class="s-fcb488">${escapeHTMLText(title)}</h2>
    <div class="s-608a43">
      ${bodyHTML}
      <button class="btn btn-primary" id="asset-action-confirm" type="button">Confirm</button>
      <button class="btn btn-outline" id="asset-action-cancel" type="button">Cancel</button>
    </div>
    <div id="asset-action-error" class="login-error hidden s-4bb900"></div>
  `;
  // Stage 69: on the register page, above the list (the create form is its
  // own page now).
  const anchor = document.querySelector('#asset-screen > [data-pane="list"]');
  if (anchor) anchor.prepend(panel); else document.getElementById('view-root').prepend(panel);
  panel.querySelector('#asset-action-cancel').addEventListener('click', () => panel.remove());
  const confirmBtn = panel.querySelector('#asset-action-confirm');
  confirmBtn.addEventListener('click', () => guardAgainstDoubleSubmit(confirmBtn, 'Working...', onConfirm));
  panel.scrollIntoView({ block: 'nearest' });
  return panel;
}

function assetActionError(message) {
  const el = document.getElementById('asset-action-error');
  if (!el) return;
  el.textContent = message;
  el.classList.remove('hidden');
}

async function promptTransferAsset(assetId, asset = {}) {
  const panel = openAssetActionPanel(`Transfer: ${asset.code || assetId}`, `
    <div class="form-group s-50435f">
      <label class="form-label" for="asset-transfer-location">New Location<span class="required">*</span></label>
      <input type="text" id="asset-transfer-location" class="form-input s-30080b" autocomplete="off" placeholder="Search by name">
    </div>
    <div class="form-group s-50435f">
      <label class="form-label" for="asset-transfer-custodian">New Custodian</label>
      <input type="text" id="asset-transfer-custodian" class="form-input s-30080b" autocomplete="off" placeholder="Optional - who is responsible">
    </div>
    <div class="form-group s-50435f">
      <label class="form-label" for="asset-transfer-department">New Department</label>
      <input type="text" id="asset-transfer-department" class="form-input s-30080b" autocomplete="off" placeholder="Unchanged">
    </div>
  `, async () => {
    const newLocation = document.getElementById('asset-transfer-location').value.trim();
    const newCustodian = document.getElementById('asset-transfer-custodian').value.trim();
    if (!newLocation) { assetActionError('Choose the location the asset is moving to.'); return; }
    const res = await apiFetch('/api/v1/assets/transfer', {
      method: 'POST',
      body: JSON.stringify({ asset_id: assetId, new_location: newLocation, new_custodian: newCustodian, new_department: document.getElementById('asset-transfer-department').value.trim() })
    });
    if (!res) return;
    if (!res.ok) { assetActionError(await getErrorMessage(res, 'Failed to transfer asset.')); return; }
    renderView('assets');
  });
  attachLinkTypeahead(panel.querySelector('#asset-transfer-location'), 'Location');
  attachLinkTypeahead(panel.querySelector('#asset-transfer-custodian'), 'Employee', { noSetupHint: true });
  attachLinkTypeahead(panel.querySelector('#asset-transfer-department'), 'Department', { noSetupHint: true });
  panel.querySelector('#asset-transfer-location').focus();
}

// Stage 55.16 (Batch D): Dispose asks what was received and into which
// cash/bank account, shows the gain or loss as the proceeds are typed (from
// the server's preview - book value after any depreciation still due), and
// confirms the exact entry before posting it.
function assetDisposalPreviewURL(assetId, proceeds, receivedInto, sale = {}) {
  const q = new URLSearchParams({ proceeds: String(proceeds || 0), received_into: receivedInto || '1100' });
  Object.entries(sale).forEach(([k, v]) => { if (v !== '' && v != null) q.set(k, v); });
  return `/api/v1/assets/${encodeURIComponent(assetId)}/disposal-preview?${q}`;
}

// The sale's GST boxes (646.15). A blank GST % is the rate it was bought at.
function assetSaleGST() {
  const v = id => document.getElementById(id).value.trim();
  const rate = v('asset-dispose-gst');
  return { gst_rate: rate === '' ? null : Number(rate), buyer_gstin: v('asset-dispose-gstin'),
    buyer_state: v('asset-dispose-state'), invoice_no: v('asset-dispose-invoice') };
}

async function promptDisposeAsset(assetId, asset = {}) {
  const panel = openAssetActionPanel(`Dispose: ${asset.code || assetId}`, `
    <div class="form-group s-50435f">
      <label class="form-label" for="asset-dispose-type">How is it leaving?<span class="required">*</span></label>
      <select id="asset-dispose-type" class="form-input s-0fff9b">
        <option value="Sale">Sold</option>
        <option value="Scrap" selected>Scrapped</option>
        <option value="WriteOff">Written off (lost, stolen)</option>
      </select>
    </div>
    <div class="form-group s-50435f">
      <label class="form-label" for="asset-dispose-proceeds">Proceeds</label>
      <input type="number" id="asset-dispose-proceeds" class="form-input s-21b277" min="0" step="0.01" value="0">
    </div>
    <div class="form-group s-50435f">
      <label class="form-label" for="asset-dispose-into">Received into</label>
      <select id="asset-dispose-into" class="form-input s-30080b"><option value="1100">1100 Cash/Bank Account</option></select>
    </div>
    <div class="form-group s-50435f">
      <label class="form-label" for="asset-dispose-gst">GST %</label>
      <input type="number" id="asset-dispose-gst" class="form-input s-21b277" min="0" step="0.01" value="${Number(asset.gst_rate) || ''}">
    </div>
    <div class="form-group s-50435f">
      <label class="form-label" for="asset-dispose-gstin">Buyer GSTIN</label>
      <input type="text" id="asset-dispose-gstin" class="form-input s-30080b" maxlength="15">
    </div>
    <div class="form-group s-50435f">
      <label class="form-label" for="asset-dispose-state">Buyer's state</label>
      <input type="text" id="asset-dispose-state" class="form-input s-21b277">
    </div>
    <div class="form-group s-50435f">
      <label class="form-label" for="asset-dispose-invoice">Invoice no.</label>
      <input type="text" id="asset-dispose-invoice" class="form-input s-21b277" maxlength="16">
    </div>
    <div id="asset-dispose-preview" class="s-450373">Working out the book value...</div>
  `, async () => {
    const disposalType = document.getElementById('asset-dispose-type').value;
    const proceedsRaw = document.getElementById('asset-dispose-proceeds').value;
    const proceeds = proceedsRaw === '' ? 0 : Number(proceedsRaw);
    if (!Number.isFinite(proceeds) || proceeds < 0) { assetActionError('Enter the proceeds as 0 or more.'); return; }
    const receivedInto = document.getElementById('asset-dispose-into').value;
    // The exact entry, from the same calculation the disposal will post.
    const sale = assetSaleGST();
    const pres = await apiFetch(assetDisposalPreviewURL(assetId, proceeds, receivedInto, sale));
    if (!pres) return;
    if (!pres.ok) { assetActionError(await getErrorMessage(pres, 'Could not work out the disposal.')); return; }
    const p = await pres.json();
    const lines = (p.lines || []).map(l => `${l.debit ? 'Dr' : 'Cr'} ${l.account_code} ${l.account_name || ''} ${assetMoney(l.debit || l.credit)}`).join('\n');
    const change = p.appreciation ? 'Appreciation' : 'Depreciation';
    const first = (p.depreciation_first || []).length
      ? `\n${change} posted first: ${p.depreciation_first.length} month(s), ${p.depreciation_first[0]} to ${p.depreciation_first[p.depreciation_first.length - 1]}.` : '';
    const skipped = (p.depreciation_skipped || []).length
      ? `\nNot posted (closed period): ${p.depreciation_skipped.map(s => s.month).join(', ')} - that ${change.toLowerCase()} becomes part of the ${p.gain_loss >= 0 ? 'gain' : 'loss'}.` : '';
    if (!await showCustomConfirm(
      `Dispose of ${p.code || assetId}? This cannot be undone.${first}${skipped}\n\nBook value ${assetMoney(p.book_value)}, proceeds ${assetMoney(p.proceeds)}${assetSaleGSTText(p)}: ${assetGainLossText(p.gain_loss)}.\n\nPosts:\n${lines}`,
      'Dispose asset')) return;
    const res = await apiFetch('/api/v1/assets/dispose', {
      method: 'POST',
      body: JSON.stringify({ asset_id: assetId, disposal_type: disposalType, proceeds, received_into: receivedInto, ...sale })
    });
    if (!res) return;
    if (!res.ok) { assetActionError(await getErrorMessage(res, 'Failed to dispose asset.')); return; }
    renderView('assets');
  });

  const status = panel.querySelector('#asset-dispose-preview');
  const proceedsEl = panel.querySelector('#asset-dispose-proceeds');
  const intoEl = panel.querySelector('#asset-dispose-into');
  const res = await apiFetch(assetDisposalPreviewURL(assetId, 0, '1100'));
  if (!res) return;
  if (!res.ok) { status.textContent = ''; assetActionError(await getErrorMessage(res, 'Could not work out the book value.')); return; }
  const base = await res.json();
  if ((base.receipt_accounts || []).length) {
    intoEl.innerHTML = base.receipt_accounts.map(a =>
      `<option value="${escapeHTMLText(a.code)}"${a.code === '1100' ? ' selected' : ''}>${escapeHTMLText(a.code)} ${escapeHTMLText(a.name || '')}</option>`).join('');
  }
  // The server works out the tax and the gain, a moment after typing stops.
  let timer = 0, asked = 0;
  const showPreview = () => { clearTimeout(timer); timer = setTimeout(askPreview, 250); };
  const askPreview = async () => {
    const proceeds = proceedsEl.value === '' ? 0 : Number(proceedsEl.value);
    if (!Number.isFinite(proceeds) || proceeds < 0) { status.textContent = 'Enter the proceeds as 0 or more.'; return; }
    const mine = ++asked;
    const pres = await apiFetch(assetDisposalPreviewURL(assetId, proceeds, intoEl.value, assetSaleGST()));
    if (!pres || mine !== asked || !status.isConnected) return;
    if (!pres.ok) { status.textContent = await getErrorMessage(pres, 'Could not work out the disposal.'); return; }
    const p = await pres.json();
    if (mine !== asked) return;
    const due = (base.depreciation_first || []).length;
    status.textContent = `Book value ${assetMoney(base.book_value)} (${base.appreciation ? 'cost with its gain' : 'cost'} ${assetMoney(base.cost)}${base.appreciation && !base.accumulated_depreciation ? '' : ` less depreciation ${assetMoney(base.accumulated_depreciation)}`}`
      + `${due ? `, including ${due} month(s) still to post` : ''}). Proceeds ${assetMoney(proceeds)}${assetSaleGSTText(p)}: ${assetGainLossText(p.gain_loss)}.`;
  };
  ['asset-dispose-proceeds', 'asset-dispose-gst', 'asset-dispose-gstin', 'asset-dispose-state', 'asset-dispose-invoice']
    .forEach(id => panel.querySelector('#' + id).addEventListener('input', showPreview));
  showPreview();
  proceedsEl.focus();
}

function assetSaleGSTText(p) {
  if (!p.gst_total) return '';
  return `, GST ${assetMoney(p.gst_total)}${p.gst_from_credit ? ' (credit to return)' : ''}`;
}

function assetGainLossText(v) {
  const n = Number(v) || 0;
  if (n > 0) return `gain of ${assetMoney(n)} to 4300 Gain on Asset Disposal`;
  if (n < 0) return `loss of ${assetMoney(-n)} to 5300 Loss on Asset Disposal`;
  return 'no gain or loss';
}

function assetMoney(v) {
  return formatMoney(v || 0);
}

// Super Admin, an Accountant, or a role named Finance Head - the server's
// CanManagePeriodClose.
function canRunAssetDepreciation() {
  const role = String(localStorage.getItem('erp_role') || '').toLowerCase().replace(/\s+/g, '');
  return ['superadmin', 'hr/admin', 'hradmin', 'admin', 'accountant', 'financehead'].includes(role);
}

async function runAssetDepreciation() {
  if (!await showCustomConfirm(
    'Post depreciation for every capitalised asset, for each month that has ended and is not posted yet?\n\n'
    + 'Each month posts Dr 5310 Depreciation Expense / Cr 1410 Accumulated Depreciation, dated at its month-end. '
    + 'An asset that gains value posts Dr 1400 Fixed Assets / Cr 3500 Revaluation Reserve instead. '
    + 'A month inside a closed accounting period is skipped and posts once that period is reopened. '
    + 'Running it again never posts a month twice.',
    'Run depreciation')) return;
  const res = await apiFetch('/api/v1/assets/depreciation/run', { method: 'POST', body: '{}' });
  if (!res) return;
  if (!res.ok) { await showApiError(res, 'Depreciation was not run.', 'Run depreciation'); return; }
  const r = await res.json();
  const box = document.createElement('div');
  const line = text => { const d = document.createElement('div'); d.textContent = text; box.appendChild(d); return d; };
  line(`Through ${r.through_month}: ${r.months_posted} month(s) posted, ${assetMoney(r.amount_posted)} depreciation${r.appreciation_posted ? ` and ${assetMoney(r.appreciation_posted)} appreciation` : ''}, across ${r.assets_checked} capitalised asset(s).`);
  (r.assets || []).forEach(a => {
    const parts = [];
    if (a.months_posted.length) parts.push(`${a.months_posted.length} month(s) posted (${a.appreciation_posted ? `${assetMoney(a.appreciation_posted)} appreciation` : assetMoney(a.amount_posted)})`);
    a.months_skipped.forEach(s => parts.push(`${s.month} not posted: ${s.reason}`));
    if (a.note) parts.push(a.note);
    line(`${a.code || a.asset_id}: ${parts.join('; ')}`).style.marginTop = '6px';
  });
  if (!r.months_posted && !r.months_skipped) line('Nothing was due - every month that has ended is already posted.').style.marginTop = '6px';
  await showCustomAlert(box, 'Depreciation run');
  renderView('assets');
}

// Stage 55.16: one asset's lifecycle - source, straight-line schedule, the GL
// lines posted for it (and by whom), transfers, and what the books do not hold.
async function toggleAssetLifecycle(assetId) {
  const row = document.querySelector(`tr[data-asset-detail="${CSS.escape(assetId)}"]`);
  if (!row) return;
  if (!row.classList.contains('hidden')) { row.classList.add('hidden'); return; }
  const res = await apiFetch(`/api/v1/assets/${encodeURIComponent(assetId)}/lifecycle`);
  if (!res) return;
  const cell = row.querySelector('td');
  if (!res.ok) {
    cell.innerHTML = `<span class="login-error">${escapeHTMLText(await getErrorMessage(res, 'Could not load the asset history.'))}</span>`;
    row.classList.remove('hidden');
    return;
  }
  const lc = await res.json();
  const fmt = v => formatNumber(v || 0);
  const a = lc.asset;
  const acq = lc.acquisition || {};
  const dep = lc.depreciation || {};
  const adjusted = lc.schedule.some(s => s.adjustment); // ask 176: impairment / revaluation by year
  const held = assetHoldsValue(a), gains = a.value_change === 'Gains value'; // 672.4
  const change = gains ? 'Appreciation' : 'Depreciation';
  cell.innerHTML = `
    <div class="s-914395">
      <div><b>Source:</b> ${escapeHTMLText(acq.source || '')}${acq.item_code ? ` (item ${escapeHTMLText(acq.item_code)})` : ''}${acq.gst_amount ? ` &middot; GST ${assetMoney(acq.gst_amount)} ${escapeHTMLText(acq.itc || '')}` : ''}
        ${acq.acquisition_date ? ` &middot; acquired ${escapeHTMLText(acq.acquisition_date)}` : ''}
        &middot; cost ${fmt(a.cost)} ${held ? `&middot; ${escapeHTMLText(a.value_change.toLowerCase())}` : `&middot; useful life ${a.useful_life_years || 'not set'} yr`}
        ${a.capitalisation_date ? ` &middot; capitalised ${escapeHTMLText(a.capitalisation_date)}` : ''}
        ${acq.disposal_type ? ` &middot; disposed (${escapeHTMLText(acq.disposal_type)})` : ''}
        ${acq.disposal_proceeds != null ? ` on ${escapeHTMLText(acq.disposal_date || '')}: proceeds ${assetMoney(acq.disposal_proceeds)} into ${escapeHTMLText(acq.disposal_received_into || '')}${acq.disposal_gst ? `, GST ${assetMoney(acq.disposal_gst)}` : ''}${acq.disposal_invoice_no ? `, invoice ${escapeHTMLText(acq.disposal_invoice_no)}` : ''}, book value ${assetMoney(acq.disposal_book_value)}, ${escapeHTMLText(assetGainLossText(acq.disposal_gain_loss))}` : ''}${acq.disposal_reserve_released ? ` &middot; reserve ${assetMoney(acq.disposal_reserve_released)} to retained earnings` : ''}</div>
      ${lc.schedule.length ? `<table><thead><tr><th>Year</th><th>From</th><th>To</th><th>Opening</th>${adjusted ? '<th>Adjusted</th>' : ''}<th>${change}</th><th>Posted</th><th>To come</th><th>Closing</th></tr></thead><tbody>
        ${lc.schedule.map(s => `<tr class="${s.current ? 'u-fw7' : ''}"><td>${s.year}${s.current ? ' (now)' : ''}</td><td>${escapeHTMLText(s.from)}</td><td>${escapeHTMLText(s.to)}</td><td>${assetMoney(s.opening)}</td>${adjusted ? `<td>${s.adjustment ? assetMoney(s.adjustment) : ''}</td>` : ''}<td>${assetMoney(gains ? s.appreciation : s.depreciation)}</td><td>${assetMoney(s.posted)}${s.months_posted ? ` (${s.months_posted} of ${s.months} mo)` : ''}</td><td>${assetMoney(s.to_come)}</td><td>${assetMoney(s.closing)}</td></tr>`).join('')}
        </tbody></table>` : held ? '' : '<div class="s-5872de">No schedule until a useful life is set.</div>'}
      ${dep.total_months || gains ? `<div><b>${change}:</b> ${gains ? `${dep.appreciation_rate}% a year, ${assetMoney(dep.monthly_amount)} a month now` : dep.method === 'Low value' ? `low value, all ${assetMoney(dep.monthly_amount)} in its first month` : dep.method === 'WDV' ? `written down value, ${dep.wdv_rate}% a year, ${assetMoney(dep.monthly_amount)} in month 1, over ${dep.total_months} months` : `${assetMoney(dep.monthly_amount)} a month for ${dep.total_months} months`} &middot; ${dep.months_posted} month(s) posted, ${assetMoney(dep.posted)}${a.status === 'Capitalised' ? ` &middot; ${dep.months_due} month(s) ended so far, ${assetMoney(dep.due)} due` : ''}</div>` : ''}
      ${(dep.postings || []).length ? `<details><summary>${change} posted (${dep.postings.length} month${dep.postings.length === 1 ? '' : 's'})</summary>
        <table><thead><tr><th>Month</th><th>${gains ? 'Dr 1400 / Cr 3500' : 'Dr 5310 / Cr 1410'}</th><th>Dated</th><th>Posted by</th></tr></thead><tbody>
        ${dep.postings.map(p => `<tr><td>${escapeHTMLText(p.month)}</td><td>${assetMoney(p.amount)}</td><td>${escapeHTMLText(p.dated)}</td><td>${escapeHTMLText(p.posted_by)}</td></tr>`).join('')}
        </tbody></table></details>` : ''}
      <div><b>Posted to the GL:</b> ${lc.gl_postings.length === 0 ? 'nothing yet' : ''}</div>
      ${lc.gl_postings.length ? `<table><thead><tr><th>When</th><th>Event</th><th>Account</th><th>Debit</th><th>Credit</th><th>Posted by</th></tr></thead><tbody>
        ${lc.gl_postings.map(p => `<tr><td>${escapeHTMLText(p.posted_at)}</td><td>${escapeHTMLText(p.event)}</td><td>${escapeHTMLText(p.account_code)}</td><td>${p.debit ? fmt(p.debit) : ''}</td><td>${p.credit ? fmt(p.credit) : ''}</td><td>${escapeHTMLText(p.posted_by)}</td></tr>`).join('')}
        </tbody></table>` : ''}
      ${lc.transfers.length ? `<div><b>Transfers:</b><ul class="s-e5bd97">${lc.transfers.map(t => `<li>${escapeHTMLText(t.at)} by ${escapeHTMLText(t.by)} - ${escapeHTMLText(t.detail)}</li>`).join('')}</ul></div>` : ''}
      ${lc.gaps.map(g => `<div class="s-b25180">${escapeHTMLText(g)}</div>`).join('')}
    </div>`;
  row.classList.remove('hidden');
}
