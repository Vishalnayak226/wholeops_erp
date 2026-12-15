// Guide (item 551.1): type a job in plain words and the ERP does it. By rules,
// with no AI model and no tokens (guide-read.js reads the sentence). It looks
// the names up with the same list searches the pickers use, shows what it will
// do, and does it on the person's press by filling the real screen and pressing
// that screen's own Save - so rights, prices, tax, checks and approvals are the
// screen's, and a job that cannot be saved stops on the form with the reason.
// A question goes to Ask, a "how do I" to Help. Opened from the menu and from
// the top search box (shortcuts.js).

const V = new URL(import.meta.url).search;
const [{ readJob }, { sessionStore }] = await Promise.all([import('./guide-read.js' + V), import('./txn-screen.js' + V)]);
const esc = v => escapeHTMLText(v == null ? '' : String(v));
const low = s => String(s || '').toLowerCase();
const label = d => getDoctypeLabel(d);

let waiting = '';   // a job handed over by the search box, done when the page opens
let last = null;    // { text, job } so Back shows the same card again
let stores = null;  // this person's stores, [{code, name}]
let seq = 0;        // a newer job drops a slower older answer

const getJSON = async url => {
  const res = await apiFetch(url);
  return res && res.ok ? res.json().catch(() => null) : null;
};
async function myStores() {
  if (!stores) {
    const d = await getJSON('/api/v1/me/stores');
    stores = ((d && d.stores) || []).map(s => ({ code: s.code || s.id, name: s.name || s.code || s.id }));
  }
  return stores;
}
const can = d => state.permissions.isAdmin || state.permissions.create.has(d);
const seen = id => { const el = document.getElementById(id); return !!el && !el.closest('.perm-hidden, .module-hidden'); };

// --- Finding names ------------------------------------------------------------

const codeOf = r => r.code || r.id;
const nameOf = r => r.name || r.item_name || r.vendor_name || r.customer_name || codeOf(r);

// { row } when one record is meant, { rows } when several fit, {} when none do.
async function findOne(doctype, text) {
  const t = low(text).trim();
  if (!t) return {};
  const words = t.split(/\s+/);
  const ask = q => getJSON(`/api/v1/doc/${doctype}?q=${encodeURIComponent(q)}&limit=20`);
  let rows = await ask(text.trim());
  if (!(rows || []).length) {
    const longest = [...words].sort((a, b) => b.length - a.length)[0].replace(/(?<=\w{3})s$/, '');
    if (longest.length >= 3 && longest !== t) {
      rows = (await ask(longest) || []).filter(r => {
        const hay = low([codeOf(r), nameOf(r), r.barcode, r.family, r.category].join(' '));
        return words.every(w => hay.includes(w.replace(/(?<=\w{3})s$/, '')));
      });
    }
  }
  rows = (rows || []).filter(r => !/^(inactive|disabled|closed)$/i.test(r.status || ''));
  const exact = rows.filter(r => [codeOf(r), r.id, nameOf(r), r.barcode].some(v => low(v) === t));
  if (exact.length === 1) return { row: exact[0] };
  if (rows.length === 1) return { row: rows[0] };
  return rows.length ? { rows: rows.slice(0, 6) } : {};
}

// A document by its number or the end of it ("42"), newest first.
async function findDocs(doctype, ref) {
  const rows = await getJSON(`/api/v1/doc/${encodeURIComponent(doctype)}?q=${encodeURIComponent(ref)}&limit=50&sort=recent`) || [];
  const n = /^\d+$/.test(ref) ? Number(ref) : NaN;
  const tail = id => { const m = String(id).match(/(\d+)\D*$/); return m ? Number(m[1]) : NaN; };
  return rows.filter(r => [r.id, r.code, r.po_number, r.grn_number, r.transfer_number, r.invoice_number].some(v => v && (low(v) === low(ref) || tail(v) === n)));
}
const docName = r => r.po_number || r.grn_number || r.transfer_number || r.invoice_number || r.code || r.id;

