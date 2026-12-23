// 635.2: the How list's choices read a saved formula and write it back the
// same, and a formula none of them fits stays Advanced, untouched.
// Run: node --test public/formula-box.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';

globalThis.escapeHTMLText = s => String(s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c]);
const { readHow, writeHow } = await import('./formula-box.js');

test('each choice writes a formula it reads back as the same choice', () => {
  for (const [text, how] of [
    ['[Design No]', 'copy'],
    ['colour', 'copy'],
    ['"Gold"', 'text'],
    ['"18"" chain"', 'text'],
    ['join(" ", brand, [Item Name], colour)', 'join'],
    ['join(", ", brand)', 'join'],
    ['switch(colour, "Gold", "Yellow Gold", "RG", "Rose Gold", colour)', 'change'],
    ['title([Item Name])', 'case'],
    ['round(weight, 2)', 'round'],
    ['first(colour, base_colour, "Multi")', 'first'],
    ['first(Colour, "Gold")', 'first'],
    ['IF category = "Rings" THEN "Ring" ELSE "Other"', 'if'],
    ['IF weight > 5 THEN "Heavy" ELSE ""', 'if'],
  ]) {
    const h = readHow(text);
    assert.equal(h.how, how, text);
    assert.equal(writeHow(h), text, text);
  }
});

test('Only for: every item, one test, or Advanced', () => {
  assert.equal(readHow('', true).how, 'every');
  for (const text of ['category = "Rings"', '[Metal Purity] <> "18K"', 'colour CONTAINS "gold"', 'code STARTS WITH "RNG"', 'size IS EMPTY', 'size IS NOT EMPTY', 'weight > 5']) {
    const h = readHow(text, true);
    assert.equal(h.how, 'test', text);
    assert.equal(writeHow(h), text, text);
  }
  assert.equal(readHow('category = "Rings" AND weight > 5', true).how, 'advanced');
});

test('anything else stays Advanced and is not rewritten', () => {
  for (const text of ['round(mrp * 0.9, -1)', 'colour.upper()', 'brand & " " & colour', 'switch(size, "S", "Small", "Other")', 'if category == "Rings":\n    return "Ring"']) {
    assert.equal(readHow(text).how, 'advanced', text);
    assert.equal(writeHow(readHow(text)), null, text);
  }
});

test('Change words takes one pair a line, and a quote inside a word', () => {
  assert.equal(writeHow({ how: 'change', a: 'Colour', words: 'Gold = Yellow Gold\n\nRG=Rose "Gold"\nno sign' }), 'switch(Colour, "Gold", "Yellow Gold", "RG", "Rose ""Gold""", Colour)');
  assert.equal(writeHow({ how: 'change', a: 'Metal Purity', words: '' }), '[Metal Purity]');
  assert.equal(writeHow({ how: 'copy', a: '' }), '');
});
