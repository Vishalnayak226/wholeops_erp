// Workflows (556.6): when a record reaches a point, if it fits, do this. The
// list with the ready-made ones under it, the page one is written on, and the
// log of what each did (its own page, Workflow Log).
//
// The page reads what a workflow may be from the server and checks every
// change there, so it cannot offer or accept what the engine would refuse.
// Lazy: loaded by app.js for the 'workflows' and 'workflow-log' views.
const here = new URL(import.meta.url).search;
const { txnPagedSection, txnRestorePane, txnDone } = await import('./txn-screen.js' + here);
const { formulaBoxes, nameChips, functionLines } = await import('./formula-box.js' + here);
await Promise.all([loadViewStyles('view-workflows.css'), loadViewStyles('formula-box.css')]);

const ID = 'workflows';
const URL_BASE = '/api/v1/workflows';
const esc = v => escapeHTMLText(v == null ? '' : String(v));
const REACHES = 'Reaches', ADDED = 'Is added', SCHEDULE = 'On a schedule';
const TASK = 'Make a task', EMAIL = 'Send an email', CALL = 'Call a web address', SFTP = 'Send by SFTP', PUBLISH = 'Publish to a channel';
const MODULES = { core: 'General', crm_loyalty: 'Customers', custom_orders: 'Custom orders', sales: 'Sales', master_data: 'Masters', oms: 'Orders', pim: 'Products', hr: 'HR', rfq: 'RFQ', wms: 'Warehouse', sales_incentives: 'Incentives' };
const moduleName = key => MODULES[key] || (key || 'general').replace(/_/g, ' ').replace(/^./, c => c.toUpperCase());

// A time saved in a workflow is UTC, without saying so.
const when = v => {
  const d = new Date(/^\d{4}-\d\d-\d\d \d/.test(v || '') ? v.replace(' ', 'T') + 'Z' : v || '');
  return isNaN(d) ? '' : formatDateTime(d);
};

async function send(path, body, options = {}) {
  const res = await apiFetch(path, { method: 'POST', body: JSON.stringify(body || {}), ...options });
  if (!res) return null;
  if (!res.ok) { await showApiError(res, 'Not done.', 'Workflows'); return null; }
  return res.json();
}

async function load(path) {
  const res = await apiFetch(path);
  if (!res) return null;
  if (!res.ok) { await showApiError(res, 'Not loaded.', 'Workflows'); return null; }
  return res.json();
}

const fieldName = f => humanizeIdentifier(f || '').replace(/_/g, ' ');
const startsText = w => {
  const record = getDoctypeLabel(w.doctype);
  if (w.when === REACHES) return `${record}: ${fieldName(w.field)} is ${w.value || '…'}`;
  if (w.when === ADDED) return `${record} is added`;
  return `${w.day || 'Every day'} ${w.time || ''} · ${record}${w.field ? `: ${fieldName(w.field)} is ${w.value || '…'}` : ''}`;
};
const doesText = w => {
  if (w.do === TASK) return `Task · ${w.role || '…'}`;
  if (w.do === EMAIL) return `Email · ${w.to || '…'}${w.file === 'Template' ? ' · file' : w.file ? ' · list' : ''}`;
  if (w.do === SFTP) return `SFTP · ${w.host || '…'}`;
  if (w.do === PUBLISH) return `Channel · ${w.channel || '…'}`;
  let host = w.url || '…';
  try { host = new URL(w.url).host; } catch (_) { /* not written yet */ }
  return `Web address · ${host}`;
};

// ---- the list ------------------------------------------------------------------

