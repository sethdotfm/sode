import test from 'node:test';
import assert from 'node:assert/strict';
import { LINK_WORDS } from '../routerlinkrules.js';
import {
  editorTarget,
  editorAccess,
  groupPanels,
  newPanel,
  saveBody,
  isDirty,
  placeMenu,
  placeAbove,
  kindLabel,
  kindChoices,
  menuChord,
  chordText,
  saveChord,
  signInNote,
  openFailNote,
  typeLabel,
} from '../editorrules.js';
import { createGrid, merge, select } from '../gridmodel.js';
import { pageView } from '../panelpages.js';
import { edgesIn } from '../gridedgerefs.js';
import { addItems, removeItems, stopFollowing } from '../editorgridrules.js';
import { makePlaces, SPAN } from '../routerids.js';

test('the editor opens the panel in ?panel=, and anything else starts a new one', () => {
  assert.deepEqual(editorTarget('?panel=p-1a2b'), { id: 'p-1a2b' });
  assert.deepEqual(editorTarget('?panel=p-1a2b&x=1'), { id: 'p-1a2b' });
  assert.deepEqual(editorTarget('?new'), { id: '' });
  assert.deepEqual(editorTarget(''), { id: '' });
  assert.deepEqual(editorTarget('?panel=../x'), { id: '' });
});

test('the picker lists panels the user may change as My panels and use-only ones as Shared with me, by name', () => {
  const g = groupPanels([
    { id: 'a', name: 'Zed', canEdit: true },
    { id: 'b', name: 'Beta', canEdit: false },
    { id: 'c', name: 'alpha', canEdit: true },
  ]);
  assert.deepEqual(
    g.mine.map((p) => p.id),
    ['c', 'a'],
  );
  assert.deepEqual(
    g.shared.map((p) => p.id),
    ['b'],
  );
  assert.deepEqual(groupPanels(undefined), { mine: [], shared: [] });
});

test('a new panel is 4x8, acts as the signed-in user, is shared with nobody and has no cells', () => {
  const p = newPanel();
  assert.deepEqual([p.rows, p.cols, p.pages[0].cells, p.acts, p.share.mode], [4, 8, [], 'session', 'me']);
  assert.ok(p.name);
});

test('the save body keeps every field the editor does not own and swaps in the name and the grid', () => {
  const loaded = {
    id: 'p-1',
    owner: 'sam',
    canEdit: true,
    clientRights: { x: 1 },
    acts: 'api',
    share: { mode: 'all' },
    settings: { mode: 'instant' },
    future: { k: 1 },
    rows: 4,
    cols: 8,
    cells: [],
  };
  const g = merge(select(select(createGrid({ rows: 2, cols: 2 }), 1, 1), 2, 2, true));
  const b = saveBody(loaded, ' Studio ', g);
  assert.equal(b.name, 'Studio');
  assert.deepEqual([b.rows, b.cols, b.pages[0].cells.length], [2, 2, 1]);
  assert.deepEqual([b.acts, b.share.mode, b.settings.mode, b.future.k], ['api', 'all', 'instant', 1]);
  assert.ok(!('canEdit' in b) && !('clientRights' in b));
  assert.equal(loaded.rows, 4);
});

test('dirty means the name or the grid differs from what was loaded', () => {
  const loaded = { name: 'A', rows: 2, cols: 2, cells: [{ r: 1, c: 1, rs: 1, cs: 1, kind: 'take' }] };
  const g = createGrid(loaded);
  assert.equal(isDirty(loaded, 'A', g), false);
  const reordered = { ...loaded, cells: [{ kind: 'take', rs: 1, cs: 1, c: 1, r: 1 }] };
  assert.equal(isDirty(reordered, 'A', g), false);
  assert.equal(isDirty(loaded, 'B', g), true);
  assert.equal(isDirty(loaded, 'A', merge(select(select(g, 1, 1), 2, 2, true))), true);
  assert.equal(isDirty(null, 'New panel', createGrid()), false);
});

