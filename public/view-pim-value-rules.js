// PIM value rules (556.5): the list of rules, and the page one is written on.
//
// A rule is a formula that fills one property. The page helps while it is
// typed: names and functions to press, the place of a mistake marked, and the
// rule tried on real items before anything is saved.
// Lazy: loaded by view-pim.js for the 'value-rules' page.
const { txnPagedSection, txnRestorePane, txnDone } = await import('./txn-screen.js' + new URL(import.meta.url).search);
const { formulaBoxes, nameChips, functionLines, holds, howBox } = await import('./formula-box.js' + new URL(import.meta.url).search);
await Promise.all([loadViewStyles('view-pim-value-rules.css'), loadViewStyles('formula-box.css')]);

const ID = 'pim-vr';
const URL_BASE = '/api/v1/pim/value-rules';
const esc = v => escapeHTMLText(v == null ? '' : String(v));
const KEEP = 'Fill empty', REPLACE = 'Replace', AUTO = 'On every change', HAND = 'Only when run';

let lastTask = ''; // "job:<id>" of the last run, shown until it is closed
let stopWatch = null;

const when = iso => { const d = new Date(iso || ''); return isNaN(d) ? '' : formatDateTime(d); };

function panel(html, cls = '') {
  const el = document.createElement('div');
  el.className = `table-panel ${cls}`;
  el.innerHTML = html;
  return el;
}

async function send(path, body) {
  const res = await apiFetch(URL_BASE + path, { method: 'POST', body: JSON.stringify(body || {}) });
  if (!res) return null;
  if (!res.ok) { await showApiError(res, 'Not done.', 'Value rules'); return null; }
  return res.json();
}

export async function renderValueRules(container) {
  const res = await apiFetch(URL_BASE);
  if (!res) return;
  if (!res.ok) { renderErrorPanel(container, 'Unable to load the rules.', () => renderView('pim:value-rules')); return; }
  const rules = (await res.json()).rules || [];
  const canWrite = canDo('create', 'PIMValueRule'); // 628.14: made only here, so canCreateDoctype (Setup's New) is false

  const list = document.createElement('div');
  list.append(panel('', 'vr-result hidden'), panel(`<div class="table-wrapper"><table>
    <thead><tr><th>Rule</th><th>Fills</th><th>Runs</th><th>Status</th><th>Last run</th><th>Actions</th></tr></thead>
    <tbody>${rules.length ? rules.map(row(canWrite)).join('') : '<tr><td colspan="6" class="text-muted">None yet</td></tr>'}</tbody></table></div>`));

  const editor = ruleEditor();
  const section = txnPagedSection({
    id: ID, title: 'Value rules', page: 'Rule', count: rules.length, newLabel: 'New rule', form: editor.el, list,
    extra: canWrite && rules.some(r => r.status === 'Active' && r.run_mode === AUTO) ? '<button type="button" class="btn btn-outline" id="vr-run-all">Run all</button>' : '',
  });
  if (!canWrite) section.querySelector('.page-section-actions .btn-primary')?.remove();
  container.appendChild(section);
  txnRestorePane(ID);
  showResult(list.firstElementChild);

  section.querySelector('.page-section-actions .btn-primary')?.addEventListener('click', () => editor.open(null));
  // The property map (573.6) opens one rule by name.
  const want = window.pimOpenRecord;
  window.pimOpenRecord = null;
  const wanted = want && want.view === 'pim:value-rules' && rules.find(r => r.code === want.id);
  if (wanted) { window.txnShowPane(`${ID}:new`); await editor.open(wanted); }

  section.querySelector('#vr-run-all')?.addEventListener('click', e => run(e.currentTarget, '/run', 'Run all rules on every item?', 'Fill values: all rules'));
  list.addEventListener('click', async e => {
    const b = e.target.closest('[data-vr]');
    if (!b) return;
    const rule = rules.find(r => r.code === b.dataset.code);
    if (!rule) return;
    const at = `/${encodeURIComponent(rule.code)}`;
    if (b.dataset.vr === 'open') {
      await editor.open(rule);
      window.txnShowPane(`${ID}:new`);
    } else if (b.dataset.vr === 'run') {
      await run(b, `${at}/run`, `Run "${rule.name}" on every item?`, `Fill values: ${rule.name}`);
    } else if (b.dataset.vr === 'undo') {
      const off = rule.run_mode === AUTO && rule.status !== 'Inactive' ? ' The rule is turned off.' : '';
      await run(b, `${at}/undo`, `Put back ${Number(rule.undoable).toLocaleString('en-IN')} values "${rule.name}" filled?${off}`, `Undo: ${rule.name}`);
    } else if (b.dataset.vr === 'approve') {
      if (await send(`${at}/approve`)) renderView('pim:value-rules');
    } else if (b.dataset.vr === 'off' || b.dataset.vr === 'on') {
      if (await send('', { ...rule, status: b.dataset.vr === 'on' ? 'Active' : 'Inactive' })) renderView('pim:value-rules');
    }
  });
}

