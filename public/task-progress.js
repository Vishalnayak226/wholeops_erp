// 297.3: a progress bar for every long task.
//
// The Progress button in the top bar lists the user's own long work (imports,
// exports, syncs, payroll - 577.1) with a bar, rows done, the time left and,
// once finished, the time it took, while the user carries on with other
// screens. Each module's Progress page (view-progress.js) shows the same work
// for that module. app.js loads this module only when it is needed: the button
// is pressed, trackTask() when a screen starts a task, tasksPulse() when a
// call is taking long, or at sign-in when the browser still holds a running
// task's id (a reload, another tab).
//
// The server is asked one small question (GET /api/v1/me/tasks) every few
// seconds, and only while a task of this user is still running - a tab with
// nothing running sends nothing. The running ids live in localStorage, so a
// reload or a second tab picks the bar up again.

const POLL_MS = 3000;
const POLL_HIDDEN_MS = 15000;

let tasks = [];            // the last answer, running first
const local = new Map();   // 297.2: work this tab does itself (a file going up), shown first
const at = t => Date.parse(t.created_at) || Number.MAX_SAFE_INTEGER;
const shown = () => [...local.values(), ...tasks].sort((a, b) => active(b) - active(a) || at(b) - at(a));
let timer = null;
let inflight = false;
const watchers = new Set(); // fn(tasks) - a screen showing its own task's bar
const announced = new Set(); // ids whose finish this tab has shown

function storeKey() {
  return `erp_tasks:${localStorage.getItem('erp_tenant_id') || 'default'}:${localStorage.getItem('erp_username') || ''}`;
}
function storedIds() {
  try { return JSON.parse(localStorage.getItem(storeKey()) || '[]'); } catch (_) { return []; }
}
function saveIds(ids) {
  try {
    if (ids.length) localStorage.setItem(storeKey(), JSON.stringify(ids));
    else localStorage.removeItem(storeKey());
  } catch (_) { /* private window: the bar still runs for this tab */ }
}

const active = t => t.state === 'queued' || t.state === 'running';

// 622.1: Clear all takes the finished work off this button's list; the Progress
// page keeps it. The browser remembers when the last cleared one ended - the
// server's time, so a wrong clock here cannot hide later work. This tab's own
// work, on the browser's clock, is marked instead, and leaves after its day.
const endedAt = t => Date.parse(t.finished_at || t.created_at) || 0;
const clearedKey = () => storeKey().replace('erp_tasks:', 'erp_tasks_cleared:');
const inList = t => active(t) || (t.local
  ? !t.cleared && new Date(endedAt(t)).toDateString() === new Date().toDateString()
  : endedAt(t) > Number(localStorage.getItem(clearedKey()) || 0));

export function tasksClear() {
  for (const t of local.values()) if (!active(t)) t.cleared = true;
  const ended = tasks.filter(t => !active(t)).map(endedAt);
  try {
    if (ended.length) localStorage.setItem(clearedKey(), String(Math.max(...ended)));
  } catch (_) { /* storage full: the list stays */ }
  render();
}

// tasksInList is what the button's list shows.
export function tasksInList() { return shown().filter(inList); }

function schedule(ms) {
  clearTimeout(timer);
  timer = setTimeout(poll, ms);
}

async function poll() {
  timer = null;
  if (inflight) return;
  inflight = true;
  try {
    const res = await window.apiFetch('/api/v1/me/tasks').catch(() => null);
    if (res && res.ok) apply((await res.json()).tasks || []);
  } finally {
    inflight = false;
  }
  if (pulsed) { pulsed = false; schedule(300); }
  else if (storedIds().length || tasks.some(active)) schedule(document.hidden ? POLL_HIDDEN_MS : POLL_MS);
}

// tasksPulse (577.1) asks now: a call has been open a while, or a long one has
// just ended. The polling goes on by itself while the answer shows work going.
let pulsed = false;
export function tasksPulse() {
  if (inflight) pulsed = true;
  else schedule(0);
}

function apply(list) {
  const byId = new Map(list.map(t => [t.id, t]));
  const still = [];
  for (const id of storedIds()) {
    const t = byId.get(id);
    if (!t) continue; // gone from the list (removed, or ended before today)
    if (active(t)) still.push(id);
    else announce(t);
  }
  saveIds(still);
  tasks = list;
  render();
  for (const fn of watchers) { try { fn(shown()); } catch (_) { /* a closed screen */ } }
}