test('a new panel of each type does not ask for an instance name, and the save says so', () => {
  for (const type of [undefined, 'grid']) assert.deepEqual(newPanel(type).settings, { askInstanceName: false });
  assert.equal(saveBody(newPanel(), 'New', createGrid()).settings.askInstanceName, false);
  assert.equal(isDirty(null, 'New panel', createGrid(), { settings: { askInstanceName: false } }), false);
  assert.equal(isDirty(null, 'New panel', createGrid(), { settings: { askInstanceName: true } }), true);
});

test('a new Grid panel has no sources, no destinations and no Pages', () => {
  const p = newPanel('grid');
  assert.deepEqual([p.type, p.sources, p.destinations, p.pages, p.acts], ['grid', { members: [] }, { members: [] }, [], 'session']);
  assert.equal(newPanel().type, undefined);
});

test('a Grid panel saves its type and edges with no size and no Pages, whatever the Buttons grid holds', () => {
  const g = merge(select(select(createGrid({ rows: 2, cols: 2 }), 1, 1), 2, 2, true));
  const sources = { members: [3, 1], items: { 1: { pinned: true } } };
  const fresh = saveBody(newPanel(), 'Wall', g, { type: 'grid', sources });
  // Sent as references with only n; the server fills router and name.
  const sent = { members: [{ n: 3 }, { n: 1 }], items: [{ n: 1, pinned: true }] };
  assert.deepEqual([fresh.type, fresh.sources, fresh.destinations, fresh.pages], ['grid', sent, { members: [] }, []]);
  assert.ok(!('rows' in fresh) && !('cols' in fresh));
  const loaded = { ...newPanel('grid'), id: 'p-1', name: 'Wall', canEdit: true, rows: 0, cols: 0, future: 1 };
  const b = saveBody(loaded, 'Wall', g, { destinations: { members: [2] } });
  assert.deepEqual([b.type, b.sources, b.destinations, b.pages, b.future], ['grid', { members: [] }, { members: [{ n: 2 }] }, [], 1]);
});

test('a Grid panel member on another router survives an edit and a save', () => {
  const [A, B] = ['a1a1a1a1a1a1a1a1', 'b2b2b2b2b2b2b2b2'];
  const stored = {
    ...newPanel('grid'),
    id: 'p-1',
    name: 'Wall',
    canEdit: true,
    destinations: {
      members: [
        { router: A, n: 0, name: 'MON A' },
        { router: B, n: 4, name: 'B MON' },
        { router: A, n: 2, name: 'MON C' },
      ],
    },
  };
  const places = makePlaces([{ uid: A }, { uid: B }]);
  const loaded = edgesIn(stored, places);
  assert.deepEqual(loaded.destinations.members, [0, SPAN + 4, 2]);
  // The router lists hold the items of both routers on item numbers.
  const router = [0, 1, 2, 3, SPAN + 1].map((n) => ({ n, name: `MON ${n}` }));
  // Remove MON C, add 1 and router B's 1 from the router list.
  const destinations = addItems(removeItems(loaded.destinations, new Set([2])), router, new Set([1, SPAN + 1]));
  const b = saveBody(loaded, 'Wall', createGrid(), { destinations }, undefined, places);
  assert.deepEqual(b.destinations, {
    members: [
      { router: A, n: 0 },
      { router: B, n: 4 },
      { router: A, n: 1 },
      { router: B, n: 1 },
    ],
  });
  // Follow the router covers every router, router by router.
  assert.deepEqual(stopFollowing({ members: 'all' }, router).members, [0, 1, 2, 3, SPAN + 1]);
});