const row = canWrite => r => {
  const act = (what, label) => `<button type="button" class="btn btn-outline btn-sm" data-vr="${what}" data-code="${esc(r.code)}">${label}</button>`;
  const badge = r.status === 'Active' ? 'badge-success' : r.status === 'Inactive' ? 'badge-secondary' : 'badge-warning';
  const status = { Active: 'On', Inactive: 'Off' }[r.status] || r.status;
  const buttons = [];
  if (r.may_approve) buttons.push(act('approve', 'Approve'));
  if (canWrite && r.status === 'Active') buttons.push(act('run', 'Run'));
  if (canWrite) buttons.push(r.status === 'Inactive' ? act('on', 'Turn on') : act('off', 'Turn off'));
  if (canWrite && r.undoable) buttons.push(act('undo', 'Undo'));
  return `<tr><td><button type="button" class="link-btn" data-vr="open" data-code="${esc(r.code)}">${esc(r.name)}</button></td><td>${esc(r.target_label)}</td>
    <td>${esc(r.run_mode)}</td><td><span class="badge ${badge}">${esc(status)}</span></td>
    <td>${esc([r.last_result, when(r.last_run_at)].filter(Boolean).join(' · '))}</td><td><div class="vr-actions">${buttons.join('')}</div></td></tr>`;
};

async function run(button, path, question, label) {
  if (!(await showCustomConfirm(question, label.split(':')[0]))) return;
  await guardAgainstDoubleSubmit(button, 'Starting...', async () => {
    const out = await send(path);
    if (!out) return;
    lastTask = `job:${out.job_id}`;
    await trackTask(lastTask, label);
    renderView('pim:value-rules');
  });
}

// showResult is the bar of the last run, then what it did.
function showResult(host) {
  stopWatch?.();
  stopWatch = null;
  if (!lastTask) return;
  let drawn = '', sawRunning = false;
  stopWatch = watchTasks(tasks => {
    if (!host.isConnected) { const stop = stopWatch; stopWatch = null; stop?.(); return; }
    const t = tasks.find(x => x.id === lastTask);
    if (!t) return;
    const key = `${t.state}:${t.done || 0}`;
    if (key === drawn) return;
    drawn = key;
    host.classList.remove('hidden');
    const n = v => Number(v || 0).toLocaleString('en-IN');
    if (t.state === 'queued' || t.state === 'running') {
      sawRunning = true;
      host.innerHTML = `<div class="vr-bar"><strong>${esc(t.label)}</strong> <progress max="100" value="${t.total ? Math.round(100 * (t.done || 0) / t.total) : 0}"></progress> <span>${n(t.done)}${t.total ? ` of ${n(t.total)}` : ''}</span></div>`;
      return;
    }
    if (sawRunning) { renderView('pim:value-rules'); return; } // the list shows what the run did
    const r = t.result || {}, problems = r.problems || [];
    host.innerHTML = `<div class="vr-bar"><strong>${esc(t.label)}</strong>
      <span>${t.state === 'done' ? `${n(r.changed)} filled${r.kept ? ` · ${n(r.kept)} typed values kept` : ''}${r.failed ? ` · ${n(r.failed)} not done` : ''}` : `Stopped${t.error ? ': ' + esc(t.error) : ''}`}</span>
      <button type="button" class="btn btn-outline btn-sm" data-vr-close>Close</button></div>
      ${problems.length ? `<div class="table-wrapper vr-problems"><table><thead><tr><th>Item</th><th>Rule</th><th>Why</th></tr></thead><tbody>${problems.map(p => `<tr><td>${esc(p.item)}</td><td>${esc(p.rule)}</td><td>${esc(p.reason)}</td></tr>`).join('')}</tbody></table></div>` : ''}`;
    host.querySelector('[data-vr-close]').addEventListener('click', () => { lastTask = ''; host.classList.add('hidden'); host.innerHTML = ''; });
  });
}

// ---- the page a rule is written on -------------------------------------------

