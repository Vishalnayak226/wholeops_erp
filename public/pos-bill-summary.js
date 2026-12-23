// pos-bill-summary.js (641.1, 641.2): one bill breakdown for the till while
// the bill is made, the completed bill and the Sales History bill page, so the
// three always agree. The rows run the way an Indian retail bill reads: items
// at their list price (MRP or price list), item discount, bill discount, each
// offer or coupon, charges (service lines that are not stock), round off, the
// bill, then what pays part of it (points, gift card, exchange, advance) and
// what is left to pay. GST is inside the prices, so it shows as "incl." with
// the taxable value. Pure: no DOM and no fetch; the caller passes esc.

const r2 = (v) => Math.round((Number(v) || 0) * 100) / 100;
const num = (v) => Number(v) || 0;
const nz = (v) => Math.abs(r2(v)) >= 0.005;

// billBreakdown turns a bill's parts into its figures. src:
//   lines    [{ qty, price, ref, charge }]: price is what the line sells at,
//            ref its list price, charge a service line that is not stock
//   offers   [{ offer_type, name, coupon_code, discount }], as quoted
//   gst      { cgst, sgst, igst, interstate, taxable_amount, place_of_supply }
//   roundOff to the rupee; worked out when not given
//   paid     [{ key, label, amount }]: points, gift cards, exchange, advance
export function billBreakdown(src) {
  const s = src || {};
  let qty = 0, gross = 0, itemDisc = 0, charges = 0;
  (s.lines || []).forEach(l => {
    const q = num(l.qty), price = num(l.price);
    if (l.charge) { charges += q * price; return; }
    const ref = Math.max(price, num(l.ref));
    qty += q;
    gross += q * ref;
    itemDisc += q * (ref - price);
  });
  let billDisc = 0;
  const offers = [];
  (s.offers || []).forEach(o => {
    const amount = num(o.discount);
    if (!nz(amount)) return;
    if (o.offer_type === 'Manual') { billDisc += amount; return; }
    offers.push({ name: o.name || o.coupon_code || 'Offer', code: o.coupon_code || '', auto: !o.coupon_code, amount: r2(amount) });
  });
  const offerDisc = offers.reduce((t, o) => t + o.amount, 0);
  const net = r2(gross - itemDisc - billDisc - offerDisc + charges);
  const roundOff = s.roundOff === undefined || s.roundOff === null ? r2(Math.round(net) - net) : r2(s.roundOff);
  const bill = Math.max(0, r2(net + roundOff));
  let left = bill;
  const paid = [];
  (s.paid || []).forEach(p => {
    const amount = Math.min(left, num(p.amount));
    if (!nz(amount)) return;
    paid.push({ key: p.key, label: p.label, amount: r2(amount) });
    left = r2(left - amount);
  });
  const points = paid.filter(p => p.key === 'points').reduce((t, p) => t + p.amount, 0);
  const g = s.gst || null;
  let gst = null;
  if (g && (nz(g.igst) || nz(g.cgst) || nz(g.sgst))) {
    gst = g.interstate && nz(g.igst)
      ? { parts: [['IGST', r2(g.igst)]], amount: r2(g.igst), place: g.place_of_supply || '' }
      : { parts: [['CGST', r2(g.cgst)], ['SGST', r2(g.sgst)]], amount: r2(num(g.cgst) + num(g.sgst)), place: '' };
    gst.taxable = r2(g.taxable_amount);
  }
  return {
    qty, gross: r2(gross), itemDisc: r2(itemDisc), billDisc: r2(billDisc), offers, offerDisc: r2(offerDisc),
    charges: r2(charges), roundOff, bill, paid, toPay: Math.max(0, left), gst,
    saved: r2(itemDisc + billDisc + offerDisc + points),
  };
}

// storedBillParts reads a saved bill (the Sales History breakdown,
// engines/pos_bill_correct.go billBreakdownFor) into billBreakdown's parts.
export function storedBillParts(d) {
  const b = d || {};
  const by = b.paid_by_kind || {};
  const pts = num(b.redeem_points);
  const paid = [
    ['points', pts ? `Points (${pts})` : 'Points', by['Loyalty Points']],
    ['gift', 'Gift card', by['Gift Card']],
    ['exchange', 'Exchange credit', by['Exchange Credit']],
    ['advance', 'Advance', by['Advance']],
    ['credit', 'Store credit', by['Store Credit']],
  ].map(([key, label, amount]) => ({ key, label, amount: num(amount) }));
  return {
    lines: (b.items || []).map(l => ({ qty: l.qty, price: l.sale_price, ref: l.reference_price, charge: !!l.not_stocked })),
    offers: b.applied_offers || [],
    gst: b.gst_breakdown || null,
    roundOff: b.round_off,
    paid,
  };
}

