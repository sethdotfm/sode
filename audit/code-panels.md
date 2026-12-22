# Code audit: panel pages (CP-)

Base: `integration/overnight` 770374bd. Read-only audit of `web/panels.css` (1920 lines), `gridpanel.css` (1488), `gridpanelphone.css` (203), `gridpopup.css` (195), `panelmon.css` (114), the three HTML pages and the `editor*`, `gridpanel*`, `gridpop*`, `panel*` modules. Line numbers are at that base. Method: read every CSS file, ran the `kitlook.test.mjs` classifier over them (script in the session scratchpad, no browser), grepped the JS for classes and inline styles, and diffed the Grid against 793cbb4b.

## 0. Summary of the state

- The panel CSS is already close to "layout only". It has no `!important`, no `--bl-hue-*`, no hex or `rgb()`, no `border-radius`, no `font-family` except `--bl-font-num` (3 uses), and the only `px` values are `1px`/`0px` hairlines. The mess is not in the CSS values. It is in (a) what the markup chose (kit parts used in a way that does not match O1/O2/O5) and (b) what `kitlook.test.mjs` ALLOW lets through.
- `kitlook.test.mjs` finds **201 non-layout declarations** in these five files. All are allow-listed (0 unlisted). **107 sit behind one entry** (ALLOW index 11, the "routing marks" regex): 81 in `gridpanel.css`, 19 in `panels.css`, 7 in `gridpopup.css`. That regex matches any selector holding `[data-s]`, `[data-on]`, `[data-mark]`, `[data-result]` and so on, so it also covers Buttons-panel cell colors.
- The Grid lost its old look because the markup moved to kit crosspoint buttons (`bl-btn bl-xpt`), not because CSS restyles anything. To restore the old look you need new Grid-only CSS (a Grid-owned allowance) and probably new classes in `gridpanelnodes.js`. The kit's `.bl-btn` gives every crosspoint and name an 8px radius, a rim, a shadow and bold type.

## 1. Inventory

### 1.1 Kit bypasses (a sode- class re-creates or restyles a kit part)

Counted by distinct component family. "Restyle" means the Sode rule sets color, border, shadow, font, radius or control size on a kit part, or re-draws it.

| # | Kit part | Sode re-creation or restyle | Where |
|---|---|---|---|
| 1 | Table/list selected row, cursor row, hover row | `.sode-find__row.is-hi/.is-pick`, `.sode-rlist__row:hover/[aria-selected]/.is-cur`, `.sode-edge__row[data-selected]/.is-cur`, Grid `[data-found]`, popup `[data-mark]` | panels.css:850-857, 1363-1376, 1450-1457; gridpanel.css:530-539; gridpopup.css:136-152 |
| 2 | Button height | `height: var(--sode-h-action)` on kit buttons (alias of `--bl-control-h`), so a `--sm` or `--lg` button in that scope is forced to default | panels.css:489-493, 565-568; gridpopup.css:76, 116-118; gridpanel.css:1357 |
| 3 | Icon button width | Find step buttons made 1.5rem wide, 1.8rem high | gridpanel.css:680-686, 698-704 |
| 4 | Input height | `.sode-gridpanel__find-input { height: 1.8rem }` | gridpanel.css:656-662 |
| 5 | Level swatch/pick | `.sode__pick`, `.sode__lpick`, `.sode__slot` rebuild a pick from a small kit button plus a stripe, with a fill when on | base.css:183-222 (used here via levelbox.js:41); gridpanel.css:841-870, 1176-1198 |
| 6 | Chip | Kit pill `bl-chip` used as filter toggle, order toggle, destination chip, route end chip, drag image | editorfind.js:174, editororder.js:21, editorfixed.js:117, gridpanelconfirm.js:43,45,56, orderedlist.js:133 |
| 7 | Badge used as chip | `bl-badge` with Sode height rules | gridpanel.css:912-930, 1211-1219; gridpanelnote.js:12 |
| 8 | Modal width | Custom `width: min(32rem, ...)` instead of `bl-modal--sm`/`--md` | panels.css:589, 593, 919 |
| 9 | Scroll bar | 13 scrollers on panel pages are drawn by `bigscroll.js` SCROLLERS, not `bl-scroll--lg` | bigscroll.js:35-44 plus gridpopup `.sode__staged-list`; panels.css:627, 840, 899, 936, 1105, 1333, 1596, 1726, 1857 |
| 10 | Focus ring | Grid removes focus outlines and draws its own cursor ring | gridpanel.css:741-744 |
| 11 | Tooltip | `.sode-ed__tip` (a `bl-panel` positioned by JS) shows the resize size | panels.css:1784-1789, editorgrip.js:14 |
| 12 | Tabs/menu item | `.sode-ov__item` is described as a kit menu item and given its own grid, min-height and padding | panels.css:503-513 |
| 13 | Take (commit) button, armed | Two separate armed recipes (Buttons vs Grid) | panels.css:271-279; gridpanel.css:935-940 |
| 14 | Drop marks | `.is-drop`, `.is-drop-before/after` outline and inset shadows | panels.css:1504-1513 |

