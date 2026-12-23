// The help a formula box gives while it is typed (556.5, 556.6): names and
// functions offered for the word being written, the place of a mistake marked,
// and a name put where the cursor is. Used by Value Rules, Workflows and the
// PIM templates. howBox (635.2) puts plain choices over a box, so the usual
// formulas are picked from lists instead of typed.
// The language itself is the server's (internal/formula); nothing is worked
// out here. Styles: formula-box.css.
const esc = v => escapeHTMLText(v == null ? '' : String(v));

// A name is written as it is, or in [brackets] when it has spaces or signs.
export const written = name => (/[\s\-/()%.]/.test(name) ? `[${name}]` : name);

// nameChips is the fields to press, by group; find narrows them.
export function nameChips(fields, find = '') {
  const groups = {};
  fields.filter(f => holds(find, f.name, f.label)).forEach(f => (groups[f.group] = groups[f.group] || []).push(f));
  return Object.entries(groups).map(([g, list]) => `<h4>${esc(g)}</h4><div class="fx-chipset">${list.map(f =>
    `<button type="button" class="fx-chip" title="${esc(f.name)}" data-fx-put="${esc(written(f.name))}">${esc(f.label)}</button>`).join('')}</div>`).join('');
}

// functionLines is the functions to press, each with its example.
export function functionLines(functions, find = '') {
  return functions.filter(f => holds(find, f.name, f.does, f.group)).map(f =>
    `<button type="button" class="fx-line" data-fx-fn="${esc(f.name)}"><code>${esc(f.example)}</code><span>${esc(f.does)}</span></button>`).join('');
}

export function holds(find, ...texts) {
  const want = find.trim().toLowerCase();
  return !want || texts.some(t => String(t || '').toLowerCase().includes(want));
}