// --- The jobs it knows ----------------------------------------------------------

// go: true runs as it stands; otherwise the words go in the box to be changed.
function examples() {
  const s = stores || [];
  const a = s[0]?.name || 'HO', b = s[1]?.name;
  return [
    can('PurchaseOrder') && seen('menu-purchase-orders') && { text: 'Order 10 SKU from Supplier', name: 'Order goods' },
    can('GRN') && seen('menu-grn') && { text: 'Receive PO 42', name: 'Receive goods' },
    b && can('TransferOrder') && seen('menu-transfers') && { text: `Move 5 SKU from ${a} to ${b}`, name: 'Move stock' },
    seen('menu-stickers') && { text: 'Print stickers for GRN 7', name: 'Print stickers' },
    can('Customer') && seen('menu-customers') && { text: 'New customer Name 98450 12345', name: 'New customer' },
    can('Vendor') && seen('menu-vendors') && { text: 'New supplier Name', name: 'New supplier' },
    can('Item') && { text: 'New item Name mrp 500', name: 'New item' },
    { text: 'Approvals', name: 'Approve', go: true },
    seen('menu-reports') && { text: 'Sales today', name: 'Sales today', go: true },
    { text: 'How do I return goods?', name: 'How do I…' },
  ].filter(Boolean);
}

// --- Cards -----------------------------------------------------------------------

// A name box: the app's own picker, with what was read already in it, and the
// records that fit equally well one tap away.
function pickBox(id, title, doctype, got, typed) {
  const chips = (got.rows || []).map(r => `<button type="button" class="ask-chip" data-g-pick="${esc(id)}" data-code="${esc(codeOf(r))}">${esc(nameOf(r))}${nameOf(r) === codeOf(r) ? '' : ` · ${esc(codeOf(r))}`}</button>`).join('');
  const none = typed && !got.row && !got.rows ? `<span class="guide-miss">No ${esc(low(label(doctype)))} “${esc(typed)}”</span>` : '';
  return `<div class="form-group guide-field"><label class="form-label" for="${id}">${esc(title)}</label>
    <input id="${id}" class="form-input" data-g-link="${doctype}" autocomplete="off" value="${esc(got.row ? codeOf(got.row) : '')}">
    ${chips || none ? `<div class="ask-chips">${chips}${none}</div>` : ''}</div>`;
}
function lineRow(i, line, priced) {
  const got = line.got || {};
  return `<tr data-g-line="${i}">
    <td>${pickBox(`g-item-${i}`, 'Item', 'Item', got, line.item)}</td>
    <td><div class="form-group guide-field"><label class="form-label" for="g-qty-${i}">Qty</label><input id="g-qty-${i}" type="number" min="0" step="any" class="form-input guide-num" value="${esc(line.qty || '')}"></div></td>
    ${priced ? `<td><div class="form-group guide-field"><label class="form-label" for="g-rate-${i}">Price</label><input id="g-rate-${i}" type="number" min="0" step="any" class="form-input guide-num" value="${esc(line.rate || '')}"><span class="guide-note" data-g-note="${i}"></span></div></td>` : ''}
    <td><button type="button" class="action-btn" data-g-drop="${i}" aria-label="Remove line">Remove</button></td></tr>`;
}
function card(box, title, body, { doIt = 'Do it', check = true } = {}) {
  box.innerHTML = `<form class="table-panel guide-card" id="guide-card" novalidate>
    <h2>${esc(title)}</h2>${body}
    <div id="guide-error" class="login-error hidden" role="alert"></div>
    <div class="ask-actions"><button type="submit" class="btn btn-primary" id="guide-do">${esc(doIt)}</button>
      ${check ? '<button type="button" class="btn btn-outline" id="guide-check">Check first</button>' : ''}</div></form>`;
  box.querySelectorAll('[data-g-link]').forEach(el => attachLinkTypeahead(el, el.dataset.gLink, { noSetupHint: true }));
  box.onclick = e => {
    const pick = e.target.closest('[data-g-pick]');
    if (!pick) return;
    const el = box.querySelector(`#${CSS.escape(pick.dataset.gPick)}`);
    el.value = pick.dataset.code;
    el.dispatchEvent(new Event('change', { bubbles: true }));
    pick.parentElement.remove();
  };
  return box.querySelector('#guide-card');
}
// run(save) does the job; it returns a message when something is missing.
function wire(form, run) {
  const err = form.querySelector('#guide-error');
  const go = (btn, save) => guardAgainstDoubleSubmit(btn, save ? 'Doing it…' : 'Opening…', async () => {
    err.classList.add('hidden');
    const msg = await run(save);
    if (msg) { err.textContent = msg; err.classList.remove('hidden'); }
  });
  form.addEventListener('submit', e => { e.preventDefault(); go(form.querySelector('#guide-do'), true); });
  form.querySelector('#guide-check')?.addEventListener('click', e => go(e.currentTarget, false));
}
const val = (form, id) => (form.querySelector(`#${id}`)?.value || '').trim();

