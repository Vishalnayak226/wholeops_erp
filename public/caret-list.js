// The suggestion list a code editor shows at the caret, for a box that reads
// what is typed: the Control Panel's SQL statement (item 349.1) and Guide
// (item 557.1). It is the app's picker menu (.typeahead-menu) placed at the
// caret. Arrows move, Tab takes one, Ctrl+Space opens it, Esc closes it. What
// to offer is the caller's `items`; this file only shows, places and inserts.

// Where a place in the text is on screen: a hidden copy of the box's text up to it.
function caretBox(box, pos) {
  const cs = getComputedStyle(box), line = box.tagName === 'INPUT';
  const m = document.createElement('div');
  for (const p of ['fontFamily', 'fontSize', 'fontWeight', 'lineHeight', 'letterSpacing', 'tabSize', 'paddingTop', 'paddingLeft', 'paddingRight']) m.style[p] = cs[p];
  m.style.position = 'absolute';
  m.style.visibility = 'hidden';
  m.style.top = '0';
  m.style.left = '-9999px';
  m.style.whiteSpace = line ? 'pre' : 'pre-wrap';
  m.style.overflowWrap = 'break-word';
  m.style.boxSizing = 'border-box';
  if (!line) m.style.width = `${box.clientWidth}px`;
  m.textContent = box.value.slice(0, pos);
  const mark = document.createElement('span');
  mark.textContent = '​';
  m.appendChild(mark);
  document.body.appendChild(m);
  const r = box.getBoundingClientRect();
  const x = r.left + parseFloat(cs.borderLeftWidth) + mark.offsetLeft - box.scrollLeft;
  const y = line ? r.top : r.top + parseFloat(cs.borderTopWidth) + mark.offsetTop - box.scrollTop;
  const h = line ? r.height : mark.offsetHeight;
  m.remove();
  return { x: Math.min(Math.max(x, r.left), r.right), y: Math.min(Math.max(y, r.top), r.bottom - h), h };
}

/**
 * Attaches the list to an input or a textarea.
 *   items(explicit)  what to offer now: { at, list, later } or null. at is where the
 *                    piece to replace begins (an item's own `at` wins); later is a
 *                    promise of a fuller list. An item is { label, insert, hint }, with
 *                    back (put the caret that far back) and more (offer again).
 *   look             the class name its menu, rows and hints carry.
 *   enter            'picks': Enter takes the first row, as an SQL editor does.
 *                    'moved': only a row reached with the arrows; else Enter is the box's own.
 *   start            true: the list sits where the piece begins, not at the caret.
 *   under            a line of text right under the box that the list leaves in sight.
 *   onPick(item)     after one goes in. item.run, when there is one, runs instead of inserting.
 * Returns { update(explicit), close, isOpen, place }.
 */
