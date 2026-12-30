// What the panel editor reads from its URL and from /api/v1/panels, and what it sends back. Pure.
import { KINDS } from './panelrules.js';
import { saved, createGrid, DEFAULT_ROWS, DEFAULT_COLS } from './gridmodel.js';
import { pagesOf, pageView, storedPages } from './panelpages.js';
import { chord, modChord, keyLabel } from './keys.js';
import { nameMismatch } from './panellook.js';
import { NEW_SHAPE } from './cellshape.js';
import { isGridPanel } from './gridpaneledges.js';
import { edgesOut } from './gridedgerefs.js';
import { tiesKey } from './paneltierules.js';
import { LINK_WORDS } from './routerlinkrules.js';

// The Cell tab's lines about Default artwork. d is the item's default or null, and own is whether the cell sets
// artwork of its own. routerName is the router's name for the cell's number now ('' when not known).
export function defaultNote(d, own, routerName) {
  if (!d) return { text: '', warn: '' };
  const what = d.kind === 'preset' ? 'preset' : d.kind;
  const text = own ? `This cell's own artwork shows instead of the Default artwork of its ${what}.` : `This cell shows the Default artwork of its ${what}.`;
  const warn = nameMismatch(d, routerName) ? `Default set for ${d.name}. The router now names this ${what} ${routerName}.` : '';
  return { text, warn };
}

// Whether a cell's item can carry Default artwork. Me presets cannot: the set is shared, so the server refuses them.
export const takesDefault = (c) =>
  !!c && (c.kind === 'preset' ? c.scope === 'everyone' && (!!c.id || !!c.name) : (c.kind === 'source' || c.kind === 'destination') && Number.isInteger(c.n));

// The body of PUT (set) or DELETE (clear) /default-artwork for a cell's item. Set sends the cell's own artwork and
// Hide text, and the panel an uploaded image is on, which the server copies. The server finds a preset by id first.
export function defaultBody(cell, panelId, set) {
  const item =
    cell.kind === 'preset' ? { kind: cell.kind, scope: cell.scope, ...(cell.id ? { id: cell.id } : {}), name: cell.name } : { kind: cell.kind, n: cell.n };
  if (!set) return item;
  return { ...item, art: cell.art || '', artB: cell.artB || '', hideText: cell.hideText === true, panel: panelId };
}

// /panels/editor?panel=<id> edits one panel; anything else starts a new one.
export function editorTarget(search) {
  const id = new URLSearchParams(search).get('panel') || '';
  return { id: /^[A-Za-z0-9_-]+$/.test(id) ? id : '' };
}

const byName = (a, b) => a.name.localeCompare(b.name, undefined, { sensitivity: 'base' });

// canEdit is the server's word for what the user is allowed to change (an owner, or a Trusted user for any panel).
export function groupPanels(list) {
  const all = [...(list || [])].sort(byName);
  return { mine: all.filter((p) => p.canEdit), shared: all.filter((p) => !p.canEdit) };
}

// The server gives the Page its id on the first save. A Grid panel has no size and no Pages, and starts with no
// sources and no destinations, as a Buttons panel starts with no buttons.
export const newPanel = (type) =>
  isGridPanel({ type })
    ? {
        name: 'New panel',
        type,
        acts: 'session',
        share: { mode: 'me' },
        pages: [],
        settings: {},
        sources: { members: [] },
        destinations: { members: [] },
      }
    : {
        name: 'New panel',
        acts: 'session',
        share: { mode: 'me' },
        rows: DEFAULT_ROWS,
        cols: DEFAULT_COLS,
        pages: [{ id: '', enabled: true, cells: [] }],
        settings: { cellShape: NEW_SHAPE },
      };

// The editor's own fields of a panel, beside the grid. type is sent only for a new panel; the server keeps a stored one.
const OWN_FIELDS = ['settings', 'acts', 'slug', 'clientRights', 'type', 'sources', 'destinations', 'tieLines', 'hideFromDirectory'];