test('a Grid panel is dirty on a type or edge change, and not on an empty items or hide left by an undone edit', () => {
  const loaded = { ...newPanel('grid'), id: 'p-1', name: 'Wall', rows: 0, cols: 0, sources: { members: 'all' }, destinations: { members: 'all' } };
  const g = createGrid(pageView(loaded));
  assert.equal(isDirty(loaded, 'Wall', g, {}), false);
  assert.equal(isDirty(loaded, 'Wall', g, { sources: { members: 'all', items: {}, hide: [] } }), false);
  assert.equal(isDirty(loaded, 'Wall', g, { sources: { members: 'all', items: { 2: { pinned: true } } } }), true);
  assert.equal(isDirty(null, 'New panel', createGrid(), { type: 'grid' }), true);
  assert.equal(isDirty(null, 'New panel', createGrid(), { type: 'buttons' }), false);
  // A read carries the client's Rights; only an edit of them is a change.
  assert.equal(isDirty({ ...loaded, clientRights: { levels: [1] } }, 'Wall', g, {}), false);
  // A Grid panel made from a new panel: the editor's Buttons grid is still the new panel's 4 by 8.
  assert.equal(isDirty(loaded, 'Wall', createGrid(), {}), false);
});

test('the menu goes right of the selection, else left, else below, and stays inside its area', () => {
  const vp = { left: 0, top: 0, right: 1000, bottom: 600 };
  const menu = { w: 200, h: 120 };
  assert.deepEqual(placeMenu({ left: 100, top: 50, right: 200, bottom: 100 }, menu, vp, 8), { side: 'right', left: 208, top: 50 });
  assert.deepEqual(placeMenu({ left: 700, top: 50, right: 900, bottom: 100 }, menu, vp, 8), { side: 'left', left: 492, top: 50 });
  assert.deepEqual(placeMenu({ left: 10, top: 50, right: 990, bottom: 100 }, menu, vp, 8), { side: 'below', left: 10, top: 108 });
  assert.equal(placeMenu({ left: 100, top: 550, right: 200, bottom: 590 }, menu, vp, 8).top, 480);
  // The area ends where the sidebar starts: a selection in the last column flips the menu to its left.
  const area = { left: 0, top: 0, right: 700, bottom: 600 };
  assert.deepEqual(placeMenu({ left: 500, top: 50, right: 690, bottom: 100 }, menu, area, 8), { side: 'left', left: 292, top: 50 });
  assert.equal(placeMenu({ left: 20, top: 50, right: 680, bottom: 100 }, menu, area, 8).side, 'below');
});

// The sidebar edits the selected cell, so the menu must not cover it.
test('the menu area is the viewport, cut at the sidebar when the sidebar is beside the grid', async () => {
  const { menuArea } = await import('../editorrules.js');
  const vp = { w: 1600, h: 900 };
  const grid = { left: 40, top: 100, right: 1100, bottom: 640 };
  assert.deepEqual(menuArea(vp, { left: 1140, top: 100, right: 1560, bottom: 800 }, grid), { left: 0, top: 0, right: 1140, bottom: 900 });
  assert.deepEqual(menuArea(vp, { left: 40, top: 700, right: 1560, bottom: 1400 }, grid), { left: 0, top: 0, right: 1600, bottom: 900 });
  assert.deepEqual(menuArea(vp, null, grid), { left: 0, top: 0, right: 1600, bottom: 900 });
});

// When neither side fits, the side with more room wins.
test('a flyout opens on the menu side when it fits there, else on the other side', async () => {
  const { subSide } = await import('../editorrules.js');
  const area = { left: 0, top: 0, right: 1000, bottom: 600 };
  assert.equal(subSide({ side: 'right', left: 300 }, 200, 300, area, 8), 'right');
  assert.equal(subSide({ side: 'right', left: 600 }, 200, 300, area, 8), 'left');
  assert.equal(subSide({ side: 'left', left: 310 }, 200, 300, area, 8), 'left');
  assert.equal(subSide({ side: 'left', left: 100 }, 200, 300, area, 8), 'right');
  assert.equal(subSide({ side: 'below', left: 100 }, 200, 300, area, 8), 'right');
  // Neither side fits a 600 flyout from a menu at 300..500: the right has 492, the left 292.
  assert.equal(subSide({ side: 'left', left: 300 }, 200, 600, area, 8), 'right');
  assert.equal(subSide({ side: 'right', left: 600 }, 200, 700, area, 8), 'left');
});