// The lines table of an order or a transfer; read() gives what is in it now.
function linesPart(lines, priced) {
  if (!lines.length) lines.push({ item: '', qty: 1 });
  const html = () => `<div class="table-wrapper guide-lines"><table><tbody id="g-lines">${lines.map((l, i) => lineRow(i, l, priced)).join('')}</tbody></table></div>
    <button type="button" class="btn btn-secondary btn-sm" id="g-add">+ Add line</button>`;
  const read = form => lines.forEach((l, i) => {
    l.sku = val(form, `g-item-${i}`);
    l.qty = Number(val(form, `g-qty-${i}`)) || 0;
    if (priced) l.rate = val(form, `g-rate-${i}`);
  });
  const redraw = form => {
    form.querySelector('#g-lines').innerHTML = lines.map((l, i) => lineRow(i, l, priced)).join('');
    form.querySelectorAll('#g-lines [data-g-link]').forEach(el => attachLinkTypeahead(el, 'Item', { noSetupHint: true }));
  };
  const listen = form => form.addEventListener('click', e => {
    const drop = e.target.closest('[data-g-drop]');
    if (!drop && !e.target.closest('#g-add')) return;
    read(form);
    lines.forEach(l => { if (l.sku) l.got = { row: { code: l.sku } }; });
    if (drop) lines.splice(Number(drop.dataset.gDrop), 1); else lines.push({ item: '', qty: 1 });
    redraw(form);
    if (!drop) form.querySelector(`#g-item-${lines.length - 1}`).focus();
  });
  const wrong = () => {
    if (!lines.length) return 'Add an item.';
    const i = lines.findIndex(l => !l.sku || !(l.qty > 0));
    return i < 0 ? '' : `Line ${i + 1} needs an item and a quantity.`;
  };
  return { html, read, listen, wrong };
}

