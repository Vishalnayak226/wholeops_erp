// Item 646.10: one vendor bill over several receipts. Opened from Vendor
// Invoices (view-finance.js): pick the vendor, tick the receipts, save.
const { txnPagedSection, txnRestorePane } = await import('./txn-screen.js' + new URL(import.meta.url).search);
const { documentSearchLink } = await import('./view-document-links.js' + new URL(import.meta.url).search);

const VB_ID = 'vbr-screen';
const vbMoney = v => formatMoney(v || 0);
const vbEsc = v => escapeHTMLText(String(v ?? ''));

function renderVendorBillReceiptsView() {
  const root = document.getElementById('view-root');
  if (!root) return;
  root.innerHTML = '';
  let receipts = [];

  const form = document.createElement('div');
  form.className = 'form-panel';
  form.innerHTML = `
    <div class="form-row s-aad644">
      <div class="form-group"><label class="form-label" for="vbr-vendor">Vendor</label><input id="vbr-vendor" class="form-input" autocomplete="off"></div>
      <div class="form-group"><label class="form-label" for="vbr-number">Bill no.</label><input id="vbr-number" class="form-input" autocomplete="off"></div>
      <div class="form-group"><label class="form-label" for="vbr-date">Bill date</label><input type="date" id="vbr-date" class="form-input"></div>
      <div class="form-group"><label class="form-label" for="vbr-total">Total (incl. GST)</label><input type="number" id="vbr-total" class="form-input num" min="0" step="0.01"></div>
      <div class="form-group"><button type="button" class="btn btn-outline" id="vbr-load">Load receipts</button></div>
    </div>
    <div class="table-panel"><table>
      <thead><tr><th></th><th>Receipt</th><th>PO</th><th>Type</th><th>Item</th><th class="num">To bill</th><th class="num">Qty</th><th class="num">Rate</th><th class="num">Incl. GST</th></tr></thead>
      <tbody id="vbr-lines"><tr><td colspan="9" class="s-306094">Pick a vendor.</td></tr></tbody>
    </table></div>
    <div id="vbr-sum" class="s-56f435"></div>
    <div id="vbr-error" class="login-error hidden s-56f435"></div>
    <div class="s-56f435"><button type="button" class="btn btn-primary" id="vbr-save">Save and match</button></div>`;

  const back = document.createElement('div');
  root.appendChild(txnPagedSection({ id: VB_ID, title: 'Bill from receipts', page: 'New bill', count: 0, newLabel: 'New bill', form, list: back }));
  txnRestorePane(VB_ID);
  window.txnShowPane?.(`${VB_ID}:new`);

  const el = id => form.querySelector('#' + id);
  const body = el('vbr-lines');
  const err = el('vbr-error');
  const say = msg => { err.textContent = msg; err.classList.toggle('hidden', !msg); };
  el('vbr-date').value = localISODate(new Date());
  if (typeof attachLinkTypeahead === 'function') attachLinkTypeahead(el('vbr-vendor'), 'Vendor');

  // What is ticked, as the server takes it, with each receipt's share.
  const picked = () => receipts.map((r, ri) => {
    const tick = body.querySelector(`[data-vbr-tick="${ri}"]`);
    if (!tick || !tick.checked) return null;
    const lines = r.lines.map((l, li) => ({ sku: l.sku,
      qty: parseFloat(body.querySelector(`[data-vbr-qty="${ri}-${li}"]`).value) || 0,
      rate: parseFloat(body.querySelector(`[data-vbr-rate="${ri}-${li}"]`).value) || 0 })).filter(l => l.qty > 0);
    const net = lines.reduce((s, l) => s + l.qty * l.rate, 0);
    return { grn_id: r.grn_id, lines, amount: lines.length ? Math.round((net * r.tax_ratio + r.charge) * 100) / 100 : 0 };
  }).filter(Boolean);

  const total = () => {
    receipts.forEach((r, ri) => r.lines.forEach((l, li) => {
      const cell = body.querySelector(`[data-vbr-amt="${ri}-${li}"]`);
      const on = body.querySelector(`[data-vbr-tick="${ri}"]`)?.checked;
      const q = parseFloat(body.querySelector(`[data-vbr-qty="${ri}-${li}"]`)?.value) || 0;
      const p = parseFloat(body.querySelector(`[data-vbr-rate="${ri}-${li}"]`)?.value) || 0;
      if (cell) cell.textContent = on ? vbMoney(q * p * r.tax_ratio) : '';
    }));
    const chosen = picked();
    const sum = chosen.reduce((s, p) => s + p.amount, 0);
    const charge = receipts.reduce((s, r, ri) => s + (body.querySelector(`[data-vbr-tick="${ri}"]`)?.checked ? r.charge : 0), 0);
    const bill = parseFloat(el('vbr-total').value) || 0;
    const diff = Math.round((bill - sum) * 100) / 100;
    el('vbr-sum').textContent = chosen.length
      ? [`${chosen.length} receipts`, vbMoney(sum), charge > 0 && `charges ${vbMoney(charge)}`, bill > 0 && Math.abs(diff) >= 0.01 && `difference ${vbMoney(diff)}`].filter(Boolean).join(' · ')
      : '';
  };

  const draw = () => {
    body.innerHTML = receipts.length === 0
      ? '<tr><td colspan="9" class="s-306094">Nothing to bill.</td></tr>'
      : receipts.map((r, ri) => {
        const head = `<td>${r.note ? '' : `<input type="checkbox" data-vbr-tick="${ri}" aria-label="Bill ${vbEsc(r.code)}">`}</td>
          <td class="nowrap">${documentSearchLink('GRN', r.grn_id, r.code)}</td><td class="nowrap">${r.po_id ? documentSearchLink('PurchaseOrder', r.po_id) : ''}</td><td>${vbEsc(r.type)}</td>`;
        if (r.note) return `<tr>${head}<td colspan="5" class="text-muted">${vbEsc(r.note)}</td></tr>`;
        return r.lines.map((l, li) => `<tr>${li === 0 ? head : '<td></td><td></td><td></td><td></td>'}
          <td title="${vbEsc(l.name)}">${vbEsc(l.sku)}</td><td class="num">${formatNumber(l.open_qty)}</td>
          <td class="num"><input type="number" class="form-input s-8573ba num" min="0" step="any" data-vbr-qty="${ri}-${li}" value="${vbEsc(l.open_qty)}" aria-label="Qty ${vbEsc(l.sku)}"></td>
          <td class="num"><input type="number" class="form-input s-607468 num" min="0" step="any" data-vbr-rate="${ri}-${li}" value="${vbEsc(l.rate)}" aria-label="Rate ${vbEsc(l.sku)}"></td>
          <td class="num" data-vbr-amt="${ri}-${li}"></td></tr>`).join('');
      }).join('');
    total();
  };

  const load = async () => {
    say('');
    const vendor = el('vbr-vendor').value.trim();
    if (!vendor) { say('Pick a vendor.'); return; }
    const res = await apiFetch(`/api/v1/procurement/vendor-bills/open-receipts?vendor=${encodeURIComponent(vendor)}`);
    if (!res) return;
    if (!res.ok) { say(await getErrorMessage(res, 'The receipts could not be loaded.')); return; }
    receipts = (await res.json()).receipts || [];
    draw();
  };
  el('vbr-load').addEventListener('click', load);
  body.addEventListener('input', total);
  body.addEventListener('change', total);
  el('vbr-total').addEventListener('input', total);

  el('vbr-save').addEventListener('click', async () => {
    say('');
    const chosen = picked();
    if (!chosen.length) { say('Tick the receipts on the bill.'); return; }
    const payload = { vendor_id: el('vbr-vendor').value.trim(), invoice_number: el('vbr-number').value.trim(), invoice_date: el('vbr-date').value,
      invoice_amount: parseFloat(el('vbr-total').value) || 0, receipts: chosen.map(({ grn_id, lines }) => ({ grn_id, lines })) };
    const { confirmUnusual } = await import('./unusual-check.js' + new URL(import.meta.url).search);
    if (!await confirmUnusual('VendorInvoice', payload)) return;
    const btn = el('vbr-save');
    btn.disabled = true;
    try {
      const res = await apiFetch('/api/v1/procurement/vendor-bills', { method: 'POST', body: JSON.stringify(payload) });
      if (!res) return;
      if (!res.ok) { say(await getErrorMessage(res, 'The bill could not be saved.')); return; }
      await showVendorBillResult(await res.json());
      renderView('vendor-invoices');
    } finally {
      btn.disabled = false;
    }
  });
}

