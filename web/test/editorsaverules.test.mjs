import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { unroutedCells, unroutedText, saveRefusal, notSaved, REFUSALS, CODES, TIES, needsTake } from '../editorsaverules.js';

const src = (r, c, more) => ({ r, c, rs: 1, cs: 1, kind: 'source', ...more });
const page = (cells, more) => ({ id: 'p1', enabled: true, cells, ...more });
const nameOf = (c) => c.caption || `Source ${c.n}`;

test('a cell with a number or levels and no router is found on every Page, and only with two or more routers', () => {
  const pages = [
    page([src(1, 1, { n: 4, router: 'a1' }), src(1, 2), { ...src(1, 3), kind: 'take' }]),
    page([src(2, 3, { n: 7 }), src(1, 4, { levels: [1] })], { id: 'p2', name: 'Studio' }),
  ];
  assert.deepEqual(unroutedCells(pages, false), []);
  const got = unroutedCells(pages, true);
  assert.deepEqual(
    got.map((x) => [x.page, x.id, x.cell.r, x.cell.c]),
    [
      [2, 'p2', 1, 4],
      [2, 'p2', 2, 3],
    ],
  );
  assert.deepEqual(unroutedCells([page([src(1, 1, { n: 0 })])], true).length, 1);
});

test('the words name the Page, row, column and name of the first cell, and what to do', () => {
  const one = unroutedCells([page([src(2, 3, { n: 7 })])], true);
  assert.equal(unroutedText(one, nameOf), 'Page 1, row 2, column 3 (Source 7) has no router. Choose its item again in Find.');
  const two = unroutedCells([page([src(2, 3, { n: 7 }), src(2, 4, { n: 8 })])], true);
  assert.equal(unroutedText(two, nameOf), '2 cells have no router. The first is Page 1, row 2, column 3 (Source 7). Choose each item again in Find.');
  // A cell with levels and no item has no name to give.
  const bare = unroutedCells([page([src(1, 1, { levels: [2] })])], true);
  assert.equal(unroutedText(bare, nameOf), 'Page 1, row 1, column 1 has no router. Choose its item again in Find.');
});

test('a refusal says what is wrong in words with no API path, field or uid', () => {
  const said = (e) => saveRefusal({ status: 400, code: 'bad_request', message: '', ...e });
  const api = 'Sode has two or more routers. Give each item its router, with a uid from GET /api/v1/routers';
  assert.equal(
    said({ code: 'router_needed', message: api }),
    'A part of this panel has no router: a cell, a fixed destination, the default levels or the Rights. Choose it again.',
  );
  assert.equal(said({ message: 'a panel needs a name' }), 'The panel has no name. Type a name.');
  assert.match(said({ status: 409, code: 'conflict', message: 'another panel already has that short name' }), /short name/);
  assert.match(
    said({ message: 'tieLines.reserved: TIE 1 and TIE 2 join the same two routers in the same direction; Reserve one tie line for each link' }),
    /^TIE 1 and TIE 2 join the same two routers/,
  );
  assert.match(
    said({ status: 409, code: 'conflict', message: 'TIE 3 is Reserved by panel Lobby; one tie line can be Reserved by one panel only' }),
    /^Panel Lobby already Reserves TIE 3\./,
  );
  assert.match(
    said({ status: 409, code: 'conflict', message: 'TIE 3 is Reserved by panel (not shared with you); one tie line can be Reserved by one panel only' }),
    /^Another panel already Reserves TIE 3\./,
  );
  assert.equal(said({ status: 0, message: 'Sode did not answer. Not saved.' }), 'Sode did not answer. Look at the connection, then save again.');
  assert.match(said({ status: 401, code: 'signed_out' }), /^You are signed out\./);
  assert.match(said({ status: 503, code: undefined, message: 'The panel was not saved (503)' }), /^The server had a fault/);
});

test('a refusal with no words of its own shows the message of the server, as a sentence', () => {
  assert.equal(saveRefusal({ status: 418, code: 'new_code', message: 'the teapot is full' }), 'The teapot is full.');
  assert.equal(saveRefusal({ status: 400, code: 'bad_request', message: 'a thing is odd' }), 'A thing is odd.');
  assert.equal(saveRefusal(new Error('Sode did not give its router list. Not saved.')), 'Sode did not give its router list.');
  assert.equal(saveRefusal({ status: 400, message: '' }), 'Sode refused the panel.');
});

