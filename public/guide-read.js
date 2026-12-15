// Guide reads a job typed in plain words (item 551.1): "order 10 SKU-1 at 250
// from Acme for HSR" -> a purchase order with its vendor, store and lines. By
// rules only: no AI model, no tokens, nothing sent anywhere. It finds no
// records and presses nothing - view-guide.js looks the names up and does the
// job. Pure functions, tested by guide-read.test.mjs.

const POLITE = /^(?:(?:hey|hi|ok|okay|guide|please|pls|plz|kindly|can you|could you|will you|i want to|i need to|i have to|we want to|we need to|i want|i need|we need|need to|want to|need|let me|let us|lets|let's|just|now)\b[\s,:]*)+/i;

// Record words people type, longest first when read. The business's own names
// for its record types are added from known.types.
const DOC_WORDS = [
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
];
const MASTER_WORDS = [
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
function wordList(sets, types) {
  const out = [];
  for (const [doctype, names] of sets) for (const n of names) out.push([n, doctype]);
  for (const t of types || []) if (t.label && t.label.length > 2) out.push([low(t.label), t.name]);
  return out.sort((a, b) => b[0].length - a[0].length);
}

// A store by code, by name, by the start of its name, or with one slip in a
// longer word. Two stores that fit equally are no match: the person picks.
export function findStore(text, stores) {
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
function slips(a, b) {
  let prev = Array.from({ length: b.length + 1 }, (_, i) => i);
  for (let i = 1; i <= a.length; i++) {
    const row = [i];
    for (let j = 1; j <= b.length; j++) row[j] = Math.min(prev[j] + 1, row[j - 1] + 1, prev[j - 1] + (a[i - 1] === b[j - 1] ? 0 : 1));
    prev = row;
  }
  return prev[b.length];
}

const UNIT = '(?:x|×|pcs?|pieces?|nos?|units?|qty|sets?|pairs?|boxe?s?)';
const RATE = '(?:@|\\bat\\b|\\brate\\b|\\bprice\\b|\\bfor\\b)\\s*(?:rs\\.?|inr|₹)?\\s*(\\d[\\d,]*(?:\\.\\d+)?)\\s*(?:/-|each|per (?:piece|pc|unit|item))?';
const num = s => Number(String(s).replace(/,/g, ''));

// "10 x SKU-1 at 250, 5 SKU-2" -> lines. "and" starts a new line only before a
// quantity, so an item called Salt and Pepper stays one item.
export function readLines(text) {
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
    if (p && !/^(?:some|few|more|stock|goods|items?|things?)$/i.test(p)) out.push({ qty: 0, item: p, rate });
  }
  return out;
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
  for (const [word, doctype] of wordList(DOC_WORDS, known?.types)) {
    const m = t.match(new RegExp(`(?:^|\\b)${esc(word)}s?\\b\\s*(?:no\\.?|number|num|#)?\\s*[:#]?\\s*([A-Za-z0-9][A-Za-z0-9/._-]*)?`, 'i'));
    if (!m) continue;
    const ref = full && /\d/.test(full[1]) ? full[1] : m[1] && /\d/.test(m[1]) ? m[1] : '';
    const extra = clean(t.replace(m[0], ' ').replace(full ? full[1] : '', ' '));
    return { doctype, ref, extra };
  }
  return full && /\d/.test(full[1]) ? { doctype: '', ref: full[1], extra: clean(t.replace(full[1], ' ')) } : null;
}

/** What the person wants done. known = { stores: [{code, name}], types: [{name, label}] }. */
export function readJob(input, known = {}) {
  const text = clean(squash(input).replace(POLITE, ''));
  const whole = squash(input);
  if (!text) return { job: '' };
  const store = v => findStore(v, known.stores);

  if (/^(?:how (?:do|to|can|should)|where (?:do|can|should) i|explain|teach|show me how|steps (?:to|for)|what is (?:a|an|the)\b|what does)/i.test(text)) return { job: 'help', q: text };
  if (/^(?:help|what can you do|menu|jobs?)$/i.test(text)) return { job: '' };

  const verb = (re) => { const m = text.match(re); return m ? clean(text.slice(m[0].length)) : null; };

  let rest = verb(/^(?:approve|reject|send back|pending approvals?|approvals?)\b/i);
  if (rest !== null) { const d = readDoc(rest, known); return { job: 'approve', doctype: d?.doctype || '', ref: d?.ref || (/\d/.test(rest) ? rest : '') }; }

  if (/\b(?:stickers?|barcodes?|labels?|tags?)\b/i.test(text) && /^(?:print|make|generate|stickers?|barcodes?|labels?|tags?|new|create)\b/i.test(text)) {
    const body = clean(text.replace(/^(?:print|make|generate|new|create)\b/i, ' ').replace(/\b(?:stickers?|barcodes?|labels?|tags?)\b/gi, ' ').replace(/^\s*(?:for|of|from|on)\b/i, ' '));
    const d = readDoc(body, known);
    return { job: 'stickers', doctype: d?.doctype || '', ref: d?.ref || '' };
  }
  rest = verb(/^(?:re)?print\b/i);
  if (rest !== null) { const d = readDoc(rest, known); if (d) return { job: 'print', doctype: d.doctype, ref: d.ref }; }

  rest = verb(/^(?:receive|received|inward|take in|book in|(?:make|create|new|do|raise|add)(?: an?)? (?:grn|goods receipt(?: note)?)|grn|goods receipt)\b/i);
  if (rest !== null) {
    // "Receive 5 from HO" has no PO: the receipt opens for it to be picked.
    const d = readDoc(rest, known);
    if (d && d.doctype === 'TransferOrder') return { job: 'open', doctype: 'TransferOrder', ref: d.ref };
    const bare = rest.match(/^(?:for |against |from |of )?#?(\d+)$/i);
    return { job: 'receive', doctype: 'PurchaseOrder', ref: d?.ref || (bare ? bare[1] : '') };
  }

  // Stock from one store to another.
  const move = text.match(/^(?:(?:make|create|new|raise|do|add)(?: an?)? )?(?:stock )?(?:transfer(?: order)?|move|shift|send|dispatch)\b/i);
  if (move) {
    const body = clean(text.slice(move[0].length).replace(/^\s*(?:of|for|with|stock)\b/i, ''));
    const d = /^(?:order |no\.? |number |#)?\S*\d\S*$/i.test(body) && !/\s/.test(body) ? body : '';
    if (d) return { job: 'open', doctype: 'TransferOrder', ref: d.replace(/^#/, '') };
    const { found, rest: main } = cut(body, ['from', 'to', 'into'], (_, v) => ({ text: v, store: store(v) }));
    const to = found.to || found.into;
    return { job: 'transfer', from: found.from?.store || null, fromText: found.from?.text || '', to: to?.store || null, toText: to?.text || '', lines: main ? readLines(main) : [] };
  }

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
    return { job: 'po', vendorText: found.from?.text || (found.to?.vendor ? found.to.text : ''), store: at?.store || null, lines: main ? readLines(main) : [] };
  }

  // A new record, or the New page of any record type.
  rest = verb(/^(?:new|add|create|make|raise|register|enter|start)\b(?:\s+(?:an?|the|new|one))*\b/i);
  if (rest !== null) {
    for (const [word, doctype] of wordList(MASTER_WORDS.concat(DOC_WORDS), known.types)) {
      const m = rest.match(new RegExp(`^${esc(word)}s?\\b`, 'i'));
      if (!m) continue;
      const tail = clean(rest.slice(m[0].length));
      return MASTER_WORDS.some(([d]) => d === doctype) ? readRecord(doctype, tail) : { job: 'new', doctype, fields: {} };
    }
  }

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
  const d = readDoc(text, known);
  if (d && d.ref && !d.extra) return { job: 'open', doctype: d.doctype, ref: d.ref };
  return { job: 'ask', q: whole };
}