Count: 14 families. Of those, 1, 5, 6, 7, 13 contradict an owner decision (O1, O2, O4). 2, 3, 4, 8, 9 are kit-rule bypasses with a kit alternative. 10, 11, 12, 14 are allowed by test but are one-off looks.

### 1.2 Chip looks (O1)

| Look | Selector / class | Radius | Rim | Fill | Role bar | File |
|---|---|---|---|---|---|---|
| Kit pill, 2px light edge, toggles fill accent when pressed | `bl-chip` (aria-pressed) | `--bl-radius-chip` (pill) | 2px `--bl-edge-light` | control surface; accent when pressed | none | editorfind.js:174, editororder.js:21 |
| Kit pill, static | `bl-chip bl-chip--static sode-fixed__dst` | pill | 2px soft edge | control | none (is a destination) | editorfixed.js:117 |
| Kit pill, static, end of route | `bl-chip bl-chip--static sode__end sode__end--src/dst` | pill | 2px soft edge | control | none | gridpanelconfirm.js:43,45,56 (CSS in base.css:300-309, history.css) |
| Kit pill, drag image | `bl-chip sode-drag-chip` | pill | 2px | control | none | orderedlist.js:133, panels.css:1439-1444 |
| Badge as chip (note) | `bl-badge sode-gridpanel__chip` | badge | badge | badge | none | gridpanelnote.js:12 |
| Badge as chip (count) | `bl-badge sode-gridpanel__count` | badge | badge | badge | none | gridpanelrun.js:113 |
| Badge as chip (rows) | `bl-badge sode-gridpop__rows` | badge | badge | badge | none | gridpopup.js:128 |
| Badge as chip (held) | `bl-badge sode-gridpanel__msg-held` | badge | badge | badge | none | gridpanelheadview.js:84 |
| Warn badge in a name | `bl-badge bl-badge--warn sode-gridpanel__held` | badge | badge | amber | none | gridpanelnodes.js:165 |
| Status badges | `bl-badge` Online/Offline/No key/Not shared | badge | badge | badge | none | panelsmon.js:16,150; panelassign.js:138 |

None of these is the O1 chip (8px radius, 1px dark rim, base fill, role bar). 5 chip uses are kit pills; 8 badge uses read as chips.

### 1.3 Level swatch looks (O2)

| Look | Where | Shape |
|---|---|---|
| Kit small button with 60%-wide stripe (`bl-level`), number above; when on, the stripe fills the button | `.sode__pick` in the Grid deck, panel editor sidebar, panelmount levels (levelbox.js:41, base.css:183-222) | rounded 8px, 1px rim, kit shadow, `height = min-width` (square-ish) |
| Same, main-page size | `.sode__lpick` (desktop.css:381-395) | rounded, `--bl-control-h-sm` |
| Label over stripe, no button | `.sode__slot` / `.sode__slot--on` in Grid Confirm (`levelSlot`, levelbox.js:25) | rounded when on (clipped to kit corners per base.css:207-218) |
| Tall "0/V" cell, two rows high | `.sode__levels--odd > :first-child` (base.css:255, desktop.css:396) | tall; kept per O2 |
| Grid routed pie | `.sode-gridpanel__pie` conic-gradient, level colors | circle (data mark, not a swatch) |

Pick edge size is set in four places: `base.css:183-194` (space-8 + space-1), `gridpanel.css:843` (space-10 + space-1), `gridpanel.css:1065` and `1182` (2.6rem, twice), `desktop.css:328` (control-h-sm). The Grid deck uses 2.6rem; the editor sidebar uses space-8 + space-1; the narrow window falls back to space-8 + space-1 again (gridpanel.css:862-869).

### 1.4 Border widths and colors

Every border or ring in these files, by width token:

