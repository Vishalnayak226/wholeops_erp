// What makes Guide aware of where the person is and what they do (items
// 648.2-648.8): offers that fit the open screen and record, "why can't I", live
// guides, practice, first-week tasks, every feature by module, and the
// person's own habits first. No AI model: the ERP's own rules answer
// (/api/v1/guide/why), and what is offered is what the sidebar already shows
// this person. guide-steps.js runs a live guide, guide-context.js reads the
// screen, view-guide.js draws the page and does the jobs.

const V = new URL(import.meta.url).search;
const [{ knowledge, words }, { slips }] = await Promise.all([import('./guide-know.js' + V), import('./guide-spell.js' + V)]);
const low = s => String(s || '').replace(/\s+/g, ' ').trim().toLowerCase();

// --- Reading the question ----------------------------------------------------------------

const DO = 'return|refund|exchange|post|publish|receive|pay|cancel|edit|change|ship|dispatch|submit|approve|apply|issue|deliver|send|sell|use|redeem';
const WHY = new RegExp(`^(?:why\\b|what(?:'s| is) (?:next|wrong|blocking|stopping|holding)\\b|(?:can|could|may|am i allowed to) ?(?:i|we)? (?:${DO})\\b|(?:is|are) .+ (?:ready|blocked|stuck|allowed|eligible)\\b|explain (?:this|it|why|eligibility)\\b|track\\b)`, 'i');
const TOUR = /^(?:please )?(?:guide me|walk me|take me|teach me|show me how|train me)\b\s*(?:through|to|on|in|with|how to)?\s*/i;
const PRACTICE = /^(?:practi[sc]e|rehearse)\b\s*(?:to |how to |with |on )?/i;
/** What kind of help a sentence asks for: { ask, about } or null when it is a job. */
export function askOf(text) {
  const t = String(text || '').trim().replace(/[?.!\s]+$/, '');
  if (/^(?:my |the )?first[ -]week(?: tasks?)?$|^(?:get|getting) started$|^(?:learn|training)$/i.test(t)) return { ask: 'week' };
  if (/^(?:(?:show|see|list|open|browse)(?: me)? )?(?:all (?:the )?)?features$|^browse(?: all)?$|^what can (?:you|guide) do$/i.test(t)) return { ask: 'features' };
  if (/^(?:explain|what is|help with) (?:this|the) (?:field|box)$/i.test(t)) return { ask: 'field' };
  if (/^(?:guide )?(?:learning|habits)$|^(?:stop|start) learning$|^(?:forget|clear) (?:my habits|what you learned|learning)$/i.test(t)) return { ask: 'learning', about: /^stop/i.test(t) ? 'stop' : /^start/i.test(t) ? 'start' : /^(?:forget|clear)/i.test(t) ? 'forget' : '' };
  if (/^(?:continue|resume)(?: (?:the |my )?guide)?$/i.test(t)) return { ask: 'resume' };
  if (TOUR.test(t)) return { ask: 'tour', about: t.replace(TOUR, '') };
  if (PRACTICE.test(t)) return { ask: 'practice', about: t.replace(PRACTICE, '') };
  if (/^merge\b|^what (?:does|is) .*\b(?:include|mean|counted?|net sales)\b/i.test(t) && RULES.some(r => r.re.test(t))) return { ask: 'why', about: t };
  if (WHY.test(t)) return { ask: 'why', about: t };
  return null;
}

/**
 * The live guides a phrase means, best first: [{ tour, score }]. Its title and
 * search words count, a slip is allowed, and `at` (the open screen) breaks ties.
 */
export function pickTours(tours, text, at = {}) {
  const said = words(text).filter(w => w.length > 1 && !SMALL.has(w));
  if (!said.length) return tours.filter(t => isHere(t, at)).map(tour => ({ tour, score: 0.5 }));
  return tours.map(tour => {
    const title = words(tour.title), all = [...title, ...words(tour.words)];
    let score = 0;
    for (const w of said) {
      const one = stem(w), like = x => x === w || stem(x) === one;
      score += title.some(like) ? 1 : all.some(like) ? 0.8 : all.some(x => one.length > 2 && x.startsWith(one)) ? 0.7 : all.some(x => w.length > 4 && x.length > 4 && slips(w, x, 1) === 1) ? 0.6 : 0;
    }
    return { tour, score: score / said.length + (score && isHere(tour, at) ? 0.15 : 0) };
  }).filter(x => x.score >= 0.2).sort((a, b) => b.score - a.score);
}
const SMALL = new Set(['the', 'how', 'can', 'this', 'that', 'with', 'for', 'and', 'from', 'make', 'why', 'not', 'our', 'new', 'you', 'please', 'to', 'an', 'in', 'of', 'on', 'my', 'me', 'do', 'is', 'it', 'at', 'by', 'we', 'as', 'or', 'up', 'its', 'some', 'another', 'someone']);
const stem = w => (w.length > 5 ? w.replace(/ing$/, '') : w).replace(/s$/, '');
const isHere = (t, at) => (!!at.menu && t.menu === at.menu) || (!!at.doctype && t.doctype === at.doctype);

