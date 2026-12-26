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
// guide-why.js gives the reason in plain words (557.4). guide-assist.js knows the
// open screen and record: offers for them, live guides, why not (648), and
// guide-panel.js shows Guide beside the screen.

const V = new URL(import.meta.url).search;
const [{ readJob, readSteps, pickAll }, { sessionStore }, { widerJobs }, { typingHelp }, why] = await Promise.all([import('./guide-read.js' + V), import('./txn-screen.js' + V),
  import('./guide-jobs.js' + V), import('./guide-box.js' + V), import('./guide-why.js' + V)]);
const esc = v => escapeHTMLText(v == null ? '' : String(v));
const low = s => String(s || '').toLowerCase();
const label = d => (d === 'POSCart' ? 'Bill' : getDoctypeLabel(d)); // a till's bill (581.2)

let waiting = null; // { text, more }: handed over by the search box, done when the page opens
let last = null;    // { text, job } so Back shows the same card again
let stores = null;  // this person's stores, [{code, name}]
let seq = 0;        // a newer job drops a slower older answer
let assist = null;  // guide-assist.js, loaded when Guide first opens (648)

// 669.2: a record type whose module the plan has off holds nothing to find, so
// no look-up asks the server for it (that answers SAAS-0191).
const offType = url => { const d = (url.match(/^\/api\/v1\/doc\/([^/?]+)/) || [])[1]; return !!d && !window.doctypeOn(decodeURIComponent(d)); };
const getJSON = async url => {
  if (offType(url)) return null;
  const res = await apiFetch(url);
  return res && res.ok ? res.json().catch(() => null) : null;
};
// A look-up the job depends on (557.4): no answer, or a refusal, is said as
// what it is, never as "no such record". null: the server has no such thing.
async function mustGet(url) {
  if (offType(url)) return null;
  const res = await apiFetch(url);
  if (!res) throw new why.Stopped(why.failed(0));
  if (res.ok) return await res.json().catch(() => null);
  if (res.status === 404) return null;
  const d = (url.match(/^\/api\/v1\/doc\/([^/?]+)/) || [])[1];
  throw Object.assign(new why.Stopped(why.failed(res.status, await getErrorMessage(res, ''), { what: d && `see ${low(label(decodeURIComponent(d)))} records`, role: role() })), { status: res.status });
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
  if (ref === 'last') return (await mustGet(`/api/v1/doc/${encodeURIComponent(doctype)}?limit=1&sort=recent`) || []).slice(0, 1); // "the last bill" (581.2)
  const rows = await mustGet(`/api/v1/doc/${encodeURIComponent(doctype)}?q=${encodeURIComponent(ref)}&limit=50&sort=recent`) || [];
  const n = /^\d+$/.test(ref) ? Number(ref) : NaN;
  const tail = id => { const m = String(id).match(/(\d+)\D*$/); return m ? Number(m[1]) : NaN; };
  return rows.filter(r => [r.id, r.code, r.po_number, r.grn_number, r.transfer_number, r.invoice_number, r.bill_number, r.voucher_number].some(v => v && (low(v) === low(ref) || tail(v) === n)));
}
const docName = r => r.po_number || r.grn_number || r.transfer_number || r.invoice_number || r.bill_number || r.voucher_number || r.code || r.id;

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
  const hint = r => (got.hints?.get(codeOf(r)) ? ` · ${esc(got.hints.get(codeOf(r)))}` : ''); // 581.1: "12 at HO"
  const chips = (got.rows || []).filter(r => r !== sure).map(r => `<button type="button" class="ask-chip" data-g-pick="${esc(id)}" data-code="${esc(codeOf(r))}">${esc(nameOf(r))}${nameOf(r) === codeOf(r) ? '' : ` · ${esc(codeOf(r))}`}${hint(r)}</button>`).join('');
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
    <td><div class="form-group guide-field"><label class="form-label" for="g-qty-${i}">Qty</label><input id="g-qty-${i}" type="number" min="0" step="any" class="form-input guide-num" value="${esc(line.qty || '')}">${priced ? '' : `<span class="guide-note" data-g-avail="${i}"></span>`}</div></td>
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
  // 581.2: no item typed - what this supplier sent before, one press away.
  const v = supplier.row || (supplier.sure ? supplier.rows[0] : null);
  if (v && !job.lines.some(l => l.item)) {
    const past = await getJSON(`/api/v1/doc/PurchaseOrder?vendor=${encodeURIComponent(v.id || codeOf(v))}&limit=10&sort=recent`) || [], seen0 = new Map();
    past.forEach(p => { try { JSON.parse(p.items || '[]').forEach(x => { if (x.sku && !seen0.has(x.sku)) seen0.set(x.sku, { code: x.sku, name: x.item_name || x.name || x.sku, rate: x.rate }); }); } catch (_) { /* a damaged old order */ } });
    if (seen0.size) {
      if (!job.lines.length) job.lines.push({ item: '', qty: 1 });
      job.lines[0].got = { rows: [...seen0.values()].slice(0, 8), hints: new Map([...seen0.values()].map(x => [x.code, x.rate ? `last ₹${x.rate}` : 'bought before'])) };
    }
  }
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

