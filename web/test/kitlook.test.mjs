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

// content "" or none makes or drops a box: layout. A border or outline of 0 or none is a look. It takes away the edge of
// a kit part, so it fails as a border does.
const isBox = (prop, val) => prop === 'content' && /^(""|''|none)$/.test(val);

// A custom property is layout when its value has only lengths, numbers, layout keywords and calc() or its kin. The kit's
// size, space, edge width and stacking tokens and Sode's own custom properties are layout too, in a value. A color, font,
// radius, shadow or time fails. Sode never sets a kit token (--bl-*): that changes every kit part that reads it.
const LAYOUT_FN = new Set(['calc', 'min', 'max', 'clamp', 'round', 'var', 'repeat', 'minmax', 'fit-content', 'down', 'up', 'nearest', 'to-zero']);
const LAYOUT_WORD = new Set(
  'auto none min-content max-content span subgrid auto-fill auto-fit hidden visible block inline flex grid contents inline-flex inline-block inline-grid start end center stretch'.split(
    ' ',
  ),
);
const LAYOUT_TOKEN =
  /^--(sode-[\w-]+|bl-(space-\d+|control-h(-sm|-lg)?|z-[\w-]+|row-h|toolbar-h|target-min|scroll-(w|inset)(-lg)?|page-min-w|rolebar-w|menu-max-[hw]|overlay-margin|tip-max-w|drawer-w(-wide)?|field-min-w|(state-)?border-w|accent-bar-w))$/;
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
  if (d.prop.startsWith('--bl-')) return true;
  if (d.prop.startsWith('--')) return !layoutValue(d.val);
  if (isBox(d.prop, d.val)) return false;
  return !LAYOUT.test(d.prop);
}

