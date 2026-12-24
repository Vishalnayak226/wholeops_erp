// Guide's wider jobs (items 555.1-555.3), beside the orders and transfers in
// view-guide.js: change one field of any record, do any action on any record,
// press any button on any screen, change a setting, run a report with its
// dates and store, and go through several jobs in turn. What exists comes from
// the ERP's own definitions (record types, fields, menu, reports, settings)
// and guide-atlas.json (each screen's buttons); guide-act.js does the pressing,
// so this person's rights and the screen's confirmations stand.

const V = new URL(import.meta.url).search;
// CALLED: what people call a screen or a button that says it another way, { "menu-id" or
// "menu-id|Button": "words" }. It is one small file with a fixed size (514 bytes, item 631.4) that
// the owner's Guide desk teaches from time to time, keeping only words that guide-know.js does not
// already find (631.8); internal/webasset/guide_called_test.go holds its
// size and shape. Loaded with the modules, so it costs no extra wait; missing, Guide just reads
// without it.
const [{ readJob, readPeriod, readFields, findField, fieldValue, findStore, isAction }, { knowledge, words }, act, CALLED] = await Promise.all([
  import('./guide-read.js' + V), import('./guide-know.js' + V), import('./guide-act.js' + V),
  fetch('/guide-called.json' + V).then(r => (r.ok ? r.json() : {})).catch(() => ({}))]);