test('a flyout that runs off the viewport is shifted back inside, and one that fits stays put', async () => {
  const { flyoutShift } = await import('../editorrules.js');
  const vp = { w: 1000, h: 600 };
  assert.deepEqual(flyoutShift({ left: 300, top: 100, right: 600, bottom: 400 }, vp, 8), { x: 0, y: 0 });
  assert.deepEqual(flyoutShift({ left: 300, top: 400, right: 600, bottom: 700 }, vp, 8), { x: 0, y: -108 });
  assert.deepEqual(flyoutShift({ left: 900, top: 100, right: 1200, bottom: 400 }, vp, 8), { x: -208, y: 0 });
  assert.deepEqual(flyoutShift({ left: -50, top: -20, right: 250, bottom: 280 }, vp, 8), { x: 58, y: 28 });
  // Taller than the viewport: the top edge wins, so the box and the first results stay reachable.
  assert.deepEqual(flyoutShift({ left: 100, top: 100, right: 400, bottom: 900 }, vp, 8), { x: 0, y: -92 });
});

test('Type offers every kind the panel page knows, then Empty', () => {
  const c = kindChoices();
  assert.deepEqual(c.map((x) => x.kind).slice(-1), ['']);
  assert.ok(c.some((x) => x.kind === 'take'));
  assert.equal(kindLabel('destination'), 'Destination');
  assert.equal(kindLabel(''), 'Empty');
  assert.ok(c.every((x) => !x.disabled));
});

test('while Fixed destination is on, Type offers Destination greyed with the reason beside it', () => {
  const d = kindChoices({ fixed: true }).find((x) => x.kind === 'destination');
  assert.equal(d.disabled, true);
  assert.equal(d.label, 'Destination');
  assert.equal(d.hint, 'Fixed destination is on');
  assert.ok(
    kindChoices({ fixed: true })
      .filter((x) => x.kind !== 'destination')
      .every((x) => !x.disabled),
  );
});

test('a change to the fixed destinations is an unsaved change and is saved, in its own order', () => {
  const loaded = { ...newPanel(), id: 'p-0123abcd', settings: { fixedDests: [4, 2] } };
  const g = createGrid(loaded);
  assert.equal(isDirty(loaded, loaded.name, g, { settings: { fixedDests: [4, 2] } }), false);
  assert.equal(isDirty(loaded, loaded.name, g, { settings: { fixedDests: [2, 4] } }), true);
  assert.equal(isDirty(loaded, loaded.name, g, { settings: {} }), true);
  assert.deepEqual(saveBody(loaded, loaded.name, g, { settings: { fixedDests: [9] } }).settings, { fixedDests: [9] });
});

test('panel fields: edited settings are saved and make the panel dirty, in any key order', () => {
  const loaded = { id: 'p-1', name: 'A', acts: 'session', share: { mode: 'me' }, rows: 1, cols: 1, cells: [], settings: { guard: 'hold', fontSize: 120 } };
  const g = createGrid(loaded);
  assert.equal(isDirty(loaded, 'A', g, { settings: { fontSize: 120, guard: 'hold' } }), false);
  assert.equal(isDirty(loaded, 'A', g, { settings: { guard: 'hold' } }), true);
  assert.equal(isDirty(loaded, 'A', g, { acts: 'api' }), true);
  assert.equal(isDirty(loaded, 'A', g, { clientRights: { levels: [1] } }), true);
  assert.equal(isDirty(loaded, 'A', g, {}), false);
  const body = saveBody(loaded, 'A', g, { settings: { titleBar: false }, acts: 'api' });
  assert.deepEqual(body.settings, { titleBar: false });
  assert.equal(body.acts, 'api');
  assert.equal('clientRights' in body, false);
  assert.deepEqual(saveBody(loaded, 'A', g, { clientRights: { levels: [1] } }).clientRights, { levels: [1] });
  assert.deepEqual(saveBody(loaded, 'A', g).settings, loaded.settings);
});

