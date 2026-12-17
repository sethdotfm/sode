# Code audit: History, filters, Bookmarks, Settings, Tie picker, Communication Log, approval cards

Base: 770374bd. Read-only. Files: web/history.css, log.css, routers.css, tiepicker.css, approvalcards.css, exportimport.css, log.html, the Settings markup in web/index.html, and the JS that builds these screens (history*, desktophistory, filters*, bookmarks*, preset*, settings*, router*, tie*, log*, approval*, export*/import*, searchbox, levelbox, widgets, protectpick).

## Headline

The six CSS files are clean by the letter: no hex, no `--bl-hue-*`, one `!important` (history.css:572), almost no visual declarations, and `web/test/kitlook.test.mjs` already enforces "layout only". So the visual bugs do not come from Sode CSS that paints wrong. They come from two other sources:

1. **Absence**: Sode never made its own chip (O1) or level swatch (O2). Every builder takes the kit's pill chip or the kit's 8px button unchanged, so each builder has a slightly different look. There is no `sode__end--src` or `--dst` rule at all, so no chip has a role bar.
2. **Markup variety**: the same kind of thing is built with different kit parts in different places (chip as `bl-chip`, as `bl-btn--sm`, as `bl-badge`; table with and without `bl-grid`; four kinds of inline message; five dialog widths).

Plus a pile of magic numbers (rem/em literals) in layout, which are K1/K16 findings but do not look wrong at the default Density.

## Inventory of variants

### Chips (O1 says one look: 8px radius, 1px dark rim, base fill, role bar)

None of these matches O1. Kit `bl-chip` is a 99px pill with a 2px rim (`--bl-edge-light`; `--static` is `--bl-edge-soft`).

| # | Look | Selectors / builders |
|---|---|---|
| C1 | Kit pill, interactive, 2px light rim, control fill | `bl-chip sode__set`: Bookmark chips (bookmarks.js:74), filter set chips (filters.js:110). history.css:439 pads them (`space-1 / space-3`), history.css:636 and :641 set `min-height` (control-h, then `--sode-h-action` on the desktop patch page). |
| C2 | Same, with no Sode class | protectpick.js:57, widgets.js:574 (Via chip button), editorfind.js:174 and editororder.js:21 (panel pages, not mine) |
| C3 | Kit static pill, soft rim, no role bar: "end" chips | `sode__end` built by `endShow` (routes.js:57), desktop.js:244 and :279, gridpanelconfirm.js:43-56. The modifier `sode__end--src` / `--dst` has **no CSS**. Desktop only: base.css:300-304 sets block padding from `4px` and `0.875rem` literals so the chip is one control high. Phone chips are the kit's own height. `.sode__dst-chip` adds padding-right (desktop.css:258). |
| C4 | Kit static pill, own padding and margin | `bl-chip bl-chip--static sode__search-chip` (searchbox.js:169, history.css:610-614) |
| C5 | Kit static pill, "Via" | `sode-via` (viaview.js:9, :15; tiepicker.js:85); `display: inline-block` in base.css |
| C6 | Kit pill, selected = accent fill, fixed height | Router list chip `bl-chip sode__rrow` (settingsrouterlist.js:44). routers.css:57 `height: 2.25rem` (literal; does not follow Density), selected state `bl-chip--selected` |
| C7 | Phone summary chips | `sode-m__sum-val` (mobile.js:344, :349, :354), static and button forms |
| C8 | Drag ghost | `bl-chip sode-drag-chip` (orderedlist.js:133) |
| C9 | **Not a chip at all**: kit small button, 8px, latching | Log filter "chips" `bl-btn bl-btn--sm sode-log__chip` (log.js:70, :168, :557). The class says chip, the look is a button. Also `sode__chipbtn` (bookmarks.js:107, :111) is a plain `bl-btn` with no CSS. |
| C10 | Kit pill badge, 12% tint | 21 `bl-badge` uses in the JS of this area (Best, Reserved, Broken, External and others); also the "status badge" `sode__status-badge` in base.css:1194 |
| C11 | Menu row as a chip-like panel | `sode-tiepick__choice`: a kit panel used as a button (tiepicker.css:190) |

