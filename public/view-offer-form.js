// The parts of the Offer and Coupon forms that a plain box cannot show (ask
// 663): price slabs as rows instead of "0-500=5%; 500-1000=10%", and the
// offers a coupon gives as names instead of ids. The form's own boxes keep the
// stored text, so its save reads them unchanged.

const SLAB = /^(\d+(?:\.\d+)?)(?:-(\d+(?:\.\d+)?)|(\+))=(@?)(\d+(?:\.\d+)?)(%?)(?:max(\d+(?:\.\d+)?))?(\(?(?:paused|off)\)?)?$/i;

// readSlabs reads the stored text into rows; null when it is not item slabs.
export function readSlabs(text) {
  const rows = [];
  for (const part of String(text || '').split(/[;|\n\r]+/)) {
    const clean = part.replace(/[,₹\s]/g, '').replace(/[–—]/g, '-');
    if (!clean) continue;
    const m = clean.match(SLAB);
    if (!m) return null;
    rows.push({ from: m[1], to: m[2] || '', as: m[4] ? '@' : m[6] ? '%' : '-', value: m[5], max: m[7] || '', on: !m[8] });
  }
  return rows;
}

// writeSlabs is the stored text of the rows that say what they give.
export function writeSlabs(rows) {
  return rows.filter(r => r.value !== '').map(r =>
    `${r.from || 0}${r.to === '' ? '+' : `-${r.to}`}=${r.as === '@' ? '@' : ''}${r.value}${r.as === '%' ? '%' : ''}${r.max ? ` max ${r.max}` : ''}${r.on ? '' : ' (paused)'}`).join('; ');
}

// slabNote says where the rows leave a price without a slab or in two of them.
export function slabNote(rows) {
  const set = rows.filter(r => r.value !== '').map(r => ({ from: Number(r.from || 0), to: r.to === '' ? Infinity : Number(r.to) })).sort((a, b) => a.from - b.from || a.to - b.to);
  if (!set.length) return '';
  const notes = [];
  if (set[0].from > 0) notes.push(`below ${set[0].from}`);
  for (let i = 1; i < set.length; i++) {
    const a = set[i - 1], b = set[i];
    if (b.from < a.to || a.from === b.from) return `Slabs overlap at Rs ${b.from}`;
    if (b.from - a.to > 0.011) notes.push(`between ${a.to} and ${b.from}`);
  }
  const last = set[set.length - 1].to;
  if (last !== Infinity) notes.push(`above ${last}`);
  return notes.length ? `Nothing off: ${notes.join(', ')}` : '';
}

