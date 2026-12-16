// "Kit wins everywhere" (ADR 0014, 2026-12-16): every control uses the Belay Lab UI part as it is, and Sode CSS
// keeps only layout. This scan reads each declaration in web/*.css and fails a property that is not layout, unless
// an ALLOW entry names its reason. AGENTS.md gives the rule.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';

const web = join(dirname(fileURLToPath(import.meta.url)), '..');

// Layout: where a box goes, how large it is, and what a pointer or text flow does in it. Text flow and pointer
// behaviour (white-space, cursor and the others in the second line) are layout too: they change no color, edge or font.
const LAYOUT = new RegExp(
  '^(display|grid(-[a-z-]+)?|flex(-[a-z-]+)?|gap|row-gap|column-gap|margin(-[a-z-]+)?|padding(-[a-z-]+)?|position|inset(-[a-z-]+)?|' +
    'top|right|bottom|left|(min-|max-)?(width|height|inline-size|block-size)|aspect-ratio|overflow(-[a-z-]+)?|z-index|' +
    'align-[a-z-]+|justify-[a-z-]+|place-[a-z-]+|order|container(-[a-z-]+)?|box-sizing|visibility|pointer-events|' +
    'content-visibility|contain|scrollbar-gutter|resize|' +
    'white-space|text-overflow|text-align|vertical-align|overflow-wrap|word-break|list-style(-type)?|table-layout|direction|unicode-bidi|float|clear|' +
    'cursor|touch-action|user-select|overscroll-behavior(-[xy])?|isolation|scroll-(margin|padding|snap)[a-z-]*)$',
);

// A border or outline of 0 or none takes an edge away: layout, not a look. content "" or none makes or drops a box.
const RESET = /^(border(-(top|right|bottom|left|block|inline)(-(start|end))?)?(-width)?|outline)$/;
const isReset = (prop, val) => (RESET.test(prop) && /^(0|none|0 none|none 0)$/.test(val)) || (prop === 'content' && /^(""|''|none)$/.test(val));

// A custom property is layout when its value has only lengths, numbers, layout keywords and calc() or its kin. The kit's
// size, space and stacking tokens and Sode's own custom properties are layout too. A color, font, radius, shadow or time
// fails.
const LAYOUT_FN = new Set(['calc', 'min', 'max', 'clamp', 'round', 'var', 'repeat', 'minmax', 'fit-content', 'down', 'up', 'nearest', 'to-zero']);
const LAYOUT_WORD = new Set(
  'auto none min-content max-content span subgrid auto-fill auto-fit hidden visible block inline flex grid contents inline-flex inline-block inline-grid start end center stretch'.split(
    ' ',
  ),
);
const LAYOUT_TOKEN =
  /^--(sode-[\w-]+|bl-(space-\d+|control-h(-sm|-lg)?|z-[\w-]+|row-h|toolbar-h|target-min|scroll-(w|inset)(-lg)?|page-min-w|rolebar-w|menu-max-[hw]|overlay-margin|tip-max-w|drawer-w(-wide)?|field-min-w|state-border-w))$/;
const LENGTH = /^-?(\d+\.?\d*|\.\d+)(rem|px|em|%|vw|vh|dvh|svh|lvh|fr|ch|lh|cqi|cqb|cqw|cqh|vmin|vmax)?$/;
const layoutValue = (val) =>
  val
    .replace(/[(),]/g, ' $& ')
    .split(/\s+/)
    .filter((t) => t && !/^[(),*/+-]$/.test(t))
    .every((t) => LAYOUT_FN.has(t) || LENGTH.test(t) || LAYOUT_WORD.has(t) || LAYOUT_TOKEN.test(t));

