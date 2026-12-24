// Guide's typing help in the ERP itself (items 557.1-557.3): fills
// guide-type.js with this person's stores, record types, screens, buttons,
// settings and records, and wires the box on the Guide page: a list at the
// caret (caret-list.js), slips put right after a space, and one line under the
// box with what is understood. The search box on every screen asks the same
// reader through offersFor(). Reads only; no AI, no tokens.

const V = new URL(import.meta.url).search;
const [type, { caretList }, { nearNames }] = await Promise.all([import('./guide-type.js' + V), import('./caret-list.js' + V), import('./guide-spell.js' + V)]);

const low = s => String(s || '').trim().toLowerCase();
const PARTY = r => r.vendor_name || r.customer_name || r.party_name || '';
const COMMON_FIRST = ['PurchaseOrder', 'GRN', 'TransferOrder', 'Customer', 'Vendor', 'Item', 'SalesInvoice', 'POSInvoice', 'SalesOrder', 'VendorInvoice', 'Employee', 'Location'];

/** ui = what view-guide.js lends: getJSON, label, codeOf, nameOf, docName, stores, knows, metaOf, can. */
export function typingHelp(ui) {
  const { getJSON, label, codeOf, nameOf, docName, can } = ui;

  // --- What it reads with ------------------------------------------------------------

  let places = null, loadingPlaces = null, again = () => {};
  const metas = new Map(); // record type -> its fields; a promise while they load
  const typeCache = { from: null, list: [] };

  // Every screen, button, report and setting, once; the list is drawn again when it lands.
  function loadPlaces() {
    if (!places && !loadingPlaces) {
      loadingPlaces = ui.knows().then(k => {
        places = k;
        if (k.size <= 20) setTimeout(() => { places = null; }, 5000); // the menu was still loading
        again();
      }).catch(() => {}).finally(() => { loadingPlaces = null; });
    }
  }
  function fields(d) {
    const got = metas.get(d);
    if (Array.isArray(got)) return got;
    if (!got && window.canReadDoctype(d)) metas.set(d, ui.metaOf(d).then(list => { metas.set(d, list); again(); return list; }).catch(() => { metas.delete(d); return []; }));
    return [];
  }
  function types() {
    if (typeCache.from !== state.activeDoctypes || typeCache.labels !== state.labels || typeCache.mine !== state.permissions) {
      const all = (state.activeDoctypes || []).filter(d => window.listOpen(d.name)).map(d => ({ name: d.name, label: label(d.name), master: d.document_type === 'Master' }));
      const at = t => { const i = COMMON_FIRST.indexOf(t.name); return i < 0 ? 99 : i; };
      Object.assign(typeCache, { from: state.activeDoctypes, labels: state.labels, mine: state.permissions, list: all.sort((a, b) => at(a) - at(b)) });
    }
    return typeCache.list;
  }
  // Signed out: the next person on this machine finds none of it (648.5).
  const forget = () => { told.clear(); metas.clear(); places = null; typeCache.from = null; };
  const known = () => ({ stores: ui.stores() || [], types: types(), today: todayISO(), fields, words: places ? places.vocabulary : [], fieldWords: [] });

  // --- The business's own records --------------------------------------------------------

  const told = new Map(); // "Vendor|acm" -> rows, for this visit
  const turns = new Map(); // per kind of look-up: two kinds asked together do not cancel each other
  // True once typing pauses here; false when it went on.
  async function paused(key, ms) {
    const mine = (turns.get(key) || 0) + 1;
    turns.set(key, mine);
    await new Promise(r => setTimeout(r, ms));
    return mine === turns.get(key);
  }
  // Asked once typing pauses; a longer word narrows the rows already here.
  // null: no answer, or typed on before it came.
  async function ask(key, d, q, url, fits) {
    if (told.has(key + q)) return told.get(key + q);
    for (let n = q.length - 1; n >= 2; n--) {
      const wider = told.get(key + q.slice(0, n));
      if (wider && wider.whole) return wider.filter(r => fits(r, low(q)));
    }
    if (!await paused(key, 220)) return null; // the newer ask answers
    const rows = await getJSON(url);
    if (!rows) return null; // no answer is not "nothing by that name"
    rows.whole = rows.length < 8;
    if (told.size > 200) told.clear();
    told.set(key + q, rows);
    return rows;
  }
  const alive = r => !/^(inactive|disabled|closed)$/i.test(r.status || '');
  const holds = (r, q) => low([codeOf(r), nameOf(r), r.barcode, r.phone].join(' ')).includes(q);
  async function names(d, q) {
    if (!window.canReadDoctype(d)) return [];
    const url = t => `/api/v1/doc/${encodeURIComponent(d)}?${t ? `q=${encodeURIComponent(t)}&` : ''}limit=8`;
    const got = await ask(`${d}|`, d, q, url(q), holds);
    let rows = (got || []).filter(alive), near = false;
    if (got && !rows.length && q.length >= 4) {
      if (!await paused(`${d}|`, 350)) return []; // two more searches: only for a name typed to its end
      rows = (await nearest(d, q)).map(x => x.row);
      near = true;
    }
    const out = rows.map(r => ({ code: String(codeOf(r)), name: String(nameOf(r)), near, hint: near ? 'nearest' : d === 'Item' ? (Number(r.mrp) > 0 ? `₹${Number(r.mrp).toLocaleString('en-IN')}` : '') : r.phone || r.city || '' }));
    // Two of one name: the code tells them apart.
    return out.map(r => (out.some(o => o !== r && low(o.name) === low(r.name)) ? { ...r, hint: r.code } : r));
  }
  /**
   * Records nearest to a mistyped name, best first: [{ row, score }]. One slip
   * leaves at least one half of a word whole, so each half is searched for.
   */
  async function nearest(d, text) {
    const word = low(text).split(/[^a-z0-9]+/).filter(w => !/\d/.test(w)).sort((a, b) => b.length - a.length)[0] || '';
    if (word.length < 4) return [];
    const cut = Math.ceil(word.length / 2), halves = [word.slice(0, cut), word.slice(cut)].filter(h => h.length > 1);
    const sets = await Promise.all(halves.map(h => getJSON(`/api/v1/doc/${encodeURIComponent(d)}?q=${encodeURIComponent(h)}&limit=50`)));
    const rows = new Map();
    sets.flat().filter(r => r && alive(r)).forEach(r => rows.set(String(r.id || codeOf(r)), r));
    return nearNames(text, [...rows.values()].map(r => ({ name: nameOf(r), code: String(codeOf(r)), row: r }))).map(x => ({ row: x.row.row, score: x.score })).slice(0, 6);
  }
  async function docs(d, q, slot) {
    if (!window.canReadDoctype(d)) return [];
    const rows = await ask(`doc:${d}|`, d, q, `/api/v1/doc/${encodeURIComponent(d)}?${q ? `q=${encodeURIComponent(q)}&` : ''}limit=8&sort=recent`, (r, t) => low(`${r.id} ${docName(r)}`).includes(t)) || [];
    const tail = id => Number((String(id).match(/(\d+)\D*$/) || [])[1]);
    return rows.filter(r => slot.kind !== 'receive' || /approved|partial/i.test(r.status || ''))
      .sort((a, b) => (tail(b.id) === Number(q)) - (tail(a.id) === Number(q)))
      .map(r => ({ no: String(docName(r)), hint: [r.status, PARTY(r)].filter(Boolean).join(' · ') }));
  }
  async function values(d, name, q) {
    const list = Array.isArray(metas.get(d)) ? metas.get(d) : await (fields(d), metas.get(d)) || [];
    const f = type.fieldCalled(name, list);
    if (!f) return [];
    if ((f.options || []).length) return f.options.map(o => ({ label: o, hint: f.label }));
    if (f.link) return (await names(f.link, q)).map((r, i, all) => ({ label: r.name, insert: type.nameFor(r, all), hint: r.hint, near: r.near }));
    if (/^check|bool/i.test(f.type || '')) return [{ label: 'yes' }, { label: 'no' }];
    return /^date/i.test(f.type || '') ? [{ label: 'today' }, { label: 'tomorrow' }] : [];
  }

  // --- Screens, buttons, reports, settings, help ---------------------------------------------

  function placesFor(q, kinds) {
    if (!places) { loadPlaces(); return []; }
    return places.search(q, { limit: 8, min: 0.3, kinds }).map(({ entry: e }, i) => ({ i, label: e.label, insert: `${e.label} `, hint: e.kind === 'Button' ? e.where : e.kind === 'Setting' ? e.context : (e.kind === 'Screen' && e.context) || e.kind.toLowerCase(), r: Math.max(0, Math.min(2, type.rank(e.label, q) < 0 ? 2 : type.rank(e.label, q))) }));
  }
  function settingValues(q) {
    const s = places && places.search(q, { limit: 1, min: 0.6, kinds: ['Setting'] })[0]?.entry.setting;
    if (!s) return [];
    return (s.type === 'bool' ? ['on', 'off'] : (s.options || []).map(o => o.label)).map(v => ({ label: v, insert: v, hint: s.label }));
  }
  let help = null;
  function helps(q) {
    if (!help) {
      help = loadViewModule('/view-help.js?v=1').then(async m => { const index = await m.loadHelpSearchIndex(); help = index ? { m, index } : null; if (index) again(); }).catch(() => { help = null; });
    }
    if (!help || !help.index) return [];
    return (q ? help.m.searchHelp(help.index, q).slice(0, 6) : []).map(h => ({ title: h.title }));
  }
  // Ask's own fill-in questions for what is typed (470.1), from its reports.
  async function questions(q) {
    if (!ui.seen('menu-reports') || q.length < 3) return [];
    const got = await ask('ask|', '', q, `/api/v1/reports/ask?hints=1&q=${encodeURIComponent(q)}`, () => true);
    return ((got && got.hints) || []).slice(0, 4).map(h => (h.parts || []).map(p => (p.slot ? (p.options || []).find(o => o.value === p.value)?.value || p.value : p.text)).filter(Boolean).join(' ')).filter(Boolean).map(t => ({ label: t, insert: t, hint: 'answer' }));
  }

  const starts = () => type.STARTS.filter(([, , d]) => !d || can(d));
  function typeWords(kind) {
    return types().filter(t => (kind === 'new' || kind === 'import' ? can(t.name) : kind === 'master' ? t.master : kind === 'doc' ? !t.master : kind === 'receive' ? t.name === 'PurchaseOrder' : true))
      .map(t => ({ word: low(t.label), master: t.master }));
  }
  const src = { starts, types: typeWords, names, docs, values, places: placesFor, settingValues, helps, asks: questions, here: q => ui.here?.(q) || [] }; // here: what fits the open screen (648.1)

  const correct = (text, o) => type.correct(text, known(), o);
  const reading = text => type.reading(text, known());

  // --- The box on the Guide page ----------------------------------------------------------------

  // What an example leaves to be filled in; each is selected in turn, as a code
  // editor's snippet does.
  const BLANK = /\b(?:SKU|Supplier|Name|42|7)(?![\w/-])/;

  /** Wires the box; `line` is the place under it. Returns { finish, show, fill, close }. */
  function attach(input, line) {
    loadPlaces();
    let blanks = false;
    const keep = new Set(); // words put right once: never twice, so Undo stands
    let fixes = [], fixing = false, timer = 0;

    const list = caretList(input, {
      look: 'guide-list', enter: 'moved', start: true, under: line, onPick: () => { soon(0); if (blanks) nextBlank(); },
      items: explicit => {
        const at = input.selectionStart, text = input.value.slice(0, at), tail = input.value.slice(at);
        if (at !== input.selectionEnd || /^\S/.test(tail) || (!explicit && !text.trim())) return null;
        const c = type.complete(text, known(), src);
        // In the middle of a sentence the words after it stand: no second space, no joining words.
        const fit = rows => (tail.trim() ? rows.filter(r => r.g !== 9).map(r => ({ ...r, insert: r.insert.trimEnd(), more: false })) : rows);
        return { at: c.at, list: fit(c.now), later: c.later && c.later.then(fit) };
      },
    });
    function nextBlank() {
      const from = input.selectionEnd, m = input.value.slice(from).match(BLANK);
      if (m) input.setSelectionRange(from + m.index, from + m.index + m[0].length);
      else { blanks = false; input.setSelectionRange(input.value.length, input.value.length); }
    }
    again = () => { if (document.activeElement === input && input.isConnected) { if (list.isOpen() || input.value.trim()) list.update(false); soon(0); } };

    function put(from, to, text) {
      fixing = true;
      input.setSelectionRange(from, to);
      let done = false;
      try { done = document.execCommand('insertText', false, text); } catch { done = false; }
      if (!done) input.setRangeText(text, from, to, 'end');
      fixing = false;
    }
    function note(got) {
      got.fixes.forEach(f => { keep.add(f.from.toLowerCase()); if (!fixes.some(x => x.from === f.from)) fixes.push(f); });
      fixes = fixes.slice(-3);
    }
    function draw() {
      const { says, needs } = input.value.trim() ? reading(input.value) : { says: '', needs: [] };
      const parts = [];
      const span = (cls, text) => { const el = document.createElement('span'); el.className = cls; el.textContent = text; return el; };
      if (says) parts.push(span('guide-says', says));
      if (says && needs.length) parts.push(span('guide-needs', `needs ${needs.join(', ')}`));
      for (const f of fixes.filter(x => new RegExp(`\\b${x.to}\\b`).test(input.value))) {
        const el = span('guide-fixed', `${f.from} → ${f.to} `), b = document.createElement('button');
        b.type = 'button'; b.className = 'guide-undo'; b.textContent = 'Undo'; b.setAttribute('aria-label', `Put back ${f.from}`);
        b.addEventListener('click', () => {
          const i = input.value.lastIndexOf(f.to);
          input.focus();
          if (i >= 0) put(i, i + f.to.length, f.from);
          fixes = fixes.filter(x => x !== f);
          input.setSelectionRange(input.value.length, input.value.length);
          draw();
        });
        el.append(b);
        parts.push(el);
      }
      line.replaceChildren(...parts);
      list.place(); // the line may have grown
    }
    const soon = ms => { clearTimeout(timer); timer = setTimeout(() => { if (line.isConnected) draw(); }, ms); };

    // Capture: before the list reads the box, so it offers for the word put right.
    input.addEventListener('input', e => {
      if (fixing) return;
      const at = input.selectionStart, head = input.value.slice(0, at);
      if (at === input.selectionEnd && /[\s,;]$/.test(head) && !/^(?:delete|history)/.test(e.inputType || '')) {
        const got = correct(head, { keep });
        if (got.fixes.length) {
          let i = 0;
          while (i < head.length && head[i] === got.text[i]) i++;
          put(i, at, got.text.slice(i));
          note(got);
        }
      }
      if (!input.value.trim()) { fixes = []; keep.clear(); blanks = false; }
      soon(120);
    }, true);

    return {
      close: list.close,
      show: draw,
      /** Puts an example in, its first blank selected, so typing replaces it. */
      fill(text) {
        input.value = text;
        fixes = [];
        blanks = true;
        input.focus();
        input.setSelectionRange(0, 0);
        nextBlank();
        draw();
      },
      /** The whole sentence put right, shown in the box. */
      finish() {
        list.close();
        const got = correct(input.value, { finished: true, keep });
        if (got.fixes.length) { input.value = got.text; note(got); }
        draw();
        return input.value;
      },
    };
  }

  // --- The search box on every screen -------------------------------------------------------------

  /** What to show there for a job being typed: { text, says, rows: [{ label, hint, fill }] }. */
  async function offersFor(query) {
    loadPlaces();
    const text = correct(query).text, c = type.complete(text, known(), src);
    const rows = (c.later ? await c.later : c.now).slice(0, 6).map(x => ({ label: x.label, hint: x.hint, fill: text.slice(0, x.at ?? c.at) + x.insert }));
    const whole = correct(query, { finished: true }).text.trim(), { says, needs } = reading(whole);
    return { text: whole, says: [says, needs.length ? `needs ${needs.join(', ')}` : ''].filter(Boolean).join(' · '), rows };
  }

  return { attach, offersFor, nearest, forget, strange: text => type.strange(text, known()) };
}
