// 577.3: Progress - a module's long work (imports, exports, syncs, payroll),
// each with how far it is, the time left while it runs and the time it took.
// Native ES module. "progress:pim" is PIM's own entry in its menu; "progress"
// alone is every module. The rows are the user's own, and the running ones
// move with the Progress button's poll (task-progress.js), not one of this page.

const DAYS = [['1', 'Today'], ['7', '7 days'], ['30', '30 days']];
const STATES = [['', 'All'], ['running', 'Running'], ['done', 'Done'], ['failed', 'Failed']];
const BADGE = { done: 'badge-success', failed: 'badge-danger', cancelled: 'badge-secondary' };
let days = '7';
let state = '';
let stopWatch = () => {};

const esc = s => escapeHTMLText(s == null ? '' : String(s));
const options = (list, on) => list.map(([v, l]) => `<option value="${esc(v)}"${v === on ? ' selected' : ''}>${esc(l)}</option>`).join('');

export async function renderProgressView(container) {
  const tp = await loadViewModule('/task-progress.js');
  const modules = [...document.querySelectorAll('.sidebar-menu [data-go^="progress:"]')]
    .filter(a => !a.closest('.perm-hidden, .module-hidden')).map(a => a.dataset.go.split(':')[1]);
  const module = modules.includes(currentViewTab) ? currentViewTab : '';
  let tasks = [];
  stopWatch();

  const page = document.createElement('div');
  page.className = 'progress-page';
  page.innerHTML = `
    <div class="page-section-bar">
      <h2 class="txn-title">Progress</h2>
      <span class="page-section-actions">
        <select id="progress-module" class="form-select" aria-label="Module">${options([['', 'All modules'], ...modules.map(m => [m, tp.taskModuleName(m)])], module)}</select>
        <select id="progress-state" class="form-select" aria-label="Status">${options(STATES, state)}</select>
        <select id="progress-days" class="form-select" aria-label="Period">${options(DAYS, days)}</select>
      </span>
    </div>
    <div class="table-panel"><div class="table-wrapper"><table>
      <thead><tr><th>Work</th>${module ? '' : '<th>Module</th>'}<th>Status</th><th>Rows</th><th>Started</th><th>Time</th><th></th></tr></thead>
      <tbody></tbody>
    </table></div></div>`;
  container.appendChild(page);
  const body = page.querySelector('tbody');
  const cols = module ? 6 : 7;

  const inState = t => !state || (state === 'running' ? tp.taskActive(t) : t.state === state);
  const row = t => {
    const tr = document.createElement('tr');
    tr.dataset.id = t.id;
    const going = tp.taskActive(t);
    const badge = `<span class="badge ${BADGE[t.state] || 'badge-secondary'}">${esc(tp.taskStateText(t))}</span>`;
    const why = t.state === 'failed' && t.error ? `<div class="progress-why">${esc(t.error)}</div>` : '';
    const time = t.elapsed_sec == null || t.state === 'queued' ? '' : tp.taskTime(t.elapsed_sec) + (going ? ' so far' : '');
    tr.innerHTML = `<td>${esc(t.label)}</td>${module ? '' : `<td>${esc(tp.taskModuleName(t.module))}</td>`}
      <td class="progress-state">${going ? `<span>${esc(tp.taskStateText(t))}</span>` : badge + why}</td>
      <td>${esc(tp.taskRows(t))}</td>
      <td>${esc(formatDateTime(t.created_at))}</td>
      <td class="progress-time">${esc(time)}</td>
      <td>${tp.taskButtons(t).map(([act, words]) => `<button type="button" class="btn btn-outline btn-sm" data-task="${act}">${esc(words)}</button>`).join(' ')}</td>`;
    if (going) tr.querySelector('.progress-state').prepend(tp.taskBar(t));
    return tr;
  };
  const draw = () => {
    const rows = tasks.filter(inState);
    if (rows.length) body.replaceChildren(...rows.map(row));
    else body.innerHTML = `<tr><td colspan="${cols}" class="text-muted">Nothing ${state ? 'here' : 'yet'}</td></tr>`;
  };
  const load = async () => {
    const res = await apiFetch(`/api/v1/me/tasks?limit=200&days=${days}&module=${encodeURIComponent(module)}`);
    if (!res) return;
    if (!res.ok) { renderErrorPanel(container, 'Unable to load progress.', () => renderView(module ? `progress:${module}` : 'progress')); return; }
    tasks = [...tasks.filter(t => t.local), ...(await res.json()).tasks || []];
    draw();
    if (tasks.some(tp.taskActive)) tp.tasksPulse();
  };

  page.querySelector('#progress-module').addEventListener('change', e => {
    const view = e.target.value ? `progress:${e.target.value}` : 'progress';
    renderView(view);
    restoreActiveMenuState(view); // the menu shows the module picked
  });
  page.querySelector('#progress-state').addEventListener('change', e => { state = e.target.value; draw(); });
  page.querySelector('#progress-days').addEventListener('change', e => { days = e.target.value; load(); });
  body.addEventListener('click', async e => {
    const b = e.target.closest('button[data-task]');
    const t = b && tasks.find(x => x.id === b.closest('tr').dataset.id);
    if (t) await tp.taskAct(t, b);
  });

  await load();
  // Each poll brings the latest state of the newest tasks, every running one
  // among them: put them in place. A running row the answer no longer has was
  // refused at once, so nothing was kept of it. The first call is an old answer:
  // only this tab's own work is taken from it.
  let calls = 0;
  stopWatch = tp.tasksWatch(latest => {
    const first = !calls++;
    if (!first && !page.isConnected) { stopWatch(); return; }
    const mine = latest.filter(t => (t.local || !first) && t.created_at && (!module || t.module === module));
    const byId = new Map(mine.map(t => [t.id, t]));
    const known = new Set(tasks.map(t => t.id));
    tasks = [...mine.filter(t => !known.has(t.id)), ...tasks.filter(t => first || byId.has(t.id) || !tp.taskActive(t)).map(t => byId.get(t.id) || t)];
    draw();
  });
}