async function orderCard(box, job, mine) {
  const [vendor] = await Promise.all([findOne('Vendor', job.vendorText), ...job.lines.map(async l => { l.got = await findOne('Item', l.item); })]);
  if (mine !== seq) return;
  const lines = linesPart(job.lines, true);
  const home = sessionStore() || '';
  const form = card(box, 'New purchase order', `<div class="guide-head">
    ${pickBox('g-vendor', label('Vendor'), 'Vendor', vendor, job.vendorText)}
    ${pickBox('g-store', 'For store', 'Location', { row: job.store || (home ? { code: home } : null) }, '')}</div>${lines.html()}`);
  lines.listen(form);
  // The vendor's agreed or last price, for a line typed without one.
  const price = async () => {
    lines.read(form);
    const v = val(form, 'g-vendor'), rows = job.lines.filter(l => l.sku);
    if (!v || !rows.length || rows.every(l => Number(l.rate) > 0)) return;
    const res = await apiFetch('/api/v1/procurement/purchase-order/preview', { method: 'POST', body: JSON.stringify({
      vendor: v, vendor_id: v, location: val(form, 'g-store'), target_warehouse: val(form, 'g-store'),
      items: JSON.stringify(rows.map(l => ({ sku: l.sku, qty: l.qty || 1, rate: Number(l.rate) || 0 }))) }) });
    const p = res && res.ok ? await res.json().catch(() => null) : null;
    if (!p || !form.isConnected) return;
    (p.lines || []).forEach((x, k) => {
      const i = job.lines.indexOf(rows[k]), el = form.querySelector(`#g-rate-${i}`);
      if (!el || Number(el.value) > 0) return;
      const rate = x.agreement_rate || x.last_rate || 0;
      if (!rate) return;
      el.value = rate;
      form.querySelector(`[data-g-note="${i}"]`).textContent = x.agreement_rate ? 'Agreed price' : `Last price${x.last_rate_po ? ` · ${x.last_rate_po}` : ''}`;
    });
  };
  price();
  form.addEventListener('change', e => { if (e.target.matches('[data-g-link]')) price(); });
  wire(form, async save => {
    lines.read(form);
    const store = val(form, 'g-store');
    if (!val(form, 'g-vendor')) return `Choose the ${low(label('Vendor'))}.`;
    const bad = lines.wrong();
    if (bad) return bad;
    if (save && job.lines.some(l => !(Number(l.rate) > 0))) return 'Every line needs a price.';
    await loadViewModule('/view-procurement.js?v=1');
    await window.newPOWith({ vendor: val(form, 'g-vendor'), location: store, target_warehouse: store,
      lines: job.lines.map(l => ({ sku: l.sku, qty: String(l.qty), rate: String(l.rate || ''), mrp: '' })) }, save);
    return '';
  });
}

async function moveCard(box, job, mine) {
  const place = async (store, text) => (store ? { row: store } : text ? findOne('Location', text) : {});
  const home = sessionStore() || '';
  const [from, to] = await Promise.all([place(job.from || (!job.fromText && home ? { code: home } : null), job.fromText), place(job.to, job.toText),
    ...job.lines.map(async l => { l.got = await findOne('Item', l.item); })]);
  if (mine !== seq) return;
  const lines = linesPart(job.lines, false);
  const form = card(box, 'New stock transfer', `<div class="guide-head">${pickBox('g-from', 'From', 'Location', from, job.fromText)}${pickBox('g-to', 'To', 'Location', to, job.toText)}</div>${lines.html()}`);
  lines.listen(form);
  wire(form, async save => {
    lines.read(form);
    const a = val(form, 'g-from'), b = val(form, 'g-to');
    if (!a || !b) return 'Choose both stores.';
    if (a === b) return 'From and To are the same store.';
    const bad = lines.wrong();
    if (bad) return bad;
    sessionStorage.setItem('erp_stock_transfer_context', JSON.stringify({ location: a, to: b, lines: job.lines.map(l => ({ sku: l.sku, qty: l.qty })), save }));
    await renderView('transfers');
    setActiveMenu('menu-transfers');
    return '';
  });
}

// What was typed, under the names this record type's own form uses.
const FIELD_NAMES = {
  name: ['name', 'customer_name', 'vendor_name', 'item_name', 'employee_name', 'title'],
  phone: ['phone', 'mobile', 'contact_phone', 'contact_number', 'phone_number'],
  email: ['email', 'contact_email', 'email_id'],
  gstin: ['gstin', 'gst_number', 'gst_no'],
  price: ['mrp', 'selling_price', 'price', 'standard_rate'],
};
async function recordCard(box, job) {
  const d = job.doctype;
  if (!can(d)) { say(box, `Your role cannot make a new ${low(label(d))}.`); return; }
  if (!Object.keys(job.fields).length || !canCreateDoctype(d)) { await window.openNewRecord(d); return; }
  const meta = await getJSON(`/api/v1/doc/${encodeURIComponent(d)}/meta`) || [];
  const values = {};
  for (const [k, v] of Object.entries(job.fields)) {
    const f = (FIELD_NAMES[k] || [k]).find(n => meta.some(m => m.fieldname === n));
    if (f) values[f] = v;
  }
  // The same name or phone already on file: opening it beats making a second.
  const twin = job.fields.name || job.fields.phone ? (await findOne(d, job.fields.phone || job.fields.name)).row : null;
  await openDestination({ t: 'setup', doctype: d });
  await window.openDynamicModal(undefined, values);
  if (twin) showToast(`${nameOf(twin)} (${codeOf(twin)}) is already there. Check before you save.`, { variant: 'warning' });
}

