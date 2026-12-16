// Guide's spelling (item 557.2): how many slips apart two words are, and the
// one known word a mistyped word must be. A word is put right only where one
// word alone is nearest; a tie is left to the person. guide-know.js,
// guide-read.js and guide-type.js all count slips here, so a word is read the
// same way everywhere. Pure functions, tested by guide-type.test.mjs.

/**
 * Slips between two words, up to max (then max + 1): a letter missed, added,
 * wrong, or two changed over ("recieve" is one slip from "receive").
 */
export function slips(a, b, max = 2) {
  if (a === b) return 0;
  if (Math.abs(a.length - b.length) > max) return max + 1;
  if (max === 1) return oneSlip(a, b) ? 1 : 2; // asked of every word on every key
  let before = [], prev = Array.from({ length: b.length + 1 }, (_, i) => i);
  for (let i = 1; i <= a.length; i++) {
    const row = [i];
    let least = i;
    for (let j = 1; j <= b.length; j++) {
      row[j] = Math.min(prev[j] + 1, row[j - 1] + 1, prev[j - 1] + (a[i - 1] === b[j - 1] ? 0 : 1));
      if (i > 1 && j > 1 && a[i - 1] === b[j - 2] && a[i - 2] === b[j - 1]) row[j] = Math.min(row[j], before[j - 2] + 1);
      if (row[j] < least) least = row[j];
    }
    if (least > max) return max + 1;
    before = prev;
    prev = row;
  }
  return prev[b.length];
}

// One slip apart, in one pass.
function oneSlip(a, b) {
  let i = 0;
  while (i < a.length && a[i] === b[i]) i++;
  if (a.length === b.length) return a.slice(i + 1) === b.slice(i + 1) || (a[i] === b[i + 1] && a[i + 1] === b[i] && a.slice(i + 2) === b.slice(i + 2));
  return a.length > b.length ? a.slice(i + 1) === b.slice(i) : a.slice(i) === b.slice(i + 1);
}

/** The slips a word of this length may have: none under 4 letters, 2 from 8. */
export const slack = word => (word.length < 4 ? 0 : word.length < 8 ? 1 : 2);

/** The one word of the list a mistyped word must be, or ''. A word in the list is itself. */
export function nearWord(word, list, { most = slack(word) } = {}) {
  const w = word.toLowerCase();
  let best = '', score = Infinity, tie = false;
  for (const x of new Set(list)) {
    if (x === w) return x;
    if (x.length < 3) continue;
    // A last letter missed ("chang", "mov") is a slip in a short word too.
    const n = w.length > 2 && x.length === w.length + 1 && x.startsWith(w) ? 0.9 : most ? slips(w, x, most) : 9;
    if (n > Math.max(most, 0.9)) continue;
    // People rarely miss the first letter; a word that starts the same wins.
    const s = n + (x[0] === w[0] ? 0 : 0.5);
    if (s < score) { best = x; score = s; tie = false; } else if (s === score) tie = true;
  }
  return tie ? '' : best;
}

/**
 * The records nearest to a name, best first: each typed word must be near a
 * word of the name. rows = [{ name, code }]; score 0 is the same name.
 */
export function nearNames(text, rows) {
  const split = s => String(s || '').toLowerCase().split(/[^a-z0-9]+/).filter(Boolean);
  const typed = split(text), out = [];
  if (!typed.length) return out;
  for (const row of rows) {
    const own = split(`${row.name || ''} ${row.code || ''}`);
    let sum = 0;
    for (const t of typed) {
      // Digits are never guessed: SKU-12 is not a slip of SKU-13.
      const n = Math.min(...own.map(w => (w === t ? 0 : /\d/.test(t) || /\d/.test(w) ? 9 : w.startsWith(t) && t.length > 1 ? 0.2 : slips(t, w, 2))));
      if (n > Math.max(slack(t), 0.2)) { sum = Infinity; break; }
      sum += n;
    }
    if (sum < Infinity) out.push({ row, score: sum });
  }
  return out.sort((a, b) => a.score - b.score || String(a.row.name).length - String(b.row.name).length);
}
