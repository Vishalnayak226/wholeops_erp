// Guide (items 551.1, 555.1-555.3): type a job in plain words and the ERP does
// it. By rules, with no AI model and no tokens (guide-read.js reads the
// sentence). This file has the page, orders, transfers, approvals and help;
// guide-jobs.js has every other record, screen, button, report and setting. It looks
// the names up with the same list searches the pickers use, shows what it will
// do, and does it on the person's press by filling the real screen and pressing
// that screen's own Save - so rights, prices, tax, checks and approvals are the
// screen's, and a job that cannot be saved stops on the form with the reason.
// A question goes to Ask, a "how do I" to Help. Opened from the menu and from
// the top search box (shortcuts.js). While a job is typed guide-box.js offers
// the next word and puts slips right (557.1-557.3); when a job cannot be done
// guide-why.js gives the reason in plain words (557.4).

const V = new URL(import.meta.url).search;
const [{ readJob, readSteps }, { sessionStore }, { widerJobs }, { typingHelp }, why] = await Promise.all([import('./guide-read.js' + V), import('./txn-screen.js' + V),
  import('./guide-jobs.js' + V), import('./guide-box.js' + V), import('./guide-why.js' + V)]);
const esc = v => escapeHTMLText(v == null ? '' : String(v));
const low = s => String(s || '').toLowerCase();
const label = d => getDoctypeLabel(d);

let waiting = null; // { text, more }: handed over by the search box, done when the page opens
let last = null;    // { text, job } so Back shows the same card again
let stores = null;  // this person's stores, [{code, name}]
let seq = 0;        // a newer job drops a slower older answer

const getJSON = async url => {
  const res = await apiFetch(url);
  return res && res.ok ? res.json().catch(() => null) : null;
};
// A look-up the job depends on (557.4): no answer, or a refusal, is said as
// what it is, never as "no such record". null: the server has no such thing.
async function mustGet(url) {
  const res = await apiFetch(url);
  if (!res) throw new why.Stopped(why.failed(0));
  if (res.ok) return await res.json().catch(() => null);
  if (res.status === 404) return null;
  const d = (url.match(/^\/api\/v1\/doc\/([^/?]+)/) || [])[1];
  throw new why.Stopped(why.failed(res.status, await getErrorMessage(res, ''), { what: d && `see ${low(label(decodeURIComponent(d)))} records`, role: role() }));
}
async function myStores() {
  if (!stores) {
    const d = await getJSON('/api/v1/me/stores');
    if (!d) return []; // asked again next time
    stores = (d.stores || []).map(s => ({ code: s.code || s.id, name: s.name || s.code || s.id }));
  }
  return stores;
}
const can = d => state.permissions.isAdmin || state.permissions.create.has(d);
const role = () => localStorage.getItem('erp_role') || '';
// Why a screen is not this person's, or '' when it is.
function blocked(menuId, doctype, what) {
  const el = document.getElementById(menuId);
  if (el && el.closest('.module-hidden')) return why.switchedOff((el.querySelector('span') || el).textContent.trim());
  return can(doctype) && seen(menuId) ? '' : why.noRight(what, role());
}
const seen = id => { const el = document.getElementById(id); return !!el && !el.closest('.perm-hidden, .module-hidden'); };

// --- Finding names ------------------------------------------------------------

const codeOf = r => r.code || r.id;
const nameOf = r => r.name || r.item_name || r.vendor_name || r.customer_name || codeOf(r);

// { row } when one record is meant, { rows } when several fit, {} when none do.
// With slips in the name, { rows, near: true }: the nearest on file (557.2).
async function findOne(doctype, text, { near = true } = {}) {
  const t = low(text).trim();
  if (!t) return {};
  const words = t.split(/\s+/);
  const ask = q => mustGet(`/api/v1/doc/${doctype}?q=${encodeURIComponent(q)}&limit=20`);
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
  if (rows.length) return { rows: rows.slice(0, 6) };
  const close = near ? await typing.nearest(doctype, text) : [];
  // sure: one is plainly nearer than the rest.
  return close.length ? { rows: close.map(x => x.row), near: true, sure: close.length === 1 || close[1].score - close[0].score >= 1 } : {};
}