// One form for an edge, so an edit that left an empty items or hide reads as no change.
export const edgeKey = (e) => {
  const x = e || { members: 'all' };
  const items = Object.entries(x.items || {})
    .filter(([, it]) => it && Object.keys(it).length)
    .map(([n, it]) => [Number(n), sorted(it)])
    .sort((a, b) => a[0] - b[0]);
  return [x.members, x.hide?.length ? x.hide : [], items];
};

// PUT replaces the panel, so what the editor does not own goes back as it came (settings, sharing, unknown fields).
// fields is the sidebar's edits: {settings, acts, clientRights}, each present only after an edit. clientRights is
// left out otherwise so the server keeps the stored Rights (it is possible that an Administrator widened them). grid is Page 1 as
// stored, whichever Page has focus. pages is the Page list with every Page's edits, and the server refuses a body
// with both pages and cells. own is the first router's UID, which a Grid edge's number with no router of its own is on
// (gridedgerefs.js edgeOut).
export function saveBody(loaded, name, grid, fields = {}, pages = pagesOf(loaded || newPanel()), own = '') {
  const rest = { ...loaded };
  delete rest.canEdit;
  delete rest.clientRights;
  delete rest.cells;
  const edits = {};
  for (const k of OWN_FIELDS) if (fields[k] !== undefined) edits[k] = fields[k];
  if (isGridPanel({ type: edits.type ?? rest.type })) {
    delete rest.rows;
    delete rest.cols;
    const base = newPanel('grid');
    const settings = { ...(edits.settings ?? rest.settings) };
    // A panel starts as a Buttons panel, before its type is chosen.
    if (!rest.id) delete settings.cellShape;
    return edgesOut(
      {
        ...rest,
        name: name.trim(),
        pages: [],
        sources: rest.sources ?? base.sources,
        destinations: rest.destinations ?? base.destinations,
        ...edits,
        settings,
      },
      own,
    );
  }
  const { rows, cols, cells } = saved(grid);
  return { ...rest, name: name.trim(), rows, cols, pages: storedPages(pages, cells, rows, cols), ...edits };
}

// Compared through the grid, so a cell the model clips on load does not read as an edit. Keys are sorted because the
// server stores cells with their keys in another order.
export const sorted = (c) => Object.fromEntries(Object.entries(c).sort(([a], [b]) => (a < b ? -1 : 1)));
// Page 1's cells come from the grid; the other Pages and every Page's id, name and enabled from pages. Each Page goes
// through the grid model, so one the editor showed before (reading order, its own key order) is no change.
// A Grid panel saves no cells, so its edges stand in for the grid and Pages.
const layoutShape = (g, f, pages) =>
  isGridPanel(f)
    ? ['grid', edgeKey(f.sources), edgeKey(f.destinations)]
    : [
        g.rows,
        g.cols,
        saved(g).cells.map(sorted),
        storedPages(pages, [], g.rows, g.cols).map((p) => [
          p.id,
          p.name || '',
          p.enabled !== false,
          saved(createGrid({ rows: g.rows, cols: g.cols, cells: p.cells })).cells.map(sorted),
        ]),
      ];
const shape = (name, g, f, pages) =>
  JSON.stringify([
    name.trim(),
    layoutShape(g, f, pages),
    sorted(f.settings || {}),
    f.acts || 'session',
    f.slug || '',
    f.clientRights ?? null,
    tiesKey(f.tieLines),
    !!f.hideFromDirectory,
  ]);

// A field not edited counts as what was loaded. clientRights has no loaded side here: any edit is a change.
export function isDirty(loaded, name, grid, fields = {}, pages = pagesOf(loaded || newPanel())) {
  const base = loaded || newPanel();
  const was = shape(base.name, createGrid(pageView(base)), { ...base, clientRights: undefined }, pagesOf(base));
  const now = shape(name, grid, { ...base, ...Object.fromEntries(OWN_FIELDS.map((k) => [k, fields[k] ?? base[k]])), clientRights: fields.clientRights }, pages);
  return was !== now;
}

