// Company buying (646.9): one place for what the business buys for itself. The
// sidebar's Company buying group opens this view on a page of its own - Home,
// Requisitions, Receipts, Re-order, Reports; Company use POs stays in
// view-procurement.js. It adds no route: Home is the ready-made Company buying
// dashboard (646.7), Receipts is the company-receipts report, and the other
// pages read the lists the app already has, kept to Company use.
const V = new URL(import.meta.url).search;
const { txnListState, txnLoadList, txnListBar, txnWireListBar, txnListCount } = await import('./txn-screen.js' + V);

const COMPANY_USE = 'Company use';
const REQ_VIEWS = [['all', 'All'], ['Draft', 'Draft'], ['Pending Approval', 'To approve'], ['Approved', 'To order'], ['Converted', 'Ordered'], ['Rejected', 'Rejected']];
const RECEIPT_PAGE = 50;
const REPORTS = ['company-requisitions', 'company-po-register', 'company-receipts', 'company-spend', 'company-budget', 'company-assets', 'company-depreciation'];

const esc = v => escapeHTMLText(v ?? '');
const reqState = txnListState();
let receiptOffset = 0;

const PAGES = {
  home: renderHome,
  requisitions: renderRequisitions,
  receipts: renderReceipts,
  reorder: async host => (await import('./view-reorder.js' + V)).renderCompanyReorder(host),
  reports: renderReports,
};

export async function renderCompanyBuyingView(container) {
  return (PAGES[currentViewTab] || renderHome)(container);
}

function titleBar(title, count, actions = '') {
  return `<div class="txn-bar"><div class="txn-titlebox"><h1 class="page-title txn-title">${esc(title)}</h1>${count == null ? '' : `<span class="txn-count">${esc(count)}</span>`}</div>${actions}</div>`;
}

// screenIn gives the page one element that a redraw fills again.
function screenIn(container, id) {
  const screen = document.createElement('div');
  screen.id = id;
  container.appendChild(screen);
  return screen;
}

const errorPanel = text => `<div class="table-panel"><p class="login-error" role="alert">${esc(text)}</p></div>`;

async function renderHome(container) {
  const screen = screenIn(container, 'company-buying-home');
  screen.innerHTML = titleBar('Company buying');
  const res = await apiFetch('/api/v1/dashboards/custom/ready:company-buying');
  if (!res || !res.ok) {
    screen.insertAdjacentHTML('beforeend', errorPanel(res ? await getErrorMessage(res, 'Home could not be loaded.') : 'Home could not be loaded.'));
    return;
  }
  const cd = await res.json();
  await (await import('./view-dashboards.js' + V)).mountDashboard(screen, cd.dashboard || cd);
}

// --- Requisitions ------------------------------------------------------------

async function newRequisition() {
  currentDoctype = 'PurchaseRequisition'; currentSearchQuery = ''; currentTablePage = 1;
  await renderView('doctype-table');
  if (currentView === 'doctype-table' && currentDoctype === 'PurchaseRequisition') await window.openDynamicModal(undefined, { po_kind: COMPANY_USE });
}

async function renderRequisitions(container) {
  const { documentSearchLink } = await import('./view-document-links.js' + V);
  const screen = screenIn(container, 'company-requisitions');
  const draw = async () => {
    const filters = { po_kind: COMPANY_USE };
    if (reqState.view !== 'all') filters.status = reqState.view;
    const page = await txnLoadList('PurchaseRequisition', reqState, { filters });
    if (!screen.isConnected && screen.childElementCount) return;
    if (page.error) { screen.innerHTML = titleBar('Company requisitions') + errorPanel(page.error); return; }
    const orders = r => (Array.isArray(r.po_ids) && r.po_ids.length ? r.po_ids : r.converted_to_doctype === 'PurchaseOrder' && r.converted_to_id ? [r.converted_to_id] : [])
      .map(id => documentSearchLink('PurchaseOrder', id)).join(' ');
    screen.innerHTML = `${titleBar('Company requisitions', txnListCount(page), canCreateDoctype('PurchaseRequisition') ? '<button type="button" class="btn btn-primary" data-cb-new>+ New requisition</button>' : '')}
      <div class="table-panel">${txnListBar(reqState, page, REQ_VIEWS, 'Number, department')}
      <div class="table-wrapper"><table><thead><tr><th>Requisition</th><th>Department</th><th>Description</th><th class="num">Amount</th><th>Status</th><th>PO</th></tr></thead><tbody>${page.docs.length
    ? page.docs.map(r => `<tr><td>${documentSearchLink('PurchaseRequisition', r.id, r.code || r.id)}</td><td>${esc(r.department)}</td><td>${esc(r.description)}</td>
        <td class="num">${Number(r.total_amount) ? formatMoney(r.total_amount) : ''}</td><td>${esc(r.status)}</td><td>${orders(r)}</td></tr>`).join('')
    : `<tr><td colspan="6" class="text-muted">${reqState.q || reqState.view !== 'all' ? 'None found.' : 'No requisitions yet.'}</td></tr>`}</tbody></table></div></div>`;
    screen.querySelector('[data-cb-new]')?.addEventListener('click', newRequisition);
    txnWireListBar(screen, reqState, draw);
  };
  await draw();
}

