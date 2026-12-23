// PIM templates (573.4): the list of export or import templates, and the page
// one is written on, column by column, with real values beside each.
//
// Both sides use the same formula language as Value Rules. An export column
// reads the item's properties; an import column reads the file's own columns.
// Lazy: loaded by view-pim.js for 'export-templates' and 'import-templates'.
const v = new URL(import.meta.url).search;
const { txnPagedSection, txnRestorePane, txnDone } = await import('./txn-screen.js' + v);
const { formulaBoxes, nameChips, functionLines, written, howBox } = await import('./formula-box.js' + v);
await Promise.all([loadViewStyles('view-pim-templates.css'), loadViewStyles('formula-box.css')]);

const BASE = '/api/v1/pim';
const esc = x => escapeHTMLText(x == null ? '' : String(x));
const count = (n, one) => `${Number(n || 0).toLocaleString('en-IN')} ${one}${Number(n) === 1 ? '' : 's'}`;
const SIDES = {
  export: { id: 'pim-et', doctype: 'PIMExportTemplate', view: 'pim:export-templates', title: 'Export templates', other: 'Channel' },
  import: { id: 'pim-it', doctype: 'PIMImportTemplate', view: 'pim:import-templates', title: 'Import templates', other: 'Fills' },
};
// The fixed columns of an export that is for no channel: kept as they were.
const PLAIN = ['item_code', 'name', 'title', 'short_desc', 'tags', 'family', 'category', 'completeness_score', 'has_main_image', 'variant_count'];

async function getJSON(url, what) {
  const res = await apiFetch(url);
  if (!res) return null;
  if (!res.ok) { await showApiError(res, what, 'Templates'); return null; }
  return res.json();
}

const columnsOf = t => {
  if (Array.isArray(t.column_mappings)) return t.column_mappings;
  try { return JSON.parse(t.column_mappings || '[]'); } catch (_) { return []; }
};

function saveBlob(blob, name) {
  const a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 5000);
}

// download runs an export template and says what was left out.
async function download(id, format) {
  const res = await apiFetch(`${BASE}/export-templates/${encodeURIComponent(id)}/run${format === 'xlsx' ? '?format=xlsx' : ''}`, { method: 'POST' });
  if (!res) return;
  if (!res.ok) { await showApiError(res, 'Not downloaded.', 'Templates'); return; }
  saveBlob(await res.blob(), `${id}.${format}`);
  const n = Number(res.headers.get('X-Export-Skipped-Count') || 0);
  if (!n) return;
  let why = [];
  try { why = JSON.parse(decodeURIComponent((res.headers.get('X-Export-Skipped') || '').replace(/\+/g, ' '))); } catch (_) { /* the count is enough */ }
  await showCustomAlert(`${count(n, 'item')} left out.\n${why.slice(0, 10).map(x => `${x.item}: ${[x.column, x.reason].filter(Boolean).join(' - ')}`).join('\n')}`, 'Downloaded');
}