function announce(t) {
  if (announced.has(t.id)) return;
  announced.add(t.id);
  const failed = t.state === 'failed';
  if (t.state === 'cancelled') return;
  window.showToast?.(t.label || 'Task', {
    title: failed ? 'Failed' : 'Done',
    variant: failed ? 'danger' : 'success',
    ms: 10000,
    onClick: () => openPanel(),
  });
}

// tasksStart is called by trackTask() in app.js the moment a screen has
// queued a task: the button shows at once and polling begins.
export function tasksStart(id, label) {
  const ids = storedIds();
  if (!ids.includes(id)) { ids.push(id); saveIds(ids); }
  if (!tasks.some(t => t.id === id)) {
    tasks = [{ id, label: label || 'Task', state: 'queued', pct: -1, created_at: new Date().toISOString() }, ...tasks];
  }
  render();
  for (const fn of watchers) { try { fn(shown()); } catch (_) { /* */ } }
  schedule(POLL_MS);
}

// tasksLocal shows work this tab does itself - a large file going up in
// pieces (297.2) - with the server's tasks: {id, label, state, pct, done,
// total, eta_sec, note, onCancel}. State "gone" takes it off; a finished one
// is announced like a server task and taken off, unless it says keep.
export function tasksLocal(t) {
  if (!t || !t.id) return;
  if (t.state === 'gone') local.delete(t.id);
  else if (active(t) || t.keep) local.set(t.id, { ...t, local: true });
  else { local.delete(t.id); announce(t); }
  render();
  for (const fn of watchers) { try { fn(shown()); } catch (_) { /* */ } }
}

// tabTask (577.2) lists work this tab does one request at a time - photos, many
// records - once it has run past a second and a half. step() after each, end()
// with how many went in and how many not; it stays, with the time it took,
// until the tab closes. With no module it is the one open in the sidebar.
export function tabTask(label, module, total) {
  const started = Date.now();
  module = module || document.querySelector('.sidebar-menu .menu-item-group.active[id^="module-"]')?.id.slice(7) || 'admin';
  const t = { id: `tab:${started}`, kind: 'run', label, module, total, done: 0, created_at: new Date(started).toISOString(), keep: true };
  let listed = false;
  const show = state => {
    const sec = (Date.now() - started) / 1000;
    const left = state === 'running' && sec >= 5 && t.done ? Math.round(sec * (total - t.done) / t.done) : 0;
    tasksLocal({ ...t, state, finished_at: state === 'running' ? undefined : new Date().toISOString(), pct: Math.floor(t.done * 100 / (total || 1)), elapsed_sec: Math.floor(sec), eta_sec: left });
  };
  const wait = setTimeout(() => { listed = true; show('running'); }, 1500);
  return {
    step() { t.done++; if (listed) show('running'); },
    end(rowsIn, rowsBad) {
      clearTimeout(wait);
      t.result = { rows_in: rowsIn, rows_bad: rowsBad };
      if (listed) show(rowsIn || !rowsBad ? 'done' : 'failed');
    },
  };
}

// tasksResume picks running tasks up again after a reload or from another tab.
export function tasksResume() {
  if (!timer && !inflight) poll();
}

// tasksWatch lets a screen show the live bar of its own task again when the
// user comes back to it. fn gets every task; the screen picks its own.
export function tasksWatch(fn) {
  watchers.add(fn);
  fn(shown());
  return () => watchers.delete(fn);
}

// taskLive shows this user's running work of one type inside the screen that
// waits for it (the import dialog), until the returned function is called.
export function taskLive(el, type) {
  return tasksWatch(all => {
    const t = all.find(x => x.type === type && active(x));
    if (t) el.replaceChildren(row(t));
  });
}

// ---- the button (index.html) and its panel ----

export function tasksToggle() {
  if (panelOpen()) closePanel(); else openPanel();
}

const panelOpen = () => !!document.getElementById('tasks-panel') && !document.getElementById('tasks-panel').classList.contains('hidden');

function openPanel() {
  const btn = document.getElementById('tasks-btn');
  if (!btn) return;
  let panel = document.getElementById('tasks-panel');
  if (!panel) {
    panel = document.createElement('div');
    panel.id = 'tasks-panel';
    panel.className = 'tasks-panel';
    panel.setAttribute('role', 'dialog');
    panel.setAttribute('aria-label', 'Progress');
    panel.addEventListener('click', onPanelClick);
    document.body.appendChild(panel);
    document.addEventListener('mousedown', e => {
      if (panelOpen() && !panel.contains(e.target) && !btn.contains(e.target)) closePanel();
    });
    document.addEventListener('keydown', e => { if (e.key === 'Escape' && panelOpen()) closePanel(); });
  }
  panel.classList.remove('hidden');
  panel.style.top = `${Math.round(btn.getBoundingClientRect().bottom + 8)}px`; // under the button, whatever bar is above
  btn.setAttribute('aria-expanded', 'true');
  render();
  if (!timer && !inflight) poll(); // a fresh read when opened, running or not
}

