import test from 'node:test';
import assert from 'node:assert/strict';
import { topDialog } from '../dialogkeys.js';

const d = (order, hidden = false, isConnected = true) => ({ order, root: { hidden, isConnected } });

test('topDialog: none open', () => {
  assert.equal(topDialog([]), null);
  assert.equal(topDialog([d(1, true), d(2, false, false)]), null);
});

test('topDialog: the most recently shown open one wins, whatever the list order', () => {
  const a = d(1),
    b = d(3),
    c = d(2);
  assert.equal(topDialog([a, b, c]), b);
  assert.equal(topDialog([b, a, c]), b);
});

test('topDialog: one hidden by someone else is skipped', () => {
  const a = d(1),
    b = d(2);
  b.root.hidden = true;
  assert.equal(topDialog([a, b]), a);
  b.root.hidden = false;
  assert.equal(topDialog([a, b]), b);
});

import { backdropClose, bringToFront, onBackdropPress } from '../dialogkeys.js';

test('backdropClose: only when mousedown and mouseup were both on the backdrop', () => {
  const root = {},
    inner = {};
  assert.equal(backdropClose(root, root, root), true);
  assert.equal(backdropClose(inner, root, root), false);
  assert.equal(backdropClose(root, inner, root), false);
  assert.equal(backdropClose(inner, inner, root), false);
  assert.equal(backdropClose(null, root, root), false);
  assert.equal(backdropClose(root, null, root), false);
});

test('onBackdropPress: a press and release on the backdrop calls fn, a drag out of the box does not', () => {
  const on = {};
  const root = { addEventListener: (k, f) => (on[k] = f) };
  const inner = {};
  let n = 0;
  onBackdropPress(root, () => n++);
  const press = (down, up, click) => {
    on.mousedown({ target: down });
    on.mouseup({ target: up });
    on.click({ target: click });
  };
  press(root, root, root);
  assert.equal(n, 1);
  press(inner, root, root);
  press(root, inner, root);
  assert.equal(n, 1);
  // A click with no press of its own (a key on a button) is not a backdrop press.
  on.click({ target: root });
  assert.equal(n, 1);
});

test('bringToFront: moves a scrim to the end of its parent, keeps focus', () => {
  const kids = [];
  const parent = {
    get lastElementChild() {
      return kids[kids.length - 1];
    },
    appendChild(n) {
      const i = kids.indexOf(n);
      if (i >= 0) kids.splice(i, 1);
      kids.push(n);
      active = null;
    },
  };
  let active = null;
  const field = {
    focus() {
      active = field;
    },
  };
  const a = { parentNode: parent, contains: (x) => x === field };
  const b = { parentNode: parent, contains: () => false };
  kids.push(a, b);
  globalThis.document = {
    documentElement: { dataset: {} },
    get activeElement() {
      return active;
    },
  };
  active = field;
  bringToFront(a);
  assert.deepEqual(kids, [b, a]);
  assert.equal(active, field);
  bringToFront(a);
  assert.deepEqual(kids, [b, a]);
  bringToFront({ parentNode: null });
  delete globalThis.document;
});

import { trapDialog, heldDialogs } from '../dialogkeys.js';

// A modal built per open (Share, Templates) leaves the page on close. If the Esc stack keeps it, each open leaks a modal
// tree and the icon sprite its <use> elements reference.
test('trapDialog: hide drops the dialog from the Esc stack, show puts it back', () => {
  globalThis.document ??= { addEventListener() {}, documentElement: { dataset: {} } };
  const node = () => ({ hidden: false, isConnected: true, addEventListener() {}, querySelectorAll: () => [] });
  const before = heldDialogs();
  const a = trapDialog(node(), node(), () => {});
  const b = trapDialog(node(), node(), () => {});
  assert.equal(heldDialogs(), before + 2);
  a.hide();
  assert.equal(heldDialogs(), before + 1);
  a.show();
  assert.equal(heldDialogs(), before + 2);
  a.show(); // a second show adds no second entry
  assert.equal(heldDialogs(), before + 2);
  a.hide();
  b.hide();
  assert.equal(heldDialogs(), before);
});

import { closeShown } from '../dialogkeys.js';

test('closeShown: a Lock runs each shown dialog Esc and hides one that stays open', () => {
  globalThis.document ??= { addEventListener() {}, documentElement: { dataset: {} } };
  const node = (hidden = false) => ({ hidden, isConnected: true, addEventListener() {}, querySelectorAll: () => [] });
  const shut = node();
  const steps = node();
  const asleep = node(true);
  const ran = [];
  const a = trapDialog(shut, node(), () => {
    ran.push('shut');
    a.hide();
    shut.hidden = true;
  });
  const b = trapDialog(steps, node(), () => ran.push('steps'));
  const c = trapDialog(asleep, node(), () => ran.push('asleep'));
  closeShown();
  assert.deepEqual(ran, ['shut', 'steps']);
  assert.equal(steps.hidden, true);
  b.hide();
  c.hide();
});
