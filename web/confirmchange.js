// What changed on the router while a Confirm was open: what each route was when the Confirm first showed it, and what it is
// now. Pure (node-tested); confirmlive.js draws it.

const NAMED = 3;
const words = (texts) => (texts.length > NAMED ? `${texts.length} sources` : texts.join(', ').replace(/, ([^,]*)$/, ' and $1'));

// seen: a Map of what the Confirm showed first, one for each open. rows: [{ key, dst, now: [{ src, text, levels }] }]. src
// null is not known, so it is never a change. levelWords(levels, row) names the levels, when not all of them changed.
export function changesSince(seen, rows, levelWords) {
  const out = [];
  for (const row of rows) {
    const levels = [];
    const [was, now] = [new Set(), new Set()];
    for (const g of row.now || []) {
      for (const l of g.src == null ? [] : g.levels) {
        const k = `${row.key} ${l}`;
        const first = seen.get(k);
        if (!first) seen.set(k, g);
        else if (first.src !== g.src) {
          levels.push(l);
          was.add(first.text);
          now.add(g.text);
        }
      }
    }
    if (!levels.length) continue;
    const all = levels.length === row.now.flatMap((g) => g.levels).length;
    const on = all
      ? ''
      : `, ${levelWords(
          levels.sort((a, b) => a - b),
          row,
        )}`;
    const [before, after] = [words([...was]), words([...now])];
    const what = before === after ? 'Currently shows the new sources' : `it was ${before}, now it is ${after}`;
    out.push(`The current route changed on ${row.dst}${on}: ${what}.`);
  }
  return out;
}