// attachSlabRows puts the row editor under the slabs box. show(true) swaps the
// box for the rows; text the rows cannot read stays in the box.
export function attachSlabRows(box) {
  const wrap = document.createElement('div');
  wrap.hidden = true;
  const list = document.createElement('div');
  const note = document.createElement('div');
  note.className = 'form-hint';
  note.setAttribute('role', 'status');
  const add = document.createElement('button');
  add.type = 'button';
  add.className = 'btn btn-outline btn-sm';
  add.textContent = '+ Add slab';
  wrap.append(list, note, add);
  box.after(wrap);

  const read = () => [...list.children].map(row => {
    const at = k => row.querySelector(`[data-slab="${k}"]`);
    return { from: at('from').value.trim(), to: at('to').value.trim(), value: at('value').value.trim(), as: at('as').value, max: at('max').value.trim(), on: at('on').checked };
  });
  const sync = () => {
    const rows = read();
    box.value = writeSlabs(rows);
    note.textContent = slabNote(rows);
    for (const row of list.children) {
      const priced = row.querySelector('[data-slab="as"]').value === '@';
      for (const el of row.querySelectorAll('[data-cap]')) el.hidden = priced;
    }
    box.dispatchEvent(new Event('change', { bubbles: true }));
  };
  const word = (text, cap) => {
    const s = document.createElement('span');
    s.textContent = text;
    if (cap) s.dataset.cap = '1';
    return s;
  };
  const number = (key, label, value, cap) => {
    const el = document.createElement('input');
    el.type = 'number';
    el.min = '0';
    el.step = 'any';
    el.className = 'form-input';
    el.dataset.slab = key;
    if (cap) el.dataset.cap = '1';
    el.setAttribute('aria-label', label);
    el.value = value;
    el.style.width = '88px';
    return el;
  };
  const addRow = r => {
    const row = document.createElement('div');
    Object.assign(row.style, { display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: '6px', marginBottom: '6px' });
    const as = document.createElement('select');
    as.className = 'form-select';
    as.dataset.slab = 'as';
    as.setAttribute('aria-label', 'Gives as');
    as.style.width = 'auto';
    for (const [value, text] of [['%', '% off'], ['-', 'Rs off'], ['@', 'Rs price']]) as.add(new Option(text, value, false, value === r.as));
    const to = number('to', 'Up to price', r.to);
    to.placeholder = 'above';
    const max = number('max', 'Rs off at most', r.max, true);
    max.placeholder = 'no limit';
    const onLabel = document.createElement('label');
    Object.assign(onLabel.style, { display: 'inline-flex', alignItems: 'center', gap: '4px' });
    const on = document.createElement('input');
    on.type = 'checkbox';
    on.dataset.slab = 'on';
    on.checked = r.on;
    onLabel.append(on, 'On');
    const drop = document.createElement('button');
    drop.type = 'button';
    drop.className = 'btn btn-ghost btn-sm';
    drop.textContent = '×';
    drop.setAttribute('aria-label', 'Remove slab');
    drop.addEventListener('click', () => { row.remove(); sync(); });
    row.append(word('Rs'), number('from', 'From price', r.from), word('to'), to, number('value', 'Gives', r.value), as, word('max Rs', true), max, onLabel, drop);
    list.append(row);
    return row;
  };
  list.addEventListener('input', sync);
  list.addEventListener('change', sync);
  add.addEventListener('click', () => {
    const last = read().pop();
    addRow({ from: last ? last.to : '0', to: '', value: '', as: last ? last.as : '%', max: '', on: true }).querySelector('[data-slab="from"]').focus();
    sync();
  });
  return {
    show(on) {
      const rows = on ? readSlabs(box.value) : null;
      wrap.hidden = !rows;
      box.hidden = !!rows;
      if (!rows) return;
      list.replaceChildren();
      (rows.length ? rows : [{ from: '0', to: '', value: '', as: '%', max: '', on: true }]).forEach(addRow);
      note.textContent = slabNote(rows);
      for (const row of list.children) {
        const priced = row.querySelector('[data-slab="as"]').value === '@';
        for (const el of row.querySelectorAll('[data-cap]')) el.hidden = priced;
      }
    },
  };
}

// attachOfferChips keeps a comma list of offer ids in box and shows it as
// names with a search to add more (663.2).
export function attachOfferChips(box) {
  box.type = 'hidden';
  const wrap = document.createElement('div');
  const chips = document.createElement('div');
  Object.assign(chips.style, { display: 'flex', flexWrap: 'wrap', gap: '6px' });
  const search = document.createElement('input');
  search.type = 'text';
  search.className = 'form-input';
  search.autocomplete = 'off';
  search.placeholder = 'Add an offer';
  search.setAttribute('aria-label', 'Add an offer');
  wrap.append(chips, search);
  box.after(wrap);
  const names = new Map();
  const ids = () => box.value.split(/[,;\n]+/).map(s => s.trim()).filter(Boolean);
  const save = list => {
    box.value = list.join(', ');
    paint();
    box.dispatchEvent(new Event('change', { bubbles: true }));
  };
  const paint = () => {
    chips.replaceChildren(...ids().map(id => {
      const chip = document.createElement('button');
      chip.type = 'button';
      chip.className = 'btn btn-outline btn-sm';
      chip.textContent = `${names.get(id) || id} ×`;
      chip.setAttribute('aria-label', `Remove ${names.get(id) || id}`);
      chip.addEventListener('click', () => save(ids().filter(x => x !== id)));
      return chip;
    }));
    chips.style.marginBottom = chips.children.length ? '6px' : '';
  };
  paint();
  Promise.all(ids().map(async id => {
    const res = await apiFetch(`/api/v1/doc/Offer/${encodeURIComponent(id)}`);
    if (res && res.ok) { const doc = await res.json(); names.set(id, doc.name || id); }
  })).then(paint).catch(() => {});
  attachLinkTypeahead(search, 'Offer', {
    noSetupHint: true, showAllOnFocus: true,
    onPick: doc => {
      search.value = '';
      const id = String(doc.id || doc.code || '');
      if (!id || ids().includes(id)) return;
      names.set(id, doc.name || id);
      save([...ids(), id]);
    },
  });
}

