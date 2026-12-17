# Kit look allowances: a proposal

Status: the owner decided on 2026-12-16. Build all of it:

- A1, A2, A4, A5, A6, A9, A10 and A11: yes.
- A3: yes, with Option 2. The Level colors setting fills the level picks, the History slots and the Grid pie, so one color source everywhere.
- A7 and A8: yes, both, to match the 8082 boxes.
- Grid view (section 3): items 1 to 6, including the routed crosspoint tint in item 5.
- Record the decisions as "How to record it" says, at the end of this file.

## What was compared

| Build | Branch | URL | Code |
|---|---|---|---|
| kit-look (disliked) | `integration/kit-look` 8b282297 | :8080 | this worktree |
| belay demo (liked) | `integration/belay-ui` 2c074aa3 | :8082 | `.claude/worktrees/belay-demo` |
| main (before the kit) | `main` 8ca1e3ea | :8081 | `.claude/worktrees/kit-compare-main` |

All three ran against one simulator on :8910. Screenshots are from headless Chrome at 1600x900, dark and light. They are in `/private/tmp/claude-501/s/245097140565/scratchpad/shots/` (`live-8080-*.png`, `live-8082-*.png`). A reboot can clear that folder. The stored pairs on `origin/screens/kit-look` and `origin/screens/belay-ui` show the same things.

File references with no prefix are in this worktree (kit-look). References that start with `belay-demo:` are in the 8082 worktree.

## The short answer

The owner's "Kit wins everywhere" decision (ADR 0014 addendum, docs/adr/0014-belay-lab-ui.md:25) has five points. Point 4 says "Control heights are the kit's... The 4rem patch boxes and the 2.5rem action height go." Point 5 says the main page gets "kit inputs at the Density size". Those two points removed the things the owner now misses. Points 1 to 3 (kit parts, layout-only CSS, a short ALLOW list) did not cause the loss and can stay.

Most of the 8082 feel comes back with four changes on the main page composer:

1. Tall boxes again (64 px at Density 2). Height is layout, so the look test already passes it.
2. Large text in the boxes and on Take. This is a look and needs one ALLOW entry.
3. Level squares filled with their color when on. The fill is the kit's own `bl-level` swatch, made as large as the button by layout. Only the number's ink needs an ALLOW entry.
4. The big "Sode" title back. This is a look and needs one ALLOW entry.

The Grid view needs no exception. kit-look already draws it with the kit's crosspoint buttons, and 8082 does not. Section 3 lists the small gaps that remain.

## 1. Diagnosis by screen area

Measured sizes are at Density 2, Scale 100.

### Entry row (Source, Destination, Levels boxes)

| | 8082 | kit-look |
|---|---|---|
| Box height | 64 px | 36 px |
| Box text | 24 px (`--bl-text-xl`) | 14 px |
| Corners | 8 px on all four | 0 on the left, 8 px on the right |
| Role edge | a strip inside the border, so the border and focus ring go all the way round | the kit's `bl-rolebar--source`, which replaces the left border |
| Resting edge | bright (`--bl-text-muted`) | the kit's dim `--bl-edge` |
| + button | 47x64 | 36x36 |
| Arrow | 40x64, large glyph | 36x36 |

What 8082 does: `belay-demo:web/base.css:5` sets `--sode-h-field: 4rem`. `belay-demo:web/base.css:418` gives `.bl-input.sode__input` that height and `--bl-text-xl`. `belay-demo:web/base.css:496-517` draws the role strip. `belay-demo:web/base.css:48` (`.sode-well`) gives the bright edge.

What kit-look lost:

- web/index.html:97, 115 and 135. The three inputs lost the `sode__input` class. The rule that sizes them is still in web/base.css:197-199, and it now matches only the Grid panel's Levels box. So the main boxes fall back to the kit's 36 px.
- web/base.css:4. `--sode-h-field` now reads `--bl-control-h-lg` (44 px), not 4rem.
- The font size rule is gone, because `font-size` is a look (web/test/kitlook.test.mjs:15-22).
- The role edge is the kit's `bl-rolebar--*` on the input. It squares the left corners. That is the kit's own design, but next to the kit's rounded + button it looks cut off.