/** ui = what view-guide.js lends: names, cards and the page. */
export function widerJobs(ui) {
  const { getJSON, mustGet, why, role, webSearch, strange, findOne, findDocs, docName, nameOf, codeOf, label, esc, low, seen, can, say, card, wire, val, pickBox, withDoc, openDestination, chips, stores, current, run } = ui;
  const stale = mine => mine !== current();

  // --- What it knows ---------------------------------------------------------------

  let known = null, atlas = null, places0 = [];
  // Every screen, record type, report, button and setting this person has, in
  // one list; the sidebar's own hiding decides what counts.
  async function knows() {
    if (known) return known;
    const map = atlas || fetch('/guide-atlas.json' + V).then(r => (r.ok ? r.json() : null)).catch(() => null);
    const [places, got, conf] = await Promise.all([window.knownPlaces(), map, seen('menu-configuration') ? getJSON('/api/v1/admin/settings') : null]);
    atlas = got || { screens: [] };
    places0 = places;
    const list = places.map(p => ({ kind: p.kind, label: p.label, context: p.context, alt: [p.tag, p.raw, CALLED[p.el?.id]].filter(Boolean).join(' '), place: p, bias: p.kind === 'Screen' ? 3 : 2 }));
    for (const s of atlas.screens) if (seen(s.id)) list.push(...buttonsOf(s, menuName(s.id)));
    (Array.isArray(conf) ? conf : []).forEach(s => list.push({ kind: 'Setting', label: s.label, context: s.module, setting: s, bias: 1 }));
    const k = knowledge(list);
    if (places.length > 20) known = k; // a menu still loading is not remembered short
    return k;
  }
  // A module's own Home says whose it is: "Financial Accounting Home".
  const menuName = id => {
    const a = document.getElementById(id), name = (a.querySelector('span') || a).textContent.trim();
    const p = name === 'Home' && places0.find(x => x.el === a);
    return p && p.context && p.context !== 'Home' ? `${p.context} Home` : name;
  };
  function buttonsOf(s, name) {
    const out = [];
    const add = (labels, tab, row) => (labels || []).forEach(l => {
      if (out.some(x => x.label === l && x.row === row)) return; // the same button on several tabs
      const where = [name, tab].filter(Boolean).join(' › ');
      out.push({ kind: 'Button', label: l, context: where, alt: CALLED[`${s.id}|${l}`], where, menu: s.id, tab, row, bias: row ? 0 : 1 });
    });
    add(s.page, '', false);
    add(s.row, '', true);
    (s.tabs || []).forEach(t => { add(t.page, t.name, false); add(t.row, t.name, true); });
    return out;
  }
  // 557.4: a screen, button or record type the ERP has and this person does not: the reason,
  // or '' when the words name none. than = how well something of theirs fits.
  let others = null;
  async function notYours(text, than = 0) {
    await knows();
    let k = others;
    if (!k) {
      const list = [], rule = id => (id && MENU_PERMISSION_MAP[id]) || {};
      document.querySelectorAll('.sidebar-menu a.menu-item[id]').forEach(el => {
        if (seen(el.id) || rule(el.id).opOnly || rule(el.dataset.like).opOnly) return;
        const name = menuName(el.id), s = atlas.screens.find(x => x.id === el.id);
        list.push({ kind: 'Screen', label: name, alt: CALLED[el.id], el, bias: 1 });
        if (s) list.push(...buttonsOf(s, name).map(b => ({ ...b, el })));
      });
      (state.activeDoctypes || []).filter(d => !window.listOpen(d.name)).forEach(d => list.push({ kind: 'Record type', label: label(d.name), bias: 0 }));
      k = knowledge(list);
      if (known) others = k;
    }
    const hit = k.search(asked(text).q || text, { limit: 1, min: 0.6 })[0];
    if (!hit || hit.score <= than) return '';
    const e = hit.entry;
    if (!e.el) return why.noRight(`see ${low(e.label)} records`, role());
    if (e.el.closest('.module-hidden')) return why.switchedOff(menuName(e.el.id));
    return state.permissions.isAdmin ? '' : why.noRight(e.kind === 'Button' ? `use “${e.label}” on ${e.where}` : `open ${e.label}`, role());
  }
  // What was typed beside the words that named the thing:
  // "reset password of cashier1" -> cashier1.
  function beside(text, entry) {
    const own = knowledge([{ label: `${entry.label} ${entry.context || ''}` }]);
    return text.split(/\s+/).filter(w => words(w).length && !/^(?:of|for|the|a|an|to|in|on|at|from|with|my|and|please|named)$/i.test(w) && !own.search(w, { min: 0.3 }).length).join(' ');
  }

  // --- A new record of any type -------------------------------------------------------

  const fieldsOf = meta => meta.filter(m => m.fieldname !== 'id' && !m.auto_generated).map(m => ({ name: m.fieldname, label: m.label, type: m.fieldtype, must: m.mandatory, link: m.fieldtype === 'Link' ? m.options : '',
    options: m.fieldtype === 'Select' ? String(m.options || '').split(',').map(x => x.trim()).filter(Boolean) : [] }));
  const metaOf = async d => fieldsOf(await mustGet(`/api/v1/doc/${encodeURIComponent(d)}/meta`) || []);
  const unfilled = list => { if (list.length) showToast(`Not filled: ${list.join(', ')}.`, { variant: 'warning' }); };

  // The record meant: the one that fits, or the one plainly nearest to a slip.
  const picked = got => got.row || (got.sure ? got.rows[0] : null);

  // "new employee Asha department Sales salary 25000": { values, name words, missed }.
  async function typedFields(d, text) {
    const fields = await metaOf(d), got = readFields(text, fields, todayISO()), values = {}, missed = got.missed.map(x => x.field.label);
    for (const [k, v] of Object.entries(got.values)) {
      const f = fields.find(x => x.name === k);
      if (!f.link) { values[k] = v; continue; }
      const row = picked(await findOne(f.link, String(v)));
      if (row) values[k] = codeOf(row); else missed.push(`${f.label} “${v}”`);
    }
    return { fields, values, rest: got.rest, missed };
  }
  // The box that names a record type that has no "name": its title, else its first required words.
  const nameField = fields => fields.find(f => /_name$|^title$|^description$/.test(f.name)) || fields.find(f => f.must && f.type === 'Data' && !/location|store|warehouse/.test(f.name)); // a store box never takes a name (581.2)

  // A record made only on its own screen: its New page, filled by the boxes' labels.
  async function newOnItsScreen(d, text) {
    await window.openNewRecord(d);
    if (!text) return;
    const part = await act.until(() => [document.querySelector('.modal.open'), document.getElementById('view-root')].find(p => p && act.boxes(p).length > 1), 5000);
    if (!part) return;
    const list = act.boxes(part), got = readFields(text, list, todayISO()), missed = got.missed.map(x => x.field.label);
    for (const f of list) {
      let v = got.values[f.name];
      if (v === undefined) continue;
      if (f.link) { const row = picked(await findOne(f.link, String(v))); if (!row) { missed.push(`${f.label} “${v}”`); continue; } v = codeOf(row); }
      if (!act.setBox(f.el, v)) missed.push(f.label);
    }
    // "for Ravi Kumar": the first party or item box still empty takes it.
    const who = got.rest.replace(/^(?:for|to|from|of|with|against)\s+/i, '').trim();
    if (who) {
      const f = list.find(x => /^(?:Customer|Vendor|Employee|Item)$/.test(x.link) && !x.el.value), row = f && picked(await findOne(f.link, who));
      if (row) act.setBox(f.el, codeOf(row)); else missed.push(`“${who}”`);
    }
    unfilled(missed);
  }

  // --- Changing one field of one record -------------------------------------------------

  const isMaster = d => (state.activeDoctypes || []).find(x => x.name === d)?.document_type === 'Master';
  async function oneRecord(d, text) {
    if (!/\d/.test(text) || isMaster(d)) return await findOne(d, text);
    const rows = await findDocs(d, text);
    return rows.length === 1 ? { row: rows[0] } : rows.length ? { rows: rows.slice(0, 8) } : {};
  }
  async function change(box, job, mine) {
    let { doctype: d, target, field } = job, got = null, meta = null;
    if (d) {
      meta = await metaOf(d);
      // "customer Ravi phone": the last words that name a field are the field.
      const w = target.split(' ');
      for (let n = Math.min(4, w.length - 1); !field && n > 0; n--) if (findField(w.slice(-n).join(' '), meta)) { field = w.slice(-n).join(' '); target = w.slice(0, -n).join(' '); }
      got = await oneRecord(d, target);
      // "price of Batch C UI check item": no batch is called that, so it is a name.
      if (!got.row && !got.rows && job.whole) return change(box, { ...job, doctype: '', target: job.whole, whole: '' }, mine);
    } else {
      // As typed first, in every kind; only then the nearest names.
      for (const [x, near] of [false, true].flatMap(n => ['Item', 'Customer', 'Vendor', 'Employee', 'Location'].map(k => [k, n]))) {
        if (!window.listOpen(x)) continue;
        const hit = await findOne(x, target, { near });
        if (!hit.row && !hit.rows) continue;
        const m = await metaOf(x);
        if (field && !findField(field, m) && field !== 'name') continue;
        d = x; got = hit; meta = m;
        break;
      }
      if (!d) { if (!job.q || !await setting(box, { q: job.q, value: job.value }, mine, true)) say(box, why.notFound('record', target)); return; }
    }
    if (stale(mine)) return;
    const again = over => change(box, { ...job, doctype: d, target, field, ...over }, mine);
    if (!canUpdateDoctype(d)) return say(box, why.noRight(`change ${low(label(d))} records`, role()));
    if (got.rows) return say(box, got.near ? why.notFound(label(d), target, { near: true }) : why.several(got.rows.length, label(d), target), got.rows.map(r => ({ label: nameOf(r) === codeOf(r) ? codeOf(r) : `${nameOf(r)} · ${codeOf(r)}`, run: () => again({ target: String(codeOf(r)) }) })));
    if (!got.row) return say(box, isMaster(d) ? why.notFound(label(d), target, { add: can(d) }) : why.noDocument(label(d), target));
    const row = got.row;
    const f = findField(field, meta) || (field === 'name' && (meta.find(m => /^(?:customer|vendor|item|employee)_name$/.test(m.name)) || nameField(meta)));
    // 581.2: "make item X inactive" - no status here, but a select that says the same (Item: Lifecycle).
    const like = !f && /^(?:status|active|inactive)$/i.test(field || '') && meta.find(m => /^select$/i.test(m.type) && /lifecycle|status|stage/i.test(`${m.name} ${m.label}`) && (m.options || []).length);
    if (like) return say(box, `${label(d)} has no Active or Inactive. ${like.label} is ${row[like.name] || 'not set'}; set it to:`, like.options.filter(Boolean).map(o => ({ label: o, run: () => again({ field: like.label, value: o }) })));
    if (!f) return say(box, field ? `${label(d)} has no “${field}”. Change which one?` : 'Change which one?', meta.slice(0, 14).map(m => ({ label: m.label, run: () => again({ field: m.label }) })));
    let value = job.value, link = null;
    if (f.link) link = value ? await findOne(f.link, value) : {};
    else if (!value) value = row[f.name] ?? (/^check$/i.test(f.type) ? false : ''); // no new value said: the card shows today's
    else {
      value = fieldValue(f, /phone|mobile/.test(f.name) ? value.replace(/(\d)[\s-]+(?=\d)/g, '$1') : value, todayISO());
      if (value === undefined) return say(box, why.noFit(job.value, f.label, why.takes(f)), f.options.slice(0, 12).map(o => ({ label: o, run: () => again({ value: o }) })));
    }
    if (stale(mine)) return;
    const now = row[f.name] == null || row[f.name] === '' ? 'empty' : String(row[f.name]);
    const pick = list => `<select id="g-new" class="form-select">${list.map(([v, t, on]) => `<option value="${esc(v)}"${on ? ' selected' : ''}>${esc(t)}</option>`).join('')}</select>`;
    const control = f.options.length ? pick(f.options.map(o => [o, o, o === value])) : typeof value === 'boolean' ? pick([['true', 'Yes', value], ['', 'No', !value]])
      : `<input id="g-new" class="form-input" autocomplete="off" type="${/^date$/i.test(f.type) ? 'date' : typeof value === 'number' ? 'number' : 'text'}" step="any" value="${esc(f.link ? '' : value)}">`;
    const form = card(box, `Change ${low(label(d))} ${nameOf(row)}`, `<p class="guide-note">${esc(codeOf(row))} · ${esc(f.label)} is now ${esc(now)}</p>
      <div class="guide-head">${f.link ? pickBox('g-new', f.label, f.link, link, job.value) : `<div class="form-group guide-field"><label class="form-label" for="g-new">${esc(f.label)}</label>${control}</div>`}</div>`);
    wire(form, async save => {
      const v = val(form, 'g-new');
      if (!v && typeof value !== 'boolean') return `Type the new ${low(f.label)}.`;
      const done = await act.actOn({ doctype: d, menu: '', names: [codeOf(row), row.id, nameOf(row)], verb: 'Edit' });
      if (!done.ok) { notOffered('Edit', `${label(d)} ${nameOf(row)}`, row.status, done); return ''; }
      const modal = await act.until(() => document.querySelector('#dynamic-modal.open [name]') && document.getElementById('dynamic-modal'), 6000);
      const el = modal && modal.querySelector(`[name="${CSS.escape(f.name)}"]`);
      if (!el || el.disabled || el.readOnly || !act.setBox(el, v)) { act.strip(`${f.label} cannot be typed here: the ERP fills it, or your role may not change it.`); return ''; }
      el.scrollIntoView({ block: 'center' });
      if (save) modal.querySelector('.modal-footer button[type=submit], button[type=submit]')?.click();
      return '';
    });
  }

  // --- Any action on any record ---------------------------------------------------------

  function notOffered(verb, name, status, done) {
    const list = (done.has || []).slice(0, 5);
    act.strip(why.notOffered(verb, name, { status, off: done.off, why: done.why, others: list.length > 0 }), list.map(b => ({ label: b.label, run: () => b.el.click() })));
  }
  const openButton = (form, text, go) => {
    const b = document.createElement('button');
    b.type = 'button'; b.className = 'btn btn-outline'; b.id = 'guide-open'; b.textContent = text;
    b.addEventListener('click', go);
    form.querySelector('.ask-actions').append(b);
  };
  async function action(box, job, mine) {
    let { doctype: d, ref } = job;
    if (!d && ref) {
      const hit = await mustGet(`/api/v1/doc-find?id=${encodeURIComponent(ref)}`);
      if (!hit) return say(box, why.noDocument('', ref));
      d = hit.doctype; ref = hit.id;
    }
    const ask = r => {
      const amount = Number(r.total_amount || r.grand_total || 0), title = isMaster(d) ? nameOf(r) : docName(r);
      const facts = [title === codeOf(r) ? '' : codeOf(r), r.vendor_name || r.customer_name || r.party_name || '', r.status, amount ? `₹${amount.toLocaleString('en-IN')}` : ''].filter((x, i, a) => x && x !== title && a.indexOf(x) === i);
      const form = card(box, `${job.verb.replace(/^./, c => c.toUpperCase())} ${low(label(d))} ${title}`, facts.length ? `<p class="guide-note">${esc(facts.join(' · '))}</p>` : '', { check: false });
      openButton(form, 'Open it', () => openDestination({ t: 'doc', doctype: d, doc: r.id }));
      wire(form, async () => {
        const done = await act.actOn({ doctype: d, menu: await window.menuOf(d), names: [docName(r), r.id, codeOf(r)], verb: job.verb });
        if (!done.ok && !done.opened) act.strip(`${label(d)} ${title} is not in the list you can see. It may belong to another store.`);
        else if (done.inside === 'ready') act.strip('Choose a reason, then Short-close.');
        else if (done.inside) act.strip(`${label(d)} ${title} cannot be short-closed now. The Balance says why.`);
        else if (!done.ok) notOffered(job.verb, `${label(d)} ${title}`, r.status, done);
        return '';
      });
    };
    if (ref) { await withDoc(box, d, ref, job.verb, r => { if (!stale(mine)) ask(r); }); return; }
    const got = await findOne(d, job.name);
    if (stale(mine)) return;
    if (got.row) return ask(got.row);
    say(box, got.rows && !got.near ? why.several(got.rows.length, label(d), job.name) : why.notFound(label(d), job.name, { near: got.near, add: can(d) }), (got.rows || []).map(r => ({ label: `${nameOf(r)} · ${codeOf(r)}`, run: () => ask(r) })));
  }

  async function bulk(box, job) {
    const d = job.doctype;
    if (!window.listOpen(d) || !canCreateDoctype(d) || !await window.navigateToDeepLink({ kind: 'setup', doctype: d, search: '' })) return say(box, why.noRight(`import ${low(label(d))} records`, role()));
    const b = await act.until(() => act.buttonsIn(document.getElementById('view-root')).find(x => x.label === 'Bulk Import' && !x.off), 5000);
    if (b) b.el.click(); else act.strip(why.noRight(`import ${low(label(d))} records`, role()));
  }

  // --- Any button on any screen ------------------------------------------------------------

  async function press(box, entry, text) {
    const go = async name => {
      if (!entry.row) {
        const r = await act.pressOn(entry);
        if (r !== 'done') act.strip(r === 'off' ? `“${entry.label}” is switched off on this screen now. It may need something filled or picked first.` : `This screen has no “${entry.label}” for you. ${why.noRight(`use it`, role())}`);
        return;
      }
      if (!await act.openScreen(entry.menu, entry.tab)) return;
      const row = await act.findRow([name]), list = row ? act.buttonsIn(row) : [], b = act.pickButton(list, entry.label);
      if (b && !b.off) b.el.click();
      else if (row) notOffered(entry.label, name, '', { has: list.filter(x => !x.off), off: b && b.label, why: b && b.el.title });
      else act.strip(why.notFound('record', name));
    };
    // Opening a blank page or a view saves nothing: no card in between.
    if (!entry.row && /^\W*(?:new|open|view|show|add)\b/i.test(entry.label)) { box.innerHTML = ''; return await go(''); }
    const form = card(box, entry.label, `<p class="guide-note">${esc(entry.where)}</p>${entry.row ? `<div class="guide-head"><div class="form-group guide-field"><label class="form-label" for="g-which">Which one</label>
      <input id="g-which" class="form-input" autocomplete="off" value="${esc(beside(text, entry))}"></div></div>` : ''}`, { check: false });
    openButton(form, 'Open screen', () => act.openScreen(entry.menu, entry.tab));
    wire(form, async () => {
      const name = entry.row ? val(form, 'g-which') : '';
      if (entry.row && !name) return 'Type which one.';
      await go(name);
      return '';
    });
  }

  // --- Settings --------------------------------------------------------------------------

  async function setting(box, job, mine, quiet = false) {
    if (!seen('menu-configuration')) { if (!quiet) say(box, why.noRight('change settings', role())); return false; }
    const hits = (await knows()).search(job.q, { limit: 6, min: 0.45, kinds: ['Setting'] });
    if (stale(mine)) return true;
    if (!hits.length) { if (!quiet) await nearest(box, job.q, `No setting is called “${job.q}”.`); return false; }
    if (hits.length > 1 && hits[0].score < 0.97 && hits[0].score - hits[1].score < 0.06) say(box, 'Which setting?', hits.map(h => ({ label: h.entry.label, run: () => settingCard(box, h.entry.setting, job.value) })));
    else settingCard(box, hits[0].entry.setting, job.value);
    return true;
  }
  function settingCard(box, s, said) {
    const t = String(said ?? '').trim(), n = t.match(/-?\d[\d,]*(?:\.\d+)?/), list = s.options || [];
    const opt = list.find(o => [o.value, o.label].some(x => low(x) === low(t))) || list.find(o => t && low(o.label).startsWith(low(t))) || (t === 'false' && list.find(o => /^(?:off|none|no)$/i.test(o.value)));
    const v = s.type === 'bool' ? String(/^(?:true|yes|on)$/i.test(t)) : s.type === 'select' ? (opt ? opt.value : s.value) : /^(?:int|float)$/.test(s.type) ? (n ? n[0].replace(/,/g, '') : s.value) : t;
    const show = x => (s.type === 'bool' ? (String(x) === 'true' ? 'On' : 'Off') : s.type === 'select' ? list.find(o => o.value === String(x))?.label || x : x === '' ? 'blank' : `${x}${s.unit ? ` ${s.unit}` : ''}`);
    const pick = rows => `<select id="g-set" class="form-select">${rows.map(([k, l]) => `<option value="${esc(k)}"${k === String(v) ? ' selected' : ''}>${esc(l)}</option>`).join('')}</select>`;
    const control = s.type === 'bool' ? pick([['true', 'On'], ['false', 'Off']]) : s.type === 'select' ? pick(list.map(o => [o.value, o.label]))
      : `<input id="g-set" class="form-input" autocomplete="off" type="${/^(?:int|float)$/.test(s.type) ? 'number' : 'text'}" step="any" value="${esc(v)}">`;
    const form = card(box, s.label, `<p class="guide-note">${esc(s.module)} · now ${esc(show(s.value))}</p>
      <div class="guide-head"><div class="form-group guide-field"><label class="form-label" for="g-set">New value${s.unit ? ` (${esc(s.unit)})` : ''}</label>${control}</div></div>`, { doIt: 'Save', check: false });
    wire(form, async () => {
      const x = val(form, 'g-set'), was = String(s.value);
      if (x === was) return 'That is its value already.';
      const res = await apiFetch('/api/v1/admin/settings', { method: 'PUT', body: JSON.stringify({ [s.key]: x }) });
      if (!res) return why.failed(0);
      if (!res.ok) return why.failed(res.status, await getErrorMessage(res, ''));
      s.value = x;
      say(box, `${s.label} is now ${show(x)}. It was ${show(was)}.`, [{ label: 'Put it back', run: () => settingCard(box, s, was) }]);
      return '';
    });
  }

  // --- Reports, and anything by its words ------------------------------------------------------

  // "stock ledger last month for HSR" -> the words, the dates and the store.
  function asked(text) {
    const period = readPeriod(text, todayISO());
    let q = period ? period.rest : text, store = null;
    const m = q.match(/^(.*?)\s+(?:for|at|in|of)\s+(.+)$/i);
    if (m && (store = findStore(m[2], stores()))) q = m[1];
    return { q: q.trim(), period, store };
  }
  async function open(box, e, text, a = asked(text), out = '') {
    if (e.kind === 'Button') return await press(box, e, text);
    if (e.kind === 'Setting') return settingCard(box, e.setting, e.setting.value);
    const p = e.place, route = p.dest?.route || p.go || '';
    const rep = /^reports:/.test(route) && (await window.loadReportCatalog() || []).find(r => `reports:${r.id}` === route);
    if (!rep) { if (p.el) p.el.click(); else if (!await openDestination(p.dest)) say(box, why.noRight(`open ${e.label}`, role())); return; }
    const params = {}, set = (keys, v) => { const f = (rep.params || []).find(x => keys.includes(x.key)); if (f && v) params[f.key] = v; };
    if (a.period) { set(['from', 'start'], a.period.from); set(['to', 'end'], a.period.to); set(['as_of', 'date'], a.period.to); set(['month'], a.period.to.slice(0, 7)); }
    if (a.store) set(['location', 'store', 'location_code', 'warehouse'], a.store.code);
    (await loadViewModule('/view-reports.js?v=1')).execDashboardOpenReport(rep.id, params);
    if (!out) return;
    const b = await act.until(() => currentView !== 'guide' && act.pickButton(act.buttonsIn(document.getElementById('view-root')).filter(x => !x.off), out), 10000);
    if (b) b.el.click(); else act.strip(`This report has no “${out}” for you. ${why.noRight(`${out} it`, role())}`);
  }
  const link = (box, h, text) => ({ label: h.entry.kind === 'Button' ? `${h.entry.label} · ${h.entry.where}` : h.entry.kind === 'Screen' ? h.entry.label : `${h.entry.label} · ${h.entry.kind}`, run: () => open(box, h.entry, text) });

  // Never a dead end: the nearest things it can do, as buttons.
  async function nearest(box, text, lead = '') {
    const places = await knows(), odd = lead ? [] : strange(text);
    const hits = places.search(asked(text).q || text, { limit: 8, min: odd.length ? 0.5 : 0.3 });
    const no = lead ? '' : await notYours(text, hits[0]?.score);
    if (no) return say(box, no, hits.filter(h => h.score >= 0.6).slice(0, 4).map(h => link(box, h, text)));
    const said = lead ? `${lead}${hits.length ? ' Nearest to it:' : ''}` : why.notRead(text, odd, { near: hits.length > 0 });
    const web = isAction(text) || lead ? [] : [webSearch(text)]; // a question may be one for the web
    say(box, said, hits.map(h => link(box, h, text)).concat(web));
    if (!hits.length) box.append(chips());
  }
  async function report(box, job, mine) {
    const a = asked(job.q);
    const hits = (await knows()).search(a.q, { limit: 8, min: 0.5 }).filter(h => h.entry.kind === 'Report' || h.entry.kind === 'Screen');
    if (stale(mine)) return;
    if (!hits.length) return await nearest(box, job.q);
    if (hits.length === 1 || hits[0].score >= 0.95 || hits[0].score - hits[1].score > 0.1) return await open(box, hits[0].entry, job.q, a, job.out);
    say(box, 'Which report?', hits.map(h => ({ label: h.entry.label, run: () => open(box, h.entry, job.q, a, job.out) })));
  }
  // "open payroll"; "customers in Mumbai" opens that list, searched. False: nothing by that name.
  async function screen(box, job, mine) {
    const k = await knows(), find = x => k.search(x.q, { limit: 8, min: 0.5 }).filter(h => h.entry.kind !== 'Setting');
    let a = asked(job.q), hits = find(a);
    // Only a report takes a store; elsewhere its name is what to look for.
    if (a.store && hits[0]?.entry.kind !== 'Report') hits = find(a = { q: a.period ? a.period.rest : job.q });
    // Dates were typed: of two things by one name, the report is meant.
    const top = (a.period && hits.find(h => h.entry.kind === 'Report' && hits[0].score - h.score < 0.05)) || hits[0];
    if (stale(mine)) return true;
    if (top && top.score >= 0.8 && !(job.asked && isAction(job.q))) { await open(box, top.entry, job.q, a); return true; }
    // Something to do that this person has no button for never opens a list instead.
    for (const h of job.asked && isAction(job.q) ? [] : k.search(a.q, { limit: 6, min: 0.2, kinds: ['Record type', 'Screen'] })) {
      const p = h.entry.place, d = p.dest?.doctype || p.el?.dataset.doctype || p.code?.doctype || '', rest = beside(a.q, { label: h.entry.label });
      if (!d || !rest || !window.listOpen(d) || knowledge([{ label: h.entry.label }]).search(words(a.q).filter(w => !words(rest).includes(w)).join(' '), { min: 0.9 }).length === 0) continue;
      if (await navigateToDeepLink({ kind: 'setup', doctype: d, search: rest })) return true;
    }
    if (!top || (job.asked && isAction(job.q))) return false;
    if (top.score >= 0.6 && (!hits[1] || top.score - hits[1].score > 0.08)) await open(box, top.entry, job.q, a);
    else say(box, 'Which one?', hits.map(h => link(box, h, job.q)));
    return true;
  }
  // "run payroll", "close the session": a button somewhere, not a question. False: no such button.
  async function command(box, q, mine) {
    if (!isAction(q)) return false;
    // Something to do is a button or a screen, not a list or a report, unless a report is named.
    const hits = (await knows()).search(asked(q).q || q, { limit: 12, min: 0.6 }).filter(h => /^(?:Button|Screen)$/.test(h.entry.kind) || (h.entry.kind === 'Report' && /\b(?:report|register|statement|summary)\b/i.test(q))).slice(0, 6), top = hits[0];
    if (!top || top.score < 0.7) return false;
    if (stale(mine)) return true;
    const near = hits.filter(h => top.score - h.score < 0.04);
    if (near.length === 1 || top.score > 0.97) await open(box, top.entry, q);
    else say(box, 'Which one?', near.map(h => link(box, h, q)));
    return true;
  }
  // Beside an answer: the screens and reports the words name.
  async function also(box, q) {
    const hits = (await knows()).search(asked(q).q || q, { limit: 3, min: 0.82 }).filter(h => h.entry.kind !== 'Button');
    if (!hits.length || !box.isConnected) return;
    const el = document.createElement('div');
    el.className = 'ask-chips';
    hits.forEach(h => { const b = document.createElement('button'); b.type = 'button'; b.className = 'ask-chip'; b.textContent = `Open ${h.entry.label}`; b.addEventListener('click', () => open(box, h.entry, q)); el.append(b); });
    box.append(el);
  }
  async function about(box, job, mine) {
    const hit = (await knows()).search(job.q, { limit: 1, min: 0.72, kinds: ['Screen'] })[0];
    if (stale(mine)) return;
    if (!hit || beside(job.q, { label: hit.entry.label })) return await nearest(box, job.q, await notYours(job.q) || `You have no screen called “${job.q}”.`);
    const name = hit.entry.label, id = hit.entry.place.el?.id, s = atlas.screens.find(x => x.id === id), all = s ? buttonsOf(s, name) : [];
    say(box, all.length ? `On ${name} you can:` : `${name} only shows its list.`, [{ label: `Open ${name}`, run: () => open(box, hit.entry, '') }, ...all.slice(0, 24).map(e => ({ label: e.label, run: () => press(box, e, '') }))]);
  }

  // --- Records by their own name, balances, one detail (581.2) ---------------------------

  const PARTIES = ['Item', 'Customer', 'Vendor', 'Employee', 'Location'];
  const ASKED = /\b(?:sales?|sold|stock|profit|margin|gst|tax|today|yesterday|week|month|year|top|best|worst|how|what|which|who|why|when|where|much|many|total|value|worth|reorder|returns?|report|register|summary)\b/i;
  // "find Ravi Kumar", "I00008", "98450 12345": the record, opened; several, offered.
  // exact: only a record whose own name, code, phone or barcode is the text.
  async function record(box, q, mine, exact = false) {
    const t = q.replace(/^(?:find|search(?: for)?|open|show(?: me)?|where is|look up|lookup|check)\s+/i, '').trim();
    if (t.length < 3 || t.split(/\s+/).length > 6 || ASKED.test(t)) return false;
    const kinds = PARTIES.filter(d => window.listOpen(d));
    const sets = await Promise.all(kinds.map(async d => ({ d, got: await findOne(d, t, { near: false }).catch(() => ({})) })));
    if (stale(mine)) return true;
    const same = r => [codeOf(r), nameOf(r), r.barcode, r.phone, r.mobile, r.id].some(v => v && low(v).replace(/\s+/g, '') === low(t).replace(/\s+/g, ''));
    const all = sets.flatMap(x => (x.got.row ? [x.got.row] : x.got.rows || []).map(r => ({ d: x.d, r })));
    const hits = all.filter(x => same(x.r)), list = exact ? hits : hits.length ? hits : all;
    const open = x => openDestination({ t: 'doc', doctype: x.d, doc: x.r.id });
    if (list.length === 1) { await open(list[0]); return true; }
    if (!list.length) return false;
    say(box, why.several(list.length, 'record', t).replace(' record records', ' records'), list.slice(0, 8).map(x => ({ label: `${nameOf(x.r)} · ${label(x.d)} ${codeOf(x.r)}`, run: () => open(x) })));
    return true;
  }

  // One customer or supplier by what was typed: { d, row } or a reply already said.
  async function partyOf(box, job, mine) {
    const sides = job.side === 'vendor' ? ['Vendor'] : job.side === 'customer' ? ['Customer'] : ['Vendor', 'Customer'];
    const found = [];
    for (const d of sides.filter(x => window.listOpen(x))) {
      const got = await findOne(d, job.name);
      const row = got.row || (got.sure ? got.rows[0] : null);
      found.push(...(row ? [{ d, row }] : (got.rows || []).map(r => ({ d, row: r, maybe: true }))));
    }
    if (stale(mine)) return null;
    const sure = found.filter(x => !x.maybe);
    if (sure.length === 1) return sure[0];
    if (found.length) { say(box, why.several(found.length, sides.length > 1 ? 'party' : label(sides[0]), job.name), found.slice(0, 8).map(x => ({ label: `${nameOf(x.row)} · ${label(x.d)} ${codeOf(x.row)}`, run: () => party(box, { ...job, side: x.d === 'Vendor' ? 'vendor' : 'customer', name: String(codeOf(x.row)) }, mine) }))); return null; }
    say(box, why.notFound(sides.length > 1 ? 'customer or supplier' : label(sides[0]), job.name));
    return null;
  }
  const rupees = n => `₹${(Number(n) || 0).toLocaleString('en-IN', { maximumFractionDigits: 2 })}`;
  // "how much do I owe Acme", "balance of Ravi", "pay Acme 5000": what is open between us, from the books.
  async function party(box, job, mine) {
    const p = await partyOf(box, job, mine);
    if (!p) return;
    const name = nameOf(p.row), codes = [p.row.id, codeOf(p.row)].filter(Boolean).map(String);
    const list = (d, n) => ({ label: n, run: () => window.navigateToDeepLink({ kind: 'setup', doctype: d, search: name }) });
    if (p.d === 'Vendor') {
      let rows = [], off = 0, total = 0;
      do { // AP Aging: every receipt still owed for, a page at a time
        const res = await apiFetch(`/api/v1/reports/run/cat-ap-aging?page_size=1000&page_offset=${off}`);
        if (!res || !res.ok) return say(box, why.failed(res ? res.status : 0, res ? await getErrorMessage(res, '') : '', { what: 'see what you owe suppliers', role: role() }));
        const d = await res.json();
        rows = rows.concat(d.rows || []); total = d.paging?.total || rows.length; off += 1000;
      } while (rows.length < total && off < 20000);
      if (stale(mine)) return;
      const mine0 = rows.filter(r => codes.includes(String(r.vendor_code))); // rows are keyed in snake_case
      if (mine0.some(r => r.outstanding_amount != null && isNaN(Number(r.outstanding_amount)))) return say(box, why.noRight('see amounts owed', role()));
      const owe = mine0.reduce((s, r) => s + (Number(r.outstanding_amount) || 0), 0);
      // Net of over-cleared receipts: an over-payment is said, never shown as "nothing".
      const open = mine0.filter(r => Number(r.outstanding_amount) > 0).length;
      const said = owe > 0.005 ? `You owe ${name} ${rupees(owe)} on ${open} receipt${open === 1 ? '' : 's'}.` : owe < -0.005 ? `You have paid ${name} ${rupees(-owe)} more than their receipts.` : `You owe ${name} nothing now.`;
      return say(box, job.pay && owe > 0 ? `${said} To pay, open the bill and press Pay.` : said, [list('VendorInvoice', 'Their bills'), { label: 'AP Aging', run: async () => (await loadViewModule('/view-reports.js?v=1')).execDashboardOpenReport('cat-ap-aging', {}) }]);
    }
    const d = await mustGet(`/api/v1/finance/receipts/open-items?customer=${encodeURIComponent(p.row.id || codeOf(p.row))}`);
    if (stale(mine)) return;
    const inv = d?.invoices || [], adv = (d?.advances || []).reduce((s, a) => s + (Number(a.balance) || 0), 0), due = inv.reduce((s, i) => s + (Number(i.outstanding) || 0), 0);
    const said = due > 0 ? `${name} owes you ${rupees(due)} on ${inv.length} invoice${inv.length === 1 ? '' : 's'}.` : `${name} owes you nothing now.`;
    say(box, `${said}${adv > 0 ? ` ${rupees(adv)} paid in advance is unused.` : ''}${job.pay && due > 0 ? ' To take it, open the invoice and press Receipt.' : ''}`, [list('SalesInvoice', 'Their invoices')]);
  }

  // "price of SKU-1", "phone number of Ravi": that detail, with a way to change it.
  async function tell(box, job, mine) {
    const kinds = PARTIES.filter(d => d !== 'Location' && window.listOpen(d));
    let hit = null, rows = [];
    for (const d of kinds) {
      const got = await findOne(d, job.target, { near: false });
      if (got.row) { hit = { d, row: got.row }; break; }
      rows.push(...(got.rows || []).map(r => ({ d, row: r })));
    }
    if (stale(mine)) return true;
    if (!hit && rows.length) { say(box, why.several(rows.length, 'record', job.target).replace(' record records', ' records'), rows.slice(0, 8).map(x => ({ label: `${nameOf(x.row)} · ${label(x.d)} ${codeOf(x.row)}`, run: () => tell(box, { ...job, target: String(codeOf(x.row)) }, mine) }))); return true; }
    if (!hit) return false;
    const meta = await metaOf(hit.d), row = hit.row;
    const priced = /price|mrp|rate/.test(job.field) && hit.d === 'Item' ? meta.filter(f => /^(?:mrp|sale_price|selling_price)$/.test(f.name)) : [];
    const fields = priced.length ? priced : [findField(job.field, meta) || findField(job.field.replace(/\s*(?:number|no|id|code)$/, ''), meta)].filter(Boolean);
    if (!fields.length) return say(box, `${label(hit.d)} has no “${job.field}”.`), true;
    const shown = f => (row[f.name] == null || row[f.name] === '' ? 'not set' : /price|mrp|cost|limit/.test(f.name) ? rupees(Number(row[f.name])) : String(row[f.name]));
    say(box, `${nameOf(row)}: ${fields.map(f => `${f.label} ${shown(f)}`).join(' · ')}`, [
      ...(canUpdateDoctype(hit.d) ? [{ label: 'Change it', run: () => change(box, { job: 'change', doctype: hit.d, target: String(codeOf(row)), field: fields[0].label, value: '' }, current()) }] : []),
      { label: 'Open it', run: () => openDestination({ t: 'doc', doctype: hit.d, doc: row.id }) }]);
    return true;
  }

  // --- Several jobs in turn ------------------------------------------------------------------

  let queue = [], saved = '';
  // "it" is the record saved last; a job with no number of its own means it too.
  function withIt(text) {
    if (!saved) return text;
    if (/\b(?:it|this|that|them|these)\b/i.test(text)) return text.replace(/\b(?:it|this|that|them|these)\b/i, saved);
    return /^(?:(?:re)?print(?:\s+stickers?)?|approve|submit|receive|email|cancel)$/i.test(text.trim()) ? `${text}${/sticker/i.test(text) ? ' for' : ''} ${saved}` : text;
  }
  function offerNext(lead = 'Next') {
    act.strip(`${lead}: ${queue[0]}`, [{ label: 'Do it', primary: true, run: () => { const [t, ...more] = queue; queue = []; run(withIt(t), more); } }], { onClose: () => { queue = []; } });
  }
  function steps(more) {
    queue = more;
    if (queue.length) offerNext(); else act.stripOff();
  }
  window.addEventListener('erp:write', e => {
    const { url, method, response } = e.detail || {};
    if (!response || !response.ok || !/^(?:POST|PUT)$/i.test(method || '') || !/^\/api\/v1\//.test(url || '') || /UserShortcut|preview|Preset|Layout|ReportColumn|\/admin\//.test(url)) return;
    response.clone().json().then(b => {
      const id = b && typeof b === 'object' ? b.id || b.document_id || b.number || '' : '';
      if (!id) return;
      saved = String(id);
      if (queue.length) offerNext(`Saved ${saved}. Next`);
    }).catch(() => {});
  });

  return { saved: () => saved, knows, metaOf, change, import: bulk, action, setting, report, screen, command, also, about, nearest, steps, typedFields, nameField, newOnItsScreen, unfilled, record, party, tell,
    // What was typed for the name, phone, GSTIN... once the labelled fields are out.
    plain: (d, rest) => readJob(`new ${d === 'Item' ? 'item' : 'customer'} ${rest}`).fields || {} };
}