export async function renderTemplates(container, side) {
  const s = SIDES[side];
  const res = await apiFetch(`/api/v1/doc/${s.doctype}?limit=200`);
  if (!res) return;
  if (!res.ok) { renderErrorPanel(container, 'Unable to load the templates.', () => renderView(s.view)); return; }
  const all = await res.json() || [];
  const mayEdit = canUpdateDoctype(s.doctype);

  const row = t => {
    const act = (what, label) => `<button type="button" class="btn btn-outline btn-sm" data-pt="${what}" data-id="${esc(t.id)}">${label}</button>`;
    const off = t.status === 'Inactive';
    const buttons = off ? [] : side === 'export' ? [act('csv', 'CSV'), act('xlsx', 'Excel')] : [act('file', 'Import a file')];
    if (mayEdit) buttons.push(act('turn', off ? 'Turn on' : 'Turn off'));
    return `<tr><td><button type="button" class="link-btn" data-pt="open" data-id="${esc(t.id)}">${esc(t.name || t.id)}</button></td>
      <td>${esc(side === 'export' ? t.channel || '' : t.target_doctype || 'Item')}</td><td>${columnsOf(t).length}</td>
      <td><span class="badge ${off ? 'badge-secondary' : 'badge-success'}">${off ? 'Off' : 'On'}</span></td><td><div class="pt-bar">${buttons.join('')}</div></td></tr>`;
  };
  const list = document.createElement('div');
  list.className = 'table-panel';
  list.innerHTML = `<div class="table-wrapper"><table><thead><tr><th>Template</th><th>${s.other}</th><th>Columns</th><th>Status</th><th>Actions</th></tr></thead>
    <tbody>${all.length ? all.map(row).join('') : '<tr><td colspan="5" class="text-muted">None yet</td></tr>'}</tbody></table></div>`;

  const editor = templateEditor(side, all);
  const section = txnPagedSection({ id: s.id, title: s.title, page: 'Template', count: all.length, newLabel: 'New template', form: editor.el, list });
  const add = section.querySelector('.page-section-actions .btn-primary');
  if (side === 'import' && add) { // 635.1: one press to bring a file in; the template that fits opens by itself
    const go = Object.assign(document.createElement('button'), { type: 'button', className: 'btn btn-outline', textContent: 'Import a file' });
    const pick = Object.assign(document.createElement('input'), { type: 'file', accept: '.csv,.xlsx', className: 'hidden' });
    pick.setAttribute('aria-label', 'File');
    add.before(go, pick);
    go.addEventListener('click', () => pick.click());
    pick.addEventListener('change', async () => {
      const f = pick.files[0];
      pick.value = '';
      const got = f && await editor.inspect(f);
      if (!got) return;
      window.txnShowPane(`${s.id}:new`);
      await editor.open(fitting(all, got.file.headers), false, { f, got });
    });
  }
  if (!canCreateDoctype(s.doctype)) add?.remove();
  section.dataset.keepsWork = ''; // the page keeps its own unsaved columns
  container.appendChild(section);
  txnRestorePane(s.id);

  const show = async (t, pick) => {
    window.txnShowPane(`${s.id}:new`);
    await editor.open(t, pick);
  };
  add?.addEventListener('click', () => editor.open(null));
  list.addEventListener('click', async e => {
    const b = e.target.closest('[data-pt]');
    const t = b && all.find(x => x.id === b.dataset.id);
    if (!t) return;
    if (b.dataset.pt === 'open' || b.dataset.pt === 'file') {
      await show(t, b.dataset.pt === 'file');
    } else if (b.dataset.pt === 'turn') {
      await guardAgainstDoubleSubmit(b, '...', async () => {
        if (await saveTemplate(s, { ...t, status: t.status === 'Inactive' ? 'Active' : 'Inactive' })) renderView(s.view);
      });
    } else {
      await guardAgainstDoubleSubmit(b, 'Working...', () => download(t.id, b.dataset.pt));
    }
  });

  // The property map opens one template by name.
  const want = window.pimOpenRecord;
  window.pimOpenRecord = null;
  const wanted = want && want.view === s.view && all.find(t => t.id === want.id);
  if (wanted) await show(wanted);
}

// fitting is the saved template whose file columns are all in this file, the
// one that reads the most of them; null makes a new one (635.1).
function fitting(all, headers) {
  const has = new Set(headers.map(h => String(h).trim().toLowerCase()));
  let best = null, most = 0;
  for (const t of all) {
    const from = columnsOf(t).map(c => String(c.source_column || '').trim().toLowerCase()).filter(Boolean);
    if (t.status !== 'Inactive' && from.length > most && from.every(c => has.has(c))) [best, most] = [t, from.length];
  }
  return best;
}

// saveTemplate writes a template through the record service every other record
// uses, so its rights, history and checks are the usual ones.
async function saveTemplate(s, t, isNew = false) {
  const { id, version, created_at, updated_at, created_by, ...data } = t;
  data.column_mappings = columnsOf(t);
  if (!isNew && typeof version === 'number') data.expected_version = version;
  const res = await apiFetch(`/api/v1/doc/${s.doctype}${isNew ? '' : `/${encodeURIComponent(id)}`}`, { method: 'POST', body: JSON.stringify(data) });
  if (!res) return false;
  if (!res.ok) { await showApiError(res, 'Not saved.', 'Templates'); return false; }
  return true;
}

// ---- the page a template is written on ---------------------------------------