// wireCouponForm: a coupon that gives offers has no discount, limit, brands or
// categories of its own - the offers hold them. On a coupon-on-purchase rule
// (ruleForm) the brands and categories are the bill that earns it, so they stay.
export function wireCouponForm(body, ruleForm = false) {
  const type = body.querySelector('[name="discount_type"]');
  const offers = body.querySelector('[name="offers"]');
  if (!type || !offers) return;
  attachOfferChips(offers);
  const own = ruleForm ? ['discount_value', 'max_discount'] : ['discount_value', 'max_discount', 'brands', 'categories'];
  const groupOf = name => body.querySelector(`[name="${name}"]`)?.closest('.form-group');
  const paint = () => {
    const gives = type.value === 'Offer';
    for (const name of own) {
      const g = groupOf(name);
      if (g) g.hidden = gives;
    }
    const g = groupOf('offers');
    if (g) g.hidden = !gives;
  };
  paint();
  type.addEventListener('change', () => {
    if (type.value === 'Offer') {
      for (const name of own) {
        const el = body.querySelector(`[name="${name}"]`);
        if (el) el.value = '';
      }
    } else {
      offers.value = '';
    }
    paint();
  });
}

const TAKES_PCT = new Set(['Percentage Off', 'Item Price Slabs', 'Spend Slabs', 'Quantity Slabs']);
const NO_MONEY_OFF = new Set(['Gift With Purchase', 'Bonus Points']);

