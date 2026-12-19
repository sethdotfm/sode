import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import './domstub.mjs';
import { el } from '../core.js';
import { placeTip } from '../tooltip.js';

// A tip is words or no attribute, so no empty bubble shows.
test('el() puts the tip on the element and leaves out a blank tip', () => {
  const real = globalThis.document;
  globalThis.document = {
    createElement: (tag) => ({
      tag,
      attrs: {},
      setAttribute(k, v) {
        this.attrs[k] = v;
      },
      getAttribute(k) {
        return this.attrs[k] ?? null;
      },
      removeAttribute(k) {
        delete this.attrs[k];
      },
      append() {},
    }),
  };
  try {
    assert.ok(!('data-sode-tip' in el('label', { tip: '' }).attrs));
    assert.ok(!('data-sode-tip' in el('label', { tip: '  ' }).attrs));
    assert.equal(el('label', { tip: 'Must be unused' }).attrs['data-sode-tip'], 'Must be unused');
    assert.equal(el('label', { tip: 'Must be unused', tipPos: 'top end' }).attrs['data-sode-tip-pos'], 'top end');
    assert.ok(!('tip' in el('label', { tip: 'Must be unused' }).attrs));
  } finally {
    globalThis.document = real;
  }
});

// Sode draws every tip from the control's own data-sode-tip (tooltip.js). So no page or module uses the kit's wrapper
// or its data-bl-tip (seam probe 5).
test('every tip is a data-sode-tip, and no kit tip wrapper is left', () => {
  const dir = new URL('../', import.meta.url);
  const hits = [];
  for (const f of readdirSync(dir).filter((f) => /\.(js|html|css)$/.test(f))) {
    readFileSync(new URL(f, dir), 'utf8')
      .split('\n')
      .forEach((line, i) => /data-bl-tip|blTip|bl-tip-host|bl-tip--|\.sode-tip\b/.test(line) && hits.push(`${f}:${i + 1}: ${line.trim()}`));
  }
  assert.deepEqual(hits, []);
});

test('no page or module sets an empty tip or title', () => {
  const dir = new URL('../', import.meta.url);
  const files = readdirSync(dir).filter((f) => /\.(js|html)$/.test(f));
  const blank = /data-sode-tip=(""|'')|\btitle=(""|'')|sodeTip\s*=\s*(''|""|``)/;
  const hits = files.flatMap((f) =>
    readFileSync(new URL(f, dir), 'utf8')
      .split('\n')
      .flatMap((line, i) => (blank.test(line) ? [`${f}:${i + 1}: ${line.trim()}`] : [])),
  );
  assert.deepEqual(hits, []);
});

test('placeTip keeps the tip inside the window', () => {
  const vw = 1000,
    vh = 600,
    w = 200,
    h = 30;
  const box = (left, top, width = 100, height = 40) => ({ left, top, width, height, right: left + width, bottom: top + height });
  // Under the element, centred.
  assert.deepEqual(placeTip({ r: box(400, 100), w, h, vw, vh }), { left: 350, top: 144 });
  // 'start' and 'end' line it up with an edge.
  assert.equal(placeTip({ r: box(400, 100), w, h, vw, vh, align: 'start' }).left, 400);
  assert.equal(placeTip({ r: box(400, 100), w, h, vw, vh, align: 'end' }).left, 300);
  // 'top' puts it over the element.
  assert.equal(placeTip({ r: box(400, 100), w, h, vw, vh, up: true }).top, 66);
  // No room under it: over it. No room over it: under it.
  assert.equal(placeTip({ r: box(400, 550), w, h, vw, vh }).top, 516);
  assert.equal(placeTip({ r: box(400, 10), w, h, vw, vh, up: true }).top, 54);
  // Near a side of the window it moves in, a gap from the edge.
  assert.equal(placeTip({ r: box(950, 100, 40), w, h, vw, vh }).left, 796);
  assert.equal(placeTip({ r: box(0, 100, 20), w, h, vw, vh }).left, 4);
  // No room on either side: the side with more room, still inside the window.
  const tall = placeTip({ r: box(400, 20, 100, 560), w, h, vw, vh: 600 });
  assert.ok(tall.top >= 4 && tall.top + h <= 596);
  assert.equal(placeTip({ r: box(400, 10, 100, 560), w, h, vw, vh: 600 }).top, 566);
});

// A tip does not cover its control's field: a label's tip over a box under it goes over the label (B2-22, A2-15).
test('placeTip keeps the tip off the field', () => {
  const vw = 1000,
    vh = 600,
    w = 200,
    h = 30;
  const box = (left, top, width = 100, height = 40) => ({ left, top, width, height, right: left + width, bottom: top + height });
  // A label at y 100 to 120 with its box under it at y 124 to 156: the tip goes over the label.
  const label = box(400, 100, 100, 20),
    field = box(400, 124, 300, 32);
  assert.equal(placeTip({ r: label, w, h, vw, vh, avoid: field }).top, 66);
  // 'top' over a field that is over the control: the tip goes under the control.
  assert.equal(placeTip({ r: box(400, 200, 100, 20), w, h, vw, vh, up: true, avoid: box(400, 160, 300, 36) }).top, 224);
  // A field to the side, clear of the tip: the tip keeps its own side.
  assert.equal(placeTip({ r: label, w, h, vw, vh, avoid: box(800, 124, 100, 32) }).top, 124);
  // No room over the label: the tip covers the field and stays in the window.
  assert.equal(placeTip({ r: box(400, 10, 100, 20), w, h, vw, vh, avoid: box(400, 34, 300, 32) }).top, 34);
  // Fields on both sides: its own side.
  assert.equal(placeTip({ r: label, w, h, vw, vh, avoid: box(400, 40, 300, 200) }).top, 124);
  // A Find box with a toolbar row and then its list under it (data-sode-tip-avoid): a two-line tip goes over the box.
  assert.equal(placeTip({ r: box(400, 200, 300, 32), w, h: 52, vw, vh, avoid: box(400, 270, 300, 300) }).top, 144);
});
