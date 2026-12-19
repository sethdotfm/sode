// Census of kit and Sode parts in web/*.html and web/*.js (audit/spec.md, Phase 3; ADR 0015). Each allow map gives the
// exact count per file and its reason. A new use fails until its row says why. A row that no longer matches fails too. bl-btn--commit and bl-btn--ok have their own census in buttonroles.test.mjs.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';

const web = join(dirname(fileURLToPath(import.meta.url)), '..');
const files = readdirSync(web).filter((f) => /\.(js|html)$/.test(f));
const src = new Map(files.map((f) => [f, readFileSync(join(web, f), 'utf8')]));
const lines = (f) =>
  src
    .get(f)
    .split('\n')
    .filter((l) => !/^\s*(\/\/|<!--|\*)/.test(l));
// Lines per file that match re.
const census = (re, only = () => true) => {
  const out = {};
  for (const f of files.filter(only)) {
    const n = lines(f).filter((l) => re.test(l)).length;
    if (n) out[f] = n;
  }
  return out;
};
const counts = (allow) => Object.fromEntries(Object.entries(allow).map(([f, r]) => [f, r.n]));
const reasons = (allow) => {
  for (const [f, r] of Object.entries(allow)) assert.ok(r.why?.length > 10, `${f} has no reason`);
};
// The string literals of a file, comments left out.
const literals = (f) => lines(f).flatMap((l) => [...l.matchAll(/'([^'\n]*)'|"([^"\n]*)"|`([^`\n]*)`/g)].map((m) => m[1] ?? m[2] ?? m[3]));
const tokens = (s) => s.split(/\s+/).filter(Boolean);

// The kit's chip has no role bar (ADR 0015): every chip is sode-chip. Its remove button is the kit's.
const CHIP_REMOVE = {
  'desktop.js': { n: 1, why: "the x of a chosen destination chip under the Destination box, the kit's chip remove" },
  'editorfixed.js': { n: 1, why: "the x of a fixed destination chip in the panel editor, the kit's chip remove" },
  'searchbox.js': { n: 1, why: "the x of a picked chip in a History search box, the kit's chip remove" },
};
test('no kit chip; its remove button only in a sode-chip, in CHIP_REMOVE', () => {
  assert.deepEqual(census(/(?<![\w-])bl-chip(?![\w-])/), {});
  assert.deepEqual(census(/(?<![\w-])bl-chip__remove(?![\w-])/), counts(CHIP_REMOVE));
  reasons(CHIP_REMOVE);
});

// A crosspoint fill shows identity, and identity is a fill only on panel pages (O3).
const XPT = {
  'panelview.js': { n: 3, why: 'the source, destination and Protect looks of a Buttons panel cell (a panel page keeps its color)' },
  'editorview.js': { n: 2, why: "the panel editor's picture of a source and a destination cell" },
  'tiepicker.js': { n: 1, why: "the Tie line picker's held row (the kit's locked look); the chosen row has no fill (O3)" },
};
test('the kit crosspoint (bl-xpt) only where XPT says why', () => {
  assert.deepEqual(census(/(?<![\w-])bl-xpt(?![\w])/), counts(XPT));
  reasons(XPT);
});

// Every level swatch is sode-level, built in levelbox.js (ADR 0015).
test('no kit level swatch, and sode-level only from levelbox.js', () => {
  assert.deepEqual(census(/(?<![\w-])bl-level(?![\w])/), {});
  assert.deepEqual(census(/(?<![\w-])sode-level(?![\w-])/), { 'levelbox.js': 1 });
  assert.deepEqual(census(/--sode-c['"]/), { 'levelbox.js': 1 });
});

// A level color comes from levels.js (levelStyle), so the Level colors setting reaches every place.
const SIGNAL = {
  'levels.js': { n: 1, why: 'levelStyle, the one source of a level color: the kit signal color when the setting is empty' },
  'settingsform.js': { n: 1, why: 'reads the kit signal color of a position, to show the default in the Level colors box' },
};
test('a kit signal color is read only where SIGNAL says why', () => {
  assert.deepEqual(census(/--bl-signal-/), counts(SIGNAL));
  reasons(SIGNAL);
});

// A route end is a sode-chip with its role bar: the route end class (sode__end) and each role modifier sit beside
// sode-chip. A modifier added later (sode__end--before) goes on a chip that endShow or endButton made. The rows below
// keep a role modifier apart from sode-chip in a map or a toggle, and add it to a sode-chip.
const ROLE_APART = {
  'routes.js': { n: 2, why: 'CHIP, the role of endShow and endButton, which are sode-chip' },
  'plans.js': { n: 2, why: 'LAST_ROLE, the role of the Last and Next chip, which is sode-chip' },
  'gridpopup.js': { n: 1, why: 'a staged destination end from endButton (a sode-chip) gets the staged bar' },
  'gridpanelnote.js': { n: 1, why: 'the note chip beside Take (a sode-chip) gets the staged bar while it counts staged routes' },
};
test('route ends only through sode-chip', () => {
  const apart = {};
  for (const f of files)
    for (const s of literals(f)) {
      const t = tokens(s);
      if (t.includes('sode__end')) assert.ok(t.includes('sode-chip'), `${f}: route end "${s}" is not a sode-chip`);
      if (/sode-chip--(src|dst|tie|staged)/.test(s) && !t.includes('sode-chip')) apart[f] = (apart[f] || 0) + 1;
    }
  assert.deepEqual(apart, counts(ROLE_APART));
  reasons(ROLE_APART);
});

// Sode's tooltip is data-sode-tip (setTip, tooltip.js). A native title looks and times differently and shows on a
// disabled button. tooltip.js gives way to a title, so a cut text with a title shows the native tip. The rows below
// keep a native title, each with its reason.
const TITLE = {
  'history.js': { n: 2, why: 'the reason of a History status (the error, or what an External row is), also its accessible description' },
  'mobile.js': { n: 2, why: 'the phone header: the full server state and router name of a cut line, also its accessible description' },
  'searchbox.js': { n: 1, why: 'the error of a filter expression on its History search box, also its accessible description' },
  'routerdetailrules.js': { n: 1, why: 'not a native title: the error of the Title field in the field error map' },
  'panelslist.js': { n: 2, why: 'the full name and line of a cut panel row on /panels (a panel page)' },
};
test('a native title only where TITLE says why', () => {
  const found = {};
  for (const f of files) {
    const s = src.get(f);
    const html = f.endsWith('.html') ? (s.replace(/<title>/g, '').match(/\stitle=/g) || []).length : 0;
    const set = lines(f).filter((l) => /(?<!document)\.title\s*=[^=]|setAttribute\(\s*['"]title['"]/.test(l)).length;
    const props = [...s.matchAll(/\bel\(\s*['"`][a-z0-9-]+['"`]\s*,\s*\{(?:[^{}]|\{[^{}]*\})*?\btitle\s*:/g)].length;
    if (html + set + props) found[f] = html + set + props;
  }
  assert.deepEqual(found, counts(TITLE));
  reasons(TITLE);
});

// A dialog's width is one kit size class (base.css, "Dialog widths"). The rows below are not a centred dialog of a
// kit width, and size their box in Sode CSS.
const SIZE = /^bl-modal--(xs|sm|md|lg|fit)$/;
const UNSIZED = {
  'index.html': { n: 1, why: "the phone's bottom sheet spans the screen (mobile.css .sode-m__sheet)" },
  'gridpopup.js': { n: 1, why: 'the Grid popup fills the window but for a margin (gridpopup.css)' },
  'lock.js': { n: 1, why: "the Lock's pad box sits on the full-page Lock, not on a scrim (lock.css)" },
  'palette.js': { n: 1, why: 'the Palette is wider than bl-modal--lg, in step with the window (palette.css)' },
  'tiepicker.js': { n: 1, why: 'the Tie line picker and its confirm page are one large box (tiepicker.css)' },
  'tieconfirm.js': { n: 1, why: 'the tie confirm page has the size of the Tie line picker (tiepicker.css)' },
  'users.js': { n: 1, why: 'Manage users is wider than bl-modal--lg, so a user row does not wrap (lock.css)' },
};
// The text of the call that starts at open (its "("), strings and nested brackets included.
const callText = (s, open) => {
  let depth = 0;
  let q = null;
  for (let i = open; i < s.length; i++) {
    const c = s[i];
    if (q) {
      if (c === '\\') i++;
      else if (c === q) q = null;
    } else if (`'"\``.includes(c)) q = c;
    else if ('([{'.includes(c)) depth++;
    else if (')]}'.includes(c) && --depth === 0) return s.slice(open, i + 1);
  }
  return s.slice(open);
};
test('each bl-modal has one kit size class, or an UNSIZED row', () => {
  const sizes = [];
  for (const f of files) {
    if (f === 'modal.js') continue; // the scaffold: its size comes in cls from each modal() and question() call
    for (const s of literals(f)) if (tokens(s).includes('bl-modal')) sizes.push([f, tokens(s).filter((c) => SIZE.test(c)).length]);
    for (const m of src.get(f).matchAll(/\b(modal|question)\(\{/g)) {
      const cls = callText(src.get(f), m.index + m[1].length).match(/\bcls:\s*(['"`])([^'"`]*)\1/);
      sizes.push([f, cls ? tokens(cls[2]).filter((c) => SIZE.test(c)).length : 0]);
    }
  }
  assert.ok(sizes.length > 30, `found ${sizes.length} dialogs`);
  assert.deepEqual(
    sizes.filter(([, n]) => n > 1),
    [],
  );
  const none = {};
  for (const [f, n] of sizes) if (!n) none[f] = (none[f] || 0) + 1;
  assert.deepEqual(none, counts(UNSIZED));
  reasons(UNSIZED);
});

// A kit table has its own look; a bl-grid frame round it drew a second one (audit/spec.md, Tables). A fixed-height
// table scrolls in a bl-grid-body with no bl-grid round it.
const GRID = {
  'gridpanelnodes.js': { n: 1, why: "frames the Grid panel's crosspoint field, a div grid with no bl-table" },
};
test('no bl-grid round a bl-table', () => {
  assert.deepEqual(census(/(?<![\w-])bl-grid(?![\w-])/), counts(GRID));
  reasons(GRID);
  for (const f of Object.keys(GRID)) assert.doesNotMatch(src.get(f), /\bbl-table\b/, `${f} has a bl-table`);
});
