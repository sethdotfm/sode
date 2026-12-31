import test from 'node:test';
import assert from 'node:assert/strict';
import {
  groupPanels,
  actionsFor,
  deleteStep,
  thumbCells,
  actsText,
  actsShort,
  hasClient,
  actsSavedNote,
  PUBLIC_WARNING,
  shareLabel,
  launchHref,
  editHref,
  matches,
  panelScore,
  listKey,
  stepPanel,
  panelStatus,
  uptimeShows,
  shownInstances,
  hiddenShown,
  notifies,
  afterWatch,
  actsSwitch,
} from '../panelsrules.js';

test('a panel says on how many screens it is open, and lost only for a lost link', () => {
  const says = (instancesOnline, instancesKnown, instancesLost) => panelStatus({ instancesOnline, instancesKnown, instancesLost });
  assert.deepEqual(says(1, 1, 0), { text: 'Open on 1 screen', tone: 'ok' });
  assert.deepEqual(says(2, 5, 0), { text: 'Open on 2 screens', tone: 'ok' }, 'the three that a person closed are no fault');
  assert.deepEqual(says(0, 3, 0), { text: 'Not open', tone: '' });
  assert.deepEqual(says(2, 3, 1), { text: '1 of 3 screens lost', tone: 'warn' });
  assert.deepEqual(says(0, 4, 1), { text: '1 of 1 screen lost', tone: 'warn' });
  assert.deepEqual(panelStatus({ online: true }), { text: 'Not open', tone: '' });
});

test('the uptime bar of an instance shows after one hour of record', () => {
  const to = 1e12;
  assert.equal(uptimeShows({ from: to - 864e5, to, start: '', trans: [{ t: to - 60e3, s: 'up' }] }), false);
  assert.equal(uptimeShows({ from: to - 864e5, to, start: '', trans: [{ t: to - 3600e3, s: 'up' }] }), true);
  assert.equal(uptimeShows({ from: to - 864e5, to, start: 'up', trans: [] }), true);
  assert.equal(uptimeShows({ from: to - 864e5, to, start: '', trans: [] }), false);
});

test('Open now lists known and watched instances, less the hidden ones', () => {
  const p = {
    instances: [
      { device: 'Lobby', online: true, seen: 'x' },
      { device: 'Desk', online: false, seen: 'y' },
    ],
    watchingInstances: ['lobby', 'studio'],
    hiddenInstances: ['desk', 'gone'],
  };
  assert.deepEqual(
    shownInstances(p).map((i) => i.device),
    ['Lobby', 'studio'],
  );
  assert.deepEqual(hiddenShown(p), ['desk']);
  assert.deepEqual(
    shownInstances({ ...p, hiddenInstances: ['studio'] }).map((i) => i.device),
    ['Lobby', 'Desk'],
  );
  // A left-out instance stays in the list after a restart, so its box is there to tick.
  assert.deepEqual(
    shownInstances({ watching: true, leftOutInstances: ['hall'], instances: [] }).map((i) => i.device),
    ['hall'],
  );
  // A use-only reader gets no instances at all.
  assert.deepEqual(shownInstances({}), []);
  assert.deepEqual(hiddenShown({}), []);
});

test('Notify me on an instance is on with a watch of the panel or of the instance, less the left-out ones', () => {
  const p = { watching: true, watchingInstances: ['desk'], leftOutInstances: ['lobby'] };
  assert.equal(notifies(p, 'Lobby'), false);
  assert.equal(notifies(p, 'Hall'), true);
  assert.equal(notifies({ ...p, watching: false }, 'Hall'), false);
  assert.equal(notifies({ ...p, watching: false }, 'DESK'), true);
  assert.equal(notifies({}, 'Lobby'), false);
});