function closePanel() {
  document.getElementById('tasks-panel')?.classList.add('hidden');
  document.getElementById('tasks-btn')?.setAttribute('aria-expanded', 'false');
}

const fmt = n => Number(n || 0).toLocaleString('en-IN');

// taskTime reads seconds as a person would: "40 s", "2 min 14 s", "1 h 5 min".
export function taskTime(sec) {
  sec = Math.round(sec || 0);
  if (sec < 1) return 'under 1 s';
  if (sec < 60) return `${sec} s`;
  if (sec < 3600) return `${Math.floor(sec / 60)} min${sec % 60 ? ` ${sec % 60} s` : ''}`;
  const min = Math.floor((sec % 3600) / 60);
  return `${Math.floor(sec / 3600)} h${min ? ` ${min} min` : ''}`;
}

// "About" is said when the time comes from past runs, not from rows counted.
const timeLeft = t => (t.eta_sec ? `${t.about ? 'about ' : ''}${taskTime(t.eta_sec)} left` : '');

// taskModuleName is the module's own name in the sidebar, renamed or translated.
export function taskModuleName(key) {
  return (key && document.querySelector(`#module-${CSS.escape(key)} > span`)?.textContent.trim()) || '';
}

export function taskActive(t) { return active(t); }

export function taskStateText(t) {
  switch (t.state) {
    case 'queued': return 'Waiting';
    case 'running': return [t.pct >= 0 && !t.about ? `${t.pct}%` : '', timeLeft(t)].filter(Boolean).join(' · ') || 'Running';
    case 'done': return 'Done';
    case 'failed': return 'Failed';
    default: return 'Cancelled';
  }
}

// taskRows is how many of how many: rows, orders, photos - what the task counts.
export function taskRows(t) {
  const r = t.result || {};
  if (t.note) return t.note; // a local task says what it counts itself (MB sent)
  if (!active(t) && r.done_n != null) { // a press over many records (578.4)
    return [`${fmt(r.done_n)} done`, r.skipped_n ? `${fmt(r.skipped_n)} left` : '', r.left_n ? `${fmt(r.left_n)} not reached` : ''].filter(Boolean).join(' · ');
  }
  if (!active(t) && (r.rows_in != null || r.rows_bad != null)) {
    return `${fmt(r.rows_in)} in${r.rows_bad ? ` · ${fmt(r.rows_bad)} not` : ''}`;
  }
  return t.total ? `${fmt(t.done)} of ${fmt(t.total)}` : '';
}

// taskBar is the bar of a task still going. <progress> needs no inline style;
// with no value it shows as busy.
export function taskBar(t) {
  const bar = document.createElement('progress');
  bar.max = 100;
  if (t.pct >= 0 && t.state === 'running') bar.value = t.pct;
  bar.setAttribute('aria-label', t.label || 'Task');
  return bar;
}

// taskButtons is what can be done to it: [action, words]. Work inside a
// request, or an uploaded workbook, has no safe place to stop.
export function taskButtons(t) {
  const out = [];
  if (active(t) && t.kind !== 'run' && t.kind !== 'upload') out.push(['cancel', 'Cancel']);
  if (t.state === 'done' && t.kind === 'export') out.push(['download', 'Download']);
  if (t.result?.error_file) out.push(['errors', 'Error file']);
  if (!active(t) && t.result?.skipped_n) out.push(['left', 'What was left']);
  return out;
}

function row(t) {
  const el = document.createElement('div');
  el.className = `task-row task-${t.state}`;
  el.dataset.id = t.id;
  const head = document.createElement('div');
  head.className = 'task-head';
  const label = document.createElement('span');
  label.className = 'task-label';
  label.textContent = t.label || 'Task';
  const state = document.createElement('span');
  state.className = 'task-state';
  state.textContent = taskStateText(t);
  head.append(label, state);
  el.appendChild(head);
  if (active(t)) el.appendChild(taskBar(t));

  const foot = document.createElement('div');
  foot.className = 'task-foot';
  const time = t.elapsed_sec == null || t.state === 'queued' ? '' : active(t) ? `${taskTime(t.elapsed_sec)} so far` : `took ${taskTime(t.elapsed_sec)}`;
  foot.append([taskModuleName(t.module), taskRows(t), time, t.state === 'failed' ? t.error : ''].filter(Boolean).join(' · '));
  for (const [name, text] of taskButtons(t)) {
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'btn btn-ghost btn-sm';
    b.dataset.task = name; // not data-act: app.js calls the function that one names
    b.textContent = text;
    foot.append(' ', b);
  }
  if (foot.textContent) el.appendChild(foot);
  return el;
}

