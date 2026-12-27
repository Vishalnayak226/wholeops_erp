// Warehouse work done for the whole list in one press (ask 562): put all
// away, refill all bins, a count on one sheet, wave and release together. The
// lists themselves are drawn by view-warehouse.js; this adds their one button.
const q = new URL(import.meta.url).search;
const { sessionStore } = await import('./txn-screen.js' + q);
const { onePress, showOutcome, many } = await import('./one-press.js' + q);
const esc = s => escapeHTMLText(s == null ? '' : String(s));

// startAtMyStore fills an empty location box with the session's store.
export function startAtMyStore(input) {
  if (input && !input.value.trim()) input.value = sessionStore();
  return !!(input && input.value.trim());
}

// bar puts one row of controls above a list.
function bar(host, html) {
  const row = document.createElement('div');
  row.className = 's-608a43 one-press-bar';
  row.innerHTML = html;
  host.prepend(row);
  return row;
}

// 562.4: where each waiting line goes, as the plan found it.
export function putawayBins(line) {
  if (!(line.parts || []).length) return `<span class="text-muted">${esc(line.why || 'No bin')}</span>`;
  const bins = line.parts.map(p => `<b>${esc(p.bin_code)}</b>${line.parts.length > 1 ? ` × ${esc(p.qty)}` : ''}`).join(', ');
  return `<span title="${esc(line.why)}">${bins}</span>${line.batch_no ? `<div class="s-428d6b">${esc(line.batch_no)}</div>` : ''}${line.warning ? `<div class="s-428d6b">${esc(line.warning)}</div>` : ''}`;
}

export function addPutAllAway(host, lines, reload) {
  const ready = lines.filter(l => (l.parts || []).length);
  if (!ready.length) return;
  const btn = bar(host, `<button type="button" class="btn btn-primary" data-does="wms/putaway/all" id="putaway-all-btn">Put all ${ready.length} away</button>`).firstElementChild;
  btn.addEventListener('click', async () => {
    const out = await onePress(btn, 'Putting away…', '/api/v1/wms/putaway/all', { lines }, 'Putaway', { commandKey: 'wms.putaway.all' });
    if (!out) return;
    await showOutcome(out, 'Putaway', `${many(out.done, 'line')} put away`);
    reload();
  });
}

// 562.5: every move the refill list suggests.
export function addRefillAll(host, location, suggestions, reload) {
  const ready = suggestions.filter(s => s.from_bin_code);
  if (!ready.length) return;
  const btn = bar(host, `<button type="button" class="btn btn-primary" data-does="wms/bin-replenishment/all" id="replen-all-btn">Refill all ${ready.length}</button>`).firstElementChild;
  btn.addEventListener('click', async () => {
    const out = await onePress(btn, 'Refilling…', '/api/v1/wms/bin-replenishment/all', { location_code: location }, 'Refill', { commandKey: 'wms.refill.all' });
    if (!out) return;
    await showOutcome(out, 'Refill', `${many(out.done, 'bin')} refilled`);
    reload();
  });
}

// 562.6: the plan's due items, ticked, become one count sheet.
export function addStartCount(host, location, plan) {
  if (!canCreateDoctype('CycleCountLine')) return;
  const table = host.querySelector('table');
  const due = plan.filter(p => p.due);
  const ticked = new Set((due.length ? due : plan).map(p => p.sku));
  table.querySelectorAll('tbody tr').forEach((tr, i) => tr.insertAdjacentHTML('afterbegin',
    `<td><input type="checkbox" data-count-sku="${esc(plan[i].sku)}" aria-label="Count ${esc(plan[i].sku)}"${ticked.has(plan[i].sku) ? ' checked' : ''}></td>`));
  table.querySelector('thead tr').insertAdjacentHTML('afterbegin', '<th><input type="checkbox" data-count-all aria-label="All items"></th>');
  const btn = bar(host, '<button type="button" class="btn btn-primary" id="count-start-btn"></button>').firstElementChild;
  const boxes = [...table.querySelectorAll('[data-count-sku]')];
  const chosen = () => boxes.filter(b => b.checked).map(b => b.dataset.countSku);
  const label = () => { const n = chosen().length; btn.disabled = !n; btn.textContent = `Start count (${n})`; };
  label();
  table.addEventListener('change', e => {
    if (e.target.matches('[data-count-all]')) boxes.forEach(b => { b.checked = e.target.checked; });
    label();
  });
  btn.addEventListener('click', async () => {
    const out = await onePress(btn, 'Starting…', '/api/v1/wms/cycle-count/sheet', { location, skus: chosen() }, 'Count');
    if (!out) return;
    sessionStorage.setItem('erp_cycle_count_last_session', out.count_session);
    window.renderView('cycle-count');
  });
}