// Each rule's selector (with its @media or @supports) and declarations. @property and @keyframes blocks are named too.
export function declarations(src) {
  const s = src.replace(/\/\*[\s\S]*?\*\//g, (c) => c.replace(/[^\n]/g, ' '));
  const out = [];
  const stack = [];
  let buf = '';
  let line = 1;
  let start = 1;
  const flush = () => {
    const sel = stack.at(-1);
    for (const d of buf.split(';')) {
      const m = d.match(/^\s*([-\w]+)\s*:([\s\S]*)$/);
      if (m && sel !== undefined) out.push({ sel, at: stack.slice(0, -1).join(' '), prop: m[1], val: m[2].trim().replace(/\s+/g, ' '), line: start });
    }
    buf = '';
  };
  for (const c of s) {
    if (c === '\n') line++;
    if (c === '{') {
      stack.push(buf.trim().replace(/\s+/g, ' '));
      buf = '';
      start = line;
    } else if (c === '}') {
      flush();
      stack.pop();
      start = line;
    } else {
      if (!buf.trim()) start = line;
      buf += c;
    }
  }
  return out;
}

export function failing(d) {
  if (d.sel.startsWith('@property')) return false;
  if (d.prop.startsWith('--')) return !layoutValue(d.val);
  if (isReset(d.prop, d.val)) return false;
  return !LAYOUT.test(d.prop);
}

// The kept looks. Each entry is a family of Sode selectors that the kit has no part for. It gives its reason and the
// KIT-FEEDBACK.md entry or owner decision. Keep the list short; a new entry needs the owner.
export const ALLOW = [
  {
    sel: /bigscroll/,
    why: 'Big scroll bars that always show, drawn by bigscroll.js (owner accessibility rule)',
    ref: 'KIT-FEEDBACK.md: Big scroll bars in Firefox',
  },
  {
    sel: /\.sode__key\b|\.sode__confirm-ok/,
    why: 'The churning-letter confirm and its lockout guard each Take in place of guard.js (owner decision)',
    ref: 'KIT-FEEDBACK.md: Churning-letter confirm in place of guard.js for Takes',
  },
  {
    sel: /sode-alert--routed/,
    why: 'A Take that just succeeded is routed green; the kit has no routed alert',
    ref: 'KIT-FEEDBACK.md: No routed (green) alert',
  },
  {
    sel: /sode__stepframe/,
    why: 'Step in is an override in force over the whole window; the kit frame has no override state',
    ref: 'KIT-FEEDBACK.md: Window state on the outermost element',
  },
  {
    sel: /\.sode__(pick|slot|swatch)\b|sode__colorpick-under/,
    why: 'A level shows its own color (level picks, the level color setting) until a later wave moves them to bl-level',
    ref: 'KIT-FEEDBACK.md: Level role color',
  },
  {
    sel: /sode__banner-bar|sode__toast-timed|sode-countdown|sode-toast-ring/,
    why: 'The time left before a result or toast closes itself; the kit has no countdown',
    ref: 'KIT-FEEDBACK.md: No countdown for a timed close',
  },
  {
    sel: /sode-up__bar/,
    why: 'The uptime graph of a router link (/log, /panels); the kit has no bar graph',
    ref: 'KIT-FEEDBACK.md: No bar graph for link uptime',
  },
  {
    sel: /sode-tiepick__(wire|branch|under|cable|signal|draw|fade)\b|sode-tiepick-(fade|flow|draw)\b|sode-tieconfirm(__wire|-flow)\b|sode-tiepick__choice--(has|change)\b|sode-tiepick__step--focus \.sode-tiepick__choice--on\b/,
    why: 'The Tie line map: the cable through the chosen rows, the dot of each row, the keyboard cursor and the routed or caution bar of a row; the kit has no route map',
    ref: 'KIT-FEEDBACK.md: No route map for tie lines',
  },
  {
    sel: /sode__slide/,
    why: "The phone's slide to take; the kit has no slide control",
    ref: 'KIT-FEEDBACK.md: No slide to confirm',
  },
  {
    sel: /\.sode__(prow--head|trow--head|pgroup-head)\b/,
    prop: /^background$/,
    why: 'A sticky head over a scrolled list needs a fill, or the rows show through it. A later wave moves these Settings lists to bl-grid and bl-table, whose head is sticky',
    ref: 'llms.txt: Table, fixed-height scroll',
  },
  {
    sel: /^\[data-layout="phone"\] :is\(input/,
    prop: /^font-size$/,
    why: 'iOS zooms in when a field under 16px takes focus and does not zoom back out; kit fields on a phone are smaller',
    ref: 'KIT-FEEDBACK.md: Phone fields under 16px make iOS zoom',
  },
  {
    sel: /sode-logo/,
    why: "Sode's logo is a mask in the text color, as a kit icon is",
    ref: 'AGENTS.md: Sode-owned icons (owner decision)',
  },
  {
    sel: /^:root$/,
    prop: /^--bl-font-num$/,
    why: 'Sans digits: llms.txt names this one token for an app to set',
    ref: 'llms.txt Rules: --bl-font-num',
  },
];
export const allowOf = (d) => ALLOW.find((a) => a.sel.test(`${d.at} ${d.sel}`.trim()) && (!a.prop || a.prop.test(d.prop)));

const css = readdirSync(web)
  .filter((f) => f.endsWith('.css'))
  .sort()
  .map((f) => [f, declarations(readFileSync(join(web, f), 'utf8'))]);

// Declarations that are not layout, by file. A wave that strips a file lowers its number; a number never goes up.
// Waves 2 and 3 take every file to 0.
const BASE = {
  'approvalcards.css': 0,
  'bar.css': 0,
  'base.css': 0,
  'desktop.css': 0,
  'exportimport.css': 0,
  'gridpanel.css': 228,
  'gridpanelphone.css': 19,
  'gridpopup.css': 33,
  'history.css': 0,
  'lock.css': 0,
  'log.css': 0,
  'mobile.css': 0,
  'palette.css': 0,
  'panelmon.css': 0,
  'panels.css': 291,
  'routers.css': 0,
  'setup.css': 0,
  'tiepicker.css': 0,
  'touch.css': 0,
};

test('Sode CSS sets only layout: the count of other declarations in each file is its baseline', () => {
  const counts = Object.fromEntries(css.map(([f, ds]) => [f, ds.filter((d) => failing(d) && !allowOf(d)).length]));
  const off = Object.keys({ ...counts, ...BASE }).filter((f) => counts[f] !== BASE[f]);
  assert.deepEqual(
    off.map((f) => `${f}: ${counts[f]} (baseline ${BASE[f]})`),
    [],
    `Counts now: ${JSON.stringify(counts)}. A count above its baseline is a new look in Sode CSS: use the kit part. Below it: lower BASE.`,
  );
});

test('each ALLOW entry exempts something and names its reason', () => {
  const all = css.flatMap(([, ds]) => ds.filter(failing));
  for (const a of ALLOW) {
    assert.ok(a.why && a.ref, String(a.sel));
    assert.ok(
      all.some((d) => allowOf(d) === a),
      `${a.sel} exempts nothing: drop it`,
    );
  }
});

test('the classifier: layout passes, a look fails', () => {
  const one = (prop, val, sel = '.sode-x') => failing({ sel, prop, val });
  assert.equal(one('display', 'grid'), false);
  assert.equal(one('min-height', 'var(--bl-control-h)'), false);
  assert.equal(one('border', '0'), false);
  assert.equal(one('content', '""'), false);
  assert.equal(one('--sode-w', 'calc(var(--bl-space-4) * 2 + 3rem)'), false);
  assert.equal(one('--sode-c', 'var(--bl-accent)'), true);
  assert.equal(one('--sode-ring', '0 0 0 2px red'), true);
  assert.equal(one('color', 'var(--bl-text)'), true);
  assert.equal(one('border', 'var(--bl-border-w) solid var(--bl-edge)'), true);
  assert.equal(one('font-size', 'var(--bl-text-sm)'), true);
  assert.equal(one('transition', 'none'), true);
  assert.equal(one('syntax', '"<number>"', '@property --sode-pull'), false);
});

// Each button is a kit variant: bl-btn, --commit, --ok, --danger, --outline (Cancel), --ghost.
test('no sode-btn-- class in the markup, the scripts or the CSS', () => {
  const hits = readdirSync(web)
    .filter((f) => /\.(html|js|css)$/.test(f))
    .flatMap((f) =>
      readFileSync(join(web, f), 'utf8')
        .split('\n')
        .flatMap((l, i) => (/sode-btn--/.test(l) ? [`${f}:${i + 1}`] : [])),
    );
  assert.deepEqual(hits, []);
});