export async function renderWorkflowsView(container) {
  const [data, help] = await Promise.all([load(URL_BASE), load(`${URL_BASE}/help`)]);
  if (!data || !help) { renderErrorPanel(container, 'Unable to load the workflows.', () => renderView('workflows')); return; }
  const flows = data.workflows || [];
  const canWrite = canDo('create', 'Workflow'); // 628.14: made only here, so canCreateDoctype (Setup's New) is false
  const ready = canWrite ? (help.ready || []).filter(r => !flows.some(w => w.name === r.workflow.name && w.doctype === r.workflow.doctype)) : [];

  const act = (what, code, label) => `<button type="button" class="btn btn-outline btn-sm" data-wf="${what}" data-code="${esc(code)}">${label}</button>`;
  const row = w => `<tr>
    <td><button type="button" class="link-btn" data-wf="open" data-code="${esc(w.code)}">${esc(w.name)}</button></td>
    <td>${esc(startsText(w))}${w.if ? `<div class="text-muted wf-if">If ${esc(w.if)}</div>` : ''}</td><td>${esc(doesText(w))}</td>
    <td>${esc([w.last_result, when(w.last_run_at)].filter(Boolean).join(' · '))}${w.next_run_at ? `<div class="text-muted">Next ${esc(when(w.next_run_at))}</div>` : ''}</td>
    <td><span class="badge ${w.status === 'Active' ? 'badge-success' : 'badge-secondary'}">${w.status === 'Active' ? 'On' : 'Off'}</span></td>
    <td><div class="wf-actions">${canWrite ? (w.status === 'Active' ? act('off', w.code, 'Turn off') : act('on', w.code, 'Turn on')) + act('try', w.code, 'Try') : ''}</div></td></tr>`;
  const readyRow = (r, i) => `<tr><td>${esc(moduleName(r.module))}</td>
    <td><button type="button" class="link-btn" data-wf-ready="open" data-at="${i}">${esc(r.workflow.name)}</button></td>
    <td>${esc(startsText(r.workflow))}</td><td>${esc(doesText(r.workflow))}</td>
    <td><button type="button" class="btn btn-outline btn-sm" data-wf-ready="${r.open ? 'open' : 'on'}" data-at="${i}">${r.open ? 'Set up' : 'Turn on'}</button></td></tr>`;
  const list = document.createElement('div');
  list.innerHTML = `
    <div class="table-panel"><div class="table-wrapper"><table>
      <thead><tr><th>Workflow</th><th>When</th><th>Does</th><th>Last run</th><th>Status</th><th>Actions</th></tr></thead>
      <tbody>${flows.length ? flows.map(row).join('') : '<tr><td colspan="6" class="text-muted">None yet</td></tr>'}</tbody></table></div></div>
    ${ready.length ? `<div class="table-panel wf-ready"><h2>Ready to use</h2><div class="table-wrapper"><table>
      <thead><tr><th>Module</th><th>Workflow</th><th>When</th><th>Does</th><th></th></tr></thead>
      <tbody>${ready.map(readyRow).join('')}</tbody></table></div></div>` : ''}`;

  const editor = workflowEditor(help);
  const section = txnPagedSection({ id: ID, title: 'Workflows', page: 'Workflow', count: flows.length, newLabel: 'New workflow', form: editor.el, list });
  const newButton = section.querySelector('.page-section-actions .btn-primary');
  if (canWrite) newButton?.addEventListener('click', () => editor.open(null));
  else newButton?.remove();
  container.appendChild(section);
  txnRestorePane(ID);

  const edit = async w => { await editor.open(w); window.txnShowPane(`${ID}:new`); };
  list.addEventListener('click', async e => {
    const b = e.target.closest('[data-wf], [data-wf-ready]');
    if (!b) return;
    if (b.dataset.wfReady) {
      const r = ready[Number(b.dataset.at)];
      if (b.dataset.wfReady === 'open') { await edit(r.workflow); return; }
      await guardAgainstDoubleSubmit(b, 'Turning on...', async () => { if (await send(URL_BASE, { ...r.workflow, status: 'Active' })) renderView('workflows'); });
      return;
    }
    const w = flows.find(x => x.code === b.dataset.code);
    if (!w) return;
    if (b.dataset.wf === 'open') { await edit(w); return; }
    if (b.dataset.wf === 'try') {
      const what = w.when === SCHEDULE ? 'every record that fits' : 'the newest record that fits';
      if (!(await showCustomConfirm(`${w.do} now for ${what}?`, w.name))) return;
      await guardAgainstDoubleSubmit(b, 'Trying...', async () => {
        if (await send(`${URL_BASE}/${encodeURIComponent(w.code)}/try`, {}, { commandKey: 'workflow.try' })) renderView('workflow-log');
      });
      return;
    }
    await guardAgainstDoubleSubmit(b, 'Saving...', async () => { if (await send(URL_BASE, { ...w, status: b.dataset.wf === 'on' ? 'Active' : 'Inactive' })) renderView('workflows'); });
  });
}

// ---- the page a workflow is written on ------------------------------------------