test('a short name is an unsaved field: it dirties the editor, saves, and clearing it counts', () => {
  const loaded = { ...newPanel(), id: 'p-0123abcd', name: 'A', slug: 'lobby' };
  const g = createGrid(loaded);
  assert.equal(isDirty(loaded, 'A', g, { slug: 'lobby' }), false);
  assert.equal(isDirty(loaded, 'A', g, { slug: 'wall' }), true);
  assert.equal(isDirty(loaded, 'A', g, { slug: '' }), true);
  assert.equal(isDirty({ ...loaded, slug: undefined }, 'A', g, { slug: '' }), false);
  assert.equal(saveBody(loaded, 'A', g, { slug: '' }).slug, '');
  assert.equal(saveBody(loaded, 'A', g).slug, 'lobby');
});

// Merge's chord is Ctrl+M on every platform: macOS keeps Cmd+M to minimise the window.
const key = (k, mods = { ctrlKey: true }) => ({ key: k, ...mods });
const variant = (merge) => [
  { name: 'Merge', label: merge.label, chord: 'm', disabled: merge.disabled, run: () => 'merge' },
  { name: 'Type', label: 'Type: Source', sub: [], run: () => 'type' },
  { name: 'Find', label: 'Find', panel: {}, run: () => 'find' },
];

test('Ctrl+M runs Merge, or Unmerge on a merged square, and nothing else has a chord', () => {
  assert.equal(menuChord(variant({ label: 'Merge' }), key('m'))?.run(), 'merge');
  assert.equal(menuChord(variant({ label: 'Merge' }), key('M', { ctrlKey: true }))?.run(), 'merge');
  assert.equal(menuChord(variant({ label: 'Merge' }), key('m', { metaKey: true })), null, 'Cmd+M is the window');
  assert.equal(menuChord(variant({ label: 'Merge' }), key('m', { ctrlKey: true, metaKey: true })), null);
  assert.equal(menuChord(variant({ label: 'Unmerge' }), key('m'))?.label, 'Unmerge');
  for (const k of ['t', 'f']) assert.equal(menuChord(variant({ label: 'Merge' }), key(k)), null);
  assert.equal(menuChord(variant({ label: 'Merge' }), key('m', {})), null, 'bare M is typing');
});

test('a disabled Merge ignores its chord, and a read-only editor has no menu to run', () => {
  assert.equal(menuChord(variant({ label: 'Merge', disabled: true }), key('m')), null);
  assert.equal(menuChord([], key('m')), null);
});

test('the chord reads Ctrl+m, or the Control sign on a Mac, never the Cmd sign', () => {
  assert.equal(chordText('m', false), 'Ctrl+m');
  assert.equal(chordText('m', true), '\u2303m');
});

test('Ctrl+S saves, and Cmd+S on a Mac, in a field too; with Shift or Alt it is something else', () => {
  assert.equal(saveChord({ key: 's', ctrlKey: true }), true);
  assert.equal(saveChord({ key: 's', ctrlKey: true }, false), true);
  assert.equal(saveChord({ key: 's', metaKey: true }, true), true);
  assert.equal(saveChord({ key: 'S', metaKey: true }, true), true);
  assert.equal(saveChord({ key: 's', metaKey: true }, false), false, 'the Windows key');
  assert.equal(saveChord({ key: 's' }), false);
  assert.equal(saveChord({ key: 's', metaKey: true, shiftKey: true }, true), false);
  assert.equal(saveChord({ key: 's', ctrlKey: true, altKey: true }), false);
  assert.equal(saveChord({ key: 'd', ctrlKey: true }), false);
  assert.equal(saveChord({ key: 'ы', code: 'KeyS', ctrlKey: true }), true, 'a Cyrillic layout still saves');
});

test('the Type item names the kind of the selected squares', () => {
  assert.equal(typeLabel([{ kind: 'source' }]), 'Type: Source');
  assert.equal(typeLabel([{ kind: 'take' }, { kind: 'take' }]), 'Type: Take');
  assert.equal(typeLabel([{ kind: 'take' }, { kind: 'clear' }]), 'Type: Mixed');
  assert.equal(typeLabel([]), 'Type: Empty');
});

