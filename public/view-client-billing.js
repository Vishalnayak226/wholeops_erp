// 626.1-626.3 (ask 626): Settings › Platform › Client bills, for the platform
// operator only. List first. New bill is typed like a till bill: a client
// (anyone, or one on this ERP), charges, amounts, paid or not, Save. A bill
// opens on its own page with its print preview, receipts and actions. My
// billing details is a page of its own ("client-billing:details").
// Routes: /api/v1/platform/billing/* (engines/platform_billing.go). The server
// works out every amount and the GST; the total here is only a preview.

const Q = new URL(import.meta.url).search;
const { rowActions } = await import('./row-actions.js' + Q);
const BASE = '/api/v1/platform/billing';
const SCREEN = 'client-bills';
const esc = (s) => escapeHTMLText(String(s ?? ''));
const VIEWS = [['all', 'All'], ['due', 'Due'], ['paid', 'Paid'], ['cancelled', 'Cancelled']];
const BADGE = { Paid: 'badge-success', 'Part paid': 'badge-warning', Unpaid: 'badge-warning', Overdue: 'badge-danger', Cancelled: 'badge-secondary' };
// What the owner charges for. The SAC is a starting point, shown and changed
// on the line once there is a GSTIN.
const CHARGES = [['ERP', 'ERP subscription', '997331'], ['Cloud', 'Cloud hosting', '998315'], ['AI images', 'AI images', '998319'], ['Other', '', '']];
const GST_RATES = [0, 5, 18, 40];

let listState = null;
let openID = 0;        // the bill on its own page, kept for a re-render there
let copyFrom = null;   // a bill being copied into New

const round2 = (n) => Math.round((Number(n) || 0) * 100) / 100;
const monthOf = (iso) => new Date(`${iso}T00:00:00`).toLocaleString('en-IN', { month: 'short', year: 'numeric' });
const badge = (s) => `<span class="badge ${BADGE[s] || 'badge-secondary'}">${esc(s)}</span>`;
const options = (list, chosen, blank) => (blank === undefined ? '' : `<option value="">${esc(blank)}</option>`)
  + list.map(v => `<option${String(v) === String(chosen) ? ' selected' : ''}>${esc(v)}</option>`).join('');
const field = (id, label, input, wide) => `<div class="form-group${wide ? ' cb-wide' : ''}"><label class="form-label" for="${id}">${label}</label>${input}</div>`;
const box = (id, value, extra = '') => `<input id="${id}" class="form-input" value="${esc(value)}" autocomplete="off" ${extra}>`;

function addDays(iso, n) {
  const d = new Date(`${iso}T00:00:00`);
  d.setDate(d.getDate() + n);
  return localISODate(d);
}

async function read(path, fallback) {
  const res = await apiFetch(BASE + path);
  if (!res) return null;
  if (!res.ok) { await showApiError(res, fallback); return null; }
  return res.json();
}

// send posts a change; the answer is the bill (or the details) as saved.
async function send(path, body, fallback, commandKey) {
  const res = await apiFetch(BASE + path, { method: 'POST', body: JSON.stringify(body), commandKey });
  if (!res) return null;
  if (!res.ok) { await showApiError(res, fallback); return null; }
  return res.json();
}

