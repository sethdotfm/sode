// Hex colors: the one check for every color box (Level colors, Role colors, the Cell tab's Color). Pure, Node-tested.
// A box takes #rgb or #rrggbb, with or without the #. Sode stores #rrggbb in lower case. Keep in step with normColor
// and HexColor in internal/config/config.go.

const TYPED = /^#?([0-9a-f]{3}|[0-9a-f]{6})$/i;
const STORED = /^#[0-9a-f]{6}$/i;

// True when a box's text is a color that toHex can store.
export const isTypedHex = (v) => TYPED.test(String(v ?? '').trim());

// A box's text as #rrggbb in lower case, or '' when it is not a color.
export function toHex(v) {
  if (!isTypedHex(v)) return '';
  const h = String(v).trim().replace(/^#/, '').toLowerCase();
  return '#' + (h.length === 3 ? [...h].map((c) => c + c).join('') : h);
}

// True for a stored color: #rrggbb (a cell or a config value from the server).
export const isHex = (v) => typeof v === 'string' && STORED.test(v);