// The kept looks. Each entry is a family of Sode selectors that the kit has no part for. It gives its reason and the
// KIT-FEEDBACK.md entry or owner decision. Keep the list short; a new entry needs the owner.
// The "main page composer" family (ADR 0014, "The main page composer is Sode's own size") lists its entries. Each one
// comes in with the CSS that uses it, because an entry that exempts nothing fails below.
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
    name: 'Staged badge',
    file: /^base\.css$/,
    sel: /^\.sode-badge--staged$/,
    prop: /^(background|border-color|color)$/,
    why: 'A staged destination is orange (--bl-view, decision G8); the kit has no badge tone for it (tones.js)',
    ref: 'KIT-FEEDBACK.md: no class for a staged destination; docs/color-roles.md, Viewed or staged destination',
  },
  {
    sel: /sode__stepframe/,
    why: 'Step in is an override in force over the whole window; the kit frame has no override state',
    ref: 'KIT-FEEDBACK.md: Window state on the outermost element',
  },
  {
    sel: /sode__colorpick-under/,
    prop: /^opacity$/,
    why: "Level colors: the browser's color input is under its palette button and has no look of its own, so its picker opens at the button",
    ref: 'KIT-FEEDBACK.md: No color field',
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
    name: 'Grid panel routing marks',
    file: /^gridpanel\.css$/,
    sel: /sode-gridpanel__(pie|stage|ring|line|cursor)\b|^\.sode-gridpanel__scroll:focus, \.sode-gridpanel__field :focus-visible$|\[data-(s|on|staged-row|staged-col|n|skip|tie-via|hit|target|cue|over)[\]=]|sode-gridpanel-hit|^\.sode-panel__grid\.sode-gridpanel$/,
    prop: /^(animation|background(-color|-image|-position|-repeat|-size)?|border|clip-path|color|content|font-(family|size|weight)|letter-spacing|line-height|mask|opacity|outline(-color|-offset)?|scale|stroke(-linecap|-width)?|--sode-mark)$/,
    why: "Routing marks on a Grid panel's crosspoints and names: the routed level pie and the routed tint under it, the staged ring and its row and column bands, a route left out, a press preview's numbers and Skip, Via, the Drawn line, the cursor ring and a Find hit (the cursor ring is the Grid's focus mark, so a clicked crosspoint gets no second ring). The kit has no state for a routed, staged or previewed crosspoint",
    ref: 'KIT-FEEDBACK.md: Routed source class; no class for a staged destination or a routed mark',
  },
  {
    name: 'Grid popup preset marks',
    file: /^gridpopup\.css$/,
    sel: /\[data-mark\]/,
    prop: /^(background-color|box-shadow|color|outline(-offset)?)$/,
    why: 'The Grid popup marks the routes already in a preset with the accent; the kit has no mark for an item in a list',
    ref: 'KIT-FEEDBACK.md: No cursor row and no selected row outside bl-table',
  },
  {
    name: 'Buttons panel cell states',
    file: /^panels\.css$/,
    sel: /^\.sode-panel__cell\[data-(s|v|result)=|^\.sode-panel__grid:has\(\[data-s=|^\.sode-panel__replaced$|sode-panel-pulse/,
    prop: /^(animation|background-color|box-shadow|color|opacity|outline(-offset)?|text-decoration)$/,
    why: "A Buttons panel's cell states (docs/color-roles.md, Panels): the viewed destination, the routed source, a staged route's pulse and ring, a Result ring and a source that a staged route replaces. A panel is an input device and keeps its color (O3). The kit has no state for a routed or staged cell",
    ref: 'KIT-FEEDBACK.md: Routed source class; no class for a staged destination or a routed mark',
  },
  {
    sel: /\[data-found\]/,
    why: 'Find matches on the Grid bars; the kit has a selected row only in bl-table',
    ref: 'KIT-FEEDBACK.md: No cursor row and no selected row outside bl-table',
  },
  {
    sel: /sode-panel__take--armed|\[data-sode-guard/,
    why: "A panel's armed Take and its lockout guard the second press, as the churning-letter confirm guards a Take on the main page",
    ref: 'KIT-FEEDBACK.md: Churning-letter confirm in place of guard.js for Takes',
  },
  {
    sel: /sode-[\w-]+__(art(-a|-mask)?|lib-img)\b/,
    prop: /^(mask(-[a-z]+)?|object-fit|background-color|opacity)$/,
    why: "A panel's artwork: an uploaded SVG is a mask in the text color, as a kit icon is, an image fits its box, and art behind a caption is dimmed so the cell's state color reads",
    ref: 'KIT-FEEDBACK.md: Uploaded artwork in the text color',
  },
  {
    sel: /sode-panel__(grid|cell|take|text|staged|art-b)\b|sode-ed__(text|sq)\b/,
    prop: /^font-size$/,
    why: "A Buttons panel's text follows the panel's and the cell's Font size settings and grows with the cell (cqi), as a wall panel must read from afar. The kit's type scale is fixed",
    ref: 'KIT-FEEDBACK.md: Text that grows with its cell',
  },
  {
    sel: /\.sode-(find__row|rlist__row|edge__row|pages__row)\b.*(\.is-|\[data-(selected|dragged)\]|\[aria-selected|:hover)|\.sode-edge__add\[data-off\]|\.sode-grip\.is-off|sode-ed__grip|\.sode-ed__sq\[aria-selected/,
    why: "The panel editor's lists, Pages and grid: the highlighted, picked and selected rows, the selected squares, a list that is off, a dragged row, its drop line and the fill grip. The kit marks a selected row only in bl-table, has no selected look for a button, and has no drag and drop",
    ref: 'KIT-FEEDBACK.md: No cursor row and no selected row outside bl-table; No drag and drop marks',
  },
  {
    sel: /:root:not\(\[data-layout="phone"\]\) \.sode-gridpanel__msg \.bl-alert$/,
    prop: /^line-height$/,
    why: "The Grid panel's message box is two band lines high and holds a three-line alert and its buttons. At the body's line height the third line pushes the buttons out of the box",
    ref: 'KIT-FEEDBACK.md: Alert in a box of fixed height needs a tight line',
  },
  {
    sel: /\.sode-live__row > \.sode-live__drawer$/,
    prop: /^transition$/,
    why: "The Live Editor's list drawer sits beside a running Grid, so each frame of the kit drawer's width transition would lay the Grid out again (speed)",
    ref: 'KIT-FEEDBACK.md: A drawer in the flow',
  },
  {
    sel: /sode-ov__(thumb|tile|k-)/,
    why: "A panel's picture in the /panels list and its page: a small drawing of its cells or its Grid by kind. The kit has no small drawing of a layout",
    ref: 'KIT-FEEDBACK.md: No small picture of a panel',
  },
  {
    sel: /sode-gridpanel__(corner|top|side)\b/,
    prop: /^background$/,
    why: 'The sticky name bars and corner of the Grid sit over the scrolled crosspoints, so they need the page fill',
    ref: 'llms.txt: Table, fixed-height scroll',
  },
  {
    sel: /\.sode__boxes \.bl-input\.sode__input\b|\.bl-btn\.sode__patch\b/,
    prop: /^font-size$/,
    why: 'The main page composer: large text in the Source, Destination and Levels boxes and on Take, so the page shows where to start',
    ref: "KIT-FEEDBACK.md: No large field for a main entry box; ADR 0014, The main page composer is Sode's own size",
  },
  {
    sel: /\.sode__mark\b/,
    why: 'The main page composer: the large "Sode" title over the boxes',
    ref: "ADR 0014, The main page composer is Sode's own size",
  },
  {
    sel: /\.sode__boxes \.bl-input\.sode__input\b/,
    prop: /^border-color$/,
    why: "The main page composer: the bright resting edge of the three boxes. Focus and the valid and invalid edges stay the kit's",
    ref: 'KIT-FEEDBACK.md: Control edge and outline button are too dim',
  },
  {
    sel: /\.sode__boxes \.sode__box--(src|dst|levels) \.bl-input\.sode__input\b/,
    prop: /^background-(image|position|repeat|size)$/,
    why: 'The main page composer: the role strip inside the border of the three boxes (its image, place and size), so the border and the focus ring go all the way round',
    ref: 'KIT-FEEDBACK.md: The role bar squares the corners of an input',
  },
  {
    sel: /^(button)?\.sode-level(__mark)?\b/,
    prop: /^(appearance|background|border|color|font-family|font-size|font-variant-numeric|font-weight|line-height)$/,
    why: "sode-level, the one level swatch: square, flat, no rim, filled in the level's color from the Level colors setting (the color the Grid's routed pie reads) when on and a stripe when off, its number in black or white ink by contrast",
    ref: 'ADR 0015, Sode owns two visual parts (O2); KIT-FEEDBACK.md: No level button, and no ink token for text on a signal color',
  },
  {
    sel: /^\.sode-chip(--(sm|src|dst|tie|staged)|\[aria-selected="true"\])?$/,
    prop: /^(background-color|border(-left|-color|-radius)?|box-shadow|font-(family|size|weight)|letter-spacing|line-height)$/,
    why: 'The Sode chip (sodeparts.css): one chip look with 8px corners, a dark rim, the base fill and a role bar; the kit chip is a pill with no role bar',
    ref: 'ADR 0015 (O1, G6); KIT-FEEDBACK.md: No chip with a role bar',
  },
  {
    sel: /^:root$/,
    prop: /^--bl-font-num$/,
    why: 'Sans digits: llms.txt names this one token for an app to set',
    ref: 'llms.txt Rules: --bl-font-num',
  },
  // Last, so it takes no declaration from an entry above.
  {
    name: 'Grid field (O5)',
    file: /^(gridpanel|gridpopup)\.css$/,
    sel: /\.sode-gridpanel__(field|body|xp|src|dst|held|prot|other)\b|\.sode-gridpanel__name > \.sode-panels__title$|\.sode-gridpanel__label--src$/,
    prop: /^(--sode-(line|patch-field)|background(-color|-image|-position|-repeat|-size)?|border|box-shadow|color|font-size|font-weight|letter-spacing|line-height|writing-mode)$/,
    why: "The Grid panel's patch field: a sunken field with a crosshair at each crosspoint, bare crosspoints, the grey protected band, flat name bars with a role bar on the edge, picks and picked washes, the orange Staged word, the Sources word up the corner and the larger page title. In the Grid popup the names have the role bar only (G1). The kit has no patch field",
    ref: 'audit/spec.md O5, G1, G8; KIT-FEEDBACK.md: Routed source class',
  },
];
export const allowOf = (d) =>
  ALLOW.find((a) => a.sel.test(`${d.at} ${d.sel}`.trim()) && (!a.prop || a.prop.test(d.prop)) && (!a.file || a.file.test(d.file ?? '')));

const css = readdirSync(web)
  .filter((f) => f.endsWith('.css'))
  .sort()
  .map((f) => [f, declarations(readFileSync(join(web, f), 'utf8')).map((d) => ({ ...d, file: f }))]);

// Every file in web/*.css, a new one too, has no declaration that is not layout outside ALLOW.
test('Sode CSS sets only layout: no other declaration outside ALLOW', () => {
  const bad = css.flatMap(([f, ds]) => ds.filter((d) => failing(d) && !allowOf(d)).map((d) => `${f}:${d.line} ${d.sel} { ${d.prop}: ${d.val} }`));
  assert.deepEqual(bad, [], 'A look in Sode CSS: use the kit part in the markup, or ask the owner for an ALLOW entry.');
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
  assert.equal(one('content', '""'), false);
  // A reset takes away a kit part's edge: a look.
  assert.equal(one('border', '0'), true);
  assert.equal(one('border-top', '0'), true);
  assert.equal(one('outline', 'none'), true);
  // Sode never sets a kit token, but reads the edge widths as lengths.
  assert.equal(one('--bl-accent-bar-w', '4px'), true);
  assert.equal(one('--bl-border-w', '1px'), true);
  assert.equal(one('--bl-font-num', 'var(--bl-font)', ':root'), true);
  assert.equal(one('--sode-w', 'calc(var(--bl-accent-bar-w) + var(--bl-border-w) * 2)'), false);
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