function workflowEditor(help) {
  const options = (list, first) => (first ? `<option value="">${first}</option>` : '') + list.map(v => `<option>${esc(v)}</option>`).join('');
  const groups = {};
  (help.types || []).forEach(t => (groups[moduleName(t.module)] = groups[moduleName(t.module)] || []).push([t.doctype, getDoctypeLabel(t.doctype)]));
  const types = Object.keys(groups).sort().map(g => `<optgroup label="${esc(g)}">${groups[g].sort((a, b) => a[1].localeCompare(b[1])).map(([v, label]) =>
    `<option value="${esc(v)}">${esc(label)}</option>`).join('')}</optgroup>`).join('');

  // A group with data-for shows when the workflow starts, or does, one of those.
  const el = document.createElement('div');
  el.className = 'wf-edit';
  el.innerHTML = `
    <div class="table-panel wf-form">
      <div class="form-group"><label class="form-label" for="wf-name">Name</label><input id="wf-name" class="form-input" maxlength="120" autocomplete="off"></div>
      <h2>When</h2>
      <div class="wf-row">
        <div class="form-group"><label class="form-label" for="wf-doctype">Record</label><select id="wf-doctype" class="form-input"><option value="">Choose</option>${types}</select></div>
        <div class="form-group"><label class="form-label" for="wf-when">Starts</label><select id="wf-when" class="form-input">
          <option value="${REACHES}">When it reaches a value</option><option value="${ADDED}">When it is added</option><option value="${SCHEDULE}">On a schedule</option></select></div>
        <div class="form-group" data-for="${SCHEDULE}"><label class="form-label" for="wf-day">Day</label><select id="wf-day" class="form-input">${options(help.days || [])}</select></div>
        <div class="form-group" data-for="${SCHEDULE}"><label class="form-label" for="wf-time">Time</label><input id="wf-time" class="form-input" type="time"></div>
        <div class="form-group" data-for="${REACHES}|${SCHEDULE}"><label class="form-label" for="wf-field">Field</label><select id="wf-field" class="form-input"></select></div>
        <div class="form-group" data-for="${REACHES}|${SCHEDULE}"><label class="form-label" for="wf-value">Is</label><input id="wf-value" class="form-input" list="wf-values" autocomplete="off"><datalist id="wf-values"></datalist></div>
      </div>
      <div class="form-group"><label class="form-label" for="wf-if">If</label>
        <input id="wf-if" class="form-input fx-code" spellcheck="false" autocapitalize="off" autocomplete="off" placeholder="Every record" aria-describedby="wf-say">
        <div class="fx-suggest" id="wf-suggest-if"></div></div>
      <h2>Do</h2>
      <div class="wf-row">
        <div class="form-group"><label class="form-label" for="wf-do">Action</label><select id="wf-do" class="form-input">${options([TASK, EMAIL, CALL, SFTP, PUBLISH])}</select></div>
        <div class="form-group" data-for="${TASK}"><label class="form-label" for="wf-role">For</label><select id="wf-role" class="form-input">${options(help.roles || [], 'Choose')}</select></div>
        <div class="form-group" data-for="${EMAIL}"><label class="form-label" for="wf-to">To</label><input id="wf-to" class="form-input" autocomplete="off" spellcheck="false" autocapitalize="off"><div class="fx-suggest" id="wf-suggest-to"></div></div>
        <div class="form-group" data-for="${CALL}"><label class="form-label" for="wf-url">Address</label><input id="wf-url" class="form-input" type="url" placeholder="https://" autocomplete="off"></div>
        <div class="form-group" data-for="${CALL}"><label class="form-label" for="wf-secret">Signing key</label><input id="wf-secret" class="form-input" type="password" autocomplete="new-password"></div>
        <div class="form-group" data-for="${PUBLISH}"><label class="form-label" for="wf-channel">Channel</label><select id="wf-channel" class="form-input"></select></div>
        <div class="form-group" data-for="${SFTP}"><label class="form-label" for="wf-host">Server</label><input id="wf-host" class="form-input" placeholder="sftp.example.com" autocomplete="off" spellcheck="false" autocapitalize="off"></div>
        <div class="form-group" data-for="${SFTP}"><label class="form-label" for="wf-port">Port</label><input id="wf-port" class="form-input" type="number" min="1" max="65535" placeholder="22"></div>
        <div class="form-group" data-for="${SFTP}"><label class="form-label" for="wf-user">User</label><input id="wf-user" class="form-input" autocomplete="off" spellcheck="false" autocapitalize="off"></div>
        <div class="form-group" data-for="${SFTP}"><label class="form-label" for="wf-password">Password</label><input id="wf-password" class="form-input" type="password" autocomplete="new-password"></div>
        <div class="form-group" data-for="${SFTP}"><label class="form-label" for="wf-folder">Folder</label><input id="wf-folder" class="form-input" placeholder="/incoming" autocomplete="off" spellcheck="false" autocapitalize="off"></div>
        <div class="form-group" data-for="${TASK}|${EMAIL}|${CALL}"><label class="form-label" for="wf-each">Send</label><select id="wf-each" class="form-input"><option value="1">One for each record</option><option value="">One for all together</option></select></div>
      </div>
      <details data-for="${SFTP}" id="wf-key-box"><summary>Private key</summary><textarea id="wf-private_key" class="form-input fx-code" rows="4" aria-label="Private key" autocomplete="off" spellcheck="false" placeholder="Paste the whole key file"></textarea></details>
      <div id="wf-host-key" class="text-muted" data-for="${SFTP}"></div>
      <div class="form-group" data-for="${TASK}|${EMAIL}"><label class="form-label" for="wf-subject" id="wf-subject-label">Subject</label>
        <input id="wf-subject" class="form-input" maxlength="300" autocomplete="off"><div class="fx-suggest" id="wf-suggest-subject"></div></div>
      <div class="form-group" data-for="${TASK}|${EMAIL}|${CALL}"><label class="form-label" for="wf-message">Message</label>
        <textarea id="wf-message" class="form-input" rows="3"></textarea><div class="fx-suggest" id="wf-suggest-message"></div></div>
      <div class="wf-row" id="wf-files">
        <div class="form-group"><label class="form-label" for="wf-file">File</label><select id="wf-file" class="form-input"><option value="">None</option><option value="List">List (CSV)</option><option value="Template">Export template</option></select></div>
        <div class="form-group" data-file><label class="form-label" for="wf-template">Template</label><select id="wf-template" class="form-input"></select></div>
        <div class="form-group" data-file><label class="form-label" for="wf-format">As</label><select id="wf-format" class="form-input"><option value="xlsx">Excel</option><option value="csv">CSV</option></select></div>
      </div>
      <details id="wf-columns-box"><summary>Columns <span id="wf-columns-count" class="text-muted"></span></summary><div id="wf-columns" class="wf-checks"></div></details>
      <div id="wf-say" class="fx-say" role="status" aria-live="polite"></div>
      <div class="wf-bar"><button type="button" class="btn btn-primary" id="wf-on">Save and turn on</button>
        <button type="button" class="btn btn-outline" id="wf-save">Save</button>
        <button type="button" class="btn btn-outline" id="wf-reset">Reset</button></div>
    </div>
    <div class="wf-side">
      <div class="table-panel wf-try"><strong>Now</strong><div id="wf-now" class="text-muted">Choose the record first</div></div>
      <div class="table-panel wf-help">
        <div class="wf-bar"><button type="button" class="btn btn-sm btn-primary" data-wf-tab="fields">Fields</button><button type="button" class="btn btn-sm btn-outline" data-wf-tab="functions">Functions</button>
          <input id="wf-find" class="form-input" type="search" placeholder="Find" aria-label="Find a field or function"></div>
        <div class="fx-names"></div>
      </div>
    </div>`;

  const q = s => el.querySelector(s);
  const of = part => q(`#wf-${part}`);
  let flow = null, about = null, tab = 'fields', timer = 0, asked = 0, opened = false;
  const abouts = {}; // record type -> its fields, values and templates
  const boxes = formulaBoxes(el, () => about && { fields: about.fields, functions: help.functions || [] }, () => check());
  boxes.add(of('if'), q('#wf-suggest-if'));
  ['to', 'subject', 'message'].forEach(p => boxes.add(of(p), q(`#wf-suggest-${p}`), { braces: true }));

  // What shows depends on when it starts and what it does.
  function layout() {
    const now = [of('when').value, of('do').value], does = of('do').value;
    el.querySelectorAll('[data-for]').forEach(g => g.classList.toggle('hidden', !g.dataset.for.split('|').some(x => now.includes(x))));
    q('#wf-subject-label').textContent = does === TASK ? 'What to do' : 'Subject';
    const filed = does === SFTP || (does === EMAIL && !of('each').value), template = of('file').querySelector('[value="Template"]');
    const items = !!(help.types || []).find(t => t.doctype === of('doctype').value)?.items;
    template.disabled = template.hidden = !items;
    // Only an item can go to a channel.
    const publish = [...of('do').options].find(o => o.value === PUBLISH);
    publish.disabled = publish.hidden = !items && does !== PUBLISH;
    if (template.disabled && of('file').value === 'Template') of('file').value = '';
    q('#wf-files').classList.toggle('hidden', !filed);
    el.querySelectorAll('[data-file]').forEach(g => g.classList.toggle('hidden', of('file').value !== 'Template'));
    q('#wf-columns-box').classList.toggle('hidden', !about || !(does === CALL || (filed && of('file').value === 'List')));
  }

  // learn loads what the chosen record type has, and draws what depends on it.
  async function learn(keep = {}) {
    const type = of('doctype').value;
    about = abouts[type] || null;
    if (type && !about) {
      const got = await load(`${URL_BASE}/help?doctype=${encodeURIComponent(type)}`);
      if (!got || of('doctype').value !== type) return;
      about = abouts[type] = { fields: got.fields || [], values: got.values || {}, templates: got.templates || [], channels: got.channels || [] };
    }
    const fields = about ? about.fields : [], scheduled = of('when').value === SCHEDULE;
    const own = fields.filter(f => f.group === 'Record' && f.name !== 'id' && f.name !== 'product_groups');
    // The fields with a few set values come first: those are the ones that are reached.
    const set = own.filter(f => (about.values[f.name] || []).length), rest = own.filter(f => !set.includes(f));
    const opts = list => list.map(f => `<option value="${esc(f.name)}">${esc(f.label)}</option>`).join('');
    of('field').innerHTML = `<option value="">${scheduled ? 'Any' : 'Choose'}</option>${opts(set)}${rest.length ? `<optgroup label="Other">${opts(rest)}</optgroup>` : ''}`;
    of('field').value = keep.field ?? (!scheduled && set.some(f => f.name === 'status') ? 'status' : '');
    if (of('field').selectedIndex < 0) of('field').value = '';
    of('template').innerHTML = `<option value="">Choose</option>${(about ? about.templates : []).map(t => `<option value="${esc(t.code)}">${esc(t.name)}</option>`).join('')}`;
    of('template').value = keep.template || '';
    of('channel').innerHTML = `<option value="">Choose</option>${(about ? about.channels : []).map(c => `<option value="${esc(c.code)}">${esc(c.name)}</option>`).join('')}`;
    of('channel').value = keep.channel || '';
    const chosen = new Set(keep.columns || []);
    q('#wf-columns').innerHTML = fields.map(f => `<label><input type="checkbox" value="${esc(f.name)}"${(chosen.size ? chosen.has(f.name) : f.group === 'Record') ? ' checked' : ''}> ${esc(f.label)}</label>`).join('');
    values();
    layout();
    drawHelp();
    countColumns();
  }
  function values() {
    q('#wf-values').innerHTML = ((about && about.values[of('field').value]) || []).map(v => `<option value="${esc(v)}"></option>`).join('');
  }
  const columns = () => [...el.querySelectorAll('#wf-columns input:checked')].map(x => x.value);
  function countColumns() { q('#wf-columns-count').textContent = columns().length || ''; }

  function drawHelp() {
    el.querySelectorAll('[data-wf-tab]').forEach(b => {
      const on = b.dataset.wfTab === tab;
      b.setAttribute('aria-pressed', String(on));
      b.classList.toggle('btn-primary', on);
      b.classList.toggle('btn-outline', !on);
    });
    const find = q('#wf-find').value;
    const html = tab === 'fields' ? nameChips(about ? about.fields : [], find) : functionLines(help.functions || [], find);
    q('.fx-names').innerHTML = html || `<p class="text-muted">${tab === 'fields' && !about ? 'Choose the record first' : 'None'}</p>`;
  }

  function draft() {
    const w = { code: flow ? flow.code || '' : '', status: flow && flow.status === 'Active' ? 'Active' : 'Inactive', each: !!of('each').value };
    ['name', 'doctype', 'when', 'if', 'do', 'subject', 'message'].forEach(p => { w[p] = of(p).value.trim(); });
    if (w.when === SCHEDULE) { w.day = of('day').value; w.time = of('time').value; }
    if (w.when !== ADDED) { w.field = of('field').value; w.value = w.field ? of('value').value.trim() : ''; }
    if (w.do === TASK) w.role = of('role').value;
    if (w.do === CALL) { w.url = of('url').value.trim(); w.secret = of('secret').value; w.columns = columns(); }
    if (w.do === PUBLISH || w.do === SFTP) { w.each = false; w.subject = w.message = ''; }
    if (w.do === PUBLISH) w.channel = of('channel').value;
    if (w.do === SFTP) {
      ['host', 'user', 'folder'].forEach(p => { w[p] = of(p).value.trim(); });
      w.port = Number(of('port').value) || 0;
      w.password = of('password').value;
      w.private_key = of('private_key').value;
    }
    if (w.do === EMAIL || w.do === SFTP) {
      if (w.do === EMAIL) w.to = of('to').value.trim();
      w.file = w.each ? '' : of('file').value;
      if (w.file === 'List') w.columns = columns();
      if (w.file === 'Template') { w.template = of('template').value; w.format = of('format').value; }
    }
    return w;
  }

  async function fill() {
    const w = flow || { each: true };
    ['name', 'doctype', 'value', 'if', 'role', 'to', 'url', 'subject', 'message', 'file', 'host', 'port', 'user', 'folder'].forEach(p => { of(p).value = w[p] || ''; });
    of('when').value = w.when || REACHES;
    of('do').value = w.do || TASK;
    of('each').value = w.each ? '1' : '';
    of('day').value = w.day || 'Every day';
    of('time').value = w.time || '09:00';
    of('format').value = w.format || 'xlsx';
    of('secret').value = '';
    of('secret').placeholder = w.has_secret ? 'Saved' : '';
    of('password').value = of('private_key').value = '';
    of('password').placeholder = w.has_login ? 'Saved' : '';
    q('#wf-key-box').open = false;
    q('#wf-host-key').textContent = w.host_key ? `Server identity ${w.host_key}` : '';
    boxes.clear();
    say(null);
    await learn({ field: flow ? w.field || '' : undefined, template: w.template, channel: w.channel, columns: w.columns });
    check(0);
  }

  const say = problem => boxes.say(q('#wf-say'), problem, problem && of(problem.part));

  function check(wait = 450) {
    clearTimeout(timer);
    timer = setTimeout(async () => {
      const w = draft(), now = q('#wf-now'), mine = ++asked;
      if (!w.doctype) { say(null); now.textContent = 'Choose the record first'; return; }
      const res = await apiFetch(`${URL_BASE}/check`, { method: 'POST', body: JSON.stringify(w) });
      if (!res || mine !== asked || !el.isConnected) return;
      if (!res.ok) { now.textContent = 'Could not check it'; return; }
      const out = await res.json();
      if (out.problem) {
        // A box still empty is not a mistake while the page is being filled in.
        const empty = !out.problem.length && !(of(out.problem.part)?.value || '').trim();
        say(empty ? null : out.problem);
        now.textContent = empty ? out.problem.message : '';
        return;
      }
      say(null);
      now.innerHTML = `<div>${esc([`${out.fitting} fit now`, out.next && `Next: ${out.next}`].filter(Boolean).join(' · '))}</div>${out.record ? `<div class="wf-sample"><div class="text-muted">${esc(out.record)}</div>
        ${out.to ? `<div>${esc(out.to)}</div>` : ''}${out.subject && (w.do === TASK || w.do === EMAIL) ? `<strong>${esc(out.subject)}</strong>` : ''}<div>${esc(out.message || '')}</div></div>` : ''}`;
    }, wait);
  }

  async function save(button, on) {
    const w = draft();
    if (!w.name) { say({ part: 'name', message: 'Name the workflow.' }); of('name').focus(); return; }
    await guardAgainstDoubleSubmit(button, 'Saving...', async () => {
      // The check says which box is wrong; a refused save only that one is.
      const res = await apiFetch(`${URL_BASE}/check`, { method: 'POST', body: JSON.stringify(w) });
      const out = res && res.ok ? await res.json() : {};
      if (out.problem) { clearTimeout(timer); asked++; say(out.problem); of(out.problem.part)?.focus(); return; }
      if (!await send(URL_BASE, { ...w, status: on ? 'Active' : w.status })) return;
      txnDone(ID);
      renderView('workflows');
    });
  }

  el.addEventListener('change', async e => {
    const id = e.target.id;
    if (id === 'wf-doctype') { of('value').value = ''; await learn(); }
    else if (id === 'wf-when') await learn({ field: of('field').value || undefined, template: of('template').value, channel: of('channel').value, columns: columns() });
    else if (id === 'wf-field') { of('value').value = ''; values(); }
    else if (e.target.closest('#wf-columns')) countColumns();
    else if (e.target.tagName !== 'SELECT') return;
    layout();
    check(0);
  });
  ['value', 'url', 'time', 'host', 'port', 'user', 'folder'].forEach(p => of(p).addEventListener('input', () => check()));
  q('#wf-find').addEventListener('input', drawHelp);
  el.addEventListener('click', e => { const b = e.target.closest('[data-wf-tab]'); if (b) { tab = b.dataset.wfTab; drawHelp(); } });
  of('on').addEventListener('click', e => save(e.currentTarget, true));
  of('save').addEventListener('click', e => save(e.currentTarget, false));
  of('reset').addEventListener('click', fill);

  async function open(w) { opened = true; flow = w; await fill(); }
  // A reload on this page has no one to open it: it starts a new workflow.
  setTimeout(() => { if (el.isConnected && !el.closest('.hidden') && !opened) open(null); }, 0);
  return { el, open };
}