test('each sign-in state says what to do, with Sign in again where signing in is the fix', () => {
  assert.deepEqual(signInNote('sign-in'), { text: 'Sign in with your PIN to edit panels.', button: 'Sign in' });
  assert.deepEqual(signInNote('no-users'), { text: 'Panels need a user, and Sode has none. Add one in Settings, Users.', button: '' });
  assert.equal(signInNote('ended').button, 'Sign in again');
  assert.match(signInNote('ended').text, /ended/);
  const refused = signInNote('refused', 'your PIN changed');
  assert.equal(refused.button, 'Sign in again');
  assert.match(refused.text, /your PIN changed/);
  assert.equal(signInNote('offline').text, `${LINK_WORDS.server} Reconnecting…`, "the panel page's Offline words");
  assert.equal(signInNote('offline').button, '');
  assert.deepEqual(signInNote('ready'), { text: '', button: '' });
  assert.deepEqual(signInNote('wait'), { text: '', button: '' }, 'the page lock draws its own pad');
});

test('a panel that cannot be opened says why and what to do', () => {
  assert.match(openFailNote({ status: 404 }), /No panel here that you can use\./);
  assert.match(openFailNote({ status: 0, message: 'Failed to fetch' }), /Sode did not answer/);
  assert.match(openFailNote({ status: 401, message: 'key revoked' }), /sign in again/i);
  assert.equal(openFailNote({ status: 403, message: 'This address may not use the API.' }), 'This address may not use the API.');
  assert.match(openFailNote({ status: 500, message: '' }), /could not be opened \(500\)/);
});

test('the editor leaves on a sign-out, another user or another Role, not on a Lock', () => {
  let s = editorAccess(null, { user: '' });
  assert.deepEqual(s, { owner: null, leave: false });
  s = editorAccess(s.owner, { user: 'Ana', role: 'trusted' });
  assert.equal(s.leave, false);
  const ana = s.owner;
  assert.equal(editorAccess(ana, { user: 'Ana', role: 'trusted' }).leave, false);
  assert.equal(editorAccess(ana, { user: 'Ana', role: '', locked: true, held: true }).leave, false);
  // lock.js's own Lock (raiseLock) and the server's held lockState carry no user.
  assert.equal(editorAccess(ana, { user: '', role: '', locked: true, held: true }).leave, false);
  assert.equal(editorAccess(ana, { user: '' }).leave, true);
  assert.equal(editorAccess(ana, { user: 'Bo', role: 'trusted' }).leave, true);
  assert.equal(editorAccess(ana, { user: 'Ana', role: 'standard' }).leave, true);
});

test('placeAbove puts the Live Editor menu over a Source bar name, else under it, inside the area', () => {
  const area = { left: 0, top: 0, right: 1000, bottom: 800 };
  const menu = { w: 200, h: 150 };
  assert.deepEqual(placeAbove({ left: 100, top: 300, right: 160, bottom: 400 }, menu, area, 8), { side: 'above', left: 100, top: 142 });
  assert.deepEqual(placeAbove({ left: 900, top: 100, right: 960, bottom: 200 }, menu, area, 8), { side: 'below', left: 800, top: 208 });
});

test('Hide from public directory is an unsaved edit until it is saved, and off reads as not set', () => {
  const p = { id: 'p-1', name: 'Lobby', acts: 'public', rows: 1, cols: 1, pages: [{ id: 'x', enabled: true, cells: [] }], settings: {} };
  const g = createGrid({ rows: 1, cols: 1, cells: [] });
  assert.equal(isDirty(p, 'Lobby', g, {}), false);
  assert.equal(isDirty(p, 'Lobby', g, { hideFromDirectory: false }), false);
  assert.equal(isDirty(p, 'Lobby', g, { hideFromDirectory: true }), true);
  assert.equal(isDirty({ ...p, hideFromDirectory: true }, 'Lobby', g, { hideFromDirectory: false }), true);
  assert.equal(saveBody(p, 'Lobby', g, { hideFromDirectory: true }).hideFromDirectory, true);
  assert.equal(saveBody({ ...p, hideFromDirectory: true }, 'Lobby', g, { hideFromDirectory: false }).hideFromDirectory, false);
});