async function renderClientBillingView(container) {
  if (currentViewTab === 'details') return renderDetails(container);
  currentViewTab = '';
  setActiveMenu('menu-client-billing');
  const txn = await import('./txn-screen.js' + Q);
  listState = listState || txn.txnListState();
  const again = () => renderView('client-billing');
  const billsPath = () => `${BASE}/bills?${new URLSearchParams({ view: listState.view === 'all' ? '' : listState.view, q: listState.q, offset: listState.offset })}`;
  const [me, res] = await Promise.all([apiFetch(`${BASE}/profile`), apiFetch(billsPath())]);
  if (!me || !res) return;
  if (!me.ok || !res.ok) {
    if (me.status === 403) { container.innerHTML = '<div class="table-panel cb-form">Platform operator only.</div>'; return; }
    renderErrorPanel(container, 'The bills could not be loaded.', again);
    return;
  }
  const { profile, states, modes } = await me.json();
  const page = await res.json();

  const list = document.createElement('div');
  list.className = 'table-panel cb-form';
  const drawList = (page) => {
    list.innerHTML = `${txn.txnListBar(listState, { docs: page.rows, total: page.total }, VIEWS, 'Bill no. or client')}
    <div class="table-wrapper"><table><thead><tr><th>Bill no.</th><th>Date</th><th>Client</th><th class="num">Total</th><th class="num">Balance</th><th>Due</th><th>Status</th></tr></thead>
    <tbody>${page.rows.length ? page.rows.map(b => `<tr>
      <td class="nowrap"><a href="#" class="empty-state-link" data-cb-open="${b.id}">${esc(b.bill_no)}</a></td><td>${esc(formatDay(b.bill_date))}</td><td>${esc(b.client_name)}</td>
      <td class="num">${formatMoney(b.total)}</td><td class="num">${formatMoney(b.balance)}</td><td>${b.due_date ? esc(formatDay(b.due_date)) : '—'}</td><td>${badge(b.state)}</td></tr>`).join('')
    : `<tr><td colspan="7" class="cb-note">${listState.q || listState.view !== 'all' ? 'Nothing here in this view.' : 'No bills yet.'}</td></tr>`}</tbody>
    ${page.due > 0 ? `<tfoot><tr><th colspan="4">Due</th><th class="num">${formatMoney(page.due)}</th><th colspan="2"></th></tr></tfoot>` : ''}</table></div>`;
    txn.txnWireListBar(list, listState, again);
  };
  drawList(page);

  const newPane = document.createElement('div');
  const section = txn.txnPagedSection({ id: SCREEN, title: 'Client bills', page: 'New bill', count: page.total, list, forms: { new: ['New bill', newPane] } });
  const billPane = document.createElement('div');
  billPane.dataset.pane = 'bill';
  billPane.className = 'hidden';
  section.appendChild(billPane);
  if (!profile.name) {
    const setup = document.createElement('div');
    setup.className = 'table-panel cb-setup';
    setup.innerHTML = 'Add your business name first. <button type="button" class="btn btn-primary btn-sm">My billing details</button>';
    setup.querySelector('button').addEventListener('click', () => renderView('client-billing:details'));
    container.appendChild(setup);
  }
  container.appendChild(section);

  const ctx = { txn, profile, states, modes, newPane, billPane };
  const setTitle = (text) => { section.querySelector('.txn-page-only h1.txn-title').textContent = text; };
  ctx.openBill = (bill) => { openID = bill.id; setTitle(bill.bill_no); drawBill(ctx, bill); window.txnShowPane(`${SCREEN}:bill`); fitPreview(billPane); };
  ctx.openNew = (from) => { copyFrom = from || null; setTitle('New bill'); drawNew(ctx); window.txnShowPane(`${SCREEN}:new`); };
  // A save or a change shows on the list at once, whichever way back is taken.
  ctx.refreshList = async () => {
    const r = await apiFetch(billsPath());
    if (!r || !r.ok) return;
    const now = await r.json();
    drawList(now);
    section.querySelector('.txn-count').textContent = String(now.total);
  };
  list.addEventListener('click', async (e) => {
    const a = e.target.closest('[data-cb-open]');
    if (!a) return;
    e.preventDefault();
    const bill = await read(`/bills/${a.dataset.cbOpen}`, 'The bill could not be opened.');
    if (bill) ctx.openBill(bill);
  });
  section.addEventListener('click', (e) => {
    if ((e.target.closest('[data-act="txnShowPane"]')?.getAttribute('data-act-args') || '').includes(':new')) { copyFrom = null; setTitle('New bill'); drawNew(ctx); }
  }, true);

  const at = txn.txnPageOf(SCREEN, 'list');
  let bill = null;
  if (at === 'new') drawNew(ctx);
  if (at === 'bill' && openID) bill = await read(`/bills/${openID}`, 'The bill could not be opened.');
  if (bill) { setTitle(bill.bill_no); drawBill(ctx, bill); }
  txn.txnRestorePane(SCREEN);
  if (bill) requestAnimationFrame(() => fitPreview(billPane));
  else if (at === 'bill') window.txnShowPane(`${SCREEN}:list`);
}

// ---- New bill -------------------------------------------------------------