// ---- the log ----------------------------------------------------------------------

const RUN_BADGE = { Done: 'badge-success', Failed: 'badge-danger', 'Not sent': 'badge-warning', Held: 'badge-warning' };

export async function renderWorkflowLogView(container) {
  const data = await load('/api/v1/workflow-runs');
  if (!data) { renderErrorPanel(container, 'Unable to load the log.', () => renderView('workflow-log')); return; }
  const runs = data.runs || [], canWrite = canDo('create', 'Workflow');
  const again = r => (canWrite && r.status !== 'Done' && RUN_BADGE[r.status]
    ? `<button type="button" class="btn btn-outline btn-sm" data-wf-log="retry" data-id="${esc(r.id)}">${r.status === 'Held' ? 'Go ahead' : 'Try again'}</button>` : '');
  const row = r => `<tr><td>${esc(when(r.at))}</td><td>${esc(r.name)}<div class="text-muted">${esc(r.action)}</div></td>
    <td>${r.records > 1 ? `${Number(r.records).toLocaleString('en-IN')} · ` : ''}${esc(r.first)}${r.records > 3 ? '…' : ''}</td>
    <td><span class="badge ${RUN_BADGE[r.status] || 'badge-secondary'}">${esc(r.status)}</span></td><td class="wf-note">${esc(r.note)}</td><td>${again(r)}</td></tr>`;
  const el = document.createElement('div');
  el.innerHTML = `
    <div class="page-header"><div class="page-title-section"><h1 class="page-title">Workflow Log</h1></div>
      <span class="page-section-actions"><button type="button" class="btn btn-outline" data-wf-log="refresh">Refresh</button></span></div>
    <div class="table-panel"><div class="table-wrapper"><table>
      <thead><tr><th>Time</th><th>Workflow</th><th>Records</th><th>Result</th><th>Note</th><th></th></tr></thead>
      <tbody>${runs.length ? runs.map(row).join('') : '<tr><td colspan="6" class="text-muted">Nothing yet</td></tr>'}</tbody></table></div></div>`;
  container.appendChild(el);
  el.addEventListener('click', async e => {
    const b = e.target.closest('[data-wf-log]');
    if (!b) return;
    if (b.dataset.wfLog === 'refresh') { renderView('workflow-log'); return; }
    await guardAgainstDoubleSubmit(b, 'Sending...', async () => { if (await send(`/api/v1/workflow-runs/${encodeURIComponent(b.dataset.id)}/retry`)) renderView('workflow-log'); });
  });
  // One on its way is looked at again until it has arrived.
  if (runs.some(r => r.status === 'Waiting' || r.status === 'Collecting')) setTimeout(() => { if (el.isConnected && !document.hidden) renderView('workflow-log'); }, 5000);
}
