// HR for many people in one press (ask 562): mark a store's whole day, give a
// week of shifts, run and post everyone's payroll. Each saves through the same
// record save and posting as the one-person forms in view-hr.js.
const q = new URL(import.meta.url).search;
const { txnDone, txnPagedSection, txnRestorePane, sessionStore } = await import('./txn-screen.js' + q);
const { onePress, showOutcome, many } = await import('./one-press.js' + q);
const esc = s => escapeHTMLText(s == null ? '' : String(s));

const DAY_STATUSES = [['Present', 'Present'], ['Absent', 'Absent'], ['Late', 'Late'], ['Leave', 'Leave'], ['Holiday', 'Holiday'], ['WeeklyOff', 'Weekly off']];

function formPanel(html) {
  const panel = document.createElement('div');
  panel.className = 'table-panel';
  panel.innerHTML = html;
  return panel;
}

const field = (attr, label, type, value = '') => `<div class="form-group s-50435f"><label class="form-label" for="hr-${attr.slice(5)}">${label}</label>
  <input type="${type}" id="hr-${attr.slice(5)}" ${attr} class="form-input" value="${esc(value)}"></div>`;

const rowNote = (span, text) => `<tr><td colspan="${span}" class="s-306094">${esc(text)}</td></tr>`;

// 562.2: the store's people with the status the day already points to (leave,
// holiday, weekly off); change the exceptions, press Save.
export function attendanceDayForm(reload) {
  const panel = formPanel(`
    <div class="hr-bar">${field('data-day-date', 'Date', 'date', localISODate(new Date()))}${field('data-day-store', 'Store', 'text', sessionStore())}</div>
    <div class="table-wrapper"><table><thead><tr><th>Employee</th><th>Store</th><th>Status</th><th>Note</th></tr></thead><tbody data-day-rows></tbody></table></div>
    <div class="hr-bar"><button type="button" class="btn btn-primary" data-day-save disabled>Save</button></div>`);
  const date = panel.querySelector('[data-day-date]');
  const store = panel.querySelector('[data-day-store]');
  const rows = panel.querySelector('[data-day-rows]');
  const save = panel.querySelector('[data-day-save]');
  let asked = 0;
  let people = [];

  const load = async () => {
    const mine = ++asked;
    save.disabled = true;
    rows.innerHTML = rowNote(4, 'Loading…');
    const res = await apiFetch(`/api/v1/hr/attendance-day?${new URLSearchParams({ date: date.value, location: store.value.trim() })}`);
    if (mine !== asked) return; // the date or store changed again
    if (!res || !res.ok) { rows.innerHTML = rowNote(4, res ? await window.getErrorMessage(res, 'Not loaded.') : 'Not loaded.'); return; }
    people = await res.json();
    rows.innerHTML = people.length === 0 ? rowNote(4, 'No active employees here.') : people.map((p, i) => `<tr>
      <td>${esc(p.name || p.employee_id)}</td><td>${esc(p.location)}</td>
      <td><select class="form-input" data-day-mark="${i}" aria-label="Status of ${esc(p.name || p.employee_id)}">${DAY_STATUSES.map(([v, label]) =>
        `<option value="${v}"${v === p.status ? ' selected' : ''}>${label}</option>`).join('')}</select></td>
      <td>${esc(p.record_id ? 'Marked' : p.note)}</td></tr>`).join('');
    save.disabled = people.length === 0;
    save.textContent = people.length ? `Save ${people.length}` : 'Save';
  };
  date.addEventListener('change', load);
  store.addEventListener('change', load);
  attachLinkTypeahead(store, 'Location');
  save.addEventListener('click', async () => {
    const marks = {};
    rows.querySelectorAll('[data-day-mark]').forEach(s => { marks[people[Number(s.dataset.dayMark)].employee_id] = s.value; });
    const out = await onePress(save, 'Saving…', '/api/v1/hr/attendance-day', { date: date.value, location: store.value.trim(), marks }, 'Attendance');
    if (!out) return;
    await showOutcome(out, 'Attendance', `${many(out.done, 'person', 'people')} marked`);
    txnDone('hr-att');
    reload();
  });
  load();
  return panel;
}

