// Guide beside the screen (item 648.1): the top bar's Guide button opens this
// panel, so the form being asked about stays open and in use. A wide window
// makes room for it; a narrow one shows it over the bottom corner, a phone as a
// sheet at the foot. view-guide.js draws Guide in it. One at a time: opening
// Guide's own page closes the panel.

const button = () => document.getElementById('menu-guide');

/** draw(container) puts Guide in; closed() is told when it goes; moved() is called when another screen shows. */
export function guidePanel({ draw, closed, moved, page }) {
  let dock = null, timer = 0, back = null;
  function lit(on) { const b = button(); if (b) b.setAttribute('aria-expanded', String(on)); document.body.classList.toggle('guide-docked', on); }
  function close({ focus = true } = {}) {
    if (!dock) return;
    clearInterval(timer);
    dock.remove();
    dock = null;
    lit(false);
    closed();
    if (focus) (back && back.isConnected ? back : button())?.focus?.({ preventScroll: true });
    back = null;
  }
  async function open() {
    if (dock) return dock;
    const was = document.activeElement;
    back = was && was !== document.body ? was : null;
    dock = document.createElement('aside');
    dock.id = 'guide-dock';
    dock.className = 'guide-dock';
    dock.setAttribute('aria-label', 'Guide');
    dock.innerHTML = `<div class="guide-dock-top"><button type="button" class="guide-dock-btn" data-dock="page" title="Full page" aria-label="Full page">&#x2922;</button>
      <button type="button" class="guide-dock-btn" data-dock="close" title="Close" aria-label="Close Guide">&times;</button></div>`;
    const mine = dock;
    dock.addEventListener('click', e => {
      const what = e.target.closest('[data-dock]')?.dataset.dock;
      if (what === 'close') close(); else if (what === 'page') { close({ focus: false }); page(); }
    });
    dock.addEventListener('keydown', e => {
      if (e.key !== 'Escape' || e.defaultPrevented || e.target.getAttribute?.('aria-expanded') === 'true') return;
      e.stopPropagation();
      close();
    });
    document.getElementById('app-root').append(dock);
    lit(true);
    await draw(dock);
    if (mine !== dock) return null;
    timer = setInterval(() => { if (!document.hidden) moved(); }, 1000);
    return dock;
  }
  return { open, close, isOpen: () => !!dock };
}