The boxes are the main thing an operator looks at and types in. At 36 px with 14 px text they have the same weight as the History filter boxes below them. Nothing on the page says "start here".

### Last and Next chips

8082 shows them as outline pills, smaller than the 64 px box under them. kit-look makes them `bl-btn bl-xpt bl-xpt--source` or `--dest` at the full 36 px control height (web/plans.js:669-670, web/desktop.js:303). They are as high as the box under them and filled with the role color, so they look like a second row of inputs that sits on top of the label. The phone already uses `bl-btn--sm` for the same chips (web/mobile.js:272).

### Levels

| | 8082 | kit-look |
|---|---|---|
| Pick, on | square filled with the level's color, dark number | the kit's latched button (`--bl-latch`, light grey in dark, near black in light) with a 2 px stripe of color |
| Pick, off | level color as an outline | the kit's resting button with the same stripe |
| Color source | the Level colors setting (`--sode-c`, `belay-demo:web/levelbox.js:10-14`) | the kit's `bl-level--01` to `--16` by position (web/levelbox.js:10-12) |

The default is all 17 levels on. So in kit-look the default view is 17 light grey buttons in dark theme, each with a thin line. That is the owner's "all white with little tiny lines". The code is web/levelbox.js:29-33 (the pick is `bl-btn bl-btn--sm` with `aria-pressed`), web/desktop.css:325-338 (the swatch is `--bl-space-1` high and 60% wide) and web/base.css:191-194 (the same for a Grid panel's picks and for level slots in History).

kit-look also split the color source. The picks and the History slots use the kit's signal colors. The routed pie in the Grid still reads the Level colors setting (web/gridpanellevels.js:60, web/levelbox.js:10-11). One level can have two colors on one screen.

### Take and Clear

8082: Take is 128x64 with 19 px text (`belay-demo:web/history.css:188-192`). Clear is 58x64. kit-look: both are 36 px high (web/history.css:165-168 keeps only the min-width). Take is the most important action in Sode and is now the size of "Edit" beside Bookmarks.

kit-look got the color right. Take is `bl-btn--commit`, the kit's amber fill, in both builds.

### Header and title

8082: the header row sits inside the 75rem page column, and a large "Sode" title (`h1.sode__mark`, `belay-demo:web/index.html:89`, `belay-demo:web/desktop.css:3-9`, 60 px bold) is centered over the boxes.

kit-look: the kit's `bl-toolbar` runs the full window width, with "Sode" as a 14 px `bl-toolbar__title` at the left edge (web/index.html:39). On a 1600 px window the toolbar starts at x=21 and the page column starts at x=211. Nothing in the toolbar lines up with anything in the page. This is a large part of "the alignment is all messed up".

### Result banner and its countdown

8082: a thin line under the Success alert counts down. kit-look: a separate 16 px high pill bar in the accent blue under the alert (web/base.css:1381). It is the brightest thing on the page for five seconds after each Take and reads as a progress bar, not as a countdown.

### "Not saved" banner

8082 fills it with amber. kit-look uses a plain `bl-banner` (web/index.html:62). The kit has `bl-banner--warn` for this.

### History rows

8082: each row is a bordered box, levels are small filled squares, and ends are outline boxes with a role strip. kit-look: a kit table row, levels are numbers over thin stripes (web/levelbox.js:17-24), and ends are the kit's crosspoint buttons in sage and khaki (web/routes.js:56-60).

The kit-look ends and the table row are good and are the kit's own parts. The level block is the weak part: 17 bold numbers with stripes of different widths look like underlined text, not like levels. It has the same cause as the picks.

### Sections