// 579.1 / 581.1: what each store has available now - New Transfer's own Current
// stock list - read once per store for each job.
const stockCache = new Map();
function stockAt(store) {
  if (!store) return Promise.resolve(null);
  if (!stockCache.has(store)) stockCache.set(store, (async () => {
    const res = await apiFetch(`/api/v1/stock-locations/doc-lines?for=transfer&current=1&store=${encodeURIComponent(store)}`);
    if (res && res.status === 422) return new Map(); // nothing available there
    if (!res || !res.ok) { stockCache.delete(store); throw new why.Stopped(why.failed(res ? res.status : 0, res ? await getErrorMessage(res, '') : '', { what: `see the stock at ${store}`, role: role() })); }
    const d = await res.json().catch(() => null);
    return new Map((d?.lines || []).map(l => [l.sku, l]));
  })());
  return stockCache.get(store);
}

// A transfer with no item named, or with "all": the From store's stock, a box
// for how many of each. Read again when From changes.
const SHOWN = 50;
function stockPart(job) {
  let fits = [], problem = '', turn = 0, ready = null, store = '';
  const qty = new Map();
  const html = () => '<div id="g-all" aria-live="polite"></div>';
  const chosen = () => [...qty].filter(([, n]) => n > 0);
  const sum = form => {
    const c = chosen(), units = c.reduce((s, [, n]) => s + n, 0), el = form.querySelector('.guide-sum span');
    if (el) el.innerHTML = `<b>${formatNumber(c.length)}</b> of ${formatNumber(fits.length)} item${fits.length === 1 ? '' : 's'} · <b>${formatNumber(units)}</b> unit${units === 1 ? '' : 's'}`;
  };
  const body = (form, find = '') => {
    const f = low(find).trim(), rows = f ? fits.filter(l => low(`${l.sku} ${l.name || ''}`).includes(f)) : fits;
    form.querySelector('#g-all tbody').innerHTML = rows.slice(0, SHOWN).map(l => `<tr><td>${esc(l.name || l.sku)}${l.name && l.name !== l.sku ? ` · ${esc(l.sku)}` : ''}</td><td class="num">${formatNumber(l.qty)}</td>
      <td class="num"><input type="number" class="form-input guide-num" min="0" max="${l.qty}" step="1" data-g-sku="${esc(l.sku)}" aria-label="Send ${esc(l.name || l.sku)}" value="${qty.get(l.sku) || ''}"></td></tr>`).join('');
    const more = form.querySelector('#g-more');
    more.textContent = rows.length > SHOWN ? `and ${formatNumber(rows.length - SHOWN)} more` : '';
  };
  const load = async form => {
    const out = form.querySelector('#g-all'), t = ++turn;
    store = val(form, 'g-from');
    fits = []; qty.clear();
    problem = store ? '' : 'Choose the store it leaves.';
    out.innerHTML = store ? '<p class="ask-wait">Reading&hellip;</p>' : '';
    if (!store) return;
    try {
      const all = [...(await stockAt(store)).values()];
      if (t !== turn) return;
      fits = job.of ? pickAll(all, job.of) : all;
      problem = !all.length ? why.noStock(store) : !fits.length ? why.noStockOf(store, job.of) : '';
    } catch (e) { if (t !== turn) return; problem = reasonOf(e); }
    if (job.all) fits.forEach(l => { const n = Math.floor(l.qty * (job.share || 1)); if (n > 0) qty.set(l.sku, n); });
    if (problem) { out.innerHTML = `<p class="guide-miss">${esc(problem)}</p>`; return; }
    out.innerHTML = `<div class="guide-sum"><span></span><button type="button" class="btn btn-outline btn-sm" data-g-fill="all">All</button><button type="button" class="btn btn-outline btn-sm" data-g-fill="none">None</button></div>
      ${fits.length > 12 ? `<input type="search" id="g-find" class="form-input guide-find" placeholder="Find" aria-label="Find an item" autocomplete="off">` : ''}
      <div class="table-wrapper guide-all"><table><thead><tr><th>Item</th><th class="num">At ${esc(store)}</th><th class="num">Send</th></tr></thead><tbody></tbody></table></div><p class="guide-note" id="g-more"></p>`;
    body(form);
    sum(form);
  };
  return {
    html,
    listen: form => {
      ready = load(form);
      form.addEventListener('change', e => { if (e.target.id === 'g-from') ready = load(form); });
      form.addEventListener('input', e => {
        if (e.target.id === 'g-find') { body(form, e.target.value); return; }
        const sku = e.target.dataset.gSku;
        if (sku === undefined) return;
        qty.set(sku, Math.max(0, Math.floor(Number(e.target.value) || 0)));
        sum(form);
      });
      form.addEventListener('click', e => {
        const b = e.target.closest('[data-g-fill]');
        if (!b) return;
        const find = low(form.querySelector('#g-find')?.value || '').trim();
        fits.filter(l => !find || low(`${l.sku} ${l.name || ''}`).includes(find)).forEach(l => qty.set(l.sku, b.dataset.gFill === 'all' ? l.qty : 0));
        body(form, find); sum(form);
      });
    },
    wrong: async save => {
      await ready;
      if (problem) return problem;
      if (!chosen().length) return 'Type how many to send.';
      const over = save && fits.find(l => (qty.get(l.sku) || 0) > l.qty);
      return over ? why.tooMany(over.name || over.sku, over.qty, store) : '';
    },
    rows: () => chosen().map(([sku, n]) => ({ sku, qty: n })),
  };
}