test('the status line says one time that the panel is not saved, and that the edits stay', () => {
  assert.equal(notSaved('Sode did not answer.'), 'Not saved. Sode did not answer. Your changes are still here.');
  assert.equal(notSaved('This panel changed elsewhere. Not saved.'), 'Not saved. This panel changed elsewhere. Your changes are still here.');
  assert.equal(notSaved(''), 'Not saved. Your changes are still here.');
});

// A message that the server words again would show with its API words.
test('each message with its own words is a message of the server', () => {
  const dir = new URL('../../internal/app/', import.meta.url);
  const go = readdirSync(dir)
    .filter((f) => f.endsWith('.go') && !f.endsWith('_test.go'))
    .map((f) => readFileSync(new URL(f, dir), 'utf8'))
    .join('\n');
  for (const [part] of REFUSALS) assert.ok(go.includes(part), `no Go file has: ${part}`);
  for (const code of Object.keys(CODES)) assert.ok(go.includes(`"${code}"`), `no Go file has the code ${code}`);
  // The tie line messages carry names, so the Go format with names in it must still get words.
  const formats = [...go.matchAll(/"((?:tieLines\.reserved: )?%s (?:and %s join the same|is Reserved by panel)[^"]*)"/g)].map((m) => m[1]);
  assert.equal(formats.length, TIES.length);
  for (const f of formats)
    assert.ok(
      TIES.some(([re]) => re.test(f.replaceAll('%s', 'TIE 1'))),
      `no words for: ${f}`,
    );
  assert.ok(go.includes('"(not shared with you)"'));
});

test('only a panel that can stage and has no Take cell on an enabled Page needs the question', () => {
  const take = { r: 3, c: 1, kind: 'take' };
  const dst = { r: 2, c: 1, kind: 'destination', n: 3 };
  const panel = (pages, more = {}) => ({ type: 'buttons', rows: 4, cols: 8, settings: {}, pages, ...more });
  assert.equal(needsTake(panel([page([src(1, 1, { n: 1 }), dst])])), true);
  assert.equal(needsTake(panel([page([src(1, 1, { n: 1 }), dst, take])])), false);
  assert.equal(needsTake(panel([page([src(1, 1, { n: 1 }), dst])], { settings: { mode: 'instant' } })), false);
  assert.equal(needsTake(panel([page([src(1, 1, { n: 1 }), dst])], { type: 'grid' })), false);
  // One enabled Page with Take is enough. A Page that is off does not count.
  assert.equal(needsTake(panel([page([src(1, 1, { n: 1 }), dst]), page([take], { id: 'p2' })])), false);
  assert.equal(needsTake(panel([page([src(1, 1, { n: 1 }), dst]), page([take], { id: 'p2', enabled: false })])), true);
  assert.equal(needsTake(panel([page([src(1, 1, { n: 1 })]), page([dst], { id: 'p2' })])), true);
});

test('a panel on which nothing can be staged needs no Take cell', () => {
  const panel = (cells, settings = {}) => ({ type: 'buttons', rows: 4, cols: 8, settings, pages: [page(cells)] });
  const s = src(1, 1, { n: 1 });
  assert.equal(needsTake(panel([])), false);
  assert.equal(needsTake(panel([s])), false); // no destination to route to
  assert.equal(needsTake(panel([s], { fixedDests: [4] })), true);
  assert.equal(needsTake(panel([src(1, 1), { r: 1, c: 2, kind: 'destination' }])), false); // unassigned cells
  assert.equal(
    needsTake(
      panel([
        { r: 1, c: 1, kind: 'pageName' },
        { r: 1, c: 2, kind: 'nextPage' },
      ]),
    ),
    false,
  );
  assert.equal(needsTake(panel([{ r: 1, c: 1, kind: 'preset', scope: 'everyone', id: 'ab', name: 'News' }])), true);
  assert.equal(needsTake(panel([{ r: 1, c: 1, kind: 'preset' }])), false);
  assert.equal(needsTake(panel([{ r: 1, c: 1, kind: 'undo' }])), true);
});