const openDestination = d => window.openDest(d);
function say(box, text, links = []) {
  box.innerHTML = `<p class="ask-text">${esc(text)}</p>${links.length ? `<div class="ask-actions">${links.map((l, i) => `<button type="button" class="btn btn-secondary" data-g-link-to="${i}">${esc(l.label)}</button>`).join('')}</div>` : ''}`;
  box.onclick = e => { const b = e.target.closest('[data-g-link-to]'); if (b) links[Number(b.dataset.gLinkTo)].run(); };
}

// One document is acted on at once; several are offered; none says so.
async function withDoc(box, doctype, ref, verbText, act, fits = () => true) {
  if (!ref) return false;
  const found = await findDocs(doctype, ref);
  const ok = found.filter(fits);
  if (ok.length === 1) { await act(ok[0]); return true; }
  if (ok.length) { say(box, `${ok.length} ${label(doctype)} match ${ref}.`, ok.slice(0, 8).map(r => ({ label: `${docName(r)}${r.status ? ` · ${r.status}` : ''}`, run: () => act(r) }))); return true; }
  if (found.length) { say(box, `${docName(found[0])} is ${found[0].status || 'not ready'}. It cannot be ${verbText}.`, [{ label: 'Open it', run: () => openDestination({ t: 'doc', doctype, doc: found[0].id }) }]); return true; }
  say(box, `No ${label(doctype)} ${ref} that you can open.`);
  return true;
}

async function approveJob(box, job) {
  const rows = await getJSON('/api/v1/approval/pending');
  const list = (Array.isArray(rows) ? rows : rows?.items || rows?.pending || []).filter(r => !job.doctype || r.doctype === job.doctype);
  const n = /^\d+$/.test(job.ref) ? Number(job.ref) : NaN;
  const hits = job.ref ? list.filter(r => [r.id, r.code, r.name].some(v => v && (low(v) === low(job.ref) || Number((String(v).match(/(\d+)\D*$/) || [])[1]) === n))) : list;
  const open = async r => { const m = await import('./approval-drawer.js' + V); m.openApprovalDrawer(r, () => approveJob(box, { ...job, ref: '' })); };
  if (!hits.length) { say(box, job.ref ? `${job.ref} is not waiting for you.` : 'Nothing is waiting for you.', list.length && job.ref ? [{ label: `All waiting (${list.length})`, run: () => approveJob(box, { ...job, ref: '' }) }] : []); return; }
  if (hits.length === 1 && job.ref) { await open(hits[0]); box.innerHTML = ''; return; }
  // Many of several kinds: the kinds first, the most waiting on top.
  const kinds = new Map();
  hits.forEach(r => kinds.set(r.doctype, (kinds.get(r.doctype) || 0) + 1));
  if (hits.length > 8 && kinds.size > 1) {
    say(box, `${hits.length} waiting for you`, [...kinds].sort((a, b) => b[1] - a[1]).map(([d, n]) => ({ label: `${label(d)} · ${n}`, run: () => approveJob(box, { ...job, doctype: d }) })));
    return;
  }
  say(box, `${hits.length} waiting for you`, hits.slice(0, 12).map(r => ({ label: `${label(r.doctype)} ${r.code || r.name || r.id}`, run: () => open(r) })));
}