8082 has a rule above History and larger Bookmarks and History headings. kit-look has no rule and uses `bl-label` for all headings, so the page is one flat column of small text.

### Other pages

Settings, /log, the lock screen and the setup wizard look better in kit-look than in 8082. They are forms and tables, which is what the kit is built for. No allowance is proposed for them.

## 2. Ranked allowances

"Owner exception" means the change breaks a rule that is in force and needs a new ALLOW entry or an ADR change. "Kit-native" means it passes web/test/kitlook.test.mjs and web/test/kitseams.test.mjs as they are.

### A1. Tall composer boxes and buttons. Kit-native in the test, but reverses ADR point 4

- **Change:** Source, Destination and Levels inputs, the + button, the arrow, Take and Clear are one field height again. Set `--sode-h-field: calc(var(--bl-control-h) + var(--bl-space-9))` in web/base.css:4. That is 64 px at Density 2 and follows Density and Scale. Put `sode__input` back on the three inputs (web/index.html:97, 115, 135) and give `sode__add`, `sode__to`, `sode__patch` and `sode__clear-all` the same height.
- **Rule it bends:** ADR 0014 addendum point 4 and point 5. AGENTS.md has no line against it: `height` is in `LAYOUT`, and `--bl-control-h` and `--bl-space-9` are in `LAYOUT_TOKEN`. No ALLOW entry.
- **Kit-native route:** this is it. The kit's own large size (`bl-btn--lg`, `--bl-control-h-lg`) is 44 px, which is not enough. A height on a kit part through a `sode-` class beside it is what kitseams allows.
- **Size:** small. About 10 lines of CSS and 3 class names.
- **Risk:** low. Density 3 gives about 76 px, Density 1 about 56 px. At Scale 150 on a narrow window the Levels group already wraps (web/desktop.css:57-68). Check that the dropdown still hangs off the box. The phone has its own bar (web/mobile.css) and does not change.
- **Needs the owner:** yes, but only to change ADR point 4 to "kit heights everywhere but the main page composer".

### A2. Large text in the boxes and on Take. Owner exception

- **Change:** `font-size: var(--bl-text-xl)` on the three composer inputs. `font-size: var(--bl-text-lg)` on Take. Both are kit tokens, so they follow Density and Scale.
- **Rule it bends:** AGENTS.md "Sode CSS is layout only" (font is a look). Needs one ALLOW entry, for example `sel: /\.sode__input\b|\.sode__patch\b/, prop: /^font-size$/`.
- **Kit-native route:** none. The kit has no large field and no text size utility. `bl-btn--lg` changes height and padding only (web/vendor/belay-ui/css/bl.css:658-661). Add a KIT-FEEDBACK.md entry "No large field for a main entry box".
- **Size:** small. Two declarations and one ALLOW entry.
- **Risk:** low. A long name is cut earlier at 24 px, and the box already truncates. The phone already has an ALLOW entry for field font size.
- **Needs the owner:** yes. Without A2, A1 gives tall boxes with small text, which looks wrong. Decide A1 and A2 together.

### A3. Level squares filled with color. Mostly kit-native, one small exception

- **Change:** when a pick is on, its `bl-level` swatch fills the whole button. When it is off, the swatch stays a stripe. This is layout only:

  ```css
  .sode__lpick, .sode__pick { isolation: isolate; overflow: hidden; position: relative; }
  :is(.sode__lpick, .sode__pick)[aria-pressed="true"] > .bl-level { height: auto; inset: 0; position: absolute; width: auto; z-index: -1; }
  ```

  The same rule on `.sode__slot--on` fills the level slots in History, "Sending to" and the Confirm dialog. A trial with injected CSS on :8080 gave the 8082 look with the kit's rounded corners (`shots/proto-8080-dark.png`, `proto-8080-light.png`).
