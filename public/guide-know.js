// What Guide knows of the ERP, and finding a thing in it by plain words (item
// 555.2): every screen, button, record type, report, setting and help page is
// one entry { kind, label, context, alt }. view-guide.js fills the list from
// the ERP's own definitions and from guide-atlas.json (each screen's buttons).
// Words count by how rare they are, business words stand for each other (bill,
// invoice), and one slip in a long word is allowed. No AI model. Pure
// functions, tested by guide-read.test.mjs.

const { slips } = await import('./guide-spell.js' + new URL(import.meta.url).search);

// Words that say little on their own; they still help to tell "Run payroll"
// from "Payroll".
const FILLER = new Set('a an the to for of in on at my me i we our us is are was do does did it its this that please open show go see view run give get want need screen page button all any and or with by from into up can could you your new add make create please now just some'.split(' '));

const SAME = [
  ['bill', 'invoice'], ['supplier', 'vendor'], ['store', 'shop', 'location', 'branch', 'outlet'], ['staff', 'employee', 'worker', 'team'],
  ['salary', 'payroll', 'wage', 'payslip'], ['godown', 'warehouse'], ['stock', 'inventory'], ['delete', 'remove'], ['void', 'cancel'],
  ['offer', 'discount', 'promotion', 'scheme', 'coupon'], ['setting', 'configuration', 'config', 'setup'], ['eway', 'ewb'], ['gst', 'tax', 'gstr'],
  ['transfer', 'move'], ['refund', 'return'], ['count', 'stocktake', 'audit'], ['barcode', 'sticker', 'label', 'tag'], ['photo', 'image', 'picture'],
  ['customer', 'client', 'buyer', 'party'], ['product', 'item', 'sku', 'article'], ['till', 'pos', 'counter', 'billing'], ['user', 'login'],
  ['role', 'permission', 'access', 'right'], ['holiday', 'leave', 'vacation'], ['attendance', 'punch'], ['import', 'upload'], ['export', 'download'],
  ['statement', 'ledger'], ['challan', 'dispatch'], ['make', 'create', 'new', 'add', 'raise'], ['price', 'rate', 'mrp'], ['print', 'reprint'],
  ['dues', 'outstanding', 'receivable', 'owed'], ['payable', 'outstanding'], ['profit', 'margin', 'pnl'], ['log', 'history'], ['expiry', 'expire', 'expired'],
  ['approve', 'approval'], ['mail', 'email'], ['phone', 'mobile'], ['close', 'closing'], ['revaluation', 'revalue'], ['courier', 'carrier'],
];
const ALT = new Map();
for (const g of SAME) for (const w of g) ALT.set(w, new Set([...(ALT.get(w) || []), ...g.filter(x => x !== w)]));

const single = w => (w.length > 4 && w.endsWith('ies') ? w.slice(0, -3) + 'y'
  : w.length > 4 && /(?:ses|xes|ches|shes)$/.test(w) ? w.slice(0, -2)
    : w.length > 3 && w.endsWith('s') && !/(?:ss|us|is)$/.test(w) ? w.slice(0, -1) : w);

/** The words of a label or of what was typed, in one form: "E-Way Bills" -> eway, bill. */
export function words(text) {
  return String(text || '').replace(/([a-z])([A-Z])/g, '$1 $2').toLowerCase()
    .replace(/\be[\s-]+(way|invoice|mail)/g, 'e$1').replace(/&/g, ' ').split(/[^a-z0-9₹%]+/).filter(Boolean).map(single);
}

// How well a typed word fits a known one, 0 to 1.
function fit(q, w) {
  if (q === w) return 1;
  if (ALT.get(q)?.has(w)) return 0.85;
  if (q.length >= 3 && w.startsWith(q)) return 0.78;
  if (w.length >= 4 && q.startsWith(w)) return 0.7;
  return q.length >= 5 && w.length >= 5 && slips(q, w, 1) === 1 ? 0.7 : 0;
}

/** A searchable list of entries; search() gives [{ entry, score }], best first, score 0 to 1. */
export function knowledge(entries) {
  const seen = new Map();
  const rows = entries.map(entry => {
    const label = [...new Set(words(entry.label))], around = [...new Set(words(`${entry.context || ''} ${entry.alt || ''}`))].filter(w => !label.includes(w));
    for (const w of new Set([...label, ...around])) seen.set(w, (seen.get(w) || 0) + 1);
    return { entry, label, around };
  });
  const n = Math.max(rows.length, 2), top = Math.log(1 + n);
  const weight = w => (FILLER.has(w) ? 0.12 : 1) * Math.log(1 + n / (seen.get(w) || 1)) / top;
  const own = new Map([...seen.keys()].map(w => [w, weight(w)]));
  return {
    size: rows.length,
    vocabulary: [...seen.keys()], // every word in it, for putting a slip right (557.2)
    search(text, { limit = 6, min = 0.5, kinds = null } = {}) {
      const qs = [...new Set(words(text))].slice(0, 24);
      if (!qs.length) return [];
      const fits = qs.map(q => { const m = new Map(); for (const w of seen.keys()) { const f = fit(q, w); if (f) m.set(w, f); } return m; });
      // A typed word nobody knows counts in full: it is what the rest must not outvote.
      const ws = qs.map((q, i) => (FILLER.has(q) ? 0.12 : fits[i].size ? Math.max(...[...fits[i]].filter(([, f]) => f >= 0.7).map(([w]) => own.get(w)), 0.2) : 1));
      const all = ws.reduce((a, b) => a + b, 0);
      const out = [];
      for (const r of rows) {
        if (kinds && !kinds.includes(r.entry.kind)) continue;
        let got = 0;
        const used = new Set();
        qs.forEach((q, i) => {
          let best = 0, at = '';
          for (const w of r.label) { const f = fits[i].get(w) || 0; if (f > best) { best = f; at = w; } }
          for (const w of r.around) { const f = (fits[i].get(w) || 0) * 0.6; if (f > best) { best = f; at = ''; } }
          if (at) used.add(at);
          got += best * ws[i];
        });
        if (!got) continue;
        const whole = r.label.reduce((a, w) => a + own.get(w), 0) || 1;
        const cover = r.label.reduce((a, w) => a + (used.has(w) ? own.get(w) : 0), 0) / whole;
        const score = 0.72 * (got / all) + 0.28 * cover;
        if (score >= min) out.push({ entry: r.entry, score });
      }
      return out.sort((a, b) => b.score - a.score || (b.entry.bias || 0) - (a.entry.bias || 0) || a.entry.label.length - b.entry.label.length).slice(0, limit);
    },
  };
}