test('a press on Notify me changes the lists as the server does', () => {
  const p = { watching: true, watchingInstances: [], leftOutInstances: ['lobby'] };
  assert.deepEqual(afterWatch(p, 'Lobby', true), { watching: true, watchingInstances: [], leftOutInstances: [] });
  assert.deepEqual(afterWatch(p, 'Hall', false), { watching: true, watchingInstances: [], leftOutInstances: ['lobby', 'hall'] });
  assert.deepEqual(afterWatch({}, 'Hall', true), { watching: false, watchingInstances: ['hall'], leftOutInstances: [] });
  assert.deepEqual(afterWatch({ watchingInstances: ['hall'] }, 'Hall', false), { watching: false, watchingInstances: [], leftOutInstances: [] });
  assert.deepEqual(afterWatch({ ...p, watchingInstances: ['desk'] }, '', false), {
    watching: false,
    watchingInstances: ['desk'],
    leftOutInstances: [],
  });
});

// Both: a client for keyed links, Session mode without one. Keep in step with actsHasClient in internal/app/panelstore.go.
test('a panel holds a client when it acts as an API client, as both or as a Public panel', () => {
  assert.equal(hasClient({ acts: 'api' }), true);
  assert.equal(hasClient({ acts: 'both' }), true);
  assert.equal(hasClient({ acts: 'public' }), true);
  assert.equal(hasClient({ acts: 'session' }), false);
  assert.equal(hasClient({}), false);
  assert.equal(hasClient(null), false);
});

const P = (id, owner, extra = {}) => ({
  id,
  name: `Panel ${id}`,
  owner,
  acts: 'session',
  share: { mode: 'me' },
  rows: 4,
  cols: 8,
  cells: [],
  canEdit: false,
  ...extra,
});

test('a user sees My panels first, then Shared with me, and no empty group', () => {
  const list = [P('a', 'Bo'), P('b', 'Ana', { canEdit: true }), P('c', 'ana', { canEdit: true })];
  const g = groupPanels(list, 'Ana', false);
  assert.deepEqual(
    g.map((x) => [x.title, x.panels.map((p) => p.id)]),
    [
      ['My panels', ['b', 'c']],
      ['Shared with me', ['a']],
    ],
  );
  assert.deepEqual(
    groupPanels([P('a', 'Bo')], 'Ana', false).map((x) => x.title),
    ['Shared with me'],
  );
});

test('a Trusted user sees every panel grouped by owner, their own first', () => {
  const list = [P('a', 'Cy'), P('b', 'Bo'), P('c', 'Ana'), P('d', 'Bo')];
  const g = groupPanels(list, 'Ana', true);
  assert.deepEqual(
    g.map((x) => [x.title, x.panels.map((p) => p.id)]),
    [
      ['My panels', ['c']],
      ['Bo', ['b', 'd']],
      ['Cy', ['a']],
    ],
  );
});

test('the filter matches name or owner, ignoring case', () => {
  assert.equal(matches(P('a', 'Bo', { name: 'Studio A' }), 'studio'), true);
  assert.equal(matches(P('a', 'Bo', { name: 'Studio A' }), 'BO'), true);
  assert.equal(matches(P('a', 'Bo', { name: 'Studio A' }), 'zz'), false);
  assert.equal(groupPanels([P('a', 'Bo', { name: 'Studio A' })], 'Ana', false, 'zz').length, 0);
});

test('an editable panel offers Edit, Share and Delete, a use-only panel offers Save a copy and nothing destructive', () => {
  assert.deepEqual(actionsFor(P('a', 'Ana', { canEdit: true })), ['launch', 'edit', 'share', 'push', 'delete']);
  assert.deepEqual(actionsFor(P('a', 'Bo')), ['launch', 'copy']);
});

test('Delete needs a second press on the same panel, and another panel starts over', () => {
  assert.deepEqual(deleteStep('', 'a'), { armed: 'a', go: false });
  assert.deepEqual(deleteStep('a', 'a'), { armed: '', go: true });
  assert.deepEqual(deleteStep('a', 'b'), { armed: 'b', go: false });
});