/** The client's own words put into plain ones: longest first, whole words only. */
export function inPlainWords(text, own) {
  let out = String(text || '');
  for (const phrase of Object.keys(own || {}).sort((a, b) => b.length - a.length)) {
    const re = new RegExp(`(?<![\\p{L}\\p{N}])${phrase.replace(/[.*+?^${}()|[\]\\]/g, '\\$&').replace(/ /g, '\\s+')}(?![\\p{L}\\p{N}])`, 'iu');
    if (re.test(out)) return out.replace(re, own[phrase]); // one: a meaning is never read again
  }
  return out;
}

// What a record is asked for, by type: the word typed and the guide that does it.
const ASKED = { JournalVoucher: ['post', 'voucher'], SalesInvoice: ['return', 'invoice'], POSCart: ['return', 'bill'], PurchaseOrder: ['receive', 'order'], SalesOrder: ['ship', 'order'],
  VendorInvoice: ['pay', 'bill'], TransferOrder: ['dispatch', 'transfer'], ReturnRequest: ['receive', 'return'], Item: ['publish', 'product'], Leave: ['approve', 'leave'] };
/**
 * What to offer first while `bare` is typed. at = the open screen, rec = its
 * record with { no, doctype, status, reasons }, mine = targets used most.
 * Rows { label, insert, hint }; choosing one only fills the box.
 */
export function offersHere(bare, { tours, at = {}, rec = null, mine = [], screens = [] }) {
  const t = low(bare), out = [];
  if (t.length < 2) return out;
  const starts = s => words(s).some(w => w.startsWith(t)) || low(s).startsWith(t);
  const ask = rec && ASKED[rec.doctype];
  if (ask && (starts(ask[0]) || starts('why') || starts('explain'))) {
    const stop = (rec.reasons || [])[0];
    if (stop) out.push({ label: `Why can't I ${ask[0]} this ${ask[1]}?`, insert: `why can't I ${ask[0]} ${rec.no}`, hint: stop.text.length > 44 ? `${stop.text.slice(0, 42)}…` : stop.text });
    else if (starts(ask[0])) out.push({ label: `${ask[0][0].toUpperCase()}${ask[0].slice(1)} this ${ask[1]}`, insert: `guide me to ${ask[0]} ${rec.no}`, hint: rec.no });
    if (ask[0] === 'return') out.push({ label: 'Explain eligibility', insert: `can I return ${rec.no}`, hint: rec.no });
  }
  const near = x => (isHere(x, at) ? 0 : x.module && x.module === at.module ? 1 : 2);
  const rank = id => { const i = mine.indexOf(id); return i < 0 ? 99 : i; };
  const found = screens.filter(s => starts(s.label)).map(s => ({ s, n: s.module && s.module === at.module ? 0 : 1, r: rank(`menu:${s.id}`), f: low(s.label).startsWith(t) ? 0 : 1 }))
    .sort((a, b) => a.n - b.n || a.f - b.f || a.r - b.r).slice(0, 3);
  if (at.module) out.push(...found.filter(x => !x.n).map(x => ({ label: x.s.label, insert: `open ${x.s.label}`, hint: x.s.module })));
  tours.filter(x => starts(x.title) || starts(x.words)).sort((a, b) => near(a) - near(b) || rank(`tour:${a.id}`) - rank(`tour:${b.id}`)).slice(0, 2)
    .forEach(x => out.push({ label: x.title, insert: `guide me to ${low(x.title)}`, hint: `Guide · ${x.module}` }));
  return out.slice(0, 5);
}

/** First-week tasks: the guides this person may use, the ones their role uses most first. */
export function weekTasks(tours, { shared = [], done = [] } = {}) {
  const rank = t => { const i = shared.indexOf(`tour:${t.id}`); return i < 0 ? 99 : i; };
  return [...tours].sort((a, b) => rank(a) - rank(b)).slice(0, 7).map(t => ({ tour: t, done: done.includes(t.id) }));
}

// --- On the page --------------------------------------------------------------------------