async function helpJob(box, q) {
  const m = await loadViewModule('/view-help.js?v=1');
  const index = await m.loadHelpSearchIndex();
  const asked = q.replace(/^(?:how (?:do|to|can|should)(?: i| we)?|where (?:do|can|should) i|explain|teach(?: me)?|show me how(?: to)?|steps (?:to|for)|what is(?: an?| the)?|what does)\b/i, ' ').replace(/\b(?:a|an|the|to|for|of|in|on|my|is|are|do|i)\b/gi, ' ');
  const hits = index ? m.searchHelp(index, asked).slice(0, 6) : [];
  if (!hits.length) { say(box, 'No help page matches.', [{ label: 'Open Help', run: () => renderView('help') }]); return; }
  say(box, hits.length === 1 ? 'This page explains it' : 'These pages explain it', hits.map(h => ({ label: h.title || h.slug, run: () => window.openHelpArticle(h.slug) })));
}

async function askJob(box, q) {
  if (!seen('menu-reports')) { say(box, 'I did not understand that. Try one of these.'); box.append(chips()); return; }
  await loadViewStyles('view-ask.css');
  const [m, res] = await Promise.all([loadViewModule('/view-ask.js?v=1'), apiFetch(`/api/v1/reports/ask?q=${encodeURIComponent(q)}`)]);
  if (!res) return;
  if (!res.ok) { await showApiError(res, 'Could not answer that.'); return; }
  m.renderAskAnswer(box, await res.json());
  box.onclick = e => {
    const again = e.target.closest('[data-ask]');
    if (again) { start(again.dataset.ask); return; }
    const link = e.target.closest('[data-ask-report]');
    if (!link) return;
    let params = {};
    try { params = JSON.parse(link.dataset.askParams || '{}'); } catch (_) { /* opens unfiltered */ }
    loadViewModule('/view-reports.js?v=1').then(() => window.execDashboardOpenReport(link.dataset.askReport, params));
  };
}

// --- The page ---------------------------------------------------------------------

let root = null;
function chips() {
  const el = document.createElement('div');
  el.className = 'ask-chips guide-jobs';
  el.innerHTML = examples().map(x => `<button type="button" class="ask-chip" data-g-job="${esc(x.text)}"${x.go ? ' data-go="1"' : ''}>${esc(x.name)}</button>`).join('');
  return el;
}