- **Rule it bends:** none for the fill. The number's ink does need a rule: the kit's pressed ink (`--bl-text-on-latch`) is made for the grey latch fill, and on amber or yellow signal colors it fails contrast. One ALLOW entry, `sel: /sode__(lpick|pick|slot)/, prop: /^color$/`, with the ink that 8082 computed for each color (`--sode-ink`, `belay-demo:web/levelbox.js:13`).
- **Kit-native route:** the fill is kit-native. The ink is not. Add a KIT-FEEDBACK.md entry "No level button, and no ink token for text on a signal color".
- **Second decision in A3:** which colors. Option 1 is the kit's 16 signal colors by position, as kit-look does now, with no more exceptions. Option 2 is the Level colors setting, as 8082 does. That needs `background` in the ALLOW entry too, because the color comes from a `--sode-c` custom property. The Grid pie already uses the setting, so Option 2 makes one color source. Option 1 makes the setting apply to almost nothing, and then the setting should go.
- **Size:** small for Option 1 (about 12 lines). Medium for Option 2 (levelbox.js, the ALLOW entry, History slots).
- **Risk:** medium. Check all 17 colors in dark and light for number contrast. Check the "on" and "off" difference with a color-blind filter: fill against stripe is a shape difference, so it holds. Check hover: the kit's hover fill is hidden under the swatch, so a pressed pick shows no hover. The focus ring is an outline and still shows.
- **Needs the owner:** yes for the ink entry and for the color source. Not for the fill.

### A4. The big "Sode" title. Owner exception

- **Change:** bring back `<h1 class="sode__mark">Sode</h1>` over the boxes (`belay-demo:web/index.html:89`).
- **Rule it bends:** "Sode CSS is layout only" (font size, weight, letter spacing). One ALLOW entry for `sode__mark`.
- **Kit-native route:** partly. `sode-logo` is already in ALLOW as a mask in the text color (web/base.css:1546). A wordmark drawn as an SVG mask and sized by layout needs no new ALLOW entry, only a new Sode-owned icon (web/sodeicons.svg, owner-approved names only). That is more work than text and gives the same picture.
- **Size:** small as text. Medium as a wordmark.
- **Risk:** low. It costs about 140 px of height. On a 750 px high window that pushes History down. 8082 had the same cost.
- **Needs the owner:** yes.

### A5. Header inside the page column. Kit-native

- **Change:** keep the kit's `bl-toolbar`, but limit its content to `--sode-main-w` and center it, so the lock chip and the icons start at the left edge of the Source box and the router status ends at the right edge of Take. If A4 is yes, drop the 14 px `bl-toolbar__title` (web/index.html:39) so the name shows once.
- **Rule it bends:** none. `max-width`, `margin` and `padding` are layout.
- **Size:** small.
- **Risk:** low. Check Scale 150 on a narrow window: the toolbar must still wrap (llms.txt, Toolbar).
- **Needs the owner:** no.

### A6. Smaller, quieter Last and Next chips. Kit-native

- **Change:** add `bl-btn--sm` to the desktop chips (web/desktop.js:303 passes no size to `lastClass`, web/plans.js:670). The phone already does this.
- **Rule it bends:** none.
- **Size:** one line.
- **Risk:** low. With A1 the chips are also much smaller than the box, so they stop looking like a second input.
- **Needs the owner:** no.

### A7. Brighter resting edge on the three composer boxes. Owner exception, optional

- **Change:** `border-color: var(--bl-text-muted)` on the three inputs only, as `.sode-well` did (`belay-demo:web/base.css:48`).
- **Rule it bends:** "Never override one in Sode CSS" in spirit, and layout only in the test. One ALLOW entry. KIT-FEEDBACK.md already has "Control edge and outline button are too dim" (line 93), which now says "Workaround: none".
- **Kit-native route:** none. `bl-input--valid` and `bl-field--ok` give a green edge, which has a different meaning.
- **Size:** small.
- **Risk:** low. Do not bring back `sode-well` on every field. It was on hundreds of controls and is what "Kit wins everywhere" removed.
- **Needs the owner:** yes. Try A1 and A2 first. A 64 px box with 24 px text may not need it.

