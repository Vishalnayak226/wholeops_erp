// Guide reads a job typed in plain words (items 551.1, 555.1): "order 10 SKU-1
// at 250 from Acme for HSR" -> a purchase order with its vendor, store and
// lines; "cancel PO 42", "change phone of customer Ravi to 98450 12345", "turn
// on short codes", "stock ledger report last month for HSR" -> an action, a
// change, a setting, a report with its dates. By rules only: no AI model, no
// tokens, nothing sent anywhere. It finds no records and presses nothing -
// view-guide.js looks the names up and does the job. Pure functions, tested by
// guide-read.test.mjs.

const { slips } = await import('./guide-spell.js' + new URL(import.meta.url).search);

export const POLITE = /^(?:(?:hey|hi|ok|okay|guide|please|pls|plz|kindly|can you|could you|will you|i want to|i need to|i have to|we want to|we need to|i want|i need|we need|need to|want to|need|let me|let us|lets|let's|just|now)\b[\s,:]*)+/i;

// Record words people type, longest first when read. The business's own names
// for its record types are added from known.types.
export const DOC_WORDS = [
  ['PurchaseOrder', ['purchase order', 'po']],
  ['GRN', ['goods receipt note', 'goods receipt', 'grn']],
  ['TransferOrder', ['stock transfer', 'transfer order', 'transfer']],
  ['VendorInvoice', ['vendor invoice', 'vendor bill', 'supplier invoice', 'supplier bill', 'purchase bill']],
  ['PurchaseReturn', ['purchase return']],
  ['PurchaseRequisition', ['purchase requisition', 'requisition', 'indent']],
  ['SalesInvoice', ['sales invoice', 'tax invoice', 'invoice']],
  ['SalesOrder', ['sales order', 'customer order', 'web order']],
  ['SalesReturn', ['sales return']],
  ['JournalVoucher', ['journal voucher', 'journal entry', 'journal', 'jv']],
  ['ExpenseClaim', ['expense claim', 'expense']],
  ['InventoryAdjustment', ['stock adjustment', 'adjustment']],
  ['DeliveryChallan', ['delivery challan', 'challan']],
  ['ServiceTicket', ['service ticket', 'repair ticket', 'ticket']],
  ['PaymentProposal', ['payment proposal']],
  ['POSCart', ['pos bill', 'sales bill', 'bill']], // a till's bill (581.2: POS Invoice is the older record)
  ['POSInvoice', ['pos invoice']],
  ['SalesOrder', ['order']],
];
export const MASTER_WORDS = [
  ['Customer', ['customer', 'client', 'party']],
  ['Vendor', ['vendor', 'supplier']],
  ['Item', ['item', 'product', 'sku', 'article']],
  ['Location', ['store', 'location', 'warehouse']],
  ['Employee', ['employee', 'staff', 'salesman', 'salesperson']],
];

const esc = s => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
const squash = s => String(s || '').replace(/\s+/g, ' ').trim();
const clean = s => squash(s).replace(/^[\s,.;:"'“”-]+|[\s,;:"'“”?!]+$|\.+$/g, '').trim();
const low = s => squash(s).toLowerCase();

// wordList is [name, doctype] pairs, longest name first.
export function wordList(sets, types) {
  const out = [];
  for (const [doctype, names] of sets) for (const n of names) out.push([n, doctype]);
  for (const t of types || []) for (const n of new Set([low(t.label), low(String(t.name || '').replace(/([a-z])([A-Z])/g, '$1 $2'))])) if (n.length > 2) out.push([n, t.name]);
  return out.sort((a, b) => b[0].length - a[0].length);
}

// A store by code, by name, by the start of its name, or with one slip in a
// longer word. Two stores that fit equally are no match: the person picks.
export function findStore(text, stores) {
  const named = exactStore(clean(text), stores); // "Guide Test Store" beside "Guide Test Store 2" (581.2)
  if (named) return named;
  const t = clean(low(text).replace(/\b(store|shop|branch|outlet|warehouse|location|godown)\b/g, ' '));
  if (!t) return null;
  const list = (stores || []).map(s => ({ s, code: low(s.code), name: low(s.name) }));
  const one = f => { const hit = list.filter(f); return hit.length === 1 ? hit[0].s : null; };
  const exact = list.find(x => x.code === t || x.name === t);
  if (exact) return exact.s;
  const words = t.split(' ');
  return one(x => x.name.startsWith(t) || x.code.startsWith(t))
    || one(x => words.every(w => x.name.split(/[\s/-]+/).includes(w) || x.code.split(/[\s/-]+/).includes(w)))
    || one(x => t.length >= 3 && x.name.includes(t))
    || (t.length >= 5 ? one(x => x.name.split(/[\s/-]+/).concat(x.name).some(w => Math.abs(w.length - t.length) < 2 && slips(w, t) === 1)) : null);
}

const UNIT = '(?:x|×|pcs?|pieces?|nos?|units?|qty|sets?|pairs?|boxe?s?)';
const RATE = '(?:@|\\bat\\b|\\brate\\b|\\bprice\\b|\\bfor\\b)\\s*(?:rs\\.?|inr|₹)?\\s*(\\d[\\d,]*(?:\\.\\d+)?)\\s*(?:/-|each|per (?:piece|pc|unit|item))?';
const num = s => Number(String(s).replace(/,/g, ''));

// Words that name no item: "stock", "all the goods", "some items" (581.2).
const NOTHING = /^(?:(?:some|few|more|half|the|of|my|our|all|any|stock|stocks|goods|items?|things?|products?|inventory|material|maal)(?:\s+|$))+$/i;

// "10 x SKU-1 at 250, 5 SKU-2" -> lines. "and" starts a new line only before a
// quantity, so an item called Salt and Pepper stays one item.
export function readLines(text) {
  // "2 pcs each of SKU-1, SKU-2": that many of each (581.2).
  const each = squash(text).match(new RegExp(`^(\\d+(?:\\.\\d+)?)\\s*(?:${UNIT}\\s+)?each\\s+(?:of\\s+)?(.+)$`, 'i'));
  if (each) return each[2].split(/\s*(?:,|;|&|\band\b)\s*/i).map(clean).filter(Boolean).map(item => ({ qty: num(each[1]), item, rate: '' }));
  const parts = squash(text).split(new RegExp(`\\s*(?:,|;|\\+|&|\\band\\b)\\s*(?=\\d+(?:\\.\\d+)?(?:\\s*${UNIT}\\b|\\s)\\s*(?:of\\s+)?[^\\s,]*[a-z])`, 'i'));
  const out = [];
  for (const raw of parts) {
    let p = clean(raw), rate = '';
    const r = p.match(new RegExp(`\\s*${RATE}\\s*$`, 'i'));
    if (r) { rate = num(r[1]); p = clean(p.slice(0, r.index)); }
    let m = p.match(new RegExp(`^(\\d+(?:\\.\\d+)?)\\s*(?:${UNIT}\\s+|${UNIT}$|\\s)\\s*(?:of\\s+)?(.*)$`, 'i'));
    if (m) { if (clean(m[2])) out.push({ qty: num(m[1]), item: clean(m[2]), rate }); continue; }
    m = p.match(new RegExp(`^(.+?)\\s*(?:\\bqty\\b|\\bx\\b|×|-\\s)\\s*(\\d+(?:\\.\\d+)?)\\s*${UNIT}?$`, 'i'));
    if (m) { out.push({ qty: num(m[2]), item: clean(m[1]), rate }); continue; }
    m = p.match(/^(\S*[\d/-]\S*)\s+(\d{1,5})$/); // "SKU-1 2": a code, then how many (581.2)
    if (m && /[a-z]/i.test(m[1])) { out.push({ qty: num(m[2]), item: m[1], rate }); continue; }
    if (/^\d{1,3}$/.test(p)) { out.push({ qty: num(p), item: '', rate }); continue; } // "order 5": how many, of what comes next (557.3)
    if (p && !NOTHING.test(p)) out.push({ qty: 0, item: p, rate });
  }
  return out;
}

// "All", "everything", "the whole stock", "all earrings" (579.1): what the store
// has now, never an item called "all". ALL is the words that say so.
const GOODS = '(?:stocks?|items?|products?|goods|inventory|skus?|articles?|pieces?|pcs|units?|things?|quantity|qty)';
export const ALL = new RegExp(`^(?:the\\s+)?(?:(half)(?:\\s+of)?|all|everything|every\\s+${GOODS}|(?:entire|whole|full|complete)\\s+${GOODS})(?=\\s|$)(?:\\s+(?:of|the|my|our|its|available|current|remaining|${GOODS})(?=\\s|$))*\\s*`, 'i');

/** { of } when all of something is meant: of is the words that narrow it, '' for everything. Else null. */
export function readAll(text) {
  const t = clean(text), m = t.match(ALL);
  if (m) return { of: clean(t.slice(m[0].length)), share: m[1] ? 0.5 : 1 };
  const end = t.match(new RegExp(`^(?!\\d+\\s)(.+?)\\s+all(?:\\s+${GOODS})?$`, 'i')); // "SKU-1 all"
  return end ? { of: clean(end[1]), share: 1 } : null;
}

// A store named exactly, by code or name; and the store a text starts (or ends)
// with, and what is left: "Guide Test Store 2 SKU-1" -> Guide Test Store, "2 SKU-1".
export const exactStore = (text, stores) => (stores || []).find(s => [s.code, s.name].some(v => low(v) === low(text))) || null;
function storeAt(text, stores, end = false) {
  const w = squash(text).split(' '), out = [];
  for (let n = w.length; n >= 1; n--) {
    const s = exactStore((end ? w.slice(w.length - n) : w.slice(0, n)).join(' '), stores);
    if (s) out.push({ store: s, rest: (end ? w.slice(0, w.length - n) : w.slice(n)).join(' ') });
  }
  // Of "Guide Test Store 2 SKU-1", the reading whose rest starts with how many.
  return out.find(x => !x.rest || /^\d/.test(x.rest) || ALL.test(x.rest)) || out[0] || null;
}

/** The stock lines ({ sku, name }) those words mean: the one with that code, else every one holding them as whole words - "rings" is not "earrings". */
export function pickAll(rows, of) {
  const t = low(of), one = rows.filter(r => low(r.sku) === t);
  if (!t || one.length) return t ? one : rows;
  const res = t.split(' ').map(w => new RegExp(`(?:^|[^a-z0-9])(?:${[...new Set([w, w.replace(/(?<=\w{3})s$/, ''), w.replace(/(?<=\w{3})es$/, '')])].map(esc).join('|')})(?:e?s)?(?![a-z0-9])`));
  return rows.filter(r => res.every(re => re.test(low(`${r.sku} ${r.name || ''}`))));
}

// Cuts "<main> from X to Y for Z" into its parts. A part counts only where
// `take` says its words are that thing (a known store), else it stays text.
function cut(text, preps, take) {
  const found = {};
  let rest = text;
  const re = new RegExp(`\\b(${preps.join('|')})\\s+(?!\\d+(?:\\.\\d+)?(?:\\s|,|$)|rs\\b|₹)`, 'gi');
  const at = [...text.matchAll(re)].map(m => ({ i: m.index, prep: m[1].toLowerCase(), v: m.index + m[0].length }));
  for (let k = at.length - 1; k >= 0; k--) {
    const end = k + 1 < at.length && at[k + 1].used ? at[k + 1].i : rest.length;
    const value = clean(text.slice(at[k].v, Math.min(end, rest.length)));
    const got = value && !found[at[k].prep] && take(at[k].prep, value);
    if (!got) continue;
    // What follows a quantity again ("from Acme 5 SKU-2") is not part of the name.
    found[at[k].prep] = got;
    at[k].used = true;
    rest = rest.slice(0, at[k].i) + (rest.length > end ? rest.slice(end) : '');
  }
  return { found, rest: clean(rest) };
}

function readRecord(type, text) {
  const out = { job: 'new', doctype: type, fields: {} };
  let t = text;
  const grab = (key, re, norm = x => x) => { const m = t.match(re); if (m) { out.fields[key] = norm(m[1] || m[0]); t = squash(t.replace(m[0], ' ')); } };
  grab('gstin', /(?:gst(?:in)?(?: no\.?| number)?[\s:]*)?\b(\d{2}[A-Z]{5}\d{4}[A-Z][A-Z\d]Z[A-Z\d])\b/i, s => s.toUpperCase());
  grab('email', /(?:e-?mail(?: id)?[\s:]*)?([^\s@,]+@[^\s@,]+\.[^\s@,]+)/i);
  grab('phone', /(?:(?:phone|mobile|contact|number|no\.?|ph\.?|mob\.?)[\s:]*)*((?:\+?91[\s-]?)?[6-9]\d{4}[\s-]?\d{5})\b/i, s => s.replace(/[\s-]/g, '').replace(/^\+?91(?=\d{10}$)/, ''));
  if (type === 'Item') grab('price', new RegExp(`\\b(?:mrp|price|rate|at|@)\\s*(?:rs\\.?|₹)?\\s*(\\d[\\d,]*(?:\\.\\d+)?)`, 'i'), num);
  const name = clean(t.replace(/^(?:named?|called|as|-|:)\s+/i, '').replace(/\b(?:with|having)\s*$/i, ''));
  if (name) out.fields.name = name;
  return out;
}

// The record word and the number after it: "po 42", "GRN/HO/26-27/00007".
export function readDoc(text, known) {
  const t = clean(text);
  const full = t.match(/(?:^|\s)([A-Za-z]{2,6}(?:[/-][A-Za-z0-9]+){1,5})(?=\s|$)/);
  // The word with a number beside it is the one meant: "PO 42 to vendor".
  let bare = null;
  for (const [word, doctype] of wordList(DOC_WORDS, known?.types)) {
    // "the last bill", "my latest PO": the newest one (581.2).
    const last = t.match(new RegExp(`(?:^|\\s)(?:the\\s+|my\\s+)?(?:last|latest|newest|most recent|previous)\\s+${esc(word)}\\b`, 'i'));
    if (last) return { doctype, ref: 'last', extra: clean(t.replace(last[0], ' ')), before: clean(t.slice(0, last.index)) };
    const m = t.match(new RegExp(`(?:^|\\b)${esc(word)}s?\\b\\s*(?:no\\.?|number|num|#)?\\s*[:#]?\\s*([A-Za-z0-9][A-Za-z0-9/._-]*)?`, 'i'));
    if (!m) continue;
    const ref = full && /\d/.test(full[1]) ? full[1] : m[1] && /\d/.test(m[1]) ? m[1] : '';
    const extra = clean(t.replace(m[0], ' ').replace(full ? full[1] : '', ' '));
    const hit = { doctype, ref, extra, before: clean(t.slice(0, m.index)) };
    if (ref) return hit;
    bare = bare || hit;
  }
  if (bare) return bare;
  return full && /\d/.test(full[1]) ? { doctype: '', ref: full[1], extra: clean(t.replace(full[1], ' ')), before: clean(t.slice(0, full.index)) } : null;
}

// --- Dates -------------------------------------------------------------------

const MONTHS = ['jan', 'feb', 'mar', 'apr', 'may', 'jun', 'jul', 'aug', 'sep', 'oct', 'nov', 'dec'];
const MON = `(?:${MONTHS.join('|')})[a-z]*`;
const iso = d => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
const day = s => { const [y, m, d] = s.split('-').map(Number); return new Date(y, m - 1, d); };
const plus = (d, n) => new Date(d.getFullYear(), d.getMonth(), d.getDate() + n);
const real = (y, m, d) => { const x = new Date(y, m - 1, d); return x.getMonth() === m - 1 && x.getDate() === d ? iso(x) : ''; };

/** One date as typed (day first), or ''. today is YYYY-MM-DD. */
export function readDate(text, today) {
  const t = low(text), now = day(today);
  const near = { today: 0, yesterday: -1, tomorrow: 1 };
  if (t in near) return iso(plus(now, near[t]));
  let m = t.match(/^(\d{4})-(\d{1,2})-(\d{1,2})$/);
  if (m) return real(+m[1], +m[2], +m[3]);
  m = t.match(/^(\d{1,2})[/.-](\d{1,2})(?:[/.-](\d{2}|\d{4}))?$/);
  if (m) return real(m[3] ? +m[3] + (m[3].length === 2 ? 2000 : 0) : now.getFullYear(), +m[2], +m[1]);
  m = t.match(new RegExp(`^(\\d{1,2})(?:st|nd|rd|th)?\\s*(${MON})\\.?,?\\s*(\\d{4})?$`)) || (x => x && [x[0], x[2], x[1], x[3]])(t.match(new RegExp(`^(${MON})\\.?\\s*(\\d{1,2})(?:st|nd|rd|th)?,?\\s*(\\d{4})?$`)));
  return m ? real(m[3] ? +m[3] : now.getFullYear(), MONTHS.indexOf(m[2].slice(0, 3)) + 1, +m[1]) : '';
}

/** The dates a sentence names: { from, to, rest }, or null. A year runs April to March. */
export function readPeriod(text, today) {
  const now = day(today), t = squash(text);
  const fy = now.getMonth() >= 3 ? now.getFullYear() : now.getFullYear() - 1;
  const month = (y, m) => [new Date(y, m, 1), new Date(y, m + 1, 0)];
  const monday = plus(now, -((now.getDay() + 6) % 7));
  const q = Math.floor(now.getMonth() / 3) * 3;
  const D = `(?:\\d{4}-\\d{1,2}-\\d{1,2}|\\d{1,2}[/.-]\\d{1,2}(?:[/.-]\\d{2,4})?|\\d{1,2}(?:st|nd|rd|th)?\\s*${MON}(?:,?\\s*\\d{4})?|${MON}\\s+\\d{1,2}(?:st|nd|rd|th)?(?:,?\\s*\\d{4})?|today|yesterday)`;
  const tries = [
    [new RegExp(`(?:\\b(?:from|between)\\s+|\\b)(${D})\\s+(?:to|till|until|and|-)\\s+(${D})`, 'i'), m => [readDate(m[1], today), readDate(m[2], today)]],
    [new RegExp(`\\bsince\\s+(${D})`, 'i'), m => [readDate(m[1], today), today]],
    [/\b(?:for |in |of )?(?:the )?(?:last|past)\s+(\d{1,3})\s+(day|week|month)s?\b/i, m => [/month/i.test(m[2]) ? new Date(now.getFullYear(), now.getMonth() - m[1], now.getDate()) : plus(now, 1 - m[1] * (/week/i.test(m[2]) ? 7 : 1)), now]],
    [/\b(?:for |in |of )?(this|last)\s+week\b/i, m => (/this/i.test(m[1]) ? [monday, now] : [plus(monday, -7), plus(monday, -1)])],
    [/\b(?:for |in |of )?(this|last)\s+month\b/i, m => (/this/i.test(m[1]) ? [month(now.getFullYear(), now.getMonth())[0], now] : month(now.getFullYear(), now.getMonth() - 1))],
    [/\b(?:for |in |of )?(this|last)\s+quarter\b/i, m => (/this/i.test(m[1]) ? [new Date(now.getFullYear(), q, 1), now] : [new Date(now.getFullYear(), q - 3, 1), new Date(now.getFullYear(), q, 0)])],
    [/\b(?:for |in |of )?(this|last)\s+(?:financial\s+|fiscal\s+)?(?:year|fy)\b/i, m => (/this/i.test(m[1]) ? [new Date(fy, 3, 1), now] : [new Date(fy - 1, 3, 1), new Date(fy, 2, 31)])],
    [new RegExp(`\\b(?:on|for)?\\s*(${D})(?=\\s|$)`, 'i'), m => { const d = readDate(m[1], today); return [d, d]; }],
    [new RegExp(`\\b(?:for|in|of)?\\s*\\b(${MON})\\b\\s*(\\d{4})?`, 'i'), m => {
      const i = MONTHS.indexOf(m[1].slice(0, 3).toLowerCase());
      if (!/^(?:january|february|march|april|may|june|july|august|september|october|november|december|jan|feb|mar|apr|jun|jul|aug|sept?|oct|nov|dec)$/i.test(m[1]) || (i === 4 && !m[2] && !/\b(?:for|in|of)\s+may\b/i.test(m[0]))) return null;
      return month(m[2] ? +m[2] : i > now.getMonth() ? now.getFullYear() - 1 : now.getFullYear(), i);
    }],
  ];
  for (const [re, f] of tries) {
    const m = t.match(re), r = m && f(m);
    if (!r || !r[0] || !r[1]) continue;
    const [from, to] = r.map(x => (typeof x === 'string' ? x : iso(x)));
    return { from, to, rest: clean(t.replace(m[0], ' ').replace(/\b(?:for|in|of|from|on)\s*$/i, '')) };
  }
  return null;
}

// --- The fields of any record ---------------------------------------------------

// Words people type for a field, beside its own label.
const FIELD_WORDS = { phone: ['mobile', 'contact', 'phone number', 'mobile number', 'contact number'], mobile: ['phone', 'phone number', 'mobile number'], mrp: ['price', 'selling price'], selling_price: ['price', 'sale price'],
  email: ['mail', 'e-mail', 'email id'], gstin: ['gst', 'gst number', 'gst no'], qty: ['quantity'], remarks: ['note', 'notes', 'remark', 'comment'], credit_limit: ['limit'], payment_terms: ['terms'], joining_date: ['joining', 'joined'], status: ['state'] };

/** The names a field answers to, longest first. field = { name, label }. */
export function fieldNames(field) {
  const own = [low(String(field.label || '').replace(/\([^)]*\)/g, ' ').replace(/[*:]+/g, ' ')), low(String(field.name || '').replace(/_/g, ' '))];
  return [...new Set(own.concat(FIELD_WORDS[field.name] || []))].filter(n => n.length > 1).sort((a, b) => b.length - a.length);
}

/** One field by what was typed for it, or null. */
export function findField(text, fields) {
  const t = clean(low(text)).replace(/^(?:the|its|his|her)\s+/, '');
  return (fields || []).find(f => fieldNames(f).includes(t)) || (t.length > 3 ? (x => (x.length === 1 ? x[0] : null))((fields || []).filter(f => fieldNames(f)[0]?.startsWith(t))) : null) || null;
}

/** A typed value as this field stores it; undefined when it does not fit. */
export function fieldValue(field, text, today) {
  const t = clean(text), type = low(field.type);
  if (/^check|bool/.test(type)) return /^(?:yes|on|true|1|y)$/i.test(t) ? true : /^(?:no|off|false|0|n)$/i.test(t) ? false : undefined;
  if (/^select/.test(type) && (field.options || []).length) {
    const hits = o => field.options.filter(x => o(low(x)));
    const exact = hits(x => x === low(t)), start = hits(x => x.startsWith(low(t)));
    return exact[0] ?? (start.length === 1 ? start[0] : undefined);
  }
  if (/^date/.test(type)) return readDate(t, today) || undefined;
  if (/^(?:int|float|currency|number|percent|decimal)/.test(type)) { const m = t.match(/^(?:rs\.?|inr|₹)?\s*(-?\d[\d,]*(?:\.\d+)?)\s*(?:%|\/-)?$/i); return m ? num(m[1]) : undefined; }
  return t || undefined;
}

/** "Ravi department Sales salary 20000" -> { values: { department, salary }, rest: 'Ravi' }. */
export function readFields(text, fields, today) {
  const t = squash(text), at = [];
  for (const f of fields || []) {
    for (const n of fieldNames(f)) {
      const m = t.match(new RegExp(`(?:^|[\\s,;])(?:with |and |having )?(${esc(n)})\\s*(?:is|=|:|as)?\\s+(?=\\S)`, 'i'));
      if (!m) continue;
      at.push({ f, i: m.index, v: m.index + m[0].length, n: n.length });
      break;
    }
  }
  // A longer name wins where two start in the same words.
  at.sort((a, b) => a.i - b.i || b.n - a.n);
  const use = at.filter((x, k) => !at.slice(0, k).some(y => x.i < y.v));
  const values = {}, missed = [];
  let rest = use.length ? t.slice(0, use[0].i) : t;
  use.forEach((x, k) => {
    const raw = t.slice(x.v, use[k + 1] ? use[k + 1].i : t.length), cutAt = raw.search(/[,;](?!\d{3}\b)/);
    const said = clean((cutAt < 0 ? raw : raw.slice(0, cutAt)).replace(/\s+(?:and|with)\s*$/i, ''));
    const v = fieldValue(x.f, said, today);
    if (v === undefined) missed.push({ field: x.f, said }); else values[x.f.name] = v;
    if (cutAt >= 0) rest += ' ' + raw.slice(cutAt + 1);
  });
  return { values, missed, rest: clean(rest) };
}

// --- Several jobs in one sentence ------------------------------------------------

const DO = 'print|reprint|open|approve|receive|submit|cancel|close|make|create|order|move|transfer|send|run|export|email|show|post|pay|set|change|copy|delete|block|release|dispatch|pack|mark|turn|generate|share|match|complete|start';
/** "receive PO 42 then print stickers" -> the jobs in order. */
export function readSteps(input) {
  const parts = String(input || '').split(/\s*(?:;|\n|,?\s*\b(?:and\s+)?then\b|,?\s*\b(?:and\s+)?after that\b)[\s,]*/i).map(squash).filter(Boolean);
  const out = [];
  for (const p of parts) {
    // A name may hold "and Print"; a new record's line is cut only at "then".
    if (/^(?:please\s+)?(?:new|add|create|register)\s+(?:an?\s+)?(?:customer|client|vendor|supplier|item|product|employee)\b/i.test(p)) { out.push(p); continue; }
    out.push(...p.split(new RegExp(`\\s*(?:,\\s*(?:and\\s+)?|\\s+and\\s+)(?=(?:${DO})\\b)`, 'i')).map(squash).filter(Boolean));
  }
  return out.slice(0, 8);
}

// --- Changes, settings and actions ---------------------------------------------

const ON = /^(?:on|yes|true|enabled?)$/i, OFF = /^(?:off|no|false|disabled?)$/i;

function readChange(text, known) {
  const types = wordList(MASTER_WORDS.concat(DOC_WORDS), known.types);
  // "<type> <which one>" inside t: the words before it, and after it.
  const typed = t => {
    for (const [word, doctype] of types) {
      const m = t.match(new RegExp(`(?:^|\\s)(?:(?:of|for|in|on)\\s+)?(?:the\\s+)?${esc(word)}\\s+(?=\\S)`, 'i'));
      if (!m) continue;
      const w = m[0].replace(/^\s*(?:(?:of|for|in|on)\s+)?(?:the\s+)?/i, ''), after = clean(t.slice(m.index + m[0].length));
      // 581.2: "Batch C UI check item" - a type word with a capital may be the start of a name.
      return { doctype, before: clean(t.slice(0, m.index)), after, ...(/^[A-Z][a-z]/.test(w) ? { whole: clean(w + after) } : {}) };
    }
    return null;
  };
  let m = text.match(/^(?:turn|switch)\s+(on|off)\s+(.+)$/i) || (x => x && [x[0], x[2], x[1]])(text.match(/^(?:(?:turn|switch|set)\s+)(.+?)\s+(?:to\s+)?(on|off)$/i));
  if (m) return { job: 'setting', q: clean(m[2]), value: ON.test(m[1]) ? 'true' : 'false' };
  m = text.match(/^(enable|disable|activate|deactivate)\s+(.+)$/i);
  if (m) {
    const t = typed(m[2]);
    if (t && !t.before && t.after) return { job: 'change', doctype: t.doctype, target: t.after, field: 'status', value: /^(?:enable|activate)$/i.test(m[1]) ? 'Active' : 'Inactive' };
    return { job: 'setting', q: clean(m[2]), value: /^(?:enable|activate)$/i.test(m[1]) ? 'true' : 'false' };
  }
  m = text.match(/^rename\s+(.+?)\s+(?:to|as)\s+(.+)$/i);
  if (m) { const t = typed(m[1]); return { job: 'change', doctype: t && !t.before ? t.doctype : '', target: t && !t.before ? t.after : clean(m[1]), field: 'name', value: clean(m[2]) }; }
  m = text.match(/^(?:mark|make)\s+(.+?)\s+(?:as\s+)?(inactive|active|blocked|closed|open|disabled|discontinued|on hold|paid|completed?|done)$/i);
  if (m) { const t = typed(m[1]); if (t && !t.before) return { job: 'change', doctype: t.doctype, target: t.after, field: 'status', value: clean(m[2]) }; }
  // "to Asha" is the value; "as" or "to" inside a word never is (581.2: "Asha" became "ha").
  m = text.match(/^(?:change|set|update|edit|correct|modify|fix|increase|decrease|raise|reduce)\s+(.+)\s+(?:(?:to|as)\s+|=\s*)(.+)$/i)
    // "set mrp of SKU-1 500": the number at the end is the value.
    || text.match(/^(?:change|set|update|edit|correct|modify|fix)\s+(.+?\s+(?:of|for)\s+.+?)\s+((?:rs\.?\s*|₹\s*)?\d[\d,]*(?:\.\d+)?)$/i);
  if (!m) {
    // "change price of item Kurta": which field of which record, the value still to type.
    const b = text.match(/^(?:change|update|edit|correct|modify|fix)\s+(?:the\s+)?(.+?)\s+(?:of|for)\s+(.+)$/i), t = b && typed(b[2]);
    return b && t && !t.before ? { job: 'change', doctype: t.doctype, target: t.after, field: clean(b[1]), value: '' } : null;
  }
  const left = clean(m[1]), value = clean(m[2]), t = typed(left);
  if (t) return { job: 'change', doctype: t.doctype, target: t.after, field: t.before, value, ...(t.whole ? { whole: t.whole } : {}) };
  const of = left.match(/^(.+?)\s+(?:of|for)\s+(.+)$/i);
  return of ? { job: 'change', doctype: '', target: clean(of[2]), field: clean(of[1]), value, q: left } : { job: 'setting', q: left, value: ON.test(value) ? 'true' : OFF.test(value) ? 'false' : value };
}

// Anything done to one record: "cancel PO 42", "delete customer Ravi Kumar".
const ACT = /^(?:submit|cancel|void|close|reopen|re-open|post|unpost|reverse|release|hold|unhold|delete|remove|copy|duplicate|amend|edit|change|pay|settle|match|dispatch|send|ship|pack|pick|complete|finish|start|block|unblock|email|whatsapp|share|convert|refund|return|accept|allocate|execute|generate|merge|lock|unlock|reset|recall|assign|issue|upload|export|download|view|process|collect|write off|short[ -]?close|apply|schedule|publish|unpublish|archive|restore|confirm|record|add|use|redeem|calculate|run)\b/i;
/** Starts like something to do, not something to ask. */
export const isAction = text => {
  const t = clean(squash(text).replace(POLITE, ''));
  return ACT.test(t) || /^(?:new|create|make|set|turn|count|import|backup|back up|give|clear|connect|test|sync|refresh|preview|approve|reject|print|receive|sign|log|stop|check|save|open|move|mark|update|bulk|scan|retry|rebuild|recalculate|revalue|reconcile|invite)\b/i.test(t);
};
function readAct(text, known) {
  const d = readDoc(text, known);
  if (d && d.ref && d.before && ACT.test(d.before)) return { job: 'act', verb: clean(d.before.replace(/\s+(?:the|this|for|of|against|on|from)$/i, '')), doctype: d.doctype, ref: d.ref };
  const m = text.match(ACT);
  if (!m) return null;
  for (const [word, doctype] of wordList(MASTER_WORDS, known.types)) {
    const x = text.match(new RegExp(`^(\\S+(?:\\s\\S+)?)\\s+(?:the\\s+)?${esc(word)}\\s+(\\S.*)$`, 'i'));
    if (x && ACT.test(x[1]) && !wordList(MASTER_WORDS, known.types).some(([w]) => low(x[1]).endsWith(' ' + w))) return { job: 'act', verb: clean(x[1]), doctype, name: clean(x[2]) };
  }
  return null;
}

// Words people use for a place, a report or a choice, read as that (581.2).
const SAYS = [
  [/^(?:hi|hello|hey there|namaste|good (?:morning|afternoon|evening))[\s!.]*$/i, () => ({ job: 'hello' })],
  [/^(?:thanks?(?: you| a lot)?|thank u|thx|ty|great|nice|good|ok(?:ay)?|cool|done|fine)[\s!.]*$/i, () => ({ job: 'thanks' })],
  [/^(?:open|start|begin)\s+(?:the\s+|a\s+|my\s+)?(?:till|counter|shift|session|register|cash drawer)$/i, () => ({ job: 'screen', q: 'open session' })],
  [/^(?:close|end|shut)\s+(?:the\s+|my\s+)?(?:till|counter|shift|register|cash drawer)$/i, () => ({ job: 'screen', q: 'close session' })],
  [/^(?:stock\s*take|stock\s*taking|physical (?:stock|count|verification)|stock (?:count|audit|verification))$/i, () => ({ job: 'screen', q: 'cycle count' })],
  [/^(?:who(?:'s| is| are)\s+)?(?:absent|present|late|on leave)(?:\s+today)?$/i, () => ({ job: 'screen', q: 'attendance' })],
  [/^(?:cash (?:in hand|at hand|balance|book|in the till)|how much cash(?: do (?:i|we) have)?)$/i, () => ({ job: 'report', q: 'cash book', out: '' })],
  [/^(?:bank (?:balance|book)|money in (?:the )?bank)$/i, () => ({ job: 'report', q: 'bank book', out: '' })],
  [/^(?:(?:cash|money|payments?) (?:collected|received|taken)|collections?|(?:tender|payment mode)[- ]?wise(?: sales)?)\b(.*)$/i, m => ({ job: 'report', q: clean(`tender wise sales ${m[1]}`), out: '' })],
  [/^(?:negative stock|why is (?:the |my )?stock (?:negative|in minus)|stock (?:is )?(?:in )?minus)\b.*$/i, () => ({ job: 'report', q: 'negative stock exception', out: '' })],
  [/^(?:(?:unpaid|pending|due|outstanding) (?:bills?|invoices?|payments?|amounts?)|dues|pending dues)$/i, () => ({ job: 'whose' })],
  [/^(?:(?:hold|held|parked|saved) (?:bills?|carts?)|(?:new |an? )?exchange)$/i, () => ({ job: 'screen', q: 'POS Billing' })],
  [/^(?:ship|book courier for|dispatch) (?:the |an? |web |online )?orders?$/i, () => ({ job: 'screen', q: 'ship orders' })],
  [/^(?:pending|open|incoming|outstanding|all) (?:stock )?transfers?$/i, () => ({ job: 'open', doctype: 'TransferOrder', ref: '' })],
  [/^(?:change|update|upload|set|add|put|replace)\s+(?:the\s+|our\s+|my\s+|company\s+|shop\s+|store\s+)*(?:logo|letterhead|brand(?:ing)?(?: colou?rs?)?)$/i, () => ({ job: 'screen', q: 'company branding' })],
  // Pay is kept on payslips, not on the employee.
  [/^(?:salary|pay|wages?|payslips?|salary slips?)\s+(?:of|for)\s+(.+?)\??$/i, m => ({ job: 'screen', q: `payslip ${clean(m[1])}`, ask: m[0] })],
  [/^(?:what(?:'s| is)|anything)\s+(?:waiting|pending|left)\s+(?:for|on|with)\s+me$|^my (?:approvals|pending approvals)$|^(?:anything|what)(?: do i have)? to approve$/i, () => ({ job: 'approve', doctype: '', ref: '' })],
];
// Who the money is owed by or to (581.2): "how much do I owe Acme", "balance of Ravi".
function readParty(text) {
  const kind = t => { const m = t.match(/^(?:the\s+)?(vendor|supplier|customer|client|party)\s+(.+)$/i); return m ? { side: /^(?:vendor|supplier)$/i.test(m[1]) ? 'vendor' : 'customer', name: clean(m[2]) } : { side: '', name: clean(t) }; };
  const AMT = '(?:rs\\.?\\s*|₹\\s*|inr\\s*)?(\\d[\\d,]*(?:\\.\\d+)?)(?:\\s*(?:rs|rupees|/-))?';
  let m = text.match(/^how much (?:do|did|should) (?:i|we) (?:owe|pay|have to pay)(?: to)? (.+?)\??$/i);
  if (m) return { job: 'party', ...kind(m[1]), side: 'vendor' };
  m = text.match(/^how much (?:does|do|did|should) (.+?) (?:owe|pay|have to pay)(?: me| us)?\??$/i);
  if (m) return { job: 'party', ...kind(m[1]), side: 'customer' };
  m = text.match(new RegExp(`^(?:pay|make (?:a )?payment of)\\s+${AMT}\\s+to\\s+(.+)$`, 'i'));
  if (m) return { job: 'party', ...kind(m[2]), side: 'vendor', pay: num(m[1]) };
  m = text.match(new RegExp(`^(?:pay|make (?:a )?payment(?: of)?(?:\\s+${AMT})?(?: to)?)\\s+(?:to\\s+)?(.+?)(?:\\s+${AMT})?$`, 'i'));
  if (m && !/^\d/.test(m[2])) return { job: 'party', ...kind(m[2]), side: 'vendor', pay: num(m[1] || m[3] || 0) };
  m = text.match(new RegExp(`^(?:record|take|receive|received|got|collect|collected|enter)\\s+(?:a\\s+)?(?:payment|money|amount|cash|receipt)\\s+(?:of\\s+)?${AMT}\\s+(?:from|by)\\s+(.+)$`, 'i'))
    || text.match(new RegExp(`^(?:received|got|collected)\\s+${AMT}\\s+(?:from|by)\\s+(.+)$`, 'i'));
  if (m) return { job: 'party', ...kind(m[2]), side: 'customer', pay: num(m[1]) };
  m = text.match(/^(?:what(?:'s| is)\s+)?(?:the\s+)?(?:balance|outstanding|dues?|pending amount|ledger|statement|account|khata)\s+(?:of|for|with|from)\s+(.+?)\??$/i)
    || text.match(/^(.+?)(?:'s)?\s+(?:balance|outstanding|dues|ledger|statement|khata)\??$/i);
  if (m && !/^(?:vendors?|suppliers?|customers?|clients?|party|parties|bank|cash|trial|opening|closing|stock|leave|loyalty|points?|gift cards?|my|our|total|all)$/i.test(m[1])) return { job: 'party', ...kind(m[1]) };
  return null;
}
// One detail of one record (581.2): "price of SKU-1", "phone number of Ravi".
const TOLD = 'price|selling price|sale price|mrp|cost|cost price|purchase price|phone|phone number|mobile|mobile number|contact|contact number|address|email|email id|gst|gstin|gst number|gst no|hsn|hsn code|barcode|category|credit limit|city|pin ?code|pincode';
function readTell(text) {
  const m = text.match(new RegExp(`^(?:what(?:'s| is| are)\\s+)?(?:the\\s+)?(${TOLD})\\s+(?:of|for)\\s+(.+?)\\??$`, 'i'));
  return m && !/^goods sold\b/i.test(m[2]) ? { job: 'tell', field: low(m[1]), target: clean(m[2]) } : null;
}

/** What the person wants done. known = { stores: [{code, name}], types: [{name, label}] }. */
export function readJob(input, known = {}) {
  const text = clean(squash(input).replace(POLITE, ''));
  const whole = squash(input);
  if (!text) return { job: '' };
  const store = v => findStore(v, known.stores);

  let m0 = text.match(/^what (?:all |else )?can (?:i|you|we) do (?:on|in|with|at|for|from) (?:the )?(.+)$/i) || text.match(/^what(?:'s| is| are the buttons)? on (?:the )?(.+?) (?:screen|page)$/i);
  if (m0) return { job: 'about', q: clean(m0[1].replace(/\b(?:screen|page)$/i, '')) };
  m0 = text.match(/^(?:what(?:'s| is) )?(?:the )?status (?:of|for) (.+)$/i);
  if (m0) { const d = readDoc(m0[1], known); if (d && d.ref) return { job: 'open', doctype: d.doctype, ref: d.ref }; }

  if (/^(?:how (?:do|to|can|should)|where (?:do|can|should) i|explain|teach|show me how|steps (?:to|for)|what is (?:a|an|the)\b|what does)/i.test(text)) return { job: 'help', q: text };
  if (/^(?:help|what can you do|menu|jobs?)$/i.test(text)) return { job: '' };
  for (const [re, f] of SAYS) { const m = text.match(re); if (m) return f(m); }
  const said = readParty(text) || readTell(text);
  if (said) return said;
  // "what is GRN": a word explained, unless it asks about the business's own numbers.
  m0 = text.match(/^what(?:'s| is| are| does)\s+(?:an?\s+|the\s+)?([a-z][\w .-]{0,30}?)(?:\s+mean)?\??$/i);
  if (m0 && !/\b(?:my|our|we|us|i|today|yesterday|this|last|sales?|stock|profit|total|worth|balance|outstanding|pending|due|value|selling|sold|bought|cash|waiting)\b/i.test(m0[1])) return { job: 'help', q: text, or: true };
  // "all customers", "list of vendors", "item list": that list.
  m0 = text.match(/^(?:(?:show|see|view|open|get)\s+(?:me\s+)?)?(?:all|list of|the list of|every)\s+(?:the\s+)?(customers|clients|vendors|suppliers|items|products|employees|staff|stores|users|transfers|purchase orders|pos|grns|bills|invoices|coupons)$|^(customer|client|vendor|supplier|item|product|employee|staff|store|user)s?\s+list$/i);
  if (m0) return { job: 'screen', q: m0[1] || `${m0[2]}s`, ask: whole };
  // "show all items in HO", "check stock of SKU-1": the stock, as Ask answers it.
  m0 = text.match(/^(?:show|check|see|view|list|get|tell)(?:\s+me)?\s+(?:the\s+)?(?:all\s+)?(?:items?|products?|stock|inventory)\s+(?:(of|in|at|for)\s+)?(.+)$/i);
  if (m0) return { job: 'ask', q: `stock ${store(m0[2]) ? 'at' : 'of'} ${m0[2]}` };

  const verb = (re) => { const m = text.match(re); return m ? clean(text.slice(m[0].length)) : null; };

  let rest = verb(/^(?:approve|reject|send back|pending approvals?|approvals?)\b/i);
  if (rest !== null) { const d = readDoc(rest, known); return { job: 'approve', doctype: d?.doctype || '', ref: d?.ref || (/\d/.test(rest) ? rest : '') }; }

  if (/\b(?:stickers?|barcodes?|labels?|tags?)\b/i.test(text) && /^(?:print|make|generate|stickers?|barcodes?|labels?|tags?|new|create)\b/i.test(text)) {
    const body = clean(text.replace(/^(?:print|make|generate|new|create)\b/i, ' ').replace(/\b(?:stickers?|barcodes?|labels?|tags?)\b/gi, ' ').replace(/^\s*(?:for|of|from|on)\b/i, ' '));
    const d = readDoc(body, known);
    // 581.2: "print 5 stickers of SKU-1": an item, and how many of each.
    const it = !d?.doctype && clean(body.replace(/^(?:price|mrp)\b/i, '')).match(/^(?:(\d{1,3})\s*(?:copies|nos?|pcs?)?\s*(?:for|of)?\s*)?(.*)$/i);
    return { job: 'stickers', doctype: d?.doctype || '', ref: d?.ref || '', ...(it && it[2] ? { item: clean(it[2]), copies: it[1] ? Number(it[1]) : 0 } : {}) };
  }
  rest = verb(/^(?:re)?print\b/i);
  if (rest !== null) { const d = readDoc(rest, known); if (d) return { job: 'print', doctype: d.doctype, ref: d.ref }; }

  rest = verb(/^(?:receive|received|inward|take in|book in|(?:make|create|new|do|raise|add)(?: an?)? (?:grn|goods receipt(?: note)?)|grn|goods receipt)\b/i);
  if (rest !== null) {
    // "Receive 5 from HO" has no PO: the receipt opens for it to be picked.
    const d = readDoc(rest, known);
    // 581.2: a transfer is received on its own row; "receive transfers" lists the ones on the way.
    if (d && d.doctype === 'TransferOrder') return { job: 'receive', doctype: 'TransferOrder', ref: d.ref };
    if (/^(?:all\s+)?(?:the\s+)?(?:stock\s+)?transfers?\b/i.test(rest)) return { job: 'receive', doctype: 'TransferOrder', ref: '' };
    const bare = rest.match(/^(?:for |against |from |of )?#?(\d+)$/i);
    if (d?.ref || bare) return { job: 'receive', doctype: d?.doctype || (d?.ref && /[/-]/.test(d.ref) ? '' : 'PurchaseOrder'), ref: d?.ref || bare[1] }; // '': the number says which
    // "receive goods from Acme": what Acme's orders still have to come.
    const from = rest.match(/(?:^|\s)from\s+(.+)$/i);
    return { job: 'receive', doctype: 'PurchaseOrder', ref: '', vendorText: from && !store(from[1]) ? clean(from[1]) : '' };
  }

  // "HO to HSR transfer all", "from HO to HSR 2 SKU-1": the stores first (581.2).
  const lead = text.match(/^(?:from\s+)?(.+?)\s+to\s+(.+)$/i), la = lead && exactStore(lead[1], known.stores), lb = la && storeAt(lead[2], known.stores);
  if (lb && lb.store !== la) {
    const r = clean(lb.rest.replace(/^(?:(?:stock\s+)?(?:transfer|move|shift|send)\b\s*)/i, ''));
    return readJob(`transfer ${r} from ${la.code} to ${lb.store.code}`, known);
  }
  // "return all stock from HSR to HO": between two stores it is a transfer.
  const back = text.match(/^(?:return|send back|bring(?: back)?|take|give|issue|supply)\s+(.+)$/i);
  if (back) {
    const { found } = cut(back[1], ['from', 'to', 'into'], (_, v) => ({ store: store(v) }));
    if (found.from?.store && (found.to || found.into)?.store) return readJob(`transfer ${back[1]}`, known);
  }
  // Stock from one store to another.
  const move = text.match(/^(?:(?:make|create|new|raise|do|add)(?: an?)? )?(?:stock )?(?:transfer(?: order)?|move|shift|send|dispatch)\b/i);
  if (move) {
    const body = clean(text.slice(move[0].length).replace(/^\s*(?:of|for|with|stock)\b/i, ''));
    // "Send PO 42", "dispatch order 7": that document's own action.
    const named = /\b(?:send|dispatch|move)\b/i.test(move[0]) && readDoc(body, known);
    if (named && named.doctype && named.ref && !named.before && named.doctype !== 'TransferOrder') return { job: 'act', verb: clean(move[0]), doctype: named.doctype, ref: named.ref };
    const d = /^(?:order |no\.? |number |#)?\S*\d\S*$/i.test(body) && !/\s/.test(body) ? body : '';
    if (d) return { job: 'open', doctype: 'TransferOrder', ref: d.replace(/^#/, '') };
    let { found, rest: main } = cut(body, ['from', 'to', 'into'], (_, v) => ({ text: v, store: store(v) }));
    // "to Guide Test Store 2 SKU-1": the store, then the lines (581.2).
    for (const k of ['from', 'to', 'into']) {
      const f = found[k], at = f && !exactStore(f.text, known.stores) && storeAt(f.text, known.stores);
      if (at && at.rest) { found[k] = { text: at.store.name, store: at.store }; main = clean(`${main} ${at.rest}`); }
    }
    // "transfer all HO to HSR": a store at the end of the lines is where it leaves.
    const tail = !found.from && main && storeAt(main, known.stores, true);
    if (tail && tail.rest) { found.from = { text: tail.store.name, store: tail.store }; main = clean(tail.rest.replace(/\s+(?:in|at|of|from)$/i, '')); }
    const to = found.to || found.into, all = readAll(main);
    const at = all && !found.from && all.of.match(/^(.*?)\s*\b(?:in|at)\s+(.+)$/i); // "all the stock in HO"
    if (at && store(at[2])) { found.from = { text: at[2], store: store(at[2]) }; all.of = clean(at[1]); }
    return { job: 'transfer', from: found.from?.store || null, fromText: found.from?.text || '', to: to?.store || null, toText: to?.text || '', ...(all ? { all: true, of: all.of, share: all.share, lines: [] } : { lines: main ? readLines(main) : [] }) };
  }

  // "order all low stock items": what to reorder, as Ask works it out (581.2).
  const low0 = text.match(/^(?:(?:order|reorder|buy|purchase)\s+(?:all\s+|the\s+)?(?:low|short|out of|finished)(?:\s+stock)?(?:\s+(?:items?|products?|skus?))?|(?:what|which items?) (?:should|to|do) (?:i |we )?(?:order|reorder|buy))\b\s*(.*)$/i);
  if (low0) return { job: 'ask', q: clean(`what should I reorder ${low0[1]}`) };
  // Buying.
  const buy = text.match(/^(?:(?:make|create|new|raise|do|add|prepare|place)(?: an?)? (?:purchase order|po|order)|purchase order|po|order|reorder|buy|purchase)\b(?!\s*(?:return|requisition|bill|invoice))/i);
  const loose = !buy && /^\d/.test(text) && /\bfrom\b/i.test(text);
  if (buy || loose) {
    const body = clean((buy ? text.slice(buy[0].length) : text).replace(/^\s*(?:of|for|with)\s+(?=\d)/i, ''));
    const ref = body.match(/^(?:no\.? |number |#)?(\d+|\S*\/\S*\d)$/i);
    if (buy && ref && /\b(?:po|purchase order)$/i.test(buy[0])) return { job: 'open', doctype: 'PurchaseOrder', ref: ref[1] };
    const { found, rest: main } = cut(body, ['from', 'to', 'for', 'at', 'in', 'on'], (prep, v) =>
      prep === 'from' ? { text: v } : prep === 'on' || (prep === 'to' && !store(v)) ? (prep === 'to' ? { text: v, vendor: true } : null) : store(v) && { store: store(v) });
    const at = found.for || found.at || found.in || (found.to?.store ? found.to : null);
    let vendorText = found.from?.text || (found.to?.vendor ? found.to.text : ''), lines = main;
    // "po for Acme", "new po Acme": a PO's supplier said without "from" (581.2).
    const named = !vendorText && lines.match(/^(?:for|with)\s+(\D.*)$/i);
    if (named) { vendorText = clean(named[1]); lines = ''; } else if (!vendorText && buy && /\b(?:po|purchase order)$/i.test(buy[0]) && lines && !/\d/.test(lines)) { vendorText = lines; lines = ''; }
    return { job: 'po', vendorText, store: at?.store || null, lines: lines ? readLines(lines) : [] };
  }

  // Many records from a file: that type's Bulk Import.
  const file = text.match(/^(?:bulk )?(?:import|upload)\s+(?:all |my |the )*(.+?)(?:\s+(?:from|in|with|using|by|through)\s+(?:an? |my |the )*(?:excel|csv|xlsx|sheet|file|spreadsheet)\b.*)?$/i);
  const kind = file && wordList(MASTER_WORDS.concat(DOC_WORDS), known.types).find(([w]) => new RegExp(`^${esc(w)}s?$`, 'i').test(file[1]) || low(file[1]) === w.replace(/y$/, 'ies'));
  if (kind) return { job: 'import', doctype: kind[1] };

  const change = readChange(text, known);
  if (change) return change;

  // A report by name, with its dates and store (read by the page, which knows the reports).
  const rep = text.match(/^(?:(run|show|open|give|get|view|see|export|download|print|email)(?: me)?\s+)?(?:the\s+|an?\s+)?(.+?)\s+reports?\b(.*)$/i);
  if (rep && !/^(?:new|create|add|schedule|which|what)\b/i.test(text)) return { job: 'report', q: clean(`${rep[2]} ${rep[3]}`), out: /^(?:export|download|print|email)$/i.test(rep[1] || '') ? low(rep[1]) : '' };

  // A new record, or the New page of any record type.
  rest = verb(/^(?:new|add|create|make|raise|register|enter|start)\b(?:\s+(?:an?|the|new|one))*\b/i);
  if (rest !== null) {
    for (const [word, doctype] of wordList(MASTER_WORDS.concat(DOC_WORDS), known.types)) {
      const m = rest.match(new RegExp(`^${esc(word)}s?\\b`, 'i'));
      if (!m) continue;
      const tail = clean(rest.slice(m[0].length));
      return MASTER_WORDS.some(([d]) => d === doctype) ? { ...readRecord(doctype, tail), text: tail } : { job: 'new', doctype, fields: {}, text: tail };
    }
  }

  const act = readAct(text, known);
  if (act) return act;

  // Open a document, a record or a screen.
  rest = verb(/^(?:open|show(?: me)?|find|search(?: for)?|go to|goto|see|view|where is|check)\b/i);
  if (rest !== null && rest) {
    const d = readDoc(rest, known);
    if (d && d.ref) return { job: 'open', doctype: d.doctype, ref: d.ref };
    for (const [word, doctype] of wordList(MASTER_WORDS)) {
      const m = rest.match(new RegExp(`^${esc(word)}\\s+(.+)$`, 'i'));
      if (m) return { job: 'open', doctype, name: clean(m[1]) };
    }
    return { job: 'screen', q: rest, ask: whole };
  }
  // "customers in Mumbai" is that list, searched; "customers in March" is a question.
  const who = text.match(/^(?:customers|clients|vendors|suppliers|employees|staff)\s+(?:in|from|at|near|named|called)\s+(.+)$/i);
  if (who && !readPeriod(`in ${who[1]}`, known.today || new Date().toISOString().slice(0, 10))) return { job: 'screen', q: text, ask: whole };
  const d = readDoc(text, known);
  if (d && d.ref && !d.extra) return { job: 'open', doctype: d.doctype, ref: d.ref };
  return { job: 'ask', q: whole };
}
