// Bulk CSV import dialog handlers (164.4): moved out of app.js. They assign the same
// window.* names the page buttons call; app.js keeps lazy stubs until this loads.

// 577.2: while a file is read the dialog shows the work's own bar and its
// buttons wait. Closed, the work goes on: the Progress button shows it, and
// what it did comes as a toast. Returns a function that ends the wait and says
// whether the dialog still shows this file.
let importShown = 0;
function importGoing(type, words) {
  const mine = ++importShown;
  const summary = document.getElementById('import-result-summary');
  const buttons = [...document.querySelectorAll('#import-modal .modal-footer .btn:not([data-act="closeImportModal"])')];
  buttons.forEach(b => { b.disabled = true; });
  summary.classList.remove('hidden');
  summary.removeAttribute('style');
  summary.textContent = words;
  let over = false;
  let stop = () => {};
  loadViewModule('/task-progress.js').then(m => {
    if (!over) stop = m.taskLive(summary, type);
  }).catch(() => {});
  return () => {
    over = true;
    stop();
    if (mine !== importShown) return false;
    buttons.forEach(b => { b.disabled = false; });
    summary.classList.add('hidden'); // the caller shows what came of it
    return true;
  };
}
function importToast(doctype, res, result) {
  showToast(res && res.ok ? `${formatNumber(result.total_rows - result.failed_rows)} in${result.failed_rows ? ` · ${formatNumber(result.failed_rows)} not` : ''}` : 'The file was not read.',
    { title: `Import · ${getDoctypeLabel(doctype)}`, variant: res && res.ok ? 'success' : 'danger', ms: 10000 });
  if (res && res.ok && currentView === 'doctype-table' && currentDoctype === doctype) renderView('doctype-table');
}

window.openImportModal = function() {
  const modal = document.getElementById('import-modal');
  if (modal) {
    modal.inert = false;
    modal.classList.add('open');
    document.getElementById('import-result-summary').classList.add('hidden');
    // Stage 51.10: the SKU-from-Design template only exists for Item.
    const familyBtn = document.getElementById('import-family-template-btn');
    if (familyBtn) familyBtn.classList.toggle('hidden', currentDoctype !== 'Item');
    // 215.10: on Offers, the file is either offers or their item lists.
    const kind = offerImportKindSelect(modal);
    kind.closest('.form-group').classList.toggle('hidden', currentDoctype !== 'Offer');
    kind.value = '';
    paintOfferImportKind(modal);
  }
};

// 215.10 (user, 2026-11-15: "All should be bulk uploaded"): an offer's item
// lists are a CSV of offer, list, code rows - thousands of codes would not fit
// one cell of the offers file. The server replaces each list the file names.
const OFFER_LIST_TEMPLATE = 'offer,list,code\nWeekend BOGO,Applies to,SKU-001\nTie with a shirt,Get,D-1042\nShirt and trouser,Combo 1,SKU-101\nShirt and trouser,Combo 2,SKU-202\n';

function offerImportKindSelect(modal) {
  let sel = document.getElementById('import-kind');
  if (sel) return sel;
  const fileGroup = document.getElementById('import-file-input').closest('.form-group');
  const group = document.createElement('div');
  group.className = 'form-group hidden';
  group.innerHTML = '<label class="form-label" for="import-kind">File</label><select id="import-kind" class="form-input"><option value="">Offers</option><option value="lists">Item lists</option></select>';
  fileGroup.before(group);
  sel = group.querySelector('select');
  sel.addEventListener('change', () => { paintOfferImportKind(modal); document.getElementById('import-result-summary').classList.add('hidden'); });
  return sel;
}

function offerListMode() {
  return currentDoctype === 'Offer' && document.getElementById('import-kind')?.value === 'lists';
}

function paintOfferImportKind(modal) {
  const lists = offerListMode();
  modal.querySelector('[data-act="downloadImportTemplate"][data-act-args*="dictionary"]')?.classList.toggle('hidden', lists);
}

