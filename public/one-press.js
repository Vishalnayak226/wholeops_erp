// One press over many records (ask 562): sends it once, says how many went
// through, and lists what was left with the reason. Every "do all" button uses
// this, so they all answer the same way.
//
// 578.3: nothing left is out of reach. A reason shows its first records and
// "+N" opens the rest, Find narrows by record or reason, and a record that can
// be put right opens in its own tab, so this list stays where it is.
const cell = (tag, text) => { const el = document.createElement(tag); el.textContent = text == null ? '' : String(text); return el; };
const NAMED = 8;   // records shown per reason before "+N"
const CHUNK = 200; // records one press of "+N" adds

// record is one left record: a link to what puts it right, or its name.
function record(s) {
  if (!s.doctype || !s.id || !canReadDoctype(s.doctype)) return document.createTextNode(s.what);
  const a = cell('a', s.what || s.id);
  a.href = deepLinkForDoctype(s.doctype, { search: s.id });
  a.target = '_blank';
  a.rel = 'noopener';
  return a;
}
const canReadDoctype = doctype => (state.activeDoctypes || []).some(d => d.name === doctype);

// leftRows fills tbody: one row per reason, its records after it.
function leftRows(body, left) {
  const byWhy = new Map();
  left.forEach(s => { const list = byWhy.get(s.why); if (list) list.push(s); else byWhy.set(s.why, [s]); });
  body.replaceChildren();
  byWhy.forEach((list, why) => {
    const names = document.createElement('td');
    let shown = 0;
    const more = document.createElement('button');
    more.type = 'button';
    more.className = 'btn btn-outline btn-sm';
    const add = n => {
      more.remove();
      const bit = document.createDocumentFragment();
      list.slice(shown, shown + n).forEach((s, i) => { if (shown + i) bit.append(', '); bit.append(record(s)); });
      shown = Math.min(list.length, shown + n);
      names.append(bit);
      if (shown === list.length) return;
      more.textContent = `+${list.length - shown}`;
      more.setAttribute('aria-label', `Show ${Math.min(CHUNK, list.length - shown)} more`);
      names.append(' ', more);
    };
    more.addEventListener('click', () => add(CHUNK));
    add(NAMED);
    body.insertRow().append(names, cell('td', `${why ? why[0].toUpperCase() + why.slice(1) : ''}${list.length > 1 ? ` (${list.length})` : ''}`));
  });
  if (!byWhy.size) { const td = cell('td', 'No match'); td.colSpan = 2; body.insertRow().append(td); }
}

// leftTable is the records a press left: what | why, one reason once.
function leftTable(left) {
  const box = document.createElement('div');
  box.className = 'one-press-left';
  const table = document.createElement('table');
  table.createTHead().insertRow().append(cell('th', 'Left'), cell('th', 'Why'));
  const body = table.createTBody();
  leftRows(body, left);
  if (left.length > NAMED) {
    const find = document.createElement('input');
    find.type = 'search';
    find.className = 'form-input';
    find.placeholder = 'Find';
    find.setAttribute('aria-label', 'Find in what was left');
    const words = left.map(s => `${s.what} ${s.id || ''} ${s.why}`.toLowerCase());
    let timer = 0;
    find.addEventListener('input', () => {
      clearTimeout(timer);
      timer = setTimeout(() => { const q = find.value.trim().toLowerCase(); leftRows(body, q ? left.filter((s, i) => words[i].includes(q)) : left); }, 150);
    });
    box.append(find);
  }
  box.append(table);
  return box;
}

// showOutcome says what a press did: a toast when all of it went through, the
// short table when something was left.
export async function showOutcome(out, title, done) {
  const left = out.skipped || [];
  if (!left.length && !out.left) { showToast(done, { variant: 'success' }); return; }
  const box = document.createElement('div');
  box.append(cell('p', [done, left.length ? `${left.length} left` : '', out.left ? `${out.left} not reached` : ''].filter(Boolean).join(' · ')));
  if (left.length) box.append(leftTable(left));
  await showCustomAlert(box, title);
}

// onePress sends the press and returns its answer, or null when it was refused
// (already shown). opts.commandKey replays a lost answer instead of redoing it.
//
// 578.4: the server works for up to 55 seconds and then says where it stopped;
// this goes on from there until nothing is left, so the press has no time limit
// here either. A line lost on the way is the server's to sort out: while the
// first call is still ending it answers "still being processed", and the same
// call sent again gets that call's own answer.
export async function onePress(button, busy, url, body, title, opts = {}) {
  return (await guardAgainstDoubleSubmit(button, busy, async () => {
    const total = { done: 0, skipped: [] };
    const said = new Set(); // one that starts from the top again refuses the same records again
    for (let startAt = '', waits = 0; ;) {
      const res = await apiFetch(url, { method: 'POST', headers: { 'Content-Type': 'application/json' }, timeoutMs: 0,
        body: JSON.stringify(startAt ? { ...body, start_at: startAt } : body || {}), ...opts });
      if (res && res.status === 409 && waits < 20 && (await res.clone().json().catch(() => ({}))).code === 'GLOBAL-4971') {
        waits++;
        await new Promise(r => setTimeout(r, 3000));
        continue;
      }
      if (!res || !res.ok) {
        if (res) await showApiError(res, `${title} failed.`, title);
        return startAt ? total : null; // what went through before this is still said
      }
      const out = await res.json();
      if (!Array.isArray(out.skipped)) return out; // not a press over records (a count sheet's save)
      const fresh = out.skipped.filter(s => { const k = JSON.stringify(s); return !said.has(k) && said.add(k); });
      Object.assign(total, out, { done: total.done + out.done, skipped: total.skipped.concat(fresh), left: out.left || 0 });
      if (!out.left || !out.next || !(out.done + fresh.length)) return total;
      startAt = out.next;
    }
  })) || null;
}

export const many = (n, one, more = `${one}s`) => `${n} ${n === 1 ? one : more}`;
