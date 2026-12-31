// A Grid panel by touch and on the phone layout, and its Take button. Pure. A phone has no hover and
// no modifier keys.
import { plural } from './gridmodel.js';

const first = (picked, order) => order.find((n) => picked.includes(n));

// The press point of the numbered targets while no crosspoint is under the cursor, so picks show their Diagonal
// without hover. It is the first shown picked source and destination, else the cursor's column or row, else the
// first item. cur is a cursor (gridpanelcursor.js), axes the shown axes. Null with no shown picks.
export function restPoint(picks, axes, cur) {
  const src = first(picks.srcs, axes.srcs);
  const dst = first(picks.dsts, axes.dsts);
  if (src === undefined && dst === undefined) return null;
  return {
    src: src ?? axes.srcs[cur.j] ?? axes.srcs[0],
    dst: dst ?? axes.dsts[cur.i] ?? axes.dsts[0],
  };
}

// The word on every Take that sends staged routes (here and the main page's in desktop.js). A Buttons panel has its own
// rule (panelrow.js takeCount). It counts the routes only when
// it sends more than one, so the operator sees how many go. CSS gives the button room for the count, so it does not move.
export const takeWord = (n) => (n > 1 ? `Take ${n}` : 'Take');

// The Take button, on every layout: Enter for a phone. Instant mode holds nothing staged, so it has none. Armed is the
// look of a Take with routes waiting.
export function takeButton({ mode, staged, busy }) {
  const shown = mode === 'take';
  const n = shown ? staged : 0;
  return { shown, disabled: !n || busy, armed: !!n && !busy, label: takeWord(n) };
}

// pickName's mods for a click on a name. On the phone a tap adds or removes one name, as Cmd-click does, and a
// long-press (given as shiftKey) adds a range.
export const tapMods = (e, phone) => ({ range: !!e.shiftKey, toggle: phone || !!(e.metaKey || e.ctrlKey) });

// The chip beside Clear: what Esc and Clear drop next (picks, then staged routes). srcs and dsts count picked names;
// staged counts staged routes.
export function pickNote({ srcs, dsts, staged }) {
  if (srcs || dsts) return `${[dsts && plural(dsts, 'destination'), srcs && plural(srcs, 'source')].filter(Boolean).join(', ')} picked`;
  return staged ? `${staged} staged` : '';
}

// The chip's words as [shown, for screen readers]. The phone's band has room for a number only: the count of staged
// routes, or of picked names. worded: the Grid popup's bar has room for one word after it.
export function chipParts(words, phone, worded = false) {
  if (!phone || !words) return [words, ''];
  if (worded && words.endsWith(' staged')) return [words, ''];
  if (words.endsWith(' staged')) return [words.slice(0, -' staged'.length), ' staged'];
  const n = words.match(/\d+/g).reduce((sum, x) => sum + Number(x), 0);
  return [worded ? `${n} picked` : String(n), `: ${words}`];
}
