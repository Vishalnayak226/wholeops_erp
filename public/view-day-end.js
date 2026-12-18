// 556.8: Day End. What the store worked at still has open, one line each with
// the button that opens the screen that closes it; All clear when nothing is.
// Read live from GET /api/v1/day-end (engines/day_end.go), which leaves out
// what the person's role may not read. The store is the top bar's.
// Lazy: loaded by app.js for the 'day-end' view.

const { txnContext } = await import('./txn-screen.js' + new URL(import.meta.url).search);
const esc = (s) => escapeHTMLText(String(s ?? ''));

adoptCss('day-end-css', `
.day-end { list-style: none; margin: 0; padding: 0; }
.day-end li { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 12px; padding: 10px 16px; border-bottom: 1px solid var(--border-color); }
.day-end li:last-child { border-bottom: 0; }
.day-end-count { min-width: 2.5em; text-align: right; font-weight: 600; font-variant-numeric: tabular-nums; }
.day-end-title { flex: 0 1 15em; }
.day-end-refs { flex: 1 1 12em; min-width: 0; overflow-wrap: anywhere; color: var(--text-muted); }
.day-end-clear { margin: 12px 0 0; color: var(--text-muted); font-size: 13.5px; }
.day-end-done { padding: 28px 16px; margin: 0; text-align: center; font-size: 18px; font-weight: 600; }
`);

let opened = ''; // the line last opened: Back puts the cursor on it again

export async function renderDayEndView(container) {
  const res = await apiFetch('/api/v1/day-end').catch(() => null);
  const day = res && res.ok ? await res.json().catch(() => null) : null;
  if (!day) {
    if (res && !res.ok) await showApiError(res, 'Unable to load the day end.', 'Day End');
    renderErrorPanel(container, 'Unable to load the day end.', () => renderView('day-end'));
    return;
  }
  const open = day.open || [], clear = day.clear || [], failed = day.failed || [];
  container.innerHTML = `
    <div class="page-header"><div class="page-title-section"><h1 class="page-title">Day End</h1></div>
      <span class="page-section-actions">${txnContext()}<button type="button" class="btn btn-outline" id="day-end-refresh">Refresh</button></span></div>
    ${failed.length ? `<p role="alert"><span class="badge badge-warning">Not checked</span> ${failed.map(esc).join(' · ')}</p>` : ''}
    <div class="table-panel">${open.length ? `<ul class="day-end">${open.map((l, i) => `
      <li><span class="day-end-count">${formatNumber(l.count)}</span><span class="day-end-title">${esc(l.title)}${l.late ? ' <span class="badge badge-warning">Since ' + esc(formatDateTime(l.since, true)) + '</span>' : ''}</span>
        <span class="day-end-refs">${esc(l.refs)}${l.count > 3 ? ' …' : ''}</span>
        <button type="button" class="btn btn-sm btn-outline" data-day-end="${i}" aria-label="Open ${esc(l.title)}">Open</button></li>`).join('')}</ul>`
    : `<p class="day-end-done" role="status">${failed.length ? 'Nothing else open' : clear.length ? 'All clear' : 'Nothing here for your role'}</p>`}</div>
    ${open.length && clear.length ? `<p class="day-end-clear">Clear: ${clear.map(esc).join(' · ')}</p>` : ''}`;
  container.querySelector('#day-end-refresh').addEventListener('click', () => renderView('day-end'));
  // 578.5: each line opens its own queue at this store, not the screen's whole list.
  container.querySelectorAll('[data-day-end]').forEach(b => b.addEventListener('click', () => {
    opened = open[Number(b.dataset.dayEnd)].key;
    window.openViewLink(open[Number(b.dataset.dayEnd)].view);
  }));
  if (opened) {
    const at = open.findIndex(l => l.key === opened);
    (container.querySelector(`[data-day-end="${at}"]`) || container.querySelector('#day-end-refresh')).focus(); // gone: it is done
    opened = '';
  }
}