### A8. Role strip inside the border, so the box keeps four round corners. Owner exception, optional

- **Change:** draw the source and destination edge as a background strip (`belay-demo:web/base.css:496-517`) in place of `bl-rolebar--*` on the input.
- **Rule it bends:** layout only (`background-image`). One ALLOW entry.
- **Kit-native route:** the kit's `bl-rolebar--source` is the kit-native route, and kit-look uses it. In the trial it looks acceptable on a tall box.
- **Size:** small.
- **Risk:** low.
- **Needs the owner:** yes. Recommended answer: no. Keep the kit's role bar and add a KIT-FEEDBACK.md entry that it squares the corners of an input.

### A9. Thin countdown line. Kit-native (already in ALLOW)

- **Change:** make `sode__banner-bar` a thin line joined to the bottom of the alert, as in 8082. `sode__banner-bar` is already in ALLOW (web/test/kitlook.test.mjs, "No countdown for a timed close").
- **Rule it bends:** none new.
- **Size:** small. **Risk:** low. **Needs the owner:** no.

### A10. "Not saved" in the kit's warn banner. Kit-native

- **Change:** `bl-banner bl-banner--warn` at web/index.html:62 and 761.
- **Rule it bends:** none. It follows the Colors rule: amber is caution.
- **Size:** two class names. **Needs the owner:** no, unless the neutral banner was a choice.

### A11. Section rule and headings. Kit-native

- **Change:** a `bl-divider` above History and `bl-section__title` for the Bookmarks and History headings.
- **Rule it bends:** none.
- **Size:** small. **Needs the owner:** no.

### Not proposed

- `sode-btn--fill` and `sode-btn--primary`. The kit's default `bl-btn` is already a filled button and looks right in kit-look.
- Square corners on the level picks. 8082 had them, but the kit's 8 px corners fit the rest of the page, and the owner asked for the Grid to be more rounded.
- Any change to a `--bl-*` token or a `bl-` class.

### What the owner must decide

| # | Allowance | ALLOW entry | ADR change |
|---|---|---|---|
| A1 | Tall composer | none | point 4: main page composer is exempt |
| A2 | Large text in boxes and Take | `font-size` on `sode__input`, `sode__patch` | point 4 |
| A3 | Ink on a filled level, and the color source | `color` (and `background` for Option 2) on picks and slots | point 3 already names "the level colors" |
| A4 | Big title | `sode__mark`, or a wordmark icon | new line |
| A7 | Bright edge (optional) | `border-color` on `sode__input` | new line |
| A8 | Role strip (optional, recommended no) | `background-image` on `sode__input` | new line |

A5, A6, A9, A10 and A11 need no decision.

## 3. Grid view

The owner's note says 8082 "did miss out on the grid view patch that needs to feel more rounded". The two builds differ here in the other direction from the main page:

- 8082 draws the Grid as a flat sheet: square cells with hairlines, and square name bars (`belay-demo:web/gridpanel.css:454`). See `shots/live-8082-grid.png`.
- kit-look draws every crosspoint as the kit's crosspoint button, `bl-btn bl-xpt` (web/gridpanelnodes.js:105). Source names are `bl-xpt--source` and destination names are `bl-xpt--dest` (web/gridpanelnodes.js:155, 162). Tie lines and protected destinations use `bl-xpt--tieline` and `bl-xpt--protected` (web/gridpanelnodes.js:89-90). The Sode CSS on them is position and size only (web/gridpanel.css:358-372). See `shots/live-8080-grid.png` and `live-8080-grid-zoom-dark.png`.

So kit-look's Grid is the kit's Routing section (web/vendor/belay-ui/css/bl.css:1997-2015) at scale, and it is the target. Keep it as it is. It needs no exception: the routed pie, the staged ring and the cursor are already in ALLOW ("Routing marks on a panel's crosspoints").