// Where the smart menu goes. rect is the selection and area the box it must stay inside ({left, top, right,
// bottom}, see menuArea), both in pixels. Right of the selection, else left, else below.
export function placeMenu(rect, menu, area, gap) {
  const top = (t) => Math.max(area.top, Math.min(t, area.bottom - menu.h));
  if (rect.right + gap + menu.w <= area.right) return { side: 'right', left: rect.right + gap, top: top(rect.top) };
  if (rect.left - gap - menu.w >= area.left) return { side: 'left', left: rect.left - gap - menu.w, top: top(rect.top) };
  return { side: 'below', left: Math.max(area.left, Math.min(rect.left, area.right - menu.w)), top: rect.bottom + gap };
}

// The Live Editor's Smart menu on a Source bar name: above the name, over the band, so it keeps off the crosspoints. Else
// below it when there is no room above. Lined up with the name's left edge, inside the area.
export function placeAbove(rect, menu, area, gap) {
  const left = Math.max(area.left, Math.min(rect.left, area.right - menu.w));
  if (rect.top - gap - menu.h >= area.top) return { side: 'above', left, top: rect.top - gap - menu.h };
  return { side: 'below', left, top: rect.bottom + gap };
}

// The box the menu and its flyouts stay inside: the viewport, cut at the sidebar when the sidebar sits beside the
// grid. The sidebar edits the selected cell, so the menu must not cover it. Under the grid, in the narrow layout, it does
// not bound them. side and grid are screen rects, or side is null.
export function menuArea(vp, side, grid) {
  const area = { left: 0, top: 0, right: vp.w, bottom: vp.h };
  if (side && grid && side.left >= grid.right) area.right = Math.min(area.right, side.left);
  return area;
}

// Which side of the menu a flyout (Type, Find) opens on. It is the menu's own side, away from the selection, when it
// fits there (below counts as right). Else it is the other side when that fits, else whichever has more room. at is placeMenu's
// answer and menuW the menu's width.
export function subSide(at, menuW, subW, area, gap) {
  const roomRight = area.right - gap - (at.left + menuW);
  const roomLeft = at.left - gap - area.left;
  const first = at.side === 'left' ? 'left' : 'right';
  const room = { right: roomRight, left: roomLeft };
  if (room[first] >= subW) return first;
  const other = first === 'left' ? 'right' : 'left';
  if (room[other] >= subW) return other;
  return roomRight >= roomLeft ? 'right' : 'left';
}

// Pixels a flyout or menu keeps from the viewport edge.
export const EDGE_GAP = 8;

// How far a flyout (Find) must move to sit inside the viewport, in pixels; {x: 0, y: 0} when it already does. The
// top and left edges win over the bottom and right, so the box at the top stays reachable when it is too tall.
export function flyoutShift(rect, vp, gap) {
  let x = 0;
  let y = 0;
  if (rect.right > vp.w - gap) x = vp.w - gap - rect.right;
  if (rect.bottom > vp.h - gap) y = vp.h - gap - rect.bottom;
  if (rect.left + x < gap) x = gap - rect.left;
  if (rect.top + y < gap) y = gap - rect.top;
  return { x, y };
}

// The item a Ctrl chord runs (item.chord is the letter): never a disabled one. Ctrl on a Mac too, since macOS takes
// Cmd+M to minimise the window before the page sees it.
export const menuChord = (items, e) => items.find((it) => it.chord && chord(e) === `ctrl+${it.chord}` && !it.disabled) ?? null;

// U+2303 is the Mac's Control sign.
export const chordText = (letter, mac) => keyLabel(`ctrl+${letter}`, mac);

// Ctrl+S, or Cmd+S on a Mac, saves the panel instead of the browser saving the page. By e.code, so any keyboard layout.
export const saveChord = (e, isMac) => modChord(e, isMac) === 'mod+s';

