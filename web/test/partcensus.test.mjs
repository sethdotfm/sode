// Size census of the two Sode-owned parts (ADR 0015; audit/spec.md, Phase 3). The chip's radius, rim and height come
// from sodeparts.css, and so does the size of the level swatch. A rule in another web/*.css file that sets them on a chip or a swatch
// fails, unless a row below names it with its reason. A chip is any element whose class list has sode-chip in web/*.js,
// so its other sode classes count as the chip too.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';

const web = join(dirname(fileURLToPath(import.meta.url)), '..');
const read = (f) => readFileSync(join(web, f), 'utf8');
const PARTS = 'sodeparts.css';

// The sode classes that share a class string with sode-chip in web/*.js; template parts (${…}) are left out.
const chipClasses = new Set(['sode-chip']);
for (const f of readdirSync(web).filter((f) => f.endsWith('.js')))
  for (const m of read(f).matchAll(/'([^'\n]*)'|"([^"\n]*)"|`([^`\n]*)`/g)) {
    const t = (m[1] ?? m[2] ?? m[3]).split(/[\s'"]+/);
    if (t.includes('sode-chip')) for (const c of t) if (/^sode[-_][\w-]+$/.test(c) && !/^sode-chip--/.test(c)) chipClasses.add(c);
  }
// levelbox.js puts these on every swatch, and only on a swatch.
const levelClasses = ['sode-level', 'sode__slot', 'sode__lpick', 'sode__pick'];

// Rules as [file, selector, declarations], comments left out; a rule inside @media is read as its own rule.
const rules = readdirSync(web)
  .filter((f) => f.endsWith('.css'))
  .flatMap((f) =>
    [
      ...read(f)
        .replace(/\/\*[\s\S]*?\*\//g, '')
        .matchAll(/([^{}]+)\{([^{}]*)\}/g),
    ].map((m) => [f, m[1].trim(), [...m[2].matchAll(/(?:^|;)\s*([-\w]+)\s*:\s*([^;]*)/g)].map((d) => [d[1], d[2].trim()])]),
  );
// The compound a selector styles: its last one, with :has(…) and :not(…) taken out, as they look at other elements.
const target = (sel) =>
  sel
    .replace(/:(has|not|where|is)\((?:[^()]|\([^()]*\))*\)/g, '')
    .trim()
    .split(/\s*[>+~]\s*|\s+/)
    .pop();
// Splits a selector list at top-level commas, so a comma inside :is(…) stays.
const selectors = (list) => {
  const out = [''];
  let depth = 0;
  for (const c of list) {
    if (c === '(' || c === '[') depth++;
    if (c === ')' || c === ']') depth--;
    if (c === ',' && !depth) out.push('');
    else out[out.length - 1] += c;
  }
  return out.map((x) => x.trim());
};
const hasClass = (compound, list) => [...list].some((c) => new RegExp(`\\.${c}(?![\\w-])`).test(compound));
// Each [file, selector, property] in other files that sets one of props on an element with one of list.
const setOn = (list, props) =>
  rules
    .filter(([f]) => f !== PARTS)
    .flatMap(([f, sel, decls]) =>
      selectors(sel)
        .filter((s) => hasClass(target(s), list))
        .flatMap((s) => decls.filter(([p, v]) => props(p, v)).map(([p]) => `${f} ${s.trim()} ${p}`)),
    );

// Height, rim and radius. A padding shorthand counts only when its first value (top and bottom) is not 0.
const CHIP_PROPS = (p, v) =>
  /^((min-|max-)?(height|block-size)|line-height|padding-(block|top|bottom)[\w-]*|border[\w-]*|box-shadow|--sode-chip-h)$/.test(p) ||
  (p === 'padding' && !/^0(\s|$)/.test(v));
const CHIP_ALLOW = {
  'gridpopup.css .sode-gridpop__band .sode-gridpop__act:not(.bl-btn--lg) height':
    "the Grid popup's staged count chip is as high as the band's buttons beside it",
  'history.css .sode__presets .sode__set min-height': 'a preset chip is pressed live, so it is as high as a button',
  'history.css :where(:root:not([data-layout="phone"]) #patch-view) :is(.sode__presets, .sode__sets-bar) .sode__set min-height':
    'on the desktop patch page the preset and filter set chips are as high as the action buttons beside them',
  'log.css [data-bl-layout="phone"] .sode-log__chip min-height': 'a /log filter chip on the phone is a touch target, as high as a control',
  'paneldirectory.css [data-bl-layout="phone"] .sode-pchips > .sode-chip min-height':
    'a panel filter chip on the phone is a touch target, as high as a control',
};
test('only sodeparts.css sets the height, rim and radius of a chip, but for CHIP_ALLOW', () => {
  assert.ok(chipClasses.size > 10, `found ${chipClasses.size} chip classes`);
  assert.deepEqual(setOn(chipClasses, CHIP_PROPS), Object.keys(CHIP_ALLOW));
});

// Size, ink and fill of a swatch; --sode-level-size is the one way to give a place another size.
const LEVEL_PROPS = (p) =>
  /^((min-|max-)?(width|height|inline-size|block-size)|padding[\w-]*|font[\w-]*|line-height|background[\w-]*|border[\w-]*|color)$/.test(p);
const LEVEL_ALLOW = {
  'base.css .sode__picker .sode__levels--odd > .sode__pick:first-child height': 'the tall cell of an odd level count (0 or V), two rows high (O2)',
  'base.css .sode__bar--odd > .sode__slot:first-child height': 'the tall cell of an odd level count in a level bar (O2)',
  'base.css .sode__last--bar .sode-level min-width': 'the marks of the Last chip of Levels share the width of the chip',
  'desktop.css .sode__group--levels .sode__lpick min-width':
    'a main page pick gets narrower than the swatch, down to 1.5rem, so the picks fit under the Levels box',
  'desktop.css .sode__picker .sode__levels--odd > .sode__lpick:first-child height': 'the tall cell of an odd level count (O2)',
  'mobile.css .sode-m__picks .sode__lpick min-width': 'a phone pick is a touch target as wide as its column',
  'mobile.css .sode-m__picks .sode__lpick width': 'a phone pick is a touch target as wide as its column',
  'routers.css .sode__rchips .sode__slot min-width': 'a router level chip is as wide as the widest label of its row, so the columns line up',
  'routers.css .sode__rchips .sode__slot padding': 'a router level chip is as wide as the widest label of its row, so the columns line up',
  'routers.css .sode__rchips .sode__slot width': 'a router level chip is as wide as the widest label of its row, so the columns line up',
};
test('only sodeparts.css sets the size, fill and ink of a level swatch, but for LEVEL_ALLOW', () => {
  assert.deepEqual(setOn(levelClasses, LEVEL_PROPS), Object.keys(LEVEL_ALLOW));
});

// The places that give the swatch another size: each is a container, and its size is a kit length.
const SIZE_ALLOW = {
  'base.css .sode-preview__levels':
    'a route in a take Confirm, the Save as preset dialog or a preset: small swatches in even rows, the History strip size (owner, 2026-12-22)',
  'base.css .sode__last--bar > .sode__bar.sode__bar': 'the Last chip of Levels: thin marks with no number along the bottom edge (owner, 2026-12-22)',
  'gridpanel.css .sode-gridpanel__levels': 'the Grid panel picks, two rows as high as Take beside them',
  'history.css .sode__hist-bar .sode__bar':
    'a History level strip: two rows one control high with no side room (--sode-level-pad), and at a narrow width a small mark with no number',
  'log.css .sode-log__table': "a Communication Log row is the kit's compact row: the swatch keeps a space above and below it",
  'mobile.css .sode-m__picks': 'a phone pick is a touch target, as high as a control',
  'mobile.css [data-short] .sode-m__picks': 'with the keyboard up on a small phone the picks are lower, so the first row shows',
  'mobile.css [data-short="tight"] .sode-m__picks': 'at the largest Scale there, lower again, so the second row shows in part and the rest plainly scrolls',
};
test('one swatch size in sodeparts.css; another only on a SIZE_ALLOW container', () => {
  const sets = rules.filter(([, , d]) => d.some(([p]) => p === '--sode-level-size'));
  assert.deepEqual(
    sets.filter(([f]) => f === PARTS).map(([, s]) => s),
    [':root,\n[data-density]'],
  );
  const other = sets.filter(([f]) => f !== PARTS);
  assert.deepEqual(
    other.map(([f, s]) => `${f} ${s}`),
    Object.keys(SIZE_ALLOW),
  );
  for (const [f, s] of other) assert.ok(!hasClass(target(s), levelClasses), `${f} ${s} sizes a swatch, not a container`);
});

// --sode-chip-h is the chip's one height: only sodeparts.css sets it, for sode-chip--sm and a chip in a chip.
test('only sodeparts.css sets --sode-chip-h', () => {
  const sets = rules.filter(([, , d]) => d.some(([p]) => p === '--sode-chip-h')).map(([f, s]) => `${f} ${s}`);
  assert.deepEqual(sets, [`${PARTS} .sode-chip--sm`, `${PARTS} .sode-chip .sode-chip`]);
});