const fmt = (v) => num(v).toFixed(2);
const minus = (v) => `-${fmt(v)}`;
const signed = (v) => `${num(v) > 0 ? '+' : ''}${fmt(v)}`;

// gstText is the tax line as the bar used to show it ("CGST 86.27 · SGST
// 86.24", or "IGST 172.51 · to Karnataka").
export function gstText(gst, stateName) {
  if (!gst) return '';
  const parts = gst.parts.map(([k, v]) => `${k} ${fmt(v)}`);
  if (gst.place) parts.push(`to ${typeof stateName === 'function' ? stateName(gst.place) : gst.place}`);
  return parts.join(' · ');
}

// billRows is the breakdown as [label, amount, kind] rows, in bill order.
// kind: '' a plain row, 'sub' the bill before what pays part of it, 'total'.
export function billRows(b, opts) {
  const o = opts || {};
  const rows = [];
  if (nz(b.gross)) rows.push([`Items (${b.qty})`, fmt(b.gross), '']);
  if (nz(b.itemDisc)) rows.push(['Item discount', minus(b.itemDisc), '']);
  if (nz(b.billDisc)) rows.push(['Bill discount', minus(b.billDisc), '']);
  b.offers.forEach(f => rows.push([f.code ? `${f.name} (${f.code})` : f.name, minus(f.amount), '']));
  if (nz(b.charges)) rows.push(['Charges', signed(b.charges), '']);
  if (nz(b.roundOff)) rows.push(['Round off', signed(b.roundOff), '']);
  if (b.paid.length) {
    rows.push(['Bill total', fmt(b.bill), 'sub']);
    b.paid.forEach(p => rows.push([p.label, minus(p.amount), '']));
  }
  if (o.totalLabel !== null) rows.push([o.totalLabel || 'To pay', fmt(o.total === undefined ? b.toPay : o.total), 'total']);
  return rows;
}

// billStripHTML is the till's one-line breakdown (641.1): every part that is
// not zero, then the GST inside it. The total itself stays in the bar.
export function billStripHTML(b, esc, opts) {
  const o = opts || {};
  const cell = (label, value, cls, title) => `<span class="pos-bill-cell${cls ? ' ' + cls : ''}"${title ? ` title="${esc(title)}"` : ''}>${esc(label)} <b>${esc(value)}</b></span>`;
  const cells = [];
  if (nz(b.gross)) cells.push(cell(`Items (${b.qty})`, fmt(b.gross)));
  if (nz(b.itemDisc)) cells.push(cell('Item disc', minus(b.itemDisc)));
  if (nz(b.billDisc)) cells.push(cell('Bill disc', minus(b.billDisc)));
  if (b.offers.length) cells.push(cell(b.offers.length === 1 ? 'Offer' : 'Offers', minus(b.offerDisc), '', b.offers.map(f => `${f.name}${f.code ? ` (${f.code})` : ''} ${minus(f.amount)}`).join(' · ')));
  if (nz(b.charges)) cells.push(cell('Charges', signed(b.charges)));
  if (nz(b.roundOff)) cells.push(cell('Round off', signed(b.roundOff)));
  b.paid.forEach(p => cells.push(cell(p.label, minus(p.amount))));
  if (b.gst) cells.push(`<span class="pos-bill-cell pos-bill-gst" id="${o.taxId || 'pos-bill-gst'}" title="${esc(`Taxable ${fmt(b.gst.taxable)}`)}">GST incl. <b>${esc(gstText(b.gst, o.stateName))}</b></span>`);
  return cells.join('');
}

// billListHTML is the breakdown as a list, for the completed bill and Sales
// History (641.2), with the GST and taxable value under it.
export function billListHTML(b, esc, opts) {
  const o = opts || {};
  const row = ([label, value, kind]) => `<div class="pos-bill-row${kind ? ' pos-bill-' + kind : ''}"><span>${esc(label)}</span><span>${esc(value)}</span></div>`;
  const gst = b.gst ? `<div class="pos-bill-row pos-bill-note"><span>GST incl. · ${esc(gstText(b.gst, o.stateName))}</span><span>Taxable ${esc(fmt(b.gst.taxable))}</span></div>` : '';
  const saved = nz(b.saved) ? `<div class="pos-bill-row pos-bill-note"><span>Saved</span><span>${esc(fmt(b.saved))}</span></div>` : '';
  return `<div class="pos-bill-list">${billRows(b, o).map(row).join('')}${gst}${saved}</div>`;
}
