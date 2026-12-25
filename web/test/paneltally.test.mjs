import test from 'node:test';
import assert from 'node:assert/strict';
import { withRoutes, framesApply, sameRoutes, viaCame } from '../paneltally.js';

test('a frame changes, adds and keeps routes, and leaves the read answer as it was', () => {
  const t = Object.freeze({
    levels: [{ level: 1 }],
    routes: Object.freeze([Object.freeze({ dst: 0, level: 1, src: 4 }), Object.freeze({ dst: 1, level: 1, src: 5 })]),
  });
  const got = withRoutes(t, [
    [1, 1, 9],
    [2, 2, -1],
  ]);
  assert.deepEqual(got.routes, [
    { dst: 0, level: 1, src: 4 },
    { dst: 1, level: 1, src: 9 },
    { dst: 2, level: 2, src: -1 },
  ]);
  assert.equal(got.levels, t.levels);
  assert.equal(t.routes[1].src, 5);
  assert.equal(t.routes.length, 2);
});

test('the last row of a frame for a route wins', () => {
  const got = withRoutes({ routes: [] }, [
    [3, 1, 1],
    [3, 1, 2],
  ]);
  assert.deepEqual(got.routes, [{ dst: 3, level: 1, src: 2 }]);
});

test('only a Hidden caller reads again in place of a frame', () => {
  assert.equal(framesApply({ visibility: 'hidden' }), false);
  assert.equal(framesApply({ visibility: 'readonly' }), true);
  assert.equal(framesApply(undefined), true);
});

test('the slow check compares routes in any order', () => {
  const a = {
    routes: [
      { dst: 1, level: 1, src: 2 },
      { dst: 0, level: 1, src: 3 },
    ],
  };
  assert.equal(
    sameRoutes(a, {
      routes: [
        { dst: 0, level: 1, src: 3 },
        { dst: 1, level: 1, src: 2 },
      ],
    }),
    true,
  );
  assert.equal(
    sameRoutes(a, {
      routes: [
        { dst: 0, level: 1, src: 3 },
        { dst: 1, level: 1, src: 4 },
      ],
    }),
    false,
  );
  assert.equal(sameRoutes(a, { routes: [{ dst: 0, level: 1, src: 3 }] }), false);
});

import {
  makeFeeds,
  newFeed,
  wantsRead,
  readStarts,
  readCame,
  readEnds,
  framesCame,
  drawRows,
  helloCame,
  socketClosed,
  rightsCame,
  CHECK_MS,
} from '../paneltally.js';

const tally = (...rows) => ({ routes: rows.map(([dst, level, src]) => ({ dst, level, src })) });
// A feed after a hello and one good read at time 0.
const steady = () => readEnds(readCame(readStarts(helloCame(newFeed(true, {})), true), tally([0, 1, 4]), 1, 0));

test('feed: a steady feed reads only for the check', () => {
  const f = steady();
  assert.equal(f.stale, false);
  assert.equal(wantsRead(f, CHECK_MS - 1), false);
  assert.equal(wantsRead(f, CHECK_MS), true);
  assert.equal(wantsRead(newFeed(true, {}), 0), true); // nothing shown yet
  assert.equal(wantsRead(socketClosed(f), 1), true);
});

test('feed: frames during a read go into its answer', () => {
  let f = readStarts(steady(), true);
  const r = framesCame(f, [[0, 1, 7]]);
  assert.equal(r.act, 'queue');
  f = readEnds(readCame(r.feed, tally([0, 1, 4]), f.hellos, 5));
  assert.deepEqual(f.shown.routes, [{ dst: 0, level: 1, src: 7 }]);
  assert.equal(f.late, null);
  assert.equal(f.trusted, true);
});

test('feed: a check that finds the kept tally wrong stops trusting frames until a hello', () => {
  let f = readCame(readStarts(steady(), true), tally([0, 1, 9]), 1, CHECK_MS);
  assert.equal(f.trusted, false);
  assert.equal(wantsRead(f, CHECK_MS + 1), true);
  assert.equal(framesCame(f, [[0, 1, 2]]).act, '');
  f = helloCame(f);
  assert.equal(f.trusted, true);
  assert.equal(f.stale, true);
});

test('feed: rows waiting for their draw are part of what the check compares', () => {
  const r = framesCame(steady(), [[0, 1, 6]]);
  const f = readCame(readStarts(r.feed, true), tally([0, 1, 6]), 1, CHECK_MS);
  assert.equal(f.trusted, true);
});

test('feed: a hello during a read keeps the feed stale', () => {
  let f = readStarts(helloCame(steady()), true);
  const at = f.hellos;
  f = helloCame(f);
  f = readCame(f, tally([0, 1, 4]), at, 1);
  assert.equal(f.stale, true);
  f = readCame(readStarts(f, true), tally([0, 1, 4]), f.hellos, 2);
  assert.equal(f.stale, false);
});

test('feed: a Hidden caller reads on every frame, and widened Rights make the feed stale', () => {
  const hidden = { visibility: 'hidden' };
  let f = rightsCame(steady(), hidden);
  assert.equal(f.stale, true);
  f = readCame(readStarts(f, true), tally([0, 1, 4]), f.hellos, 1);
  assert.equal(wantsRead(f, 2), true);
  assert.equal(framesCame(f, [[0, 1, 5]]).act, 'poll');
  assert.equal(rightsCame(f, hidden).stale, false);
  assert.equal(rightsCame(f, {}).stale, true);
});

