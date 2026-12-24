// 620.3: a till bill's digital copy, opened from the QR on the printed bill
// (/p/bill.html?t=<token>). No login: the signed link is the credential and it
// names this one bill. The server never sends who bought.
(() => {
  'use strict';
  const q = new URLSearchParams(location.search);
  const token = q.get('t') || '';
  const tenant = q.get('tenant_id') || '';
  const app = document.getElementById('app');
  const esc = (s) => String(s == null ? '' : s).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  const inr = (n) => '₹' + Number(n || 0).toLocaleString('en-IN', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
  const FAIL = 'This link is not valid or has expired.';
  const fail = (m) => { app.innerHTML = `<div class="msg bad" role="alert">${esc(m)}</div>`; };
  const table = (head, rows) => (rows.length ? `<div class="scroll"><table class="tbl"><thead><tr>${head.map(h => `<th>${h}</th>`).join('')}</tr></thead><tbody>${rows.map(r => `<tr>${r.map(c => `<td>${esc(c)}</td>`).join('')}</tr>`).join('')}</tbody></table></div>` : '');

  function paint(v) {
    const igst = v.tax.some(t => t.igst);
    app.innerHTML = `
      <h1>${esc(v.brand)}</h1>
      <p class="muted">${[v.address, v.phone && 'Ph: ' + v.phone, v.gstin && 'GSTIN: ' + v.gstin].filter(Boolean).map(esc).join('<br>')}</p>
      ${v.cancelled ? '<div class="msg bad" role="status">Cancelled</div>' : ''}
      <p><strong>Bill ${esc(v.number)}</strong><br><span class="muted">${esc(v.date)}</span></p>
      ${table(['Item', 'Qty', 'Amount'], v.lines.map(l => [l.item, l.qty, inr(l.amount)]))}
      ${v.round_off ? `<p class="muted">Round off ${esc(inr(v.round_off))}</p>` : ''}
      <h1>Total ${esc(inr(v.total))}</h1>
      <p class="muted">${v.tenders.map(t => `${esc(t.mode)} ${esc(inr(t.amount))}`).join(' · ')}</p>
      ${table(['GST', 'Taxable', ...(igst ? ['IGST'] : ['CGST', 'SGST'])], v.tax.map(t => [`${t.gst_rate}%`, inr(t.taxable), ...(igst ? [inr(t.igst)] : [inr(t.cgst), inr(t.sgst)])]))}
      ${v.terms ? `<p class="muted">${esc(v.terms).replace(/\n/g, '<br>')}</p>` : ''}
      <p class="muted">Opens until ${esc(v.expires)}</p>`;
  }

  async function load() {
    let res, data = null;
    try {
      res = await fetch(`/api/v1/pos/bill-copy/public?t=${encodeURIComponent(token)}${tenant ? '&tenant_id=' + encodeURIComponent(tenant) : ''}`, { cache: 'no-store' });
      data = await res.json();
    } catch (_) { return fail('The bill could not be opened. Try again.'); }
    if (res.ok) return paint(data);
    fail(res.status === 429 ? 'Too many tries. Wait a minute and try again.' : FAIL);
  }

  if (!token) fail(FAIL); else load();
})();
