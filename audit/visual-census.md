# Visual census: one look per kind, across the whole app (VC-)

Base: 770374bd. Method: I opened 71 of the 263 shots (all of 800-808, every 3840x2160 and Density 3 shot, and a spread from each group 100-907 in light and dark). For each kind of element I list every look I saw, where, and which look the rubric calls right. I named causes from `audit/code-*.md` and the web sources only after I looked. Shot numbers are the prefixes in `audit/shots/index.md`.

Font note before K8: the kit's text font (Atkinson Hyperlegible Next, `--bl-font`) draws a slashed zero by itself, and Sode sets `--bl-font-num: var(--bl-font)` (base.css:18). So a slashed zero in prose ("level 0", "0 is off", "100%") is the text font and is not a K8 finding. Mono (`AHM`) shows only where `bl-text-mono`, `<code>`, `kbd` or the kit table's numeric cells use it.

## 1. Phone, 3840x2160 and Density 3

### Phone (800-808, 390x844, light only)

- **`data-bl-layout` is set. The sweep note is wrong.** layout.js:27-28 and prepaint.js:101 set `data-bl-layout="phone"` next to `data-layout="phone"`. index.html runs prepaint.js with layout. panel.html, panels.html and paneleditor.html load panelpage.js, which imports layout.js. The shots agree: in 805 Settings > This browser drops the two-column `bl-form` to one column (label, select, then "Save for me" under it). That is the kit rule `[data-bl-layout="phone"] .bl-form { grid-template-columns: 1fr }`. log.html loads log.js, which imports lock.js, which imports layout.js, so /log sets it too. code-main.md CM-002 and CM-003 ("nothing in Sode sets that attribute") are wrong for every page; drop them or re-test them as "rules that do fire" (VC-43). No shot shows /log on a phone.
- 800, 801 and 802 are the same picture. 802 ("Source step pressed") shows no Source step, so the capture missed that state or the press did nothing visible. Re-capture before anyone audits the phone compose flow.
- 800: History cards show level 1 as a tall green bar, 2-15 as a digit grid, and "16 17" wraps to a third row under the tall bar, left of the grid. The digit grid and the bar do not share a left edge (G1).
- 800: the header row is one nowrap line. The router address shows as "12..." and gives no tip on touch (K15: the full text must be reachable).
- 800: the History clear button is a faint disabled square with no reason (K9, G6). Cancel shows above Next when nothing has been started (G4).
- 803/804: the section list (Preferences, This browser, My user) sits right under Search settings. Its current item has a black bar on the **right** edge. Elsewhere the current item of a list has its bar on the **left** (806 panels list, 104 match list, 132 palette). See VC-30.
- 806: on /panels the header takes three rows (title; icons; Server, Router, address). The detail of the picked panel opens below the list, so the page scrolls a long way before the actions show. This is a panel page, so its colors are allowed.
- 807 (Buttons panel, phone): the cells are narrow strips about 40 px wide and 170 px high. "Zoom 1" breaks onto two lines. Most of the screen is empty. Take at rest has a faint label.
- 808 (Grid panel, phone): the corner label breaks as "DESTINA-TIONS" (K15). Clear and Take have different heights and font sizes in one row (G3, K11).
- Touch targets: every press target I measured is at least 24 px (K18 holds). The smallest are the bookmark editor's arrow and trash icons (about 30 px) and the History clear button (about 30 px).
- Phone keeps native scroll bars (S2 allows it). 805 shows a thin bar at the right edge.

### 3840x2160 (148, 356, 526, 718)