export function caretList(box, { items: offer, look, enter = 'picks', start = false, under = null, onPick = () => {} }) {
  let menu = null, items = [], active = 0, at = 0, moved = false, inserting = false, seq = 0;

  // Out of sight; a fuller list still on its way may bring it back.
  function hide() {
    if (menu) { menu.remove(); menu = null; box.removeAttribute('aria-activedescendant'); }
    if (box.hasAttribute('aria-expanded')) box.setAttribute('aria-expanded', 'false');
    items = [];
    moved = false;
    window.removeEventListener('scroll', onScroll, true);
    window.removeEventListener('resize', place);
  }
  function close() { seq++; hide(); }
  // The page or the box itself scrolled: follow the caret.
  function onScroll(e) { if (menu && !menu.contains(e.target)) place(); }

  function place() {
    if (!menu) return;
    const r = box.getBoundingClientRect();
    if (!box.isConnected || r.bottom < 0 || r.top > window.innerHeight) { close(); return; }
    const c = caretBox(box, start ? at : box.selectionEnd);
    const line = under ? under.getBoundingClientRect().bottom : 0, foot = c.y + c.h;
    const top = line > foot && line - foot < 48 ? line : foot; // on a phone a button stands between: the list goes to the box
    menu.style.maxHeight = '';
    const natural = Math.min(menu.scrollHeight, 220);
    const below = window.innerHeight - top - 8;
    const above = c.y - 8;
    const up = below < natural && above > below;
    const room = Math.max(80, Math.min(220, up ? above : below));
    menu.style.maxHeight = `${room}px`;
    menu.style.left = `${Math.max(4, Math.min(c.x, window.innerWidth - menu.offsetWidth - 4))}px`;
    menu.style.top = `${up ? Math.max(4, c.y - Math.min(natural, room) - 2) : top + 2}px`;
  }

  function highlight() {
    if (!menu) return;
    [...menu.children].forEach((row, i) => { row.classList.toggle('active', i === active); row.setAttribute('aria-selected', String(i === active)); });
    const row = menu.children[active];
    row?.scrollIntoView({ block: 'nearest' });
    if (row && box.hasAttribute('aria-expanded')) box.setAttribute('aria-activedescendant', row.id);
  }

  function render() {
    if (!menu) {
      menu = document.createElement('div');
      menu.className = `typeahead-menu ${look}-menu`;
      menu.setAttribute('role', 'listbox');
      menu.addEventListener('mousedown', e => e.preventDefault()); // the box keeps focus
      document.body.appendChild(menu);
      window.addEventListener('scroll', onScroll, true);
      window.addEventListener('resize', place);
    }
    menu.replaceChildren(...items.map((it, i) => {
      const row = document.createElement('div');
      row.className = `typeahead-item ${look}-item${i === active ? ' active' : ''}`;
      row.id = `${look}-row-${i}`;
      row.setAttribute('role', 'option');
      row.setAttribute('aria-selected', String(i === active));
      const name = document.createElement('span');
      name.textContent = it.label;
      const hint = document.createElement('span');
      hint.className = `${look}-hint`;
      hint.textContent = it.hint || '';
      row.append(name, hint);
      row.addEventListener('mousedown', e => { e.preventDefault(); pick(it); });
      return row;
    }));
    if (box.hasAttribute('aria-expanded')) box.setAttribute('aria-expanded', 'true');
    menu.scrollTop = 0;
    place();
  }

  function update(explicit) {
    const got = offer(explicit), mine = ++seq;
    const show = list => {
      // A fuller list keeps the row the person already moved to.
      const key = it => `${it.label}|${it.insert}`, on = moved && items[active] ? key(items[active]) : '';
      items = list || [];
      if (!items.length) { hide(); return; }
      active = Math.max(0, items.findIndex(x => key(x) === on));
      at = items[active].at ?? got.at;
      render();
    };
    moved = false;
    if (!got) { hide(); return; }
    if (got.list?.length || !got.later) show(got.list);
    got.later?.then(list => { if (mine === seq) show(list); }).catch(() => {});
  }

  // Replaces the piece at the caret; execCommand keeps Ctrl+Z working.
  function pick(it) {
    if (it.run) { close(); onPick(it); it.run(); return; }
    const from = it.at ?? at, end = box.selectionStart;
    box.focus();
    box.setSelectionRange(from, end);
    inserting = true;
    let done = false;
    try { done = document.execCommand('insertText', false, it.insert); } catch { done = false; }
    if (!done) box.setRangeText(it.insert, from, end, 'end');
    inserting = false;
    if (it.back) { const c = box.selectionStart - it.back; box.setSelectionRange(c, c); }
    close();
    onPick(it);
    if (it.more) update(false); // FROM -> the table list
  }

  box.addEventListener('input', e => {
    if (inserting) return;
    // Deleting narrows an open list; it does not open one.
    if (!menu && (e.inputType || '').startsWith('delete')) return;
    update(false);
  });
  box.addEventListener('keydown', e => {
    if (e.ctrlKey && (e.code === 'Space' || e.key === ' ')) { e.preventDefault(); update(true); return; }
    if (!menu) return;
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      active = enter === 'moved' && !moved && e.key === 'ArrowDown' ? 0 : (active + (e.key === 'ArrowDown' ? 1 : -1) + items.length) % items.length;
      moved = true;
      highlight();
    } else if (e.key === 'Tab' || (e.key === 'Enter' && (enter === 'picks' || moved))) {
      const it = items[active];
      // Enter after a word typed in full is a new line, not a pick.
      if (e.key === 'Enter' && !it.run && String(it.insert).trim().toLowerCase() === box.value.slice(it.at ?? at, box.selectionStart).toLowerCase()) { close(); return; }
      e.preventDefault();
      e.stopPropagation();
      pick(it);
    } else if (e.key === 'Escape') {
      e.preventDefault();
      e.stopPropagation();
      close();
    } else if (['ArrowLeft', 'ArrowRight', 'Home', 'End', 'PageUp', 'PageDown'].includes(e.key)) close();
  });
  box.addEventListener('blur', close);
  box.addEventListener('mousedown', close); // the caret is moving

  return { update, close, place, isOpen: () => !!menu };
}