function templateEditor(side, all) {
  const s = SIDES[side], out = side === 'export';
  const el = document.createElement('div');
  el.className = 'pt-edit';
  el.innerHTML = `
    <div class="table-panel pt-top">
      <div class="pt-fields">
        <label class="pt-new">Start from<select class="form-input" id="pt-ready"><option value="">Empty</option></select></label>
        <label class="pt-site hidden">Website<input class="form-input" id="pt-site" placeholder="www.example.com" autocomplete="off"></label>
        <label>Name<input class="form-input" id="pt-name" maxlength="120" autocomplete="off"></label>
        ${out ? `<label>Channel<select class="form-input" id="pt-channel"><option value="">None</option></select></label>
        <label>Rows<select class="form-input" id="pt-rows"><option value="All Rows">Every item</option><option value="Parent Only - Variants Collapsed">One per design</option></select></label>
        <label>Heading row<select class="form-input" id="pt-head"><option value="No">Yes</option><option value="Yes">No</option></select></label>` : ''}
      </div>
      <div class="pt-bar">
        <button type="button" class="btn btn-primary" id="pt-save">Save</button>
        <button type="button" class="btn btn-outline" id="pt-go">${out ? 'Save and download' : 'Save and import'}</button>
        <button type="button" class="btn btn-outline" id="pt-file">${out ? 'Headings from a file' : 'Choose file'}</button>
        <input type="file" id="pt-pick" class="hidden" accept=".csv,.xlsx" aria-label="File">
        <button type="button" class="btn btn-outline" id="pt-reset">Reset</button>
        <span class="text-muted" id="pt-note" role="status"></span>
      </div>
      <div id="pt-result"></div>
    </div>
    <div class="table-panel pt-cols">
      <div class="pt-bar"><strong id="pt-count"></strong>${out ? '<input id="pt-item" class="form-input" placeholder="Latest items" aria-label="Item code">' : ''}<span class="text-muted" id="pt-looked"></span></div>
      <div class="table-wrapper"><table><thead><tr id="pt-heads"></tr></thead><tbody id="pt-lines"></tbody></table></div>
      <button type="button" class="btn btn-outline btn-sm" id="pt-add">+ Add column</button>
    </div>
    <div class="table-panel pt-help">
      <div class="pt-bar"><div class="pt-bar" role="tablist" id="pt-tabs"></div><input id="pt-find" class="form-input" type="search" placeholder="Find" aria-label="Find a property or function"></div>
      <div class="fx-names"></div>
    </div>`;

  const q = x => el.querySelector(x);
  const rowsOf = () => [...el.querySelectorAll('#pt-lines tr[data-i]')];
  let record = null, lines = [], help = null, helpFor = null, file = null, upload = null, tab = 'fields', timer = 0, asked = 0, listed = false, samples = [];
  const names = () => help && { functions: help.functions, fields: out ? help.fields : (file ? file.headers : []).map(h => ({ name: h, label: h, group: 'File' })) };
  const boxes = formulaBoxes(el, names, () => { readBoxes(); check(); });
  const note = text => { q('#pt-note').textContent = text || ''; };

  // ---- a saved column as the text in its box, and back. One nobody touched
  // goes back exactly as it was.
  const named = h => (/^[\p{L}_][\p{L}\p{N}_]*$/u.test(h) ? h : `[${h}]`);
  function lineOf(c) {
    let text = c.formula || '';
    if (out) {
      const key = c.field_key || '';
      const known = n => help.fields.some(f => f.name.toLowerCase() === n.toLowerCase());
      if (!text && key) text = known(`channel.${key}`) ? written(`channel.${key}`) : known(key) ? written(key) : '';
      return { head: c.column_header || '', text, was: c, wasText: text };
    }
    if (!text && c.source_column) text = c.default_value && !c.transform_rule ? `first(${named(c.source_column)}, "${c.default_value}")` : named(c.source_column);
    return { target: c.target_field || '', text, was: c, wasText: text, rule: c.transform_rule || '' };
  }
  function columnOf(l) {
    const text = l.text.trim();
    if (l.was && text === l.wasText.trim()) return out ? { ...l.was, column_header: l.head.trim() } : { ...l.was, target_field: l.target };
    const alone = (text.match(/^\[([^\]]+)\]$/) || text.match(/^([\p{L}_][\p{L}\p{N}_]*)$/u) || [])[1] || '';
    if (out) {
      const channel = alone.match(/^channel\.(.+)$/i);
      if (channel) return { field_key: channel[1], column_header: l.head.trim() };
      if (!q('#pt-channel').value && PLAIN.includes(alone.toLowerCase())) return { field_key: alone.toLowerCase(), column_header: l.head.trim() };
      return { field_key: '', column_header: l.head.trim(), formula: text };
    }
    if (alone && (!file || file.headers.some(h => h.toLowerCase() === alone.toLowerCase()))) return { source_column: alone, target_field: l.target };
    return { source_column: '', target_field: l.target, formula: text };
  }
  // The check is asked with formulas, so a plain column shows its values too.
  const tried = l => {
    if (out) return { column_header: l.head, formula: l.text };
    const kept = l.was && l.rule && l.text === l.wasText;
    return { target_field: l.target, formula: kept ? '' : l.text, source_column: kept ? l.was.source_column : '', transform_rule: kept ? l.rule : '', default_value: (kept && l.was.default_value) || '' };
  };

  // ---- the lines
  function targetOptions(now) {
    const same = f => now && f.target.toLowerCase() === now.toLowerCase();
    const groups = {};
    help.targets.forEach(f => (groups[f.group] = groups[f.group] || []).push(f));
    return `<option value="">Not used</option>${!now || help.targets.some(same) ? '' : `<option value="${esc(now)}" selected>${esc(now)}</option>`}` + Object.entries(groups).map(([g, list]) =>
      `<optgroup label="${esc(g)}">${list.map(f => `<option value="${esc(f.target)}"${same(f) ? ' selected' : ''}>${esc(f.label)}</option>`).join('')}</optgroup>`).join('');
  }
  function lineHTML(l, i) {
    const act = (what, sign, title, off) => `<button type="button" class="action-btn" data-pt-do="${what}" title="${title}" aria-label="${title}: column ${i + 1}"${off ? ' disabled' : ''}>${sign}</button>`;
    return `<tr data-i="${i}"${l.pick ? ' class="pt-pick"' : ''}><td>${out ? `<input class="form-input pt-name" value="${esc(l.head)}" maxlength="200" aria-label="Heading of column ${i + 1}">`
      : `<select class="form-input pt-name" aria-label="What column ${i + 1} fills">${targetOptions(l.target)}</select>`}</td>
      <td class="pt-cell"><textarea class="form-input fx-code pt-value" rows="1" spellcheck="false" autocapitalize="off" autocomplete="off" aria-label="Value of column ${i + 1}">${esc(l.text)}</textarea>
        <div class="fx-suggest"></div><div class="fx-say" role="status" aria-live="polite"></div>
        ${l.rule ? `<div class="text-muted">Rule: ${esc(l.rule)}</div>` : ''}${l.need ? `<div class="pt-need">${esc(l.need)}</div>` : ''}</td>
      <td class="pt-now"></td><td class="pt-now pt-2"></td><td class="pt-now pt-3"></td>
      <td><div class="pt-move">${out ? act('up', '↑', 'Move up', !i) + act('down', '↓', 'Move down', i === lines.length - 1) : ''}${act('drop', '✕', 'Remove')}</div></td></tr>`;
  }
  function draw() {
    el.querySelectorAll('#pt-lines .pt-value').forEach(b => boxes.remove(b));
    q('#pt-lines').innerHTML = lines.map(lineHTML).join('') || '<tr><td colspan="6" class="text-muted">None yet</td></tr>';
    const pickFrom = () => names()?.fields || [];
    rowsOf().forEach(tr => {
      boxes.add(tr.querySelector('.pt-value'), tr.querySelector('.fx-suggest'));
      howBox(tr.querySelector('.pt-value'), pickFrom); // 635.2: plain choices; the formula under Advanced
    });
    counted();
    heads();
    check(0);
  }
  function heads() {
    q('#pt-heads').innerHTML = `<th>${out ? 'Heading' : 'Fills'}</th><th>Value</th>${[0, 1, 2].map(i => `<th class="pt-${i + 1}" title="${esc(samples[i]?.name || '')}">${esc(samples[i]?.code || '')}</th>`).join('')}<th></th>`;
    el.dataset.samples = samples.length;
  }
  function readBoxes() {
    rowsOf().forEach(tr => {
      const l = lines[Number(tr.dataset.i)], was = l.text;
      l.text = tr.querySelector('.pt-value').value;
      l[out ? 'head' : 'target'] = tr.querySelector('.pt-name').value;
      if (l.need && l.text !== was) { l.need = ''; tr.querySelector('.pt-need')?.remove(); }
      if (l.pick && l.target) { l.pick = false; tr.classList.remove('pt-pick'); }
    });
    counted();
  }
  // counted says how many columns there are, and how many a file left to choose.
  function counted() {
    const left = lines.filter(l => l.pick).length;
    q('#pt-count').textContent = count(lines.length, 'column') + (left ? ` · ${left} to choose` : '');
  }

  // ---- what is not saved yet: kept in this browser, so a closed tab or a new
  // version loses nothing. Opening the same page again picks it up; Reset drops it.
  const keepName = `pim-${side}-template`;
  let touched = false, dropped = false, opened = false;
  const drop = () => { touched = false; dropped = true; globalThis.keepWorkNow?.(); dropped = false; };
  const boxIds = out ? ['#pt-name', '#pt-channel', '#pt-rows', '#pt-head'] : ['#pt-name'];
  globalThis.keepWorkOf?.(keepName, () => {
    if (dropped) return null;
    if (!touched || !el.isConnected) return undefined;
    readBoxes();
    return { id: record?.id || '', code: el.dataset.code || '', boxes: boxIds.map(x => q(x).value), lines, file };
  });
  function pickUp() {
    const k = globalThis.keptWork?.(keepName);
    if (!k || !Array.isArray(k.lines) || k.id !== (record?.id || '')) return false;
    boxIds.forEach((x, i) => { q(x).value = k.boxes[i]; });
    if (k.code) el.dataset.code = k.code;
    file = k.file || null;
    lines = k.lines;
    touched = true;
    note('Not saved yet');
    return true;
  }

  // ---- the live check
  function check(wait = 450) {
    clearTimeout(timer);
    timer = setTimeout(async () => {
      const mine = ++asked, rows = rowsOf(), looked = q('#pt-looked');
      if (!lines.length || (!out && !file)) { looked.textContent = !out && lines.length ? 'Choose a file to see values' : ''; return; }
      const res = await apiFetch(`${BASE}/templates/check`, { method: 'POST', body: JSON.stringify(out
        ? { side, channel: q('#pt-channel').value, item: q('#pt-item').value.trim(), columns: lines.map(tried) }
        : { side, mappings: lines.map(tried), file }) });
      if (!res || mine !== asked || !el.isConnected) return;
      rows.forEach(tr => { tr.querySelector('.fx-say').innerHTML = ''; });
      if (!res.ok) { looked.textContent = 'Could not try it'; return; }
      const got = await res.json();
      const wrong = got.problem && rows[got.problem.row];
      boxes.say(wrong ? wrong.querySelector('.fx-say') : document.createElement('div'), got.problem, wrong?.querySelector('.pt-value'));
      if (got.problem) { looked.textContent = `Column ${got.problem.row + 1} has a mistake`; return; }
      samples = got.samples;
      heads();
      rows.forEach((tr, i) => {
        const column = got.columns[i] || { values: [], empty: 0 };
        tr.classList.toggle('pt-empty', got.looked > 0 && column.empty === got.looked);
        tr.querySelectorAll('.pt-now').forEach((td, n) => { td.textContent = td.title = column.values[n] || ''; });
      });
      const bad = samples.find(x => x.note);
      looked.textContent = bad ? `${bad.code}: ${bad.note}` : got.looked ? `Tried on ${count(got.looked, out ? 'item' : 'row')}` : out ? 'No such item' : 'The file has no rows';
    }, wait);
  }

  // ---- names and functions to press
  function drawHelp() {
    const tabs = [['fields', out ? 'Properties' : 'File columns'], ['functions', 'Functions']];
    q('#pt-tabs').innerHTML = tabs.map(([id, label]) => `<button type="button" role="tab" aria-selected="${id === tab}" class="btn btn-sm ${id === tab ? 'btn-primary' : 'btn-outline'}" data-pt-tab="${id}">${label}</button>`).join('');
    const n = names(), find = q('#pt-find').value;
    if (n) q('.fx-names').innerHTML = (tab === 'fields' ? nameChips(n.fields, find) : functionLines(n.functions, find)) || '<p class="text-muted">None</p>';
  }
  async function loadHelp() {
    const key = out ? q('#pt-channel').value : record?.target_doctype || 'Item';
    if (help && helpFor === key) return true;
    const got = await getJSON(`${BASE}/templates/help?side=${side}&${out ? 'channel' : 'doctype'}=${encodeURIComponent(key)}`, 'The properties were not loaded.');
    if (!got) return false;
    help = got;
    helpFor = key;
    drawHelp();
    return true;
  }
  async function loadLists() {
    if (listed) return;
    listed = true;
    const [ready, channels] = await Promise.all([
      getJSON(`${BASE}/templates/ready?side=${side}`, 'The ready templates were not loaded.'),
      out && canReadDoctype('Channel') ? apiFetch('/api/v1/doc/Channel?limit=all').then(r => (r && r.ok ? r.json() : [])) : [],
    ]);
    const groups = {};
    (ready?.templates || []).forEach(t => (groups[t.for] = groups[t.for] || []).push(t));
    q('#pt-ready').innerHTML = '<option value="">Empty</option>' + Object.entries(groups).map(([g, list]) => `<optgroup label="${esc(g)}">${list.map(t =>
      `<option value="${esc(t.code)}" data-site="${t.site ? 1 : ''}">${esc(t.name)}${t.added ? ' (added)' : ''}</option>`).join('')}</optgroup>`).join('');
    if (out) q('#pt-channel').innerHTML = '<option value="">None</option>' + (channels || []).map(c => `<option value="${esc(c.id)}">${esc(c.name || c.id)}</option>`).join('');
  }

  // ---- starting points
  async function startFrom(code) {
    q('.pt-site').classList.toggle('hidden', !q('#pt-ready').selectedOptions[0]?.dataset.site);
    delete el.dataset.code;
    if (!code) { lines = []; if (!upload) file = null; note(''); drawHelp(); draw(); return; }
    const t = await getJSON(`${BASE}/templates/ready/${encodeURIComponent(code)}?side=${side}&site=${encodeURIComponent(q('#pt-site').value.trim())}`, 'The template was not loaded.');
    if (!t) return;
    q('#pt-name').value = t.name;
    el.dataset.code = t.code;
    if (!out && !upload) file = t.sample || null;
    lines = t.columns.map(c => ({ head: c.header || '', target: c.target || '', text: c.formula || '', need: c.need || '' }));
    note(t.compare ? 'Compare the headings with the marketplace\'s own file' : '');
    drawHelp();
    draw();
  }
  async function readFile(f) {
    const got = f && await inspect(f);
    if (got) useFile(f, got);
  }
  // inspect reads a file's headings and what each one seems to be.
  async function inspect(f) {
    const form = new FormData();
    form.append('file', f);
    note('Reading...');
    const res = await apiUpload(`${BASE}/templates/inspect-file?side=${side}&channel=${encodeURIComponent(out ? q('#pt-channel').value : '')}`, form);
    note('');
    if (!res) return null;
    if (!res.ok) { await showApiError(res, 'The file was not read.', 'Templates'); return null; }
    return res.json();
  }
  function useFile(f, got) {
    q('#pt-result').innerHTML = '';
    readBoxes();
    if (out) { // the file's headings in its order; a column already written keeps its value
      const had = new Map(lines.map(l => [l.head.trim().toLowerCase(), l]));
      lines = got.columns.map(c => had.get(c.header.toLowerCase()) || { head: c.header, text: c.formula || '' });
    } else {
      file = got.file;
      upload = f;
      if (!lines.length) lines = got.columns.map(c => ({ target: c.target || '', text: named(c.header), pick: !c.target })); // 635.1: marked until chosen
      note(`${f.name}: ${count(file.headers.length, 'column')}`);
    }
    if (!q('#pt-name').value) q('#pt-name').value = f.name.replace(/\.[^.]+$/, '');
    drawHelp();
    draw();
  }

  // ---- saving
  function codeFor(name) {
    const base = (el.dataset.code || name).toUpperCase().replace(/[^A-Z0-9]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 40) || 'TEMPLATE';
    const taken = new Set(all.map(t => String(t.id).toUpperCase()));
    let code = base;
    for (let n = 2; taken.has(code); n++) code = `${base}-${n}`;
    return code;
  }
  async function save() {
    readBoxes();
    const name = q('#pt-name').value.trim();
    const cols = lines.filter(l => (out ? l.head.trim() : l.target)).map(columnOf);
    if (!name) { note('Name the template'); q('#pt-name').focus(); return ''; }
    if (!cols.length) { note(out ? 'Add a column' : 'Choose what a column fills'); return ''; }
    const t = { ...(record || { code: codeFor(name), status: 'Active' }), name, column_mappings: cols };
    if (out) Object.assign(t, { channel: q('#pt-channel').value, variant_mode: q('#pt-rows').value, headerless: q('#pt-head').value });
    else t.target_doctype = record?.target_doctype || 'Item';
    if (!(await saveTemplate(s, t, !record))) return '';
    return record ? record.id : t.code;
  }
  async function leave() { drop(); txnDone(s.id); await renderView(s.view); }

  // runImport saves the template, tries the whole file, then asks with the
  // numbers in front of the person.
  async function runImport() {
    if (!upload) { q('#pt-pick').click(); return; }
    const id = await save();
    if (!id) return;
    const fresh = await getJSON(`/api/v1/doc/${s.doctype}/${encodeURIComponent(id)}`, 'The template was not read back.');
    if (!fresh) return;
    record = fresh;
    drop();
    if (!all.some(t => t.id === id)) all.push(fresh);
    const send = async what => {
      const form = new FormData();
      form.append('file', upload);
      const res = await apiUpload(`${BASE}/import-templates/${encodeURIComponent(id)}/${what}`, form);
      if (!res) return null;
      if (!res.ok) { await showApiError(res, 'Not imported.', 'Templates'); return null; }
      return res.json();
    };
    const trial = await send('preview');
    if (!trial) return;
    const host = q('#pt-result'), good = trial.total_rows - (trial.failed_rows || 0);
    const bad = o => ((o.errors || []).length ? `<div class="table-wrapper pt-bad"><table><thead><tr><th>Row</th><th>Why</th></tr></thead><tbody>${o.errors.slice(0, 50).map(x => `<tr><td>${esc(x.row_number)}</td><td>${esc(x.message)}</td></tr>`).join('')}</tbody></table></div>` : '');
    const tally = o => `${count((o.created_ids || []).length, 'new item')} · ${Number((o.updated_ids || []).length).toLocaleString('en-IN')} changed${o.failed_rows ? ` · ${count(o.failed_rows, 'row')} not taken` : ''}`;
    host.innerHTML = `<div class="pt-bar"><strong>${tally(trial)}</strong>${good ? `<button type="button" class="btn btn-primary" id="pt-import">Import ${count(good, 'row')}</button>` : ''}</div>${bad(trial)}`;
    host.scrollIntoView({ block: 'nearest' });
    host.querySelector('#pt-import')?.addEventListener('click', e => guardAgainstDoubleSubmit(e.currentTarget, 'Importing...', async () => {
      const done = await send('import');
      if (!done) return;
      const job = done.failed_rows && done.import_job_id;
      host.innerHTML = `<div class="pt-bar"><strong>Imported: ${tally(done)}</strong>${job ? '<button type="button" class="btn btn-outline btn-sm" id="pt-fix">Fix them</button><button type="button" class="btn btn-outline btn-sm" id="pt-rest">Download them</button>' : ''}<button type="button" class="btn btn-outline btn-sm" id="pt-close">Close</button></div>${bad(done)}`;
      host.querySelector('#pt-close').addEventListener('click', leave);
      host.querySelector('#pt-fix')?.addEventListener('click', async () => (await loadViewModule('/view-import-jobs.js' + v)).openImportResume(job));
      host.querySelector('#pt-rest')?.addEventListener('click', async () => {
        const rest = await apiFetch(`${BASE}/import-jobs/${encodeURIComponent(job)}/errors.csv`);
        if (rest?.ok) saveBlob(await rest.blob(), `${id}-rows-not-taken.csv`); else if (rest) await showApiError(rest, 'Not downloaded.', 'Templates');
      });
    }));
  }

  // ---- wiring
  q('#pt-ready').addEventListener('change', e => startFrom(e.target.value));
  q('#pt-site').addEventListener('change', () => startFrom(q('#pt-ready').value));
  q('#pt-channel')?.addEventListener('change', async () => { readBoxes(); if (await loadHelp()) draw(); }); // its properties to pick from
  q('#pt-item')?.addEventListener('input', () => check());
  q('#pt-find').addEventListener('input', drawHelp);
  q('#pt-file').addEventListener('click', () => q('#pt-pick').click());
  q('#pt-pick').addEventListener('change', async e => { const f = e.target.files[0]; e.target.value = ''; await readFile(f); });
  q('#pt-add').addEventListener('click', () => { readBoxes(); lines.push({ head: '', target: '', text: '' }); draw(); el.querySelector('#pt-lines tr:last-child .pt-name')?.focus(); });
  q('#pt-save').addEventListener('click', e => guardAgainstDoubleSubmit(e.currentTarget, 'Saving...', async () => { if (await save()) { showToast('Saved', { variant: 'success' }); await leave(); } }));
  q('#pt-go').addEventListener('click', e => guardAgainstDoubleSubmit(e.currentTarget, 'Working...', async () => {
    if (!out) { await runImport(); return; }
    const id = await save();
    if (id) { await download(id, 'csv'); await leave(); }
  }));
  q('#pt-reset').addEventListener('click', () => { drop(); open(record); });
  ['input', 'change'].forEach(t => el.addEventListener(t, e => { if (!e.target.matches('#pt-find, #pt-item')) touched = true; }));
  q('#pt-lines').addEventListener('change', e => { if (e.target.closest('.pt-name')) { readBoxes(); check(0); } });
  el.addEventListener('click', e => {
    const b = e.target.closest('button');
    if (!b) return;
    if (b.matches('#pt-add, [data-pt-do], .fx-names button')) touched = true;
    if (b.dataset.ptTab) { tab = b.dataset.ptTab; drawHelp(); return; }
    if (!b.dataset.ptDo) return;
    readBoxes();
    const i = Number(b.closest('tr').dataset.i);
    if (b.dataset.ptDo === 'drop') lines.splice(i, 1);
    else { const to = b.dataset.ptDo === 'up' ? i - 1 : i + 1; [lines[i], lines[to]] = [lines[to], lines[i]]; }
    draw();
  });
  if (!canCreateDoctype(s.doctype) && !canUpdateDoctype(s.doctype)) ['#pt-save', '#pt-go'].forEach(x => q(x).classList.add('hidden'));

  drawHelp();
  heads();
  // A reload on this page has no one to open it: it starts a new template.
  setTimeout(() => { if (el.isConnected && !el.closest('.hidden') && !opened) open(all.find(t => t.id === globalThis.keptWork?.(keepName)?.id) || null); }, 0);

  async function open(t, pick = false, given = null) { // given: a file Import a file has read already
    opened = true;
    record = t;
    touched = false;
    file = upload = null;
    samples = [];
    delete el.dataset.code;
    q('#pt-result').innerHTML = '';
    note('');
    await loadLists();
    q('.pt-new').classList.toggle('hidden', !!t);
    q('.pt-site').classList.add('hidden');
    q('#pt-ready').value = '';
    q('#pt-name').value = t ? t.name || '' : '';
    if (out) {
      const channel = q('#pt-channel');
      if (t?.channel && ![...channel.options].some(o => o.value === t.channel)) channel.add(new Option(t.channel, t.channel));
      channel.value = t?.channel || '';
      channel.disabled = !!t?.channel_template; // a marketplace's file belongs to its channel
      q('#pt-rows').value = t?.variant_mode || 'All Rows';
      q('#pt-head').value = t?.headerless || 'No';
      q('#pt-item').value = '';
    }
    if (!(await loadHelp())) return;
    if (given || !pickUp()) lines = t ? columnsOf(t).map(lineOf) : []; // a file just chosen starts from that file
    else if (out && !(await loadHelp())) return; // its channel's own properties
    drawHelp();
    draw();
    if (given) useFile(given.f, given.got);
    else if (pick) q('#pt-pick').click();
  }
  return { el, open, inspect };
}