// formulaBoxes looks after the boxes of one page. names() gives { fields,
// functions } (null while they load); changed() runs after every edit. A box
// added with braces is plain text with formulas in {braces}.
export function formulaBoxes(root, names, changed) {
  const boxes = new Map(); // box -> { host, braces }
  let into = null;

  // open is the { the cursor is inside, or -1.
  const open = box => {
    const text = box.value.slice(0, box.selectionStart ?? box.value.length);
    const at = text.lastIndexOf('{');
    return at > text.lastIndexOf('}') ? at : -1;
  };
  const wordAt = box => {
    const end = box.selectionStart ?? box.value.length;
    let from = 0;
    if (boxes.get(box).braces) {
      from = open(box) + 1;
      if (!from) return null;
    }
    const text = box.value.slice(from, end);
    if ((text.match(/"/g) || []).length % 2) return null; // inside a text
    const m = text.match(/(\[[^\]]*|[\p{L}_][\p{L}\p{N}_]*)$/u);
    return m ? { word: m[1], start: end - m[1].length } : null;
  };

  function suggest(box) {
    const { host, braces } = boxes.get(box), help = !box.classList.contains('hidden') && names(); // hidden under a How choice
    const w = help && wordAt(box);
    const word = w ? w.word.replace('[', '').toLowerCase() : '';
    if (word.length < 2) { host.innerHTML = ''; return; }
    const starts = [], has = [];
    for (const f of help.fields) {
      const name = f.name.toLowerCase(), label = (f.label || '').toLowerCase();
      if (name === word) continue;
      if (name.startsWith(word) || label.startsWith(word)) starts.push([written(f.name), f.label]);
      else if (name.includes(word) || label.includes(word)) has.push([written(f.name), f.label]);
    }
    for (const f of help.functions) if (f.name.startsWith(word) && f.name !== word) starts.push([`${f.name}(`, `${f.name}( )`]);
    const more = braces ? starts.concat(has).map(([text, label]) => [text.endsWith('(') ? text : `${text}}`, label]) : starts.concat(has);
    host.innerHTML = more.slice(0, 6).map(([text, label], i) =>
      `<button type="button" class="fx-chip" tabindex="-1" data-fx-take="${esc(text)}">${esc(label)}${i === 0 ? ' <kbd>Tab</kbd>' : ''}</button>`).join('');
  }

  const edited = () => { suggest(into); changed(); };
  const place = (box, text, to) => { box.value = text; box.focus(); box.setSelectionRange(to, to); into = box; edited(); };

  // take finishes the word being typed.
  function take(box, text) {
    const w = wordAt(box), at = w ? w.start : box.selectionStart;
    let rest = box.value.slice(box.selectionStart).replace(/^\]/, '');
    if (text.endsWith('}')) rest = rest.replace(/^\}/, '');
    place(box, box.value.slice(0, at) + text + (text.endsWith('(') ? ')' : '') + rest, at + text.length);
  }

  // put writes text where the cursor is, back characters before its end.
  function put(text, back = 0) {
    const box = into && boxes.has(into) ? into : boxes.keys().next().value;
    if (!box) return;
    const at = box.selectionStart ?? box.value.length, end = box.selectionEnd ?? at;
    const before = box.value.slice(0, at), after = box.value.slice(end);
    if (boxes.get(box).braces && open(box) < 0) { text = `{${text}}`; if (back) back += 1; }
    const gap = before && !/[\s([,{#"-]$/.test(before) && !/^[\s),]/.test(text) ? ' ' : '';
    place(box, before + gap + text + after, at + gap.length + text.length - back);
  }

  root.addEventListener('mousedown', e => { if (e.target.closest('[data-fx-take], [data-fx-put], [data-fx-fn]')) e.preventDefault(); }); // keep the cursor
  root.addEventListener('click', e => {
    const b = e.target.closest('[data-fx-take], [data-fx-put], [data-fx-fn]');
    if (!b) return;
    if (b.dataset.fxPut) put(b.dataset.fxPut);
    else if (b.dataset.fxFn) put(`${b.dataset.fxFn}()`, 1);
    else for (const [box, { host }] of boxes) if (host.contains(b)) { take(box, b.dataset.fxTake); break; }
  });

  return {
    add(box, host, { braces = false } = {}) {
      boxes.set(box, { host, braces });
      box.addEventListener('focus', () => { into = box; });
      box.addEventListener('input', () => { into = box; edited(); });
      box.addEventListener('keydown', e => {
        if (e.key !== 'Tab' || e.shiftKey || e.ctrlKey || e.altKey) return;
        const first = host.querySelector('[data-fx-take]');
        if (first) { e.preventDefault(); take(box, first.dataset.fxTake); }
      });
    },
    remove(box) { boxes.delete(box); if (into === box) into = null; }, // a row taken off the page
    clear() { for (const { host } of boxes.values()) host.innerHTML = ''; },
    // say shows one mistake in host and marks box, the one it is in. Its place
    // is counted in characters, so the text is cut the same way.
    say(host, problem, box) {
      root.querySelectorAll('.fx-wrong').forEach(x => x.classList.remove('fx-wrong'));
      if (!problem) { host.innerHTML = ''; return; }
      box?.classList.add('fx-wrong');
      let where = '';
      if (problem.length > 0 && boxes.has(box)) {
        const chars = [...box.value];
        const from = Math.max(0, problem.offset - 24), to = problem.offset + problem.length;
        where = `<code>${from ? '…' : ''}${esc(chars.slice(from, problem.offset).join(''))}<mark>${esc(chars.slice(problem.offset, to).join('')) || '&nbsp;'}</mark>${esc(chars.slice(to, to + 24).join(''))}</code>`;
      }
      host.innerHTML = `<span>${esc(problem.message)}</span>${where}`;
    },
  };
}

// ---- plain choices (635.2) ----------------------------------------------------
// howBox puts a How list over one formula box. A choice writes its formula into
// the box, so what is saved and checked is the formula it always was; a formula
// none of the choices fits opens on Advanced, untouched. fields() gives the
// names to pick from ({ name, label, group }). when: the box says which records
// (Only for), not a value.
const NAME = String.raw`(\[[^\]]+\]|[\p{L}_][\p{L}\p{N}_]*)`;
const TEXT = String.raw`"((?:[^"]|"")*)"`;
const said = s => `"${String(s).replace(/"/g, '""')}"`;
const unsaid = s => s.slice(1, -1).replace(/""/g, '"');
const bare = s => s.replace(/^\[|\]$/g, '');
const isName = s => new RegExp(`^${NAME}$`, 'u').test(s);
const isText = s => new RegExp(`^${TEXT}$`).test(s);
const TESTS = [['=', 'is'], ['<>', 'is not'], ['CONTAINS', 'has'], ['STARTS WITH', 'starts with'], ['IS EMPTY', 'is empty'], ['IS NOT EMPTY', 'is filled'], ['>', 'over'], ['<', 'under']];
const KINDS = {
  value: [['copy', 'Copy'], ['text', 'Fixed text'], ['join', 'Join'], ['change', 'Change words'], ['case', 'Case'], ['round', 'Round'], ['first', 'First filled'], ['if', 'If'], ['advanced', 'Advanced']],
  when: [['every', 'Every item'], ['test', 'When'], ['advanced', 'Advanced']],
};

function readTest(s) {
  let m = s.match(new RegExp(`^${NAME}\\s+(IS NOT EMPTY|IS EMPTY)$`, 'iu'));
  if (m) return { a: bare(m[1]), op: m[2].toUpperCase() };
  m = s.match(new RegExp(`^${NAME}\\s*(=|<>|>|<|CONTAINS|STARTS WITH)\\s*(${TEXT}|-?\\d+(?:\\.\\d+)?)$`, 'iu'));
  return m && { a: bare(m[1]), op: m[2].toUpperCase(), v: isText(m[3]) ? unsaid(m[3]) : m[3] };
}
function writeTest({ a, op = '=', v = '' }) {
  if (!a) return '';
  if (op.startsWith('IS')) return `${written(a)} ${op}`;
  return `${written(a)} ${op} ${op === '>' || op === '<' ? Number(v) || 0 : said(v)}`;
}
// argsOf splits what is inside a call's brackets at its own commas.
function argsOf(body) {
  const out = [];
  let depth = 0, quote = false, from = 0;
  for (let i = 0; i < body.length; i++) {
    const c = body[i];
    if (c === '"') quote = !quote;
    else if (quote) continue;
    else if (c === '(' || c === '[') depth++;
    else if (c === ')' || c === ']') depth--;
    else if (c === ',' && !depth) { out.push(body.slice(from, i).trim()); from = i + 1; }
  }
  return out.concat(body.slice(from).trim());
}

export function readHow(text, when = false) {
  const s = String(text || '').trim();
  if (when) {
    const t = s && readTest(s);
    return !s ? { how: 'every' } : t ? { how: 'test', ...t } : { how: 'advanced' };
  }
  if (!s || isName(s)) return { how: 'copy', a: bare(s) };
  if (isText(s)) return { how: 'text', t: unsaid(s) };
  let m = s.match(new RegExp(`^IF\\s+(.+?)\\s+THEN\\s+${TEXT}\\s+ELSE\\s+${TEXT}$`, 'iu'));
  const t = m && readTest(m[1]);
  if (t) return { how: 'if', ...t, yes: m[2].replace(/""/g, '"'), no: m[3].replace(/""/g, '"') };
  m = s.match(/^([a-z]+)\(([\s\S]*)\)$/i);
  if (!m) return { how: 'advanced' };
  const fn = m[1].toLowerCase(), args = argsOf(m[2]), [a = '', b = '', c = ''] = args;
  if (fn === 'join' && args.length >= 2 && args.length <= 4 && isText(a) && args.slice(1).every(isName)) return { how: 'join', sep: unsaid(a), a: bare(b), b: bare(c), c: bare(args[3] || '') };
  if (['title', 'upper', 'lower'].includes(fn) && args.length === 1 && isName(a)) return { how: 'case', a: bare(a), mode: fn };
  if (fn === 'round' && args.length === 2 && isName(a) && /^-?\d$/.test(b)) return { how: 'round', a: bare(a), places: b };
  if (fn === 'first' && isName(a) && args.length <= 3) {
    const rest = args.slice(1), last = rest.length && isText(rest.at(-1)) ? rest.pop() : '';
    if (rest.length <= 1 && rest.every(isName)) return { how: 'first', a: bare(a), b: bare(rest[0] || ''), t: last ? unsaid(last) : '' };
  }
  if (fn === 'switch' && args.length >= 4 && !(args.length % 2) && isName(a) && bare(args.at(-1)).toLowerCase() === bare(a).toLowerCase() && args.slice(1, -1).every(isText)) {
    const words = [];
    for (let i = 1; i < args.length - 1; i += 2) words.push(`${unsaid(args[i])} = ${unsaid(args[i + 1])}`);
    return { how: 'change', a: bare(a), words: words.join('\n') };
  }
  return { how: 'advanced' };
}

// writeHow is the formula of a choice; null for Advanced (the box keeps its own).
export function writeHow(h) {
  const n = x => (x ? written(x) : '');
  switch (h.how) {
    case 'every': return '';
    case 'test': return writeTest(h);
    case 'copy': return n(h.a);
    case 'text': return said(h.t || '');
    case 'join': {
      const list = [h.a, h.b, h.c].filter(Boolean).map(written);
      return list.length ? `join(${said(h.sep ?? ' ')}, ${list.join(', ')})` : '';
    }
    case 'case': return h.a ? `${h.mode || 'title'}(${n(h.a)})` : '';
    case 'round': return h.a ? `round(${n(h.a)}, ${h.places || 0})` : '';
    case 'first': return h.a ? `first(${[h.a, h.b].filter(Boolean).map(written).join(', ')}${h.t ? `, ${said(h.t)}` : ''})` : '';
    case 'change': {
      const pairs = String(h.words || '').split('\n').map(l => l.split('=')).filter(p => p.length > 1 && p[0].trim())
        .map(([from, ...to]) => `${said(from.trim())}, ${said(to.join('=').trim())}`);
      return !h.a ? '' : pairs.length ? `switch(${n(h.a)}, ${pairs.join(', ')}, ${n(h.a)})` : n(h.a);
    }
    case 'if': {
      const t = writeTest(h);
      return t ? `IF ${t} THEN ${said(h.yes || '')} ELSE ${said(h.no || '')}` : '';
    }
  }
  return null;
}

export function howBox(box, fields, { when = false } = {}) {
  const el = document.createElement('div');
  el.className = 'fx-how';
  box.before(el);
  let h = readHow(box.value, when);
  const same = (x, y) => String(x).toLowerCase() === String(y).toLowerCase();
  const pick = (key, aria) => {
    const now = h[key] || '', list = fields() || [], groups = {};
    list.forEach(f => (groups[f.group || ''] = groups[f.group || ''] || []).push(f));
    const options = Object.entries(groups).map(([g, fs]) => {
      const o = fs.map(f => `<option value="${esc(f.name)}"${now && same(f.name, now) ? ' selected' : ''}>${esc(f.label || f.name)}</option>`).join('');
      return g ? `<optgroup label="${esc(g)}">${o}</optgroup>` : o;
    }).join('');
    const lost = now && !list.some(f => same(f.name, now)) ? `<option value="${esc(now)}" selected>${esc(now)}</option>` : '';
    return `<select class="form-input" data-how="${key}" aria-label="${aria}"><option value="">${key === 'a' ? 'Choose' : 'None'}</option>${lost}${options}</select>`;
  };
  const type = (key, aria) => `<input class="form-input" data-how="${key}" value="${esc(h[key] ?? '')}" placeholder="${aria}" aria-label="${aria}" autocomplete="off">`;
  const choose = (key, list, aria) => {
    const now = h[key] ?? list[0][0];
    const all = list.some(([v]) => v === now) ? list : list.concat([[now, now]]);
    return `<select class="form-input" data-how="${key}" aria-label="${aria}">${all.map(([v, l]) => `<option value="${esc(v)}"${v === now ? ' selected' : ''}>${esc(l)}</option>`).join('')}</select>`;
  };
  const test = () => pick('a', 'Property') + choose('op', TESTS, 'Test') + (String(h.op || '').startsWith('IS') ? '' : type('v', 'Value'));
  const parts = {
    copy: () => pick('a', 'From'),
    text: () => type('t', 'Text'),
    join: () => pick('a', 'First') + pick('b', 'Second') + pick('c', 'Third') + choose('sep', [[' ', 'Space'], [', ', 'Comma'], [' - ', 'Dash'], [' | ', 'Bar'], ['', 'Nothing']], 'Between'),
    change: () => pick('a', 'From') + `<textarea class="form-input" data-how="words" rows="3" placeholder="Gold = Yellow Gold" aria-label="Words">${esc(h.words || '')}</textarea>`,
    case: () => pick('a', 'From') + choose('mode', [['title', 'Title Case'], ['upper', 'UPPER'], ['lower', 'lower']], 'Case'),
    round: () => pick('a', 'From') + choose('places', [['0', 'Whole'], ['1', '1 decimal'], ['2', '2 decimals'], ['-1', 'Tens'], ['-2', 'Hundreds']], 'Round to'),
    first: () => pick('a', 'First') + pick('b', 'Else') + type('t', 'Else text'),
    if: () => test() + type('yes', 'Then') + type('no', 'Else'),
    test,
    every: () => '',
    advanced: () => '',
  };
  function draw() {
    el.innerHTML = `<select class="form-input fx-how-kind" data-how="how" aria-label="How">${KINDS[when ? 'when' : 'value'].map(([v, l]) =>
      `<option value="${v}"${h.how === v ? ' selected' : ''}>${l}</option>`).join('')}</select>${parts[h.how]()}`;
    box.classList.toggle('hidden', h.how !== 'advanced');
  }
  const read = () => el.querySelectorAll('[data-how]').forEach(x => { h[x.dataset.how] = x.value; });
  function write() {
    const text = writeHow(h);
    if (text == null || text === box.value) return;
    box.value = text;
    box.dispatchEvent(new Event('input', { bubbles: true }));
  }
  el.addEventListener('change', e => {
    if (!e.target.dataset.how) return;
    const was = h.how, op = h.op;
    read();
    if (h.how !== was || h.op !== op) draw(); // a new choice keeps the property already picked
    write();
  });
  el.addEventListener('input', e => { if (e.target.matches('input[data-how], textarea[data-how]')) { read(); write(); } });
  draw();
  return {
    sync() { h = readHow(box.value, when); draw(); }, // after the page put a formula in the box
    redraw() { read(); draw(); }, // the names to pick from changed
  };
}
