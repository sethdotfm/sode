import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const fake = (tag = 'div') => {
  const set = new Set();
  const n = {
    tag,
    kids: [],
    className: '',
    attrs: {},
    dataset: {},
    style: {
      props: {},
      setProperty(k, v) {
        this.props[k] = String(v);
      },
      removeProperty(k) {
        delete this.props[k];
      },
    },
    listeners: {},
    value: '',
    placeholder: '',
    setAttribute(k, v) {
      this.attrs[k] = String(v);
    },
    addEventListener(t, f) {
      (this.listeners[t] ||= []).push(f);
    },
    append(...k) {
      this.kids.push(...k);
    },
    replaceChildren(...k) {
      this.kids = k;
    },
    closest: () => null,
    classList: { add: (c) => set.add(c), remove: (c) => set.delete(c), contains: (c) => set.has(c), toggle: (c, on) => (on ? set.add(c) : set.delete(c)) },
  };
  Object.defineProperty(n, 'children', { get: () => n.kids });
  return n;
};
globalThis.document = {
  createElement: fake,
  createElementNS: fake,
  addEventListener() {},
  querySelector: () => null,
  querySelectorAll: () => [],
  body: fake(),
  documentElement: { dataset: {} },
};
globalThis.localStorage = { getItem: () => null, setItem() {}, removeItem() {} };

const { levelBox, levelPicks, levelSlot } = await import('../levelbox.js');

const levels = [1, 2, 3, 4].map((ui) => ({ level: ui, label: String(ui), swatch: 'blue' }));
const make = (opts = {}) => {
  const input = fake('input');
  const picker = fake();
  const all = fake('button');
  let changes = 0;
  const box = levelBox(input, picker, all, () => ({ levels, numbering: '1', defaultLevels: '1-2' }), { onChange: () => changes++, ...opts });
  box.reset();
  return { box, input, picker, all, changes: () => changes };
};

test('builds one picker button per level from the levels it is given', () => {
  const { picker } = make();
  assert.equal(picker.kids.length, 4);
  assert.deepEqual(
    picker.kids.map((b) => +b.dataset.ui),
    [1, 2, 3, 4],
  );
});

test('a blank box means the default levels, and the placeholder says so', () => {
  const { box, input } = make();
  assert.deepEqual(box.levels(), [1, 2]);
  assert.equal(input.placeholder, '1-2 (default)');
});

test('a picker click writes the typed form and calls onChange', () => {
  const { box, input, picker, changes } = make();
  picker.kids[2].listeners.click[0]();
  assert.equal(input.value, '1-3');
  assert.deepEqual(box.levels(), [1, 2, 3]);
  assert.equal(changes(), 1);
});

test('the button says All levels, then No levels when every level is on', () => {
  const { all } = make();
  const word = () => all.kids[0].kids[0].kids[0];
  assert.equal(word(), 'All levels');
  all.listeners.click[0]();
  assert.equal(word(), 'No levels');
});

test('All levels selects every level, then clears to none', () => {
  const { box, input, all } = make();
  all.listeners.click[0]();
  assert.equal(input.value, '1-4');
  all.listeners.click[0]();
  assert.equal(input.value, '');
  assert.equal(box.levels(), null);
  assert.equal(input.placeholder, 'none');
});

test('a pick click while every level is on selects only that level, as typing it does', () => {
  const { box, input, picker, all } = make();
  all.listeners.click[0]();
  picker.kids[1].listeners.click[0]();
  assert.deepEqual(box.levels(), [2]);
  assert.equal(input.value, '2');
});

test('further clicks add and remove levels, also after every level is on again', () => {
  const { box, input, picker } = make();
  input.value = '1-4';
  input.listeners.input[0]();
  picker.kids[1].listeners.click[0]();
  for (const i of [0, 2, 3]) picker.kids[i].listeners.click[0]();
  assert.deepEqual(box.levels(), [1, 2, 3, 4]);
  picker.kids[3].listeners.click[0]();
  assert.deepEqual(box.levels(), [1, 2, 3]);
});

test('All levels after picks returns to All, and the next click selects only that level', () => {
  const { box, picker, all } = make();
  picker.kids[3].listeners.click[0]();
  all.listeners.click[0]();
  assert.deepEqual(box.levels(), [1, 2, 3, 4]);
  picker.kids[0].listeners.click[0]();
  assert.deepEqual(box.levels(), [1]);
});

test('typed text that is not a level list marks the input invalid', () => {
  const { input } = make();
  input.value = '9';
  input.listeners.input[0]();
  assert.ok(input.classList.contains('bl-input--invalid'));
});

test('levelbox.js imports nothing from History, plans or routes', () => {
  const src = readFileSync(fileURLToPath(new URL('../levelbox.js', import.meta.url)), 'utf8');
  const from = [...src.matchAll(/^import\s.*from\s*'\.\/([\w.-]+)'/gm)].map((m) => m[1]);
  for (const bad of ['history.js', 'plans.js', 'routes.js', 'widgets.js', 'levelview.js']) assert.ok(!from.includes(bad), bad);
});

// One level has one color on every screen: the Level colors setting, which the Grid's routed pie reads too.
test('a pick and a slot take the Level colors setting as --sode-c, with the ink for the number', () => {
  const l = { ui: 4, label: '3', swatch: '03', color: '#f5e663' };
  const [pick] = levelPicks([l], () => {});
  const slot = levelSlot(l);
  for (const n of [pick, slot]) assert.deepEqual(n.style.props, { '--sode-c': '#f5e663', '--sode-ink': '#000' });
});

test('a level with no set color takes the kit signal color of its position and the default ink', () => {
  const [pick] = levelPicks([{ ui: 30, label: '30', swatch: '13' }], () => {});
  assert.deepEqual(pick.style.props, { '--sode-c': 'var(--bl-signal-13)' });
});
