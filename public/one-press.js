// One press over many records (ask 562): sends it once, says how many went
// through, and lists what was left with the reason. Every "do all" button uses
// this, so they all answer the same way.
const cell = (tag, text) => { const el = document.createElement(tag); el.textContent = text == null ? '' : String(text); return el; };

// leftTable is the records a press left: what | why, one reason once.
function leftTable(left) {
  const byWhy = new Map();
  left.forEach(s => byWhy.set(s.why, [...(byWhy.get(s.why) || []), s.what]));
  const table = document.createElement('table');
  const head = table.createTHead().insertRow();
  head.append(cell('th', 'Left'), cell('th', 'Why'));
  const body = table.createTBody();
  byWhy.forEach((whats, why) => {
    const named = whats.slice(0, 8).join(', ') + (whats.length > 8 ? ` +${whats.length - 8}` : '');
    body.insertRow().append(cell('td', named), cell('td', why ? why[0].toUpperCase() + why.slice(1) : ''));
  });
  const box = document.createElement('div');
  box.className = 'one-press-left';
  box.append(table);
  return box;
}

// showOutcome says what a press did: a toast when all of it went through, the
// short table when something was left.
export async function showOutcome(out, title, done) {
  const left = out.skipped || [];
  if (!left.length) { showToast(done, { variant: 'success' }); return; }
  const box = document.createElement('div');
  box.append(cell('p', `${done} · ${left.length} left`), leftTable(left));
  await showCustomAlert(box, title);
}

// onePress sends the press and returns its answer, or null when it was refused
// (already shown). opts.commandKey replays a lost answer instead of redoing it.
export async function onePress(button, busy, url, body, title, opts = {}) {
  return (await guardAgainstDoubleSubmit(button, busy, async () => {
    const res = await apiFetch(url, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body || {}), ...opts });
    if (!res) return null;
    if (!res.ok) { await showApiError(res, `${title} failed.`, title); return null; }
    return res.json();
  })) || null;
}

export const many = (n, one, more = `${one}s`) => `${n} ${n === 1 ? one : more}`;