function drawNew(ctx) {
  const { profile, states, modes, newPane } = ctx;
  const gst = !!profile.gstin;
  const from = copyFrom;
  const today = todayISO();
  const c = from ? from.client : {};
  newPane.innerHTML = `<div class="table-panel cb-form">
    <div class="cb-fields">
      ${field('cb-client', 'Client', box('cb-client', c.name, 'list="cb-clients"') + '<datalist id="cb-clients"></datalist>', true)}
      ${field('cb-date', 'Date', box('cb-date', today, `type="date" max="${today}"`))}
      ${field('cb-due', 'Due', box('cb-due', profile.due_days ? addDays(today, profile.due_days) : '', 'type="date"'))}
    </div>
    <div class="cb-fields">
      ${field('cb-address', 'Address', `<textarea id="cb-address" class="form-textarea" rows="2">${esc(c.address)}</textarea>`, true)}
      ${field('cb-gstin', 'GSTIN', box('cb-gstin', c.gstin, 'maxlength="15"'))}
      ${field('cb-state', 'State', `<select id="cb-state" class="form-select">${options(states, c.state, '—')}</select>`)}
      ${field('cb-phone', 'Phone', box('cb-phone', c.phone))}
      ${field('cb-email', 'Email', box('cb-email', c.email))}
    </div>
    <div class="cb-add">${CHARGES.map(([label], i) => `<button type="button" class="btn btn-outline" data-cb-add="${i}">+ ${esc(label)}</button>`).join('')}</div>
    <div class="table-wrapper"><table class="cb-lines"><thead><tr><th>Charge</th>${gst ? '<th>SAC</th>' : ''}<th class="num">Qty</th><th class="num">Amount</th>${gst ? '<th>GST %</th>' : ''}<th class="num">Total</th><th></th></tr></thead><tbody></tbody></table></div>
    <div class="cb-totals" aria-live="polite"></div>
    <div class="cb-fields">
      ${field('cb-paid', 'Payment', `<select id="cb-paid" class="form-select">${options(modes, '', 'Not paid yet')}</select>`)}
      ${field('cb-received', 'Received', box('cb-received', '', 'type="number" min="0" step="0.01"'))}
      ${field('cb-paidon', 'Paid on', box('cb-paidon', today, `type="date" max="${today}"`))}
      ${field('cb-ref', 'Reference', box('cb-ref', ''))}
      ${field('cb-notes', 'Note', box('cb-notes', from ? from.notes : ''), true)}
    </div>
    <div class="cb-actions"><button type="button" class="btn btn-primary" data-cb-save>Save bill</button></div>
  </div>`;
  const q = (sel) => newPane.querySelector(sel);
  const body = q('.cb-lines tbody');
  let tenant = c.tenant_id || '';
  let typedReceived = false;

  const lines = () => [...body.children].map(tr => {
    const v = (f) => tr.querySelector(`[data-f="${f}"]`)?.value ?? '';
    return { description: v('description').trim(), sac: v('sac').trim(), qty: Number(v('qty')) || 0, rate: Number(v('rate')) || 0, gst_rate: Number(v('gst_rate')) || 0 };
  });
  const total = () => {
    let net = 0, tax = 0;
    lines().forEach((l, i) => {
      const amount = round2(l.qty * l.rate), t = gst ? round2(amount * l.gst_rate / 100) : 0;
      net += amount; tax += t;
      body.children[i].querySelector('[data-cb-total]').textContent = formatMoney(amount + t);
    });
    const all = round2(net + tax);
    q('.cb-totals').innerHTML = `${gst ? `<span>Taxable</span><span>${formatMoney(net)}</span><span>GST</span><span>${formatMoney(tax)}</span>` : ''}<strong>Total</strong><strong>₹ ${formatMoney(all)}</strong>`;
    if (!typedReceived) q('#cb-received').value = all || '';
  };
  const addLine = (l) => {
    const tr = document.createElement('tr');
    tr.innerHTML = `<td data-l="Charge"><input class="form-input" data-f="description" aria-label="Charge" value="${esc(l.description)}" autocomplete="off"></td>
      ${gst ? `<td data-l="SAC"><input class="form-input" data-f="sac" aria-label="SAC" value="${esc(l.sac)}" inputmode="numeric" maxlength="8"></td>` : ''}
      <td class="num" data-l="Qty"><input type="number" min="0" step="any" class="form-input" data-f="qty" aria-label="Qty" value="${esc(l.qty || 1)}"></td>
      <td class="num" data-l="Amount"><input type="number" min="0" step="0.01" class="form-input" data-f="rate" aria-label="Amount" value="${l.rate ? esc(l.rate) : ''}"></td>
      ${gst ? `<td data-l="GST %"><select class="form-select" data-f="gst_rate" aria-label="GST %">${options(GST_RATES.includes(l.gst_rate) ? GST_RATES : [...GST_RATES, l.gst_rate], l.gst_rate)}</select></td>` : ''}
      <td class="num" data-l="Total" data-cb-total></td><td><button type="button" class="btn btn-ghost btn-sm" data-cb-del aria-label="Remove">&times;</button></td>`;
    body.appendChild(tr);
    return tr;
  };
  body.addEventListener('input', total);
  body.addEventListener('click', (e) => { if (e.target.closest('[data-cb-del]')) { e.target.closest('tr').remove(); total(); } });
  newPane.querySelectorAll('[data-cb-add]').forEach(b => b.addEventListener('click', () => {
    const [, description, sac] = CHARGES[b.dataset.cbAdd];
    const tr = addLine({ description: description && `${description} - ${monthOf(q('#cb-date').value || today)}`, sac, qty: 1, gst_rate: 18 });
    total();
    tr.querySelector(description ? '[data-f="rate"]' : '[data-f="description"]').focus();
  }));
  // A copied monthly bill names this month, not the one it was copied from.
  if (from) from.lines.forEach(l => addLine({ ...l, sac: l.sac || '', gst_rate: gst && !from.seller.gstin ? 18 : l.gst_rate, description: l.description.replaceAll(monthOf(from.bill_date), monthOf(today)) }));
  total();

  // Paid already: the amount, day and reference show.
  const paidFields = ['#cb-received', '#cb-paidon', '#cb-ref'].map(s => q(s).closest('.form-group'));
  const showPaid = () => paidFields.forEach(f => f.classList.toggle('hidden', !q('#cb-paid').value));
  q('#cb-paid').addEventListener('change', showPaid);
  q('#cb-received').addEventListener('input', () => { typedReceived = true; });
  showPaid();

  const known = read('/clients', 'The clients could not be loaded.').then(v => v || []);
  known.then(all => { q('#cb-clients').innerHTML = all.map(x => `<option value="${esc(x.name)}">`).join(''); });
  // Picking a known client fills its details; its own typing stays its own.
  q('#cb-client').addEventListener('change', async () => {
    const name = q('#cb-client').value.trim().toLowerCase();
    let hit = (await known).find(x => x.name.toLowerCase() === name);
    tenant = hit ? hit.tenant_id : '';
    if (!hit) return;
    if (hit.tenant_id && !hit.address && !hit.gstin) hit = { ...hit, ...(await read(`/clients/${encodeURIComponent(hit.tenant_id)}`, 'The client could not be read.') || {}), name: hit.name };
    ['address', 'gstin', 'state', 'phone', 'email'].forEach(f => { q(`#cb-${f}`).value = hit[f] || ''; });
  });

  q('[data-cb-save]').addEventListener('click', async (e) => {
    const btn = e.currentTarget;
    const val = (id) => q(id).value.trim();
    const mode = q('#cb-paid').value;
    btn.disabled = true;
    try {
      const bill = await send('/bills', {
        bill_date: val('#cb-date'), due_date: val('#cb-due'), notes: val('#cb-notes'), lines: lines(),
        client: { tenant_id: tenant, name: val('#cb-client'), address: val('#cb-address'), gstin: val('#cb-gstin'), state: val('#cb-state'), phone: val('#cb-phone'), email: val('#cb-email') },
        payment: mode ? { mode, amount: Number(val('#cb-received')) || 0, paid_on: val('#cb-paidon'), reference: val('#cb-ref') } : null
      }, 'The bill was not saved.', 'platform-bill');
      if (!bill) return;
      copyFrom = null;
      ctx.refreshList();
      showToast(`${bill.bill_no} saved.`, { variant: 'success' });
      ctx.openBill(bill);
    } finally { btn.disabled = false; }
  });
}

