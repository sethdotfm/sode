// One rule for the text of a cell (docs/panels-design.md, Cell text). It has two lines at the most and breaks at spaces
// only. A long text gets smaller letters, down to the floor. One that still does not fit loses its middle, since the
// names of a router differ most at the end. Pure: wide(text) gives the width of the text in letters of 1 px.
// space is the letter spacing in px, which does not follow the size.
const SAFE = 1.01; // the browser rounds each letter

// The best break into at most `lines` lines: { lines, wide } with the smallest widest line. extra is the width of an icon
// beside the text, in the size of the letters.
function breaks(text, lines, wide, extra) {
  const words = text.split(' ');
  let best = { lines: [text], wide: wide(text) + extra };
  if (lines < 2) return best;
  for (let i = 1; i < words.length; i++) {
    const two = [words.slice(0, i).join(' '), words.slice(i).join(' ')];
    const w = Math.max(...two.map(wide)) + extra;
    if (w < best.wide) best = { lines: two, wide: w };
  }
  return best;
}

// { size, lines, cut } for a box of w by h px. base is the largest size, floor the smallest one before a cut.
export function fitName(name, { w, h = Infinity, base, floor, lead = 1.25, lines = 2, extra = 0, space = 0, wide }) {
  const text = String(name).trim().replace(/\s+/g, ' ');
  const top = Math.max(base, floor);
  const room = (b) => w / SAFE - space * Math.max(...b.lines.map((l) => [...l].length));
  const sized = (t, n) => {
    const b = breaks(t, n, wide, extra);
    return { ...b, size: Math.min(top, room(b) / (b.wide || 1), h / lead / b.lines.length) };
  };
  const one = sized(text, 1);
  const two = lines > 1 ? sized(text, 2) : one;
  // A break only for larger letters.
  const best = two.size > one.size ? two : one;
  if (best.size >= floor || !text) return { size: Math.max(floor, best.size), lines: best.lines, cut: false };
  const allowed = lines > 1 && h >= 2 * lead * floor ? 2 : 1;
  const fits = (t) => {
    const b = breaks(t, allowed, wide, extra);
    return b.wide * floor <= room(b);
  };
  // At the floor only the height can be too small, and a cut does not help that.
  if (fits(text)) return { size: floor, lines: breaks(text, allowed, wide, extra).lines, cut: false };
  const chars = [...text];
  for (let keep = chars.length - 1; keep > 1; keep--) {
    const tail = Math.ceil(keep * 0.6);
    const t = `${chars.slice(0, keep - tail).join('')}…${chars.slice(chars.length - tail).join('')}`;
    if (fits(t)) return { size: floor, lines: breaks(t, allowed, wide, extra).lines, cut: true };
  }
  return { size: floor, lines: ['…'], cut: true };
}