function render() {
  const btn = document.getElementById('tasks-btn');
  if (!btn) return;
  const all = tasksInList();
  const running = all.filter(active).length;
  btn.classList.toggle('tasks-busy', running > 0);
  const count = btn.querySelector('.tasks-count');
  count.textContent = running ? String(running) : '';
  count.classList.toggle('hidden', !running);
  btn.title = running ? `Progress · ${running} running` : 'Progress';

  const panel = document.getElementById('tasks-panel');
  if (!panel || panel.classList.contains('hidden')) return;
  const title = document.createElement('div');
  title.className = 'tasks-title';
  title.textContent = 'Progress';
  const buttons = document.createElement('span');
  for (const [name, text] of [...(running < all.length ? [['clear', 'Clear all']] : []), ['page', 'See all']]) {
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'btn btn-ghost btn-sm';
    b.dataset.task = name;
    b.textContent = text;
    buttons.append(' ', b);
  }
  title.append(buttons);
  const list = document.createElement('div');
  list.className = 'tasks-list';
  if (!all.length) {
    const empty = document.createElement('div');
    empty.className = 'task-empty';
    empty.textContent = shown().length ? 'Cleared' : 'Nothing today';
    list.appendChild(empty);
  }
  for (const t of all) list.appendChild(row(t));
  panel.replaceChildren(title, list);
}

async function onPanelClick(e) {
  const b = e.target.closest('button[data-task]');
  if (!b) return;
  if (b.dataset.task === 'clear') { tasksClear(); return; }
  if (b.dataset.task === 'page') { closePanel(); window.renderView('progress'); window.restoreActiveMenuState('progress'); return; }
  const t = shown().find(x => x.id === b.closest('.task-row')?.dataset.id);
  if (t) await taskAct(t, b);
}

// taskAct does what a button of taskButtons says, here and on the Progress page.
export async function taskAct(t, b) {
  if (t.local) { if (b.dataset.task === 'cancel') t.onCancel?.(); return; }
  b.disabled = true;
  try {
    if (b.dataset.task === 'cancel') {
      const res = await window.apiFetch(`/api/v1/me/tasks/${encodeURIComponent(t.id)}/cancel`, { method: 'POST', body: '{}' });
      if (res && !res.ok) await window.showApiError?.(res, 'The task could not be cancelled.');
      poll();
    } else if (b.dataset.task === 'download') {
      await download(`/api/v1/reports/export/${encodeURIComponent(t.id.slice('export:'.length))}?download=1`, t.label, 'csv');
    } else if (b.dataset.task === 'errors') {
      await download(t.result.error_file, `${t.label} errors`, 'csv');
    } else if (b.dataset.task === 'left') {
      const res = await window.apiFetch(`/api/v1/me/tasks?left=${encodeURIComponent(t.id)}`);
      if (!res || !res.ok) { if (res) await window.showApiError?.(res, 'The list could not be read.'); return; }
      closePanel();
      const { showOutcome } = await window.loadViewModule('/one-press.js');
      await showOutcome({ ...await res.json(), left: t.result.left_n }, t.label, `${fmt(t.result.done_n)} done`);
    }
  } finally {
    b.disabled = false;
  }
}

// A download goes through apiFetch (the token is a header, never in a link)
// and reaches the browser as a Blob.
async function download(url, name, ext) {
  const res = await window.apiFetch(url);
  if (!res) return;
  if (!res.ok) { await window.showApiError?.(res, 'The file could not be downloaded.'); return; }
  const blobUrl = URL.createObjectURL(await res.blob());
  const a = document.createElement('a');
  a.href = blobUrl;
  const base = String(name || 'task').replace(/^Export · /, '').replace(/[^A-Za-z0-9]+/g, '-').replace(/^-|-$/g, '');
  a.download = `${base}-${todayISO()}.${ext}`;
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(blobUrl);
}

document.addEventListener('visibilitychange', () => {
  // Back on the tab: read at once rather than wait out the slow hidden pace.
  if (!document.hidden && storedIds().length && !inflight) schedule(0);
});
window.addEventListener('storage', e => {
  if (e.key === storeKey() && e.newValue && !timer && !inflight) poll();
});
