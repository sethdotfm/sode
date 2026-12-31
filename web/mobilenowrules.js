// The words of the phone's Currently card and of the line over Take. Pure, no imports, so Node tests them.

// The sources of a split destination that show before the card counts the rest.
export const NOW_ROWS = 3;

export function nowRows(groups, open) {
  if (open || groups.length <= NOW_ROWS) return { rows: groups, more: 0 };
  return { rows: groups.slice(0, NOW_ROWS - 1), more: groups.length - NOW_ROWS + 1 };
}

// rows: [{ text, levels }], one for each source, levels in words ("all levels", "levels 1-4"). The count comes first, so a
// line that is cut still says that the levels do not agree.
export function nowLine(rows) {
  if (!rows.length) return '';
  if (rows.length === 1) return `Now ${rows[0].text}, ${rows[0].levels}`;
  return `Now ${rows.length} sources: ${rows.map((r) => `${r.text} on ${r.levels.replace(/^levels? /, '')}`).join(', ')}`;
}

// Why Take sends nothing, or what it leaves out: { off, text }. title: the words of planBlocked's block, '' for none.
// server: the Server link is up. down: the prefixes of the routers of the take with no link ('' for the only router).
// holds: { label, text } of each destination that the server refuses. total: the destinations of the take.
export function goStop({ title = '', server = true, down = [], holds = [], total = 0 }) {
  if (!server) return { off: true, text: 'The Server link is down' };
  if (down.length) {
    if (!down[0]) return { off: true, text: 'The Router link is down' };
    return { off: true, text: down.length === 1 ? `Router ${down[0]} is down` : `Routers ${down.join(', ')} are down` };
  }
  if (title && (!holds.length || holds.length < total)) return { off: true, text: title };
  if (!holds.length) return { off: false, text: '' };
  if (holds.length < total) {
    const [h] = holds;
    const text = holds.length === 1 ? `${h.label} left out: ${h.text}` : `${holds.length} of ${total} left out: ${holds.map((x) => x.label).join(', ')}`;
    return { off: false, text };
  }
  return { off: true, text: total === 1 ? holds[0].text : `All ${total} destinations are protected` };
}
