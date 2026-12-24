// A live guide (items 648.4, 648.8): walks a person through a task on the real
// screen, one instruction at a time, with the control outlined and the form
// left theirs to use. It moves on when the ERP shows the step was done - a box
// filled, a save the server accepted, the record's own status - never because
// a button was pressed. It presses nothing itself. The guides come from
// engines/guide_tours.json. The rules at the top are plain functions, checked
// by guide-steps.test.mjs.

const V = new URL(import.meta.url).search;

// --- The rules -----------------------------------------------------------------------

/** A request's path, without the site and the query. */
export const pathOf = url => String(url || '').replace(/^https?:\/\/[^/]+/i, '').split(/[?#]/)[0];
const fits = (step, status) => !step.when || step.when.includes(status);
/** The step after i for a record in this status; steps.length when none is left. */
export function nextStep(tour, i, status) {
  let k = i + 1;
  while (k < tour.steps.length && !(status ? fits(tour.steps[k], status) : true)) k++;
  return k;
}
/** Where a guide starts for a record already on file; -1 when nothing is left to do. */
export function startAt(tour, status) {
  const k = tour.steps.findIndex(s => s.when && s.when.includes(status));
  if (k >= 0) return k;
  if (tour.query) return 0;
  return tour.steps[0].when && /^(?:Reserved|Allocated|Pending|Processing|Confirmed|Picked|Packed)/i.test(status) ? tour.steps.findIndex(s => !s.when) : -1;
}
/**
 * Has the ERP shown this step is done? now = { see, value, before, enabled,
 * touched, status, wrote }. A box already filled counts once it is changed or
 * left; until then the person says Next.
 */
export function shows(step, now) {
  const d = step.done;
  if (d.status) return !!now.status && (d.status.includes(now.status) || (!!step.when && !step.when.includes(now.status)));
  if (d.write) return !!now.wrote && new RegExp(d.write).test(now.wrote);
  if (d.filled) return !!now.value && (now.touched || now.value !== now.before);
  if (d.enabled) return !!now.enabled;
  return d.see ? !!now.see : false;
}
/** Steps the ERP itself must confirm. Going past one is said, not counted. */
export const proven = step => !!(step.done.write || step.done.status);
/** The step to go back to: { i } or { i: 0, changed: true } when the guide has changed since. */
export function resumeAt(tour, saved) {
  if (!saved || saved.v !== tour.version) return { i: 0, changed: !!saved };
  const i = tour.steps.findIndex(s => s.id === saved.step);
  return i < 0 ? { i: 0, changed: true } : { i };
}

// --- On the screen --------------------------------------------------------------------

const shown = el => !!el && (el.offsetParent !== null || getComputedStyle(el).position === 'fixed');
const outside = el => !el.closest('.guide-dock, .guide-panel');
const first = css => [...document.querySelectorAll(css)].filter(outside).find(shown) || null;
const plain = s => String(s || '').replace(/\s+/g, ' ').trim().toLowerCase().replace(/^[^a-z0-9]+|[^a-z0-9)]+$/g, '');

/**
 * ui = what guide-assist.js lends: esc, seen, label, allowed(tour), why(doctype,
 * id), find(number), signal, keep(key, data), open(menu, tour, record), done(tour), leave().
 */
export async function liveGuide(ui) {
  const act = await import('./guide-act.js' + V);
  let run = null; // { tour, i, rec, status, box, before, touched, wrote, skipped, at, timer }

  function locate(step) {
    const a = step.at;
    if (a.css) return first(a.css);
    if (a.button) return act.buttonsIn(document.getElementById('view-root')).find(b => plain(b.label) === plain(a.button))?.el || null;
    const rows = [...document.querySelectorAll('#view-root tbody tr, #view-root [data-row], #view-root .record-card')].filter(shown);
    const mine = run.rec ? rows.filter(r => r.textContent.includes(run.rec.no) || r.textContent.includes(run.rec.id) || [...r.querySelectorAll('[data-act-args]')].some(b => b.dataset.actArgs.includes(`"${run.rec.id}"`))) : rows;
    for (const row of mine) {
      if (a.rowcss) { const el = row.querySelector(a.rowcss); if (el) return shown(el) ? el : row; continue; }
      const names = a.row.split('|').map(plain), b = act.buttonsIn(row).find(x => names.includes(plain(x.label)));
      if (b) return shown(b.el) ? b.el : row.querySelector('.row-menu-btn') || row; // inside its "..." menu
    }
    return null;
  }
  const valueOf = css => { const el = first(css); return el ? (el.type === 'checkbox' ? (el.checked ? '1' : '') : String(el.value || '').trim()) : ''; };
  function light(el) {
    document.querySelectorAll('.guide-here').forEach(x => { if (x !== el) x.classList.remove('guide-here'); });
    if (el && !el.classList.contains('guide-here')) el.classList.add('guide-here');
  }
  const step = () => run.tour.steps[run.i];

  async function readStatus() {
    if (!run?.rec) return;
    const mine = run, got = await ui.why(mine.rec.doctype, mine.rec.id).catch(() => null);
    if (mine !== run) return;
    if (got) { if (got.number) mine.rec.no = got.number; mine.status = got.status; mine.reasons = got.reasons || []; mine.offline = false; } else mine.offline = true;
  }
  function save(paused = false) {
    if (!run) return;
    ui.keep(`tour:${run.tour.id}`, { v: run.tour.version, step: step().id, rec: run.rec || undefined, at: Date.now(), paused });
  }

  function enter(i) {
    run.i = i;
    if (i >= run.tour.steps.length) return finish();
    const s = step();
    Object.assign(run, { before: s.done.filled ? valueOf(s.done.filled) : '', touched: false, wrote: '', at: performance.now(), found: undefined, asked: 0 });
    save();
    draw();
    tick();
  }
  const move = () => enter(nextStep(run.tour, run.i, run.status));

  function finish() {
    const { tour, box, rec, status, skipped } = run, end = stop();
    ui.keep(`tour:${tour.id}`, {});
    if (!skipped) { ui.signal('done', `tour:${tour.id}`, { version: tour.version }); ui.done(tour); }
    const links = [];
    if (rec) links.push({ label: `Why is it ${status || 'waiting'}?`, run: () => ui.explain(rec) });
    tour.related.forEach(id => { const t = ui.tour(id); if (t && ui.allowed(t)) links.push({ label: `Next: ${t.title}`, run: () => ui.start(t) }); });
    ui.card(box, { title: tour.title, text: skipped ? `The guide has ended. The ERP has not confirmed every step.${status ? ` It is ${status}.` : ''}` : `Done. ${tour.result}`, links });
    return end;
  }
  function stop() {
    if (!run) return;
    clearInterval(run.timer);
    light(null);
    run = null;
  }

  function draw() {
    const { tour, box, i } = run, s = step(), esc = ui.esc;
    box.onclick = null;
    box.innerHTML = `<section class="guide-steps" aria-label="${esc(tour.title)}">
      <div class="guide-steps-top"><strong>${esc(tour.title)}</strong><span>${i + 1} of ${tour.steps.length}</span></div>
      <progress max="${tour.steps.length}" value="${i}" aria-label="Progress"></progress>
      ${run.rec ? `<p class="guide-steps-rec">${esc(run.rec.no)}${run.status ? ` · ${esc(run.status)}` : ''}</p>` : ''}
      <p class="guide-steps-do" role="status">${esc(s.do)}</p>
      ${s.why ? `<p class="guide-steps-why">${esc(s.why)}</p>` : ''}
      <div class="guide-steps-note"></div>
      <div class="ask-actions"><button type="button" class="btn btn-secondary btn-sm" data-s="show">Show me</button>
        <button type="button" class="btn btn-outline btn-sm" data-s="next">${proven(s) ? 'Skip' : 'Next'}</button>
        <button type="button" class="btn btn-outline btn-sm" data-s="pause">Pause</button>
        <button type="button" class="btn btn-outline btn-sm" data-s="stop">Stop</button></div></section>`;
    box.onclick = async e => {
      const k = e.target.closest('[data-s]')?.dataset.s;
      if (!k || !run) return;
      if (k === 'show') return await showMe();
      if (k === 'next') { if (proven(s)) run.skipped = true; return move(); }
      if (k === 'open') return await goThere();
      if (k === 'again') { await readStatus(); if (run) { draw(); tick(); } return; }
      const t = run.tour;
      if (k === 'pause') { save(true); stop(); ui.card(box, { title: t.title, text: 'Paused.', links: [{ label: 'Continue', run: () => ui.resume(t) }] }); return; }
      ui.signal('drop', `tour:${t.id}`, { step: s.id, version: t.version });
      ui.keep(`tour:${t.id}`, {});
      stop();
      ui.leave(box);
    };
  }
  function note(html) {
    const el = run.box.querySelector('.guide-steps-note');
    if (el && el.innerHTML !== html) el.innerHTML = html;
  }
  async function goThere() {
    const mine = run, s = step();
    await ui.open(s.menu || mine.tour.menu, mine.tour, mine.rec);
    if (mine === run) { mine.at = performance.now(); tick(); }
  }
  async function showMe() {
    let el = locate(step());
    if (!el) { await goThere(); el = run && await act.until(() => run && locate(step()), 4000); }
    if (!el) return;
    el.scrollIntoView({ block: 'center', behavior: 'smooth' });
    (el.matches('input, select, textarea, button, a') ? el : el.querySelector('input, select, textarea, button, a'))?.focus({ preventScroll: true });
  }

  let polling = false;
  function tick() {
    if (!run) return;
    if (!run.box.isConnected) { save(true); stop(); return; }
    if (!ui.allowed(run.tour)) { const box = run.box, t = run.tour; stop(); ui.card(box, { title: t.title, text: 'You can no longer use this screen.', links: [] }); return; }
    const s = step(), d = s.done;
    const now = { see: d.see && first(d.see), value: d.filled ? valueOf(d.filled) : '', before: run.before, touched: run.touched, status: run.status, wrote: run.wrote,
      enabled: d.enabled && (el => !!el && !el.disabled)(first(d.enabled)) };
    if (shows(s, now)) { move(); return; }
    const el = locate(s);
    light(el);
    if (!!el !== run.found) {
      if (el && run.found === undefined) el.scrollIntoView({ block: 'nearest' });
      if (el || performance.now() - run.at > 1500) run.found = !!el;
    }
    const menu = s.menu || run.tour.menu, there = ui.seen(menu), name = ui.menuName(menu), bits = [];
    if (run.offline) bits.push('<span>The ERP did not answer.</span> <button type="button" class="guide-undo" data-s="again">Retry</button>');
    if (run.found === false) bits.push(there ? `<span>It is on ${ui.esc(name)}.</span> <button type="button" class="guide-undo" data-s="open">Open ${ui.esc(name)}</button>` : `<span>Someone with ${ui.esc(name)} does this.</span>`);
    if (el?.disabled && d.write && !/(?:\.{3}|…)\s*$/.test(el.textContent)) // "Saving..." is not an unfinished form
      bits.push('<span>It is off until the form is complete.</span>');
    if (d.status) (run.reasons || []).slice(0, 2).forEach(r => bits.push(`<span>${ui.esc(r.text)}${r.fix ? ` ${ui.esc(r.fix)}` : ''}</span>`));
    note(bits.join('<br>'));
    // A step on the record waits for the record: ask it now and then while someone looks.
    if (d.status && run.rec && !polling && !document.hidden && performance.now() - run.asked > 5000) {
      polling = true; run.asked = performance.now();
      const was = run.status;
      readStatus().finally(() => { polling = false; if (run && run.status !== was) { draw(); tick(); } });
    }
  }

  document.addEventListener('change', e => { if (run && step().done.filled && e.target.matches?.(step().done.filled)) { run.touched = true; setTimeout(tick, 60); } }, true);
  window.addEventListener('erp:write', e => {
    if (!run) return;
    const { url, response, body } = e.detail || {}, path = pathOf(url), mine = run;
    if (!response?.ok || /"preview":true/.test(body || '')) return; // a preview saves nothing
    const s = step(), hit = s.done.write && new RegExp(s.done.write).test(path);
    if (!hit) { if (s.done.status) { run.asked = 0; setTimeout(tick, 400); } return; }
    (async () => {
      const b = await response.clone().json().catch(() => null), no = b && typeof b === 'object' ? String(b.id || b.document_id || b.number || '') : '';
      if (no && !mine.rec && mine.tour.doctype) { const got = await ui.find(no); mine.rec = got ? { doctype: got.doctype, id: got.id, no } : { doctype: mine.tour.doctype, id: no, no }; }
      if (mine !== run || step() !== s) return;
      await readStatus();
      if (mine !== run || step() !== s) return;
      run.wrote = path;
      tick();
    })();
  });

  return {
    running: () => run?.tour || null,
    stop: () => { save(true); stop(); },
    /** Starts, or goes on from `saved`; rec is the record it is about. */
    async start(box, tour, { rec = null, saved = null } = {}) {
      stop();
      const back = saved ? resumeAt(tour, saved) : null;
      run = { tour, box, rec: rec || (back && !back.changed && saved.rec) || null, status: '', i: 0 };
      const mine = run;
      if (run.rec) await readStatus();
      if (mine !== run) return;
      let i = back ? back.i : 0;
      if (run.rec && !(back && run.offline)) {
        i = run.offline ? 0 : startAt(tour, run.status);
        if (i < 0) { const r = run.rec, s = run.status; stop(); ui.keep(`tour:${tour.id}`, {}); ui.card(box, { title: tour.title, text: `${r.no} is ${s}. Nothing is left to do.`, links: [{ label: 'Explain it', run: () => ui.explain(r) }] }); return; }
      }
      run.timer = setInterval(tick, 500);
      const menu = tour.steps[i].menu || tour.menu;
      if (!locate(tour.steps[i])) await ui.open(menu, tour, run.rec);
      if (mine !== run) return;
      enter(i);
      if (back?.changed) note('<span>This guide has changed. It starts again.</span>');
    },
  };
}