function ruleEditor() {
  const el = document.createElement('div');
  el.className = 'vr-edit';
  el.innerHTML = `
    <div class="table-panel vr-form">
      <div class="form-group"><label class="form-label" for="vr-name">Name</label><input id="vr-name" class="form-input" maxlength="120" autocomplete="off"></div>
      <div class="form-group"><label class="form-label" for="vr-target">Fills</label><select id="vr-target" class="form-input"></select></div>
      <div class="form-group"><label class="form-label" for="vr-formula">Value</label>
        <textarea id="vr-formula" class="form-input fx-code" rows="5" spellcheck="false" autocapitalize="off" aria-describedby="vr-say"></textarea>
        <div class="fx-suggest" id="vr-suggest-formula"></div></div>
      <div class="form-group"><label class="form-label" for="vr-condition">Only for</label>
        <input id="vr-condition" class="form-input fx-code" spellcheck="false" autocapitalize="off" autocomplete="off" placeholder="Every item" aria-describedby="vr-say">
        <div class="fx-suggest" id="vr-suggest-condition"></div></div>
      <div id="vr-say" class="fx-say" role="status" aria-live="polite"></div>
      <div class="vr-two">
        <div class="form-group"><label class="form-label" for="vr-write">When already filled</label>
          <select id="vr-write" class="form-input"><option value="${KEEP}">Keep it</option><option value="${REPLACE}">Replace it</option></select></div>
        <div class="form-group"><label class="form-label" for="vr-run">Runs</label>
          <select id="vr-run" class="form-input"><option>${AUTO}</option><option>${HAND}</option></select></div>
      </div>
      <div class="vr-bar"><button type="button" class="btn btn-primary" id="vr-save-run">Save and run</button>
        <button type="button" class="btn btn-outline" id="vr-save">Save</button>
        <button type="button" class="btn btn-outline" id="vr-reset">Reset</button></div>
    </div>
    <div class="table-panel vr-help">
      <div class="vr-bar"><div class="vr-tabs" role="tablist"></div><input id="vr-find" class="form-input" type="search" placeholder="Find" aria-label="Find a property or function"></div>
      <div class="fx-names"></div>
    </div>
    <div class="table-panel vr-try">
      <div class="vr-bar"><strong>Try it</strong><input id="vr-item" class="form-input" placeholder="Latest items" aria-label="Item code"><span class="text-muted" id="vr-matched"></span></div>
      <div class="table-wrapper"><table><thead><tr><th>Item</th><th>Now</th><th>After</th></tr></thead><tbody id="vr-rows"><tr><td colspan="3" class="text-muted">Write the value first</td></tr></tbody></table></div>
    </div>`;

  const q = s => el.querySelector(s);
  const formula = q('#vr-formula'), condition = q('#vr-condition');
  let help = null, rule = null, tab = 'fields', timer = 0, asked = 0;
  const hows = [];
  const boxes = formulaBoxes(el, () => help, () => check());

  const draft = () => ({
    code: rule ? rule.code : '', name: q('#vr-name').value.trim(), target: q('#vr-target').value, formula: formula.value, condition: condition.value.trim(),
    write_mode: q('#vr-write').value, run_mode: q('#vr-run').value, sequence: rule ? rule.sequence : 0, status: rule && rule.status === 'Inactive' ? 'Inactive' : 'Active',
  });

  async function loadHelp() {
    if (help) return true;
    const res = await apiFetch(`${URL_BASE}/help`);
    if (!res) return false;
    if (!res.ok) { await showApiError(res, 'The properties were not loaded.', 'Value rules'); return false; }
    help = await res.json();
    const groups = {};
    help.fields.filter(f => f.target).forEach(f => (groups[f.group] = groups[f.group] || []).push(f));
    const order = ['Property', 'Website text', 'Item'];
    q('#vr-target').innerHTML = '<option value="">Choose</option>' + Object.keys(groups).sort((a, b) => order.indexOf(a) - order.indexOf(b)).map(g =>
      `<optgroup label="${esc(g)}">${groups[g].map(f => `<option value="${esc(f.target)}">${esc(f.label)}</option>`).join('')}</optgroup>`).join('');
    hows.forEach(h => h.redraw()); // the properties to pick from have come
    drawHelp();
    return true;
  }

  // fill puts a rule on the page; an empty one for New.
  function fill() {
    const r = rule || {};
    q('#vr-name').value = r.name || '';
    q('#vr-target').value = r.target || '';
    formula.value = r.formula || '';
    condition.value = r.condition || '';
    hows.forEach(h => h.sync());
    q('#vr-write').value = r.write_mode || KEEP;
    q('#vr-run').value = r.run_mode || AUTO;
    q('#vr-item').value = '';
    say('');
    boxes.clear();
    check(0);
  }

  // ---- names, functions and examples to press
  function drawHelp() {
    const tabs = [['fields', 'Properties'], ['functions', 'Functions'], ['examples', 'Examples']];
    q('.vr-tabs').innerHTML = tabs.map(([id, label]) => `<button type="button" role="tab" aria-selected="${id === tab}" class="btn btn-sm ${id === tab ? 'btn-primary' : 'btn-outline'}" data-vr-tab="${id}">${label}</button>`).join('');
    if (!help) return;
    const find = q('#vr-find').value;
    const none = '<p class="text-muted">None</p>';
    let html;
    if (tab === 'fields') {
      html = nameChips(help.fields, find);
    } else if (tab === 'functions') {
      html = functionLines(help.functions, find);
    } else {
      html = help.examples.map((x, i) => [x, i]).filter(([x]) => holds(find, x.title, x.formula)).map(([x, i]) =>
        `<button type="button" class="fx-line" data-vr-example="${i}"><strong>${esc(x.title)}</strong><code>${esc(x.formula)}</code></button>`).join('');
    }
    q('.fx-names').innerHTML = html || none;
  }

  // ---- the live check
  const say = problem => boxes.say(q('#vr-say'), problem, problem && { formula, condition, name: q('#vr-name'), target: q('#vr-target') }[problem.part]);
  function check(wait = 450) {
    clearTimeout(timer);
    timer = setTimeout(async () => {
      const r = draft(), rows = q('#vr-rows'), mine = ++asked;
      if (!r.formula.trim() || !r.target) {
        say('');
        q('#vr-matched').textContent = '';
        rows.innerHTML = `<tr><td colspan="3" class="text-muted">${r.formula.trim() ? 'Choose what it fills' : 'Write the value first'}</td></tr>`;
        return;
      }
      const res = await apiFetch(`${URL_BASE}/check`, { method: 'POST', body: JSON.stringify({ rule: r, item: q('#vr-item').value.trim() }) });
      if (!res || mine !== asked || !el.isConnected) return;
      if (!res.ok) { rows.innerHTML = '<tr><td colspan="3" class="text-muted">Could not try it</td></tr>'; return; }
      const out = await res.json();
      say(out.problem);
      if (out.problem) { q('#vr-matched').textContent = ''; return; }
      q('#vr-matched').textContent = `${out.matched} of ${out.looked} items`;
      rows.innerHTML = out.rows.length ? out.rows.map(x => `<tr><td>${esc(x.item)}<div class="text-muted">${esc(x.name)}</div></td><td>${esc(x.now)}</td>
        <td>${x.note ? `<span class="text-muted">${esc(x.note)}</span>` : `<strong>${esc(x.value)}</strong>`}</td></tr>`).join('')
        : `<tr><td colspan="3" class="text-muted">${out.looked ? 'For none of these items' : 'No such item'}</td></tr>`;
    }, wait);
  }

  async function save(button, thenRun) {
    const r = draft();
    if (!r.name) { say({ part: 'name', message: 'Name the rule.' }); q('#vr-name').focus(); return; }
    if (!r.target) { say({ part: 'target', message: 'Choose what it fills.' }); q('#vr-target').focus(); return; }
    if (thenRun && r.write_mode === REPLACE && !(await showCustomConfirm(`Replace ${q('#vr-target').selectedOptions[0].textContent} on every item it is for?`, 'Save and run'))) return;
    await guardAgainstDoubleSubmit(button, 'Saving...', async () => {
      const saved = await send('', { ...r, status: thenRun ? 'Active' : r.status });
      if (!saved) return;
      rule = saved;
      if (thenRun && saved.status === 'Active') {
        const out = await send(`/${encodeURIComponent(saved.code)}/run`);
        if (out) { lastTask = `job:${out.job_id}`; await trackTask(lastTask, `Fill values: ${saved.name}`); }
      }
      if (saved.status === 'Pending Approval') showToast('Sent for approval', { variant: 'success' });
      txnDone(ID);
      renderView('pim:value-rules');
    });
  }

  boxes.add(formula, q('#vr-suggest-formula'));
  boxes.add(condition, q('#vr-suggest-condition'));
  // 635.2: plain choices over both boxes; the formula itself under Advanced.
  const pickFrom = () => help?.fields || [];
  hows.push(howBox(formula, pickFrom), howBox(condition, pickFrom, { when: true }));
  ['#vr-target', '#vr-write', '#vr-run'].forEach(s => q(s).addEventListener('change', () => check(0)));
  q('#vr-item').addEventListener('input', () => check());
  q('#vr-find').addEventListener('input', drawHelp);
  q('#vr-save').addEventListener('click', e => save(e.currentTarget, false));
  q('#vr-save-run').addEventListener('click', e => save(e.currentTarget, true));
  q('#vr-reset').addEventListener('click', fill);
  el.addEventListener('click', e => {
    const b = e.target.closest('button');
    if (!b) return;
    if (b.dataset.vrTab) { tab = b.dataset.vrTab; drawHelp(); }
    else if (b.dataset.vrExample) {
      const x = help.examples[Number(b.dataset.vrExample)];
      formula.value = x.formula;
      condition.value = x.condition || '';
      hows.forEach(h => h.sync());
      check(0);
    }
  });

  drawHelp();
  // A reload on this page has no one to open it: it starts a new rule.
  setTimeout(() => { if (el.isConnected && !el.closest('.hidden') && !help) open(null); }, 0);
  async function open(r) {
    rule = r;
    if (await loadHelp()) fill();
  }
  return { el, open };
}