What still does not look like the kit, in order:

1. **Level picks on a Grid panel.** The Levels box at the top of a Grid panel uses the same grey latched picks (web/base.css:178-194, `origin/screens/kit-look:07c-panel-grid-dark.png`). A3 fixes them with the same rule.
2. **One color source.** The pie reads the Level colors setting and the picks read the kit's signal colors. After A3, both must read the same source. With Option 1 the pie moves to `--bl-signal-*`. With Option 2 the picks move to the setting.
3. **Take in the Grid popup.** It is a default 36 px `bl-btn--commit` (web/gridpopup.js:138). The Grid panel page already uses `bl-btn--lg` (web/gridpaneltake.js:9). Use `bl-btn--lg` in the popup too. Kit-native.
4. **"Sources" and "Destinations" corner labels.** They are small `bl-label` text with a role bar, placed at the far edges of the corner. Put them in the corner as two lines against the bars they name. Layout only.
5. **Routed crosspoint.** The kit has no routed state for a crosspoint, so Sode draws the pie. The kit names a token for this, `--bl-current-idle` ("muted tint of the current source", llms.txt Tokens). A tint on the whole routed button, with the pie on top, would make a routed crosspoint read as a lit button, which is closer to a hardware panel. This is inside the existing ALLOW entry for `sode-gridpanel__` routing marks. It is optional and a taste choice.
6. **Find boxes.** They are 36 px kit inputs with the role bar. If A1 is yes, leave these at the kit height. The popup is dense on purpose.

Speed: the crosspoints are already kit buttons in kit-look, so none of the above adds nodes. Item 5 adds one background per routed crosspoint. Check the 2500x750 panel after it.

## 4. Keep from the kit

kit-look got these right. Do not undo them when the allowances land.

- **The Grid.** Kit crosspoint buttons for cells and names (section 3).
- **Route ends as kit crosspoints.** History ends, Last and Next, and the Destination chips are `bl-xpt--source` and `bl-xpt--dest` (web/routes.js:56-60). They read better than 8082's outline boxes with a strip.
- **One button look.** Every button is a kit variant. No `sode-btn--` class (the last test in kitlook.test.mjs). 8082 had `sode-btn--fill` on 263 buttons.
- **Take is `bl-btn--commit`.** Amber fill in both themes with no Sode color.
- **The kit toolbar and its icon buttons.** Keep the part. A5 only places it.
- **Kit icons.** The arrow and the + are Lucide icons from the kit sprite, not text characters.
- **History as a kit table.** Rows line up in columns, and the selected row is the kit's.
- **Forms pages.** Settings, /log, lock, wizard and the panels list are kit forms, tables, tabs and modals.
- **Layout-only CSS and the look test.** Sode CSS went from 12,460 lines to about 10,200, and every look that remains has a reason in ALLOW. The allowances above add four to six entries to a list of about twenty. The rule stays; the list gets a "main page composer" family.
- **Density and Scale through kit tokens.** Every size proposed above is a kit token or a sum of kit tokens, so the prefs keep working. No fixed `4rem`.
- **Prefs, tips, big scroll bars, the churning-letter confirm.** Not touched.

## How to record it, if the owner says yes

1. Add an addendum to docs/adr/0014-belay-lab-ui.md: "The main page composer is Sode's own size." It changes point 4 and lists the ALLOW entries.
2. Change the AGENTS.md Frontend bullet that says Sode CSS is layout only: name the composer family as a kept look, with a link to the addendum.
3. Add the ALLOW entries in web/test/kitlook.test.mjs, each with `why` and `ref`.
4. Add KIT-FEEDBACK.md entries: no large field, no level button, no ink token for text on a signal color, role bar squares an input's corners.
5. Before the work is done, look at the main page and a Grid panel in dark and light, Density 1 to 3, Scale 130 and 150, and the phone.