// The note and button above the editor for a sign-in step (sessionStep, plus 'ended', 'refused' and 'offline').
// err is Sode's reason when it refused the page's key. Steps with nothing to say ('ready', 'wait' behind the page
// lock's own pad, 'request') give empty text.
export function signInNote(step, err = '') {
  switch (step) {
    case 'sign-in':
      return { text: 'Sign in with your PIN to edit panels.', button: 'Sign in' };
    case 'no-users':
      return { text: 'Panels need a user, and Sode has none. Add one in Settings, Users.', button: '' };
    case 'ended':
      return { text: 'Sign-in ended.', button: 'Sign in again' };
    case 'refused':
      return { text: `Sign-in refused${err ? `: ${err}` : ''}.`, button: 'Sign in again' };
    case 'offline':
      return { text: `${LINK_WORDS.server} Reconnecting…`, button: '' };
    default:
      return { text: '', button: '' };
  }
}

// Why a panel could not be opened, from jsonCall's error, and what to do about it.
export function openFailNote(e) {
  if (e.status === 0) return 'Sode did not answer. Choose the panel again.';
  if (e.status === 404) return 'No panel here that you can use.';
  if (e.status === 401) return 'Sign-in ended. Sign in again.';
  return e.message || `The panel could not be opened (${e.status}).`;
}

const WORDS = {
  source: 'Source',
  destination: 'Destination',
  take: 'Take',
  preset: 'Preset',
  clear: 'Clear',
  undo: 'Undo',
  current: 'Current Source',
  panelName: 'Panel Name',
  instanceName: 'Instance Name',
  pageName: 'Page Name',
  info: 'Info',
  goToPage: 'Go to Page',
  nextPage: 'Next Page',
  previousPage: 'Previous Page',
  backToMultiview: 'Back to Multiview',
  '': 'Empty',
};
export const kindLabel = (kind) => WORDS[kind] ?? kind.charAt(0).toUpperCase() + kind.slice(1);
// The Type item's label: the one kind the selected squares share, else Mixed.
export function typeLabel(cells) {
  const kinds = new Set(cells.map((c) => c.kind));
  return `Type: ${kinds.size > 1 ? 'Mixed' : kindLabel(cells[0]?.kind ?? '')}`;
}
// With fixed (the panel's Fixed destination is on) a Destination cell would not be drawn, so it cannot be chosen.
// Back to Multiview does nothing on other panels, so only one with multiview (multiviewOn) offers it.
export const kindChoices = ({ fixed = false, multiview = false } = {}) =>
  [...KINDS.filter((kind) => multiview || kind !== 'backToMultiview'), ''].map((kind) =>
    fixed && kind === 'destination' ? { kind, label: kindLabel(kind), disabled: true, hint: 'Fixed destination is on' } : { kind, label: kindLabel(kind) },
  );

// The editor belongs to the access it opened with (lock.js `access`). owner is null until a user signs in. A sign-out,
// another user or another Role leaves the editor. A Lock does not. lock.js sends a held Lock with no user (raiseLock).
// Only the holder's PIN ends it, so the page waits under the pad. A reload there played the Lock twice.
export function editorAccess(owner, a) {
  const now = { user: a.user || '', role: a.role || '' };
  if (!owner) return { owner: now.user ? now : null, leave: false };
  if (a.held) return { owner, leave: false };
  if (now.user !== owner.user) return { owner, leave: true };
  return { owner, leave: !a.locked && !a.held && !!now.role && now.role !== owner.role };
}

// The tip beside the grip while it is dragged: how many squares, and the first and last name placed.
export function gripTip(plan, nameOf) {
  if (!plan) return '';
  const n = plan.slots.length;
  if (!n) return 'Nothing to add here';
  const name = (s) => nameOf({ kind: s.kind, n: s.n });
  return `${n} square${n > 1 ? 's' : ''}, ${n > 1 ? `${name(plan.slots[0])} to ${name(plan.slots[n - 1])}` : name(plan.slots[0])}`;
}
