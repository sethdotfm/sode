// The Multiview warnings under the Pages list (multiviewwarnings.js). Text only: a control here would move as they come
// and go.
import { el, $, showSlot } from './core.js';
import { multiviewWarnings } from './multiviewwarnings.js';
import { isGridPanel } from './gridpaneledges.js';
import { tone } from './tones.js';

export function initMultiviewWarnings(ed) {
  const list = el('ul', 'sode-pages__warnlist');
  const alert = el('div', `${tone('warn', 'alert')} sode-pages__warn`, el('div', null, el('div', 'bl-alert__title', 'Multiview'), list));
  alert.id = 'ed-multiview-warn';
  alert.setAttribute('role', 'status');
  const node = el('div', 'sode-pages__warnroom', alert);
  // In one column, what is under the Pages moves with their height. There the warnings go under the sidebar, in a room of
  // one height (panels.css), or a page scrolled to its end would move with them.
  // Keep the width in step with the one-column media queries in panels.css.
  const oneColumn = matchMedia('(max-width: 64rem)');
  const place = () => (oneColumn.matches ? document.querySelector('.sode-ed__body').after(node) : $('ed-pages').append(node));
  oneColumn.addEventListener('change', place);
  let drawn = null;
  const paint = () => {
    node.hidden = isGridPanel(ed.fields());
    const lines = ed.readOnly() ? [] : multiviewWarnings({ ...ed.fields(), pages: ed.pages() });
    const key = lines.join('\n');
    if (key === drawn) return;
    drawn = key;
    list.replaceChildren(...lines.map((x) => el('li', null, x)));
    showSlot(alert, lines.length > 0);
  };
  // Every change repaints the grid, a Page's name, order and On switch too.
  ed.onPaint(paint);
  place();
  paint();
}