Result: 5 radii in play for "chip-like" things (99px pill, 8px button, 8px panel, 4px mark on badges when square, 0 on swatches), 3 rim widths (1px, 2px light, 2px soft), heights from the kit chip (about 1.4rem) to a control (2.25rem).

### Level swatches (O2 says one look: flat fill, no rim, no radius, square, room around the number)

| # | Look | Selectors |
|---|---|---|
| L1 | Pick: kit small button (8px radius, rim, grey plate), label with a 0.125rem-high stripe at 60% width; pressed = absolutely positioned fill clipped by the button's radius, number in black/white ink | `.sode__pick` base.css:184-222; `.sode__lpick` desktop.css:381-395 (square, `--sode-pick-w`); built by levelbox.js:41 |
| L2 | Slot on: flat fill, no rim, no radius, but not square: `height` 1.5rem, `min-width` 1.5rem, wider with the label | `.sode__slot--on` base.css:184-222; levelbox.js:25 |
| L3 | Slot off: muted label, invisible stripe (`sode__slot-none` has no background) | levelbox.js:30 |
| L4 | Bar slot: `min-height/min-width: space-7` (1.125rem), `height: auto`, so taller for two rows | `.sode__bar > .sode__slot` base.css:449-453 |
| L5 | History small squares below 1000px: 9px, no label | history.css:234-250 |
| L6 | Router detail chips: width from the longest label in characters | routers.css:185-190, set from settingsrouterdetail.js:220 |
| L7 | Log level cell: height `space-7`, padding, `min-width` `space-8 + space-1` | log.css:107-112 |
| L8 | The tall "0" cell: grid `span 2`, `height: auto` | base.css:255, :445; desktop.css:394 |

### Tables

| # | Look | Where |
|---|---|---|
| T1 | `bl-grid > bl-grid-body > bl-table--compact`, big scroller, kit frame | Protects (index.html:617), Tie lines (index.html:593) |
| T2 | Bare `bl-table` in a sideways scroll `div`, **no frame** | History, **not compact** (index.html:196), Communication Log, compact (log.html:79-80) |
| T3 | `bl-table--compact` inside a modal body | savereview.js:60, importtab.js:281 and :367 |

### Inline messages

| # | Look | Count in area |
|---|---|---|
| M1 | `bl-note` / `bl-note--error|warn` | 25 JS uses, log.html:73-74 |
| M2 | `bl-alert--*` | 10 JS, 5 index.html |
| M3 | `bl-banner` | 4 index.html, log.html:75 plain banner with its own padding (log.css:144-151) |
| M4 | `bl-toast--*` for approval cards | approvalcards.js:43 |
| M5 | `bl-hint` text | 91 JS uses; used for errors too (settingsrouterdetail.js:243, routertry.js:31) |

### Dialog widths

Kit sizes (`bl-modal--xs|sm|md|lg`) are dead: base.css:334-339 `.sode__scrim > .bl-modal` sets `min-width: 37.5rem` and `width: max-content`, which beats the kit class. Widths in use: 37.5rem (exportimport.css:3, base min), 40rem (history.css:275), 44rem (history.css:650), 46rem (base.css `#confirm`), 52rem (history.css:896), 56rem (history.css:749), `min(94vw, 92rem)` x `min(88vh, 56rem)` (tiepicker.css:5-10). Five JS call sites still pass `bl-modal--md|sm` for nothing (accesspreset.js:35, inboxdialog.js:251, savereview.js:21, transferdialog.js:60, sendcopy.js:20).

### Headings

| # | Look | Where |
|---|---|---|
| H1 | `h3.bl-label.sode__topic` (Settings topic band) | index.html:218 and 4 more |
| H2 | bare `legend` (Settings section) | 18 in index.html |
| H3 | `h2.bl-section__title.sode__label` | History, index.html:173 |
| H4 | `h2.bl-text-strong.sode__label` | Log uptime, log.html:32 |
| H5 | `legend.bl-label.sode__label` | Log filters, index.html:866 |
| H6 | `h2.sode__settings-title` | index.html:204 |