// What the match said, receipt by receipt.
async function showVendorBillResult(bill) {
  const held = (bill.parts || []).filter(p => p.status === 'MismatchHold');
  if (bill.matched || !held.length) {
    await showCustomAlert(`Bill ${bill.invoice_number}: ${(bill.parts || []).length} receipts matched.`, 'Bill Matched');
    return;
  }
  await showCustomAlert(held.map(p => `${p.grn_id}${p.hold_owner ? ` · waiting on ${p.hold_owner}` : ''}\n${(p.reasons || []).join('\n')}`).join('\n\n'), 'Bill On Hold');
}

async function matchVendorBill(group) {
  const res = await apiFetch('/api/v1/procurement/vendor-bills/match', { method: 'POST', body: JSON.stringify({ bill_group: group }) });
  if (!res) return;
  if (!res.ok) { await showApiError(res, 'Match failed.'); return; }
  await showVendorBillResult(await res.json());
  renderView('vendor-invoices');
}

async function payVendorBill(group, number, outstanding) {
  if (!await showCustomConfirm(`Pay ${vbMoney(outstanding)} for bill ${number}?`, 'Pay Bill')) return;
  const res = await apiFetch('/api/v1/procurement/vendor-bills/pay', { method: 'POST', body: JSON.stringify({ bill_group: group }) });
  if (!res) return;
  if (!res.ok) await showApiError(res, 'Payment failed.');
  else await showCustomAlert(`Paid ${vbMoney((await res.json()).amount_paid)}.`, 'Payment Recorded');
  renderView('vendor-invoices');
}

export { renderVendorBillReceiptsView, matchVendorBill, payVendorBill };