// ---- A bill ---------------------------------------------------------------

// output prints a document, or saves it as a PDF file.
async function output({ layout, doc }, how) {
  const docs = await import('./trade-docs.js' + Q);
  if (how === 'print') { await docs.printPages(docs.renderPages(layout, doc), layout); return; }
  try {
    const pdf = await import('./print-pdf.js' + Q);
    pdf.downloadBlob(await docs.layoutPDF(layout, doc), docs.printFileName(doc, 'pdf'));
  } catch (err) {
    console.error('[client bills] PDF failed', err);
    await showCustomAlert('This browser could not make the PDF. Use Print and choose "Save as PDF".', 'PDF');
  }
}

// fitPreview scales the pages to the room there is.
function fitPreview(pane) {
  const host = pane.querySelector('.cb-preview');
  if (!host || !host.clientWidth) return;
  host.querySelectorAll('.cb-page').forEach(wrap => {
    const page = wrap.firstElementChild;
    const scale = Math.min(1, (host.clientWidth - 32) / page.offsetWidth);
    page.style.transform = `scale(${scale})`;
    wrap.style.width = `${page.offsetWidth * scale}px`;
    wrap.style.height = `${page.offsetHeight * scale}px`;
  });
}

function drawBill(ctx, b) {
  const { billPane, modes } = ctx;
  const live = b.state !== 'Cancelled';
  const today = todayISO();
  billPane.innerHTML = `<div class="table-panel cb-form">
    <div class="cb-actions">${badge(b.state)}
      <button type="button" class="btn btn-primary" data-cb="print">Print</button>
      <button type="button" class="btn btn-outline" data-cb="pdf">PDF</button>
      ${b.balance > 0 ? '<button type="button" class="btn btn-outline" data-cb="pay">Add payment</button>' : ''}
      <button type="button" class="btn btn-outline" data-cb="copy">Copy</button>
      ${live ? '<button type="button" class="btn btn-danger" data-cb="cancel">Cancel bill</button>' : `<span class="cb-note">${esc(b.cancel_reason)}</span>`}</div>
    <div class="cb-fields hidden" data-cb-payform>
      ${field('cb-p-mode', 'Payment', `<select id="cb-p-mode" class="form-select">${options(modes, modes[0])}</select>`)}
      ${field('cb-p-amount', 'Received', box('cb-p-amount', b.balance, 'type="number" min="0" step="0.01"'))}
      ${field('cb-p-date', 'Paid on', box('cb-p-date', today, `type="date" max="${today}"`))}
      ${field('cb-p-ref', 'Reference', box('cb-p-ref', ''))}
      <div class="form-group"><button type="button" class="btn btn-primary" data-cb="savepay">Save receipt</button></div>
    </div>
    ${b.payments.length ? `<div class="table-wrapper"><table><thead><tr><th>Receipt no.</th><th>Date</th><th>Payment</th><th>Reference</th><th class="num">Amount</th><th></th></tr></thead><tbody>${b.payments.map(p => `<tr>
      <td class="nowrap">${esc(p.receipt_no)}</td><td>${esc(formatDay(p.paid_on))}</td><td>${esc(p.mode)}</td><td>${esc(p.reference || '—')}</td><td class="num">${formatMoney(p.amount)}</td>
      <td class="po-row-actions row-actions-cell">${p.status === 'received' ? '' : `<span class="badge badge-secondary" title="${esc(p.cancel_reason)}">Cancelled</span> `}${rowActions([
        { label: 'Print', attrs: `data-cb="rprint" data-id="${p.id}"` },
        { label: 'PDF', attrs: `data-cb="rpdf" data-id="${p.id}"` },
        p.status === 'received' && { label: 'Cancel', attrs: `data-cb="rcancel" data-id="${p.id}"`, danger: true },
      ])}</td></tr>`).join('')}</tbody></table></div>` : ''}
    <div class="cb-preview" aria-label="Preview"></div></div>`;
  const q = (sel) => billPane.querySelector(sel);
  const changed = (bill, said) => { if (bill) { ctx.refreshList(); showToast(said, { variant: 'success' }); ctx.openBill(bill); } };
  const act = {
    print: async () => output((await layouts()).billPrint(b), 'print'),
    pdf: async () => output((await layouts()).billPrint(b), 'pdf'),
    rprint: async (p) => output((await layouts()).receiptPrint(b, p), 'print'),
    rpdf: async (p) => output((await layouts()).receiptPrint(b, p), 'pdf'),
    pay: () => { q('[data-cb-payform]').classList.toggle('hidden'); q('#cb-p-amount').focus(); },
    savepay: async () => changed(await send(`/bills/${b.id}/payments`, { mode: q('#cb-p-mode').value, amount: Number(q('#cb-p-amount').value) || 0, paid_on: q('#cb-p-date').value, reference: q('#cb-p-ref').value.trim() },
      'The payment was not saved.', 'platform-bill-payment'), 'Receipt saved.'),
    copy: () => ctx.openNew(b),
    cancel: async () => {
      const receipts = b.payments.filter(p => p.status === 'received').length;
      const reason = await showCustomPrompt(`Why cancel ${b.bill_no}?${receipts ? ` Its ${receipts} receipt${receipts > 1 ? 's are' : ' is'} cancelled too.` : ''}`, '', 'Cancel bill');
      if (reason) changed(await send(`/bills/${b.id}/cancel`, { reason }, 'The bill was not cancelled.'), 'Bill cancelled.');
    },
    rcancel: async (p) => {
      const reason = await showCustomPrompt(`Why cancel ${p.receipt_no}?`, '', 'Cancel receipt');
      if (reason) changed(await send(`/payments/${p.id}/cancel`, { reason }, 'The receipt was not cancelled.'), 'Receipt cancelled.');
    }
  };
  billPane.firstElementChild.addEventListener('click', async (e) => {
    const btn = e.target.closest('[data-cb]');
    if (!btn || btn.disabled) return;
    btn.disabled = true;
    try { await act[btn.dataset.cb](b.payments.find(p => String(p.id) === btn.dataset.id)); } finally { btn.disabled = false; }
  });

  const host = q('.cb-preview');
  Promise.all([layouts(), import('./trade-docs.js' + Q)]).then(async ([l, docs]) => {
    await docs.tradeStylesReady;
    if (!host.isConnected) return;
    const { layout, doc } = l.billPrint(b);
    docs.renderPages(layout, doc).forEach(p => {
      const wrap = document.createElement('div');
      wrap.className = 'cb-page';
      wrap.appendChild(p);
      host.appendChild(wrap);
    });
    fitPreview(billPane);
    new ResizeObserver((_, seen) => { if (host.isConnected) fitPreview(billPane); else seen.disconnect(); }).observe(host);
  }).catch(err => console.error('[client bills] preview failed', err));
}

