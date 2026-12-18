// 578.1: a read that failed is never shown as an empty list or a zero.
//
// Most screens draw `res.ok ? rows : []`, so a server error used to read "No
// payslips yet". apiFetch keeps the open screen's failed reads (failedReads in
// app.js), and this file, loaded at sign-in, says so on the screen: one line
// with Try again, and every empty row, "No ..." line and zero count on it reads
// as not loaded until the reads answer. Rows that did come stay as they are.
// A screen that shows its own failure panel or Try Again button is left alone.

const STRIP = 'failed-reads';
const SAYS_EMPTY = /^(no|nothing|none)\b(?!\.)/i;
let watch = null;

const leafText = el => (el.childElementCount ? '' : el.textContent.trim());
const ownRetry = root => [...root.querySelectorAll('button')].some(b => b.parentElement.id !== STRIP && /^try again$/i.test(b.textContent.trim()));

// correct rewords what claims there is nothing. Which read fed which list is not
// known, so a list that really is empty also waits for the retry to say so.
function correct(root) {
  root.querySelectorAll('tbody > tr:only-child > td[colspan]:only-child').forEach(td => {
    if (!td.querySelector('button, input, select, progress') && SAYS_EMPTY.test(td.textContent.trim())) td.textContent = 'Not loaded';
  });
  root.querySelectorAll('p, li, div').forEach(el => {
    const text = leafText(el);
    if (text && text.length <= 80 && SAYS_EMPTY.test(text)) el.textContent = 'Not loaded';
  });
  root.querySelectorAll('.txn-count, .stat-val, .crm-tile-value, .crm-count').forEach(el => {
    if (el.closest('.home-today-tile')) return; // Home's tiles say it themselves (view-dashboards.js)
    if (/^\D{0,4}0([.,]0+)?$/.test(leafText(el))) el.textContent = '–';
  });
}

async function again(button) {
  const { rerenderKeeping } = await loadViewModule('./view-store.js');
  await guardAgainstDoubleSubmit(button, 'Loading…', () => rerenderKeeping(currentView + (currentViewTab ? `:${currentViewTab}` : '')));
}

function drawStrip(root) {
  if (document.getElementById(STRIP) || ownRetry(root)) return;
  const strip = document.createElement('div');
  strip.id = STRIP;
  strip.setAttribute('role', 'alert');
  strip.innerHTML = '<span>Some of this page could not be loaded.</span><button type="button" class="btn btn-outline btn-sm">Try again</button>';
  strip.querySelector('button').addEventListener('click', e => again(e.currentTarget));
  root.prepend(strip);
}

// showFailedReads puts the screen in step with failedReads: app.js calls it when
// a read of the open screen fails or answers, and when a screen is put on show.
export function showFailedReads() {
  const root = document.getElementById('view-root');
  watch?.disconnect();
  watch = null;
  if (!failedReads.size || root.querySelector('.state-error')) { document.getElementById(STRIP)?.remove(); return; }
  drawStrip(root);
  correct(root);
  // The screen draws the failed read's section after this, or is drawn again.
  watch = new MutationObserver(showFailedReads);
  watch.observe(root, { childList: true, subtree: true });
}
