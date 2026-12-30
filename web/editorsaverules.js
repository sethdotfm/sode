// What the panel editor says when a panel cannot be saved, and the checks it makes before it sends one. Pure
// (test/editorsaverules.test.mjs). The REST messages are for an API caller, so a person gets other words here.
import { noRouter } from './gridmodel.js';
import { cellsIn, fixedDestsOf } from './panelrules.js';
import { pagesOf } from './panelpages.js';
import { isGridPanel } from './gridpaneledges.js';

// Every cell that names an item or levels and no router. With one router a blank router is that one. page is the number
// of the Page and id is its id. The order is the reading order, so the first one is the first that a person sees.
export function unroutedCells(pages, many) {
  if (!many) return [];
  return pages.flatMap((p, i) =>
    p.cells
      .filter(noRouter)
      .sort((a, b) => a.r - b.r || a.c - b.c)
      .map((cell) => ({ page: i + 1, id: p.id, cell })),
  );
}

export function unroutedText(found, nameOf) {
  const { page, cell } = found[0];
  const name = Number.isInteger(cell.n) || cell.caption ? nameOf(cell) : '';
  const at = `Page ${page}, row ${cell.r}, column ${cell.c}${name ? ` (${name})` : ''}`;
  return found.length === 1
    ? `${at} has no router. Choose its item again in Find.`
    : `${found.length} cells have no router. The first is ${at}. Choose each item again in Find.`;
}

const SHORT_NAME = 'A short name has 1 to 32 lowercase letters, digits and hyphens. It starts and ends with a letter or a digit.';
const LISTS = 'The Sources or Destinations list has an item that Sode cannot read. Remove the item, then add it again.';
const COLOR = 'A cell has a color that Sode cannot read. Choose its color again.';
const PAGE = 'A Page of this panel is not valid. Undo the last change of the Pages, then save again.';

// Part of a server message, and the words for a person. bad_request and conflict each have many causes, so the message
// tells them apart. The test fails when a message here is no longer in the Go files.
export const REFUSALS = [
  ['a panel needs a name', 'The panel has no name. Type a name.'],
  ['a short name has 1 to 32', SHORT_NAME],
  ['another panel already has that short name', 'Another panel has this short name. Type a different short name in the Panel tab.'],
  ['too many panels', 'Sode holds the most panels that it can. Delete a panel that nobody uses, then save again.'],
  ["this panel's artwork would pass the 64 MB total", 'The artwork of this panel is more than 64 MB. Delete some artwork, then save again.'],
  ["a panel's type is fixed when the panel is made", 'The panel type cannot change after the first save. Make a new panel for the other type.'],
  ['this panel changed after you read it', 'This panel changed elsewhere. Save again.'],
  ['rows and columns are 1 to', 'The grid has too many or too few rows or columns. Change Rows and Columns in the Panel tab.'],
  ['too many cells for the grid', 'A Page has more cells than its grid can hold. Remove some cells.'],
  ['a Page name is at most', 'A Page name is too long. Use 40 characters or fewer.'],
  ['a panel needs at least one enabled Page', 'All the Pages are off. Turn on one Page.'],
  ['a panel has 1 to', 'The panel has too many Pages. Delete a Page.'],
  ['a Page id is 1 to 16 letters', PAGE],
  ['two Pages have the id', PAGE],
  ["a cell's page is a Page id", 'A cell opens a Page that is not valid. Choose its Page again in the Cell tab.'],
  ['the Cell shape (settings.', 'The Cell shape is not valid. Choose the Cell shape again in the Panel tab.'],
  ["cell's show is a list of", 'A display cell has a part that it cannot show. Set its parts again in the Cell tab.'],
  ["a cell's color is hex", COLOR],
  ["a cell's tone", COLOR],
  ['Page Name or Info cell has a color', COLOR],
  ["a cell's labelPos is", 'A cell has a label that Sode cannot place. Choose its Label again in the Cell tab.'],
  ["a cell's showId is", 'Sode cannot read the Show ID setting of a cell. Set Show ID again in the Cell tab.'],
  ['fixed destinations are at most', 'The Fixed destination list has too many items, or an item of another router. Change the list in the Panel tab.'],
  ['settings.levels is a list of levels', 'The default levels are not valid. Choose the levels again in the Panel tab.'],
  ['the take flow (settings.mode)', 'The Mode is not valid. Choose the Mode again in the Panel tab.'],
  ['is not a router number', LISTS],
  ['is there two times', 'An item is in the Sources or Destinations list two times. Remove one of them.'],
  ['members is "all" or a list', LISTS],
  ['hide is only for members', LISTS],
  ['no such router: reload the page', 'An item is on a router that Sode does not have now. Choose the item again.'],
  ['too many named users', 'The panel is shared with too many users. Share it with fewer users, or with all users.'],
  ['tieLines.mode must be', 'The tie line setting is not valid. Choose Off or Reserved again in the Panel tab.'],
];

