import test from 'node:test';
import assert from 'node:assert/strict';
import { cellFacts, factsLine } from '../cellfacts.js';
import { cellNamesFrom, namesFrom } from '../panelrules.js';
import { makePlaces, mergeNames } from '../routerids.js';
import { setKind, createGrid, select, cellAt } from '../gridmodel.js';

const one = namesFrom({ numberOffset: 1, sources: [{ n: 0, name: 'Bars' }], destinations: [{ n: 4, name: 'Monitor 5' }] });
const places = makePlaces([
  { uid: 'ra', prefix: 'A' },
  { uid: 'rb', prefix: 'B' },
]);
const two = cellNamesFrom(
  mergeNames(
    { sources: [{ n: 12, name: 'Cam 12' }], destinations: [] },
    [{ place: 1, reply: { sources: [{ n: 3, name: 'Far 3' }], destinations: [] } }],
    places,
  ),
  places,
);
const at = (c, i = 0) => ({ r: 1, c: i + 1, rs: 1, cs: 1, ...c });
const facts = (cells, names = one, pages = []) =>
  cellFacts(cells.map(at), { names, pages })
    .map((x) => x.join(': '))
    .join(' | ');

test('names.id is the number that people see, with the router prefix', () => {
  assert.equal(one.id({ kind: 'source', n: 0 }), '1');
  assert.equal(two.id({ kind: 'source', n: 12, router: 'ra' }), 'A.12');
  assert.equal(two.id({ kind: 'source', n: 3, router: 'rb' }), 'B.3');
  assert.equal(two.id({ kind: 'source' }), '', 'no item is chosen');
  assert.equal(two.id({ kind: 'take' }), '');
  assert.equal(namesFrom({}).id({ kind: 'source', n: 0 }), '', 'the names are not read yet');
});

test('a Source or Destination shows its ID, the name of the router, its Type and the caption when there is one', () => {
  assert.equal(facts([{ kind: 'source', n: 12, router: 'ra' }], two), 'ID: A.12 | Name: Cam 12 | Type: Source');
  assert.equal(facts([{ kind: 'destination', n: 4, caption: 'Lobby' }]), 'ID: 5 | Name: Monitor 5 | Type: Destination | Text: Lobby');
  assert.equal(facts([{ kind: 'source', n: 7 }]), 'ID: 8 | Name: No name | Type: Source');
  assert.equal(facts([{ kind: 'source' }]), 'Name: Not chosen | Type: Source');
});

test('a Preset shows its name and scope, a Go to Page cell its Page, and the others only their Type', () => {
  assert.equal(facts([{ kind: 'preset', name: 'Show open', scope: 'everyone' }]), 'Name: Show open | Scope: Everyone | Type: Preset');
  assert.equal(facts([{ kind: 'preset', name: 'Mine', scope: 'me' }]), 'Name: Mine | Scope: Me | Type: Preset');
  assert.equal(facts([{ kind: 'preset' }]), 'Name: Not chosen | Type: Preset');
  const pages = [
    { id: 'a', name: '' },
    { id: 'b', name: 'Graphics' },
  ];
  assert.equal(facts([{ kind: 'goToPage', page: 'b' }], one, pages), 'Page: Graphics | Type: Go to Page');
  assert.equal(facts([{ kind: 'goToPage', page: 'zz' }], one, pages), 'Page: Page deleted | Type: Go to Page');
  assert.equal(facts([{ kind: 'goToPage' }], one, pages), 'Page: Not chosen | Type: Go to Page');
  assert.equal(facts([{ kind: 'take', caption: 'GO' }]), 'Type: Take | Text: GO');
});

test('several cells show the count, the shared Type or Mixed, and the range of IDs on each router', () => {
  assert.equal(facts([4, 1, 2].map((n) => ({ kind: 'source', n }))), 'Cells: 3 | Type: Source | IDs: 2 to 5');
  assert.equal(facts([{ kind: 'take' }, { kind: 'clear' }]), 'Cells: 2 | Type: Mixed');
  assert.equal(facts([{ kind: 'source', n: 1 }, { kind: 'source', n: 1 }, { kind: 'source' }]), 'Cells: 3 | Type: Source | IDs: 2');
  assert.equal(
    facts([{ kind: 'source', n: 1 }, { kind: 'destination', n: 3 }, { kind: 'source', n: 6 }, { kind: 'take' }]),
    'Cells: 4 | Type: Mixed | Source IDs: 2 to 7 | Destination IDs: 4',
  );
  const far = [3, 12].flatMap((n) => ['rb', 'ra'].map((router) => ({ kind: 'source', n, router })));
  assert.equal(facts(far, two), 'Cells: 4 | Type: Source | IDs: A.3 to A.12, B.3 to B.12');
  assert.equal(facts([]), 'Type: Empty');
});

test('the line of the smart menu: the item and its kind, else the kind and its text or Page', () => {
  const pages = [
    { id: 'a', name: '' },
    { id: 'b', name: 'Graphics' },
  ];
  const line = (cells, names = one) => factsLine(cells.map(at), { names, pages }).filter(Boolean).join(', ');
  assert.equal(line([{ kind: 'source', n: 12, router: 'ra' }], two), 'A.12 Cam 12, Source');
  assert.equal(line([{ kind: 'destination', n: 4, caption: 'Lobby' }]), '5 Monitor 5, Destination');
  assert.equal(line([{ kind: 'source', n: 7 }]), '8 No name, Source');
  assert.equal(line([{ kind: 'source' }]), 'Not chosen, Source');
  assert.equal(line([{ kind: 'preset', name: 'Show open', scope: 'me' }]), 'Preset, Show open');
  assert.equal(line([{ kind: 'preset' }]), 'Preset, Not chosen');
  assert.equal(line([{ kind: 'goToPage', page: 'b', caption: 'Next' }]), 'Go to Page, Graphics');
  assert.equal(line([{ kind: 'goToPage' }]), 'Go to Page, Not chosen');
  assert.equal(line([{ kind: 'take', caption: 'GO' }]), 'Take, GO');
  assert.equal(line([{ kind: 'take' }]), 'Take');
  assert.equal(line([1, 2, 6].map((n) => ({ kind: 'source', n }))), '3 cells, Source');
  assert.equal(line([{ kind: 'source', n: 1 }, { kind: 'take' }]), '2 cells, Mixed');
  assert.equal(line([]), 'Empty');
});

test('Show ID goes on a change to a Type with no ID and stays between Source and Destination', () => {
  const g = select(createGrid({ rows: 1, cols: 1, cells: [at({ kind: 'source', n: 1, showId: true })] }), 1, 1);
  assert.equal(cellAt(setKind(g, 'destination'), 1, 1).showId, true);
  assert.ok(!('showId' in cellAt(setKind(g, 'take'), 1, 1)));
});
