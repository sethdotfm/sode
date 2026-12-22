import test from 'node:test';
import assert from 'node:assert/strict';
import { againAnswers, againStage } from '../setupagainrules.js';
import { stepProblem, protectOf } from '../setupwizardrules.js';

const standard = {
  key: 'standard',
  name: 'Standard access',
  fields: {
    locks: { main: false, log: false, panel: false },
    autoLockMinutes: 0,
    guestRole: 'standard',
    pinWaits: true,
    publicPanels: true,
    newPanelActs: 'public',
    newUserDefaults: { persistent: true, noAutoLock: true },
    guestApiScopes: ['names', 'tally', 'protected', 'status'],
    api: { guestEnabled: true },
  },
};
const secured = {
  key: 'secured',
  name: 'Secured access',
  fields: { ...standard.fields, locks: { main: true, log: false, panel: true }, publicPanels: false, newPanelActs: 'session', api: { guestEnabled: false } },
};
const presets = [standard, secured];

const now = () => ({
  routerTitle: 'Studio Ultrix',
  router: '10.0.0.5:8910',
  levels: 4,
  levelNumbering: 'va',
  numberOffset: 0,
  fireMode: 'native',
  ['salvoGroup']: 12,
  protectDevice: 12,
  ...structuredClone(standard.fields),
  // The API section's whole object: only guestEnabled is a preset's.
  api: { guestEnabled: true, keyCap: 50 },
  guestApiScopes: ['status', 'names', 'tally', 'protected'],
});

test('the current values fill every step, and the matching preset is picked', () => {
  const d = againAnswers(now(), presets);
  assert.equal(d.again, true);
  assert.equal(d.routerTitle, 'Studio Ultrix');
  assert.equal(d.router, '10.0.0.5:8910');
  assert.equal(d.levels, '4');
  assert.equal(d.levelNumbering, 'va');
  assert.equal(d.numberOffset, '0');
  assert.equal(d.fireMode, 'native');
  assert.equal(d.group, '12');
  assert.equal(d.preset, 'standard');
});

test('access that matches no preset picks none, so Finish keeps it', () => {
  const d = againAnswers({ ...now(), pinWaits: false }, presets);
  assert.equal(d.preset, '');
  assert.deepEqual(againStage(d, { ...now(), pinWaits: false }), { fields: {}, preset: null });
});

test('Welcome asks for no user', () => {
  assert.equal(stepProblem(againAnswers(now(), presets), 0, 8), '');
});

test('Finish with nothing changed stages nothing', () => {
  assert.deepEqual(againStage(againAnswers(now(), presets), now()), { fields: {}, preset: null });
});

test('Finish stages only the changed fields and a newly picked preset', () => {
  const d = { ...againAnswers(now(), presets), routerTitle: ' Studio C ', router: '10.0.0.6:8910', levels: '4', preset: 'secured' };
  assert.deepEqual(againStage(d, now(), presets), { fields: { routerTitle: 'Studio C', router: '10.0.0.6:8910' }, preset: secured });
});

test('Sequential keeps the saved Router salvo group', () => {
  const d = { ...againAnswers(now(), presets), fireMode: 'sequential', group: '127' };
  assert.deepEqual(againStage(d, now()).fields, { fireMode: 'sequential' });
  const n = { ...againAnswers(now(), presets), group: '20' };
  assert.deepEqual(againStage(n, now()).fields, { ['salvoGroup']: 20 });
});

test('numbers stage as numbers', () => {
  const d = { ...againAnswers(now(), presets), levels: '8', numberOffset: '1', levelNumbering: '1' };
  assert.deepEqual(againStage(d, now()).fields, { levels: 8, numberOffset: 1, levelNumbering: '1' });
});

test("a Guest whose Use tie lines right differs from the preset's matches no preset, so a pick stages it", () => {
  const ps = [
    { ...standard, guestTieLines: false },
    { ...secured, guestTieLines: false },
  ];
  const n = { ...now(), guestRights: {} }; // unset is on
  const d = againAnswers(n, ps);
  assert.equal(d.was, '');
  assert.equal(d.preset, '');
  assert.equal(againStage({ ...d, preset: 'standard' }, n, ps).preset, ps[0]);
  assert.equal(againAnswers({ ...now(), guestRights: { tieLines: false } }, ps).preset, 'standard');
});

test('the Router title stages as the first router title, trimmed; a blank title stays blank', () => {
  const d = againAnswers(now(), presets);
  assert.deepEqual(againStage({ ...d, routerTitle: ' MCR ' }, now(), presets).fields, { routerTitle: 'MCR' });
  const blank = againAnswers({ ...now(), routerTitle: '' }, presets);
  assert.equal(blank.routerTitle, '', 'no default title: Finish would stage a change nobody made');
  assert.deepEqual(againStage(blank, { ...now(), routerTitle: '' }, presets).fields, {});
});

test("Run setup again keeps Sode's device number, and stages a filled one only with another router change", () => {
  const off = { ...now(), protectDevice: 0 };
  const filledD = againAnswers(off, presets);
  assert.equal(protectOf(filledD), '12');
  assert.equal(filledD.protectTyped, false);
  assert.deepEqual(againStage(filledD, off).fields, {}, 'a filled number alone stages nothing');
  assert.deepEqual(againStage({ ...filledD, levels: '9' }, off).fields, { levels: 9, protectDevice: 12 });
  assert.deepEqual(againStage({ ...filledD, protect: '0', protectTyped: true, group: '20' }, off).fields, { ['salvoGroup']: 20 });
  assert.deepEqual(againStage({ ...filledD, protect: '12', protectTyped: true }, off).fields, { protectDevice: 12 });
  assert.equal(protectOf(againAnswers({ ...now(), protectDevice: 40 }, presets)), '40');
  const d = { ...againAnswers({ ...now(), protectDevice: 12 }, presets), protect: '30' };
  assert.deepEqual(againStage(d, { ...now(), protectDevice: 12 }).fields, { protectDevice: 30 });
  assert.deepEqual(againStage({ ...d, fireMode: 'sequential' }, { ...now(), protectDevice: 12 }).fields, { fireMode: 'sequential' });
});
