// 617.3 (owner, ask 617, 2026-12-20: "I can one screen access also to anyone,
// Make access that detailed and functional"): the role page's Screens, Reports
// and Rights tabs. view-roles.js keeps the draft, the Record types tab and Save;
// this draws one tick per screen, report or right on the same draft, under the
// names the server stores them by ("screen:menu-grn", "report:trial-balance",
// "right:finance.post").
//
// An item follows the role's record types and template until somebody ticks it:
// a tick then gives it alone, and clearing one the record types give refuses it.
// The menu rules that decide it for a signed-in user (screenOpen in app.js)
// decide it here too, asked for this role instead.

const VERBS = [['c', 'Create'], ['u', 'Update'], ['d', 'Delete']];
let data = null; // GET /admin/roles/access for the role on the page
let ctx = null;  // { draft, blank, filter, changed }

export async function loadRoleAccess(role) {
  const res = await apiFetch('/api/v1/admin/roles/access?role=' + encodeURIComponent(role));
  if (!res || !res.ok) { await showApiError(res, 'Could not load the role.'); return false; }
  data = await res.json();
  return true;
}
export const bindRoleAccess = context => { ctx = context; };
export const rightLabel = key => (data?.rights || []).find(r => r.key === key)?.label || key;

const item = key => ctx.draft.get(key);
const typeHas = (type, verb) => !!ctx.draft.get(type)?.[verb];
function put(key, next) { ctx.draft.set(key, { ...ctx.blank(), ...next }); }

// Whose access the menu rules are asked about: the role on this page, as ticked.
function roleAsUser() {
  const refusedReports = item('screen:menu-reports')?.x;
  return {
    isAdmin: false, isSuperAdmin: false, isOperator: false,
    doctypes: { has: d => typeHas(d, 'r') }, update: { has: d => typeHas(d, 'u') }, capabilities: { has: hasRight },
    screens: refusedReports ? { 'menu-reports': false } : {}
  };
}
function hasRight(key) {
  const i = item('right:' + key);
  return i?.r || (!i?.x && data.template_rights.includes(key));
}

// follows: what the item is without a tick of its own.
function follows(kind, id) {
  if (kind === 'right') return data.template_rights.includes(id);
  if (kind === 'report') return !item('screen:menu-reports')?.x && !!data.reports.find(r => r.id === id)?.open;
  const user = roleAsUser();
  if (id === 'menu-reports') user.screens = {};
  return screenOpen(id, user);
}
function isOn(kind, id) {
  const i = item(`${kind}:${id}`);
  return i?.r ? true : i?.x ? false : follows(kind, id);
}
function setOn(kind, id, on) {
  const key = `${kind}:${id}`;
  if (follows(kind, id) === on) put(key, {});
  else put(key, on ? { r: true } : { x: true });
}
// Create, Update and Delete act on the screen's own records: on the role's
// record type where it already reads them, else on this screen's tick alone.
const verbOn = (id, verb) => !!item('screen:' + id)?.[verb] || (data.screens[id].types || []).some(t => typeHas(t, verb));
function setVerb(id, verb, on) {
  const key = 'screen:' + id, i = item(key), types = data.screens[id].types || [];
  if (!on) {
    if (i?.[verb]) put(key, { ...i, [verb]: false });
    types.filter(t => typeHas(t, verb)).forEach(t => ctx.draft.set(t, { ...ctx.draft.get(t), [verb]: false }));
    return;
  }
  const read = types.filter(t => typeHas(t, 'r'));
  if (read.length && !i?.r && isOn('screen', id)) read.forEach(t => ctx.draft.set(t, { ...ctx.draft.get(t), [verb]: true }));
  else put(key, { ...(i || {}), r: true, x: false, [verb]: true });
}

const text = el => (el?.querySelector('span')?.textContent || el?.textContent || '').trim();
// Every screen of this client in sidebar order, under its menu's name.
function screenGroups() {
  const groups = new Map();
  document.querySelectorAll('#app-sidebar a.menu-item[id^="menu-"]').forEach(a => {
    const s = data.screens[a.id];
    if (!s || a.closest('#fav-flyout, .module-hidden')) return;
    const menu = text(a.closest('.has-flyout')?.querySelector('.menu-item-group')) || 'General';
    const group = a.id === 'menu-reports' || a.id === 'menu-approvals' ? 'General' : menu;
    if (!groups.has(group)) groups.set(group, []);
    const parent = text(a.closest('.has-subflyout')?.querySelector('.submenu-parent'));
    const name = a.id === 'menu-reports' ? 'Reports' : text(a);
    groups.get(group).push({ id: a.id, label: parent ? `${parent} · ${name}` : name, locked: s.locked, always: s.always, needs: s.needs, verbs: (s.types || []).length > 0 });
  });
  return [...groups];
}
function reportGroups() {
  const names = new Map((state.activeDoctypes || []).map(d => [d.module_key, d.module]));
  const groups = new Map();
  for (const r of data.reports) {
    const group = names.get(r.module) || (r.module ? r.module.replace(/^./, c => c.toUpperCase()).replace(/_/g, ' ') : 'General');
    if (!groups.has(group)) groups.set(group, []);
    groups.get(group).push({ id: r.id, label: r.number ? `${r.number} · ${r.label}` : r.label });
  }
  for (const list of groups.values()) list.sort((a, b) => a.label.localeCompare(b.label, undefined, { numeric: true }));
  return [...groups].sort(([a], [b]) => a.localeCompare(b));
}
const TABS = {
  screen: { find: 'Find a screen', head: 'Module / screen', groups: screenGroups },
  report: { find: 'Find a report', head: 'Module / report', groups: reportGroups },
  right: { find: 'Find a right', head: 'Right', groups: () => [['', data.rights.map(r => ({ id: r.key, label: r.label }))]] }
};
export const accessTabHint = kind => TABS[kind].find;
export const accessTabGroups = kind => TABS[kind].groups().map(([g]) => g);

