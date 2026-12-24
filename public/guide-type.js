// Guide reads along as a job is typed, as a code editor does (items
// 557.1-557.3): what can come next at the caret, which command word was
// mistyped, and what is understood so far with what is still missing. By rules
// only: no AI model, no tokens, nothing sent anywhere. The business's own
// names come from `src`, which guide-box.js fills from the ERP with this
// person's rights. Pure functions, tested by guide-type.test.mjs.

const V = new URL(import.meta.url).search;
const [{ ALL, POLITE, DOC_WORDS, MASTER_WORDS, wordList, readJob, readSteps, findStore, findField, fieldNames, readPeriod }, { nearWord, slips, slack }, { words: oneForm }] = await Promise.all([
  import('./guide-read.js' + V), import('./guide-spell.js' + V), import('./guide-know.js' + V)]);

const low = s => String(s || '').replace(/\s+/g, ' ').trim().toLowerCase();
const esc = s => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');

// What a job starts with: the words, and what they are for.
export const STARTS = [
  ['order', 'goods from a supplier', 'PurchaseOrder'], ['receive', 'goods on an order', 'GRN'], ['move', 'stock between stores', 'TransferOrder'],
  ['new', 'customer, item, any record'], ['change', 'a detail or a setting'], ['open', 'a screen, document or record'], ['find', 'a record'],
  ['print', 'a document'], ['print stickers for', 'a receipt'], ['cancel', 'a document'], ['approve', 'what waits for you'], ['approvals', 'what waits for you'],
  ['submit', 'a document'], ['close', 'a document'], ['copy', 'a document'], ['delete', 'a record'], ['email', 'a document'], ['send', 'stock or a document'],
  ['run', 'a report or a button'], ['export', 'a report'], ['import', 'records from a file'], ['rename', 'a record'], ['mark', 'a record as…'],
  ['turn on', 'a setting'], ['turn off', 'a setting'], ['activate', 'a record'], ['deactivate', 'a record'],
  ['how do I', 'the steps'], ['what can I do on', 'a screen'],
];
// Other words a job can start with; corrected to, but not offered.
const ALSO = ('buy reorder purchase transfer shift dispatch create make add raise register enter start update edit correct modify set increase decrease reduce show search view see check '
  + 'reprint void reopen post reverse release hold remove duplicate amend pay settle match ship pack pick complete finish block unblock share convert refund return accept allocate generate '
  + 'merge lock unlock reset assign issue upload download process collect apply schedule publish archive restore confirm record calculate switch enable disable reject sales stock customers '
  + 'vendors suppliers items employees staff which what how who where when explain status please bulk').split(' ');
const PERIODS = ['today', 'yesterday', 'this week', 'last week', 'this month', 'last month', 'last 7 days', 'last 30 days', 'this quarter', 'last quarter', 'this year', 'last year'];
const LINKS = { from: 'supplier', for: 'store', at: 'price', and: 'another item', to: 'the new value', of: 'which record', as: 'what', then: 'another job' };
// Real words a connector is a slip of: changed only in a finished sentence that has no connector there.
const REAL = new Set(['form', 'fro', 'too', 'two', 'tow', 'four', 'far', 'fore', 'farm', 'firm', 'ten', 'them', 'than', 'the', 'land', 'band', 'hand', 'sand', 'an', 'any', 'or', 'on', 'off', 'if', 'fur', 'foe', 'bat', 'hat', 'cat', 'mat', 'ant']);
const COMMON = new Set(('a an the to for of in on at from with by and or my me i we us our you your it its is are was do does did all any this that these those new old no not last next first now then than '
  + 'over under between since until till each every everything entire whole some more most less least what which who when where how why please just only also both one two three four five six seven eight nine ten name named '
  + 'called number note price rate qty each date day week month year today yesterday tomorrow excel csv file sheet').split(' '));

const FIELD_BASE = ['phone', 'mobile', 'email', 'address', 'price', 'mrp', 'gstin', 'status', 'name', 'city', 'credit limit', 'payment terms'];

// Built once for each list of record types: it is read on every key.
const typeLists = new WeakMap(), NO_TYPES = [];
function typesOf(known) {
  const types = known.types || NO_TYPES;
  if (!typeLists.has(types)) typeLists.set(types, wordList(MASTER_WORDS.concat(DOC_WORDS), types));
  return typeLists.get(types);
}
const MASTER = new Set(MASTER_WORDS.map(([d]) => d));
const isMaster = (d, known) => MASTER.has(d) || !!(known.types || []).find(t => t.name === d)?.master;

