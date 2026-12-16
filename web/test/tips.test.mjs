import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import './domstub.mjs';
import { el } from '../core.js';
import { placeTip } from '../tooltip.js';

// A blank data-bl-tip draws an empty bubble on hover (the kit's ::after), so a tip is either words or no attribute.
test('el() leaves out a blank tip', () => {
  const real = globalThis.document;
  globalThis.document = {
    createElement: (tag) => ({
      tag,
      attrs: {},
      setAttribute(k, v) {
        this.attrs[k] = v;
      },
      append() {},
    }),
  };
  try {
    // A tip with words waits for a parent (tiphost.js marks it); a blank tip leaves no mark.
    assert.ok(!('data-sode-tip-wait' in el('label', { tip: '' }).attrs));
    assert.ok(!('data-sode-tip-wait' in el('label', { tip: '  ' }).attrs));
    assert.ok('data-sode-tip-wait' in el('label', { tip: 'Must be unused' }).attrs);
    assert.ok(!('tip' in el('label', { tip: 'Must be unused' }).attrs));
  } finally {
    globalThis.document = real;
  }
});

// The kit puts data-bl-tip on a bl-tip-host wrapper, never on the control (seam probe 5). Only tiphost.js and tooltip.js
// name the attribute in a script. The panel page files wait for their own change (stream 3); drop PANEL then.
test('no data-bl-tip on an element that is not a bl-tip-host', () => {
  const dir = new URL('../', import.meta.url);
  const PANEL = /^(panel|panels|gridpanel|editor|paneleditor)/;
  const hits = [];
  for (const f of readdirSync(dir).filter((f) => /\.(js|html)$/.test(f) && !PANEL.test(f))) {
    const src = readFileSync(new URL(f, dir), 'utf8');
    if (f.endsWith('.html')) {
      for (const [tag] of src.matchAll(/<[a-z][^>]*\sdata-bl-tip=[^>]*>/g))
        if (!/\bclass="[^"]*\bbl-tip-host\b/.test(tag)) hits.push(`${f}: ${tag.slice(0, 80)}`);
    } else if (!['tiphost.js', 'tooltip.js'].includes(f)) {
      src.split('\n').forEach((line, i) => /data-bl-tip|blTip/.test(line) && hits.push(`${f}:${i + 1}: ${line.trim()}`));
    }
  }
  assert.deepEqual(hits, []);
});

test('no page or module sets an empty tip or title', () => {
  const dir = new URL('../', import.meta.url);
  const files = readdirSync(dir).filter((f) => /\.(js|html)$/.test(f));
  const blank = /data-bl-tip=(""|'')|\btitle=(""|'')|blTip\s*=\s*(''|""|``)/;
  const hits = files.flatMap((f) =>
    readFileSync(new URL(f, dir), 'utf8')
      .split('\n')
      .flatMap((line, i) => (blank.test(line) ? [`${f}:${i + 1}: ${line.trim()}`] : [])),
  );
  assert.deepEqual(hits, []);
});

// Every data-bl-tip draws in tooltip.js's fixed tip on the body, so no modal or scroller cuts it off (AB-09).
test('the CSS tip makes no box, and no page draws one of its own', () => {
  const dir = new URL('../', import.meta.url);
  assert.match(readFileSync(new URL('base.css', dir), 'utf8'), /\n\.sode-tip::after \{\n {2}content: none;\n\}/);
  const files = readdirSync(dir).filter((f) => f.endsWith('.css'));
  const draws = files.flatMap((f) =>
    [...readFileSync(new URL(f, dir), 'utf8').matchAll(/([^{}]*(\[data-bl-tip|sode-tip|bl-tip-host)[^{}]*::after[^{}]*)\{([^}]*)\}/g)]
      .filter(([, sel, , body]) => /\bcontent:/.test(body) && !/^\s*\.sode-tip::after\s*$/.test(sel.replace(/\/\*[\s\S]*?\*\//g, '')))
      .map(([, sel]) => `${f}: ${sel.trim()}`),
  );
  assert.deepEqual(draws, []);
});

test('placeTip keeps the tip inside the window', () => {
  const vw = 1000,
    vh = 600,
    w = 200,
    h = 30;
  const box = (left, top, width = 100, height = 40) => ({ left, top, width, height, right: left + width, bottom: top + height });
  // Under the element, centred.
  assert.deepEqual(placeTip({ r: box(400, 100), w, h, vw, vh }), { left: 350, top: 144 });
  // bl-tip--start and bl-tip--end line it up with an edge.
  assert.equal(placeTip({ r: box(400, 100), w, h, vw, vh, align: 'start' }).left, 400);
  assert.equal(placeTip({ r: box(400, 100), w, h, vw, vh, align: 'end' }).left, 300);
  // bl-tip--top puts it over the element.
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
  // bl-tip--top over a field that is over the control: the tip goes under the control.
  assert.equal(placeTip({ r: box(400, 200, 100, 20), w, h, vw, vh, up: true, avoid: box(400, 160, 300, 36) }).top, 224);
  // A field to the side, clear of the tip: the tip keeps its own side.
  assert.equal(placeTip({ r: label, w, h, vw, vh, avoid: box(800, 124, 100, 32) }).top, 124);
  // No room over the label: the tip covers the field and stays in the window.
  assert.equal(placeTip({ r: box(400, 10, 100, 20), w, h, vw, vh, avoid: box(400, 34, 300, 32) }).top, 34);
  // Fields on both sides: its own side.
  assert.equal(placeTip({ r: label, w, h, vw, vh, avoid: box(400, 40, 300, 200) }).top, 124);
});