// attachOfferTry shows only the limits this type of offer can keep, and puts
// Try it at the end of the form: sample lines priced by the server with the
// form's values as they are, nothing saved (663.4).
//
// savedID is the offer being edited, blank for a new one (690.1): the server
// then prices the form's offer instead of its saved copy, not on top of it.
export function attachOfferTry(body, savedID) {
  const type = body.querySelector('[name="offer_type"]');
  if (!type || body.querySelector('[data-offer-try]')) return;
  const groupOf = name => body.querySelector(`[name="${name}"]`)?.closest('.form-group');
  const paint = () => {
    const show = { discount_on: TAKES_PCT.has(type.value), keep_margin_pct: !NO_MONEY_OFF.has(type.value), budget_amount: !NO_MONEY_OFF.has(type.value) };
    for (const [name, on] of Object.entries(show)) {
      const g = groupOf(name);
      if (g) g.hidden = !on;
    }
  };
  paint();
  type.addEventListener('change', paint);

  const make = (tag, props = {}, style = {}) => {
    const el = Object.assign(document.createElement(tag), props);
    Object.assign(el.style, style);
    return el;
  };
  const wrap = make('div', { className: 'form-group' }, { gridColumn: '1 / -1' });
  wrap.dataset.offerTry = '1';
  const list = make('div');
  const add = make('button', { type: 'button', className: 'btn btn-outline btn-sm', textContent: '+ Add line' });
  const go = make('button', { type: 'button', className: 'btn btn-primary btn-sm', textContent: 'Try' });
  const buttons = make('div', {}, { display: 'flex', gap: '8px' });
  buttons.append(add, go);
  const out = make('div', {}, { marginTop: '8px' });
  out.setAttribute('role', 'status');
  wrap.append(make('div', { className: 'form-label', textContent: 'Try it' }), list, buttons, out);

  const box = (key, kind, label, width, value = '') => {
    const el = make('input', { type: kind, className: 'form-input', value, placeholder: label, autocomplete: 'off' }, { width });
    if (kind === 'number') { el.min = '0'; el.step = key === 'qty' ? '1' : 'any'; }
    el.dataset.try = key; // no name: the form's save must not read it
    el.setAttribute('aria-label', label);
    return el;
  };
  const addRow = price => {
    const row = make('div', {}, { display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: '6px', marginBottom: '6px' });
    const item = box('sku', 'text', 'Any item', '220px');
    const cost = box('price', 'number', 'Price', '110px', price);
    const drop = make('button', { type: 'button', className: 'btn btn-ghost btn-sm', textContent: '×' });
    drop.setAttribute('aria-label', 'Remove line');
    drop.addEventListener('click', () => { if (list.children.length > 1) row.remove(); });
    const qty = box('qty', 'number', 'Qty', '80px', '1');
    row.append(item, cost, qty, drop);
    list.append(row);
    attachLinkTypeahead(item, 'Item', {
      noSetupHint: true,
      onPick: doc => {
        item.value = String(doc.code || doc.id || '');
        const sells = Number(doc.selling_price || doc.mrp || 0);
        if (sells > 0) cost.value = sells;
      },
    });
    return cost;
  };
  addRow('1000');
  add.addEventListener('click', () => addRow('').focus());

  const rs = v => formatMoney(v);
  const show = d => {
    const lines = [make('div', { textContent: d.words }, { fontWeight: '600' })];
    const table = make('table', { className: 'data-table' }, { marginTop: '6px' });
    const tr = (cells, tag) => {
      const row = make('tr');
      cells.forEach((c, i) => row.append(make(tag, { textContent: c }, i ? { textAlign: 'right' } : {})));
      return row;
    };
    const other = d.lines.reduce((sum, l) => sum + (l.other_off || 0), 0);
    const head = make('thead'), rows = make('tbody');
    head.append(tr(['Item', 'Price', 'Qty', 'This offer', ...(other ? ['Other offers'] : []), 'To pay'], 'th'));
    for (const l of d.lines) {
      rows.append(tr([l.sku || 'Any item', rs(l.sale_price), l.qty, rs(l.discount), ...(other ? [rs(l.other_off)] : []), rs(l.net_amount)], 'td'));
    }
    table.append(head, rows);
    const scroll = make('div', {}, { overflowX: 'auto' });
    scroll.append(table);
    lines.push(scroll, make('div', { textContent: `Total ${rs(d.gross_amount)} · off ${rs(d.discount)}${other ? ` · other offers ${rs(other)}` : ''} · to pay ${rs(d.net_amount)}` }));
    if (d.gift) lines.push(make('div', { textContent: `Gift: ${d.gift}` }));
    if (d.charged) lines.push(make('div', { textContent: `Charged, not free (not a promo-only item): ${d.charged.join(', ')}` }));
    if (d.why) lines.push(make('div', { textContent: `Nothing off: ${d.why}` }));
    for (const o of d.others || []) {
      lines.push(make('div', { className: 'form-hint', textContent: `${o.name}: ${o.why || `${rs(o.discount)} off`}` }));
    }
    out.replaceChildren(...lines);
  };
  go.addEventListener('click', async () => {
    const offer = savedID ? { id: savedID } : {};
    for (const el of body.querySelectorAll('[name]')) {
      offer[el.name] = el.type === 'checkbox' ? el.checked : el.type === 'number' ? (el.value === '' ? null : Number(el.value)) : el.value;
    }
    const at = (row, key) => row.querySelector(`[data-try="${key}"]`).value.trim();
    const lines = [...list.children].map(row => ({ sku: at(row, 'sku'), qty: Math.trunc(Number(at(row, 'qty'))) || 0, sale_price: Number(at(row, 'price')) || 0 }));
    go.disabled = true;
    try {
      const res = await apiFetch('/api/v1/pos/offers/preview', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ offer, try: lines }) });
      if (!res) return;
      if (!res.ok) { out.replaceChildren(); await showApiError(res, 'Could not try this offer.'); return; }
      show(await res.json());
    } finally {
      go.disabled = false;
    }
  });
  body.append(wrap);
}