### Other axes

- Borders and rims: kit 1px control edge; chip 2px; `.sode__slide` 1px edge (base.css:1066); `.sode-tiepick__wire` 1px edge, dashed when held (tiepicker.css:204, :230); `.sode__key` 1px text-strong (base.css:419); uptime bar ring 1px text-strong outline (base.css:1616); tie cursor ring 3px text-strong outline (tiepicker.css:217); step frame 7px override border (base.css:147).
- Focus ring looks: kit accent ring everywhere, plus three custom "cursor" rings in text-strong (tiepicker.css:216-219, base.css:1611-1617 uptime bars, and `is-hi` rows with no CSS at all).
- Button looks in area JS: default 47, `--sm` 15+, `--outline` 8+, `--commit` 8+, `--ghost` 8, `--danger` 4, `--ok` 5, `--icon` in four size/plate combinations (plain, ghost, ghost+sm, plain+ghost+sm). `Close`, `Remove`, `Edit` appear both plain and `--sm`.
- Fonts: `--bl-font-num` is set to the sans font (base.css:18, allowed). `bl-num` / `bl-text-mono` are used on prose in 5 places (see CS-30). `bl-text-mono` on code and hex correctly in log.js:371, filtereditor.js:191, itemlinkview.js:10.
- Icon sizes: `core.js:831 icon(name, sm = true)` returns `bl-icon--sm` (0.875rem) by default. Markup in index.html uses plain `bl-icon` (1.125rem) 13 times and `--sm` 3 times.
- Phone detection: three mechanisms. `data-layout="phone"` (history.css 3, base.css 28), `data-bl-layout="phone"` (history.css 2, log.css 19, tiepicker.css 6, set by layout.js:27), and viewport `@media (max-width: 599.98px)` (history.css 6, plus `999.98px` once). A desktop browser narrower than 600px with Layout set to Desktop gets the media-query rules but not the phone ones.
- Tooltips: two looks. `data-sode-tip` drawn by tooltip.js into `.bl-tip.sode__tip` (15 uses in index.html, 4 in log.html, many in JS), the kit's `bl-tip-host` is never used (0). Native `title` also shows (see CS-24).

## Findings

