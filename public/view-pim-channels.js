// 612.1 PIM › Channels › Channels (pim:channels): the channels themselves -
// Shopify, Amazon, Myntra ... - one row each with its platform and state, and
// Set up, which opens that channel's own page (pim:channels?channel=X). A
// Shopify channel opens Shopify's page (view-shopify.js); any other shows what
// its connection needs and where to find it (the connector's setup check from
// view-oms.js), its listings and its files. The Channel record itself is added
// and edited on its record list (openSetupDoctype).
// Server side: /api/v1/doc/Channel, /api/v1/marketplace/connectors/health and
// the per-channel routes the OMS screens already use.

const Q = new URL(import.meta.url).search;
const esc = (s) => escapeHTMLText(String(s ?? ''));
const idOf = (c) => c.id || c.code;
const isShopify = (c) => String(c.platform || '').toLowerCase() === 'shopify';

async function getJSON(url) {
  const res = await apiFetch(url);
  if (!res || !res.ok) return null;
  return res.json().catch(() => null);
}

// Every channel record, and the connector state of the ones switched on. The
// state needs OMS; a person without it still sees the list.
async function loadChannels() {
  const [docs, health] = await Promise.all([getJSON('/api/v1/doc/Channel?limit=all'), getJSON('/api/v1/marketplace/connectors/health')]);
  const byChannel = new Map(((health && health.channels) || []).map(h => [h.channel, h]));
  return { channels: Array.isArray(docs) ? docs : null, health: health ? byChannel : null };
}

// The same words as OMS settings' connector table (omsChannelStateCell).
function stateOf(c, health) {
  if (!health) return { text: '—', tone: 'badge-secondary' };
  const h = health.get(idOf(c)) || health.get(c.code);
  if (!h) return { text: 'Off', tone: 'badge-secondary' };
  const text = h.state || h.last_status || (h.credentials_set ? 'Waiting' : 'Not connected');
  const tone = text === 'Live' ? 'badge-success' : (text === 'Failing' || text === 'Sign in again') ? 'badge-danger' : 'badge-warning';
  return { text, tone, h };
}

function openChannel(id) {
  setViewQuery('pim:channels', id ? `channel=${encodeURIComponent(id)}` : '', !!id);
  return renderView('pim:channels');
}

export async function renderPIMChannels(container) {
  const id = viewQueryParam('pim:channels', 'channel');
  return id ? renderChannel(container, id) : renderList(container);
}

async function renderList(container) {
  const { channels, health } = await loadChannels();
  const panel = document.createElement('div');
  panel.className = 'table-panel';
  container.appendChild(panel);
  if (!channels) { panel.innerHTML = '<p class="text-muted">Channels did not load. Refresh and try again.</p>'; return; }
  // New sits in the page's own header (renderPIMShellHeader drew it), as on other lists.
  const head = container.querySelector('.page-header');
  if (head && canCreateDoctype('Channel')) {
    head.insertAdjacentHTML('beforeend', '<div class="header-actions"><button type="button" class="btn btn-primary" data-pch-new>New channel</button></div>');
    head.querySelector('[data-pch-new]').addEventListener('click', () => window.openSetupDoctype('Channel'));
  }
  panel.innerHTML = (channels.length ? `<div class="table-wrapper"><table><thead><tr><th>Channel</th><th>Platform</th><th>State</th><th>Last sync</th><th></th></tr></thead><tbody>
    ${channels.map(c => {
      const s = stateOf(c, health);
      return `<tr><td>${esc(c.name || idOf(c))}</td><td>${esc(c.platform || '—')}</td><td><span class="badge ${s.tone}">${esc(s.text)}</span></td>
        <td>${esc(s.h && s.h.last_sync_at ? formatDateTime(s.h.last_sync_at) : '—')}</td>
        <td><button type="button" class="btn btn-outline btn-sm" data-pch-open="${esc(idOf(c))}">Set up</button></td></tr>`;
    }).join('')}</tbody></table></div>` : '<p class="text-muted">No channel yet.</p>');
  panel.querySelectorAll('[data-pch-open]').forEach(b => b.addEventListener('click', () => openChannel(b.dataset.pchOpen)));
}

async function renderChannel(container, id) {
  const { channels, health } = await loadChannels();
  const c = (channels || []).find(x => idOf(x) === id || x.code === id);
  if (!c) {
    container.insertAdjacentHTML('beforeend', '<div class="table-panel"><p class="text-muted">This channel is not there any more.</p><button type="button" class="btn btn-outline btn-sm" data-pch-back>← Channels</button></div>');
    container.querySelector('[data-pch-back]').addEventListener('click', () => openChannel(''));
    return;
  }
  if (isShopify(c)) {
    await (await import('./view-shopify.js' + Q)).renderShopifyPage(container, idOf(c), 'pim');
    return;
  }
  const s = stateOf(c, health);
  const admin = isAdminRoleName(localStorage.getItem('erp_role'));
  const page = document.createElement('div');
  page.innerHTML = `<div class="page-header"><div class="page-title-section"><h1 class="page-title">${esc(c.name || idOf(c))}</h1></div>
      <div class="header-actions"><span class="badge ${s.tone}">${esc(s.text)}</span>
      ${admin ? '<button type="button" class="btn btn-outline" data-pch-keys>Keys</button>' : ''}
      ${s.h && s.h.can_list_products ? '<button type="button" class="btn btn-outline" data-pch-listings>Listings</button>' : ''}
      ${health ? '<button type="button" class="btn btn-outline" data-pch-files>Files</button>' : ''}
      ${canUpdateDoctype('Channel') ? '<button type="button" class="btn btn-outline" data-pch-edit>Edit</button>' : ''}
      <button type="button" class="btn btn-outline" data-pch-back>← Channels</button></div></div>
    <div data-pch-host></div>`;
  container.appendChild(page);
  const host = page.querySelector('[data-pch-host]');
  page.querySelector('[data-pch-back]').addEventListener('click', () => openChannel(''));
  page.querySelector('[data-pch-keys]')?.addEventListener('click', () => { setActiveMenu('menu-integration-credentials'); renderView('configuration:credentials'); });
  page.querySelector('[data-pch-edit]')?.addEventListener('click', () => window.openSetupDoctype('Channel', idOf(c)));
  page.querySelector('[data-pch-listings]')?.addEventListener('click', async () => (await import('./view-channel-listings.js' + Q)).showChannelListings(host, idOf(c)));
  page.querySelector('[data-pch-files]')?.addEventListener('click', async () => (await import('./view-channel-files.js' + Q)).showChannelFiles(host, idOf(c)));
  // What the connection needs, saved or not, and where on the platform each one is.
  if (health) await (await import('./view-oms.js' + Q)).showOMSChannelSetup(idOf(c), host);
}
