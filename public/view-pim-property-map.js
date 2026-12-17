// Property map (573.6): one line per property - what fills it, how many items
// have it, and which templates and channels it goes to.
// Lazy: loaded by view-pim.js for the 'property-map' page.
const v = new URL(import.meta.url).search;
const { holds } = await import('./formula-box.js' + v);
await loadViewStyles('view-pim-templates.css');

const esc = x => escapeHTMLText(x == null ? '' : String(x));
const PAGE_OF = { rule: 'pim:value-rules', import: 'pim:import-templates', export: 'pim:export-templates' };
const WORD = { rule: 'Rule', import: 'Import', export: 'Export', channel: 'Channel' };
const SHOW = {
  empty: ['Empty on every item', r => !r.filled],
  unfilled: ['Nothing fills it', r => !r.from.length],
  unused: ['Goes nowhere', r => !r.to.length],
};

export async function renderPropertyMap(container) {
  const res = await apiFetch('/api/v1/pim/property-map');
  if (!res) return;
  if (!res.ok) { renderErrorPanel(container, 'Unable to load the property map.', () => renderView('pim:property-map')); return; }
  const map = await res.json();
  const el = document.createElement('div');
  el.className = 'table-panel pm-map';
  el.innerHTML = `<div class="pm-find"><input type="search" class="form-input" id="pm-find" placeholder="Find" aria-label="Find a property">
      <select class="form-input" id="pm-group" aria-label="Kind"><option value="">All kinds</option>${[...new Set(map.rows.map(r => r.group))].map(g => `<option>${esc(g)}</option>`).join('')}</select>
      <select class="form-input" id="pm-show" aria-label="Show"><option value="">All</option>${Object.entries(SHOW).map(([k, [label]]) => `<option value="${k}">${label}</option>`).join('')}</select></div>
    <div class="table-wrapper"><table><thead><tr><th>Property</th><th>Kind</th><th>Filled</th><th>Comes from</th><th>Goes to</th></tr></thead><tbody></tbody></table></div>`;
  container.appendChild(el);

  const n = x => Number(x || 0).toLocaleString('en-IN');
  const links = list => `<div class="pm-links">${list.map(l => `<button type="button" class="link-btn" data-pm="${esc(l.kind)}" data-id="${esc(l.id)}" title="${esc(l.as || '')}">${WORD[l.kind]}: ${esc(l.name)}</button>`).join('')}</div>`;
  const q = id => el.querySelector(id).value;
  const draw = () => {
    const find = q('#pm-find'), group = q('#pm-group'), show = SHOW[q('#pm-show')];
    const rows = map.rows.filter(r => holds(find, r.name, r.label) && (!group || r.group === group) && (!show || show[1](r)));
    el.querySelector('tbody').innerHTML = rows.map(r => `<tr><td><strong>${esc(r.label)}</strong><div class="text-muted">${esc(r.name)}</div></td><td>${esc(r.group)}</td>
      <td>${n(r.filled)} of ${n(map.items)}</td><td data-name="Comes from">${links(r.from)}</td><td data-name="Goes to">${links(r.to)}</td></tr>`).join('') || '<tr><td colspan="5" class="text-muted">None</td></tr>';
  };
  draw();
  el.querySelector('.pm-find').addEventListener('input', draw);
  el.addEventListener('click', e => {
    const b = e.target.closest('[data-pm]');
    if (!b) return;
    const view = PAGE_OF[b.dataset.pm];
    if (!view) { window.openSetupDoctype('ChannelFieldMap', b.dataset.id); return; }
    window.pimOpenRecord = { view, id: b.dataset.id };
    renderView(view);
  });
}