function summaryTone(summary, tone) {
  const c = { ok: ['rgba(46, 213, 115, 0.1)', 'rgba(46, 213, 115, 0.3)', '#2ed573'], warn: ['rgba(255, 165, 2, 0.1)', 'rgba(255, 165, 2, 0.3)', '#ffa502'], bad: ['rgba(255, 71, 87, 0.1)', 'rgba(255, 71, 87, 0.3)', '#ff4757'] }[tone];
  summary.classList.remove('hidden');
  summary.style.backgroundColor = c[0];
  summary.style.border = `1px solid ${c[1]}`;
  summary.style.color = c[2];
}

async function runOfferListImport(dryRun) {
  const fileInput = document.getElementById('import-file-input');
  if (!fileInput.files.length) {
    await showCustomAlert('Select a CSV file first.', 'No File Selected');
    return;
  }
  const formData = new FormData();
  formData.append('file', fileInput.files[0]);
  const summary = document.getElementById('import-result-summary');
  const ended = importGoing('run:POST /api/v1/pos/offers/item-lists', dryRun ? 'Checking…' : 'Importing…');
  const res = await apiUpload(`/api/v1/pos/offers/item-lists${dryRun ? '?dry_run=1' : ''}`, formData);
  if (!ended()) { if (!dryRun) importToast('Offer', res, res && res.ok ? await res.json() : null); return; }
  if (!res) return;
  if (!res.ok) {
    const data = await res.json().catch(() => ({}));
    summaryTone(summary, 'bad');
    summary.innerHTML = `<strong>${dryRun ? 'Preview' : 'Import'} failed:</strong> ${escapeHTMLText(data.message || data.error || 'The file could not be read.')}`;
    return;
  }
  const result = await res.json();
  const changes = result.changes || [];
  summaryTone(summary, dryRun || result.failed_rows ? 'warn' : 'ok');
  let html = `<div class="s-6928c9">${dryRun ? 'Preview (nothing written yet)' : 'Saved'}</div>
    <div>Rows: ${escapeHTMLText(result.total_rows)} · Failed: ${escapeHTMLText(result.failed_rows)}</div>`;
  if (changes.length) {
    html += `<ul class="s-7ac255">${changes.map(c => `<li>${escapeHTMLText(c.offer)} · ${escapeHTMLText(c.list)}: ${escapeHTMLText(c.before)} → ${escapeHTMLText(c.codes)}</li>`).join('')}</ul>`;
  }
  if ((result.errors || []).length) {
    html += `<div class="s-ef59b6">Row errors:</div><ul class="s-7ac255">${result.errors.map(e => `<li>Row ${escapeHTMLText(e.row_number)}: ${escapeHTMLText(e.message)}</li>`).join('')}</ul>`;
  }
  summary.innerHTML = html;
  if (!dryRun && !result.failed_rows) closeWhenRead('Offer');
}

window.closeImportModal = function() {
  const modal = document.getElementById('import-modal');
  if (modal) {
    modal.classList.remove('open');
    modal.inert = true;
    importShown++; // a file still going no longer belongs to this dialog
    modal.querySelectorAll('.modal-footer .btn').forEach(b => { b.disabled = false; });
    document.getElementById('import-modal-form').reset();
  }
};

