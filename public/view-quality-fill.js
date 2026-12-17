// The inspection form that fills itself (ask 562, 562.11): the chosen receipt,
// order or production order gives the item, lot, store and quantity, and the
// item gives its plan. A pass is decided in the same press; a fail asks at once.

const rows = v => { try { const a = typeof v === 'string' ? JSON.parse(v || '[]') : v; return Array.isArray(a) ? a : []; } catch (_) { return []; } };
const first = (o, ...keys) => { for (const k of keys) if (o[k] !== undefined && o[k] !== null && o[k] !== '') return o[k]; return ''; };

// sourceLines is what a source document can have inspected on it.
async function sourceLines(doctype, id) {
  const res = await apiFetch(`/api/v1/doc/${doctype}/${encodeURIComponent(id)}`);
  if (!res || !res.ok) return null;
  const doc = await res.json();
  const location = first(doc, 'location', 'store', 'location_code');
  if (doctype === 'ProductionOrder') {
    const bom = doc.bom_id ? await apiFetch(`/api/v1/doc/BOM/${encodeURIComponent(doc.bom_id)}`) : null;
    const item = bom && bom.ok ? (await bom.json()).parent_item : '';
    return [{ item: item || '', batch: first(doc, 'batch_no'), location, qty: first(doc, 'completed_qty', 'qty', 'quantity') }];
  }
  return rows(doctype === 'GRN' ? doc.received_items : doc.items).map(l => ({
    item: first(l, 'sku', 'item', 'item_code'), batch: first(l, 'batch_no', 'batch_number', 'lot_no'),
    location: first(l, 'location') || location, qty: first(l, 'accepted_qty', 'received_qty', 'qty', 'quantity')
  })).filter(l => l.item);
}

// wireSourceFill fills the form from the source box each time it changes.
export function wireSourceFill(form, plans, doctypeOf) {
  const box = name => form.querySelector(`#qi-${name}`);
  const apply = line => {
    box('item').value = line.item; box('batch').value = line.batch; box('loc').value = line.location;
    box('qty').value = line.qty;
    box('qty').dispatchEvent(new Event('input')); // the AQL sample follows the quantity
    const plan = plans.find(p => p.item === line.item);
    if (box('plan').value === (plan ? plan.id : '')) return;
    box('plan').value = plan ? plan.id : '';
    box('plan').dispatchEvent(new Event('change')); // its readings
  };
  let asked = 0;
  return source => source.addEventListener('change', async () => {
    const mine = ++asked;
    form.querySelector('#qi-line-wrap')?.remove();
    const id = source.value.trim();
    const lines = id ? await sourceLines(doctypeOf(), id) : null;
    if (mine !== asked || !lines || !lines.length) return;
    if (lines.length > 1) {
      const wrap = document.createElement('div');
      wrap.className = 'form-group s-50435f';
      wrap.id = 'qi-line-wrap';
      wrap.innerHTML = `<label class="form-label" for="qi-line">Line</label><select id="qi-line" class="form-select">${lines.map((l, i) =>
        `<option value="${i}">${escapeHTMLText([l.item, l.batch, l.qty].filter(Boolean).join(' · '))}</option>`).join('')}</select>`;
      source.closest('.form-group').after(wrap);
      wrap.querySelector('select').addEventListener('change', e => apply(lines[Number(e.target.value)]));
    }
    apply(lines[0]);
  });
}

// finishInspection takes a recorded inspection to its decision: a pass is
// accepted (production: sent for approval), a fail opens its question.
export async function finishInspection(out, body, { post, decide, reload }) {
  let said = `Inspection ${out.id}: ${out.result}.`;
  if (body.source_type === 'Production') {
    if (await post('/api/v1/approval/submit', { doctype: 'QualityInspection', document_id: out.id }, 'Could not submit the inspection.', 'Quality Inspection')) said += ' Sent for approval.';
  } else if (out.result === 'Pass') {
    if (await post(`/api/v1/quality/inspection/${encodeURIComponent(out.id)}/dispose`, { disposition: 'Accept' }, 'The decision could not be recorded.', 'Quality Inspection')) said += ' Accepted.';
  }
  showToast(said, { variant: out.result === 'Pass' ? 'success' : 'info' });
  await reload();
  if (out.result !== 'Pass' && body.source_type !== 'Production') await decide({ ...body, id: out.id, result: out.result });
}