const box = (attrs, on, label, off) => `<input type="checkbox" ${attrs}${on ? ' checked' : ''}${off ? ' disabled' : ''} aria-label="${escapeHTMLText(label)}">`;

// drawAccessTab writes one tab's table into host; expanded holds the open groups.
export function drawAccessTab(kind, host, expanded) {
  const verbs = kind === 'screen' ? VERBS : [], q = ctx.filter().trim().toLowerCase();
  let rows = '';
  for (const [group, all] of TABS[kind].groups()) {
    const hit = !q || group.toLowerCase().includes(q);
    const list = hit ? all : all.filter(x => x.label.toLowerCase().includes(q));
    if (!list.length) continue;
    const open = !group || expanded.has(group) || (!!q && !hit);
    const can = all.filter(x => !x.locked && !x.always), n = can.filter(x => isOn(kind, x.id)).length;
    if (group) {
      rows += `<tr class="roles-mod"><td><button type="button" class="roles-caret" data-group="${escapeHTMLText(group)}" aria-expanded="${open}">${escapeHTMLText(group)} <span class="roles-count">${n} of ${can.length}</span></button></td>
        <td class="roles-col">${can.length ? box(`data-all="${escapeHTMLText(group)}"${n && n < can.length ? ' data-some' : ''}`, n === can.length, `${group}: all`) : ''}</td>${verbs.map(() => '<td class="roles-col"></td>').join('')}</tr>`;
    }
    if (open) rows += list.map(x => row(kind, x, verbs)).join('');
  }
  host.innerHTML = `<table class="roles-matrix"><thead><tr><th>${TABS[kind].head}</th><th class="roles-col">Open</th>${verbs.map(([, l]) => `<th class="roles-col">${l}</th>`).join('')}</tr></thead>
    <tbody>${rows || `<tr><td colspan="${verbs.length + 2}" class="roles-muted s-65f9d5">Nothing matches "${escapeHTMLText(ctx.filter())}".</td></tr>`}</tbody></table>`;
  host.querySelectorAll('[data-some]').forEach(b => { b.indeterminate = true; });
  host.onchange = e => {
    const b = e.target, id = b.dataset.item;
    if (b.dataset.all != null) TABS[kind].groups().find(([g]) => g === b.dataset.all)[1].filter(x => !x.locked && !x.always).forEach(x => setOn(kind, x.id, b.checked));
    else if (b.dataset.verb) setVerb(id, b.dataset.verb, b.checked);
    else if (id) setOn(kind, id, b.checked);
    else return;
    const again = b.dataset.all != null ? `[data-all="${CSS.escape(b.dataset.all)}"]` : `[data-item="${CSS.escape(id)}"]${b.dataset.verb ? `[data-verb="${b.dataset.verb}"]` : ':not([data-verb])'}`;
    drawAccessTab(kind, host, expanded);
    host.querySelector(again)?.focus();
    ctx.changed();
  };
  host.onclick = e => {
    const caret = e.target.closest('.roles-caret');
    if (!caret) return;
    const g = caret.dataset.group;
    if (expanded.has(g)) expanded.delete(g); else expanded.add(g);
    drawAccessTab(kind, host, expanded);
    host.querySelector(`.roles-caret[data-group="${CSS.escape(g)}"]`)?.focus();
  };
}
function row(kind, x, verbs) {
  const id = `data-item="${escapeHTMLText(x.id)}"`, label = escapeHTMLText(x.label);
  if (x.locked) return `<tr class="roles-dt"><td>${label}</td><td class="roles-col roles-muted" colspan="${verbs.length + 1}">Admin only</td></tr>`;
  const on = x.always || isOn(kind, x.id), own = item(`${kind}:${x.id}`);
  const mark = own?.r || own?.x ? ` <span class="roles-count" title="${own.r ? 'Given to this role by itself' : 'Taken from this role'}">${own.r ? 'given' : 'refused'}</span>` : '';
  // A right this screen's own buttons ask for and the role does not hold.
  const lacks = on ? (x.needs || []).filter(k => !hasRight(k)).map(k => ` <span class="roles-count">needs right: ${escapeHTMLText(rightLabel(k))}</span>`).join('') : '';
  return `<tr class="roles-dt"><td>${label}${mark}${lacks}</td><td class="roles-col">${box(id, on, `${x.label}: open`, x.always)}</td>${verbs.map(([v, l]) =>
    `<td class="roles-col${v === 'd' && on && x.verbs && verbOn(x.id, 'd') ? ' roles-del-on' : ''}">${x.verbs ? box(`${id} data-verb="${v}"`, on && verbOn(x.id, v), `${x.label}: ${l}`, !on) : ''}</td>`).join('')}</tr>`;
}
