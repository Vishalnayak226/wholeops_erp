// Guide's answer to a "how do I" (item 557.5): the one part of a help page that
// answers it, shown in Guide itself instead of a link to the page. The help
// pages are the ERP's own, found by its own search: no AI, no tokens.

const V = new URL(import.meta.url).search;
const { knowledge } = await import('./guide-know.js' + V);

const text = el => (el.textContent || '').replace(/\s+/g, ' ').trim();

// A page as its parts: each heading with what stands under it.
function partsOf(html) {
  const t = document.createElement('template');
  t.innerHTML = html;
  t.content.querySelectorAll('.kb-anchor, img, figure, pre, script, style, iframe').forEach(el => el.remove());
  const parts = [{ head: '', slug: '', nodes: [] }];
  for (const el of [...t.content.children]) {
    if (/^H[1-4]$/.test(el.tagName)) parts.push({ head: text(el), slug: el.id, top: el.tagName === 'H1', nodes: [] });
    else if (text(el)) parts[parts.length - 1].nodes.push(el);
  }
  return parts.filter(p => p.nodes.length);
}

/** The part that answers `asked`: { head, slug, nodes }, short enough to read at once; or null. */
export function answerIn(html, asked) {
  const parts = partsOf(html);
  if (!parts.length) return null;
  const steps = p => p.nodes.some(n => n.matches('ol') || n.querySelector('ol'));
  const hits = knowledge(parts.map(p => ({ label: p.head, alt: p.nodes.map(text).join(' ').slice(0, 1500), p }))).search(asked, { limit: 4, min: 0.25 });
  // Of parts that fit about equally, the one with steps is the answer.
  const best = (hits.find(h => hits[0].score - h.score < 0.12 && steps(h.entry.p)) || hits[0])?.entry.p || parts.find(steps) || parts[0];
  // A lesson's own steps answer a "how do I"; what and why are on the page.
  const how = best.nodes.filter(n => n.matches('.kb-lesson-how'));
  if (how.length) return { head: best.head, slug: best.slug, nodes: how };
  const nodes = [];
  let size = 0;
  for (const n of best.nodes) {
    if (nodes.length && size + text(n).length > 1200) break;
    nodes.push(n);
    size += text(n).length;
    if (n.matches('ol')) break; // the steps are the end of it
  }
  return { head: best.head, slug: best.slug, nodes };
}