async function start(text) {
  const box = root.querySelector('#guide-out'), input = root.querySelector('#guide-q');
  const t = text.trim();
  if (!t) { input.focus(); return; }
  input.value = t;
  const mine = ++seq;
  last = { text: t };
  box.onclick = null;
  box.innerHTML = '<p class="ask-wait">Reading&hellip;</p>';
  const job = readJob(t, { stores: await myStores(), types: (state.activeDoctypes || []).map(d => ({ name: d.name, label: label(d.name) })) });
  if (mine !== seq) return;
  const denied = (d, menu) => !can(d) || !seen(menu);
  try {
    if (job.job === 'po') return denied('PurchaseOrder', 'menu-purchase-orders') ? say(box, 'Your role cannot make a purchase order.') : await orderCard(box, job, mine);
    if (job.job === 'transfer') return denied('TransferOrder', 'menu-transfers') ? say(box, 'Your role cannot make a stock transfer.') : await moveCard(box, job, mine);
    if (job.job === 'new') { box.innerHTML = ''; return await recordCard(box, job); }
    if (job.job === 'approve') return await approveJob(box, job);
    if (job.job === 'help') return await helpJob(box, job.q);
    if (job.job === 'ask') return await askJob(box, job.q);
    if (job.job === 'receive') {
      if (denied('GRN', 'menu-grn')) return say(box, 'Your role cannot receive goods.');
      const receive = async r => { await loadViewModule('/view-procurement.js?v=1'); window.startGRNFromPO(r.id); setActiveMenu('menu-grn'); };
      if (await withDoc(box, 'PurchaseOrder', job.ref, 'received', receive, r => /approved|partial/i.test(r.status || ''))) return;
      return window.openNewRecord('GRN');
    }
    if (job.job === 'stickers') {
      const source = d => async r => { sessionStorage.setItem('erp-sticker-source', JSON.stringify({ doctype: d, id: String(r.id) })); await renderView('stickers'); setActiveMenu('menu-stickers'); };
      const d = job.doctype || 'GRN';
      if (job.ref && await withDoc(box, d, job.ref, 'printed', source(d))) return;
      await renderView('stickers'); setActiveMenu('menu-stickers'); return;
    }
    if (job.job === 'print') {
      const print = async r => { const m = await import('./trade-docs.js' + V); box.innerHTML = ''; m.printTransactionDocument(job.doctype, r.id); };
      if (job.doctype && await withDoc(box, job.doctype, job.ref, 'printed', print)) return;
      return say(box, 'Which one? Type its number, like “print GRN 7”.');
    }
    if (job.job === 'open' && job.name) {
      const got = await findOne(job.doctype, job.name);
      const open = r => openDestination({ t: 'doc', doctype: job.doctype, doc: r.id });
      if (got.row) return await open(got.row);
      return got.rows ? say(box, `${got.rows.length} match “${job.name}”.`, got.rows.map(r => ({ label: `${nameOf(r)} · ${codeOf(r)}`, run: () => open(r) }))) : say(box, `No ${low(label(job.doctype))} “${job.name}”.`);
    }
    if (job.job === 'open') {
      if (!job.doctype) { const d = await getJSON(`/api/v1/doc-find?id=${encodeURIComponent(job.ref)}`); if (d) return await openDestination({ t: 'doc', doctype: d.doctype, doc: d.id }); return say(box, `No document numbered ${job.ref} that you can open.`); }
      return await withDoc(box, job.doctype, job.ref, 'opened', r => openDestination({ t: 'doc', doctype: job.doctype, doc: r.id }));
    }
    if (job.job === 'screen') return window.openScreenNamed(job.q) || await askJob(box, job.ask);
    say(box, 'I can do these.');
    box.append(chips());
  } catch (e) {
    if (mine !== seq) return;
    console.error('[551] guide', e);
    say(box, 'That did not work. Nothing was saved.');
  }
}

/** The search box hands a typed job over; the page opens and does it. */
export function guideDo(text) {
  waiting = text;
  const el = document.getElementById('menu-guide');
  if (el) el.click(); else renderView('guide');
}

export async function renderGuideView(container) {
  await Promise.all([loadViewStyles('view-ask.css'), loadViewStyles('view-guide.css'), myStores()]);
  const el = document.createElement('div');
  el.className = 'ask-panel guide-panel';
  el.innerHTML = `<div class="page-header"><div class="page-title-section"><h1 class="page-title">Guide</h1></div></div>
    <form class="ask-form" id="guide-form" role="search">
      <input type="text" id="guide-q" class="form-input" maxlength="1000" autocomplete="off" placeholder="What should I do?" aria-label="Job">
      <button type="submit" class="btn btn-primary">Go</button></form>
    <div id="guide-chips"></div><div id="guide-out" class="guide-out" aria-live="polite"></div>`;
  el.querySelector('#guide-chips').append(chips());
  container.appendChild(el);
  root = el;
  const input = el.querySelector('#guide-q');
  el.querySelector('#guide-form').addEventListener('submit', e => { e.preventDefault(); start(input.value); });
  el.addEventListener('click', e => {
    const chip = e.target.closest('[data-g-job]');
    if (!chip) return;
    if (chip.dataset.go) { start(chip.dataset.gJob); return; }
    input.value = chip.dataset.gJob;
    input.focus();
    // The first word to change is selected, so typing replaces it.
    const m = input.value.match(/\b(SKU|Supplier|Name|42|7)\b/);
    if (m) input.setSelectionRange(m.index, m.index + m[0].length);
  });
  const job = waiting;
  waiting = '';
  if (job) setTimeout(() => start(job), 0);
  else { if (last) input.value = last.text; input.focus(); }
}