- `--bl-border-w` (1px): `.sode-ov__thumb--sm` rim (panels.css:637); grip rim (1777); xp `Via` mark (gridpanel.css:376).
- `--bl-border-w * 2`: Skip outline (gridpanel.css:826), `is-cur` list outline (panels.css:1455).
- `--bl-border-w * 3`: target, cue, hit, key cursor, popup `data-mark` outlines (gridpanel.css:545, 749, 754, 498; gridpopup.css:138).
- `--bl-border-w * 4`: found bar (gridpanel.css:535-538), popup mark bar (gridpopup.css:148-151); staged ring `4 * border-w` (gridpanel.css:441-442).
- `--bl-state-border-w`: pin rules (gridpanel.css:169-179), Buttons `data-v` outline (panels.css:247), find rows bar (851, 855).
- `--bl-accent-bar-w`: rlist/edge row bars (1372, 1452), drop marks (1505-1512).
- `--bl-space-1` and `--bl-space-2` used as ring widths: Buttons staged/pending ring `space-1` (panels.css:229, 238, 269, 277), result rings `space-2` (251-260).
- Hard-coded: `0.1875rem` selected square ring (panels.css:1585), `0.25rem` cursor ring and Drawn line (gridpanel.css:505, 819), `0.2rem` number ring (761).
- Colors on those: accent, `--bl-text-strong`, `--bl-status-warn`, `--bl-status-error`, `--bl-confirm`, `--bl-status-idle`, `--bl-view`, `--bl-commit`, `--bl-edge-soft`, `--bl-tieline`. Dashes: `left-out` (gridpanel.css:477, border-w, text-strong), `skip` (826, border-w*2, warn).

Radii: none set in these files. All radii come from the kit (8px on every `bl-btn`, name, crosspoint and pick; pill on chips and badges; 4px marks).

### 1.5 Button looks in the area

Grouped by role, counts from `grep` over the area's JS and HTML:

- `bl-btn` default 30, `--sm` 47 (alone or with ghost/icon/commit/ok/outline), `--lg` 4, `--ghost` about 25, `--icon` about 23, `--outline` 10, `--commit` 17, `--ok` 5, `--danger` 4, `--selected` 1.
- Crosspoint buttons: `bl-btn bl-xpt` plus `--source`, `--dest`, `--tieline`, `--protected`. Grid crosspoints have no role fill at rest (a003755a), so a Grid crosspoint and a Buttons-panel `bl-btn--commit` cell are two different "button on a grid" looks.
- Take: `bl-btn--commit bl-btn--lg bl-num sode-panel__take sode-gridpanel__take` on the Grid (gridpaneltake.js:9); `bl-btn--commit sode-panel__take` in a Buttons cell (panelview.js:115). Two armed looks (CP-009).
- A row mixes sizes by design in the Grid deck: Select All `--sm`, Clear default but stretched two picks high, Take `--lg` stretched (gridpanel.css:1196-1233). Clear is therefore taller than any kit button.

### 1.6 Focus styles

1. Kit default focus ring (everything not in the Grid field).
2. Grid field: `outline: none` on `.sode-gridpanel__scroll:focus` and every `:focus-visible` inside the field (gridpanel.css:741-744). The Grid draws its own cursor: a pulsing accent ring (503-510) on crosspoints and an accent outline `border-w*3` on bars after a key move (497-500).
3. Editor lists: `.sode-edge__list:focus-visible .row.is-cur` accent outline `border-w*2` inset (panels.css:1454-1457); `.sode-edge__add:focus-within .sode-rlist__row.is-cur` accent bar (1371-1376).
4. Find rows: `.is-hi` accent bar (850-853).

### 1.7 Font assignments

- `--bl-font-num`: `.sode-gridpanel__xp[data-n]::after` and `[data-n]::after` on names (gridpanel.css:772, 794), `.sode-ov__tile` (panels.css:1878), plus the `bl-num` class on 21 elements across the JS.
- `bl-num` on prose: the Grid Take button word "Take" (gridpaneltake.js:9), the phone Levels button (gridpanelheadview.js:120). Both are prose (K8).
- `font-size` is set from tokens in 4 places in `gridpanel.css` and 20 in `panels.css`; 16 of the `panels.css` ones are the Buttons panel's cqi-growing text (ALLOW 15). Not a bug, but they are 6 near-copies (panels.css:330-398).
- No `font-weight`, `letter-spacing` or `text-transform` in `panels.css` or `gridpanelphone.css`. `gridpanel.css` sets no weight now (the old name weight medium and label bold were removed).

### 1.8 Inline styles from JS (visual properties)

