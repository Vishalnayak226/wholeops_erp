// The help a formula box gives while it is typed (556.5, 556.6): names and
// functions offered for the word being written, the place of a mistake marked,
// and a name put where the cursor is. Used by Value Rules, Workflows and the
// PIM templates.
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
    const { host, braces } = boxes.get(box), help = names();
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