export const CODES = {
  // The editor finds a cell with no router before it sends (unroutedCells), so this is most often about another part.
  router_needed: 'A part of this panel has no router: a cell, a fixed destination, the default levels or the Rights. Choose it again.',
  too_large: 'The panel is too large. Remove some cells or Pages.',
  not_owner: 'You can use this panel, but you cannot change it. Only its owner or a Trusted user can.',
  not_found: 'This panel is deleted, or it is not shared with you now. Ask its owner.',
  user_required: 'Only a user can make a panel. Sign in as a user, then save again.',
  pin_required: 'Your user has no PIN, so this panel cannot have an API client. Set a PIN, or use the User Authentication mode.',
  scope: 'You cannot give this panel an API client. Use the User Authentication mode, or ask an Administrator.',
  administrator_only: 'The Rights of this panel are wider than your own Rights. Make them narrower, or ask an Administrator.',
  trusted_required: 'Only a Trusted user or an Administrator can do this. Ask one of them.',
  public_panels_off: 'Public panels are off. Use a different Authentication mode, or ask an Administrator.',
  rate_limited: 'Sode got too many requests. Wait one minute, then save again.',
  internal: 'Sode could not write the panel to its disk. Ask an Administrator to look at the disk of the server.',
};

// Keep in step with unsharedPanel in internal/app/panelties.go.
const UNSHARED = '(not shared with you)';
// The server names the tie lines and the panel, and they stay in the words.
export const TIES = [
  [/^tieLines\.reserved: (.+ and .+ join the same two routers in the same direction); /, (m) => `${m[1]}. Choose one tie line for each link in the Panel tab.`],
  [
    /^(.+) is Reserved by panel (.+); one tie line/,
    (m) => `${m[2] === UNSHARED ? 'Another panel' : `Panel ${m[2]}`} already Reserves ${m[1]}. Choose a different tie line in the Panel tab.`,
  ],
];

const sentence = (text) => {
  const s = text.trim();
  return s && s[0].toUpperCase() + s.slice(1) + (/[.?!]$/.test(s) ? '' : '.');
};
const bare = (text) => text.replace(/\s*Not saved\.$/, '');

// Why the save failed, for a person. e is an error of jsonCall: status, code and the message of the server. An error with
// no words here shows the message.
export function saveRefusal(e) {
  const message = e.message || '';
  if (e.status === 0) return 'Sode did not answer. Look at the connection, then save again.';
  if (e.status === 401) return 'You are signed out. Sign in, then save again.';
  if (CODES[e.code]) return CODES[e.code];
  for (const [re, words] of TIES) {
    const m = message.match(re);
    if (m) return words(m);
  }
  const known = REFUSALS.find(([part]) => message.includes(part));
  if (known) return known[1];
  if (e.status >= 500 && !e.code) return 'The server had a fault. Save again in a minute.';
  return sentence(bare(message)) || 'Sode refused the panel.';
}

export const notSaved = (why) => ['Not saved.', bare(why), 'Your changes are still here.'].filter(Boolean).join(' ');

// A long refusal, with a name in it. A note keeps the room of these words from the start (editorstatus.js noteRoom).
const LONG_NAME = { cell: { r: 24, c: 24, caption: 'A name of usual length' }, page: 16 };
export const LONG_REFUSAL = notSaved(unroutedText([LONG_NAME, LONG_NAME], (c) => c.caption));

// Whether users can stage a route on this Buttons panel and have no Take cell to send it. In Instant mode a press sends
// the route. A Source press needs a destination: a Destination cell on any enabled Page, or a fixed destination. A
// preset and Undo each hold their own.
export function needsTake(panel) {
  if (isGridPanel(panel) || panel.settings?.mode === 'instant') return false;
  const pages = pagesOf(panel).filter((p) => p.enabled !== false);
  const kinds = new Set(pages.flatMap((p) => cellsIn({ ...panel, cells: p.cells }).map((c) => c.kind)));
  if (kinds.has('take')) return false;
  return kinds.has('preset') || kinds.has('undo') || (kinds.has('source') && (kinds.has('destination') || fixedDestsOf(panel).length > 0));
}