- **The root font does not grow.** Crops of 148 at full size show the same pixel sizes as 102 (1920): a 64 px patch box, the same Bookmarks heading, the same History row height. 718 (Grid panel) and 526 (/panels) are also at 100%. Only the main column gets wider (`--sode-main-w: max(75rem, 100vw - 69rem)`, base.css:16). No Sode code grows the html font size: a grep of web/*.js for `fontSize` and `innerWidth` finds only the lock title (lockbrand.js), panel cell text, tooltips and History placement, and web/*.css sets no root size. The only writer is the kit's prefs.js:45, from the Scale pref (empty at 100). So the AGENTS.md line "Above 2400 px the desktop root grows to 150% at 3840x2160 (Grid panel page 135%)" describes code that is gone. Either restore it or fix AGENTS.md and docs/agents/web-layout.md (VC-01).
- Result on screen: 148 is 1800 px of 12 px text in a 3840 px window. 526 uses about a third of the width and leaves the rest empty. In 356 the Settings column is 1/5 of the width and the nav floats at mid-left. 718 shows 50 source columns of tiny text.

### Density 3 at 1920 (149, 357, 527, 719)

- 149: the "Last 3 DSM1" chip covers the DESTINATION label ("DESTINA" shows). This also happens at Density 2 when the Last chip is long (222) (VC-05).
- 149: History route chips truncate to "11 Zo…", "3 DS…", "13 C…" and stack one above the other. The Undo button of every row is cut by the column's right edge (K10, K15) (VC-06).
- 357: Settings reflows cleanly. 527 is clean. 719: the Grid panel grows, and the header and level picks keep their alignment.

## 2. Component census

### Chips (O1: 8px radius, 1px dark rim, base fill, role bar)

| # | Look | Where (shots) |
|---|---|---|
| C1 | 8px rounded rect, **identity fill** (sage source, khaki destination), no rim, no role bar | History rows (102, 111, 123, 124), Staged list (110, 111), Sending to / Currently on (112, 122, 202), expanded History row (124) |
| C2 | Small version of C1: Last and Next chips beside the box labels, sage or khaki fill; the Levels one is neutral with a rim | 118, 122, 142, 149, 222 |
| C3 | Kit pill, static, light grey fill, soft rim, no role bar | Confirm plan (116), Tie line picker ends and Path (204), tie confirm (208), "Via TIE 1" (222) |
| C4 | Kit pill, clickable, light rim, page-tone fill, wide padding | Bookmarks strip (100, 102, 148) |
| C5 | 8px small latching buttons used as filter chips, some with a count ("All 3", "Sode's 0", "A 2") | /log Show filters (410, 411); Settings > Tie lines and Protects filters (216, 220) |
| C6 | Badge used as a chip (pill, tint, dot) | "Protect" (102, 122), "Missing" (100, 142), "Staged" and "2 staged" (108), "Online" (502) |
| C7 | Badge squeezed into a circle, text clipped | "Protected by another system (device 99)" (122) |

None of the seven is O1. The O1 reference, "the destination patch box", is the main page's Destination input: 8px, 1px dark rim, white fill, khaki bar on the left. C1 is nearest in shape but has an identity fill and no rim. Right look: C1's shape with the input's rim, white fill and a 5 px role bar (`bl-rolebar--source|dest|tieline`). Causes: code-main.md A-J and code-settings.md C1-C11. No Sode class gives the O1 look, and `sode__end--src/--dst` has no CSS.

### Level swatches (O2: flat fill, no rim, no radius, square, room around the number; the tall first cell keeps its place)

| # | Look | Where |
|---|---|---|
| L1 | Picker button, on: 8px radius, dark rim, color fill | main Levels (100), editor Cell tab (606), Grid panel (718, 719) |
| L2 | Picker button, off: 8px radius, rim, white, color stripe under the number | main Levels after typing (116, 122), Grid panel off levels (718, 719) |
| L3 | Flat fill, no rim, tight and a little wider than tall | History rows, Staged, Sending to, Currently on (110, 112, 124) |
| L4 | Plain digit, no fill, grey bar under the whole row | History rows for levels that are off (102) |
| L5 | Small flat square with room, one per hex field | Settings > Level colors (354, 356) |
| L6 | Flat squares that touch, no gap | Settings > Routers > Default levels (316) |
| L7 | Small flat rectangle, wider than tall | /log Level column (410) |
| L8 | Tall bar plus wrapped digit grid | phone History cards (800) |

Also, the tall first cell is inconsistent. "Sending to 1" in 112 shows level 1 as a bare "1" with no fill, but in 122 and 202 the same block shows a tall green cell. Right look: L5 (flat, square, room) used everywhere, with the tall first cell. Cause: code-main.md swatch table, looks 1-6 (`sode__pick`, `sode__lpick`, `sode__slot`). Every look but the slot has the kit button rim and radius.

### Buttons by role (K9)

| Role | Looks seen | Where | Right |
|---|---|---|---|
| Default | raised grey, 8px | everywhere | yes |
| Commit/Take | amber fill (Take, Take 2, Take (X), Save, Save 1 change) | 100, 110, 116, 208, 354, 902 | yes |
| Commit, disabled | grey with an amber rim (Save, Review (Enter), Take) | 204, 504, 606, 622, 718 | kit look; fine |
| Ok (green) | Make API client, Export, Finish, Approve, Open Sode | 346, 348, 406, 900, 414 | yes per color-roles.md (owner sign-off pending) |
| Danger | only on the armed panel Delete; the unarmed one is a ghost | 520 vs 502 | see VC-33 |
| Cancel | outline (white): Cancel in 116, 126, 142, 204, 208, 504, 900 | | yes |
| Cancel-like, other look | raised Close (130, 340, 342, 346, 348); raised Keep editing (354); text-only Cancel in the sign-in pad (136); Exit and Discard and exit as ghosts (304, 902) | | no: one cancel look |
| Ghost | Show all sources and Before (bold text), Remove as text (144, 340), Delete (502) | | yes, but see VC-34 |
| Icon | header icons (ghost); staged-list locate buttons (bordered); bookmark editor arrows and trash (ghost) | 110, 142 | mixed plates |
| Disabled | very faint text with no reason: Clear (100), Undo and Redo (422), Select All in the editor (606), Remove image | | K9: must stay readable and say why |

### Inputs, search boxes and their dropdowns

- Inputs: one kit field look, 8px with a 1px rim. Heights vary on purpose: patch boxes 64 px (ADR 0014), filter boxes at action height. The patch boxes draw their role bar inside the field as a gradient, so it is part of the field. Fine.
- Dropdowns (K3: same radius and rim as the input, overlay shadow):
  - D1 Source and Destination match list: 10px, shadow, full input width (104). Fine.
  - D2 Sign-in Name list: full width, shadow (136). Fine.
  - D3 Approval Name list: about 60% of the input's width, and it covers the PIN field under it (900) (VC-20).
  - D4 Settings search results: an in-flow list inside the nav column with no shadow or rim. It is cut at the column's bottom and has a little scroll bar (336) (VC-21).
  - D5 Palette: a modal with an input (132).
- The current row in D1, D2, D3 and D5 shows a dark left bracket bar. The Settings nav shows a right bar. See VC-30.

### Tables and their frames (K12)

| Look | Where |
|---|---|
| Row cards, no header, no frame, white rows on the page tone | History (102) |
| Kit table, uppercase header, hairlines, no frame | /log (410), Save review (354) |
| Form grid with uppercase column labels | Manage users (340) |
| Plain table with a horizontal scroll bar that shows with nothing to scroll | wizard step 3 (406) (VC-22) |
| Rows that are not a table (checkbox, name, size) | Export & Import (348) |
| Kit table with a dark 1px frame round the whole table, uppercase header, group rows that hold notes and buttons | Settings > Tie lines and Protects (216, 220) |

So there are two frame treatments for the same kit table: a dark outer frame (216, 220) and no frame (410, 354), plus the unframed History cards. In 216 the Tie lines header reads "FROM (DESTIN TO (SOURCE)": two header labels run into each other (VC-42).

### Section headings

| # | Look | Where |
|---|---|---|
| H1 | Bold sentence case after a full-width hairline | main Bookmarks, History (100) |
| H2 | Small uppercase muted label | patch box labels (100), dialog field labels (126, 142, 144), Settings inner labels ROUTER, CONNECTION, LEVELS, PAGE LOCKS (316, 322) |
| H3 | Uppercase muted, larger, with a rule under it | Settings topic bands PREFERENCES, ROUTERS (304, 316) |
| H4 | Bold sentence case with a role badge | Settings sections "Routers (Administrator)" (316) |
| H5 | Uppercase bold, darker | /panels "MY PANELS", "OPEN NOW" (502); editor "PAGES", "PAGE 1" (606) |
| H6 | Large bold headline with a count | editor "Sources 200" (622); /log "Router uptime" (410) |
| H7 | Uppercase card header | wizard "SET UP SODE", "ACCESS" (402, 406) |

H2 and H3 differ only by size and the rule. A Settings inner label (ROUTER) looks like a smaller topic band, so the three levels of Settings headings are hard to tell apart (G7). Right: kit `bl-section__title` for sections, `bl-label` for captions, one of each app-wide.

### Status words, dots and badges (K6, S1)

- Words only: History "OK", "External" (102); /panels "Not open", "All online" (502). Fine.
- Icon plus word: Server and Router in every header (circle-check); "Connected" in Settings (316). Fine.
- Dot plus word in a pill badge: "Online" (502), "2 staged" (108), the role badges "Administrator" and "Trusted" (304, 316, 322). A role is not a status, so it has no reason for a dot (K6, G4) (VC-24).
- Dot **and** icon plus word: "Missing" (dot plus warning triangle), "Protect" (dot plus shield), "1 change" (dot plus triangle), "Best" (dot plus star) (100, 102, 204). Two marks for one state (G4) (VC-25).
- One state, two looks: "Missing" is amber with a triangle on the strip (100) but a grey dot in the Bookmarks editor (142) (VC-26).
- Painted squares as a legend: /log uptime legend Up, Partial, Down, No data (410) (K6: use `bl-dot`) (VC-27).
- `bl-conn--error` "1 of 2 down" (222): right.

### Banners and alerts (K13)

| Look | Where | Right? |
|---|---|---|
| Inline full-width alert with title, close, green tint, countdown bar | Take success (118) | yes (sode-alert--routed) |
| Same, red | Take failure (122) | yes |
| Small centered amber box with an icon, not full width | Router B down (222) | no: a `bl-banner--warn` strip (VC-10) |
| Full-width red banner with a link diagram | Lost link (422) | yes, but "Sode server" stacks its icon above its word while the siblings are inline (G1), and the Reason line is mono prose (K8) |
| Green tinted alert in the toolbar | Grid panel "2 routes taken" (718) | panel page; fine |
| Amber full-width pill | tie confirm "Affected destinations: 1" (208) | a badge stretched to a bar; use `bl-alert--warn` (VC-11) |
| Red note text | "1 change not saved." (356, 357, 900, 902) | no: unsaved is caution (S1) (VC-08) |
| Amber note text | "Not saved. User "Cy" has no valid PIN." (356) | a refused save is a failure: red with the field note (VC-09) |
| Amber filled card | Approver card "Approval requested" (906) | no: color-roles lists approval cards as neutral (VC-12) |
| Neutral card | "Waiting for approval" (902) | yes |

### Dialogs: width, header, footer order

Widths seen (px at 1920): 316 (sign-in pad), 600 (review, export), 605 (share), 640 (filters, API clients), 705 (presets), 737 (confirm), 835 (bookmarks), 1030 (profile), 1090 (users), 1330 (keys), 1475 (tie picker and tie confirm). That is 11 widths. The kit's `--xs|sm|md|lg` sizes do nothing because base.css:334-339 forces `min-width: 37.5rem; width: max-content` (code-settings CS-33).

Headers: plain title (most); title plus info at the right (204 "A → B, for B.4", 208 "1 tie line"); title plus a button (144 Preset Organizer); no header and a centered "Sode" (136, 146).

Focus outline: in 126, 130, 142, 144, 204, 208, 340, 342, 346, 348 and 504 the whole modal has a thick accent outline. 116 (Confirm), 354 (Review) and 900 (Approval) have none. One dialog kind, two looks (K4, G3) (VC-17).

Footer order (kit: cancel left, confirm right; `--end` for a single action):

| Order | Where |
|---|---|
| Cancel left, main action right | 116, 354 (Keep editing), 504, 900 |
| Extra action left, Cancel and Save right | 126 (Clear all), 208 (Back) |
| Note left, Cancel and Save right | 142, 204 (key hints) |
| Cancel and Save both right | 144 |
| Close, then Back up everything, then Export, all right | 348 (cancel not at the left) |
| Close alone at the end | 130, 340, 342, 346 |

Fixed height with empty space: 208 (tie confirm, about 520 px empty) and 340 (Manage users).

### Empty states (K17)

"History is empty" (100), "No panels yet. Press New panel to make one." (418), "No API clients" (346), "None saved." (342), "No instances since Sode started" (502), "No item is Broken or Name moved." (316). Six plain muted lines in four sizes and three places (centered, left, under a heading). None uses `bl-empty`. Only 418 says what to do. 100 has no period (VC-28).

### Tooltips (S3)

One tip shows in the shots (134). It is the kit look: a light bubble with a rim and shadow, under its control. One variant, so nothing to compare. The capture has no tip on a panel page or in dark mode.

### Scroll bars (S2)

- Page big bar at the right, always on (122, 124, 220). Right.
- Big bar inside a dialog body (130). Right.
- Tie line picker: a big bar in the middle of the dialog, 20 px right of the choices, over empty space (204). It reads as a divider, not a scroller (VC-23).
- Little bar in the Settings search results (336). Right for a small list, but the list itself is cut (VC-21).
- A horizontal bar under the wizard's access table with nothing to scroll (406) (VC-22).
- Grid popup and Grid panel: big bars at the right and bottom (108, 718). Right.
- Phone: native thin bars (805, 806). Right.

### Toolbars and page headers

| Page | Brand at left | Header width |
|---|---|---|
| Main (100) | none (the big "Sode" title is in the page) | fixed to the 75rem column |
| Settings (336) | "Sode" | full window |
| /panels (418) | "Sode Panels" | full window |
| /log (410) | "Sode Communication Log" | full window |
| Editor (606) | "Sode Panel Editor" | full window |
| Panel (706) | none, panel name | full window |
| Wizard (402) | "Sode" | full window |

The main page's header items line up with its column (x = 380 at 1920). Settings is in the same index.html, yet its header starts at x = 20 (G3) (VC-29). When the page locks (146), "Signed in as Ana" and the lock icon drop about 18 px and sit on the header's bottom edge (G1) (VC-16).

### Counts in labels (K8)

The text font has slashed zeros, so counts in prose look the same as numbers (see the font note). Mono shows only in times, bytes and sizes (log, Export & Import, History times), which is right. The only odd ones are the editor's "Sources 200" and "Destinations 120" (622): the count is a headline at heading weight, while every other count in the app is small text in a sentence ("STAGED 2 routes", "1 selected", "6 rows shown, 44 in the log") (G3, low). /log "99.4% up, 0 drops" sits in bold beside a set of buttons, while /panels shows the same fact as "Last 24 hours: 100% up, 0 drops" in muted text (502) (G3, low).

### Icons (K14)

- Header icons are one size. Fine.
- Server and Router are two glyphs each (device plus state), at the same size. Fine.
- Undo and Redo icons are about 12 px inside buttons. Launch, Edit, Push and Share icons on /panels are about 14 px (102 vs 502). Mixed icon sizes in one kind of button (low).
- The lost-link "Sode server" node puts its icon above its word, while its siblings are inline (422) (G1).
- The Bookmarks strip's "Rundown" chip has the external-link icon touching the word (100).

## 3. Color census outside panel pages, normal healthy state (O3, S1)

| Color | What shows it | Shots | Allowed? |
|---|---|---|---|
| Sage and khaki fills | every route chip (History, Staged, Sending to, Currently on, Last and Next) | 102, 110, 112, 118, 111 (dark) | **No (O3)**: role bar only (VC-02) |
| Sage and khaki fills | Grid popup source and destination headers, khaki bands on staged rows | 108, 109 | **No (O3)**: the Grid popup is on the main page, not a panel page (VC-03) |
| Level colors | level picks and slots; /log Level column; Settings Level colors and Default levels | 100, 316, 410 | yes (identity, O2) |
| **Green level 1** | level 1 is #7ae85a, a bright green, and it is the tall first cell on every row | 100, 102, 410, 800 | allowed by the docs (Level is an identity color that "can always show"), but it collides with S1 "green routed only": the tall green cell on every History row reads as routed or ok. Owner decision (VC-04) |
| Amber | Take at rest | 100 | yes (every Take) |
| Amber | "Protect" badge on an External History row (another device's Protect) | 102, 122 | doubtful. An external Protect is a fact, not a warning on this page, and Sode's own Protect uses a plain badge (color-roles.md "Info is neutral") (VC-13) |
| Amber | "Missing" bookmark | 100 | yes (warning) |
| Amber | approver card fill | 906 | no (VC-12) |
| Red | "1 change not saved." | 356, 357 (after a refused Save); 900, 902, 907 (waiting for approval) | allowed after a refused Save (color-roles.md: "A failed save shows in red in the note"); no while the save only waits for approval (VC-08) |
| Purple | /log uptime strip almost all purple while the summary says "99.4% up" | 410, 411 | allowed job (no data), but the strip and the words disagree (G5) (VC-19) |
| Accent | focus rings, the modal outline (VC-17) | 126 | yes for focus |
| Slate (tie line identity) | the chosen tie line card is filled: tiepicker.js:650 adds `bl-xpt--tieline` to the chosen card; a 3-border-wide `--bl-text-strong` outline is the cursor (tiepicker.css:216-219) | 204 | **No (O3)**: an identity fill outside a panel page, though color-roles.md allows it. The outline is a second ring look next to the kit focus ring (K4) (VC-41) |
| Dark latch | log filter toggles, Visual/Code, Level numbering, Only me | 126, 316, 410, 504 | yes (`--bl-latch`) |
| Green | Success alert; ok buttons | 118, 346 | yes |

Dark mode (109, 111, 123, 411, 907) shows the same set: darker sage and khaki chips with light ink (111, 123), the Grid popup identity fills (109), the clipped Protect circle (123), the red "1 change not saved." and an olive approver card with an amber rim (907). In dark mode the latched log filters turn light grey and are less clear than in light (411 vs 410, G5, low).

## Findings

| id | area | screenshot or file:line | rule | severity | what is wrong | likely cause |
|---|---|---|---|---|---|---|
| VC-01 | Whole app, large windows | 148, 356, 526, 718; base.css:16; vendor prefs.js:45 | K16, AGENTS.md | high | At 3840x2160 the root font stays 100% (Grid panel too). Text is 1920-size in a 4K window, and pages use a third of the width. AGENTS.md says it grows to 150% (135% on the Grid panel). | The growth code is gone; only `--sode-main-w` widens. Restore it or fix AGENTS.md and web-layout.md |
| VC-02 | Route chips, main page | 102, 110, 112, 118, 124 | O3, O1 | high | Source and destination chips have sage and khaki fills, no rim and no role bar. | `bl-xpt--source/--dest` buttons used as route ends (code-main H) |
| VC-03 | Grid popup | 108, 109 | O3 | high | The main page's Grid popup has panel colors: identity headers, a routed tint, staged bands. It is not a panel page. | gridpopup reuses gridpanel.css looks |
| VC-04 | Level colors | 100, 102, 410, 800 | S1, K7 (owner decision) | medium | Level 1's default color is bright green, the same family as routed green. Every History row starts with a tall green cell, which reads as routed or ok. The docs allow it (Level is identity), so this is a conflict for the owner to settle, not a role break. | Default level color table (Settings > Level colors #7ae85a) |
| VC-05 | Patch box labels | 149, 222 | G1, K15 | medium | A long Last chip covers the DESTINATION label. | Last and Next chips placed over the label row with no room |
| VC-06 | History at Density 3 | 149 | K10, K15 | high | Route chips truncate to 3 letters and stack. Undo is cut off at the right edge. | History row grid `min-width: max-content` (code-settings CS-26) |
| VC-07 | Chips, all | 102, 116, 204, 100, 410, 108, 122 | O1, G3 | high | Seven chip looks (C1-C7); none is O1. | No Sode chip class (code-main A-J, code-settings C1-C11) |
| VC-08 | Settings save note | 900, 902, 907 | S1 | medium | "1 change not saved." stays red while the save only waits for an Administrator's approval. Nothing failed; this is caution. (After a refused Save, as in 356 and 357, red is allowed.) | save bar note keeps the error tone through the approval wait |
| VC-09 | Settings field note | 356 | S1, K13, G3 | medium | One refused Save, two tones: the field note "Not saved. User "Cy" has no valid PIN." is amber while the save bar's "1 change not saved." is red. color-roles.md says a failed save is red in the note. | field note class |
| VC-10 | Degraded banner | 222 | K13 | medium | "Router B is down" is a small centered amber box, not a full-width `bl-banner--warn`. | degraded strip markup |
| VC-11 | Tie confirm | 208 | K13, G3 | medium | "Affected destinations: 1" is a warn badge stretched to full width. | badge used as an alert |
| VC-12 | Approver card | 906 | S1, docs/color-roles.md | medium | The approver card has an amber fill. color-roles.md lists approval cards as neutral. | approvalcards.css |
| VC-13 | History External row | 102, 122 | S1 | medium | Another device's Protect shows as an amber badge with a dot and a shield on a healthy row. | `bl-badge--warn` on the Protect chip |
| VC-14 | Level swatches | 100, 116, 316, 410, 800 | O2 | high | Eight swatch looks (L1-L8). Only Settings > Level colors is near O2. Rims, radius and stripes on the picker. | `sode__pick`, `sode__lpick`, `sode__slot` (code-main swatch table) |
| VC-15 | Tall first cell | 112 vs 122, 123 | O2, G3 | medium | When level 1 is off, "Sending to" shows it as a bare digit and the tall cell is gone (112). When it is on, the tall cell shows (122). O2 says the tall cell keeps its place. | `sode__slot-none` drops the first cell's box |
| VC-16 | Header when locked | 146 | G1 | low | The lock icon and "Signed in as Ana" drop onto the header's bottom edge. | lock overlay header layout |
| VC-17 | Dialogs, focus | 126, 130, 142 vs 116, 354, 900 | K4, G3 | medium | Most dialogs get a thick accent outline round the whole modal. Confirm, Review and Approval do not. | focus lands on the modal element in some dialogs |
| VC-18 | Dialogs, footers | 348, 130, 340, 354, 136, 144 | K9, G3 | medium | Six footer orders. Close is a raised button in some dialogs and Cancel an outline in others. Export puts Close among the right-side actions. Keep editing is raised, not outline. | per-dialog footer markup |
| VC-19 | /log uptime | 410, 411 | G5 | medium | The strip is almost all "No data" purple while the words say 99.4% up. | bars before Sode started counted as no data |
| VC-20 | Approval dialog | 900 | K3 | medium | The Name dropdown is narrower than its input and covers the PIN field. | match list width not tied to the input |
| VC-21 | Settings search | 336 | K3, S2 | medium | The results list sits in the nav column with no overlay rim or shadow and is cut at the column's bottom. | `settingstoc` search list in flow |
| VC-22 | Wizard step 3 | 406 | S2, G4 | low | A horizontal scroll bar shows under the access table with nothing to scroll. | bigscroll on a box with no overflow |
| VC-23 | Tie line picker | 204 | S2, G1 | medium | The big scroll bar stands in the middle of the dialog, away from the content it scrolls. | scroller width narrower than the dialog |
| VC-24 | Role badges | 304, 316, 322 | K6, G4 | low | "Administrator" and "Trusted" badges carry a status dot. A role is not a status. | `bl-badge` with `bl-dot` |
| VC-25 | Badges | 100, 102, 204 | G4 | low | Badges show a dot and an icon for one state (Missing, Protect, 1 change, Best). | `sode__status-badge` adds a dot before the icon |
| VC-26 | Missing bookmark | 100 vs 142 | G3 | medium | "Missing" is amber with a triangle on the strip and grey with a dot in the editor. | two builders |
| VC-27 | /log legend | 410 | K6 | low | The legend uses painted squares, not `bl-dot`. | log.css legend |
| VC-28 | Empty states | 100, 418, 346, 342, 502, 316 | K17, G3 | low | Six empty-state lines in four sizes and three places; none is `bl-empty`; most do not say what to do. | plain text per screen |
| VC-29 | Page headers | 100 vs 336, 410 | G3 | low | The main page header is boxed to the column. Every other page, Settings included, runs full width with a brand at the left. | main page bar width rule |
| VC-30 | Current-item bar | 803, 304 vs 104, 132, 806 | G3, K5 | low | Settings nav marks the current item with a right-edge bar. Menus, the palette and the panels list use a left bar. | settingstoc current style |
| VC-31 | Protect badge in Currently on | 122 | K15 | high | "Protected by another system (device 99)" is squeezed into a circle and cut. | badge in a fixed-width slot |
| VC-32 | Disabled buttons | 100, 422, 606 | K9, G6 | medium | Disabled Clear, Undo, Redo and Select All are near-invisible and give no reason. | kit disabled look plus no hint |
| VC-33 | Delete on /panels | 502 vs 520 | K11 | medium | Delete is a small ghost and turns into a wide red button when armed. The control changes size and plate. | panelslist armed state swaps the class |
| VC-34 | Remove actions | 142 vs 144, 340 | G3 | low | Remove is a trash icon in Bookmarks and a bare word in Presets and Manage users. | per-editor markup |
| VC-35 | Settings forms | 304 vs 357, 342 | G3 | medium | This browser uses label-left rows. Everyone's defaults and the profile dialog use a 3- or 2-column stacked grid for the same settings. | `bl-form` vs `bl-fields` per section |
| VC-36 | Settings headings | 316, 322 | G7 | medium | Inner labels (ROUTER, LEVELS) look like smaller topic bands. Three heading levels are hard to tell apart. | H2 and H3 share uppercase muted style |
| VC-37 | Dialog widths | 136-504 | G3, O4 | low | 11 dialog widths. The kit sizes do nothing. | base.css:334-339 (code-settings CS-33) |
| VC-38 | Phone Grid panel | 808 | K15, G3 | low | "DESTINA-TIONS" breaks mid-word. Clear and Take differ in height and font. | corner label width; head button sizes |
| VC-39 | Phone History card | 800 | G1 | low | "16 17" wraps under the tall level 1 bar, not under the digit grid. | phone slot grid |
| VC-40 | Capture gap | 800-802 | none (process) | low | 802 is the same picture as 800. The phone Source step is not captured. | auditcapture_browser_test.go step for 802 |
| VC-41 | Tie line picker | 204; tiepicker.js:650; tiepicker.css:216-219 | O3, K4 | medium | The chosen tie line card gets the slate tie line fill (`bl-xpt--tieline`) on a non-panel page, and a thick `--bl-text-strong` cursor ring that is not the kit focus ring. | `bl-xpt--tieline` toggled on the chosen card |
| VC-42 | Tie lines table | 216 | K15, G5 | medium | The header labels "FROM (DESTINATION)" and "TO (SOURCE)" run into each other: "FROM (DESTIN TO (SOURCE)". | column widths too narrow for the header words |
| VC-43 | Audit docs | code-main.md CM-002, CM-003 | none (process) | medium | Contradicted: `data-bl-layout="phone"` is set on every page (layout.js:27-28, prepaint.js:101; panelpage.js and lock.js import layout.js), and 805 shows the kit's phone `bl-form` rule firing. The kit phone rules do apply. | stale sweep note; drop or re-scope before merging findings |
| VC-44 | Settings tables, frame | 216, 220 vs 410, 354, 102 | K12, G3 | low | Tie lines and Protects tables have a dark outer frame. The /log and Save review tables have none, and History is unframed cards. | `bl-grid` frame vs bare `bl-table` |

## Patterns

1. **No shared Sode part for the two owner-defined things.** Chips (O1) and level swatches (O2) are rebuilt per screen from kit parts (xpt button, pill chip, badge, small button). That gives 7 chip looks and 8 swatch looks. One `sode-chip` (O1) and one `sode-level` (O2), used by every builder, clear VC-02, VC-07, VC-14, VC-15 and most of VC-31.
2. **Identity color leaks to non-panel pages.** O3 is strict, but the main page shows sage and khaki fills on every route end and on the whole Grid popup, and the Tie line picker fills the chosen card with slate. In each case the cause is a panel part (`bl-xpt--*`, gridpanel looks) reused on a non-panel page.
3. **Green has two jobs by accident.** Level 1's default color is the routed green, and level 1 is the tall first cell on every row. A non-green first palette color fixes it without touching S1. The docs allow it today, so the owner decides.
4. **Status color picked per screen, not per meaning.** The save note stays red during an approval wait. A refused save is red in the save bar and amber in the field note. An approval card is amber. An external Protect is amber. Each builder picks a tone, so color-roles.md's table is not the source. A kind-to-class table (color-roles.md already asks for one) would remove VC-08, VC-09, VC-12 and VC-13.
5. **Dialogs have no frame.** Width, header extras, focus outline and footer order differ in nearly every dialog because base.css overrides the kit modal sizes and each dialog builds its own footer. One dialog helper with kit sizes and a fixed footer order (cancel left, actions right) removes VC-17, VC-18 and VC-37.
6. **Large and dense screens are not tested.** At 3840 nothing scales. At Density 3 the History row overflows and labels collide. Both are layout failures that show up only at sizes CI does not look at.
7. **Small overlays are built by hand.** The match list, the approval name list and the Settings search list each place and size themselves. Two of the three break K3.