// Questions about a rule with no record behind them: a line and where to go.
const RULES = [
  { re: /\bpoints?\b|\bloyalty\b|\bredeem/i, text: 'Points cannot be used when the customer is blocked, the balance is zero or below, the points are still pending, or the item is not payable by points.', links: [['menu-loyalty', 'Customer Points']], help: 'redeem points customer' },
  { re: /\bmerge\b|\bduplicate/i, text: 'Two customers of one person are merged on Customers, tab Possible duplicates. Two items or two suppliers are merged from the item or the supplier.', links: [['menu-customers', 'Customers']], help: 'possible duplicates merge' },
  { re: /\bnet sales\b/i, text: 'Net Sales is what customers paid for the goods: after discounts, less returns, with GST in it. Taxable Amount is the same without GST.', links: [['menu-reports', 'Reports']], help: 'net sales' },
];
const typeSaid = [[/^(?:can|could|may|am i allowed)\b.*\b(?:return|exchange|refund)\b/i, 'POSCart'], [/\breturns?\b.*\brefund|\b(?:this|the|my) return\b/i, 'ReturnRequest'], [/\b(?:journal|voucher|jv)\b/i, 'JournalVoucher'], [/\b(?:purchase order|po)\b/i, 'PurchaseOrder'], [/\b(?:leave|holiday|day off)\b/i, 'Leave'], [/\b(?:product|item|sku|listing)\b/i, 'Item'], [/\breturn request|\bonline return|\btrack\b.*\breturn/i, 'ReturnRequest'],
  [/\btransfer\b/i, 'TransferOrder'], [/\b(?:vendor|supplier)(?:'s)? (?:bill|invoice)\b/i, 'VendorInvoice'], [/\b(?:online|sales) order\b/i, 'SalesOrder'], [/\b(?:sales invoice|invoice)\b/i, 'SalesInvoice'], [/\bbill\b/i, 'POSCart']];

/** ui = what view-guide.js lends; panel = { open, box, isOpen } of the docked Guide. */
export async function assistant(ui) {
  const { getJSON, esc, say, seen, can, label, jobs, start, findOne, codeOf, role } = ui;
  const [ctx, { liveGuide }] = await Promise.all([import('./guide-context.js' + V), import('./guide-steps.js' + V)]);
  ctx.watchScreen();
  const NONE = { tours: [], explained: [], words: {} }, NOBODY = { learn: false, allowed: false, mine: [], shared: [], progress: {} };
  let cat = NONE, me = NOBODY, screens = [], loading = null;

  async function load(again = false) {
    if (!loading || again) {
      const mine = loading = Promise.all([getJSON('/api/v1/guide/catalog'), getJSON('/api/v1/guide/me')]).then(([c, m]) => {
        if (mine !== loading) return;
        if (c) cat = { ...NONE, ...c }; if (m) me = { ...NOBODY, ...m };
        if (!c || !m) loading = null; // asked again next time
      }).catch(() => { loading = null; });
    }
    await loading;
    screens = [...document.querySelectorAll('#app-sidebar a.menu-item[id]:not(.menu-item-group)')].filter(el => seen(el.id) && el.id !== 'menu-guide')
      .map(el => ({ id: el.id, el, label: text(el), module: text(el.closest('.has-flyout')?.querySelector('.menu-item-group')) })).filter(s => s.label);
  }
  const text = el => (el ? (el.querySelector('span') || el).textContent.replace(/\s+/g, ' ').trim() : '');
  const menuName = id => text(document.getElementById(id)) || 'that screen';
  const allowed = t => !t.replaced_by && seen(t.menu) && (!t.doctype || (t.needs === 'create' ? can(t.doctype) : window.canReadDoctype(t.doctype)));
  const tours = () => cat.tours.filter(allowed);
  const tour = id => { const t = cat.tours.find(x => x.id === id); return t?.replaced_by ? cat.tours.find(x => x.id === t.replaced_by) : t; };

  // --- What was used -----------------------------------------------------------------

  let signals = [], flushing = 0, usedNow = null;
  function signal(kind, target, more = {}) {
    if (!me.allowed || (!me.learn && kind !== 'gap')) return;
    signals.push({ kind, target, screen: ctx.here().menu, ...more });
    clearTimeout(flushing);
    flushing = setTimeout(flush, signals.length >= 15 ? 0 : 4000);
  }
  // Guide's own calls run behind someone's work, so a dropped line shows in its
  // panel and never as the ERP's "Connection Error" box. Null = no answer.
  async function quietly(url, options = {}, tries = 0) {
    const token = localStorage.getItem('erp_token');
    if (!token) return null;
    const res = await fetch(url, { signal: AbortSignal.timeout(20000), ...options, headers: { 'Content-Type': 'application/json', 'X-Tenant-ID': localStorage.getItem('erp_tenant_id') || 'default', Authorization: `Bearer ${token}` } }).catch(() => null);
    if (res?.status !== 429 || tries > 2) return res;
    await new Promise(r => setTimeout(r, 1500 * (tries + 1))); // busy: wait its turn
    return quietly(url, options, tries + 1);
  }
  const post = (body, keepalive = false) => quietly('/api/v1/guide/me', { method: 'POST', body: JSON.stringify(body), keepalive });
  function flush(leaving = false) {
    clearTimeout(flushing);
    if (!signals.length || !localStorage.getItem('erp_token')) { signals = []; return; }
    post({ signals: signals.splice(0, 20) }, leaving === true);
  }
  document.addEventListener('visibilitychange', () => { if (document.hidden) flush(true); });
  // A job counts as done when the ERP saves something soon after it was asked for.
  window.addEventListener('erp:write', e => {
    const { url, response } = e.detail || {};
    if (!usedNow || !response?.ok || /\/guide\/|preview|\/admin\/|UserShortcut|Preset|Layout/.test(url || '')) return;
    if (performance.now() - usedNow.at < 600000) signal('done', usedNow.target);
    usedNow = null;
  });
  function used(target) { signal('used', target); usedNow = { target, at: performance.now() }; }
  function keep(key, data) {
    if (data && Object.keys(data).length) me.progress[key] = data; else delete me.progress[key];
    post({ key, data });
  }

  // --- The record "this" means -----------------------------------------------------------

  const numbers = new Map(); // number -> { doctype, id } | null, for this visit
  async function find(no) {
    if (!numbers.has(no)) {
      if (numbers.size > 200) numbers.clear();
      const res = await apiFetch(`/api/v1/doc-find?id=${encodeURIComponent(no)}`);
      if (!res || (!res.ok && res.status !== 404)) return null;
      numbers.set(no, res.ok ? await res.json().catch(() => null) : null);
    }
    return numbers.get(no);
  }
  async function current() {
    const at = ctx.here();
    if (/^pim/.test(at.view)) {
      const code = window.viewQueryParam?.('pim:workbench', 'item'), got = code && await findOne('Item', code, { near: false });
      if (got && got.row) return { doctype: 'Item', id: got.row.id, no: codeOf(got.row) };
    }
    return ctx.openRecord(find, jobs.saved());
  }
  async function why(doctype, id) {
    const res = await quietly(`/api/v1/guide/why?doctype=${encodeURIComponent(doctype)}${id ? `&id=${encodeURIComponent(id)}` : ''}`);
    if (!res) throw new Error('offline');
    if (!res.ok) throw Object.assign(new Error(await getErrorMessage(res, 'The ERP did not answer.')), { status: res.status });
    return res.json();
  }
  // The open record and what is in its way, kept a few seconds for the offers.
  let open = { key: '', at: 0, rec: null };
  const keyOf = h => [h.view, h.menu, h.dialog, location.hash].join('|');
  async function refresh() {
    const key = keyOf(ctx.here());
    if (open.key === key && performance.now() - open.at < 8000) return;
    open = { key, at: performance.now(), rec: null };
    const mine = open, rec = await current().catch(() => null);
    if (!rec) return;
    const w = cat.explained.includes(rec.doctype) ? await why(rec.doctype, rec.id).catch(() => null) : null;
    mine.rec = { ...rec, no: w?.number || rec.no, status: w?.status || '', reasons: w?.reasons || [] };
  }
  const at = () => { const h = ctx.here(); return { ...h, doctype: open.rec?.doctype || h.doctype }; };

  // --- Cards -------------------------------------------------------------------------

  const go = async id => { const el = document.getElementById(id); if (el) { window.closeSubmenus?.(); el.click(); used(`menu:${id}`); } };
  // text, a list and buttons; every answer ends in something to do.
  function card(box, { title, text: said, lines = [], links = [] }) {
    say(box, said, links);
    const p = box.querySelector('.ask-text');
    if (title) { const h = document.createElement('h2'); h.className = 'guide-title'; h.textContent = title; p.before(h); }
    if (lines.length) {
      const ul = document.createElement('ul');
      ul.className = 'guide-why';
      ul.innerHTML = lines.map(l => `<li>${l.text ? `<strong>${esc(l.text)}</strong>` : ''}${l.fix ? `<span>${esc(l.fix)}</span>` : ''}${l.who ? `<span class="guide-who">${esc(l.who)}</span>` : ''}</li>`).join('');
      p.after(ul);
    }
  }
  // A summary that is the first reason is said once.
  const once = w => (w.reasons[0]?.text !== w.summary ? { text: w.summary, lines: w.reasons } : w.reasons.length > 1 ? { text: `${w.reasons.length} things are in the way.`, lines: w.reasons } : { text: w.summary, lines: w.reasons[0].fix || w.reasons[0].who ? [{ ...w.reasons[0], text: '' }] : [] });
  const openRecord = r => ({ label: `Open ${r.no}`, run: () => window.openDest({ t: 'doc', doctype: r.doctype, doc: r.id }) });
  async function explain(box, rec) {
    let w;
    try { w = await why(rec.doctype, rec.id); } catch (e) {
      const t = tours().find(x => x.doctype === rec.doctype);
      // No live answer: what is always true of it, and Retry.
      return card(box, { title: rec.no || label(rec.doctype), text: e.status === 404 ? e.message : `The ERP did not answer.${t ? ` ${t.before} ${t.recover}` : ''}`,
        links: [...(e.status === 404 ? [] : [{ label: 'Retry', run: () => explain(box, rec) }]), ...(rec.id ? [openRecord(rec)] : [])] });
    }
    if (w.number) rec = { ...rec, no: w.number }; // the number on the paper, never the internal id
    const links = [], menus = new Set();
    for (const r of w.reasons) if (r.menu && seen(r.menu) && !menus.has(r.menu)) { menus.add(r.menu); links.push({ label: `Open ${menuName(r.menu)}`, run: () => go(r.menu) }); }
    for (const n of w.next || []) {
      if (n.id && n.doctype) { if (window.canReadDoctype(n.doctype)) links.push({ label: n.label, run: () => window.openDest({ t: 'doc', doctype: n.doctype, doc: n.id }) }); }
      else if (n.menu && seen(n.menu) && !menus.has(n.menu)) links.push({ label: n.label, run: () => go(n.menu) });
    }
    const t = tours().find(x => x.doctype === rec.doctype) || (/^(?:POSCart|SalesInvoice)$/.test(rec.doctype) && tours().find(x => x.id === 'sales.return'));
    if (t) links.push({ label: `Guide me: ${t.title}`, run: () => begin(t, t.doctype === rec.doctype ? rec : null) });
    if (rec.id) links.push(openRecord(rec));
    card(box, { title: [rec.no || label(rec.doctype), w.status].filter(Boolean).join(' · '), ...once(w), links });
    notThat(box, `why:${rec.doctype}`);
  }
  // One tap says the answer missed; the next one leans the other way.
  function notThat(box, target) {
    const b = document.createElement('button');
    b.type = 'button'; b.className = 'guide-undo'; b.textContent = 'Not what I meant';
    b.addEventListener('click', () => { signal('corrected', target); chooseFrom(box); });
    box.append(b);
  }
  async function chooseFrom(box) {
    card(box, { text: 'Choose one.', links: [...tours().slice(0, 5).map(t => ({ label: t.title, run: () => begin(t) })), { label: 'All features', run: () => features(box) }] });
  }

  async function whyJob(box, q, mine) {
    const no = ctx.numbersIn(q)[0];
    if (no) { const got = await find(no); if (ui.stale(mine)) return true; if (got) { await explain(box, { ...got, no }); return true; } return card(box, { text: `No record ${no} that you can open.`, links: [{ label: 'All features', run: () => features(box) }] }), true; }
    const rule = RULES.find(r => r.re.test(q));
    if (rule) { card(box, { text: rule.text, links: [...rule.links.filter(([m]) => seen(m)).map(([m, l]) => ({ label: `Open ${l}`, run: () => go(m) })), { label: 'Help', run: () => ui.help(box, rule.help) }] }); return true; }
    const said = typeSaid.find(([re]) => re.test(q))?.[1] || '';
    if (said === 'Leave') { await explain(box, { doctype: 'Leave', id: '' }); return true; }
    // "why are sales down" is about no record.
    if (!said && !new RegExp(`\\b(?:this|it|that|${DO}|next|wrong|blocking|stopping|holding|eligibility|ready|blocked|stuck|allowed|eligible)\\b`, 'i').test(q) && !/^why$/i.test(q)) return false;
    const rec = await current();
    if (ui.stale(mine)) return true;
    const sale = d => /^(?:POSCart|SalesInvoice)$/.test(d);
    if (rec && (!said || rec.doctype === said || (sale(said) && sale(rec.doctype))) && (rec.no !== jobs.saved() || /\b(?:this|it)\b/i.test(q))) { await explain(box, rec); return true; }
    // Nothing open: the records on this list, or the newest of the kind that was named.
    const kind = said || (/\b(?:return|refund|exchange)\b/i.test(q) ? 'POSCart' : ''), rows = [];
    for (const n of ctx.listed()) { const got = await find(n); if (got && (!kind || got.doctype === kind)) rows.push({ ...got, no: n }); }
    if (!rows.length && kind && window.canReadDoctype(kind)) (await getJSON(`/api/v1/doc/${encodeURIComponent(kind)}?limit=6&sort=recent`) || []).forEach(r => rows.push({ doctype: kind, id: r.id, no: String(kind === 'Item' ? codeOf(r) : ui.docName(r)), status: r.status }));
    if (ui.stale(mine)) return true;
    if (!rows.length) return false;
    card(box, { text: `Which ${kind ? low(label(kind)) : 'one'}? Pick one or type its number.`, links: rows.map(r => ({ label: `${r.no}${r.status ? ` · ${r.status}` : ''}`, run: () => explain(box, r) })) });
    return true;
  }

  // --- Live guides ----------------------------------------------------------------------

  const live = await liveGuide({ esc, seen, allowed, why, find, signal, keep, card, menuName, tour,
    explain: rec => explain(ui.box(), rec), start: t => begin(t), resume: t => begin(t, null, true),
    leave: box => card(box, { text: 'Stopped.', links: [{ label: 'All features', run: () => features(box) }] }),
    done: t => { const w = me.progress.week || {}; keep('week', { ...w, done: [...new Set([...(w.done || []), t.id])].slice(-40) }); },
    async open(menu, t, rec) {
      const act = await import('./guide-act.js' + V);
      if (t.query && rec && menu === t.menu) {
        const item = await findOne('Item', rec.no, { near: false }), code = item.row ? codeOf(item.row) : rec.no;
        window.setViewQuery('pim:workbench', `item=${encodeURIComponent(code)}`, true);
        window.setActiveMenu(menu); await window.renderView('pim:workbench');
        return;
      }
      if (ctx.here().menu !== menu || currentView === 'guide') { if (seen(menu)) await act.openScreen(menu); }
      if (rec && seen(menu)) await act.findRow([rec.no, rec.id]);
    } });
  async function begin(t, rec = null, again = false) {
    if (!allowed(t)) return card(ui.box(), { text: `You do not have ${menuName(t.menu)}. ${ui.why.noRight(low(t.title), role())}` });
    const saved = me.progress[`tour:${t.id}`];
    if (!rec && t.query) rec = await current().then(r => (r && r.doctype === t.doctype ? r : null)).catch(() => null);
    await ui.dock(); // beside the screen, so the form stays in reach
    used(`tour:${t.id}`);
    const box = ui.box();
    ui.settle();
    await live.start(box, t, { rec, saved: again ? saved : null });
  }
  async function tourJob(box, about, mine) {
    if (cat === NONE) await load(true);
    if (!cat.tours.length) { card(box, { text: 'The guides did not load.', links: [{ label: 'Retry', run: () => tourJob(box, about, mine) }, { label: 'Open Help', run: () => window.renderView('help') }] }); return true; }
    const no = ctx.numbersIn(about)[0], got = no && await find(no);
    let rec = got ? { ...got, no } : null;
    if (!rec && /\b(?:this|it)\b/i.test(about)) rec = await current();
    if (ui.stale(mine)) return true;
    if (rec) { const t = tours().find(x => x.doctype === rec.doctype); if (t) { await begin(t, rec); return true; } if (/^(?:POSCart|SalesInvoice)$/.test(rec.doctype)) { await explain(box, rec); return true; } }
    const hits = pickTours(tours(), no ? about.replace(no, ' ') : about, at());
    if (!hits.length) {
      const hidden = pickTours(cat.tours.filter(t => !allowed(t)), about)[0];
      if (hidden && hidden.score >= 0.7) { card(box, { text: ui.why.noRight(low(hidden.tour.title), role()), links: [{ label: 'All features', run: () => features(box) }] }); return true; }
      if (about.trim()) return false; // the help pages may have it
    }
    if (hits.length && about.trim() && hits[0].score >= 0.5 && (hits.length === 1 || hits[0].score - hits[1].score >= 0.14)) { await begin(hits[0].tour); return true; }
    const list = hits.length ? hits.slice(0, 5).map(h => h.tour) : tours();
    card(box, { text: 'Which task?', links: list.map(t => ({ label: `${t.title} · ${t.module}`, run: () => begin(t) })) });
    return true;
  }

  // --- Practice, first week, features, learning ----------------------------------------------

  function practice(box, about) {
    const all = tours().filter(t => t.practice), hits = about.trim() ? pickTours(all, about, at()).map(h => h.tour) : [];
    if (hits.length !== 1 && !(hits.length && about.trim())) return card(box, { text: all.length ? 'Practice with sample data.' : 'No practice for your screens yet.', links: all.map(t => ({ label: t.title, run: () => exercise(box, t) })) });
    exercise(box, hits[0]);
  }
  function exercise(box, t, i = 0, misses = 0) {
    const p = t.practice, task = p.tasks[i];
    if (!task) {
      signal('practice', `tour:${t.id}`, { version: t.version, detail: misses ? 'retried' : 'first-time' });
      const w = me.progress.week || {};
      keep('week', { ...w, practiced: [...new Set([...(w.practiced || []), t.id])].slice(-40) });
      return card(box, { title: t.title, text: misses ? 'Finished. Try it once more to get each step first time.' : 'Finished, each step right first time.', links: [{ label: 'Do it for real', run: () => begin(t) }, { label: 'Practice again', run: () => exercise(box, t) }] });
    }
    box.innerHTML = `<section class="guide-practice"><div class="guide-steps-top"><strong>${esc(t.title)}</strong><span class="guide-sample">Sample data</span></div>
      <dl>${p.facts.map(([k, v]) => `<div><dt>${esc(k)}</dt><dd>${esc(v)}</dd></div>`).join('')}</dl>
      <p class="guide-steps-do">${esc(task.ask)}</p><div class="guide-choices">${task.choices.map((c, k) => `<button type="button" class="btn btn-secondary" data-p="${k}">${esc(c.t)}</button>`).join('')}</div><p class="guide-steps-why" role="status"></p></section>`;
    let missed = misses;
    box.onclick = e => {
      const b = e.target.closest('[data-p]');
      if (b) {
        const c = task.choices[Number(b.dataset.p)];
        box.querySelector('[role=status]').textContent = `${c.ok ? 'Right.' : 'Not yet.'} ${c.why}`;
        if (!c.ok) { missed++; b.disabled = true; return; }
        box.querySelectorAll('[data-p]').forEach(x => { x.disabled = true; });
        const n = document.createElement('button');
        n.type = 'button'; n.className = 'btn btn-primary'; n.dataset.next = '1'; n.textContent = 'Next';
        box.querySelector('.guide-practice').append(n);
        n.focus();
      } else if (e.target.closest('[data-next]')) exercise(box, t, i + 1, missed);
    };
  }
  function week(box) {
    const w = me.progress.week || {}, tasks = weekTasks(tours(), { shared: me.shared, done: w.done });
    if (!tasks.length) return features(box);
    box.innerHTML = `<h2 class="guide-title">First week</h2><ul class="guide-week">${tasks.map(({ tour: t, done }) => `<li${done ? ' class="is-done"' : ''}><span>${done ? '✓ ' : ''}${esc(t.title)}<small>${esc(t.module)}</small></span>
      <button type="button" class="btn btn-secondary btn-sm" data-w="${esc(t.id)}">Guide me</button>${t.practice ? `<button type="button" class="btn btn-outline btn-sm" data-w="${esc(t.id)}" data-pr="1">Practice</button>` : ''}</li>`).join('')}</ul>
      <div class="ask-actions"><button type="button" class="btn btn-outline btn-sm" data-w-off>${w.off ? 'Show on Guide' : 'Hide from Guide'}</button><button type="button" class="btn btn-outline btn-sm" data-w-new>Start again</button></div>`;
    box.onclick = e => {
      const b = e.target.closest('[data-w]');
      if (b) { const t = tour(b.dataset.w); return b.dataset.pr ? exercise(box, t) : begin(t); }
      if (e.target.closest('[data-w-off]')) { keep('week', { ...w, off: !w.off }); ui.chips(); week(box); } else if (e.target.closest('[data-w-new]')) { keep('week', {}); ui.chips(); week(box); }
    };
  }
  function features(box, typed = '') {
    const by = new Map(), more = tours();
    for (const s of screens) { const m = s.module || 'General'; if (!by.has(m)) by.set(m, []); by.get(m).push(s); }
    const first = at().module;
    const mods = [...by].sort((a, b) => (b[0] === first) - (a[0] === first));
    box.innerHTML = `<h2 class="guide-title">All features</h2><input type="text" class="form-input guide-find" placeholder="Find" aria-label="Find a feature" autocomplete="off" value="${esc(typed)}">
      <div class="guide-features">${more.length ? `<details open><summary>Live guides</summary>${more.map(t => `<button type="button" data-f-tour="${esc(t.id)}">${esc(t.title)}<small>${esc(t.module)}</small></button>`).join('')}</details>` : ''}
      ${mods.map(([m, list]) => `<details${m === first ? ' open' : ''}><summary>${esc(m)}</summary>${list.map(s => `<button type="button" data-f-menu="${esc(s.id)}">${esc(s.label)}</button>`).join('')}</details>`).join('')}</div>
      <p class="guide-none" hidden>Nothing by that name.</p>`;
    const input = box.querySelector('.guide-find');
    const sift = () => {
      const q = low(input.value);
      let any = false;
      box.querySelectorAll('details').forEach((d, i) => {
        let n = 0;
        const whole = q && low(d.querySelector('summary').textContent).includes(q);
        d.querySelectorAll('button').forEach(b => { b.hidden = !!q && !whole && !low(b.textContent).includes(q); if (!b.hidden) n++; });
        d.hidden = !n; any = any || n > 0;
        if (q) d.open = true; else d.open = i === 0 || d.querySelector('summary').textContent === first;
      });
      box.querySelector('.guide-none').hidden = any;
    };
    input.addEventListener('input', sift);
    if (typed) sift();
    box.onclick = e => {
      const m = e.target.closest('[data-f-menu]'), t = e.target.closest('[data-f-tour]');
      if (m) go(m.dataset.fMenu); else if (t) begin(tour(t.dataset.fTour));
    };
  }
  async function learning(box, what) {
    if (what === 'stop' || what === 'start') { await flush(); me.learn = what === 'start'; await post({ key: 'prefs', data: me.learn ? { learn: true } : { learn: false } }); if (!me.learn) { me.mine = []; me.shared = []; } else await load(true); }
    if (what === 'forget') { signals = []; const res = await apiFetch('/api/v1/guide/me', { method: 'DELETE' }); if (!res || !res.ok) return card(box, { text: 'It could not be cleared. Try again.', links: [{ label: 'Try again', run: () => learning(box, 'forget') }] }); await load(true); ui.chips(); return card(box, { text: 'Cleared.', links: [] }); }
    ui.chips();
    if (!me.allowed) return card(box, { text: 'Learning is off for this company.' });
    card(box, { text: me.learn ? 'Guide puts what you use most first.' : 'Learning is off.', links: [{ label: me.learn ? 'Turn off' : 'Turn on', run: () => learning(box, me.learn ? 'stop' : 'start') }, { label: 'Clear', run: () => learning(box, 'forget') }] });
  }
  // The box last used: its name, what the browser or the form says of it, and the help on it.
  async function fieldJob(box) {
    const el = ctx.lastField(), name = el && ctx.fieldLabel(el);
    if (!name) return card(box, { text: 'Click a box on the screen first.' });
    const bad = el.validationMessage || el.closest('.form-group')?.querySelector('.field-error, .form-error')?.textContent.trim() || '';
    const tip = el.title || (el.getAttribute('aria-describedby') || '').split(' ').map(id => document.getElementById(id)?.textContent.trim()).filter(Boolean).join(' ');
    await ui.help(box, `what is ${name}`);
    const p = document.createElement('p');
    p.className = 'guide-field-line';
    p.innerHTML = `<strong>${esc(name)}</strong>${el.required || el.getAttribute('aria-required') === 'true' ? ' · needed' : ''}${bad ? `<br><span class="guide-miss">${esc(bad)}</span>` : ''}${tip ? `<br>${esc(tip)}` : ''}`;
    box.prepend(p);
  }

  // --- What view-guide.js calls ---------------------------------------------------------------

  return {
    load, refresh, words: t => inPlainWords(t, cat.words),
    /** Another screen or dialog since the offers were made? */
    moved: () => open.key !== keyOf(ctx.here()),
    used, signal, tours,
    running: live.running, stop: live.stop,
    /** The client's own words, and "this" as its number, before the job is read. */
    async plain(t) {
      const said = inPlainWords(t, cat.words);
      if (askOf(said) || !/\bth(?:is|e open)(?: (?:order|bill|invoice|voucher|transfer|receipt|return|document|record|po|grn))?\b/i.test(said) || /\bthis (?:week|month|year|quarter|day|morning)\b/i.test(said)) return said;
      const rec = await current().catch(() => null);
      return rec ? said.replace(/\bth(?:is|e open)(?: (?:order|bill|invoice|voucher|transfer|receipt|return|document|record|po|grn))?\b/i, `${low(label(rec.doctype))} ${rec.no}`) : said;
    },
    /** Does one of these when the words ask for it; false leaves the job to the page. */
    async tryJob(box, t, mine) {
      const a = askOf(t);
      if (!a) return false;
      await load();
      if (ui.stale(mine)) return true;
      signal('used', `ask:${a.ask}`);
      if (a.ask === 'why') return await whyJob(box, a.about, mine);
      if (a.ask === 'tour') return await tourJob(box, a.about, mine);
      if (a.ask === 'practice') return practice(box, a.about), true;
      if (a.ask === 'week') return week(box), true;
      if (a.ask === 'features') return features(box), true;
      if (a.ask === 'field') return await fieldJob(box), true;
      if (a.ask === 'learning') return await learning(box, a.about), true;
      const on = paused();
      if (on) await begin(on, null, true); else card(box, { text: 'No guide is paused.', links: [{ label: 'All features', run: () => features(box) }] });
      return true;
    },
    /** After a help answer: the live guide for the same thing, first among its buttons. */
    withGuide(box, q) {
      const hit = pickTours(tours(), q, {})[0], row = box.querySelector('.ask-actions');
      if (!hit || hit.score < 0.65 || !row) return;
      const b = document.createElement('button');
      b.type = 'button'; b.className = 'btn btn-primary'; b.textContent = `Guide me: ${hit.tour.title}`;
      b.addEventListener('click', e => { e.stopPropagation(); begin(hit.tour); });
      row.prepend(b);
    },
    /** What could not be read; the server drops names, numbers and codes before it keeps it. */
    gap(t) { signal('gap', 'unread', { detail: String(t).slice(0, 200) }); },
    here: bare => offersHere(bare, { tours: tours(), at: at(), rec: open.rec, mine: me.mine, screens }),
    chips() {
      const h = at(), here = tours().filter(t => isHere(t, h)), on = paused(), w = me.progress.week || {}, out = [];
      if (on) out.push({ text: 'Continue guide', name: `Continue: ${on.title}`, go: true });
      if (open.rec && cat.explained.includes(open.rec.doctype) && ASKED[open.rec.doctype]) out.push({ text: `why ${open.rec.no}`, name: open.rec.reasons.length ? `Why is ${open.rec.no} stuck?` : `What's next for ${open.rec.no}?`, go: true });
      here.slice(0, 2).forEach(t => out.push({ text: `Guide me to ${low(t.title)}`, name: `Guide me: ${t.title}`, go: true }));
      if (!w.off && tours().length) out.push({ text: 'First week', name: 'First week', go: true });
      out.push({ text: 'All features', name: 'All features', go: true });
      return out;
    },
    /** Jobs in the order this person, then their role, uses them. */
    order: (list, target) => { const all = [...me.mine, ...me.shared], n = x => { const i = all.indexOf(target(x)); return i < 0 ? 99 : i; }; return [...list].sort((a, b) => n(a) - n(b)); },
    forget() { live.stop(); signals = []; cat = NONE; me = NOBODY; screens = []; loading = null; numbers.clear(); open = { key: '', at: 0, rec: null }; ctx.forget(); },
  };
  function paused() {
    const live = Object.entries(me.progress).filter(([k, v]) => k.startsWith('tour:') && v && v.step).sort((a, b) => (b[1].at || 0) - (a[1].at || 0));
    for (const [k] of live) { const t = tour(k.slice(5)); if (t && allowed(t)) return t; }
    return null;
  }
}
