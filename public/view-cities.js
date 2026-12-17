// Cities (563.2): the City master's own page, opened by Settings > City.
// The list is the built-in cities with the client's own over them, so it is
// full from the first day. New adds a city; opening one renames it, gives it
// other names to be found by, or switches it off. Opening a built-in city
// saves the change as the client's own record (engines/cities.go).

const search = new URL(import.meta.url).search;
const SCREEN = 'cities';
const PAGE = 50;
const esc = (v) => escapeHTMLText(String(v ?? ''));
const view = { q: '', state: '', status: '', offset: 0 };

export async function renderCitiesView(container) {
  const [{ txnPagedSection, txnRestorePane, txnDone }, pickers] = await Promise.all([
    import('./txn-screen.js' + search), loadPickers()]);
  const canAdd = canCreateDoctype('City');
  let editing = null; // the City on the form, null for a new one

  const list = document.createElement('div');
  list.className = 'table-panel';
  list.innerHTML = `<div class="txn-list-bar">
      <span data-city-state></span>
      <select class="form-select" data-city-status aria-label="Show"><option value="">All</option><option value="Active">Active</option><option value="Inactive">Switched off</option></select>
      <input type="search" class="form-input" data-city-q placeholder="City, other name or district" aria-label="Search" autocomplete="off">
      <span class="txn-list-range"></span>
      <span class="txn-list-pager"><button type="button" class="btn btn-outline btn-sm" data-city-prev>Previous</button><button type="button" class="btn btn-outline btn-sm" data-city-next>Next</button></span>
    </div><div data-city-rows></div>`;
  const stateFilter = pickers.buildStateSelect({ name: 'city_state_filter', value: view.state });
  stateFilter.setAttribute('aria-label', 'State');
  delete stateFilter.dataset.stateField;
  stateFilter.options[0].textContent = 'All states';
  list.querySelector('[data-city-state]').replaceWith(stateFilter);
  const statusFilter = list.querySelector('[data-city-status]');
  statusFilter.value = view.status;
  const box = list.querySelector('[data-city-q]');
  box.value = view.q;

  const form = document.createElement('form');
  form.className = 'table-panel';
  form.style.padding = '20px';
  form.noValidate = true;
  const field = (name, label, attrs = '') => `<div class="form-group"><label class="form-label" for="city-f-${name}">${label}</label><input id="city-f-${name}" name="${name}" class="form-input" maxlength="120" autocomplete="off" ${attrs}></div>`;
  form.innerHTML = `<div class="form-section-grid">
      ${field('city_name', 'City *')}
      <div class="form-group"><label class="form-label" for="city-f-state">State *</label><span data-city-state></span></div>
      ${field('district', 'District')}
      ${field('also', 'Other names', 'placeholder="Bangalore, Bengalooru"')}
      <div class="form-group"><label class="form-label" for="city-f-status">Status</label><select id="city-f-status" name="status" class="form-select"><option value="Active">Active</option><option value="Inactive">Switched off</option></select></div>
    </div>
    <div class="login-error hidden" role="alert"></div>
    <div class="form-actions"><button type="submit" class="btn btn-primary">Save</button></div>`;
  form.querySelector('[data-city-state]').replaceWith(pickers.buildStateSelect({ id: 'city-f-state', name: 'state', value: '' }));
  form.querySelector('.form-actions').style.marginTop = '16px';
  const f = form.elements;
  const error = form.querySelector('.login-error');

  const section = txnPagedSection({ id: SCREEN, title: 'Cities', page: 'City', count: 0, newLabel: 'New', form, list });
  if (!canAdd) section.querySelector('.page-section-actions')?.remove();
  container.replaceChildren(section);

  function show(city) {
    editing = city;
    f.city_name.value = city ? city.name : '';
    f.state.value = city ? city.state : '';
    f.district.value = (city && city.district) || '';
    f.also.value = (city && city.also) || '';
    f.status.value = city ? city.status : 'Active';
    error.classList.add('hidden');
    form.querySelector('[type="submit"]').classList.toggle('hidden', !(city ? canDo('update', 'City') : canAdd));
  }

  let asked = 0;
  async function draw() {
    const mine = ++asked;
    const params = new URLSearchParams({ page_size: PAGE, offset: view.offset, q: view.q, state: view.state, status: view.status });
    const res = await apiFetch(`/api/v1/cities?${params}`);
    const rows = list.querySelector('[data-city-rows]');
    if (mine !== asked || !res) return;
    if (!res.ok) { rows.innerHTML = `<p class="text-center py-8 text-muted">${esc(await getErrorMessage(res, 'The cities could not be loaded.'))}</p>`; return; }
    const data = await res.json();
    section.querySelectorAll('.txn-count').forEach(c => { c.textContent = formatNumber(data.total); });
    const last = view.offset + data.rows.length;
    list.querySelector('.txn-list-range').textContent = data.total ? `${view.offset + 1}-${last} of ${formatNumber(data.total)}` : '';
    list.querySelector('[data-city-prev]').disabled = view.offset === 0;
    list.querySelector('[data-city-next]').disabled = last >= data.total;
    rows.innerHTML = data.rows.length ? `<div class="table-wrapper"><table><thead><tr><th>City</th><th>State</th><th>District</th><th>Other names</th><th>Status</th></tr></thead><tbody>${data.rows.map((c, i) =>
      `<tr><td><a href="#" class="doc-link" data-city="${i}">${esc(c.name)}</a></td><td>${esc(c.state)}</td><td>${esc(c.district)}</td><td>${esc((c.also || '').split(',').join(', '))}</td><td><span class="badge ${c.status === 'Inactive' ? 'badge-secondary' : 'badge-success'}">${c.status === 'Inactive' ? 'Switched off' : 'Active'}</span></td></tr>`).join('')}</tbody></table></div>`
      : '<p class="text-center py-8 text-muted">No city matches.</p>';
    rows.querySelectorAll('[data-city]').forEach(b => b.addEventListener('click', (e) => {
      e.preventDefault();
      show(data.rows[Number(b.dataset.city)]);
      window.txnShowPane(`${SCREEN}:new`);
    }));
  }
  const again = () => { view.offset = 0; draw(); };
  let wait = null;
  box.addEventListener('input', () => { clearTimeout(wait); wait = setTimeout(() => { view.q = box.value.trim(); again(); }, 250); });
  stateFilter.addEventListener('change', () => { view.state = stateFilter.value; again(); });
  statusFilter.addEventListener('change', () => { view.status = statusFilter.value; again(); });
  list.querySelector('[data-city-prev]').addEventListener('click', () => { view.offset = Math.max(0, view.offset - PAGE); draw(); });
  list.querySelector('[data-city-next]').addEventListener('click', () => { view.offset += PAGE; draw(); });
  section.querySelector('.page-section-actions')?.addEventListener('click', () => show(null));

  form.addEventListener('submit', (e) => {
    e.preventDefault();
    const fail = (msg) => { error.textContent = msg; error.classList.remove('hidden'); };
    const body = { name: f.city_name.value.trim(), state: f.state.value, district: f.district.value.trim(),
      also: f.also.value.split(',').map(s => s.trim()).filter(Boolean).join(','), status: f.status.value };
    if (!body.name || !body.state) { fail('Enter the city and its state.'); return; }
    if (editing && editing.key) body.builtin = editing.key;
    guardAgainstDoubleSubmit(form.querySelector('[type="submit"]'), 'Saving...', async () => {
      const id = editing && editing.id;
      if (id) body.code = id;
      const res = await apiFetch(id ? `/api/v1/doc/City/${encodeURIComponent(id)}` : '/api/v1/doc/City', { method: 'POST', body: JSON.stringify(body) });
      if (!res) return;
      if (!res.ok) { fail(await getErrorMessage(res, 'The city was not saved.')); return; }
      showToast(`${body.name} saved.`, { variant: 'success' });
      pickers.forgetCityList();
      show(null);
      txnDone(SCREEN);
      draw();
    });
  });

  show(null);
  txnRestorePane(SCREEN);
  await draw();
}