Real visual ones:
- `gridpanelnodes.js:53` `n.style.background = fill` (conic-gradient of level colors for the pie and the staged ring, cached in `data-fill`). Data-driven color, cannot be a class.
- `levelbox.js:16-18` sets `--sode-c`, `--sode-ink` (level color and ink), consumed by base.css:195-222.
- `panelrun.js:214`, `editorpanel.js:253` set `style.colorScheme` from a panel's Theme setting (forces light or dark on the panel only).
- `gridpanelnodes.js:193`, `panelview.js:61` set `mask-image` from artwork.

Layout-only (position, size, order, grid-area, translate, willChange, transform): about 40 sites (editorview, panelslist, gridpanelview, editormenu, editorgrip, gridpopshield, orderedlist). Not findings.

## 2. Grid: old (793cbb4b) against new (770374bd)

Files: `git diff 793cbb4b origin/integration/overnight -- web/gridpanel.css web/gridpanelphone.css web/gridpopup.css` gives 382 insertions, 636 deletions (gridpanel.css +/-831 lines, gridpanelphone.css 62, gridpopup.css 125). The old files are patchbay (`--pb-*`). The `pb-` to `bl-` rename is mechanical and everything below is on top of it.

| Part | Old (793cbb4b) | New |
|---|---|---|
| Patch field | `.sode-gridpanel__body` filled with `--pb-surface-sunken` and a 1px crosshair at the middle of every crosspoint, 22% text color (`--sode-line`, two linear-gradients tiled at the crosspoint size). Pinned bands, the corner and protected crosspoints redrew the field and crosshair themselves. | Removed. The body has no fill and no lines (gridpanel.css:60-62 only sets `position: relative`). The field is the page fill with a gap between buttons. |
| Crosspoints | Transparent, no border, no radius, no shadow (`background: transparent; border: 0`), placed by `transform: translate`, full crosspoint size. Staged ring, pie, cursor drawn over the field. | Kit `bl-btn bl-xpt` (gridpanelnodes.js:105): control surface, 1px rim, 8px radius, kit shadow, `--sode-xp-gap` (space-1) of margin, so about 72px minus 4px buttons in a grid of gaps (gridpanel.css:228-238, 358-370). Routed crosspoint gets `--bl-current-idle` under the pie (gridpanel.css:388-390). Placed by `left/top`. |
| Protected destination row | Grey field `text 8% over field` with the grid lines redrawn on it, `not-allowed`. | Kit `bl-xpt--protected`: opacity .8 and a dashed inner box (kit CSS), cursor only from Sode (gridpanel.css:472-475). |
| Names (source/destination) | Flat tile: `color-mix(role 45%, surface-control)`, 1px border in `--pb-surface-base` (reads as a gap), `text-sm` medium, tracking-button, no radius. Role bar by inset shadow: sources 3px-class bar on the bottom, destinations on the left (`--pb-rolebar-w`). Hover kept the same fill. | `bl-btn bl-xpt bl-xpt--source/--dest` (gridpanelnodes.js:116,155,162): solid `--bl-source` / `--bl-dest` fill, kit hover, 8px radius, rim, shadow, kit bold type. No role bar. Router number is a `bl-num` span (was a `::before` from `data-num`). |
| Picked names | Solid role color + 2px strong inset ring. | `bl-btn--selected` (kit latch, gridpanelnodes.js:132). Old rule deleted. |
| Found names | Amber wash (`status-warn-fill 35%`) + 4px amber bar. | Accent wash (`accent 35%`) + 4px accent bar (gridpanel.css:530-539). Docs/color-roles reasoning in the comment. |
| Corner labels (Sources/Destinations) | Solid `--pb-source` / `--pb-dest` fill, uppercase bold xs, tracking-label. Source label read bottom-up (vertical). | `bl-label bl-rolebar--source/dest` (gridpanelnodes.js:293): kit label with a left role bar and no fill. Source word now at the corner's top end, horizontal; on the desktop with no find boxes the two words stack at the bottom end. |
| Corner / name bar fill | `--pb-surface-base` | `--bl-surface-base` (same; allowed by ALLOW 20) |
| Pin rule | 1px `--pb-text-muted` line from pseudo-elements | `bl-divider` element (`.sode-gridpanel__pinrule`, gridpanel.css:163-179) |
| Deck (top band) | One raised band: `--pb-surface-raised` fill and `--pb-edge-light` rule under it; header row had `--pb-edge-soft` bottom rule; a Filter-switch box with border `--pb-edge` (popup) and accent border when on. | Plain `bl-panel bl-panel--flush` (gridpanelheadview.js:76). No custom fill, no rules, no switch box. Grid areas kept. |
| Level picks | Patchbay buttons 42.5px, `text-md`, number font, own disabled look. | Kit small buttons with a stripe or fill (level colors). Four sizes (see 1.3). Disabled look removed (only `cursor` left, gridpanel.css:1468). |
| Take | `--pb-font-num`, tabular numbers, `text-xl`, tracking-label, own armed fill `commit-hover mix`. | `bl-btn--commit bl-btn--lg bl-num`; armed recipe kept (gridpanel.css:935-940). Font and size moved to the kit. |
| Result banner in the deck | `pb-alert` with own `text-md/sm` sizes. | `bl-alert`; only padding, gap and line-height remain. Title clamp moved into Sode class `sode__banner-title` (13df77e4). |
| Radius | None anywhere in the Grid (comment: "patchbay has no round corners"; rings drawn as gradients). | 8px on every name, crosspoint, pick, input and button. Rings still gradients. |
| Borders | Crosspoints 0; names 1px in base color; frame `--pb-border-w: 1px` pinned locally because base.css doubled the edge. | Kit rim on every crosspoint and name (1px `transparent` on `.bl-btn`; colored by role/hover). The local `--bl-border-w` pin and `border-inline: 0` on the frame are gone (9420e4d7). |
| Phone | Corner `name-h` 4.5rem, vertical Sources label, native-style `::-webkit-scrollbar` set on the scroller (0.88rem), position strips translated -100%. | `name-h` 6rem, horizontal labels with soft hyphen, scroll bar rules gone from gridpanel.css, strips use margin. Position strips now `0.25rem` (gridpanelphone.css:121). |
| Popup | Own scrim fill, `--panel-pulse-s` var, count badge sized to an action (`text-md` bold, 5-space padding), accent edge round the popup while adding, a result with `text` color. | Kit `bl-modal-backdrop`, kit badge, kit info banner for "adding", kit note for the refusal. `--panel-pulse-s` is gone and `2s` is hard-coded. |