async function moveCard(box, job, mine) {
  const place = async (store, text) => (store ? { row: store } : text ? findOne('Location', text) : {});
  const home = sessionStore() || '';
  stockCache.clear(); // a new job reads the stock afresh
  const typed = job.lines.filter(l => l.item);
  const [from, to] = await Promise.all([place(job.from || (!job.fromText && home ? { code: home } : null), job.fromText), place(job.to, job.toText),
    ...typed.map(async l => { l.got = await findOne('Item', l.item); })]);
  if (mine !== seq) return;
  // 581.1: of the items that fit a name, the ones the From store has come first, with how many.
  const fromCode = from.row ? codeOf(from.row) : '';
  const have = await stockAt(fromCode).catch(() => null);
  if (mine !== seq) return;
  if (have) for (const l of typed) {
    const g = l.got || {};
    if (!g.row && !(g.rows && !g.near)) { const inStock = pickAll([...have.values()], l.item); if (inStock.length) l.got = inStock.length === 1 ? { row: { code: inStock[0].sku, name: inStock[0].name } } : { rows: inStock.slice(0, 6).map(x => ({ code: x.sku, name: x.name })) }; }
    if (l.got.rows) {
      l.got.rows.sort((a, b) => (have.get(codeOf(b))?.qty || 0) - (have.get(codeOf(a))?.qty || 0));
      l.got.hints = new Map(l.got.rows.map(r => [codeOf(r), have.get(codeOf(r)) ? `${formatNumber(have.get(codeOf(r)).qty)} at ${fromCode}` : `none at ${fromCode}`]));
    }
  }
  const list = !job.lines.some(l => l.item) ? stockPart(job) : null, lines = list || linesPart(job.lines, false);
  const form = card(box, 'New stock transfer', `<div class="guide-head">${pickBox('g-from', 'From', 'Location', from, job.fromText)}${pickBox('g-to', 'To', 'Location', to, job.toText)}</div>${lines.html()}`);
  lines.listen(form);
  // Each typed line says how many the From store has, and when it is short.
  const avail = async () => {
    if (list) return;
    lines.read(form);
    const a = val(form, 'g-from'), m = await stockAt(a).catch(() => null);
    if (!form.isConnected) return;
    job.lines.forEach((l, i) => {
      const el = form.querySelector(`[data-g-avail="${i}"]`);
      if (!el) return;
      const s = m && l.sku ? m.get(l.sku) : null;
      el.textContent = !m || !l.sku ? '' : s ? `${formatNumber(s.qty)} at ${a}` : `None at ${a}`;
      el.classList.toggle('guide-miss', !!m && !!l.sku && (!s || l.qty > s.qty));
    });
  };
  avail();
  form.addEventListener('change', e => { if (e.target.matches('[data-g-link], .guide-num')) avail(); });
  form.addEventListener('click', e => { if (e.target.closest('#g-add, [data-g-drop], [data-g-pick]')) setTimeout(avail, 0); });
  wire(form, async save => {
    if (!list) lines.read(form);
    const a = val(form, 'g-from'), b = val(form, 'g-to');
    if (!a || !b) return 'Choose both stores.';
    if (a === b) return 'From and To are the same store.';
    const bad = await lines.wrong(save);
    if (bad) return bad;
    if (!list && save) {
      // Only what the From store has goes out; Check first opens the screen anyway.
      const m = await stockAt(a), short = job.lines.find(l => !m.get(l.sku) || l.qty > m.get(l.sku).qty);
      if (short) return why.tooMany(m.get(short.sku)?.name || short.item || short.sku, m.get(short.sku)?.qty || 0, a); // by its name, not its code
    }
    sessionStorage.setItem('erp_stock_transfer_context', JSON.stringify({ location: a, to: b, lines: (list ? list.rows() : job.lines).map(l => ({ sku: l.sku, qty: l.qty })), save }));
    stockCache.clear();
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
  const typed = await jobs.typedFields(d, job.text), { fields, values, missed } = typed;
  let { rest } = typed;
  // 581.2: "expense 500 for tea" - a number alone is the amount, "for ..." what it was for.
  const amount = fields.find(f => /^(?:amount|total_amount|claim_amount)$/.test(f.name)), what = fields.find(f => /^(?:purpose|description|remarks|reason|notes?)$/.test(f.name));
  const sum = amount && !(amount.name in values) && String(rest || '').match(/^(?:rs\.?\s*|₹\s*)?(\d[\d,]*(?:\.\d+)?)(?:\s+(?:for|on|towards)\s+(.+))?$/i);
  if (sum) { values[amount.name] = Number(sum[1].replace(/,/g, '')); if (sum[2] && what && !(what.name in values)) values[what.name] = sum[2]; rest = ''; }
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
  links = links.filter((l, i) => links.findIndex(x => x.label === l.label) === i); // 581.2: "Backup history" twice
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
  if (!hits.length && job.ref && job.doctype) {
    // 581.2: not waiting because it is still a draft (or done): say which, and the next step.
    const r = (await findDocs(job.doctype, job.ref))[0], s = r?.status || '';
    if (r && !/pending|waiting|submitted/i.test(s)) {
      const next = /draft/i.test(s) ? [{ label: 'Submit it', run: () => start(`submit ${docName(r)}`) }] : [];
      return say(box, why.notReady(docName(r), 'approved', s), [...next, { label: 'Open it', run: () => openDestination({ t: 'doc', doctype: job.doctype, doc: r.id }) }]);
    }
  }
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

// 581.2: "what is GRN", "what is HSN" - the short form or the word, from the help's
// Abbreviations and Glossary pages, before any page that only mentions it.
async function meaning(word) {
  const w = low(word).trim();
  if (!w || w.split(/\s+/).length > 3) return null;
  for (const slug of ['abbreviations', 'glossary']) {
    const page = await getJSON(`/api/v1/help/article/${slug}`);
    if (!page || !page.html) continue;
    const doc = new DOMParser().parseFromString(page.html, 'text/html');
    for (const tr of doc.querySelectorAll('tbody tr')) {
      const c = [...tr.children].map(x => x.textContent.replace(/\s+/g, ' ').trim());
      if (c.length >= 2 && low(c[0]) === w) return { slug, text: `${c[0]}: ${c.slice(1).filter(Boolean).join('. ')}.`.replace(/\.\.$/, '.') };
    }
    for (const el of doc.querySelectorAll('p')) {
      const b = el.firstElementChild, t = el.textContent.replace(/\s+/g, ' ').trim();
      if (b && /^(?:strong|b)$/i.test(b.tagName) && t.startsWith(b.textContent.trim()) && low(b.textContent.replace(/[.:]\s*$/, '')).trim() === w) return { slug, text: t };
    }
  }
  return null;
}

async function helpJob(box, q, orAsk = 0) {
  const m = await loadViewModule('/view-help.js?v=1');
  const index = await m.loadHelpSearchIndex();
  if (!index) throw new why.Stopped(why.failed(0));
  const asked = q.replace(/^(?:how (?:do|to|can|should)(?: i| we)?|where (?:do|can|should) i|explain|teach(?: me)?|show me how(?: to)?|steps (?:to|for)|what is(?: an?| the)?|what does)\b/i, ' ').replace(/\b(?:a|an|the|to|for|of|in|on|my|is|are|do|i)\b/gi, ' ');
  const said = orAsk ? await meaning(asked) : null;
  if (said) {
    const d = (state.activeDoctypes || []).find(x => [x.name, label(x.name)].some(v => low(v) === low(asked).trim()));
    return say(box, said.text, [...(d && window.listOpen(d.name) ? [{ label: `Open ${label(d.name)}`, run: () => openDestination({ t: 'setup', doctype: d.name }) }] : []),
      { label: 'Open the page', run: () => window.openHelpArticle(said.slug, '') }]);
  }
  const hits = m.searchHelp(index, asked).slice(0, 6);
  if (!hits.length && orAsk) return await askJob(box, q, orAsk); // "what is HSN": the business's own answer, if any
  if (!hits.length) assist?.gap(q);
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
  if (await jobs.record(box, q, mine)) return; // 581.2: a customer, item or supplier by its name, code or phone
  // Something to do is never answered as a question about the numbers.
  if (/^(?:sync|ship|pack|pick|dispatch|cancel|void|delete|remove|post|submit|close|reopen|pay|settle|block|unblock|lock|unlock|reset|refund|issue|assign|allocate|publish|archive|restore|approve|reject|do)\b/i.test(q) || !seen('menu-reports')) return await jobs.nearest(box, q);
  await loadViewStyles('view-ask.css');
  const [m, res] = await Promise.all([loadViewModule('/view-ask.js?v=1'), apiFetch(`/api/v1/reports/ask?q=${encodeURIComponent(q)}`)]);
  if (!res) throw new why.Stopped(why.failed(0));
  if (!res.ok) throw new why.Stopped(why.failed(res.status, await getErrorMessage(res, '')));
  const answer = await res.json();
  if (mine !== seq) return;
  // 581.2: a word Ask could not place is said, not quietly dropped ("cash in hand" was every item's stock).
  const missed = String(answer.answer || '').match(/^No item matches "([^"]+)", so this is for every item\. /);
  if (missed) {
    await jobs.nearest(box, q, `No item is called “${missed[1]}”.`);
    const all = document.createElement('button');
    all.type = 'button'; all.className = 'btn btn-outline'; all.textContent = 'Answer for every item';
    all.addEventListener('click', () => { m.renderAskAnswer(box, { ...answer, answer: answer.answer.slice(missed[0].length) }); });
    (box.querySelector('.ask-actions') || box).append(all);
    return;
  }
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
const typing = typingHelp({ getJSON, label, codeOf, nameOf, docName, can, seen, stores: () => stores, knows: jobs.knows, metaOf: jobs.metaOf, here: q => assist?.here(q) || [] });
const nearest = jobs.nearest; // nothing fits: said to who looks after that part, without names or numbers (648.6)
jobs.nearest = (box, q, ...rest) => { assist?.gap(q); return nearest(box, q, ...rest); };
const types = () => (state.activeDoctypes || []).map(d => ({ name: d.name, label: label(d.name) }));
const targetOf = job => `job:${job.job}${job.doctype ? `:${job.doctype}` : ''}`;
let assisting = null;
const assistant = () => (assisting = assisting || import('./guide-assist.js' + V).then(m => m.assistant({ getJSON, esc, say, seen, can, label, jobs, start, findOne, codeOf, docName, role, why,
  stale: mine => mine !== seq, settle: () => { seq++; }, box: () => root.querySelector('#guide-out'), help: (box, q) => helpJob(box, q), dock: () => panel(true), chips: drawChips }))
  .then(async a => { assist = a; await a.load(); await a.refresh(); return a; }).catch(() => { assisting = null; return null; }));
let reader = null; // the page's box, reading along
/** The search box on every screen: what Guide makes of a job being typed there (shortcuts.js). */
export async function guideOffers(text) {
  await myStores();
  return typing.offersFor(text);
}
function chips() {
  const el = document.createElement('div');
  el.className = 'ask-chips guide-jobs';
  const own = assist?.chips() || [], more = assist ? assist.order(examples(), x => targetOf(readJob(x.text, { stores: stores || [], types: types() }))) : examples();
  el.innerHTML = [...own, ...more].map(x => `<button type="button" class="ask-chip" data-g-job="${esc(x.text)}"${x.go ? ' data-go="1"' : ''}>${esc(x.name)}</button>`).join('');
  return el;
}

// more = the jobs still to come when this one is a step of several.
async function start(text, more = null) {
  if (assist?.running()) assist.stop(); // paused, to go on with later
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
  let no = '';
  try {
    await assistant();
    if (await assist?.tryJob(box, assist.words(t), mine)) return;
    const job = readJob(assist ? await assist.plain(t) : t, { stores: await myStores(), types: types() });
    if (mine !== seq) return;
    assist?.used(targetOf(job));
    if (job.job === 'po') return (no = blocked('menu-purchase-orders', 'PurchaseOrder', 'make a purchase order')) ? say(box, no) : await orderCard(box, job, mine);
    if (job.job === 'transfer') return (no = blocked('menu-transfers', 'TransferOrder', 'make a stock transfer')) ? say(box, no) : await moveCard(box, job, mine);
    if (job.job === 'new') { box.innerHTML = ''; return await recordCard(box, job); }
    if (job.job === 'approve') return await approveJob(box, job);
    if (job.job === 'help') { await helpJob(box, job.q, job.or ? mine : 0); if (mine === seq) assist?.withGuide(box, job.q); return; }
    if (job.job === 'hello') { say(box, 'Hello. What should I do?'); box.append(chips()); return; }
    if (job.job === 'thanks') return say(box, 'Glad to help.');
    if (job.job === 'whose') return say(box, 'Whose bills?', [{ label: 'Customers owe us', run: () => start('customer outstanding') }, { label: 'We owe suppliers', run: () => start('vendor outstanding') }]);
    if (job.job === 'party') return await jobs.party(box, job, mine);
    if (job.job === 'tell') return await jobs.tell(box, job, mine) || await askJob(box, t, mine);
    if (job.job === 'ask') return await askJob(box, job.q, mine);
    if (job.job === 'act') return await jobs.action(box, job, mine);
    if (/^(?:change|import|setting|report|about)$/.test(job.job)) return await jobs[job.job](box, job, mine);
    // A number alone says which record type it is ("print stickers for PO/HO/26-27/00103").
    if (!job.doctype && /^(?:stickers|print|approve|receive)$/.test(job.job) && /[/-]/.test(job.ref || '')) {
      const d = await mustGet(`/api/v1/doc-find?id=${encodeURIComponent(job.ref)}`);
      if (d) { job.doctype = d.doctype; job.ref = d.id; }
    }
    if (job.job === 'receive') return await receiveJob(box, job, mine);
    if (job.job === 'stickers' && job.item && !job.doctype) return await stickersFor(box, job, mine); // no document by that number: an item
    if (job.job === 'stickers') {
      const source = d => async r => { sessionStorage.setItem('erp-sticker-source', JSON.stringify({ doctype: d, id: String(r.id) })); await renderView('stickers'); setActiveMenu('menu-stickers'); };
      const d = job.doctype || 'GRN';
      if (job.ref && await withDoc(box, d, job.ref, 'printed', source(d))) return;
      await renderView('stickers'); setActiveMenu('menu-stickers'); return;
    }
    if (job.job === 'print') {
      const print = async r => { const m = await import('./trade-docs.js' + V); say(box, `Printing ${docName(r)}.`); m.printTransactionDocument(job.doctype, r.id); };
      if (job.doctype && await withDoc(box, job.doctype, job.ref, 'printed', print)) return;
      return say(box, 'Which one? Type its number, like “print GRN 7”.');
    }
    if (job.job === 'open' && job.name) {
      const got = await findOne(job.doctype, job.name);
      const open = r => openDestination({ t: 'doc', doctype: job.doctype, doc: r.id });
      if (got.row) return await open(got.row);
      return got.rows ? say(box, got.near ? why.notFound(label(job.doctype), job.name, { near: true }) : why.several(got.rows.length, label(job.doctype), job.name), got.rows.map(r => ({ label: `${nameOf(r)} · ${codeOf(r)}`, run: () => open(r) }))) : say(box, why.notFound(label(job.doctype), job.name, { add: can(job.doctype) }), can(job.doctype) ? [{ label: `New ${low(label(job.doctype))} ${job.name}`, run: () => recordCard(box, { job: 'new', doctype: job.doctype, fields: {}, text: job.name }) }] : []);
    }
    if (job.job === 'open' && !job.ref && job.doctype) return await openDestination({ t: 'setup', doctype: job.doctype }); // its list
    if (job.job === 'open') {
      if (!job.doctype) { const d = await mustGet(`/api/v1/doc-find?id=${encodeURIComponent(job.ref)}`); if (d) return await openDestination({ t: 'doc', doctype: d.doctype, doc: d.id }); return say(box, why.noDocument('', job.ref)); }
      return await withDoc(box, job.doctype, job.ref, 'opened', r => openDestination({ t: 'doc', doctype: job.doctype, doc: r.id }));
    }
    if (job.job === 'screen') return await jobs.record(box, job.q, mine, true) || await jobs.screen(box, job, mine) || await askJob(box, job.ask || t, mine);
    say(box, 'I can do these.');
    box.append(chips());
  } catch (e) {
    if (mine !== seq) return;
    assist?.signal('failed', 'job:stopped');
    say(box, reasonOf(e), e instanceof why.Stopped ? [] : [{ label: 'Try again', run: () => start(text, more) }]);
  } finally {
    // 581.2: never left on "Reading…" ("receive all transfers" stayed there).
    if (mine === seq && root.isConnected && box.firstElementChild?.classList.contains('ask-wait')) { assist?.gap(t); say(box, why.notRead(t)); box.append(chips()); }
  }
}

// --- Receiving and stickers (581.2) ---------------------------------------------------

// "receive PO 42", "receive goods from Acme", "receive transfer TO/HO/26-27/7",
// "receive transfers": the one named, else the ones still to come, to pick from.
async function receiveJob(box, job, mine) {
  if (job.doctype === 'TransferOrder') {
    if (job.ref) return await jobs.action(box, { job: 'act', verb: 'receive', doctype: 'TransferOrder', ref: job.ref }, mine);
    const rows = (await mustGet('/api/v1/doc/TransferOrder?limit=100&sort=recent') || []).filter(r => /dispatched|partially received/i.test(r.status || ''));
    if (mine !== seq) return;
    if (!rows.length) return say(box, 'No transfer is on its way.', [{ label: 'All transfers', run: () => openDestination({ t: 'setup', doctype: 'TransferOrder' }) }]);
    return say(box, `${rows.length} on the way`, rows.slice(0, 10).map(r => ({ label: `${docName(r)} · ${r.from_warehouse || ''} to ${r.to_warehouse || ''}`, run: () => jobs.action(box, { job: 'act', verb: 'receive', doctype: 'TransferOrder', ref: docName(r) }, mine) })));
  }
  let no = '';
  if ((no = blocked('menu-grn', 'GRN', 'receive goods'))) return say(box, no);
  const receive = async r => { await loadViewModule('/view-procurement.js?v=1'); window.startGRNFromPO(r.id); setActiveMenu('menu-grn'); };
  if (job.ref) { if (!await withDoc(box, 'PurchaseOrder', job.ref, 'received', receive, r => /approved|partial/i.test(r.status || ''))) window.openNewRecord('GRN'); return; }
  let vendor = null;
  if (job.vendorText) {
    const got = await findOne('Vendor', job.vendorText);
    vendor = got.row || (got.sure ? got.rows[0] : null);
    if (!vendor) return say(box, why.notFound(label('Vendor'), job.vendorText, { near: got.near }), (got.rows || []).map(r => ({ label: `${nameOf(r)} · ${codeOf(r)}`, run: () => receiveJob(box, { ...job, vendorText: String(codeOf(r)) }, mine) })));
  }
  const rows = (await mustGet(`/api/v1/doc/PurchaseOrder?limit=100&sort=recent${vendor ? `&vendor=${encodeURIComponent(vendor.id || codeOf(vendor))}` : ''}`) || [])
    .filter(r => /approved|partial/i.test(r.status || '') && (!vendor || [vendor.id, codeOf(vendor)].includes(r.vendor)));
  if (mine !== seq) return;
  const blank = { label: 'Without an order', run: () => window.openNewRecord('GRN') };
  if (!rows.length) return say(box, `No order${vendor ? ` from ${nameOf(vendor)}` : ''} is waiting to be received.`, [blank]);
  say(box, `${rows.length} to receive${vendor ? ` from ${nameOf(vendor)}` : ''}`, [...rows.slice(0, 10).map(r => ({ label: `${docName(r)}${vendor ? '' : ` · ${r.vendor_name || r.vendor || ''}`} · ${r.status}`, run: () => receive(r) })), blank]);
}

// "print 5 stickers of SKU-1": that item on Sticker Printing, the copies set.
async function stickersFor(box, job, mine) {
  const got = await findOne('Item', job.item);
  if (mine !== seq) return;
  const row = got.row || (got.sure ? got.rows[0] : null);
  if (!row) return say(box, got.rows && !got.near ? why.several(got.rows.length, label('Item'), job.item) : why.notFound(label('Item'), job.item, { near: got.near }), (got.rows || []).map(r => ({ label: `${nameOf(r)} · ${codeOf(r)}`, run: () => stickersFor(box, { ...job, item: String(codeOf(r)) }, mine) })));
  await renderView('stickers'); setActiveMenu('menu-stickers');
  const sku = document.getElementById('sticker-sku-input'), copies = document.getElementById('sticker-copies');
  if (!sku) return;
  if (copies && job.copies) { copies.value = job.copies; copies.dispatchEvent(new Event('change', { bubbles: true })); }
  sku.value = codeOf(row);
  document.getElementById('sticker-add-btn')?.click();
}

/** Guide's own page. */
function openPage() { setActiveMenu('menu-guide'); closeSubmenus(); return renderView('guide'); }
let dock = null; // guide-panel.js, once used
let kept = null; // the panel's answer, on its way to the full page
/** The panel's arrow: the same answer on Guide's own page. A half-made document starts there again. */
async function fullPage() {
  const { askOf } = await import('./guide-assist.js' + V), out = root?.querySelector('#guide-out'), a = last && askOf(last.text);
  kept = out?.firstElementChild && a && !['tour', 'resume'].includes(a.ask) ? out : null;
  return openPage();
}
async function panel(open) {
  dock = dock || await import('./guide-panel.js' + V).then(m => m.guidePanel({ draw: el => renderGuideView(el, true), page: fullPage, closed: () => { seq++; assist?.stop(); }, moved: () => { if (assist?.moved()) assist.refresh().then(drawChips); } }));
  if (!open) { dock.close(); return; }
  if (dock.isOpen()) return;
  if (currentView === 'guide') root?.remove(); // one Guide at a time; a guide opens its screen next
  await dock.open();
}
/** The top bar button: beside the screen, or away again. On Guide's own page it goes to the box. */
export async function toggleGuide() {
  closeSubmenus();
  if (currentView === 'guide' && root?.isConnected) { root.querySelector('#guide-q').focus(); return; }
  await panel(!dock?.isOpen());
}
window.addEventListener('erp:signout', () => { dock?.close({ focus: false }); assist?.forget(); typing.forget(); waiting = last = stores = null; });

/**
 * The search box hands a typed job over. What is about the open screen, or a
 * guide on it, is done beside it; the rest on Guide's page, unless the panel is open.
 */
export async function guideDo(text, more = null) {
  const { askOf } = await import('./guide-assist.js' + V);
  if (dock?.isOpen()) return start(text, more);
  waiting = { text, more };
  if (askOf(text) || /\bthis\b/i.test(text)) return panel(true);
  return openPage();
}
function drawChips() {
  const el = root?.querySelector('#guide-chips');
  if (el && !el.contains(document.activeElement)) el.replaceChildren(chips());
}

export async function renderGuideView(container, docked = false) {
  if (!docked) dock?.close({ focus: false });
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
  if (kept && !docked) el.querySelector('#guide-out').replaceWith(kept);
  kept = null;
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
  else { if (last && !docked) { input.value = last.text; reader.show(); } input.focus(); }
  assistant().then(drawChips);
}