// countable is a sheet line still waiting for its number.
export const countable = l => l.status === 'Draft' && l.variance === undefined && !l.recount_of;

export const countInput = l => `<input type="number" step="any" min="0" class="form-input num s-34deaa" data-count-line="${esc(l.id)}" value="${esc(l.counted_qty)}" aria-label="Counted ${esc(l.item_name || l.sku)}">`;

// addCountBar is the sheet's one save, one reason and one post.
export function addCountBar(host, session, lines, reasons, reload, showResult) {
  if (!canCreateDoctype('CycleCountLine')) return;
  const toCount = lines.filter(countable).length;
  const open = lines.filter(l => Number(l.variance) && ['Pending Approval', 'Approved'].includes(l.status));
  const approved = open.filter(l => l.status === 'Approved').length;
  const noReason = open.some(l => !l.variance_reason_code);
  if (!toCount && !approved && !noReason) return;
  const row = bar(host, `${toCount || noReason ? `<div class="form-group s-50435f"><label class="form-label" for="count-reason">Reason for differences</label>
      <select id="count-reason" class="form-select" data-count-reason><option value="">Choose…</option>${reasons.map(r => `<option value="${esc(r.id)}">${esc(r.description || r.code || r.id)}</option>`).join('')}</select></div>` : ''}
    ${toCount ? '<button type="button" class="btn btn-primary" data-count-save>Save count</button>' : ''}
    ${approved || (noReason && !toCount) ? `<button type="button" class="btn ${toCount ? 'btn-outline' : 'btn-primary'}" data-count-post>${approved ? `Post ${approved} approved` : 'Set reason'}</button>` : ''}`);
  const reason = () => row.querySelector('[data-count-reason]')?.value || '';
  // Enter moves to the next line, as on a paper sheet.
  const boxes = [...host.querySelectorAll('[data-count-line]')];
  boxes.forEach((b, i) => b.addEventListener('keydown', e => {
    if (e.key !== 'Enter') return;
    e.preventDefault();
    (boxes[i + 1] || row.querySelector('[data-count-save]'))?.focus();
  }));
  row.querySelector('[data-count-save]')?.addEventListener('click', async e => {
    const counts = boxes.filter(b => b.value.trim() !== '').map(b => ({ line_id: b.dataset.countLine, qty: Number(b.value) }));
    if (!counts.length) { showToast('Type what was counted.', { variant: 'warning' }); boxes[0]?.focus(); return; }
    const res = await onePress(e.currentTarget, 'Saving…', '/api/v1/wms/cycle-count/sheet/save', { count_session: session, counts, reason_code: reason() }, 'Count');
    if (!res) return;
    showResult(res);
    reload();
  });
  row.querySelector('[data-count-post]')?.addEventListener('click', async e => {
    if (!approved && !reason()) { showToast('Choose a reason.', { variant: 'warning' }); return; }
    const out = await onePress(e.currentTarget, 'Posting…', '/api/v1/wms/cycle-count/post-approved', { count_session: session, reason_code: reason() }, 'Count', { commandKey: 'wms.count.post_approved' });
    if (!out) return;
    await showOutcome(out, 'Count', approved ? `${many(out.done, 'difference')} posted` : 'Reason set');
    reload();
  });
}