What "restore the old Grid look" means concretely (O5):
1. Bring back the patch field: sunken fill and the crosshair gradients on `.sode-gridpanel__body`, and make crosspoints transparent and borderless again (no kit button chrome). A crosspoint must stop being `bl-btn`, or a Grid-owned class must strip the kit's fill, rim, radius and shadow on it. The pinned-band redraw rules come back too.
2. Names: flat tile, role color mixed 45% into the control surface, 1px base-color gap border, corners of the kit control radius (owner, 2026-12-20, replaces square), role bar by inset shadow (bottom for sources, left for destinations), `text-sm` medium. Today the markup gives solid role fills and 8px corners.
3. Corner labels: solid role fill, uppercase, bold xs, source word read bottom-up.
4. Picked: solid role color with a 2px strong ring (replaces `bl-btn--selected`). Found: the old amber, unless color-roles now says accent (comment in gridpanel.css:530 says accent on purpose).
5. Deck: raised fill and light rule under it.

Buttons and inputs that the old CSS restyled and that must stay kit (O5): level picks (`.sode__pick` height, font-size, disabled look), Select All (`.sode__all` height and padding), `.sode-gridpanel__find-input` (font-size, height 1.8rem), `.sode-gridpanel__find-step`, Take (font-family num, size, letter-spacing, min size), Clear, the Filter switch box (`background`/`border` on `.sode-gridpanel__find-mode`), the popup's shield button transparent look, the popup count/rows badge look, `.sode-gridpop__act` height, `.pb-btn.sode__staged-find` fill and hover border, and the alert/button font sizes in the message box. Everything on the Grid's own surface (names, crosspoints, labels, field, deck fill) is what O5 asks to bring back.

## 3. Findings

Severity: high wrong meaning or contradicts an owner decision, medium visible inconsistency, low polish.

