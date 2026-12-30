// Where the search tools of History stay while a step scrolls the list to its match. Pure; historystick.js measures.
// Lengths are pixels from the top of the scroller. natural and rowTop are the places of the tools and of the match with
// no scroll. y is where the tools show now, h their height, base the highest place they can have, end the bottom of the
// scroller. The browser draws sticky tools at max(natural - scroll, top).

// A press never moves the tools: they stick at y, and the match goes to the middle of the room under them. The match
// comes after the tools in the page, so a scroll that keeps them stuck can always show it. With less room than the match
// needs, the tools go up by what is missing.
export function stepScroll({ y, h, base, end, natural, rowTop, rowH }) {
  const top = Math.max(base, Math.min(y, end - rowH - h));
  const under = top + h;
  const first = rowTop - under; // the match directly under the tools
  const middle = first - Math.max(0, end - under - rowH) / 2;
  return { top, scroll: Math.max(0, natural - top, Math.min(first, middle)) };
}

// The scroll that puts the tools' own place at y, so the list starts under them and they need not stick.
export const homeScroll = ({ natural, y }) => Math.max(0, natural - y);