// A document by its number or the end of it ("42"), newest first.
async function findDocs(doctype, ref) {
  const rows = await mustGet(`/api/v1/doc/${encodeURIComponent(doctype)}?q=${encodeURIComponent(ref)}&limit=50&sort=recent`) || [];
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
    canUpdateDoctype('Customer') && { text: 'Change phone of customer Name to 98450 12345', name: 'Change a detail' },
    canUpdateDoctype('PurchaseOrder') && seen('menu-purchase-orders') && { text: 'Cancel PO 42', name: 'Act on a document' },
    seen('menu-reports') && { text: 'Stock ledger report last month', name: 'Run a report' },
    seen('menu-configuration') && { text: 'Turn on short codes', name: 'Change a setting' },
    { text: 'What can I do on Goods Receipt?', name: 'What can I do on…' },
    { text: 'How do I return goods?', name: 'How do I…' },
  ].filter(Boolean);
}

// --- Cards -----------------------------------------------------------------------

// A name box: the app's own picker, with what was read already in it, and the
// records that fit equally well one tap away.
function pickBox(id, title, doctype, got, typed) {
  const sure = got.row || (got.near && got.sure ? got.rows[0] : null); // a slip: filled, and said
  const chips = (got.rows || []).filter(r => r !== sure).map(r => `<button type="button" class="ask-chip" data-g-pick="${esc(id)}" data-code="${esc(codeOf(r))}">${esc(nameOf(r))}${nameOf(r) === codeOf(r) ? '' : ` · ${esc(codeOf(r))}`}</button>`).join('');
  const none = !typed || got.row ? '' : sure ? `<span class="guide-note">You typed “${esc(typed)}”</span>`
    : got.near || !got.rows ? `<span class="guide-miss">${esc(doctype === 'Location' && !got.near ? why.noStore(typed) : why.notFound(label(doctype), typed, { near: got.near, add: can(doctype) }))}</span>` : '';
  return `<div class="form-group guide-field"><label class="form-label" for="${id}">${esc(title)}</label>
    <input id="${id}" class="form-input" data-g-link="${doctype}" autocomplete="off" value="${esc(sure ? codeOf(sure) : '')}">
    ${none}${chips ? `<div class="ask-chips">${chips}</div>` : ''}</div>`;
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
// What to tell a person when a job stops on the way.
function reasonOf(e) {
  if (e instanceof why.Stopped) return e.message;
  console.error('[551] guide', e);
  return why.broke;
}
// run(save) does the job; it returns a message when something is missing.
function wire(form, run) {
  const err = form.querySelector('#guide-error');
  const go = (btn, save) => guardAgainstDoubleSubmit(btn, save ? 'Doing it…' : 'Opening…', async () => {
    err.classList.add('hidden');
    const msg = await run(save).catch(reasonOf);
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
  // "from Acme for Mysore", and Mysore is no store of theirs: the supplier is Acme.
  let supplier = vendor, noStore = '';
  const tail = !vendor.row && job.vendorText.match(/^(.+?)\s+(?:for|at|in)\s+(.+)$/i);
  if (tail) { const got = await findOne('Vendor', tail[1]); if (got.row || got.sure) { supplier = got; job.vendorText = tail[1]; noStore = tail[2]; } }
  if (mine !== seq) return;
  const lines = linesPart(job.lines, true);
  const home = sessionStore() || '';
  const form = card(box, 'New purchase order', `<div class="guide-head">
    ${pickBox('g-vendor', label('Vendor'), 'Vendor', supplier, job.vendorText)}
    ${pickBox('g-store', 'For store', 'Location', noStore ? {} : { row: job.store || (home ? { code: home } : null) }, noStore)}</div>${lines.html()}`);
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
  if (!can(d)) { say(box, why.noRight(`make a new ${low(label(d))}`, role())); return; }
  if (!canCreateDoctype(d)) { await jobs.newOnItsScreen(d, job.text); return; }
  if (!job.text) { await window.openNewRecord(d); return; }
  // 555.1: any field typed by its label, for any record type; the rest names it.
  const { fields, values, rest, missed } = await jobs.typedFields(d, job.text);
  const meta = fields.map(f => ({ fieldname: f.name }));
  job.fields = jobs.plain(d, rest);
  if (job.fields.name && !FIELD_NAMES.name.some(n => fields.some(f => f.name === n))) {
    const f = jobs.nameField(fields);
    if (f && !(f.name in values)) values[f.name] = job.fields.name;
  }
  for (const [k, v] of Object.entries(job.fields)) {
    const f = (FIELD_NAMES[k] || [k]).find(n => meta.some(m => m.fieldname === n));
    if (f && !(f in values)) values[f] = v;
  }
  // The same name or phone already on file: opening it beats making a second.
  const twin = job.fields.name || job.fields.phone ? (await findOne(d, job.fields.phone || job.fields.name, { near: false })).row : null;
  await openDestination({ t: 'setup', doctype: d });
  await window.openDynamicModal(undefined, values);
  jobs.unfilled(missed);
  if (twin) showToast(`${nameOf(twin)} (${codeOf(twin)}) is already there. Check before you save.`, { variant: 'warning' });
}

const openDestination = d => window.openDest(d);
function say(box, text, links = []) {
  box.innerHTML = `<p class="ask-text">${esc(text)}</p>${links.length ? `<div class="ask-actions">${links.map((l, i) => `<button type="button" class="btn btn-secondary" data-g-link-to="${i}">${esc(l.label)}</button>`).join('')}</div>` : ''}`;
  box.onclick = async e => {
    const b = e.target.closest('[data-g-link-to]');
    if (!b) return;
    try { await links[Number(b.dataset.gLinkTo)].run(); } catch (err) { say(box, reasonOf(err)); }
  };
}
// What the ERP does not hold: a web search, in a new tab, only when pressed -
// nothing typed here goes outside by itself (557.5).
const webSearch = q => ({ label: 'Search the web', run: () => { window.open(`https://www.google.com/search?q=${encodeURIComponent(q)}`, '_blank', 'noopener'); } });

// One document is acted on at once; several are offered; none says so.
async function withDoc(box, doctype, ref, verbText, act, fits = () => true) {
  if (!ref) return false;
  const found = await findDocs(doctype, ref);
  const ok = found.filter(fits);
  if (ok.length === 1) { await act(ok[0]); return true; }
  if (ok.length) { say(box, `${ok.length} ${label(doctype)} match ${ref}.`, ok.slice(0, 8).map(r => ({ label: `${docName(r)}${r.status ? ` · ${r.status}` : ''}`, run: () => act(r) }))); return true; }
  if (found.length) {
    const r = found[0], name = docName(r), s = r.status || '', next = /draft/i.test(s) ? 'Submit' : /pending|waiting|submitted/i.test(s) ? 'Approve' : '';
    say(box, why.notReady(name, verbText, s), [...(next ? [{ label: `${next} it`, run: () => start(`${next.toLowerCase()} ${name}`) }] : []), { label: 'Open it', run: () => openDestination({ t: 'doc', doctype, doc: r.id }) }]);
    return true;
  }
  say(box, why.noDocument(label(doctype), ref), [{ label: `All ${label(doctype)} records`, run: () => openDestination({ t: 'setup', doctype }) }]);
  return true;
}

async function approveJob(box, job) {
  const rows = await mustGet('/api/v1/approval/pending');
  const list = (Array.isArray(rows) ? rows : rows?.items || rows?.pending || []).filter(r => !job.doctype || r.doctype === job.doctype);
  const n = /^\d+$/.test(job.ref) ? Number(job.ref) : NaN;
  const hits = job.ref ? list.filter(r => [r.id, r.code, r.name].some(v => v && (low(v) === low(job.ref) || Number((String(v).match(/(\d+)\D*$/) || [])[1]) === n))) : list;
  const open = async r => { const m = await import('./approval-drawer.js' + V); m.openApprovalDrawer(r, () => approveJob(box, { ...job, ref: '' })); };
  if (!hits.length) { say(box, job.ref ? `${label(job.doctype)} ${job.ref} is not waiting for your approval. It may be decided already, or wait for someone else.`.trim() : 'Nothing is waiting for you.', list.length && job.ref ? [{ label: `All waiting (${list.length})`, run: () => approveJob(box, { ...job, ref: '' }) }] : []); return; }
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
  if (!index) throw new why.Stopped(why.failed(0));
  const asked = q.replace(/^(?:how (?:do|to|can|should)(?: i| we)?|where (?:do|can|should) i|explain|teach(?: me)?|show me how(?: to)?|steps (?:to|for)|what is(?: an?| the)?|what does)\b/i, ' ').replace(/\b(?:a|an|the|to|for|of|in|on|my|is|are|do|i)\b/gi, ' ');
  const hits = m.searchHelp(index, asked).slice(0, 6);
  if (!hits.length) { say(box, 'The help pages do not cover that.', [webSearch(q), { label: 'Open Help', run: () => renderView('help') }]); return; }
  const open = (h, at) => window.openHelpArticle(h.slug, at || '');
  const more = hits.slice(1, 4).map(h => ({ label: h.title || h.slug, run: () => open(h) }));
  // 557.5: the part that answers it, here; the page is one press away.
  const [page, { answerIn }] = await Promise.all([getJSON(`/api/v1/help/article/${encodeURIComponent(hits[0].slug)}`), import('./guide-answer.js' + V), loadViewStyles('kb.css')]);
  const got = page && page.html ? answerIn(page.html, asked) : null;
  if (!got) { say(box, 'These pages explain it', hits.map(h => ({ label: h.title || h.slug, run: () => open(h) }))); return; }
  say(box, got.head || hits[0].title, [{ label: 'Open the page', run: () => open(hits[0], got.slug) }, ...more, webSearch(q)]);
  const el = document.createElement('div');
  el.className = 'kb-body guide-answer';
  el.append(...got.nodes);
  el.addEventListener('click', e => {
    const a = e.target.closest('a[href^="/help/"]');
    if (!a || e.ctrlKey || e.metaKey || e.shiftKey) return;
    e.preventDefault();
    const [slug, at] = a.getAttribute('href').slice(6).split('#');
    window.openHelpArticle(decodeURIComponent(slug), at || '');
  });
  box.querySelector('.ask-text').after(el);
}

async function askJob(box, q, mine) {
  if (await jobs.command(box, q, mine)) return;
  if (!seen('menu-reports')) return await jobs.nearest(box, q);
  await loadViewStyles('view-ask.css');
  const [m, res] = await Promise.all([loadViewModule('/view-ask.js?v=1'), apiFetch(`/api/v1/reports/ask?q=${encodeURIComponent(q)}`)]);
  if (!res) throw new why.Stopped(why.failed(0));
  if (!res.ok) throw new why.Stopped(why.failed(res.status, await getErrorMessage(res, '')));
  const answer = await res.json();
  if (mine !== seq) return;
  // Ask could not read it: the nearest things the ERP has.
  if ((answer.hints || []).length) return await jobs.screen(box, { q, asked: true }, mine) || await jobs.nearest(box, q);
  m.renderAskAnswer(box, answer);
  jobs.also(box, q);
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
const jobs = widerJobs({ getJSON, mustGet, why, role, webSearch, strange: t => typing.strange(t), findOne, findDocs, docName, nameOf, codeOf, label, esc, low, seen, can, say, card, wire, val, pickBox, withDoc, openDestination, chips,
  stores: () => stores, current: () => seq, run: guideDo });
const typing = typingHelp({ getJSON, label, codeOf, nameOf, docName, can, seen, stores: () => stores, knows: jobs.knows, metaOf: jobs.metaOf });
let reader = null; // the page's box, reading along
/** The search box on every screen: what Guide makes of a job being typed there (shortcuts.js). */
export async function guideOffers(text) {
  await myStores();
  return typing.offersFor(text);
}
function chips() {
  const el = document.createElement('div');
  el.className = 'ask-chips guide-jobs';
  el.innerHTML = examples().map(x => `<button type="button" class="ask-chip" data-g-job="${esc(x.text)}"${x.go ? ' data-go="1"' : ''}>${esc(x.name)}</button>`).join('');
  return el;
}

// more = the jobs still to come when this one is a step of several.
async function start(text, more = null) {
  const box = root.querySelector('#guide-out'), input = root.querySelector('#guide-q');
  const steps = more ? [text.trim(), ...more] : readSteps(text), t = steps[0] || '';
  if (!t) { input.focus(); return; }
  input.value = more ? t : text.trim();
  reader?.show();
  jobs.steps(steps.slice(1));
  const mine = ++seq;
  last = { text: input.value };
  box.onclick = null;
  box.innerHTML = '<p class="ask-wait">Reading&hellip;</p>';
  const job = readJob(t, { stores: await myStores(), types: (state.activeDoctypes || []).map(d => ({ name: d.name, label: label(d.name) })) });
  if (mine !== seq) return;
  let no = '';
  try {
    if (job.job === 'po') return (no = blocked('menu-purchase-orders', 'PurchaseOrder', 'make a purchase order')) ? say(box, no) : await orderCard(box, job, mine);
    if (job.job === 'transfer') return (no = blocked('menu-transfers', 'TransferOrder', 'make a stock transfer')) ? say(box, no) : await moveCard(box, job, mine);
    if (job.job === 'new') { box.innerHTML = ''; return await recordCard(box, job); }
    if (job.job === 'approve') return await approveJob(box, job);
    if (job.job === 'help') return await helpJob(box, job.q);
    if (job.job === 'ask') return await askJob(box, job.q, mine);
    if (job.job === 'act') return await jobs.action(box, job, mine);
    if (/^(?:change|import|setting|report|about)$/.test(job.job)) return await jobs[job.job](box, job, mine);
    // A number alone says which record type it is ("print stickers for PO/HO/26-27/00103").
    if (!job.doctype && /^(?:stickers|print|approve)$/.test(job.job) && /[/-]/.test(job.ref || '')) {
      const d = await mustGet(`/api/v1/doc-find?id=${encodeURIComponent(job.ref)}`);
      if (d) { job.doctype = d.doctype; job.ref = d.id; }
    }
    if (job.job === 'receive') {
      if ((no = blocked('menu-grn', 'GRN', 'receive goods'))) return say(box, no);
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
      return got.rows ? say(box, got.near ? why.notFound(label(job.doctype), job.name, { near: true }) : why.several(got.rows.length, label(job.doctype), job.name), got.rows.map(r => ({ label: `${nameOf(r)} · ${codeOf(r)}`, run: () => open(r) }))) : say(box, why.notFound(label(job.doctype), job.name, { add: can(job.doctype) }), can(job.doctype) ? [{ label: `New ${low(label(job.doctype))} ${job.name}`, run: () => recordCard(box, { job: 'new', doctype: job.doctype, fields: {}, text: job.name }) }] : []);
    }
    if (job.job === 'open') {
      if (!job.doctype) { const d = await mustGet(`/api/v1/doc-find?id=${encodeURIComponent(job.ref)}`); if (d) return await openDestination({ t: 'doc', doctype: d.doctype, doc: d.id }); return say(box, why.noDocument('', job.ref)); }
      return await withDoc(box, job.doctype, job.ref, 'opened', r => openDestination({ t: 'doc', doctype: job.doctype, doc: r.id }));
    }
    if (job.job === 'screen') return await jobs.screen(box, job, mine) || await askJob(box, job.ask, mine);
    say(box, 'I can do these.');
    box.append(chips());
  } catch (e) {
    if (mine !== seq) return;
    say(box, reasonOf(e), e instanceof why.Stopped ? [] : [{ label: 'Try again', run: () => start(text, more) }]);
  }
}

/** The search box hands a typed job over; the page opens and does it. */
export function guideDo(text, more = null) {
  waiting = { text, more };
  const el = document.getElementById('menu-guide');
  if (el) el.click(); else renderView('guide');
}

export async function renderGuideView(container) {
  await Promise.all([loadViewStyles('view-ask.css'), loadViewStyles('view-guide.css'), myStores()]);
  const el = document.createElement('div');
  el.className = 'ask-panel guide-panel';
  el.innerHTML = `<div class="page-header"><div class="page-title-section"><h1 class="page-title">Guide</h1></div></div>
    <form class="ask-form" id="guide-form" role="search">
      <input type="text" id="guide-q" class="form-input" maxlength="1000" autocomplete="off" autocapitalize="off" autocorrect="off" spellcheck="false" placeholder="What should I do?" aria-label="Job"
        role="combobox" aria-autocomplete="list" aria-haspopup="listbox" aria-expanded="false" aria-describedby="guide-line">
      <button type="submit" class="btn btn-primary">Go</button></form>
    <div id="guide-line" class="guide-line" aria-live="polite"></div>
    <div id="guide-chips"></div><div id="guide-out" class="guide-out" aria-live="polite"></div>`;
  el.querySelector('#guide-chips').append(chips());
  container.appendChild(el);
  root = el;
  const input = el.querySelector('#guide-q');
  reader = typing.attach(input, el.querySelector('#guide-line'));
  el.querySelector('#guide-form').addEventListener('submit', e => { e.preventDefault(); start(reader.finish()); });
  el.addEventListener('click', e => {
    const chip = e.target.closest('[data-g-job]');
    if (!chip) return;
    if (chip.dataset.go) { start(chip.dataset.gJob); return; }
    reader.fill(chip.dataset.gJob);
  });
  const job = waiting;
  waiting = null;
  if (job) setTimeout(() => start(job.text, job.more), 0);
  else { if (last) { input.value = last.text; reader.show(); } input.focus(); }
}