| id | area | file:line | rule | severity | what is wrong | likely cause |
|---|---|---|---|---|---|---|
| CP-001 | Grid | gridpanelnodes.js:105-121; gridpanel.css:60-62 (body), 276-290 (xp), 1-30 | O5 | high | Grid field and names are kit crosspoint buttons: rounded 8px, rimmed, shadowed, gaps between them. No patch field, no crosshair, no role bar, solid role fills. The old Grid look is gone. | `makeXp`/`makeName` use `bl-btn bl-xpt`; commits bff918f9, a003755a, 9420e4d7 deleted the field and name rules. |
| CP-002 | Grid popup (main page) | gridpanelnodes.js:116,155,162; gridpopup.js:78 | O3 / O5 | high | The Grid popup is on the main page and shows source/destination identity as solid fills, the level pie, amber badges. O3 says no identity fills outside panel pages; O5 says keep the old Grid look. The two conflict. Decide before restoring. | Popup reuses the panel page's `makeName`. |
| CP-003 | Level picks | base.css:183-222; levelbox.js:41; gridpanel.css:853-870; panels.css:1827-1843 | O2 | high | Level picks and slots are rounded, rimmed kit small buttons with a stripe, filled when on; Grid deck, editor sidebar, panelmount and Confirm all show them. O2 wants flat, square, rimless swatch with room around the number. | `.sode__pick/.sode__lpick/.sode__slot` built on `bl-btn bl-btn--sm`. |
| CP-004 | Level picks | base.css:183-194; gridpanel.css:843, 862-869, 1065, 1182; desktop.css:328 | G3 | medium | Pick size is set in 4 places with 4 values (space-8+1, space-10+1, 2.6rem twice, control-h-sm). The same pick is a different size in the Grid deck, the narrow window, the editor and the main page. | Local `--sode-pick` redefined per context; the deck also redeclares it on `.sode-gridpanel__levels` "since the box sets its own". |
| CP-005 | Chips | editorfind.js:174; editororder.js:21; editorfixed.js:117; gridpanelconfirm.js:43,45,56; orderedlist.js:133 | O1 | high | 5 uses of the kit pill chip (pill radius, 2px edge, no role bar). Filter chips turn accent-filled when pressed. The fixed-destination chip and the Confirm route ends carry an identity but no role bar. | Markup uses `bl-chip`; O1 look does not exist as a class. |
| CP-006 | Chips | gridpanelnote.js:12; gridpanelrun.js:113; gridpopup.js:128; gridpanelheadview.js:84; gridpanelnodes.js:165; panelsmon.js:16,150 | O1 / G3 | medium | 8 kit badges act as chips (the deck note is even named `sode-gridpanel__chip`). They are pills with their own height; two rules rebuild the badge height by hand. | `bl-badge` reused for message chips. |
| CP-007 | Grid focus | gridpanel.css:741-744 | K4 | medium | Focus outline removed on the scroller and on everything focusable in the field; focus is shown only by the Grid's own cursor, which is hidden on touch and after pointer moves. A Tab into the field shows no ring. | Cursor design replaced the kit ring. |
| CP-008 | Focus/target looks | gridpanel.css:477, 498, 545, 749, 754, 826; panels.css:247, 1455, 1505; gridpopup.css:138 | K4 / G3 | medium | About 10 outline recipes (width border-w, ×2, ×3, state-border, accent-bar; offsets -space-1, -space-2, -3·border-w; solid and dashed; accent, text-strong, warn, error) for target, cue, hit, left-out, skip, mark, selected, drop. No shared token. | Each state added its own outline. |
| CP-009 | Take armed | panels.css:267-279, 283-296; gridpanel.css:935-946 | G3 / K9 | high | Two different armed Take looks. Buttons: mix of text-strong and commit-fill over control surface, plus a commit ring and a guard fill bar. Grid: commit-fill to commit-fill-hover, no ring, no guard bar. Same action, same color role, two looks and two animations. | Copy-paste then diverged; the Grid copy was cut down in the kit move. |
| CP-010 | Take label | gridpaneltake.js:9; gridpanelheadview.js:120 | K8 | low | `bl-num` (number font) on the word "Take" and on the phone Levels button; both are prose. | Old `font-family: var(--pb-font-num)` carried over as a class. |
| CP-011 | Find steps | gridpanel.css:680-686, 695-704, 705-707 | K10 | medium | Icon buttons narrowed to 1.5rem (`--sode-step-w`) and set absolute inside the input to fit a box. Height 1.8rem is a magic size, not a token. Hit area is 24px wide. | Old patchbay layout kept. |
| CP-012 | Find input | gridpanel.css:656-662; gridpanelphone.css:108-111 | K11 / K1 | medium | Desktop find input is 1.8rem high (hard-coded, below the kit input height); phone sets it to control-h. Input changes size between layouts and does not follow Density. | `height: 1.8rem` on `.sode-gridpanel__find-input`. |
| CP-013 | Action rows | panels.css:1292-1297 (`.sode-edge__acts`), 1537-1542 (`.sode-pages__tools`), 905-909 (`.sode-tpl__row`); gridpanel.css:1056-1061 (`.sode-gridpanel__tools`), 1138-1143 (alert row `nowrap`); gridpanelphone.css:56-63; gridpopup.css:188-191 | K10 | medium | Rows of buttons are plain flex, several `nowrap`, not in `bl-toolbar__group`/`__actions`. The Grid header tools, the Pin/Move/Remove row, the Pages row tools and the Snooze/Apply banner row do not wrap. | Hand-rolled flex rows. (The header tools do carry `bl-toolbar__group`, gridpanelheadview.js:66, but the Sode rule makes it `flex: none`.) |
| CP-014 | Modals | panels.css:589-595, 919-921; panelshare.js:88 | O4 / K1 | low | Three modals set their own width (32rem, 32rem, 34rem) via `.sode__scrim > .bl-modal.x`. The kit has `bl-modal--sm` (28.75rem) and `--md` (37.5rem). Two of the three are the same copy-pasted block. | Custom widths. |
| CP-015 | Selected/cursor rows | panels.css:850-857, 1363-1376, 1450-1457; gridpanel.css:530-539; gridpopup.css:144-152 | O4 / G3 / K5 | medium | One idea (a row or name that is marked) is drawn 5 ways: accent 35% over raised (2 places, 1368, 1451, 534), accent-wash over raised (gridpopup 145), surface-hover, surface-control, surface-sunken; bar widths `state-border-w` (851, 855), `accent-bar-w` (1372, 1452), `border-w × 4` (535-538, 148-151). | Each list got its own selected look; the kit has none outside `bl-table`. |
| CP-016 | Rings and bars | panels.css:229, 238, 251-260, 269, 277, 1585; gridpanel.css:505, 761, 819 | K1 / G2 | low | Spacing tokens used as border widths (`--bl-space-1/2` for the staged, pending, result and guard rings). Hard-coded `0.1875rem`, `0.25rem` (twice), `0.2rem` ring and stroke widths. | No ring-width token; spacing tokens borrowed. |
| CP-017 | Panel thumbs | panels.css:672-680 vs 1903-1913 | G3 / S1 | medium | A Buttons panel's picture colors source `--bl-current-idle`, destination `--bl-surface-control`, take commit-fill. A Grid panel's picture uses `--bl-source` and `--bl-dest`. The real Buttons cells use `bl-xpt--source/dest`. The list shows two color schemes for the same kinds, and the Buttons thumb does not match its panel. | Two thumb blocks written at different times. |
| CP-018 | Pulse | panels.css:83-96, 106; gridpopup.css:5-18; gridpanel.css:404, 504, 936 | K1 / dup | low | `@property --pulse` and `@keyframes sode-panel-pulse` are duplicated in two files ("keep in step"). The `2s` duration is hard-coded in 4 places (the `--panel-pulse-s` variable was deleted). | gridpopup.css cannot load panels.css; no shared file. |
| CP-019 | Override chains | gridpanel.css:6 then 52 (`display`), 38-40 then 57-59 (`max-height`), 60-62 then 69-72 (`.sode-gridpanel__scroll`), 1034-1038 then 1062-1070 then gridpanelphone.css:11-19 (deck `display`), 912-914 then 928-930 (`__chip`); panels.css:1724 then 1857 (`.sode-side__icons` overflow-y) | rule: taste | low | Same selector declared twice and overridden a few lines later; deck goes `contents`, `grid`, `grid` with another template. | Edits appended, not merged. |
| CP-020 | Deck copy-paste | gridpanel.css:1062-1083, 1266-1273, 1339-1346, 1409-1438 | taste | medium | The desktop deck's grid areas are written 3 times and its column template 8 times with small changes (`12rem`, `7rem`, `6.4rem`, `11.5rem`, `minmax(5rem, 7rem)`, `minmax(10rem, 1fr)`, `minmax(0, 1fr)`). Hard-coded rem lengths hold the layout; two container-query steps tune them by hand. | Breakpoint patches. A new breakpoint needs 3 edits. |
| CP-021 | Hand-built heights | gridpanel.css:927-930, 1211-1219 | K1 | low | `min-height: calc(1lh + 2 * space-2)` and `height: calc(text-sm + 2 * space-2 + 2 * border-w)` re-derive the kit badge height. A badge rule change breaks the deck rows. | Keeps the note row from jumping. |
| CP-022 | Touch targets | panels.css:1775-1783 | K18 | low | The editor's fill grip is 1rem (16px) and is a pointer-drag handle. Find steps are 24px wide. | Fixed sizes. |
| CP-023 | Button size | panels.css:489-493, 565-568; gridpopup.css:76, 116-118; gridpanel.css:1220-1233, 1357 | O4 / K9 | medium | Sode forces buttons to `--sode-h-action` (alias of control-h), so a `--sm` button in `.sode-ov__acts` or `.sode-ov__find` grows. Grid Clear is stretched two picks tall (`height: auto; align-self: stretch`); Take too. The popup skips `bl-btn--lg` but sets height on all other act buttons. | `--sode-h-action` introduced as a second name for control-h. |
| CP-024 | Buttons vs Grid | panels.css:216-261 vs gridpanel.css (no state rules for names) | S1 / G3 | medium | Buttons cells show Viewed (orange), Current (green), Staged (pulsing orange ring), Pending (green) as cell fills. Grid names show none of these: viewed and current are only a pie and a tint, and the staged ring is `text-strong`, not amber. The same panel type reads state differently on two pages. | Grid kept its pie; Buttons moved to kit colors. |
| CP-025 | Scroll bars | bigscroll.js:35-44, 13; panels.css:627, 840, 899, 936, 1105, 1333, 1596, 1726, 1857; gridpopup.css:185 | O4 / S2 | medium | 13 scrollers on panel pages use the JS bars (`bigscroll.js`), not kit `bl-scroll--lg`. S2 allows this and O4 asks for the kit. Pick one. `.sode-pages__list` and `.sode__staged-list` are `little`. | Pre-kit mechanism kept. |
| CP-026 | Allowance | kitlook.test.mjs ALLOW[11] (the `sode-gridpanel__(pie\|stage\|ring\|line\|cursor)` / `[data-(s\|on\|...)` regex) | O4 | medium | One regex exempts 107 non-layout declarations, including whole Buttons-panel cell colors (`[data-s]`, `[data-result]`, `[data-v]`) and popup `[data-mark]` colors. Any new rule using one of those attributes passes with no review. | Regex keyed on attribute name, not on component. |
| CP-027 | CSS words | gridpanel.css:378 (`content: "Via"`), 829-831 (`content: "Skip"`) | S4 / G6 | low | Two UI words live in CSS `content`, outside the STE and glossary scans of JS and HTML. | Pseudo-elements. |
| CP-028 | Tooltips | panels.css:1784-1789; editorgrip.js:14 | S3 | low | A second bubble (`bl-panel sode-ed__tip`, positioned by JS) next to `data-sode-tip`. It shows a size readout, not a tip. | One-off. |
| CP-029 | Inline style | panelrun.js:214; editorpanel.js:253 | K1 | low | `style.colorScheme` set inline from the panel's Theme setting. A visual property from JS; it also beats prefs.js. Could be `data-theme` on the container. | Panel Theme setting. |
| CP-030 | Corner label | gridpanel.css:1021-1026; gridpanelnodes.js:293 | O5 / G3 | medium | `bl-label bl-rolebar--*` with Sode padding, no fill. The old corner words were solid role bars with uppercase bold text. Source word moved from bottom-up vertical to a horizontal word at the top. | Kit move. |
| CP-031 | Grid pins | gridpanel.css:163-179 | O4 | low | Pin end rule uses `bl-divider` stretched to `state-border-w` with `min(pins,1)` math and `margin: 0`, positioned absolutely. A kit divider is restyled into a positioned line. | Kit-swap of a pseudo-element. |
| CP-032 | Panel header | panels.css:21-26, 30-51; gridpanel.css:1094-1102, 1457-1462 | G1 / G2 | low | The header row's left padding is computed 3 ways to clear the lock chip (`--sode-who-w`), one each for the Buttons header, the Grid headrow and the Grid tools with a hidden title. Magic offsets of `space-4/5`. | The lock chip floats over the page. |
| CP-033 | File layout | panels.css (1920 lines) | taste | low | One file holds three pages' rules (`/panels`, `/panels/editor`, `/panels/<id>`); every page parses the others'. `.sode-ov__*` is in `panels.css` and `panelmon.css`. | History. |

Counts:
- Kit bypass families found: 14 (section 1.1). Owner-decision contradictions: CP-001, 002, 003, 005, 006 (O1, O2, O3, O5); CP-009, 023, 026 (O4).
- High: 5 (CP-001, 002, 003, 005, 009). Medium: 15. Low: 13.
- No dead selector found by name (every `.sode-*` in these CSS files appears in a JS or HTML file; a few are built from template strings such as `__label--${kind}`).
- Hard-coded colors 0, `!important` 0, `--bl-hue-*` reads 0, radius declarations 0, `px` values other than 1px or 0px 0, `zoom` 0 declarations.