test('the mini picture draws whole cells only, with their kind', () => {
  const p = P('a', 'Ana', {
    rows: 2,
    cols: 2,
    cells: [
      { r: 1, c: 1, kind: 'source', n: 3 },
      { r: 1, c: 2, kind: 'take', cs: 1, rs: 2 },
      { r: 2, c: 1, kind: 'destination' },
      { r: 5, c: 5, kind: 'take' },
    ],
  });
  assert.deepEqual(thumbCells(p), [
    { r: 1, c: 1, rs: 1, cs: 1, kind: 'source' },
    { r: 1, c: 2, rs: 2, cs: 1, kind: 'take' },
  ]);
});

test('labels say who a panel acts as and who may use it', () => {
  assert.equal(actsText(P('a', 'Ana')), 'The user. The panel asks for a PIN.');
  assert.equal(actsText(P('a', 'Ana', { acts: 'session' })), 'The user. The panel asks for a PIN.');
  assert.equal(actsText(P('a', 'Ana', { acts: 'api' })), 'An API client. The link holds a key.');
  assert.equal(actsText(P('a', 'Ana', { acts: 'both' })), 'An API client with a key. Without a key, the user.');
  assert.equal(actsText(P('a', 'Ana', { acts: 'public' })), 'Public. Anyone with the link.');
  assert.equal(actsShort(P('a', 'Ana')), 'User sign-in');
  assert.equal(actsShort(P('a', 'Ana', { acts: 'api' })), 'API key');
  assert.equal(actsShort(P('a', 'Ana', { acts: 'both' })), 'Key or sign-in');
  assert.equal(actsShort(P('a', 'Ana', { acts: 'public' })), 'Public');
  assert.equal(shareLabel({ mode: 'me' }), 'Only the owner');
  assert.equal(shareLabel({ mode: 'me' }, true), 'Only you');
  assert.equal(shareLabel({ mode: 'everyone' }, true), 'Everyone');
  assert.equal(shareLabel({ mode: 'everyone' }), 'Everyone');
  assert.equal(shareLabel({ mode: 'named', users: ['Bo', 'Cy'] }), 'Bo, Cy');
  assert.equal(shareLabel({ mode: 'named', users: [] }), 'Nobody');
});

test('Open panel opens the panel and Edit opens the editor on it, both relative to Sode root', () => {
  assert.equal(launchHref('p-1'), 'panels/p-1');
  assert.equal(editHref('p-1'), 'panels/editor?panel=p-1');
});

test('the filter is fuzzy over name, short name and owner, best match first inside each group', () => {
  const list = [P('a', 'Ana', { name: 'Studio B' }), P('b', 'Ana', { name: 'Bstudio' }), P('c', 'Ana', { name: 'Lobby', slug: 'wall' })];
  assert.equal(matches(list[0], 'stdo'), true);
  assert.equal(matches(list[2], 'wal'), true);
  assert.equal(matches(list[0], 'zq'), false);
  assert.ok(panelScore(list[0], 'stu') > panelScore(list[1], 'stu'));
  assert.deepEqual(
    groupPanels(list, 'Ana', false, 'stu')[0].panels.map((p) => p.id),
    ['a', 'b'],
  );
  assert.deepEqual(
    groupPanels(list, 'Ana', false, '')[0].panels.map((p) => p.id),
    ['a', 'b', 'c'],
  );
  assert.equal(groupPanels([P('a', 'Bo', { name: 'X' })], 'Ana', false, 'bo')[0].title, 'Shared with me');
});

test('Ctrl/Cmd+Enter launches, Ctrl/Cmd+E edits, and Ctrl/Cmd+J and K step', () => {
  const k = (key, extra = {}, mac = false) => listKey({ key, ...extra }, mac);
  assert.equal(k('Enter', { ctrlKey: true }), 'launch');
  assert.equal(k('e', { ctrlKey: true }), 'edit');
  assert.equal(k('j', { ctrlKey: true }), 'next');
  assert.equal(k('k', { ctrlKey: true }), 'prev');
  assert.equal(k('e', { metaKey: true }, true), 'edit');
  assert.equal(k('e', { metaKey: true }), '', 'Cmd counts on a Mac only');
  assert.equal(k('e'), '', 'a bare key belongs to the page');
  assert.equal(k('Enter'), '');
  assert.equal(k('e', { ctrlKey: true, shiftKey: true }), '');
  assert.equal(k('e', { ctrlKey: true, altKey: true }), '');
  assert.equal(k('e', { ctrlKey: true, defaultPrevented: true }), '');
});