// The template endpoint is behind apiMiddleware, so it needs the bearer
// token. A plain anchor href sends no Authorization header, and the browser
// answers the resulting 401 with its own credential prompt - hence fetch it
// through apiFetch and hand the browser a blob it can save locally, the same
// object-URL approach the recovery-code and report exports already take.
window.downloadImportTemplate = async function(variant) {
  if (offerListMode()) {
    const objectURL = URL.createObjectURL(new Blob([OFFER_LIST_TEMPLATE], { type: 'text/csv' }));
    const link = document.createElement('a');
    link.href = objectURL;
    link.download = 'Offer_item_lists_template.csv';
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(objectURL);
    return;
  }
  const tenantID = localStorage.getItem('erp_tenant_id') || 'default';
  const variantParam = typeof variant === 'string' && variant ? `&variant=${encodeURIComponent(variant)}` : '';
  const url = `/api/v1/import/${currentDoctype}/template?tenant_id=${tenantID}${variantParam}`;

  let blob;
  try {
    const response = await apiFetch(url);
    if (!response.ok) {
      await showApiError(response, 'Could not download the import template.');
      return;
    }
    blob = await response.blob();
  } catch (err) {
    showToast('Could not download the import template. Check your connection and try again.',
      { variant: 'error', title: 'Download failed' });
    return;
  }

  const objectURL = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = objectURL;
  link.download = variantParam ? `${currentDoctype}_${variant}_template.csv` : `${currentDoctype}_template.csv`;
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  URL.revokeObjectURL(objectURL);
};

window.handleBulkImportSubmit = async function(e) {
  e.preventDefault();
  if (offerListMode()) return runOfferListImport(false);
  const fileInput = document.getElementById('import-file-input');
  if (!fileInput.files.length) return;

  const formData = new FormData();
  formData.append('file', fileInput.files[0]);

  const token = localStorage.getItem('erp_token');
  const tenantID = localStorage.getItem('erp_tenant_id') || 'default';

  const headers = {
    'X-Tenant-ID': tenantID
  };
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const summary = document.getElementById('import-result-summary');
  let res;
  const doctype = currentDoctype;
  const ended = importGoing('run:POST /api/v1/import/{doctype}', 'Importing…');
  const callEnded = watchLongCall('/api/v1/import', false); // 577.1: the Progress button shows it going
  try {
    res = await fetch(`/api/v1/import/${doctype}`, {
      method: 'POST',
      headers,
      body: formData
    });
  } catch (err) {
    if (!ended()) { importToast(doctype); return; }
    summary.classList.remove('hidden');
    summary.style.backgroundColor = 'rgba(255, 71, 87, 0.1)';
    summary.style.border = '1px solid rgba(255, 71, 87, 0.3)';
    summary.style.color = '#ff4757';
    summary.innerHTML = `<strong>Import Failed:</strong> Unable to reach the server. Please check your connection and try again.`;
    return;
  } finally {
    callEnded();
  }
  if (!ended()) { importToast(doctype, res, res.ok ? await res.json() : null); return; }

  if (res.ok) {
    const result = await res.json();
    summary.classList.remove('hidden');
    summary.style.backgroundColor = 'rgba(46, 213, 115, 0.1)';
    summary.style.border = '1px solid rgba(46, 213, 115, 0.3)';
    summary.style.color = '#2ed573';

    let html = `
      <div class="s-6928c9">Import Processed Successfully:</div>
      <div>Total Rows Parsed: ${result.total_rows}</div>
      <div>Created: ${(result.created_ids || []).length}</div>
      <div>Updated: ${(result.updated_ids || []).length}</div>
      <div>Failed Rows: ${result.failed_rows}</div>
      ${importTotalsHTML(result)}
    `;

    if (result.errors && result.errors.length > 0) {
      html += `<div class="s-d55493">Validation Errors:</div><ul class="s-7ac255">`;
      result.errors.forEach(err => {
        html += `<li>Row ${escapeHTMLText(err.row_number)}: ${escapeHTMLText(err.message)}</li>`;
      });
      html += `</ul>`;
      if (result.import_job_id) {
        html += `<button type="button" class="btn btn-primary btn-sm s-8a77e5" id="import-fix-resume">Fix and resume the failed rows</button>`;
      }
    }

    summary.innerHTML = html;
    // Stage 55.11: a run with failed rows stays open on its resume step.
    const resumeBtn = document.getElementById('import-fix-resume');
    if (resumeBtn) {
      resumeBtn.onclick = () => { closeImportModal(); loadViewModule('/view-import-jobs.js?v=1').then(m => m.openImportResume(result.import_job_id)); };
      return;
    }

    closeWhenRead(doctype);
  } else {
    summary.classList.remove('hidden');
    summary.style.backgroundColor = 'rgba(255, 71, 87, 0.1)';
    summary.style.border = '1px solid rgba(255, 71, 87, 0.3)';
    summary.style.color = '#ff4757';
    summary.innerHTML = `<strong>Import Failed:</strong> Server returned an error processing the CSV request.`;
  }
};

