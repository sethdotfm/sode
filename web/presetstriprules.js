// The Presets strip's keys (GLOSSARY.md, Preset key): pure, so Node tests load them. Alt+1 to Alt+9 (Option on a Mac)
// go to the first nine presets on the strip, by position.

export const STRIP_KEYS = 9;

// The strip's chips: the first nine refs of order (every preset, in the person's order) that live(ref) allows, each with
// its key. A preset outside the person's Rights takes no place.
export const stripSlots = (order, live) =>
  order
    .filter(live)
    .slice(0, STRIP_KEYS)
    .map((ref, i) => ({ key: i + 1, ref }));

// Alt+1 to 9 (Option on a Mac), with Shift to fill the boxes: { key, fill, prevent } for chord (keys.js chord), else
// null. isMac: the caller's platform (keys.js mac). filled(n): key n has a chip. A Mac prevents only a key with a chip,
// so Option+digit on an empty key types its character. Windows and Linux prevent each one, since Firefox switches tabs
// on Alt+digit.
export function altDigit(chord, { isMac, filled }) {
  const m = /^alt\+(shift\+)?([1-9])$/.exec(chord);
  if (!m) return null;
  const key = +m[2];
  return { key, fill: !!m[1], prevent: !isMac || filled(key) };
}