test('stepping moves the highlight and stops at the ends', () => {
  assert.equal(stepPanel(['a', 'b', 'c'], 'a', 1), 'b');
  assert.equal(stepPanel(['a', 'b', 'c'], 'c', 1), 'c');
  assert.equal(stepPanel(['a', 'b', 'c'], 'a', -1), 'a');
  assert.equal(stepPanel(['a', 'b'], 'zz', 1), 'b');
  assert.equal(stepPanel([], 'a', 1), '');
});

test('choosing an Authentication mode says what was saved', () => {
  assert.match(actsSavedNote('session'), /API client and keys ended/);
  assert.equal(actsSavedNote('both'), 'Saved.');
  assert.match(actsSavedNote('api'), /Link with key/);
  assert.match(actsSavedNote('public'), /anyone with the link can use it/i);
  assert.equal(actsSavedNote('nonsense'), 'Saved.');
});

test('the Access tab warns that sharing does not limit a Public panel', () => {
  assert.match(PUBLIC_WARNING, /anyone with the link/i);
  assert.match(PUBLIC_WARNING, /sharing/i);
});

// Keep in step with apiPanelUpdate. A new client gets no key. A switch to User ends the client, and pruneKeys ends its keys and setup links.
test('each Authentication mode switch says what it does to keys, and only those that touch the client ask for a Confirm', () => {
  const s2a = actsSwitch('session', 'api');
  assert.equal(s2a.confirm, true);
  assert.equal(s2a.name, 'API');
  assert.match(s2a.text, /makes the panel its own API client/);
  assert.match(s2a.text, /no keys yet/);
  assert.match(s2a.text, /Link with key/);
  assert.match(s2a.text, /plain link stops/);

  const s2b = actsSwitch('session', 'both');
  assert.equal(s2b.confirm, true);
  assert.match(s2b.text, /makes the panel its own API client/);
  assert.match(s2b.text, /no keys yet/);
  assert.match(s2b.text, /plain link still opens as the user/);

  for (const from of ['api', 'both']) {
    const s = actsSwitch(from, 'session');
    assert.equal(s.confirm, true, from);
    assert.match(s.text, /ends the panel's API client, every instance key and every setup link/);
    assert.match(s.text, /cannot undo/);
  }

  for (const [from, to] of [
    ['api', 'both'],
    ['both', 'api'],
  ]) {
    const s = actsSwitch(from, to);
    assert.equal(s.confirm, false, `${from} to ${to}`);
    assert.match(s.text, /keeps the panel's API client and every instance key/);
  }
  assert.match(actsSwitch('api', 'both').text, /plain link opens it as the signed-in user/);
  assert.match(actsSwitch('both', 'api').text, /plain link stops opening/);

  // A panel with no acts reads as User.
  assert.equal(actsSwitch('api', 'api'), null);
  assert.equal(actsSwitch(undefined, 'session'), null);
  assert.equal(actsSwitch(undefined, 'api').confirm, true);

  for (const from of ['session', 'api', 'both']) assert.equal(actsSwitch(from, 'public').confirm, true, from);
  assert.match(actsSwitch('session', 'public').text, /makes the panel its own API client/);
  assert.match(actsSwitch('api', 'public').text, /keeps the panel's API client/);
  assert.match(actsSwitch('both', 'public').text, /anyone with the plain link/);
  assert.match(actsSwitch('public', 'api').text, /lose their Public key/);
  assert.equal(actsSwitch('public', 'session').confirm, true);
});

test('a Grid panel on the list says how many sources and destinations it holds, or all', async () => {
  const { gridSize, gridThumb, GRID_MEDIUM_FROM, GRID_LARGE_FROM, GRID_SQUARES } = await import('../panelsrules.js');
  assert.equal(gridSize({ type: 'grid', sources: { members: [1, 2, 3] }, destinations: { members: [4] } }), 'Grid, 3 sources by 1 destination');
  assert.equal(gridSize({ type: 'grid', sources: { members: 'all', hide: [2] } }), 'Grid, all sources by all destinations');
  // A Source bar at the top, a Destination bar at the side and a diagonal of routes, in three sizes.
  const edge = (n) => ({ members: Array.from({ length: n }, (_, i) => i + 1) });
  const t = (s, d) => gridThumb({ sources: edge(s), destinations: edge(d) });
  assert.equal(t(3, 2).size, 'small');
  assert.equal(t(GRID_MEDIUM_FROM - 1, 1).size, 'small');
  assert.equal(t(1, GRID_MEDIUM_FROM).size, 'medium');
  assert.equal(t(GRID_LARGE_FROM - 1, 2).size, 'medium');
  assert.equal(t(2, GRID_LARGE_FROM).size, 'large');
  assert.deepEqual(
    t(40, 12).tiles.map((x) => x.label),
    ['4', '0', '1', '2'],
  );
  const all = gridThumb({ sources: { members: 'all' }, destinations: edge(4) });
  assert.equal(all.size, 'large');
  // The list caps a picture at Medium, so every row has one height; Medium still holds "ALL".
  const listed = gridThumb({ sources: { members: 'all' }, destinations: edge(4) }, 'medium');
  assert.equal(listed.size, 'medium');
  assert.deepEqual(
    listed.tiles.map((x) => x.label),
    ['A', 'L', 'L', '4'],
  );
  assert.equal(gridThumb({ sources: edge(3), destinations: edge(2) }, 'medium').size, 'small');
  assert.deepEqual(
    all.tiles.map((x) => x.label),
    ['A', 'L', 'L', '4'],
  );
  // One character per square, centred. Large has 8 squares: "750" leaves 5, so it starts a half square in. "40" in Medium leaves 3.
  const s750 = gridThumb({ sources: edge(750), destinations: edge(2) });
  assert.deepEqual(
    s750.tiles.filter((x) => x.kind === 'source').map((x) => [x.label, x.c, x.cs, x.half]),
    [
      ['7', 4, 1, true],
      ['5', 5, 1, true],
      ['0', 6, 1, true],
    ],
  );
  assert.deepEqual(
    t(40, 12)
      .tiles.filter((x) => x.kind === 'source')
      .map((x) => [x.label, x.c, x.half]),
    [
      ['4', 3, true],
      ['0', 4, true],
    ],
  );
  // The Destination bar reads from the bottom up, so its first character is in the lowest square.
  assert.deepEqual(
    t(40, 12)
      .tiles.filter((x) => x.kind === 'destination')
      .map((x) => [x.label, x.r]),
    [
      ['1', 4],
      ['2', 3],
    ],
  );
  for (const k of ['small', 'medium', 'large']) {
    const g = k === 'small' ? t(3, 2) : k === 'medium' ? t(20, 20) : t(200, 8);
    assert.equal(g.cols, GRID_SQUARES[k] + 1);
    assert.equal(g.cells.filter((c) => c.kind === 'source').length, g.cols - 1);
    assert.equal(g.cells.filter((c) => c.kind === 'destination').length, g.rows - 1);
    for (const kind of ['source', 'destination']) {
      const ts = g.tiles.filter((x) => x.kind === kind);
      const at = (x) => (kind === 'source' ? x.c : x.r);
      const len = (x) => (kind === 'source' ? x.cs : x.rs);
      const lo = Math.min(...ts.map(at));
      const hi = Math.max(...ts.map((x) => at(x) + len(x) - 1));
      const gap = lo - 2 - (g.cols - hi);
      assert.ok(Math.abs(gap) <= 1, `${k} ${kind}`);
      assert.equal(
        ts.every((x) => x.half),
        Math.abs(gap) === 1,
      );
    }
    const on = g.cells.filter((c) => c.kind === 'on');
    assert.ok(on.length > 0, `${k} has on cells`);
    assert.ok(on.every((c) => c.c >= 2 && c.c <= g.cols && c.r >= 2 && c.r <= g.rows));
  }
});
