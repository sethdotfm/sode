// The smart menu's Multi-select item (editormenu.js draws it): the order in which Find, the Artwork tool and Wrap fill the
// selected squares.
import { FILL_ORDERS, selSquares, single } from './gridmodel.js';

// The kit's arrow for the direction the fill starts in; the two snakes use the arrow that turns back.
const ORDER_ICON = {
  across: 'arrow-right',
  'across-rev': 'arrow-left',
  'snake-across': 'arrow-right-left',
  down: 'arrow-down',
  'down-rev': 'arrow-up',
  'snake-down': 'arrow-down-up',
};

// dragged is true while a drag of the corner grip is the last action. pick(id) sets the order.
export function orderItems(g, { order, dragged, pick }) {
  if (!g.sel || !(dragged || (selSquares(g) > 1 && !single(g)))) return [];
  return [
    {
      label: 'Multi-select',
      icon: 'square-stack',
      note: 'The order in which Sode fills the selected squares.',
      sub: FILL_ORDERS.map((o) => ({ label: o.name, icon: ORDER_ICON[o.id], current: o.id === order, run: () => pick(o.id) })),
    },
  ];
}