// --- Receipts ----------------------------------------------------------------

async function renderReceipts(container) {
  const { documentSearchLink } = await import('./view-document-links.js' + V);
  const screen = screenIn(container, 'company-receipts');
  const draw = async () => {
    const res = await apiFetch(`/api/v1/reports/run/company-receipts?page_size=${RECEIPT_PAGE}&page_offset=${receiptOffset}&page_order=newest`);
    if (!res || !res.ok) {
      screen.innerHTML = titleBar('Company receipts') + errorPanel(res ? await getErrorMessage(res, 'The receipts could not be loaded.') : 'The receipts could not be loaded.');
      return;
    }
    const { rows = [], paging = {} } = await res.json();
    const total = Number(paging.total) || 0;
    if (!rows.length && receiptOffset > 0) { receiptOffset = 0; return draw(); }
    const step = (by, label, off) => `<button type="button" class="btn btn-outline btn-sm" data-cb-step="${by}"${off ? ' disabled' : ''}>${label}</button>`;
    screen.innerHTML = `${titleBar('Company receipts', total)}
      <div class="table-panel">${total > RECEIPT_PAGE ? `<div class="txn-list-bar"><span class="txn-list-range">${receiptOffset + 1}-${receiptOffset + rows.length} of ${total}</span>
        <span class="txn-list-pager">${step(-RECEIPT_PAGE, 'Previous', receiptOffset === 0)}${step(RECEIPT_PAGE, 'Next', receiptOffset + rows.length >= total)}</span></div>` : ''}
      <div class="table-wrapper"><table><thead><tr><th>Receipt</th><th>Date</th><th>PO</th><th>Department</th><th>Vendor</th><th>Store</th><th>Status</th><th class="num">Accepted</th><th class="num">Value</th></tr></thead><tbody>${rows.length
    ? rows.map(r => `<tr><td>${documentSearchLink('GRN', r.grn_id || r.grn, r.grn)}</td><td class="nowrap">${esc(r.date)}</td><td>${r.po ? documentSearchLink('PurchaseOrder', r.po) : ''}</td><td>${esc(r.department)}</td>
        <td>${esc(r.vendor)}</td><td>${esc(r.store)}</td><td>${esc(r.status)}</td><td class="num">${esc(r.qty)}</td><td class="num">${Number(r.amount) ? formatMoney(r.amount) : esc(r.amount)}</td></tr>`).join('')
    : '<tr><td colspan="9" class="text-muted">No receipts yet.</td></tr>'}</tbody></table></div></div>`;
    screen.querySelectorAll('[data-cb-step]').forEach(b => b.addEventListener('click', () => { receiptOffset = Math.max(0, receiptOffset + Number(b.dataset.cbStep)); draw(); }));
  };
  await draw();
}

// --- Reports -----------------------------------------------------------------

async function renderReports(container) {
  const screen = screenIn(container, 'company-reports');
  const catalog = await (await import('./shortcuts.js' + V)).loadReportCatalog() || [];
  const mine = REPORTS.map(id => catalog.find(r => r.id === id)).filter(Boolean);
  screen.innerHTML = `${titleBar('Company reports', mine.length)}<div class="table-panel"><div class="table-wrapper"><table><thead><tr><th>Report</th><th>Answers</th></tr></thead><tbody>${mine.length
    ? mine.map(r => `<tr><td><a class="doc-link" href="#/view/reports:${esc(r.id)}">${esc(r.label)}</a></td><td>${esc(r.question)}</td></tr>`).join('')
    : '<tr><td colspan="2" class="text-muted">No reports for your role.</td></tr>'}</tbody></table></div></div>`;
}