// 562.9: one shift for a store's people between two dates. Days off, approved
// leave and days that already have a shift are left out by the server.
function giveShiftsForm() {
  const monday = new Date();
  monday.setDate(monday.getDate() + ((8 - monday.getDay()) % 7 || 7));
  const sunday = new Date(monday);
  sunday.setDate(monday.getDate() + 6);
  const panel = formPanel(`
    <div class="hr-bar">${field('data-ros-shift', 'Shift', 'text')}${field('data-ros-from', 'From', 'date', localISODate(monday))}${field('data-ros-to', 'To', 'date', localISODate(sunday))}${field('data-ros-store', 'Store', 'text', sessionStore())}</div>
    <div class="table-wrapper"><table><thead><tr><th><input type="checkbox" data-ros-all aria-label="Everyone" checked></th><th>Employee</th><th>Store</th></tr></thead><tbody data-ros-rows></tbody></table></div>
    <div class="hr-bar"><button type="button" class="btn btn-primary" data-ros-save disabled>Give shifts</button></div>`);
  const el = name => panel.querySelector(`[data-ros-${name}]`);
  const rows = el('rows');
  const ticked = () => [...rows.querySelectorAll('input:checked')].map(b => b.value);
  const count = () => { const n = ticked().length; el('save').disabled = !n; el('save').textContent = n ? `Give shifts to ${n}` : 'Give shifts'; };
  let asked = 0;
  const load = async () => {
    const mine = ++asked;
    rows.innerHTML = rowNote(3, 'Loading…');
    const params = new URLSearchParams({ status: 'Active', limit: '500' });
    if (el('store').value.trim()) params.set('location', el('store').value.trim());
    const res = await apiFetch(`/api/v1/doc/Employee?${params}`);
    if (mine !== asked) return;
    const people = (res && res.ok ? (await res.json()) || [] : []).sort((a, b) => String(a.name || '').localeCompare(String(b.name || '')));
    rows.innerHTML = people.length === 0 ? rowNote(3, 'No active employees here.') : people.map(p => `<tr>
      <td><input type="checkbox" value="${esc(p.id)}" aria-label="${esc(p.name || p.id)}" checked></td><td>${esc(p.name || p.id)}</td><td>${esc(p.location)}</td></tr>`).join('');
    el('all').checked = true;
    count();
  };
  rows.addEventListener('change', count);
  el('all').addEventListener('change', () => { rows.querySelectorAll('input').forEach(b => { b.checked = el('all').checked; }); count(); });
  el('store').addEventListener('change', load);
  attachLinkTypeahead(el('store'), 'Location');
  attachLinkTypeahead(el('shift'), 'Shift', { showAllOnFocus: true });
  el('save').addEventListener('click', async () => {
    const out = await onePress(el('save'), 'Saving…', '/api/v1/hr/give-shifts',
      { shift_id: el('shift').value.trim(), from: el('from').value, to: el('to').value, employees: ticked() }, 'Shifts');
    if (!out) return;
    await showOutcome(out, 'Shifts', `${many(out.done, 'shift')} given${out.left_out ? ` · ${many(out.left_out, 'day')} off or already given` : ''}`);
    window.renderView('hr:roster');
  });
  load();
  return panel;
}

// renderGiveShifts is the page behind the roster list's Give shifts button.
export function renderGiveShifts(container) {
  const section = txnPagedSection({ id: 'hr-give-shifts', title: 'Give shifts', list: giveShiftsForm(), forms: {}, heading: 'h2' });
  container.appendChild(section);
  txnRestorePane('hr-give-shifts');
}

// 562.3: no employee chosen = everyone's payslip for the period.
export async function runPayrollForAll(button, from, to) {
  const out = await onePress(button, 'Working…', '/api/v1/hr/run-payroll/everyone', { period_from: from, period_to: to }, 'Payroll');
  if (!out) return false;
  await showOutcome(out, 'Payroll', `${many(out.done, 'payslip')} made`);
  return true;
}

// postAllPayslips posts the Draft payslips a list shows, after one question.
export async function postAllPayslips(button, drafts, net) {
  if (!await showCustomConfirm(`Post ${many(drafts.length, 'payslip')}, ${formatMoney(net)} net?`, 'Post payslips')) return false;
  const out = await onePress(button, 'Posting…', '/api/v1/hr/post-payslips', { payslips: drafts }, 'Post payslips');
  if (!out) return false;
  await showOutcome(out, 'Post payslips', `${many(out.done, 'payslip')} posted`);
  return true;
}