// closeWhenRead leaves the result up for a moment, then closes the dialog and
// reads the list again - unless the user closed it and moved on first.
function closeWhenRead(doctype) {
  const mine = importShown;
  setTimeout(() => {
    if (mine !== importShown) return;
    closeImportModal();
    if (currentView === 'doctype-table' && currentDoctype === doctype) renderView('doctype-table');
  }, 3000);
}

// Stage 47.13.3: each Number column's total, accepted of the file's
// ("Qty 5 of 10"), and a rerun that added nothing new.
function importTotalsHTML(result) {
  const c = result && result.control_totals;
  if (!c) return '';
  const cols = (c.columns || []).map(col => `${escapeHTMLText(col.label || col.field)} ${escapeHTMLText(formatNumber(col.accepted))} of ${escapeHTMLText(formatNumber(col.read))}`);
  return `${cols.length ? `<div>Totals: ${cols.join(' · ')}</div>` : ''}${c.rerun ? '<div>Rerun: nothing new</div>' : ''}`;
}

// Preview (Stage 15.2): dry-run of the same file - nothing is written,
// shows the create/update/reject breakdown before the user commits.
window.handleBulkImportPreview = async function() {
  if (offerListMode()) return runOfferListImport(true);
  const fileInput = document.getElementById('import-file-input');
  if (!fileInput.files.length) {
    await showCustomAlert('Select a CSV file first.', 'No File Selected');
    return;
  }

  const formData = new FormData();
  formData.append('file', fileInput.files[0]);

  const summary = document.getElementById('import-result-summary');
  // 215.10: the plain import's dry run - the PIM preview route needs the PIM module.
  const ended = importGoing('run:POST /api/v1/import/{doctype}', 'Checking…');
  const res = await apiUpload(`/api/v1/import/${currentDoctype}?dry_run=1`, formData);
  if (!ended() || !res) return;

  summary.classList.remove('hidden');
  if (!res.ok) {
    const data = await res.json().catch(() => ({}));
    summary.style.backgroundColor = 'rgba(255, 71, 87, 0.1)';
    summary.style.border = '1px solid rgba(255, 71, 87, 0.3)';
    summary.style.color = '#ff4757';
    summary.innerHTML = `<strong>Preview Failed:</strong> ${escapeHTMLText(data.error || 'Server returned an error processing the CSV request.')}`;
    return;
  }

  const result = await res.json();
  summary.style.backgroundColor = 'rgba(255, 165, 2, 0.1)';
  summary.style.border = '1px solid rgba(255, 165, 2, 0.3)';
  summary.style.color = '#ffa502';
  let html = `
    <div class="s-6928c9">Preview (nothing written yet):</div>
    <div>Total Rows: ${escapeHTMLText(result.total_rows)}</div>
    <div>Would Create: ${(result.created_ids || []).length}</div>
    <div>Would Update: ${(result.updated_ids || []).length}</div>
    <div>Would Reject: ${escapeHTMLText(result.failed_rows)}</div>
    ${importTotalsHTML(result)}
  `;
  if (result.errors && result.errors.length > 0) {
    html += `<div class="s-ef59b6">Row Errors:</div><ul class="s-7ac255">`;
    result.errors.forEach(err => { html += `<li>Row ${escapeHTMLText(err.row_number)}: ${escapeHTMLText(err.message)}</li>`; });
    html += `</ul>`;
  }
  summary.innerHTML = html;
};
