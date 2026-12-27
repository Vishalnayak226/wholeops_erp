// 678.2: a document print keeps its file in the page. The request names the
// printer and the size only, and PrintBridge gets the page's own copy, whole.
// minn waited up to 2 s a bill while the PDF went to the server and back.
// Run: node --test public/print-agent-flow.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';

const calls = [], printed = [];
let answer;
const routing = {
  printComputer: async () => 'TILL-1',
  needsChoice: async () => false,
  installedHere: async () => true,
  notMapped: () => 'not mapped',
  printKindFor: (k) => k,
  printOn: async (printer, items, copies) => { printed.push({ printer, items, copies }); return printer.os_printer_name; }
};
Object.assign(globalThis, {
  agentLastError: '',
  window: { PrintAgent: { connect: async () => {} }, erpWorkingStore: { code: 'LOC-0001' } },
  loadViewModule: async () => routing,
  showToast: () => {},
  getErrorMessage: async (_res, d) => d,
  apiFetch: async (url, init) => { calls.push({ url, body: JSON.parse(init.body) }); return { ok: true, json: async () => structuredClone(answer) }; }
});
const { agentTryPrint } = await import('./print-agent-flow.js');

const PDF = 'JVBERi0xLjQK'.repeat(1000);
const reset = () => {
  calls.length = 0; printed.length = 0;
  answer = { format: 'PDF', copies: 1, printer: { code: 'PRI1', os_printer_name: 'Till printer' },
    items: [{ type: 'pixel', format: 'pdf', flavor: 'base64', data: '', options: { pageWidth: '4.000' } }] };
};
const payloadCall = () => calls.find(c => c.url.endsWith('/print/agent/payload'));

test('the file does not travel, and the printer gets it whole', async () => {
  reset();
  assert.equal(await agentTryPrint('Document', { documentRef: 'INV-1', dataBase64: PDF, docFormat: 'pdf', quiet: true }), true);
  const body = payloadCall().body;
  assert.equal(body.data_held, true);
  assert.ok(!JSON.stringify(body).includes('JVBER'), 'the PDF was sent to the server');
  assert.equal(printed[0].items[0].data, PDF);
  assert.equal(printed[0].items[0].options.pageWidth, '4.000', "the server's page size is kept");
});

test('a pasted data: prefix and line breaks are taken off, as the server did', async () => {
  reset();
  await agentTryPrint('Document', { dataBase64: 'data:application/pdf;base64,JVBE\r\nRi0x', docFormat: 'pdf', quiet: true });
  assert.equal(printed[0].items[0].data, 'JVBERi0x');
});

test('an empty file prints nothing and says so', async () => {
  reset();
  const why = {};
  assert.equal(await agentTryPrint('Document', { dataBase64: 'data:application/pdf;base64,', quiet: true, why }), false);
  assert.equal(printed.length, 0);
  assert.match(why.reason, /empty/);
});

test('a job the server builds is printed as the server sent it', async () => {
  reset();
  answer.items = [{ type: 'raw', format: 'command', flavor: 'plain', data: '^XA^XZ' }];
  await agentTryPrint('Sticker', { skus: ['A'], quiet: true });
  assert.equal(payloadCall().body.data_held, undefined);
  assert.equal(printed[0].items[0].data, '^XA^XZ');
});
