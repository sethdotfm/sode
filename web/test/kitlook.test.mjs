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

// The kept looks. Each entry is a family of Sode selectors that the kit has no part for. It names its file, its
// properties and its count of declarations, so a new look in the same selector fails. It gives its reason and the
// KIT-FEEDBACK.md entry, ADR or owner decision. The first entry that matches takes a declaration, so order counts.
// Keep the list short; a new entry needs the owner. When a look goes, lower its max; when the max is 0, drop the entry.
// The "main page composer" family (ADR 0014, "The main page composer is Sode's own size") lists its entries.
export const ALLOW = [
  {
    name: 'Big scroll bars',
    file: /^base\.css$/,
    sel: /bigscroll/,
    prop: /^(scrollbar-width|background(-color)?|border(-width)?)$/,
    max: 7,
    why: 'Big scroll bars that always show, drawn by bigscroll.js (owner accessibility rule)',
    ref: 'KIT-FEEDBACK.md: Big scroll bars in Firefox',
  },
  {
    name: 'Tie picker scroll bars',
    file: /^tiepicker\.css$/,
    sel: /sode-bigscroll--y/,
    prop: /^(opacity|transition)$/,
    max: 4,
    why: "A Tie picker step's big scroll bar shows only while the step is in use, so idle bars do not cut across the map",
    ref: 'KIT-FEEDBACK.md: Big scroll bars in Firefox; No route map for tie lines',
  },
  {
    name: 'Churning-letter confirm',
    file: /^base\.css$/,
    sel: /\.sode__key\b|\.sode__confirm-ok/,
    prop: /^(background|border(-color)?|color|font-(family|size|weight)|line-height)$/,
    max: 16,
    why: 'The churning-letter confirm and its lockout guard each Take in place of guard.js; its key cap sits on the Take button in the colors of the button, swapped (owner decisions)',
    ref: 'KIT-FEEDBACK.md: Churning-letter confirm in place of guard.js for Takes',
  },
  {
    name: 'Staged badge',
    file: /^base\.css$/,
    sel: /^\.sode-badge--staged$/,
    prop: /^(background|border-color|color)$/,
    max: 3,
    why: 'A staged destination is orange (--bl-view, decision G8); the kit has no badge tone for it (tones.js)',
    ref: 'KIT-FEEDBACK.md: no class for a staged destination; docs/color-roles.md, Viewed or staged destination',
  },
  {
    name: 'Step in frame',
    file: /^base\.css$/,
    sel: /^\.sode__stepframe$/,
    prop: /^border$/,
    max: 1,
    why: 'Step in is an override in force over the whole window; the kit frame has no override state',
    ref: 'KIT-FEEDBACK.md: Window state on the outermost element',
  },
  {
    name: 'Level color input',
    file: /^base\.css$/,
    sel: /sode__colorpick-under/,
    prop: /^opacity$/,
    max: 1,
    why: "Level colors: the browser's color input is under its palette button and has no look of its own, so its picker opens at the button",
    ref: 'KIT-FEEDBACK.md: No color field',
  },
  {
    name: 'Countdown',
    file: /^base\.css$/,
    sel: /sode__banner-bar|sode__toast-timed|sode-countdown|sode-toast-ring/,
    prop: /^(animation|background|border|mask|transform(-origin)?|transition|will-change|--toast-left)$/,
    max: 10,
    why: 'The time left before a result or toast closes itself; the kit has no countdown',
    ref: 'KIT-FEEDBACK.md: No countdown for a timed close',
  },
  {
    name: 'Uptime graph',
    file: /^base\.css$/,
    sel: /sode-up__bar/,
    prop: /^(background|border|box-shadow|outline(-offset)?)$/,
    max: 11,
    why: 'The uptime graph of a router link (/log, /panels); the kit has no bar graph',
    ref: 'KIT-FEEDBACK.md: No bar graph for link uptime',
  },
  {
    name: 'Tie line map',
    file: /^tiepicker\.css$/,
    sel: /sode-tiepick__(wire|branch|under|cable|signal|draw|fade)\b|sode-tiepick-(fade|flow|draw)\b|sode-tieconfirm(__wire|-flow)\b|sode-tiepick__choice--(has|change)\b|sode-tiepick__step--focus \.sode-tiepick__choice--on\b/,
    prop: /^(--sode-state-c|animation|background(-image|-position|-repeat|-size)?|border(-block|-color|-style)?|box-shadow|fill|opacity|outline(-offset)?|stroke(-dasharray|-dashoffset|-linecap|-width)?)$/,
    max: 40,
    why: 'The Tie line map: the cable through the chosen rows and the routed or caution bar of a row, kept beside the cursor bar; the kit has no route map',
    ref: 'KIT-FEEDBACK.md: No route map for tie lines',
  },
  {
    name: 'Slide to take',
    file: /^base\.css$/,
    sel: /sode__slide/,
    prop: /^(background|border|color|font-(size|weight)|letter-spacing|text-transform|transition)$/,
    max: 16,
    why: "The phone's slide to take; the kit has no slide control",
    ref: 'KIT-FEEDBACK.md: No slide to confirm',
  },
  {
    name: 'Phone field text',
    file: /^mobile\.css$/,
    sel: /^\[data-layout="phone"\] :is\(input/,
    prop: /^font-size$/,
    max: 1,
    why: 'iOS zooms in when a field under 16px takes focus and does not zoom back out; kit fields on a phone are smaller',
    ref: 'KIT-FEEDBACK.md: Phone fields under 16px make iOS zoom',
  },
  {
    name: 'Sode logo',
    file: /^base\.css$/,
    sel: /^\.sode-logo$/,
    prop: /^(background-color|mask)$/,
    max: 2,
    why: "Sode's logo is a mask in the text color, as a kit icon is",
    ref: 'AGENTS.md: Sode-owned icons (owner decision)',
  },
  {
    name: 'Grid Find hit',
    file: /^gridpanel\.css$/,
    sel: /\[data-hit[\]=]|sode-gridpanel-hit/,
    prop: /^(animation|background|opacity|outline(-color|-offset)?)$/,
    max: 16,
    why: 'A Find hit on a Grid name or crosspoint flashes three times; the kit has no mark for a found item',
    ref: 'KIT-FEEDBACK.md: No cursor row and no selected row outside bl-table',
  },
  {
    name: 'Grid press preview',
    file: /^gridpanel\.css$/,
    sel: /\[data-(n|skip|tie-via|target|cue|over)[\]=]|sode-gridpanel__line\b/,
    prop: /^(background|border|color|content|font-(family|size|weight)|letter-spacing|line-height|outline(-color|-offset)?|stroke(-linecap|-width)?|--sode-mark)$/,
    max: 38,
    why: "A press preview on the Grid: each route's number, Skip, Via, the target and cue rings and the Drawn line, red when the press is over the limit. The kit has no preview mark",
    ref: 'KIT-FEEDBACK.md: no class for a staged destination or a routed mark',
  },
  {
    name: 'Grid cursor',
    file: /^gridpanel\.css$/,
    sel: /sode-gridpanel__cursor\b|^\.sode-gridpanel__scroll:focus, \.sode-gridpanel__field :focus-visible$/,
    prop: /^outline(-offset)?$/,
    max: 3,
    why: "The cursor ring is the Grid's focus mark, so a clicked crosspoint gets no second ring",
    ref: 'KIT-FEEDBACK.md: No cursor row and no selected row outside bl-table',
  },
  {
    name: 'Grid routed and staged marks',
    file: /^gridpanel\.css$/,
    sel: /sode-gridpanel__(pie|stage|ring)\b|\[data-(s|staged-row|staged-col)[\]=]|^\.sode-panel__grid\.sode-gridpanel$/,
    prop: /^(animation|background(-image|-position|-repeat|-size)?|clip-path|mask|outline(-offset)?|scale)$/,
    max: 22,
    why: 'The routed level pie, the pulsing staged ring with its row and column bands, and the dashed ring of a route left out. The kit has no state for a routed or staged crosspoint',
    ref: 'KIT-FEEDBACK.md: Routed source class; no class for a staged destination or a routed mark',
  },
  {
    name: 'Grid popup preset marks',
    file: /^gridpopup\.css$/,
    sel: /\[data-mark\]/,
    prop: /^(background-color|box-shadow|color|outline(-offset)?)$/,
    max: 7,
    why: 'The Grid popup marks the routes already in a preset with the accent; the kit has no mark for an item in a list',
    ref: 'KIT-FEEDBACK.md: No cursor row and no selected row outside bl-table',
  },
  {
    name: 'Buttons panel pulse',
    file: /^panels\.css$/,
    sel: /\.sode-panel__grid:has\(\[data-s=/,
    prop: /^animation$/,
    max: 2,
    why: 'The panel clock (--pulse) that staged cells and the armed Take pulse on; off under reduced motion',
    ref: 'KIT-FEEDBACK.md: no class for a staged destination; Churning-letter confirm in place of guard.js for Takes',
  },
  {
    name: 'Buttons panel cell fills',
    file: /^panels\.css$/,
    sel: /^\.sode-panel__cell:where\(:not\(\.sode-tile\)\)\[data-s=/,
    prop: /^(background-color|box-shadow|color|opacity)$/,
    max: 9,
    why: 'The viewed destination, the routed source and a staged route on a Buttons panel (docs/color-roles.md, Panels). A panel keeps its color (O3)',
    ref: 'KIT-FEEDBACK.md: Routed source class; no class for a staged destination or a routed mark',
  },
  {
    name: 'Buttons panel landed check',
    file: /^panels\.css$/,
    sel: /^\.sode-panel__mark$|^\.sode-panel__cell\[data-landed\] > \.sode-panel__mark$/,
    prop: /^(opacity|stroke-(dasharray|dashoffset|width)|transform|transition)$/,
    max: 10,
    why: 'The check of a change that landed draws itself in the corner of the source and fades after 5 seconds (owner decision, 2026-12-23). The kit motion tokens stop it under reduced motion',
    ref: 'KIT-FEEDBACK.md: No mark for a change that landed',
  },
  {
    name: 'Buttons panel rings',
    file: /^panels\.css$/,
    sel: /^\.sode-panel__cell:where\(:not\(\.sode-tile\)\)\[data-(v|result)=/,
    prop: /^(box-shadow|outline(-offset)?)$/,
    max: 5,
    why: "The ring on the destination that a panel's sources show, and the Result ring after a take. The kit has no ring for a cell",
    ref: 'KIT-FEEDBACK.md: No selected look for a button in a grid of buttons',
  },
  {
    name: 'Grid found bars',
    file: /^gridpanel\.css$/,
    sel: /\[data-found\]/,
    prop: /^(background-color|box-shadow)$/,
    max: 3,
    why: 'Find matches on the Grid bars; the kit has a selected row only in bl-table',
    ref: 'KIT-FEEDBACK.md: No cursor row and no selected row outside bl-table',
  },
  {
    name: 'Grid armed Take',
    file: /^gridpanel\.css$/,
    sel: /sode-panel__take--armed/,
    prop: /^(animation|background-color|box-shadow|color)$/,
    max: 5,
    why: "The Grid's armed Take pulses until the second press, as the churning-letter confirm guards a Take on the main page",
    ref: 'KIT-FEEDBACK.md: Churning-letter confirm in place of guard.js for Takes',
  },
  {
    name: 'Buttons panel armed Take',
    file: /^panels\.css$/,
    sel: /sode-panel__take--armed|\[data-sode-guard/,
    prop: /^(background-color|box-shadow|color|transform(-origin)?|transition)$/,
    max: 9,
    why: "A panel's armed Take and its lockout guard the second press, as the churning-letter confirm guards a Take on the main page",
    ref: 'KIT-FEEDBACK.md: Churning-letter confirm in place of guard.js for Takes',
  },
  {
    name: 'Grid artwork',
    file: /^gridpanel\.css$/,
    sel: /sode-gridpanel__art(-a|-mask)\b/,
    prop: /^(background-color|mask-(position|repeat|size)|object-fit)$/,
    max: 5,
    why: 'An uploaded SVG is a mask in the text color, as a kit icon is, and an image fits its box',
    ref: 'KIT-FEEDBACK.md: Uploaded artwork in the text color',
  },
  {
    name: 'Buttons panel artwork',
    file: /^panels\.css$/,
    sel: /sode-[\w-]+__(art(-a|-mask)?|lib-img)\b/,
    prop: /^(background-color|mask-(position|repeat|size)|object-fit|opacity)$/,
    max: 9,
    why: "A panel's artwork: an uploaded SVG is a mask in the text color, an image fits its box, and art behind a caption is dimmed so the cell's state color reads",
    ref: 'KIT-FEEDBACK.md: Uploaded artwork in the text color',
  },
  {
    name: 'Buttons panel text size',
    file: /^panels\.css$/,
    sel: /sode-panel__(grid|cell|take|text|staged|art-b)\b|sode-ed__(text|sq)\b/,
    prop: /^font-size$/,
    max: 16,
    why: "A Buttons panel's text follows the panel's and the cell's Font size settings and grows with the cell (cqi), so a wall panel reads from afar. The kit's type scale is fixed",
    ref: 'KIT-FEEDBACK.md: Text that grows with its cell',
  },
  {
    name: 'Panel editor rows and squares',
    file: /^panels\.css$/,
    sel: /\.sode-(find__row|rlist__row|edge__row|pages__row)\b.*(\.is-|\[data-(selected|dragged)\]|\[aria-selected|:hover)|\.sode-edge__add\[data-off\]|\.sode-grip\.is-off|sode-ed__grip|\.sode-ed__sq\[aria-selected/,
    prop: /^(background|border|box-shadow|opacity|outline(-offset)?)$/,
    max: 16,
    why: "The panel editor's lists, Pages and grid: the picked and selected rows, the selected squares, a list that is off, a dragged row, its drop line and the fill grip. The kit marks a selected row only in bl-table and has no drag and drop",
    ref: 'KIT-FEEDBACK.md: No cursor row and no selected row outside bl-table; No drag and drop marks',
  },
  {
    name: 'Grid message line',
    file: /^gridpanel\.css$/,
    sel: /:root:not\(\[data-layout="phone"\]\) \.sode-gridpanel__msg \.bl-alert$/,
    prop: /^line-height$/,
    max: 1,
    why: "The Grid panel's message box is two band lines high and holds a three-line alert and its buttons",
    ref: 'KIT-FEEDBACK.md: Alert in a box of fixed height needs a tight line',
  },
  {
    name: 'Live Editor drawer',
    file: /^panels\.css$/,
    sel: /\.sode-live__row > \.sode-live__drawer$/,
    prop: /^transition$/,
    max: 1,
    why: "The Live Editor's list drawer sits beside a running Grid, so each frame of the kit drawer's width transition would lay the Grid out again (speed)",
    ref: 'KIT-FEEDBACK.md: A drawer in the flow',
  },
  {
    name: 'Panel picture',
    file: /^panels\.css$/,
    sel: /sode-ov__(thumb|tile|k-)/,
    prop: /^(background|border|color|font-(family|size|style)|line-height|rotate|translate)$/,
    max: 20,
    why: "A panel's picture in the /panels list and its page: a small drawing of its cells or its Grid. The kit has no small drawing of a layout",
    ref: 'KIT-FEEDBACK.md: No small picture of a panel',
  },
  {
    name: 'Grid sticky bars',
    file: /^gridpanel\.css$/,
    sel: /sode-gridpanel__(corner|top|side)\b/,
    prop: /^background$/,
    max: 2,
    why: 'The sticky name bars and corner of the Grid sit over the scrolled crosspoints, so they need the page fill',
    ref: 'llms.txt: Table, fixed-height scroll',
  },
  {
    name: 'Main page composer: text size',
    file: /^desktop\.css$/,
    sel: /\.sode__boxes \.bl-input\.sode__input\b|\.bl-btn\.sode__patch\b/,
    prop: /^font-size$/,
    max: 2,
    why: 'Large text in the Source, Destination and Levels boxes and on Take, so the page shows where to start',
    ref: "KIT-FEEDBACK.md: No large field for a main entry box; ADR 0014, The main page composer is Sode's own size",
  },
  {
    name: 'Main page composer: title',
    file: /^desktop\.css$/,
    sel: /\.sode__mark\b/,
    prop: /^(color|font-(size|weight)|letter-spacing|line-height)$/,
    max: 5,
    why: 'The large "Sode" title over the boxes',
    ref: "ADR 0014, The main page composer is Sode's own size",
  },
  {
    name: 'Main page composer: edge',
    file: /^desktop\.css$/,
    sel: /\.sode__boxes \.bl-input\.sode__input\b/,
    prop: /^border-color$/,
    max: 1,
    why: "The bright resting edge of the three boxes. Focus and the valid and invalid edges stay the kit's",
    ref: 'KIT-FEEDBACK.md: Control edge and outline button are too dim',
  },
  {
    name: 'Multiview picker buttons',
    file: /^sodeparts\.css$/,
    sel: /^\.sode-tile/,
    prop: /^(--sode-fs|background-color|border-color|box-shadow|color|font-size|font-weight|line-height|outline|outline-offset)$/,
    max: 25,
    why: 'sode-tile, the buttons of a Multiview Page and a Source Page: a small name, one large text and a strip for one state. The yellow Next, the white frame and Showing here, the gray Protected, the text sizes and the rim are in the picture that the owner approved on 2026-12-30. The red failure strip, the gray Sending, the frame in the strongest text color of each theme and the dashed ring of a viewed Destination cell are choices of the overnight run, not confirmed by the owner',
    ref: 'ADR 0015 addendum 2026-12-30, The Multiview picker buttons; KIT-FEEDBACK.md: No button with a state strip for a panel',
  },
  {
    name: 'Level swatch',
    file: /^sodeparts\.css$/,
    sel: /^(button)?\.sode-level(__mark)?\b/,
    prop: /^(appearance|background|border|color|font-family|font-size|font-variant-numeric|font-weight|letter-spacing|line-height|text-box)$/,
    max: 18,
    why: "sode-level, the one level swatch: square, flat, no rim, in the level's color from the Level colors setting when on and a stripe when off, its number in black or white ink by contrast. A pick that is off has a pale wash of its color (owner, 2026-12-22). sode-level--sm, the small swatch of a preset route in view, is regular weight in a smaller size, its digits trimmed to their cap height so they sit in the middle; a two-digit number there has its digits drawn closer (owner, 2026-12-22)",
    ref: 'ADR 0015, Sode owns two visual parts (O2); KIT-FEEDBACK.md: No level button, and no ink token for text on a signal color; owner 2026-12-22: the small level chips are off center, drop the bold',
  },
  {
    name: 'Level block corners',
    file: /^sodeparts\.css$/,
    sel: /^\.sode-level\[data-corner~="(tl|tr|bl|br)"\]$/,
    prop: /^border-(top|bottom)-(left|right)-radius$/,
    max: 4,
    why: 'The outer corners of a level block on the main page have the control radius. The kit rounds a whole control, or the first and last button of a one-row bl-btn-group, and a level block has two or more rows. "The home page main level chips should have the 4 rounded corners like the mini version" (owner, 2026-12-30, through the planning session)',
    ref: 'ADR 0015 addendum 2026-12-30; KIT-FEEDBACK.md: No round corners for a block of buttons in rows',
  },
  {
    name: 'Sode chip',
    file: /^sodeparts\.css$/,
    sel: /^\.sode-chip(--(sm|src|dst|tie|staged)|\[aria-selected="true"\])?$/,
    prop: /^(background-color|border(-color|-radius)?|box-shadow|font-(family|size|weight)|letter-spacing|line-height)$/,
    max: 12,
    why: 'The Sode chip: one chip look with 8px corners, a dark rim, the base fill and a role bar; the kit chip is a pill with no role bar',
    ref: 'ADR 0015 (O1, G6); KIT-FEEDBACK.md: No chip with a role bar',
  },
  {
    name: 'Role strip',
    file: /^sodeparts\.css$/,
    sel: /sode-role|^\.sode-chip--(tie|staged)$/,
    prop: /^(--sode-role-c|background-(image|position|repeat|size))$/,
    max: 15,
    why: "One role strip for a chip and an input, and since 2026-12-22 for a Failed History row, with a faint red wash (owner: make Failed rows more obvious): a background inside the rim in the role's color, so the rim and the focus ring go all the way round with four round corners (owner 2026-12-19)",
    ref: 'KIT-FEEDBACK.md: The role bar squares the corners of an input',
  },
  {
    name: 'Cursor and location marks',
    file: /^sodeparts\.css$/,
    sel: /sode-cursor|sode-here|sode-within/,
    prop: /^(--sode-mark-c|background-(image|position|repeat|size)|border-radius|box-shadow)$/,
    max: 14,
    why: "One keyboard cursor in every list (O7): a full-height bar on the left and a faint wash in the override color. The current Settings section or Page is a thin bar in the location color, and the topic that holds it a muted bar, on a tab with round ends. The kit's inset shadow bends into a bracket on a round row, and its vertical tab marks the right with a square end (owner 2026-12-19)",
    ref: 'KIT-FEEDBACK.md: The menu and vertical tab marks',
  },
  {
    name: 'Lost link wires',
    file: /^base\.css$/,
    sel: /sode__down-link--(ok|idle|error)|sode-down-flow/,
    prop: /^(animation|background(-position|-size)?)$/,
    max: 7,
    why: 'owner 2026-12-19: motion restored. The wires of the lost link banner: signal moves along a good wire, an idle wire is dotted and a lost wire is still; the kit has no link diagram',
    ref: 'KIT-FEEDBACK.md: No motion for a part that opens on hover',
  },
  {
    name: 'Settings find mark',
    file: /^base\.css$/,
    sel: /sode__is-found|sode-found/,
    prop: /^(animation|outline(-offset)?)$/,
    max: 4,
    why: "owner 2026-12-19: motion restored. The setting that Search settings went to pulses in the accent's find mark (docs/color-roles.md); the kit has no found mark",
    ref: 'KIT-FEEDBACK.md: No cursor row and no selected row outside bl-table',
  },
  {
    name: 'Pull to load',
    file: /^base\.css$/,
    sel: /sode__hist-more/,
    prop: /^(background-(image|origin|repeat)|transition)$/,
    max: 4,
    why: 'owner 2026-12-19: motion restored. A pull past the end of a list fills its Load more button; the kit has no pull to load',
    ref: 'KIT-FEEDBACK.md: No motion for a part that opens on hover',
  },
  {
    name: 'Pre-refresh Lock',
    file: /^lock\.css$/,
    sel: /sode-lock|:root$/,
    prop: /^(--sode-lock-(motion|out)|-webkit-backdrop-filter|backdrop-filter|background|border(-color|-width)?|color|font-(size|weight)|letter-spacing|opacity|transition(-delay|-duration)?|animation)$/,
    max: 45,
    why: 'owner 2026-12-21: the pre-refresh Lock. A frosted overlay whose frame (the list cursor\'s override blue) and blur grow in, red offline, its pad fading in after; the chip slides with the frame. A large spaced "Sode", a tall Name box and large digits on the kit\'s keys. A real PIN field, transparent over the dots (5 of the 45), waits for the owner to confirm it',
    ref: 'ADR 0014 addenda 2026-12-21 and 2026-12-31; KIT-FEEDBACK.md: The Lock is not a dialog',
  },
  {
    name: 'Motion restored',
    file: /^(base|history|lock|mobile)\.css$/,
    sel: /sode-fade-out|^:root$|sode__banner\b|sode-banner-in|sode-lock|sode-m__[a-z]+-face|sode-shake|sode-m__shake/,
    prop: /^(--sode-motion-out|animation|opacity|transform|transition(-delay)?)$/,
    max: 15,
    why: 'owner 2026-12-19: motion restored. A popup fades as it closes, a result opens and closes its row, the Lock bar turns its chevron, a phone card slides and a refused entry shakes. The kit has motion tokens but no classes for these',
    ref: 'KIT-FEEDBACK.md: No motion for a part that opens on hover',
  },
  {
    name: 'Stacked composer arrow',
    file: /^desktop\.css$/,
    sel: /\.sode__to > \.sode__glyph$/,
    prop: /^transform$/,
    max: 3,
    why: 'owner 2026-12-19: the flip arrow never hides. When the composer stacks, the arrow turns to point down the column from the first box to the second; the kit has no arrow that turns',
    ref: "ADR 0014, The main page composer is Sode's own size",
  },
  // The Grid field entries come after the Grid marks above, so they take no declaration from them.
  {
    name: 'Grid patch field',
    file: /^gridpanel\.css$/,
    sel: /\.sode-gridpanel__(field|body|xp)\b/,
    prop: /^(--sode-(line|patch-field)|background-(color|image|position|repeat|size)|border)$/,
    max: 18,
    why: "The Grid's patch field: a sunken field with a crosshair at each crosspoint, the grey protected band and the washes of the picked row and column. The kit has no patch field",
    ref: 'audit/spec.md O5; KIT-FEEDBACK.md: Routed source class',
  },
  {
    name: 'Grid name bars',
    file: /^gridpanel\.css$/,
    sel: /\.sode-gridpanel__(src|dst|held|prot|other)\b|\.sode-gridpanel__name > \.sode-panels__title$|\.sode-gridpanel__label--src$/,
    prop: /^(background-color|border(-radius)?|box-shadow|color|font-(size|weight)|letter-spacing|line-height|writing-mode)$/,
    max: 24,
    why: "Name bars with a role bar on the edge and a picked fill, the orange Staged word (G8), the Sources word up the corner and the larger page title. The names and their role bars have the kit's control corners (--bl-radius-control), 1 border-radius of the 24 (owner, 2026-12-20: use the kit radius tokens)",
    ref: 'audit/spec.md O5, G8; KIT-FEEDBACK.md: Routed source class',
  },
  {
    name: 'Grid popup names',
    file: /^gridpopup\.css$/,
    sel: /\.sode-gridpanel__(src|dst|xp)\b/,
    prop: /^(background-(color|image)|box-shadow)$/,
    max: 10,
    why: 'In the Grid popup the names have the role bar only (G1), with the picked and staged washes; a picked, targeted or cursor name gets the one cursor look (O7)',
    ref: 'audit/spec.md G1; KIT-FEEDBACK.md: Routed source class',
  },
  {
    name: 'Role colors: kit tokens',
    file: /^sodecolors\.css$/,
    sel: /^:root\[data-sode-(source|destination|take)\]$/,
    prop: /^--bl-(source|dest|commit)(-fill)?(-hover)?$|^--bl-text-on-commit$/,
    max: 9,
    why: "The Administrator's Source, Destination and Take colors take the place of the kit's role and commit colors on every page, only while one is set",
    ref: 'ADR 0014 addendum 2026-12-20 (owner: Sode may set --bl-source, --bl-dest and --bl-commit); AGENTS.md',
  },
  {
    name: 'Role colors: fills and ink',
    file: /^sodecolors\.css$/,
    sel: /^:root\[data-sode-(source|destination|preset)\] /,
    prop: /^(color|background-(color|image|position|repeat|size)|--sode-fill)$/,
    max: 15,
    why: 'Words on a chosen Source, Destination or Preset color, and on a Grid name with the chosen color mixed in, take black or white ink at 4.5:1; Preset squares and preset chips carry the Preset color (owner accepted 2026-12-21)',
    ref: 'ADR 0014 addendum 2026-12-20; KIT-FEEDBACK.md: Role colors chosen by the user',
  },
  {
    name: 'Cell colors',
    file: /^sodecolors\.css$/,
    sel: /^:is\(\.sode-panel__cell, \.sode-ed__sq\)\[data-tone(="solid")?\]$/,
    prop: /^(--sode-fill|background-color|color)$/,
    max: 3,
    why: 'Owner accepted this entry on 2026-12-21. A display cell (Current Source, Panel Name, Instance Name, Page Name, Info) fills with its own color, Muted into the control fill or Saturated, and its words take black or white ink at 4.5:1. The owner asked for the fills (2026-12-20: a color for each square on square types with no global color)',
    ref: 'docs/panels-design.md, Cell color; ADR 0014 addendum (Cell colors, accepted 2026-12-21); KIT-FEEDBACK.md: Cell colors chosen by the user',
  },
];
export const allowOf = (d) => ALLOW.find((a) => a.file.test(d.file ?? '') && a.sel.test(`${d.at} ${d.sel}`.trim()) && a.prop.test(d.prop));

const css = [...readdirSync(web), 'manual/manual.css']
  .filter((f) => f.endsWith('.css'))
  .sort()
  .map((f) => [f, declarations(readFileSync(join(web, f), 'utf8')).map((d) => ({ ...d, file: f }))]);

// Every file in web/*.css, a new one too, has no declaration that is not layout outside ALLOW.
test('Sode CSS sets only layout: no other declaration outside ALLOW', () => {
  const bad = css.flatMap(([f, ds]) => ds.filter((d) => failing(d) && !allowOf(d)).map((d) => `${f}:${d.line} ${d.sel} { ${d.prop}: ${d.val} }`));
  assert.deepEqual(bad, [], 'A look in Sode CSS: use the kit part in the markup, or ask the owner for an ALLOW entry.');
});

// The count is exact: a look that goes lowers max, so a new look cannot take its place unseen.
test('each ALLOW entry names its file, properties, count and reason, and exempts exactly max declarations', () => {
  const all = css.flatMap(([, ds]) => ds.filter(failing));
  for (const a of ALLOW) {
    const id = a.name ?? String(a.sel);
    assert.ok(a.name && a.why && a.ref, `${id}: name, why and ref`);
    for (const k of ['file', 'sel', 'prop']) assert.ok(a[k] instanceof RegExp, `${id}: ${k} is a RegExp`);
    assert.ok(a.prop.source.startsWith('^') && a.prop.source.endsWith('$'), `${id}: prop is anchored`);
    assert.ok(a.file.source.startsWith('^') && a.file.source.endsWith('$'), `${id}: file is anchored`);
    assert.ok(Number.isInteger(a.max) && a.max > 0, `${id}: max is a count`);
    const n = all.filter((d) => allowOf(d) === a).length;
    assert.ok(n > 0, `${id} exempts nothing: drop it`);
    assert.equal(n, a.max, `${id} exempts ${n} declarations, max is ${a.max}: a new look needs the owner, a removed one lowers max`);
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