// The last job of a sentence of several, and where it begins.
function stepStart(text) {
  let at = 0;
  for (const m of text.matchAll(/(?:;|\n|,?\s*\b(?:and\s+)?(?:then|after that)\b)[\s,]*/gi)) at = m.index + m[0].length;
  const rest = text.slice(at), polite = rest.match(POLITE);
  at += polite && polite[0].length < rest.length ? polite[0].length : rest.length - rest.trimStart().length;
  return at;
}

// "customer Ra" -> { type: 'Customer', at: 9 }: a record word with a space after it.
function typeAt(text, list) {
  const lead = text.match(/^(?:an?\s+|the\s+|my\s+)?/i)[0].length, t = text.slice(lead), l = t.toLowerCase();
  for (const [word, type] of list) {
    if (!l.startsWith(word)) continue;
    const m = t.slice(word.length).match(/^s?\s+(?:no\.?\s+|number\s+|#\s*)?/i);
    if (m) return { type, at: lead + word.length + m[0].length };
  }
  return null;
}

const ORDER = /^(?:(?:(?:make|create|new|raise|do|add|prepare|place)(?: an?| the)? )?(?:purchase order|po|order)|reorder|buy|purchase)\s+(?:for\s+(?=\d)|of\s+)?/i;
const MOVE = /^(?:(?:make|create|new|raise|do|add)(?: an?)? )?(?:stock )?(?:transfer(?: order)?|move|shift|send|dispatch)\s+(?:stock\s+)?/i;
const NEW = /^(?:new|add|create|make|raise|register|enter|start)\s+(?:an?\s+|the\s+)?(?:new\s+)?/i;
const CHANGE = /^(?:change|set|update|edit|correct|modify|fix|increase|decrease|raise|reduce)\s+(?:the\s+)?/i;
const ACT = /^(?:submit|cancel|void|close|reopen|post|unpost|reverse|release|hold|delete|remove|copy|duplicate|amend|pay|settle|match|ship|pack|pick|complete|finish|block|unblock|email|whatsapp|share|convert|accept|allocate|short[ -]?close|approve|reject|reprint|status of)\s+/i;
const OPEN = /^(?:open|show(?: me)?|find|search(?: for)?|go to|goto|view|see|where is|check)\s+/i;

// The items and places of an order or a move.
function linesSlot(body, base, moving, known) {
  const prep = /(?:^|\s)(from|to|into|for|at|in)\s+(?=[^\s\d₹@]|$)/gi, hits = [...body.matchAll(prep)].map(m => ({ word: m[1].toLowerCase(), v: m.index + m[0].length }));
  const used = new Set();
  for (let k = hits.length - 1; k >= 0; k--) {
    const { word, v } = hits[k], said = body.slice(v, k + 1 < hits.length ? hits[k + 1].v : body.length), last = k === hits.length - 1;
    const place = moving ? /^(?:from|to|into)$/.test(word) : word !== 'from';
    if (place && moving ? true : place ? !said.trim() || storeFits(last ? said : said.replace(/\s\S+\s*$/, ''), known) : word === 'from' && !moving) used.add(word === 'into' ? 'to' : /^(?:at|in)$/.test(word) ? 'for' : word);
    else if (place) continue;
    if (!last) continue;
    const links = (moving ? ['from', 'to'] : ['for']).filter(w => !used.has(w)).concat('then');
    return { want: [place ? 'store' : 'name'], type: place ? 'Location' : 'Vendor', at: base + v, links: said.trim() ? links : [] };
  }
  // The item being typed: after the last comma or "and", and after its quantity.
  const cut = [...body.matchAll(/(?:[,;+&]|\band\b)\s*(?=\d|$)/gi)].pop(), from = cut ? cut.index + cut[0].length : 0, seg = body.slice(from);
  if (/(?:@|\bat)\s*(?:rs\.?|₹)?\s*[\d.,]+\s*$/i.test(seg)) return { want: [], at: base + body.length, links: /\s$/.test(seg) ? (moving ? ['from', 'to'] : ['from', 'for']).filter(w => !used.has(w)).concat('and') : [] };
  // "all" is a quantity too (579.1): everything, or what comes next.
  const all = moving && seg.trimStart().match(ALL), allAt = all ? seg.length - seg.trimStart().length + all[0].length : 0;
  if (all && /\s$/.test(seg.slice(0, allAt)) && !seg.slice(allAt).trim()) return { want: [], type: 'Item', at: base + body.length, links: ['from', 'to'].filter(w => !used.has(w)) };
  const q = all ? seg.slice(0, allAt) : seg.match(/^\s*(?:\d+(?:\.\d+)?\s*(?:(?:x|×|pcs?|pieces?|nos?|units?|qty|sets?|pairs?|box(?:es)?)\s+)?(?:of\s+)?)?/i)[0];
  if (/^\s*\d+(?:\.\d+)?$/.test(seg)) return { want: [], at: base + body.length, links: [] }; // still the number
  const item = seg.slice(q.length);
  return { want: ['name'], type: 'Item', at: base + from + q.length, links: item.trim() ? (moving ? ['from', 'to'] : ['from', 'at', 'for']).filter(w => !used.has(w)).concat('and') : [] };
}
const storeFits = (said, known) => { const t = low(said); return !!findStore(said, known.stores) || (known.stores || []).some(s => low(s.name).includes(t) || low(s.code).startsWith(t)); };

/**
 * What can come next after `text`: { want, at, type, field, links }. want names
 * the lists to offer (start, type, name, doc, store, field, value, setting,
 * place, report, help, period, question), at is where the piece being typed
 * begins, links are the joining words that fit here.
 */
export function slotAt(text, known = {}) {
  const base = stepStart(text), s = text.slice(base), types = typesOf(known);
  const all = { at: base, links: [] };
  if (!/\S\s/.test(s)) return { ...all, want: ['start'] };
  const after = re => { const m = s.match(re); return m ? { t: s.slice(m[0].length), at: base + m[0].length } : null; };
  // A record word and then which one; before it, the record word itself.
  const which = ({ t, at }, want, kind, links = []) => {
    const d = typeAt(t, types);
    if (!d) return { want, kind, at, links: [], step: base };
    const said = t.slice(d.at);
    return { want: [isMaster(d.type, known) ? 'name' : 'doc'], type: d.type, at: at + d.at, links: said.trim() ? links : [], step: base };
  };

  let p = after(/^how\s+(?:do|to|can|should)\s+(?:i\s+|we\s+)?|^(?:explain|teach me|steps (?:to|for))\s+/i);
  if (p) return { want: ['help'], at: p.at, links: [], step: base };
  if (/^how\s+\S*$/i.test(s) || /^what\s+\S*$/i.test(s)) return { ...all, want: ['start', 'question'] };
  p = after(/^what can (?:i|you|we) do (?:on|in|with|at)\s+(?:the\s+)?/i);
  if (p) return { want: ['place'], kinds: ['Screen'], at: p.at, links: [], step: base };
  p = after(/^(?:turn|switch)\s+(?:on|off)\s+/i);
  if (p) return { want: ['setting'], at: p.at, links: [], step: base };
  if (/^(?:turn|switch)\s+\S*$/i.test(s)) return { ...all, want: ['start'], words: ['on', 'off'] };
  p = after(/^(?:(?:re)?print|make|generate)\s+(?:the\s+)?(?:stickers?|barcodes?|labels?|tags?)\s+(?:for\s+|of\s+)?/i);
  if (p) return which(p, ['type'], 'doc', ['then']);
  p = after(/^(?:re)?print\s+(?:the\s+)?/i);
  if (p) return which(p, ['type', 'report'], 'doc', ['then']);
  p = after(/^(?:receive|received|inward|take in|book in)\s+/i);
  if (p) {
    const d = typeAt(p.t, types);
    if (d) return which(p, ['type'], 'doc', ['then']);
    return { want: ['type', 'doc'], type: 'PurchaseOrder', kind: 'receive', at: p.at, links: [], step: base };
  }
  p = after(MOVE);
  if (p) {
    const d = /^(?:send|dispatch|move)\s/i.test(s) && typeAt(p.t, types);
    if (d && !isMaster(d.type, known)) return which(p, ['type'], 'doc', ['to', 'then']);
    return { step: base, ...linesSlot(p.t, p.at, true, known) };
  }
  p = after(ORDER);
  if (p && !/^(?:return|requisition|bill|invoice)\b/i.test(p.t)) {
    if (/^(?:po|purchase order)\s/i.test(s) && /^\S*$/.test(p.t)) return { want: ['doc'], type: 'PurchaseOrder', at: p.at, links: [], step: base };
    return { step: base, ...linesSlot(p.t, p.at, false, known) };
  }
  p = after(/^rename\s+/i);
  if (p) return /\s(?:to|as)\s/i.test(p.t) ? { want: [], at: text.length, links: [], step: base } : which(p, ['type'], 'master', ['to']);
  p = after(/^mark\s+/i);
  if (p) {
    const as = p.t.match(/\sas\s+(?=\S*$)/i), d = typeAt(p.t, types);
    if (as && d) return { want: ['value'], type: d.type, field: 'status', at: p.at + as.index + as[0].length, links: [], step: base };
    return which(p, ['type'], '', ['as']);
  }
  p = after(/^(?:activate|deactivate)\s+/i);
  if (p) return which(p, ['type'], 'master');
  p = after(/^(?:enable|disable)\s+/i);
  if (p) return which(p, ['setting', 'type'], 'master');
  p = after(CHANGE);
  if (p) return changeSlot(p, types, known, base, which);
  p = after(/^(?:bulk )?(?:import|upload)\s+(?:all |my |the )*/i);
  if (p) return { want: ['type'], kind: 'import', at: p.at, links: [], step: base };
  p = after(NEW);
  if (p) {
    const d = typeAt(p.t, types);
    if (!d) return { want: ['type'], kind: 'new', at: p.at, links: [], step: base };
    return newSlot(p.t.slice(d.at), p.at + d.at, d.type, known, base);
  }
  p = after(/^(?:run|export|download|schedule)\s+(?:the\s+)?/i);
  if (p) return periodSlot(p, ['report', 'button'], known, base, /^(?:export|download)/i.test(s) ? ['Report'] : ['Report', 'Button']);
  p = after(ACT);
  if (p) return which(p, ['type', 'button'], 'doc', ['then']);
  p = after(OPEN);
  if (p) { const r = which(p, ['place', 'type'], '', []); return r.want[0] === 'place' ? periodSlot(p, ['place', 'type'], known, base) : r; }
  const d = typeAt(s, types);
  if (d && !/s\s+$/i.test(s.slice(0, d.at)) && !/^(?:order|bill|invoice)\s/i.test(s)) return which({ t: s, at: base }, ['question'], '');
  return periodSlot({ t: s, at: base }, ['question', 'button', 'place'], known, base);
}

// "stock ledger last month for HSR": the name, then dates, then the store.
function periodSlot({ t, at }, want, known, base, kinds) {
  const m = [...t.matchAll(/\s(?:for|at|in)\s+(?=[^\s\d]*[^\d]*$)/gi)].pop();
  if (m && (known.stores || []).length) {
    const said = t.slice(m.index + m[0].length);
    if (!said.trim() || storeFits(said, known)) return { want: ['store', 'period'], type: 'Location', at: at + m.index + m[0].length, links: [], step: base };
  }
  return { want, kinds, at, links: [], step: base, period: /\S\s/.test(t), whole: t };
}

function changeSlot({ t, at }, types, known, base, which) {
  const to = [...t.matchAll(/\s(?:to|=)\s+/gi)].pop(), of = t.match(/^(.+?)\s+(?:of|for)\s+/i);
  const left = to ? t.slice(0, to.index) : t;
  if (to) {
    const d = of && of[0].length <= left.length ? typeAt(left.slice(of[0].length) + ' ', types) : typeAt(left + ' ', types);
    return { want: [d ? 'value' : 'setvalue'], type: d ? d.type : '', field: d && of ? of[1].trim() : '', setting: d ? '' : left.trim(), at: at + to.index + to[0].length, links: [], step: base };
  }
  if (of) return { ...which({ t: t.slice(of[0].length), at: at + of[0].length }, ['type'], 'master', ['to']), field: of[1].trim() };
  const d = typeAt(t, types);
  if (d) return which({ t, at }, ['type'], '', ['to']);
  const whole = FIELD_BASE.includes(low(t)) || (known.fieldWords || []).includes(low(t));
  return { want: ['field', 'type', 'setting'], kind: '', at, links: /\s$/.test(t) ? (whole ? ['of', 'to'] : ['to']) : [], step: base };
}

// "new customer Ravi phone 98..., city Mum": a box's name, or its value.
function newSlot(t, at, type, known, base) {
  const fields = known.fields?.(type) || [];
  let hit = null;
  for (const f of fields) for (const n of fieldNames(f)) {
    const m = [...t.matchAll(new RegExp(`(?:^|[\\s,;])${esc(n)}\\s+(?=[^,;]*$)`, 'gi'))].pop();
    if (m && (!hit || m.index + m[0].length > hit.v)) { hit = { f, v: m.index + m[0].length }; }
  }
  const said = hit ? t.slice(hit.v) : '';
  const choice = hit && (hit.f.link || (hit.f.options || []).length);
  // Its value is being typed: the first word of it, or the words of a choice.
  if (hit && (choice ? !/\S\s+$/.test(said) : !/\s/.test(said))) return { want: ['value'], type, field: hit.f.label || hit.f.name, at: at + hit.v, links: [], step: base };
  const word = t.search(/\S*$/);
  return { want: t.trim() && word > 0 ? ['field'] : [], type, making: true, at: at + word, links: [], step: base };
}

// --- What to offer --------------------------------------------------------------

// How a label fits what was typed: 0 it starts so, 1 a word in it does, 2 it
// holds it, 3 it would but for a slip, -1 not at all.
export function rank(label, typed) {
  const l = low(label), t = low(typed);
  if (!t || l.startsWith(t)) return 0;
  if (new RegExp(`[^a-z0-9]${esc(t)}`).test(l)) return 1;
  if (t.length >= 3 && l.includes(t)) return 2;
  const most = slack(t);
  if (!most) return -1;
  for (const part of [l, ...l.split(/[^a-z0-9]+/).slice(1)]) for (let n = t.length - 1; n <= t.length + 1; n++) if (part[0] === t[0] && part.length >= n && slips(t, part.slice(0, n), most) <= most) return 3;
  return -1;
}
const ranked = (rows, typed) => rows.map((r, i) => ({ ...r, r: r.r ?? rank(r.match || r.label, typed), i: r.i ?? i })).filter(r => r.r >= 0).sort((a, b) => a.r - b.r || a.g - b.g || a.i - b.i);

// A name goes in as its name when the reader takes it back whole, else as its code.
const NAME_BREAKS = /[,;+&@"“”]|\b(?:and|from|to|into|for|at|in|on|then|as|of|with|x|qty)\b|^\d+\s/i;
/** The text that stands for a record in a job: its name where that is safe. */
export const nameFor = (row, rows = []) => (!row.name || NAME_BREAKS.test(row.name) || rows.some(o => o !== row && low(o.name) === low(row.name)) ? String(row.code || row.name) : row.name);

/**
 * The words to offer at the end of `text`: { at, now, later }. now is ready at
 * once; later is a promise of the list with the business's own records in it,
 * or null. An item is { label, insert, hint, at, more }.
 */
export function complete(text, known, src) {
  const slot = slotAt(text, known), typed = text.slice(slot.at), bare = typed.trim();
  const lastAt = text.search(/\S*$/), last = text.slice(lastAt);
  const out = [], wait = [];
  const add = (g, rows, at = slot.at, said = typed) => out.push(...ranked(rows.map(r => ({ g, at, ...r })), said.trimStart()));
  const want = new Set(slot.want);
  // "stock ledger report ", "Trial Balance ": the name is whole, so what comes next is its dates or its store.
  const whole = slot.period && /\s$/.test(text) && (/\breports?\s+$/i.test(text) || (src.places?.(bare, slot.kinds || ['Screen', 'Report']) || []).some(p => low(p.label) === low(bare)));
  if (whole) { want.clear(); add(5, [{ label: 'for', insert: 'for ', hint: 'store', r: 1, at: text.length, more: true }]); }

  // Joining words ("from", "for"), matched on the word being typed only.
  if (slot.links.length && (last || slot.want.length < 1 || /\s$/.test(text))) {
    const rows = slot.links.map(w => ({ label: w, insert: `${w} `, hint: LINKS[w] && (w === 'to' && slot.type !== 'Customer' && /^(?:Item|Location)$/.test(slot.type || '') ? 'store' : w === 'from' && /^(?:move|transfer|shift|send)/i.test(text.slice(slot.step ?? 0)) ? 'store' : LINKS[w]), more: true }));
    out.push(...ranked(rows.map(r => ({ g: 9, at: lastAt, ...r })), last).filter(r => r.r === 0 && (last || /\s$/.test(text))));
  }
  if (want.has('start')) {
    if (!slot.words) add(-1, src.here?.(bare) || []); // 648.2: what fits the open screen
    if (slot.words) add(0, slot.words.map(w => ({ label: w, insert: `${w} `, hint: 'a setting', more: true })), lastAt, last);
    add(0, (src.starts ? src.starts() : STARTS).map(([w, hint]) => ({ label: w, insert: `${w} `, hint, more: true })));
    if (bare.length > 1) {
      add(1, (src.types?.('any') || []).map(t => ({ label: t.word, insert: `${t.word} `, hint: t.master ? 'record' : 'document', more: true })));
      add(1, src.places?.(bare, ['Screen']) || []);
    }
  }
  if (want.has('type')) add(1, (src.types?.(slot.kind || 'any') || []).map(t => ({ label: t.word, insert: `${t.word} `, hint: t.master ? 'record' : 'document', more: slot.kind !== 'import' })));
  if (want.has('store')) add(0, (known.stores || []).map(s => ({ label: s.name, insert: `${nameFor(s, known.stores)} `, hint: 'store', match: `${s.name} ${s.code}`, more: true })));
  if (want.has('field')) {
    const own = slot.type ? (known.fields?.(slot.type) || []).map(f => String(f.label || f.name).toLowerCase()) : FIELD_BASE.concat(known.fieldWords || []);
    add(0, [...new Set(own)].map(f => ({ label: f, insert: slot.making ? `${f} ` : `${f} of `, hint: 'detail', more: true })));
  }
  if (want.has('setting')) add(2, src.places?.(bare, ['Setting']) || []);
  if (want.has('setvalue')) add(0, src.settingValues?.(slot.setting) || []);
  if (want.has('place') && bare) add(0, src.places?.(bare, slot.kinds || ['Screen', 'Report', 'Record type']) || []);
  if (want.has('report') && bare) add(0, src.places?.(bare, slot.kinds || ['Report']) || []);
  if (want.has('button') && /\S\s+\S/.test(text.slice(slot.step ?? 0))) add(3, src.places?.(text.slice(slot.step).trim(), ['Button']) || [], slot.step, text.slice(slot.step));
  if (want.has('help')) add(0, (src.helps?.(bare) || []).map(h => ({ label: h.title, insert: `Explain ${h.title}`, hint: 'steps', r: 0 })), slot.step, '');
  if ((slot.period || want.has('period')) && !readPeriod(text, known.today || '2026-01-01')) {
    // The date words go after the name: matched on the last word or two.
    for (const back of [2, 1]) {
      const m = text.match(new RegExp(`(?:^|\\s)((?:\\S+\\s+){${back - 1}}\\S+)$`));
      if (m && m[1].length > 1) out.push(...ranked(PERIODS.map(p => ({ g: 4, at: text.length - m[1].length, label: p, insert: `${p} `, hint: 'dates', more: true })), m[1]).filter(r => r.r === 0));
    }
    if (/\s$/.test(text) && slot.period) out.push(...PERIODS.filter(p => /^(?:today|this month|last month|last 7 days)$/.test(p)).map((p, i) => ({ g: 4, r: 1, i, at: text.length, label: p, insert: `${p} `, hint: 'dates', more: true })));
  }

  // Questions Ask can answer, as it words them; then the business's own records.
  const step = slot.step ?? slot.at, asked = text.slice(step).trim();
  if ((want.has('question') || (want.has('start') && !slot.words)) && src.asks && asked.length > 2) wait.push(src.asks(asked).then(rows => rows.map((x, i) => ({ g: 5, r: 2, i, at: step, ...x }))));
  if (want.has('name') && src.names) wait.push(src.names(slot.type, bare).then(rows => ranked(rows.map((x, i) => ({ g: 0, at: slot.at, r: x.near ? 3 : 0, i, label: x.name || x.code, insert: `${nameFor(x, rows)} `, hint: x.hint || '', more: !!slot.links.length || /^(?:Item|Vendor)$/.test(slot.type) })), '')));
  if (want.has('doc') && src.docs && !(want.has('type') && /^[a-z]/i.test(bare))) wait.push(src.docs(slot.type, bare, slot).then(rows => rows.map((x, i) => ({ g: 0, at: slot.at, r: 0, i, label: x.no, insert: `${x.no} `, hint: x.hint || '' }))));
  if (want.has('value') && src.values) wait.push(src.values(slot.type, slot.field, bare).then(rows => ranked(rows.map((x, i) => ({ g: 0, at: slot.at, i, label: x.label, insert: `${x.insert || x.label} `, hint: x.hint || '', ...(x.near ? { r: 3 } : {}) })), bare)));

  const tidy = rows => {
    const seen = new Set();
    return rows.sort((a, b) => a.r - b.r || a.g - b.g || a.i - b.i)
      .filter(r => { const k = `${r.at}:${low(r.insert)}`; if (seen.has(k)) return false; seen.add(k); return true; })
      .filter(r => low(text.slice(r.at)) !== low(r.insert)) // nothing to add to what is typed
      .slice(0, 9);
  };
  return { at: slot.at, slot, now: tidy([...out]), later: wait.length ? Promise.all(wait).then(sets => tidy(sets.flat().concat(out))) : null };
}

// --- Putting slips right ----------------------------------------------------------

const everyWord = (known) => { // all the words Guide itself has, for "is this a word at all"
  const set = new Set(COMMON);
  const put = t => low(t).split(/[^a-z0-9]+/).forEach(w => w && set.add(w));
  STARTS.forEach(([w]) => put(w)); ALSO.forEach(put); PERIODS.forEach(put); typesOf(known).forEach(([w]) => put(w)); FIELD_BASE.concat(known.fieldWords || []).forEach(put);
  (known.words || []).forEach(w => set.add(w));
  return set;
};
// The words that may stand next after `before`, for putting one right.
function fixedAfter(before, known) {
  const s = slotAt(before && !/\s$/.test(before) ? `${before} ` : before, known), out = [];
  const put = t => low(t).split(/[^a-z0-9]+/).forEach(w => w.length > 1 && out.push(w));
  const want = new Set(s.want), begun = before.slice(s.at).trim();
  if (want.has('start')) { if (s.words) s.words.forEach(put); else if (!begun) { STARTS.forEach(([w]) => out.push(w.split(' ')[0])); ALSO.forEach(put); typesOf(known).forEach(([w]) => put(w)); } else put('do can to i on'); }
  if (want.has('type')) typesOf(known).forEach(([w]) => put(w));
  if (want.has('type') && /\b(?:re)?print\s*$/i.test(before)) put('stickers barcodes labels for');
  if (want.has('field')) FIELD_BASE.concat(known.fieldWords || [], s.type ? (known.fields?.(s.type) || []).map(f => f.label || f.name) : []).forEach(put);
  if (['place', 'report', 'button', 'setting'].some(k => want.has(k)) && !want.has('question')) { (known.words || []).forEach(w => out.push(w)); PERIODS.forEach(put); }
  return { words: out, links: begun ? s.links : [], open: want.has('name') || want.has('doc') || want.has('value') };
}

/**
 * The sentence with its command words spelled right: { text, fixes: [{ from, to }] }.
 * finished: the last word counts too, and a real word that stands where only a
 * joining word fits ("form Acme"). keep holds words the person put back.
 */
export function correct(text, known = {}, { finished = false, keep = new Set() } = {}) {
  const fixes = [], vocabulary = everyWord(known), shouted = text === text.toUpperCase();
  let out = '', at = 0;
  for (const m of text.matchAll(/[A-Za-z]+/g)) {
    out += text.slice(at, m.index);
    at = m.index + m[0].length;
    const word = m[0], w = word.toLowerCase(), end = at === text.length;
    let to = w === 'of' && /(?:^|\s)(?:turn|switch)\s+$/i.test(out) && !end ? 'off' : '';
    const part = /[\w/@.#'’-]/; // a piece of a number, a code or an address
    const inCode = (m.index && part.test(text[m.index - 1])) || (!end && /[\w/@#'’-]/.test(text[at])) || (text[at] === '.' && /\w/.test(text[at + 1] || ''));
    const code = !shouted && word.length > 1 && word === word.toUpperCase();
    if (!to && !inCode && !code && !keep.has(w) && (finished || !end) && w.length > 2) {
      const { words, links, open } = fixedAfter(out, known);
      const real = vocabulary.has(w) || vocabulary.has(`${w}s`) || vocabulary.has(oneForm(w)[0]);
      if (links.length && !links.includes(w)) {
        const join = links.filter(l => l.length > 2), hit = REAL.has(w) || !real ? join.find(l => slips(w, l, 1) === 1 && (l.length > 3 || w[0] === l[0])) : '';
        if (hit && (!REAL.has(w) || (finished && !new RegExp(`\\b${hit}\\b`, 'i').test(text) && /^\s+\S/.test(text.slice(at))))) to = hit;
      }
      const named = out.trim() && /^[A-Z][a-z]/.test(word) && !/^[A-Z]/.test(text.trim().split(/\s+/)[1] || ''); // a name in the middle of a job
      if (!to && !open && !real && !named) to = nearWord(w, words);
      if (to && to.length <= 3 && w.startsWith(to)) to = ''; // 581.2: "logo" is a word, not "log" mistyped
    }
    if (to && to !== w && !keep.has(w)) {
      const shown = shouted ? to.toUpperCase() : /^[A-Z]/.test(word) ? to[0].toUpperCase() + to.slice(1) : to;
      fixes.push({ from: word, to: shown });
      out += shown;
    } else out += word;
  }
  return { text: out + text.slice(at), fixes };
}

/** The words of a sentence that are no word Guide knows: codes, numbers and names written as names aside. */
export function strange(text, known = {}) {
  const all = everyWord(known), out = [];
  for (const m of String(text).matchAll(/[A-Za-z]+/g)) {
    const w = m[0].toLowerCase(), near = `${text[m.index - 1] || ''}${text[m.index + m[0].length] || ''}`;
    if (w.length < 3 || /[\d/@_-]/.test(near) || all.has(w) || all.has(`${w}s`) || all.has(oneForm(w)[0]) || out.includes(m[0])) continue;
    out.push(m[0]);
  }
  return out;
}

// --- What was understood -----------------------------------------------------------

const cap = s => s.replace(/^./, c => c.toUpperCase());
const shortDate = d => formatDay(d);

/** The field a typed word names, among these, or null. */
export const fieldCalled = (name, fields) => findField(name, fields);

/** One job in a few words, and what it still needs: { says, needs }. */
export function readingOf(job, known = {}) {
  const label = d => (known.types || []).find(t => t.name === d)?.label || (d || '').replace(/([a-z])([A-Z])/g, '$1 $2');
  const lines = ls => (ls || []).map(l => `${l.qty || '?'} × ${l.item || '?'}${l.rate ? ` at ₹${l.rate}` : ''}`).join(', ');
  const missing = (ls, out) => { if (!ls || !ls.length || ls.some(l => !l.item)) out.push('an item'); else if (ls.some(l => !(l.qty > 0))) out.push('a quantity'); return out; };
  const say = (parts, needs = []) => ({ says: parts.filter(Boolean).join(' · '), needs });
  const d = label(job.doctype);
  switch (job.job) {
    case 'po': return say(['Order', lines(job.lines), job.vendorText && `from ${job.vendorText}`, job.store && `for ${job.store.name}`], missing(job.lines, []).concat(job.vendorText ? [] : ['a supplier']));
    case 'transfer': return say(['Move stock', job.all ? `${job.share === 0.5 ? 'half of ' : 'all '}${job.of || 'everything in stock'}`.replace(/^all everything/, 'everything') : (job.lines || []).some(l => l.item) ? lines(job.lines) : 'pick from stock', (job.from || job.fromText) && `from ${job.from?.name || job.fromText}`, (job.to || job.toText) && `to ${job.to?.name || job.toText}`],
      (job.all || !(job.lines || []).some(l => l.item) ? [] : missing(job.lines, [])).concat(job.to || job.toText ? [] : ['the store it goes to']));
    case 'receive': return job.doctype === 'TransferOrder' ? say(['Receive transfer', job.ref || 'on the way'])
      : say(['Receive goods', job.ref ? `${job.doctype ? label(job.doctype) : ''} ${job.ref}`.trim() : 'orders to receive', job.vendorText && `from ${job.vendorText}`]);
    case 'new': return say([`New ${d}`, job.text || Object.values(job.fields || {}).join(' ')]);
    case 'approve': return say([job.ref ? 'Approve' : 'Approvals', job.ref && `${d} ${job.ref}`.trim()]);
    case 'stickers': return job.item && !job.doctype ? say(['Print stickers', `${job.copies || 1} × ${job.item}`])
      : say(['Print stickers', job.ref && `${d || label('GRN')} ${job.ref}`], job.ref ? [] : ['the receipt number']);
    case 'print': return say(['Print', d, job.ref], job.ref ? [] : ['its number']);
    case 'open': return say(['Open', d, job.ref || job.name]);
    case 'act': return say([cap(job.verb), d, job.ref || job.name]);
    case 'change': return say(['Change', [cap(job.field || ''), d, job.target].filter(Boolean).join(' · '), job.value && `to ${job.value}`], [].concat(job.field ? [] : ['which detail'], job.value ? [] : ['the new value']));
    case 'setting': return say([job.value === 'true' ? 'Turn on' : job.value === 'false' ? 'Turn off' : 'Change setting', job.q, /^(?:true|false|)$/.test(job.value || '') ? '' : `to ${job.value}`]);
    case 'import': return say(['Import from a file', d]);
    case 'report': case 'screen': {
      const p = known.today && readPeriod(job.q, known.today);
      let q = p ? p.rest : job.q;
      const at = q.match(/^(.*?)\s+(?:for|at|in|of)\s+(.+)$/i), store = at && findStore(at[2], known.stores);
      if (store) q = at[1];
      return say([job.job === 'report' ? (job.out ? cap(job.out) : 'Run report') : 'Open', q, p && (p.from === p.to ? shortDate(p.from) : `${shortDate(p.from)} to ${shortDate(p.to)}`), store && store.name]);
    }
    case 'about': return say(['What you can do on', job.q]);
    case 'party': return say([job.pay ? (job.side === 'customer' ? 'Received from' : 'Pay') : job.side === 'customer' ? 'What they owe you' : job.side === 'vendor' ? 'What you owe' : 'Balance', job.name, job.pay > 0 && `₹${job.pay}`]);
    case 'tell': return say([`${cap(job.field)} of ${job.target}`]);
    case 'whose': return say(['Unpaid bills']);
    case 'hello': return say(['Hello']);
    case 'thanks': return say(['Thanks']);
    case 'help': if (job.or) return say(['What is', job.q.replace(/^what\s+(?:is|are)\s+(?:an?\s+|the\s+)?/i, '')]);
      return say(['How to', job.q.replace(/^(?:how (?:do|to|can|should)(?: i| we)?|explain|teach(?: me)?|show me how(?: to)?|steps (?:to|for)|where (?:do|can|should) i)\s*/i, '')]);
    case 'ask': return say(['Question', job.q]);
    default: return say([]);
  }
}
/** The whole sentence, its jobs in order. */
export function reading(text, known = {}) {
  const all = readSteps(text).map(t => readingOf(readJob(t, known), known)).filter(r => r.says);
  return { says: all.map(r => r.says).join(' → '), needs: [...new Set(all.flatMap(r => r.needs))], jobs: all.length };
}