const layouts = () => import('./client-bill-print.js' + Q);

// ---- My billing details ---------------------------------------------------

async function renderDetails(container) {
  setActiveMenu('menu-billing-details');
  container.innerHTML = '<div class="page-header"><div class="page-title-section"><h1 class="page-title">My billing details</h1></div></div>';
  const data = await read('/profile', 'The details could not be loaded.');
  if (!data) return;
  const p = data.profile;
  const form = document.createElement('div');
  form.className = 'table-panel cb-form';
  const FIELDS = [['name', 'Business name', true], ['address', 'Address', true], ['state', 'State'], ['gstin', 'GSTIN'], ['pan', 'PAN'], ['phone', 'Phone'], ['email', 'Email'],
    ['bank_name', 'Bank'], ['bank_account', 'Account no.'], ['bank_ifsc', 'IFSC'], ['upi', 'UPI ID'],
    ['bill_prefix', 'Bill prefix'], ['receipt_prefix', 'Receipt prefix'], ['due_days', 'Due days'], ['terms', 'Terms', true]];
  const input = (k) => {
    if (k === 'state') return `<select id="cbd-state" class="form-select">${options(data.states, p.state, '—')}</select>`;
    if (k === 'address' || k === 'terms') return `<textarea id="cbd-${k}" class="form-textarea" rows="3">${esc(p[k])}</textarea>`;
    if (k === 'due_days') return box('cbd-due_days', p.due_days, 'type="number" min="0" max="365" step="1"');
    return box(`cbd-${k}`, p[k]);
  };
  form.innerHTML = `<div class="cb-fields">${FIELDS.map(([k, label, wide]) => field(`cbd-${k}`, label, input(k), wide)).join('')}</div>
    <div class="cb-actions"><button type="button" class="btn btn-primary">Save</button></div>`;
  container.appendChild(form);
  form.querySelector('.btn-primary').addEventListener('click', async (e) => {
    const btn = e.currentTarget;
    btn.disabled = true;
    try {
      const body = Object.fromEntries(FIELDS.map(([k]) => [k, form.querySelector(`#cbd-${k}`).value.trim()]));
      body.due_days = Number(body.due_days) || 0;
      if (await send('/profile', body, 'The details were not saved.')) {
        showToast('Saved.', { variant: 'success' });
        renderView('client-billing');
      }
    } finally { btn.disabled = false; }
  });
}

export { renderClientBillingView };