test('feed: with nothing shown a frame asks for a read, unless one is out', () => {
  const f = helloCame(newFeed(true, {}));
  assert.equal(framesCame(f, [[0, 1, 1]]).act, 'poll');
  assert.equal(framesCame(readStarts(f, true), [[0, 1, 1]]).act, '');
});

test('feed: drawing the rows puts them into shown', () => {
  const r = framesCame(steady(), [[1, 1, 3]]);
  const d = drawRows(r.feed);
  assert.equal(d.changed, true);
  assert.deepEqual(d.feed.rows, []);
  assert.equal(d.feed.shown.routes.length, 2);
  assert.equal(drawRows(d.feed).changed, false);
});

test('a frame keeps the Via of a row with the same source; a via message asks for a read', () => {
  const via = [{ id: 't1', name: 'TIE 3' }];
  const t = {
    routes: [
      { dst: 0, level: 1, src: 4, via },
      { dst: 1, level: 1, src: 4, via },
    ],
  };
  const got = withRoutes(t, [
    [0, 1, 4],
    [1, 1, 5],
  ]);
  assert.deepEqual(got.routes, [
    { dst: 0, level: 1, src: 4, via },
    { dst: 1, level: 1, src: 5 },
  ]);
  const f = { ...newFeed(true, null), shown: t, checkedAt: Date.now() };
  assert.equal(wantsRead(f, Date.now()), false);
  assert.equal(wantsRead(viaCame(f), Date.now()), true);
});

test('feeds: frames of two routers with the same destination number do not mix', () => {
  const feeds = makeFeeds(true, {});
  const read = (place, src) => {
    feeds.set(place, readStarts(feeds.of(place), true));
    feeds.set(place, readEnds(readCame(feeds.of(place), tally([3, 1, src]), feeds.of(place).hellos, 1)));
  };
  read(0, 4);
  read(1, 8);
  assert.equal(feeds.frames(0, [[3, 1, 5]]), 'queue');
  assert.equal(feeds.draw(), true);
  assert.deepEqual(feeds.of(0).shown.routes, [{ dst: 3, level: 1, src: 5 }]);
  assert.deepEqual(feeds.of(1).shown.routes, [{ dst: 3, level: 1, src: 8 }]);
  assert.equal(feeds.frames(1, [[3, 1, 9]]), 'queue');
  assert.equal(feeds.draw(), true);
  assert.deepEqual(feeds.of(0).shown.routes, [{ dst: 3, level: 1, src: 5 }]);
  assert.deepEqual(feeds.of(1).shown.routes, [{ dst: 3, level: 1, src: 9 }]);
  assert.equal(feeds.draw(), false);
});

test('feeds: a check that finds one router wrong leaves the frames of the other', () => {
  const feeds = makeFeeds(true, {});
  for (const place of [0, 1]) feeds.set(place, readCame(feeds.of(place), tally([3, 1, 4]), 0, 1));
  feeds.set(1, readCame(feeds.of(1), tally([3, 1, 6]), 0, CHECK_MS));
  assert.equal(feeds.frames(0, [[3, 1, 5]]), 'queue');
  assert.equal(feeds.frames(1, [[3, 1, 5]]), '');
  assert.equal(wantsRead(feeds.of(0), 2), false);
  assert.equal(wantsRead(feeds.of(1), 2), true);
});

test('feeds: Hidden Rights hold for each router, also one that comes later', () => {
  const feeds = makeFeeds(true, {});
  for (const place of [0, 1]) feeds.set(place, readCame(feeds.of(place), tally([3, 1, 4]), 0, 1));
  feeds.each((f) => rightsCame(f, { visibility: 'hidden' }));
  for (const place of [0, 1, 2]) {
    assert.equal(feeds.frames(place, [[3, 1, 5]]), 'poll');
    assert.equal(feeds.draw(), false);
  }
  assert.deepEqual(feeds.of(1).shown.routes, [{ dst: 3, level: 1, src: 4 }]);
});

test('feeds: a router that the panel no longer uses is read again when it comes back', () => {
  const feeds = makeFeeds(true, {});
  for (const place of [0, 1]) feeds.set(place, readCame(feeds.of(place), tally([3, 1, 4]), 0, 1));
  feeds.each(socketClosed);
  feeds.keep([0]);
  assert.equal(feeds.of(1).shown, null);
  assert.equal(feeds.of(1).live, false, 'a new feed starts from the state of the socket');
});

test('feeds: a frame of a router that the panel stopped to use drops its feed, so it reads again when it comes back', () => {
  const feeds = makeFeeds(true, {});
  for (const place of [0, 1]) {
    feeds.set(place, helloCame(feeds.of(place)));
    feeds.set(place, readEnds(readCame(readStarts(feeds.of(place), true), tally([3, 1, 4]), 1, 1)));
  }
  assert.equal(wantsRead(feeds.of(1), 2), false);
  assert.equal(feeds.frames(1, [[3, 1, 5]], [0]), '');
  assert.equal(feeds.of(1).shown, null);
  assert.equal(wantsRead(feeds.of(1), 2), true);
  assert.equal(wantsRead(feeds.of(0), 2), false);
  assert.equal(feeds.frames(0, [[3, 1, 5]], [0]), 'queue');
});