| id | area | screenshot or file:line | rule | severity | what is wrong | likely cause |
|---|---|---|---|---|---|---|
| CS-01 | Chips, all | routes.js:57; desktop.js:244, :279; gridpanelconfirm.js:43-56 | O1 | high | End chips are kit pills (99px, 2px soft rim). No role bar on any of them. `sode__end--src` / `--dst` are emitted but no CSS exists for them. | `bl-chip bl-chip--static sode__end` with no Sode rule; `--bl-radius-chip` never overridden |
| CS-02 | Chips, Bookmarks and filter sets | bookmarks.js:74; filters.js:110; history.css:439, :636, :641 | O1 | high | Bookmark and filter set chips are pills; height comes from three competing `min-height` rules and `padding` on `.sode__set`. | `bl-chip sode__set` plus override of overrides (history.css:636 then :641) |
| CS-03 | Chips, router list | settingsrouterlist.js:44; routers.css:52-60 | O1, K16 | high | Router chip is a pill, 2.25rem tall by literal, so it does not follow Density; selected state is the accent fill. | `.sode__rrow { height: 2.25rem }`; `bl-chip--selected` |
| CS-04 | Chips, router list | settingsrouterlist.js:44 | K5 | medium | The router on show is `bl-chip--selected` (accent). It is the current item, so the accent is the wrong role. | `bl-chip--selected` used for location |
| CS-05 | Chips, search | searchbox.js:169; history.css:610-614 | O1, G3 | medium | Search chips differ from end chips: own padding and margin, same kit pill. | `.bl-chip.sode__search-chip` |
| CS-06 | Chips, desktop height | base.css:300-304 | K1, O1 | medium | End chip height is forced on desktop only with `4px` and `0.875rem` literals; phone chips are shorter. | `:root:not([data-layout="phone"]) span.sode__end` padding calc |
| CS-07 | Chips, Log filters | log.js:70, :168, :557; log.css:211-214 | O1, G3 | high | Log filter chips are 8px rectangular small buttons (`bl-btn--sm`). History filter set chips are pills. Same job, two looks. | class name `sode-log__chip` on a `bl-btn` |
| CS-08 | Chips, misc | protectpick.js:57; widgets.js:574; viaview.js:9, :15; tiepicker.js:85; mobile.js:344-354; orderedlist.js:133 | O1, G3 | medium | Seven more chip builders, each a plain kit pill with no shared Sode class. | no single `sode-chip` builder |
| CS-09 | Chips, class names | bookmarks.js:107, :111 | G3, S4 | low | `sode__chipbtn` is a plain `bl-btn` with no CSS; the name says chip. | dead hook class |
| CS-10 | Badges | 21 `bl-badge` uses in area JS; base.css:1194 | O1, G3 | medium | Badges are pills (99px) next to 8px-chip decisions. Owner rule covers chips only; flag for a decision on whether badges follow O1. | kit `bl-badge` unchanged |
| CS-11 | Level pick | base.css:184-222; desktop.css:381-395; levelbox.js:41 | O2 | high | Level pick is a kit button: 8px radius, 1px rim, grey plate, stripe at rest, fill clipped by the button's radius when on. Rounded and outlined. | `.sode__pick`, `.sode__lpick` are `bl-btn` |
| CS-12 | Level slot | base.css:184-222; base.css:449-453; levelbox.js:25-33 | O2 | medium | Slot is flat (good) but not square: height 1.5rem (or auto), width from label, so two-digit levels widen it. Room around the number differs per place. | `min-width` vs `height` mismatch; no 1:1 rule |
| CS-13 | Level swatch sizes | history.css:234-250; routers.css:185-190; log.css:107-112 | O2, G3 | medium | Four more swatch sizes: 9px unlabeled squares below 1000px, a width tied to label characters in Routers, a `space-7` height with padding in the Log. | per-screen overrides of `.sode__slot` |
| CS-14 | Level slot off state | levelbox.js:30; base.css:195-197 | O2, G5 | low | An off slot has a muted label and a stripe with no background, so it shows nothing but a number; row gaps differ from on slots. | `.sode__slot-none` has no rule beyond size |
| CS-15 | Tie picker | tiepicker.css:479-486 | O3 | high | Tie confirm wire is a filled bar in `--bl-tieline` off the panel pages. Identity fill; identity should be a role bar only. | `.sode-tieconfirm__wire { background: var(--bl-tieline) }` |
| CS-16 | Tie picker | tiepicker.css:210-214, :325-330 | O3 | medium | Chosen row dot ring and cable stroke are `--bl-tieline`. Kept by ALLOW (kitlook.test.mjs:130) but ALLOW predates O3. | map look kept as an exception |
| CS-17 | Tie picker | tiepicker.css:223-228 | O3, S1 | medium | Choice bars are green ("has it") and amber ("in use"). color-roles allows both, O3 says a normal state shows none. "Has it" is a normal state. | `.sode-tiepick__choice--has` |
| CS-18 | Tie picker | tiepicker.css:41, :44, :119, :195, :208, :306, :323, :329, :337, :316, :335, :126, :309, :332, :340, :488 | K1, K16 | low | Magic numbers: `3rem` gap and head height, `1.25rem` dot, `3.25rem` row, stroke widths 2, 9, 14, 3.5, dash `4 5`, `3 13`, gradient `3px 14px`, `0.15s`, `0.2s`, `0.4s`, `0.8s`, `0.9s` durations (kit has `--bl-motion-*`). | tie map written in raw units |
| CS-19 | Tie picker | tiepicker.css:216-219 | K4 | medium | Cursor ring is `3 x border-w` in `--bl-text-strong`. A second ring look next to the kit's accent focus ring. | `.sode-tiepick__step--focus .sode-tiepick__choice--on` outline |
| CS-20 | Tie picker | tiepicker.css:424-431 | K9, G3 | low | Take and Cancel set their own height (`--sode-h-action`) and `min-width: 9rem`. Other dialogs use plain kit buttons. | `.bl-btn.sode-tiepick__take`, `__cancel` |
| CS-21 | Status, History | history.js:244-262; statustext.js | S1, G5 | high | Failed, Found and partial-failure rows are plain words: `statusText` makes a bare `bl-status` with `data-tone`, and no CSS reads `data-tone`. A failed take has no red and no icon, only the word. | `data-tone` has no style; comment in statustext.js says "no colored square" |
| CS-22 | Tables, frame | index.html:196; log.html:79-80 vs index.html:593, :617 | K12, G3 | medium | History and Log tables sit bare in a scroll div with no frame; Protects and Tie lines sit in `bl-grid` with the kit frame. | `.sode__hist-scroll`, `.sode-log__scroll` vs `bl-grid` |
| CS-23 | Tables, density | index.html:196 vs log.html:80 | G3 | low | History is `bl-table`, Log and Settings tables are `bl-table--compact`. | different modifier per page |
| CS-24 | Tooltips | history.js:262-263; searchbox.js:160; index.html:103, :122; mobile.js:99, :105 | S3 | medium | Seven places set native `title`, so two tip looks show (browser tip and `bl-tip`). | `node.title =` and `title=` |
| CS-25 | Tooltips | core.js:12-19; tooltip.js:10; all `data-sode-tip` | K1 (kit), S3 | low | The kit's `bl-tip-host data-bl-tip` is never used; a Sode tooltip script draws `bl-tip` on the body. One look, but not the kit's mechanism. | tooltip.js |
| CS-26 | Action rows | history.css:54-71 | K10 | medium | History row actions are a `display: grid; grid-auto-flow: column; min-width: max-content` row that scrolls the table instead of wrapping; at Scale 130/150 it flips to rows. | `.sode__hist-actions` |
| CS-27 | Action rows | approvalcards.css:17-21; exportimport.css:18-21; history.css:904-908 | K10 | medium | `sode-approvals__actions`, `sode__xi-acts`, `sode-bm__add-row` are plain flex rows with no `flex-wrap` (add row wraps on phone only). | own flex rows instead of `bl-toolbar__group` |
| CS-28 | Action rows | routers.css:144-149; base.css `.sode__tielines-acts`, `.sode__tact-btns`, `.sode__pbar`; history.css:736-740, :850-856 | K10 | low | Seven more own button rows. Each wraps, so it works, but none uses the kit toolbar. | zero `bl-toolbar` uses in area JS (log.html header only) |
| CS-29 | Button state | history.js:338; log.js:459; logdownload.js:88; settingsrouterdetail.js:480 | K11 | medium | Four buttons swap their label while loading ("Loading...", "Preparing...", "Re-reading..."). No `bl-btn--async` or `--loading` exists in any JS. Width changes with the label. | label swap; `itemlinkview.js:27-39` pins `min-width` in px as a workaround |
| CS-30 | Numbers in prose | log.js:452 and log.html:69; approvalcards.js:60; tiepicker.js:607; log.html:35 | K8 | low | `bl-num` wraps sentences: "N rows shown, M in the log", "2:30 left", "Changed 5 s ago". | `bl-num` on text with words |
| CS-31 | Hex input | settingsform.js:142 | K8 | low | The Level colors hex field uses the text font; hex is code, so `bl-text-mono`. filtereditor.js:191 does it right. | missing `bl-text-mono` |
| CS-32 | Disabled, no reason | filters.js:361-367; tiepicker.js:395; importtab.js:64-65; savereview.js:168; bookmarkeditor.js:183 | K9, G6 | medium | Controls turn off with no hint. Set Delete, Send, Save as; tie picker Take; import Review; save review Get; Bookmarks add row when full. | bare `.disabled =` |
| CS-33 | Dialog sizes | base.css:334-339; history.css:275, :650, :749, :896; exportimport.css:3; tiepicker.css:5-10 | K1, G3 | medium | Seven dialog widths. Kit `bl-modal--md|sm` passed at accesspreset.js:35, inboxdialog.js:251, savereview.js:21, transferdialog.js:60, sendcopy.js:20 are overridden and do nothing. | `.sode__scrim > .bl-modal { min-width; width: max-content }` |
| CS-34 | Dialog position | exportimport.css:5-10; base.css:343-352 | G3 | low | Export & Import pins its top at `8vh`, Confirm at `12vh`, others centre. Three positions. | per-dialog `align-self`, `margin-top` |
| CS-35 | Magic numbers, em | history.css:321, :458, :464, :469, :500, :533, :548, :586, :915, :918, :978 | K1, K16 | medium | Eleven `em` literals for widths (`7.5em 12em`, `12em`, `15em`, `20em`, `16em`, `3em`). `em` follows the element's font size, not the root, so they move with control text size. | no tokens for field widths |
| CS-36 | Magic numbers, rem | history.css 25 decls, tiepicker.css 20, log.css 6, routers.css 7, exportimport.css 7 | K1 | low | About 65 literal size declarations (`14rem`, `8rem`, `40rem`, `16rem`, `100rem`, `3.2 *`, ...). | no shared width tokens |
| CS-37 | Magic numbers, ratio | history.css:55 | K1 | low | `--sode-act-min: calc(3.2 * var(--bl-control-h))`. | trial and error |
| CS-38 | Duplicate / dead CSS | history.css:718-723 (`sode__preset-grip`), :874-876 (`sode__pop-help`), :884-886 (`sode__preset-flag`) | G4 | low | Three rules for classes no JS or HTML uses. | leftovers |
| CS-39 | Duplicate CSS | exportimport.css:143-149 | G4 | low | `.sode__xi-help` is declared twice in a row. | merge miss |
| CS-40 | Rules that fight | history.css:636-643 | G2 | low | `min-height: var(--bl-control-h)` then the same property overridden to `--sode-h-action` (same value today). | override of override |
| CS-41 | `!important` | history.css:571-573 | K1 | low | `display: none !important` hides the key note when keys are off. | would need a more specific rule |
| CS-42 | Hook classes | web JS in area: about 60 `sode-` names with no CSS (e.g. `sode__hist-row--cur`, `sode__set--off`, `is-hi`) | G4 | low | Names look like styles but are hooks. `is-hi active` on `bl-menu__item` (presetpopup.js:94) marks the row with the kit's current look, not a Sode one. | no list of hooks |
| CS-43 | Phone rules | history.css (3 + 2 + 7), log.css (19), tiepicker.css (6) | K16, G3 | medium | Three ways to say "phone": `data-layout`, `data-bl-layout`, `max-width` media. They disagree when Layout is forced. | layout.js sets both attributes; media queries ignore the pref |
| CS-44 | Icons | core.js:831; index.html 13 plain `bl-icon` vs 3 `--sm` | K14 | medium | JS icons are 0.875rem by default; markup icons are 1.125rem. Rows that mix (Back, Clear) show two sizes. | `icon(name, sm = true)` |
| CS-45 | Icon buttons | bookmarkeditor.js:123; presetpopup.js:61; settingsform.js:110; index.html:109, :129, :187 | K9, K10 | low | Icon buttons: plain, ghost, ghost+sm, plain+ghost+sm. `--icon` is meant to be square at one size. | no helper for icon buttons |
| CS-46 | Button roles | areas using `Close`, `Remove`, `Edit` | K9 | low | Same label as default (`Close` 5), as `--sm` (`Close` 5), as `--ghost --sm` (`Remove` 3). | `btn(cls, ...)` callers pick freely |
| CS-47 | Headings | index.html:173, :204, :218, :220, :866; log.html:32 | G3 | medium | Six section heading looks (see Headings). | per page markup |
| CS-48 | Inline messages | log.html:73-75; index.html (bl-alert 5, bl-banner 4); JS bl-note 25, bl-alert 10 | K13, G3 | medium | Errors show as `bl-note`, `bl-alert`, `bl-banner`, a toast or `bl-hint`. | no rule for which |
| CS-49 | Banner | log.html:75; log.css:144-151 | K13, O4 | low | Plain `bl-banner` (no variant) with Sode padding. | `.sode-log__slot` |
| CS-50 | Tables with prose | settingstielines.js:153-154; settingsprotects.js:173, :199 | G4 | medium | Group heading rows hold hints and notes inside the table (`sode__pgroup-notes`, `sode__pgroup-head`). Explanations in tables. | colspan rows with `div` content |
| CS-51 | Tables, widths | base.css:699-710, :800-808 (`th` widths) | K1 | low | Column widths by `nth-child` (`5rem`, `6rem`, `7rem`, `20%`, `26%`, `10rem`). Break when a column is added. | `.sode__ptable`, `.sode__ttable` |
| CS-52 | Router status | settingsrouterdetail.js:263-268 | K6 | low | Builds `bl-dot--${s.state}` from a variable; color-roles asks for each class written in full. Also `statusinfo.js:111`. | template class |
| CS-53 | Log legend | log.html:38-41; base.css:1646-1650 | K6 | low | `<i class="sode-up__key">` painted squares as legend keys, not `bl-dot`. Kept by ALLOW for bars; legend keys are not bars. | `.sode-up__key` |
| CS-54 | Log table | log.css:95-99 | K15 | low | `max-width: 16rem; text-overflow: ellipsis` on a `td`. Ellipsis on table cells needs `display: block` or fixed layout; names may clip with no dots. 8 hand-written ellipsis rules in the area, `bl-truncate` used 6 times. | `.sode-log__name` |
| CS-55 | Touch targets | base.css:971-977 (`.sode__help` 1.5em); base.css:1596-1600 (`.sode-up__bar` 1px wide buttons) | K18 | low | Help button is 1.5em square (under 24px at small text). Uptime bar buttons can be 1px wide. | fixed `em` and `min-width: 1px` |
| CS-56 | Inline style | historypick.js:185-187 | O4 | low | JS writes `padding-left` and `padding-right` on the pick bar from pixels. | `bar.style.paddingLeft` |
| CS-57 | Window attr | history.css:272, :881 | K16 | low | `[data-layout="phone"] .sode__head-link` hides a link (3 rules use `data-layout`, 2 use `data-bl-layout` in the same file). | see CS-43 |
| CS-58 | Class naming | `sode__x`, `sode-x__y`, `sode-m__x` | G3 | low | Three prefixes for one app (`sode__`, `sode-log__`, `sode-bm__`, `sode-m__`, `sode-tiepick__`). | grew by page |

## Counts by cause

| Cause | Findings | Count |
|---|---|---|
| Chip and swatch never made to O1/O2 (kit parts used unchanged) | CS-01 to CS-14 | 14 |
| Identity color fills outside panel pages | CS-15 to CS-17 | 3 |
| Status, tooltip, message and heading variants | CS-21, CS-24, CS-25, CS-47, CS-48, CS-49 | 6 |
| Rows of actions outside the kit toolbar; button state; roles | CS-20, CS-26 to CS-29, CS-45, CS-46 | 8 |
| Dialog and table variety | CS-22, CS-23, CS-33, CS-34, CS-50, CS-51 | 6 |
| Magic numbers (rem, em, literal motion) | CS-18, CS-35 to CS-37, CS-55 | 5 |
| Dead, duplicate or fighting rules, hooks | CS-38 to CS-42, CS-58 | 6 |
| Phone mechanisms and icon sizes | CS-43, CS-44, CS-57 | 3 |
| Prose and disabled reasons | CS-30 to CS-32 | 3 |

Not a finding but a dependency: base.css:300-304 (chip height), base.css:184-222 (level pick and slot), base.css:334-339 (dialog size override) decide the look of this area and belong to the other agent's files.
