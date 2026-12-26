// Items 669.2 and 669.4: the browser never asks for what the server would refuse.
// 669.2: nothing searches a record type whose module the client's plan has off. minn
// (HR off) logged SAAS-0191 on GET /api/v1/doc/Employee each time its admin typed a
// code in the Guide box, because listOpen() said yes to every type for an admin. This
// runs app.js's own doctypeOn() and listOpen() on a plan like minn's, and checks that
// the link-field search and the Guide's two look-up doors ask first.
// 669.4: PIM Home's design tiles ask for designs only with the right to see them.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import vm from 'node:vm';

const src = readFileSync(new URL('./app.js', import.meta.url), 'utf8');
const fn = name => {
  const at = src.indexOf(`\nfunction ${name}(`);
  assert.ok(at >= 0, `app.js has function ${name}`);
  return src.slice(at, src.indexOf('\n}', at) + 2);
};

function app({ active, isAdmin = true, owned = [] }) {
  const ctx = {
    state: { activeDoctypes: active.map(name => ({ name })), permissions: { isAdmin, doctypes: new Set(owned) } },
    listMenuEntryId: () => null,
    screenOpen: () => false,
  };
  vm.runInNewContext(['doctypeOn', 'canReadDoctype', 'ownsDoctype', 'listOpen'].map(fn).join('\n') +
    '\nthis.doctypeOn = doctypeOn; this.listOpen = listOpen;', ctx);
  return ctx;
}

test('a type whose module is off is no list, even for an admin', () => {
  const a = app({ active: ['Item', 'Customer', 'Vendor', 'Location'] });
  assert.equal(a.listOpen('Employee'), false);
  assert.equal(a.doctypeOn('Employee'), false);
  for (const d of ['Item', 'Customer', 'Vendor', 'Location']) assert.equal(a.listOpen(d), true, d);
});

test('a role still needs its own right to a type that is on', () => {
  const a = app({ active: ['Item', 'Employee'], isAdmin: false, owned: ['Item'] });
  assert.equal(a.listOpen('Item'), true);
  assert.equal(a.listOpen('Employee'), false);
});

test('before the record types have loaded, every type counts as on', () => {
  const a = app({ active: [] });
  assert.equal(a.doctypeOn('Employee'), true);
  assert.equal(a.listOpen('Employee'), true);
});

test('the Guide reads no record type whose module is off', () => {
  const guide = readFileSync(new URL('./view-guide.js', import.meta.url), 'utf8');
  const line = guide.split('\n').find(l => l.startsWith('const offType = '));
  assert.ok(line, 'view-guide.js has offType');
  const ctx = { window: { doctypeOn: d => d !== 'Employee' } };
  vm.runInNewContext(line.replace('const offType', 'this.offType'), ctx);
  assert.equal(ctx.offType('/api/v1/doc/Employee?q=d01106&limit=20'), true);
  assert.equal(ctx.offType('/api/v1/doc/Employee/meta'), true);
  assert.equal(ctx.offType('/api/v1/doc/Item?q=d01106&limit=20'), false);
  assert.equal(ctx.offType('/api/v1/stores/mine'), false);
  // getJSON and mustGet, every Guide look-up's two doors, ask it first.
  for (const head of ['const getJSON = async url => {', 'async function mustGet(url) {']) {
    const at = guide.indexOf(head);
    assert.ok(at >= 0, head);
    assert.match(guide.slice(at + head.length, at + head.length + 60), /^\s*if \(offType\(url\)\) return null;/, head);
  }
});

test('PIM Home asks for designs only with the right to see them', () => {
  const pim = readFileSync(new URL('./view-pim-products.js', import.meta.url), 'utf8');
  const at = pim.indexOf('export async function productHomeTiles(grid) {');
  assert.ok(at >= 0, 'view-pim-products.js has productHomeTiles');
  const body = pim.slice(at, pim.indexOf('\n}', at));
  const guard = body.indexOf("if (!canReadDoctype('ProductFamily')) return;"), call = body.indexOf('getJSON(`${API}?limit=1`)');
  assert.ok(guard > 0 && call > guard, 'the ProductFamily check comes before the products call');
});

test('the link-field search asks doctypeOn before it calls the server', () => {
  const body = fn('attachTypeahead');
  const call = body.indexOf('/api/v1/doc/${doctype}?q=');
  assert.ok(call > 0, 'attachTypeahead searches /api/v1/doc/<type>');
  assert.match(body.slice(Math.max(0, call - 400), call), /if \(!doctypeOn\(doctype\)\) \{ closeMenu\(\); return; \}/);
});
