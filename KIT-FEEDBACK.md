# Kit feedback

Feedback on Belay Lab UI from this application. Agents and people add entries. A person reads this file and reports the entries as issues on `belaylab/ui`. Agents do not open issues.

Add the newest entry at the top. Copy the template for each entry. Keep each entry short. Give a file and a line.

## Entry template

```markdown
### <date> · <type> · <component or rule>

- **Kit version:** <from web/vendor/belay-ui/VERSION>
- **Where:** <file:line in this repository>
- **What happened:** <what the kit or its docs did, in one or two sentences>
- **What was expected:** <what should happen>
- **Workaround:** <the sode- CSS or code that you wrote, or "none">
- **Found by:** <agent | person>
- **Reported:** <no | issue link>
```

Types:

- `doc`: a rule in `GUIDE.md` or `llms.txt` is wrong or not clear.
- `gap`: the kit has no class, token or script for a need, and you wrote your own.
- `data`: a component broke with real data, for example a long name or a long list.
- `agent`: an agent did the wrong thing because of the kit, and a person corrected it.
- `look`: the screen is hard to read or to operate, for example spacing, contrast or a small target.

## Entries

### 2026-12-31 · gap · A page cannot turn off Scale Auto

- **Kit version:** 0.2.5
- **Where:** web/docs/docs.js
- **What happened:** Auto is now the default Scale in `prefs.js`. A page that wants fixed steps has no way to say so, but for a stored choice that the operator did not make.
- **What was expected:** A default that the page sets, for example an attribute on `<html>`.
- **Workaround:** The Docs store Scale 100 when the scale is Auto. The other pages always write Sode's own Scale.
- **Found by:** agent
- **Reported:** no

### 2026-12-21 · gap · Uptime history bar: dark cockpit, second cue, axis

- **Kit version:** 0.2.2
- **Where:** web/base.css (`.sode-up__*`), web/uptime.js (`fullSummary`, `fitPreset`, `axisLabels`), web/uptimebars.js (`uptimeAxis`), web/statusinfo.js (`strip`)
- **What happened:** GUIDE.md section 4 names the dark cockpit colors, but the kit has no history bar, so Sode filled these gaps itself:
  - Fills are the lamp tokens: ok `--bl-lamp-ok` (grey), warn `--bl-lamp-warn`, error `--bl-lamp-error`, no record `--bl-lamp-idle` (purple). No `data-bl-status="traditional"`.
  - Second cue: warn and error fill the whole bar, ok and no record fill only the lower 55% (`--sode-up-low`). The cue is a fill height, not a box height: a shorter box moved its tip and its click target, so each box stays full height and paints a `linear-gradient`.
  - Axis: the kit has no axis part. `sode-up__axis` is three `bl-hint bl-num` spans in a grid (start, middle, "now"), hidden from screen readers since the strip's label has the times.
  - `role="img"`: the status box and /panels strips are images with the summary as their label. On /log each bar is a button that opens its slot, and `role="img"` would hide those buttons from screen readers. There the strip is `role="group"` with the same summary in its `aria-label`.
  - Window: the strip picks 1 h, 6 h or 24 h, the longest that the record fills, once per page load. It never picks 7 or 30 days by itself, since a long bar hides a short drop. A record shorter than 1 h still shows some purple, and the "Recorded … of 1 h" text says why. The status box has no window chips (it closes when the pointer leaves it), so it uses only the picked window.
  - The hover box with two or more routers leaves out the axis and uses a one-line summary, since that box must never scroll. The router list shows both.
- **What was expected:** A kit history bar with lamp fills, a non-color cue for warn and error, a time axis and an image or group pattern for screen readers.
- **Workaround:** the `sode-up__*` classes above (web/test/kitlook.test.mjs ALLOW, Uptime graph).
- **Found by:** agent
- **Reported:** no

### 2026-12-21 · doc · Connected dot was idle purple

- **Kit version:** 0.2.2
- **Where:** web/statusinfo.js (`paintState`)
- **What happened:** A Connected router had no status word color, and the code fell back to `bl-dot--idle`, so Connected showed purple. GUIDE.md says only that ok is grey; it does not say that a dot for a normal state is `bl-dot--ok` and never idle.
- **What was expected:** GUIDE.md section 4 says a normal state's dot is `bl-dot--ok`, and idle is only for "no data" or "not known".
- **Workaround:** `paintState` falls back to `bl-dot--ok`.
- **Found by:** person
- **Reported:** no

### 2026-12-17 · gap · No chip with a role bar

- **Kit version:** 0.2.2
- **Where:** web/sodeparts.css (`sode-chip`); web/routes.js (`endShow`, `endButton`), web/plans.js (`lastClass`)
- **What happened:** The kit chip is a pill with a 2px light rim and no role. A route end needs a role (source, destination, tie line) without a fill outside panel pages (dark cockpit), and the role bar goes only on a row, a panel or a field. So each place picked a different kit part and Sode had seven chip looks.
- **What was expected:** A chip with 8px corners, a 1px dark rim, the base fill and an optional role bar on the left (`--bl-rolebar-w`, source, destination or tie line color), the same at rest whether it can be pressed or not.
- **Workaround:** `sode-chip` and `sode-chip--src|dst|tie|sm` in web/sodeparts.css (ADR 0015). The role bar is the role strip inside the rim, as on an input (The role bar squares the corners of an input). A pressable chip is also `bl-btn` for the kit's hover, press and latched look.
- **Found by:** agent
- **Reported:** no

<!-- Add the newest entry below this line. -->

### 2026-12-19 · look · The menu and vertical tab marks

- **Kit version:** 0.2.2
- **Where:** web/vendor/belay-ui/css/bl.css (`.bl-menu__item.active`, `.bl-tabs--vertical .bl-tab.active`); web/sodeparts.css (cursor and location marks)
- **What happened:** The active menu item's mark is an inset shadow on a round row, so it bends into a bracket at the left edge. It is `--bl-current` (white in dark), so a keyboard cursor in a match list looks like a location mark. The vertical tab puts its mark on the right edge.
- **What was expected:** A straight bar on the left, inside the round corners, for both. A keyboard cursor (the row a key acts on) in a color that is not the location color.
- **Workaround:** `sode-cursor` beside `.active` on a cursor row (and the panel editor's, Tie line picker's and Grid popup's cursor rows) draws a full-height `--bl-rolebar-w` bar and a 16% wash of `--bl-status-override` as backgrounds (owner 2026-12-19, O7). The kit has no override wash token, so the wash is a `color-mix`, as the kit's alert fill is. `sode-here` on the current Settings section or Page draws a straight `--bl-accent-bar-w` bar inset by `--bl-radius-control`, and gives the vertical tab round ends; `sode-within` on the topic that holds it draws the bar in `--bl-text-muted`. The kit has no mark for an item that contains the current one.
- **Found by:** person
- **Reported:** no

### 2026-12-19 · look · A disabled ghost button gets a plate

- **Kit version:** 0.2.2
- **Where:** web/vendor/belay-ui/css/bl.css (`.bl-btn:disabled` after `.bl-btn--ghost`); web/orderedlist.js
- **What happened:** `.bl-btn:disabled` is more specific than `.bl-btn--ghost`, so a disabled ghost icon button has the control plate. A row of ghost icon buttons with some off mixes plain and plated icons.
- **What was expected:** A disabled ghost button stays transparent.
- **Workaround:** The row buttons of Sode's ordered lists (Pages, Grid lists) are plain `bl-btn bl-btn--icon`, plated whether on or off.
- **Found by:** person
- **Reported:** no

### 2026-12-19 · gap · No motion for a part that opens on hover

- **Kit version:** 0.2.2
- **Where:** web/base.css (`sode__hist-more`, `sode-fade-out`, `sode__banner`)
- **What happened:** The kit's motion classes (`bl-enter`, `bl-toast--leaving`) are for an arrival and a leave. A result that opens its row, a Load more button that fills and a popup that fades out get no motion from them.
- **What was expected:** A kit class or a documented pattern for a part that grows open in place, with the motion tokens.
- **Workaround:** Sode's own transitions and keyframes on the kit's motion tokens (kitlook ALLOW "Motion restored" and "Pull to load", owner 2026-12-19).
- **Found by:** person
- **Reported:** no

### 2026-12-22 · gap · No table row for a failure

- **Kit version:** 0.2.2
- **Where:** web/sodeparts.css (`sode-role--failed`)
- **What happened:** `bl-table` has a selected row only. A row that failed has no look, so it does not stand out in a long list.
- **What was expected:** A row class with the error color: a bar on the left and a faint wash.
- **Workaround:** `sode-role--failed` on the row, from `--bl-status-error` (ADR 0015 addendum, owner).
- **Found by:** user
- **Reported:** no

### 2026-12-16 · look · The role bar squares the corners of an input

- **Kit version:** 0.2.2
- **Where:** web/index.html (the Source and Destination boxes), web/vendor/belay-ui/css/bl.css:2381
- **What happened:** `bl-rolebar--source` and `bl-rolebar--dest` replace the left border of the element. On a `bl-input` the left corners become square, and the focus ring does not go all the way round. Next to the kit's round + button, the box looks cut off.
- **What was expected:** A role mark for an input that keeps its four round corners and its full border, for example a strip inside the border.
- **Workaround:** Every input and chip with a role draws the role strip as a `background-image` inside the border: `sode-role` and `sode-role--src|dst|levels` on an input, `sode-chip--src|dst|tie|staged` on a chip (web/sodeparts.css, the role strip; owner 2026-12-19). The strip is `--bl-space-4` wide on an input and `--bl-space-3` on a chip, so it follows Density.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · No level button, and no ink token for text on a signal color

- **Kit version:** 0.2.2
- **Where:** web/levelbox.js, web/sodeparts.css (`sode-level`)
- **What happened:** A level pick is a `bl-btn bl-btn--sm` with `aria-pressed` and a thin `bl-level` stripe. When it is on, it shows the kit's grey latch, so 17 levels that are on look like 17 grey buttons with thin lines. The kit's pressed ink (`--bl-text-on-latch`) is for the grey latch, and it does not have contrast on an amber or yellow signal color.
- **What was expected:** A level button that fills with its level color when it is on, and an ink token for text on each signal color.
- **Workaround:** The Sode-owned level swatch `sode-level` (ADR 0015). A level that is on fills its pick or slot with its color from the Level colors setting, with black or white ink that Sode calculates for that color by APCA contrast. A level that is off shows a stripe in that color (web/test/kitlook.test.mjs ALLOW).
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · No large field for a main entry box

- **Kit version:** 0.2.2
- **Where:** web/index.html (the Source, Destination and Levels boxes), web/history.css (`.sode__patch`)
- **What happened:** The kit has no large field and no text size utility. `bl-btn--lg` and `--bl-control-h-lg` give 44 px at Density 2, with the body text size. The main entry boxes then have the same weight as a filter box, and nothing on the page shows where to start.
- **What was expected:** A large field and a large button for the main entry of an app, with a large text size that follows Density and Scale.
- **Workaround:** The main page composer is `calc(var(--bl-control-h) + var(--bl-space-9))` high, with `font-size` `--bl-text-xl` in the boxes and `--bl-text-lg` on Take (ADR 0014, "The main page composer is Sode's own size"; web/test/kitlook.test.mjs ALLOW).
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · No protect color for a mark

- **Kit version:** 0.2.2
- **Where:** web/settingsprotects.js (`byCell`)
- **What happened:** Only `bl-xpt--protected` and `bl-state-protect` read `--bl-protect`. A shield icon beside a Protect in a list cannot have the protect color, because Sode CSS keeps only layout.
- **What was expected:** A protect modifier for an icon or a text mark, for example `bl-icon--protect`.
- **Workaround:** none. The shield and the words show the Protect in the text color.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · No cursor row and no selected row outside bl-table

- **Kit version:** 0.2.2
- **Where:** web/palette.js (`mark`), web/protectpick.js (`row`), web/importremap.js (`nameRow`)
- **What happened:** A list box (`role=listbox`) with a cursor row and selected rows has no kit look. Only `.bl-table tbody tr` shows `aria-selected`, and `bl-menu__item` shows only the current item (`.active`).
- **What was expected:** A list box row with a cursor look and a selected look (the accent, as a table row).
- **Workaround:** The rows are `bl-menu__item`, and the cursor row has `.active`. A row of a multiselect list shows its selection with a `bl-check__input`.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · look · A chip's remove button makes the chip taller

- **Kit version:** 0.2.2
- **Where:** web/base.css (`.sode__chip-x`), web/desktop.js
- **What happened:** `bl-chip__remove` has padding on all sides around a 1em icon. A chip with a remove button is 4px higher than a chip without one (26px and 22px at Density 2), so a row of chips is not level.
- **What was expected:** A chip has one height, with a remove button or without one.
- **Workaround:** A negative block margin on the remove button (`.sode__chip-x`), which is layout only.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · No countdown for a timed close

- **Kit version:** 0.2.2
- **Where:** web/base.css (`.sode__banner-bar`, `.sode__toast-timed`)
- **What happened:** A result banner and a toast close themselves after a time. The kit has no way to show the time that is left.
- **What was expected:** A countdown on `bl-alert`, `bl-toast` or `bl-progress__bar` that runs for a given time and stops under reduced motion.
- **Workaround:** A scaled `bl-progress__bar` under a result banner, and a ring on the toast's close button, both in Sode CSS (web/test/kitlook.test.mjs ALLOW).
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · No bar graph for link uptime

- **Kit version:** 0.2.2
- **Where:** web/base.css (`.sode-up__bar`)
- **What happened:** The Communication Log, the status box and /panels show a link's uptime as a row of bars, one for each time slice, in the lamp colors. The kit has no bar graph. The 2026-12-21 entry gives the rest.
- **What was expected:** A strip of status bars that reads the status tokens, with a selected bar and a "no data" bar.
- **Workaround:** `sode-up__bar` in Sode CSS (web/test/kitlook.test.mjs ALLOW).
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · No slide to confirm

- **Kit version:** 0.2.2
- **Where:** web/base.css (`.sode__slide`)
- **What happened:** The phone does a Take with a slide, so a touch in a pocket cannot fire it. The kit has no slide control.
- **What was expected:** A slide-to-confirm control with a track, a handle and a locked state.
- **Workaround:** `sode__slide` in Sode CSS (web/test/kitlook.test.mjs ALLOW).
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · look · Control edge and outline button are too dim

- **Kit version:** 0.2.1
- **Where:** web/base.css (`.sode-well`, `.sode-btn--fill`)
- **What happened:** `--bl-edge` on `bl-input`, `bl-select` and `bl-textarea` shows little against a dark page, and `bl-btn--outline` is an edge with no fill. Operators did not see a field or a button at a glance.
- **What was expected:** A field edge with more contrast, and a filled secondary button whose off look is darker than its on look.
- **Workaround:** The three main page composer boxes have a `border-color` of `--bl-text-muted` (ADR 0014, "The main page composer is Sode's own size"; web/test/kitlook.test.mjs ALLOW). Other fields show the kit's edge as it is.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · look · Chip edge does not show on a dark page

- **Kit version:** 0.2.1
- **Where:** web/base.css (`.sode-chip`)
- **What happened:** The resting `bl-chip` edge is a dark overlay, which shows nothing on a dark surface.
- **What was expected:** A resting chip edge that shows in both themes.
- **Workaround:** none since 2026-12-16. The owner chose "Kit wins everywhere" (ADR 0014 addendum), so Sode shows the kit's look as it is.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Badge without its status square

- **Kit version:** 0.2.1
- **Where:** web/base.css (`.sode-badge`)
- **What happened:** `bl-badge::before` always draws a colored square. The owner wants the word, the text color, the edge and the fill to give the status.
- **What was expected:** A badge modifier with no square.
- **Workaround:** none since 2026-12-16. The owner chose "Kit wins everywhere" (ADR 0014 addendum), so Sode shows the kit's look as it is.
- **Update 2026-12-31:** The design review of run 2 asks for this again. The square is also on words that are not a status, such as Administrator, Trusted, Default, Best and Kiosk mode. Sode keeps the kit's square, as the owner chose.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Switch knob is off centre when --bl-border-w is not 1px

- **Kit version:** 0.2.1
- **Where:** web/base.css (`.sode-switch`)
- **What happened:** Sode sets `--bl-border-w: 2px` as llms.txt allows. The `bl-switch__input` knob offset is a fixed number that suits a 1px edge, so the knob touches the edge.
- **What was expected:** A knob offset calculated from `--bl-border-w`.
- **Workaround:** none since 2026-12-16. The owner chose "Kit wins everywhere" (ADR 0014 addendum), so Sode shows the kit's look as it is.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Footer with buttons that show by state

- **Kit version:** 0.2.1
- **Where:** web/base.css (`.sode-foot`), web/modal.js
- **What happened:** `bl-modal__footer--end` puts a single action on the right, but a footer whose buttons show and hide by state can hold one button or several. With one, space-between puts it on the left.
- **What was expected:** A footer that puts a lone shown button on the right.
- **Workaround:** `sode-foot` beside each `bl-modal__footer` gives an only child `margin-inline-start: auto`.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Toast stack goes under the page's scroll bar

- **Kit version:** 0.2.1
- **Where:** web/base.css (`.sode-toasts`)
- **What happened:** `bl-toast-stack` sits a fixed space from the right edge of the window, under Sode's big scroll bar when the page scrolls.
- **What was expected:** A token or a variable for the space at the right edge.
- **Workaround:** `sode-toasts` beside the stack adds `--sode-page-bar` to its right offset.
- **Fixed in:** 0.2.5 (`--bl-bigscroll-page-w`), for the kit's own page bar. Sode keeps the workaround while it keeps its own bar.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · look · Number field arrows paint under the input

- **Kit version:** 0.2.1
- **Where:** web/base.css (`.sode-number`)
- **What happened:** In `bl-number-wrap`, the positioned input paints over the `::before` down arrow, so only the up arrow shows.
- **What was expected:** Both arrows over the input.
- **Workaround:** `sode-number` beside each `bl-number-wrap` lifts `::before` and `::after` (`z-index: 1`).
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Tab marked aria-disabled has no off look

- **Kit version:** 0.2.1
- **Where:** web/panels.css (`.sode-tab`), web/tabs.js
- **What happened:** Only `.bl-tab:disabled` gets the off text color. A tab that must stay focusable (`aria-disabled="true"`, WAI-ARIA tabs) looks on.
- **What was expected:** `.bl-tab[aria-disabled="true"]` styled as `:disabled`.
- **Workaround:** `sode-tab` beside `bl-tab` gives the off text color for `aria-disabled="true"`.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · prefs.js drops the view transition of a theme change

- **Kit version:** 0.2.1
- **Where:** web/prepaint.js (`kitSet`), web/vendor/belay-ui/js/prefs.js:76
- **What happened:** `set("theme", …)` calls `document.startViewTransition` and drops the result. When the transition is skipped (a hidden tab, or a second change before the first ran), its promises reject with nobody to catch them, and the page logs "Uncaught (in promise) AbortError".
- **What was expected:** `set` catches the rejection, or returns the transition so the caller can.
- **Workaround:** Sode wraps `document.startViewTransition` for the time of each `set` call and marks the promises handled.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · prefs.js cannot apply a theme without a view transition or without storing it

- **Kit version:** 0.2.1
- **Where:** web/prepaint.js (`sodeKit.apply` and the first paint)
- **What happened:** `set` always writes the value to `belay-ui-prefs` and always changes the theme inside a view transition, which runs after the first frame. When the stored copy or a `?theme=` is not the application's theme, the first frame shows the wrong theme and then crossfades. A theme that one page holds (a panel with its own theme) goes into the viewer's stored copy, so the next page paints it first.
- **What was expected:** An option to apply a value at once (no transition, for the first paint) and an option to apply it for this page only (not stored).
- **Also (2026-12-31):** the page under the view transition takes no press for 400 ms. A press then goes to the outermost element.
- **Workaround:** prepaint.js gives `set` a stand-in for `document.startViewTransition` that makes the change at once. It puts `data-theme` on `<html>` before it calls `set`. Its `sodeKit.apply`, the one bridge that device.js calls, writes the viewer's theme back into `belay-ui-prefs` after it gives the kit a held theme.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Window state on the outermost element goes under a scrim and the page's scroll bar

- **Kit version:** 0.2.1
- **Where:** web/base.css:330 (`.sode__frame`), web/windowstate.js
- **What happened:** `bl-state-offline`, `bl-state-commit` and `bl-state-busy` draw an inset outline on the element that has them. On `<html>` the outline goes under a modal's scrim (`bl-modal-backdrop`) and under the page's big scroll bar, so a lost link does not show while a dialog is open.
- **What was expected:** A window state that shows over dialogs and scroll bars, for example a fixed layer that the kit draws, or a rule for where the class goes in a page with a scrim.
- **Workaround:** A fixed `.sode__frame` layer the size of the window, over dialogs (`--bl-z-tooltip`), carries the state classes. The kit still draws the outline, its color and its order.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · No routed (green) alert, and no class for a staged destination or a routed mark

- **Kit version:** 0.2.1
- **Where:** web/base.css:712 (`.sode-alert--routed`), web/banner.js, web/gridpopup.css:242, web/tiepicker.css:271
- **What happened:** The kit's `bl-alert--ok` is grey, so a Take that just succeeded has no green alert. No kit class reads `--bl-confirm`, `--bl-view` or `--bl-view-idle` (GUIDE.md), so a staged destination and a "has it" mark need app CSS.
- **What was expected:** A routed alert (for example `bl-alert--confirm`) and classes for a viewed or staged destination and for the current source.
- **Workaround:** `sode-alert--routed` mixes `--bl-confirm` as `bl-alert` mixes its status. The Staged list's destination chip reads `--bl-view-idle`, and the Tie line picker's "Has it" bar reads `--bl-confirm`.
- **Update 2026-12-17:** A Take that succeeded is neutral now (decision G7), so `sode-alert--routed` is gone and no routed alert is needed. A staged badge is `sode-badge--staged` (web/base.css, web/tones.js): it mixes `--bl-view` as `bl-badge` mixes its status. A badge tone for a staged destination is still wanted.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · No neutral alert or toast

- **Kit version:** 0.2.1
- **Where:** web/base.css:741 (`.sode-alert--plain`, `.sode-toast--plain`), web/banner.js:52, web/inbox.js:41
- **What happened:** A plain `bl-alert` or `bl-toast` has the info blue (`--bl-status-info`). Sode shows info and a healthy result with no color (dark cockpit), and an app must not change a `bl-` class.
- **What was expected:** A neutral alert and toast, for example a `--neutral` modifier, or a plain one that is grey as `ok` is.
- **Workaround:** none since 2026-12-16. A neutral alert or toast is the kit's grey `bl-alert--ok` or `bl-toast--ok` (ADR 0014 addendum).
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · The kit's tip needs a wrapper, so Sode uses its own tip

- **Kit version:** 0.2.1
- **Where:** web/tooltip.js, web/core.js (`setTip`)
- **What happened:** The kit's tip is a CSS `::after` on a `bl-tip-host` wrapper around the control. A modal or a scroller cuts that tip in a browser with no anchor positioning. The wrapper is the flex or grid item in place of its control, so a control that is absolute, has `flex: 1`, has a `grid-area` or is the target of a `>` selector loses that rule. A script cannot read the tip's side from the computed style. A tip on a bar in a strip of thin bars also needs a wrapper.
- **What was expected:** A tip that a modal or a scroller does not cut, with no wrapper, for example an attribute on the control that a kit script draws in a fixed element.
- **Workaround:** Sode does not use the kit's tip. A control has its tip in `data-sode-tip` and its side in `data-sode-tip-pos`. tooltip.js draws the tip in one fixed `bl-tip` element on the body.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Lucide release in the sprite

- **Kit version:** 0.2.1
- **Where:** web/core.js:626 (`routerIcon`)
- **What happened:** `icons/lucide.svg` is lucide-static 0.460.0. It has no `server-nas`, which Sode uses for a video router.
- **What was expected:** A newer Lucide release in the sprite, or a documented way for an application to add one icon.
- **Workaround:** web/sodeicons.svg holds a copy of `server-nas` as `sode-server-nas`.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Level role color

- **Kit version:** 0.2.1
- **Where:** web/base.css:35 (`--sode-level`)
- **What happened:** The kit has `--bl-source`, `--bl-dest` and `--bl-tieline` for the role edges, but no role color for a levels box. PatchBay had `--pb-level`, which Sode used for the edge of the Levels box.
- **What was expected:** A role token for levels next to source, destination and tie line, or a rule that says a levels box has no role edge.
- **Workaround:** `--sode-level` reads `--bl-text-muted`, so the Levels box has a neutral edge.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · doc · prefs.js stores one value for each browser

- **Kit version:** 0.2.1
- **Where:** web/prefs.js:64 (`resolve`)
- **What happened:** `prefs.js` keeps theme, density and scale in one store for each browser. Sode has layered prefs: This browser, the user's profile and Everyone's default in Settings.
- **What was expected:** The kit says how an application with its own prefs drives `prefs.js`, and that the `data-bl-prefs` control is then not mounted.
- **Workaround:** Sode resolves its own prefs and writes the result with `window.blPrefs.set`. Sode does not mount `data-bl-prefs` (ADR 0014).
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · doc · Density 3 on a touch panel against panels that follow the viewer

- **Kit version:** 0.2.1
- **Where:** docs/adr/0014-belay-lab-ui.md (owner decision 5)
- **What happened:** GUIDE.md section 9 says that a touch panel uses density 3, set on the main element of the page. Sode's panel pages follow the viewer's theme, scale and density, by the owner's decision.
- **What was expected:** The rule says what to do when a person chooses the density, and a panel page is not always on a touch screen.
- **Workaround:** none. Panel pages use the viewer's Density. The Grid panel must fit 2500x750 at scale 100 and density 2.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Panel with its own stored theme against prefs.js

- **Kit version:** 0.2.1
- **Where:** web/panellook.js:25
- **What happened:** A Sode panel can store its own theme. `prefs.js` overwrites `data-theme` on `<html>`, so a page cannot keep a theme that is not the viewer's.
- **What was expected:** A way to pin the theme for one page while `prefs.js` still applies scale and density.
- **Workaround:** `web/panelrun.js` holds the stored theme with `holdTheme` in `web/device.js`, which writes it through `window.blPrefs.set` in place of the viewer's theme while the panel shows. The viewer's Theme pref does not change. `TestChromePanelStoredThemeHolds` checks it across an OS theme change.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Routed source class

- **Kit version:** 0.2.1
- **Where:** docs/color-roles.md (Routed)
- **What happened:** `llms.txt` says that green (`--bl-confirm`) is for the current source, but the kit has no class for it.
- **What was expected:** A kit class for the current source on a destination, next to the `bl-xpt` routing buttons.
- **Workaround:** A `sode-` class that reads `--bl-confirm` and `--bl-current-idle`.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Icon-only status on panel pages

- **Kit version:** 0.2.1
- **Where:** docs/panels-design.md:47
- **What happened:** The kit wants a status with a word. A panel cell has no room for a word, so the panel pages show a status as an icon with optional text.
- **What was expected:** A kit pattern for status in a small touch cell.
- **Workaround:** `sode-` CSS for the icon status on panel pages only.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Big scroll bars in Firefox

- **Kit version:** 0.2.1
- **Where:** web/bigscroll.js:57
- **What happened:** `bl-scroll--lg` gives a large bar in Chrome and Safari, but Firefox uses the bars of the OS. macOS overlay bars also hide until a scroll. Sode's users work with trackpads, touch screens and trackballs, often under pressure.
- **What was expected:** A large bar that always shows in each supported browser.
- **Workaround:** `web/bigscroll.js` draws its own bar in a `sode-bigscroll` element.
- **Fixed in:** 0.2.5 (`js/bigscroll.js`). Sode does not load it yet and keeps its own bar.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · doc · Churning-letter confirm in place of guard.js for Takes

- **Kit version:** 0.2.1
- **Where:** web/lockrules.js:142 (`churnKey`)
- **What happened:** `GUIDE.md` and `llms.txt` say to put `data-guard` on a Take and to load `js/guard.js`. Sode guards each Take with its own confirm: a churning random letter and a lockout.
- **What was expected:** The kit accepts an application confirm that is as strong as the guard, and says how an application records that it does not load `guard.js`.
- **Workaround:** Sode does not load `js/guard.js` and adds no `data-guard` (ADR 0014, owner decision 2).
- **Found by:** person
- **Reported:** no

### 2026-12-16 · gap · Alert title in a box of fixed height

- **Kit version:** 0.2.1
- **Where:** web/gridpanel.css (`.sode__banner-title` in `.sode-gridpanel__msg`)
- **What happened:** The Grid panel's result banner sits in a message box of fixed height in the band. A long `bl-alert__title` pushes Dismiss and the countdown bar out of the box.
- **What was expected:** A kit modifier that stops an alert title after a set number of lines.
- **Workaround:** A `sode__banner-title` class on the title, with a three-line clamp in Sode CSS.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · conflict · Pressed chip takes the accent

- **Kit version:** 0.2.1
- **Where:** web/log.js (`initFilters`, `routerChips`, `initUptime`)
- **What happened:** `.bl-chip[aria-pressed="true"]` fills the chip with `--bl-accent`. `GUIDE.md` section 4 keeps the accent for focus and the cursor, and a filter that is on is a latched state, which is `--bl-latch`.
- **What was expected:** A pressed chip that uses the latch tokens, as `.bl-btn[aria-pressed="true"]` does.
- **Workaround:** The Communication Log's filter and time chips are `bl-btn bl-btn--sm` with `aria-pressed`.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · token · The muted view tint reads as red

- **Kit version:** 0.2.1
- **Where:** web/panels.css (`.sode-panel__cell--destination`)
- **What happened:** `--bl-view-idle` is `--bl-view` muted into `--bl-surface-control`. On a panel it reads red-brown in the dark theme and pink in the light theme, so an idle destination looked like a fault. An idle destination is healthy, so in a dark cockpit it shows no color.
- **What was expected:** A muted view tint that keeps the orange hue in both themes, or a note that `--bl-view-idle` is only for a staged item.
- **Workaround:** An idle destination cell keeps the control's own fill. `--bl-view-idle` is used only where a destination is staged.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Phone fields under 16px make iOS zoom

- **Kit version:** 0.2.2
- **Where:** web/mobile.css (the `[data-layout="phone"]` field rule)
- **What happened:** On a phone, `bl-input`, `bl-select` and `bl-textarea` use `--bl-text-md`, which is under 16px at every Density. iOS Safari zooms in when such a field takes focus and does not zoom back out, so the composer goes off the screen.
- **What was expected:** Under `data-bl-layout="phone"`, the kit fields use a text size of at least 16px.
- **Workaround:** One Sode rule sets `font-size: max(16px, 1rem)` on the fields in the phone layout (an ALLOW entry in web/test/kitlook.test.mjs).
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · No cursor row and no selected row outside bl-table

- **Kit version:** 0.2.2
- **Where:** web/gridpanel.css (`[data-found]`), web/panels.css (`.sode-find__row`, `.sode-rlist__row`, `.sode-edge__row`, `.sode-pages__row`)
- **What happened:** The Grid's Find matches, and the panel editor's Find results, router list, Sources and Destinations lists and Pages, are lists of rows that are not tables. Each has a highlighted row (what Enter acts on) and selected rows. The kit marks a selected row only in `bl-table` (`aria-selected`, `bl-selected`), and `bl-menu__item[aria-current]` only in a menu.
- **What was expected:** A list row part with a cursor (highlight) state and a selected state, usable outside a table and a menu.
- **Workaround:** Sode CSS draws the highlight, selected and open rows with the kit's accent tokens (kitlook.test.mjs ALLOW).
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · No drag and drop marks

- **Kit version:** 0.2.2
- **Where:** web/panels.css (`.sode-pages__row.is-drop*`, `.sode-edge__row[data-dragged]`, `.sode-ed__grip`)
- **What happened:** The panel editor moves Pages and list rows by drag, and fills cells with a grip at the selection's corner. The kit has no dragged row, drop line or drag handle.
- **What was expected:** Kit classes for a dragged item, a drop line before or after a row, and a drag handle.
- **Workaround:** Sode CSS draws them with the kit's accent tokens (kitlook.test.mjs ALLOW).
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Uploaded artwork in the text color

- **Kit version:** 0.2.2
- **Where:** web/panelview.js (`artImage`), web/panels.css, web/gridpanel.css (`.sode-*__art*`)
- **What happened:** A panel cell or a Grid name can show an uploaded icon. An uploaded SVG is drawn as a mask in the text color, as a kit icon is, so it follows the theme. An image fits its box. Art behind a caption is dimmed, so the cell's state color still reads. The kit's icons come only from its sprite.
- **What was expected:** A kit part for an icon from a URL in the text color (a mask), and for artwork behind a label.
- **Workaround:** Sode CSS sets the mask, `object-fit` and the dimmed opacity (kitlook.test.mjs ALLOW).
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Text that grows with its cell

- **Kit version:** 0.2.2
- **Where:** web/panels.css (`.sode-panel__cell`, `.sode-panel__take`, `.sode-ed__sq`)
- **What happened:** A Buttons panel is read from across a room. Its text follows the panel's Text size and the cell's Font size, and grows with the cell (`cqi` units), so a big cell has big text. The kit's type scale is a fixed set of sizes.
- **What was expected:** A kit way to scale a control's text with its container, or a multiplier on the type scale for a region.
- **Workaround:** Sode CSS sets `font-size` on the cells from `--panel-fs`, `--cell-fs` and `cqi` (kitlook.test.mjs ALLOW).
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · No small picture of a panel

- **Kit version:** 0.2.2
- **Where:** web/panelslist.js (`thumb`), web/panels.css (`.sode-ov__thumb`)
- **What happened:** The /panels list and a panel's page show a small drawing of each panel: its cells by kind, or a Grid with its source and destination counts. The kit has no small drawing of a layout.
- **What was expected:** A thumbnail part that draws a grid of cells by role (`--bl-source`, `--bl-dest`, `--bl-commit`).
- **Workaround:** Sode CSS draws the picture with the kit's role tokens (kitlook.test.mjs ALLOW).
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · A drawer in the flow

- **Kit version:** 0.2.2
- **Where:** web/panels.css (`.sode-live__row > .sode-live__drawer`)
- **What happened:** The Live Editor's list drawer opens beside a running Grid panel, in the flow, so the Grid narrows and Take stays in reach. The kit's drawer is absolute and eases its width. Each frame of that transition lays the Grid out again, which is slow at 2500 by 750.
- **What was expected:** A drawer modifier that sits in the flow and opens with no transition.
- **Workaround:** Sode CSS sets the drawer `position: relative` and `transition: none` (kitlook.test.mjs ALLOW).
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Alert in a box of fixed height needs a tight line

- **Kit version:** 0.2.2
- **Where:** web/gridpanel.css (`.bl-alert` in `.sode-gridpanel__msg`)
- **What happened:** The Grid panel's message box is two band lines high. The "This panel was changed" alert takes three lines and a row of two small buttons. At the body's line height (`--bl-leading-normal`) the buttons go below the box.
- **What was expected:** A compact alert modifier with `--bl-leading-tight`, for an alert in a box of fixed height.
- **Workaround:** Sode CSS sets `line-height: var(--bl-leading-tight)` on that alert (kitlook.test.mjs ALLOW).
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · No route map for tie lines

- **Kit version:** 0.2.2
- **Where:** web/tiepicker.css, web/tiepickmap.js (the Tie line picker and its confirm page)
- **What happened:** The Tie line picker draws a map. A cable in the tie line color runs from the source through the chosen row of each step to the destinations. Each row has a dot where the cable meets it. A ring marks the row that has the keys. A bar at the left of a row says if the tie line carries the source already (routed) or changes other destinations (caution). The kit has the tie line crosspoint fill and the role bar, but no cable, no row dot, no cursor ring, and no routed or caution role bar.
- **What was expected:** A kit part for a route path across routers, or role bars for routed and caution.
- **Workaround:** Sode keeps these looks in tiepicker.css (an ALLOW entry in web/test/kitlook.test.mjs). The rows, words, badges and boxes are kit parts.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · No selected look for a button in a grid of buttons

- **Kit version:** 0.2.2
- **Where:** web/panels.css (`.sode-ed__sq[aria-selected="true"]`), web/editorview.js
- **What happened:** The panel editor's grid is a grid of kit buttons, one for each cell kind (source and destination crosspoints, the commit Take, plain buttons). A person selects squares to act on them. llms.txt gives the accent to items selected to act on, but only `bl-table` rows and `bl-chip--selected` show it. `bl-btn--selected` and `aria-pressed` are the latched (value) look, which hides the cell's kind.
- **What was expected:** A selected look for a button or grid cell (for example `[aria-selected="true"]` on `role=gridcell`) that keeps the button's own fill and adds the accent.
- **Workaround:** Sode CSS draws an inset accent ring on a selected square (kitlook.test.mjs ALLOW, the panel editor's lists entry).
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Number field inside an input group

- **Kit version:** 0.2.2
- **Where:** web/editorcell.js (Font size with its "%" unit)
- **What happened:** llms.txt asks for `bl-number-wrap` around a number input and `bl-input-group > bl-input + bl-input-group__addon` for a unit. With both, the input is in the number wrap and not a child of the group, so `.bl-input-group > .bl-input:not(:last-child)` does not square its end corners. The field's rounded end meets the addon's square start.
- **What was expected:** The input group squares the corners of a number field in a `bl-number-wrap`, or llms.txt names the markup for a number with a unit.
- **Workaround:** None. The corners stay as the kit draws them.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · problem · A disabled commit button keeps its amber edge

- **Kit version:** 0.2.2
- **Where:** every `bl-btn--commit` that can be disabled: the panel editor's Save after a save, a panel's Take with nothing staged, the Grid panel and Grid popup Take, and the Take in the confirm during its lockout
- **What happened:** `.bl-btn:disabled` sets the plate, the text and the opacity, but not `border-color`. `.bl-btn--commit` sets `border-color: var(--bl-commit)`, so a disabled commit button still shows an amber edge. On an idle screen that reads as "unsaved edits exist" (dark cockpit).
- **What was expected:** A disabled button of each variant has the disabled look only, with no variant color on its edge.
- **Workaround:** `commitLook` in `web/core.js` takes `bl-btn--commit` off while the button is disabled. No CSS override.
- **Found by:** agent
- **Reported:** no

### 2026-12-17 · gap · A table in bl-grid is wider than the settings column

- **Kit version:** 0.2.2
- **Where:** web/base.css (`--sode-settings-w`), the Protects and Tie lines tables in Settings > Routers
- **What happened:** A `bl-table` in `bl-grid` has a least width of `--bl-page-min-w` (42.5rem). The settings column of the kit's settings demo is 40rem wide. A table in that column makes the column scroll sideways.
- **What was expected:** A table in a `bl-grid` fits the kit's own settings column, or llms.txt gives the settings column width that holds a table.
- **Workaround:** The Settings column of Sode is 42.5rem plus the room of the big scroll bar and the two edges of the grid, about 725 px.
- **Found by:** agent
- **Reported:** no

### 2026-12-17 · gap · No color field

- **Kit version:** 0.2.2
- **Where:** web/formbits.js (`colorPicker`), web/base.css (`.sode__colorpick-under`), Settings > Look and feel (Level colors, Role colors), the panel editor's Cell tab
- **What happened:** The kit has no color field. A color is a hex box in a `bl-input-group` with a palette button in its addon (`colorPicker` in web/formbits.js), in Settings and the panel editor. The browser's color input opens its picker, so it stays in the addon under the button with opacity 0, and the button calls `showPicker()`.
- **What was expected:** A kit color field (`bl-input` with a swatch and a picker button), or a rule for a hidden native color input.
- **Workaround:** `.sode__colorpick-under` sets opacity 0 on the native input. It is the one look of the old level color family left in the guard's ALLOW list.
- **Found by:** agent
- **Reported:** no

### 2026-12-17 · gap · No static form of a source or destination name

- **Kit version:** 0.2.2
- **Where:** web/routes.js (`endShow`, `endButton`), web/viaview.js, web/tiepicker.js; the main page's Confirm, Replacing and the Tie line picker
- **What happened:** The kit shows a source, destination or tie line name only as a crosspoint button (`bl-btn bl-xpt bl-xpt--source|dest|tieline`). A name that does nothing on a press (a Confirm's route, a Via mark) cannot be a button, and the kit's role bar goes only on a row, a panel or a field. So a name that only shows is a plain static chip, and it loses its role color.
- **What was expected:** A static, non-interactive form of the crosspoint name (a chip or tag with the role fill), or a rule that says a role color is for pressable names only.
- **Workaround:** the Sode chip with a role bar (`sode-chip--src|dst|tie`, see "No chip with a role bar").
- **Found by:** agent
- **Reported:** no

### 2026-12-17 · data · A modal size is only a least width

- **Kit version:** 0.2.2
- **Where:** web/vendor/belay-ui/css/bl.css (`.bl-modal { min-width: fit-content }`, `.bl-modal--md`), web/base.css (`.sode__scrim > .bl-modal`)
- **What happened:** `min-width: fit-content` in a centred flex backdrop is the max-content width when the window has room. One long line of text (a hint, a key list) makes a `bl-modal--md` as wide as that line, so the size class does nothing and a dialog with tabs changes width on each tab.
- **What was expected:** `bl-modal--xs|sm|md|lg` set the width, text wraps, and only content that cannot wrap makes the dialog wider.
- **Workaround:** `.sode__scrim > .bl-modal { min-width: min-content }`.
- **Found by:** agent
- **Reported:** no

### 2026-12-17 · gap · A combobox list has the menu's corners, not the field's

- **Kit version:** 0.2.2
- **Where:** web/index.html (`#settings-find`, `#settings-found`), web/base.css (`.sode__found`)
- **What happened:** The kit has no combobox list. A list of matches under a search field is a `bl-menu`, which has the overlay corners (`--bl-radius-overlay`, 10px). The field above it has the input corners (`--bl-radius-input`, 8px). The owner asked for a list with the corners and the edge of its field.
- **What was expected:** A combobox part, or a `bl-menu` modifier for a list under a field: the field's width, corners and edge.
- **Workaround:** none; Sode sets only the list's width (the field's).
- **Found by:** agent
- **Reported:** no

### 2026-12-17 · problem · A disabled button is hard to read

- **Kit version:** 0.2.2
- **Where:** web/vendor/belay-ui/css/bl.css (`.bl-btn:disabled`), for example Free Sode's Protects… in Settings > Protects and Clear on the main page
- **What happened:** A disabled button has `--bl-text-disabled` text and `opacity: 0.55` on top. In dark the label almost goes. GUIDE.md says a disabled control tells why, so its label must stay readable.
- **What was expected:** One of the two, so the label keeps enough contrast to read.
- **Workaround:** none; Sode adds no fade of its own and says why beside the button or in its tip.
- **Found by:** agent
- **Reported:** no

### 2026-12-18 · look · The text font's slashed zero in prose

- **Kit version:** 0.2.2
- **Where:** web/vendor/belay-ui/fonts/belay.css:3 (`AH`, AtkinsonHyperlegibleNext.ttf), web/vendor/belay-ui/css/bl.tokens.css:231 (`--bl-font`); web/base.css:18 sets `--bl-font-num: var(--bl-font)`
- **What happened:** Atkinson Hyperlegible Next draws 0 with a slash as its default glyph. So every zero in body text has the slash, for example "10 routers", "Level 0" and "0 selected". In a sentence it reads as Ø and looks like code. A slashed zero helps in a number column or an address, but not in prose.
- **What was expected:** A plain zero in `--bl-font` text, and the slashed zero only in `--bl-font-num` and `--bl-font-mono`. Or a token or rule in llms.txt that says how to choose.
- **Workaround:** none; Sode cannot set a font feature or a font (kitlook.test.mjs).
- **Found by:** agent
- **Reported:** no

### 2026-12-19 · gap · No motion for a short-lived Sode part

- **Kit version:** 0.2.2
- **Where:** web/base.css (result banner, Load more pull, lost-link wires, found pulse), web/history.css (key chips), web/lock.css (pad, chevron), web/mobile.css (recent card slide, shake)
- **What happened:** The style repair took out these motions because the kit's `bl-enter` covers only an arrival. A result that closes, a key chip that shows on Alt, a lock pad that changes mode and a wrong entry that shakes had no motion after it.
- **What was expected:** Kit classes for a leave, a fade in place, a turn and a shake, on the motion tokens and off under reduced motion.
- **Workaround:** The old motions, on `--bl-motion-*`, in the files above (kitlook ALLOW "Motion restored", "Pull to load" and "Lost link wires", owner 2026-12-19).
- **Found by:** person
- **Reported:** no

### 2026-12-19 · look · Selected rows and tie choices mark with an inset shadow

- **Kit version:** 0.2.2
- **Where:** web/tiepicker.css (choice state strip), web/gridpopup.css (picked header ring), web/base.css (uptime bar rings), web/desktop.css (stacked composer arrow)
- **What happened:** An inset shadow on a round part bends into a bracket at the corners, and a ring in `--bl-text-strong` reads as a location mark, not as the item a key or press acts on.
- **What was expected:** A straight state strip inside the rim, as the role strip is, and a ring for a cursor or a pick in the cursor color. An arrow icon that can point down when a row of boxes stacks.
- **Workaround:** A straight background strip in the state color, `--bl-status-override` rings (owner 2026-12-19), and the arrow turned 90 degrees when the composer stacks (owner 2026-12-19).
- **Found by:** person
- **Reported:** no

### 2026-12-21 · gap · Role colors chosen by the user

- **Kit version:** 0.2.2
- **Where:** web/sodecolors.css, web/rolecolors.js, web/rolecolorrules.js
- **What happened:** An Administrator chooses one color each for Source, Destination, Preset and Take (owner 2026-12-20). The kit has no way for an app to set its role and commit colors at run time with the hover shades and an ink that reads on them, and it has no preset role color. Its crosspoint ink is for its own muted role colors, and its Grid-style mix of a role color into the surface needs an ink worked out for each chosen color.
- **What was expected:** A documented set of role and commit tokens an app may set, from which the kit works out the hover, fill and ink tokens. A preset role token beside `--bl-source` and `--bl-dest`.
- **Workaround:** web/sodecolors.css sets `--bl-source`, `--bl-dest`, `--bl-commit` and their hover, fill and ink tokens while `<html>` has a `data-sode-<kind>` mark (ADR 0014 addendum, 2026-12-20). `--sode-preset-c` is the preset color. rolecolorrules.js works out the hover shade and a black or white ink at 4.5:1 or more. For a Grid name, sodecolors.css works out the ink on the Grid's mixed fill in the page.
- **Found by:** agent
- **Reported:** no

### 2026-12-21 · gap · Cell colors chosen by the user

- **Kit version:** 0.2.2
- **Where:** web/sodecolors.css, web/cellcolor.js
- **What happened:** A panel's display cells (Current Source, Panel Name, Instance Name, Page Name, Info) can have a color of the user's choice, muted into the control fill or solid (owner 2026-12-20). The kit has no part or modifier that takes a color at run time with an ink that reads on it in both themes.
- **What was expected:** A documented custom property on `bl-panel` or `bl-btn` for a fill color, from which the kit works out a muted fill and a black or white ink for the theme in use.
- **Workaround:** cellcolor.js puts `--sode-cell-c` and `data-tone` on the cell. sodecolors.css mixes the muted fill and works out its ink from the fill's linear channels with relative color syntax. A Saturated fill (stored as `solid`) takes the role colors' ink. The owner accepted its kitlook `ALLOW` entry ("Cell colors") on 2026-12-21 (ADR 0014 addendum).
- **Found by:** agent
- **Reported:** no

### 2026-12-21 · gap · Button in an input group

- **Kit version:** 0.2.2
- **Where:** web/formbits.js (`colorPicker`), web/base.css (`.sode__colorpick-wrap`)
- **What happened:** The owner asked for the Pick a color button inside its hex box. bl.css says an input group holds "a unit or button", but llms.txt gives only `bl-input + bl-input-group__addon`, and the addon is made for unit text: side padding and a small muted font.
- **What was expected:** Markup for a button at the end of an input group, for example `bl-input-group__addon` holding a `bl-btn--ghost bl-btn--icon`, or a `bl-btn` as a direct child with the group's corners.
- **Workaround:** The addon holds a ghost icon button, as the Show PIN eye does (web/pinshow.js). `.sode__colorpick-wrap` sets the addon's padding to 0 and `.sode__colorpick` gives the button the box's inner height, so the button fills the addon.
- **Found by:** agent
- **Reported:** no

### 2026-12-21 · gap · The Lock is not a dialog

- **Kit version:** 0.2.2
- **Where:** web/lock.css, web/lock.js
- **What happened:** The owner wants the Lock as it was before the kit (owner 2026-12-21). It is a frosted overlay over the whole window in an accent frame that grows in, with a large title and a PIN pad. The kit has a dialog on a scrim, but no lock screen and no PIN pad.
- **What was expected:** A lock screen part: a full-window overlay with a frame and its motion, a title, and a PIN pad of kit buttons, with an offline state.
- **Workaround:** lock.css draws the overlay, the frame, the motion and the sizes on Sode classes. The keys stay kit buttons. The root keeps `bl-modal-backdrop` for key handling. Its kitlook `ALLOW` entry is "Pre-refresh Lock" (ADR 0014 addendum, 2026-12-21).
- **Found by:** person
- **Reported:** no

### 2026-12-23 · gap · No mark for a change that landed

- **Kit version:** 0.2.2
- **Where:** web/panels.css (`.sode-panel__mark`), web/panelview.js (`showLanded`)
- **What happened:** The owner asked for a small check in the corner of a panel's source cell when a change lands. It must animate on, stay 5 seconds and animate off. The kit has `bl-enter` for a new row and an exit for a toast, but no mark that comes and goes on a button.
- **What was expected:** A corner mark for a button or a crosspoint cell that shows a confirmed change for a set time, with its enter and exit motion.
- **Workaround:** The kit's `check` icon sits in the corner of the cell. panels.css draws its stroke, scales it in and fades it out with the kit's motion tokens. Its kitlook `ALLOW` entry is "Buttons panel landed check".
- **Found by:** person
- **Reported:** no

### 2026-12-24 · gap · A link as a vertical tab or a menu item is underlined

- **Kit version:** 0.2.2
- **Where:** web/docs/*.html (`.sode-docs__name`), web/docs/docs.js
- **What happened:** The page list of the Docs is `<a class="bl-tab">` in a `bl-tabs--vertical`, and its search matches are `<a class="bl-menu__item">`. The browser underlines the text of both, since the kit takes the underline off neither.
- **What was expected:** A tab or a menu item that is a link looks the same as one that is a button. A list of pages (a `nav` part) would also do.
- **Workaround:** The text is in an inline-block span, which the underline of the link does not reach.
- **Found by:** agent
- **Reported:** no

### 2026-12-30 · gap · No round corners for a block of buttons in rows

- **Kit version:** 0.2.2
- **Where:** web/sodeparts.css (`.sode-level[data-corner]`), web/levelcorners.js
- **What happened:** The owner wants the main page's block of level picks to have four round corners, with square corners between the picks. `bl-btn-group` does this for one row only, and it wants `bl-btn` children. A clip on the box of the block would cut the focus mark.
- **What was expected:** A button group that can have more than one row and that rounds only its outer corners.
- **Workaround:** A script marks the squares at the outside of the block, and four rules give them the control radius. The kitlook `ALLOW` entry is "Level block corners" (ADR 0015 addendum, 2026-12-30).
- **Found by:** person
- **Reported:** no

### 2026-12-30 · gap · No button with words on two lines

- **Kit version:** 0.2.2
- **Where:** web/base.css (`.sode-alert__act`, `.sode__desktop-only-go`), web/panelwatch.js, web/desktoponly.js
- **What happened:** On a 320 px screen at Scale 150, "Stop notifying for this instance" is wider than its card. `bl-btn` has a fixed height and one line, so the end of the words is cut. The kit's `bl-truncate` cuts them too, and a phone has no tooltip to show the rest. Sode must never cut an action (WCAG 1.4.10).
- **What was expected:** A modifier for a button whose words go on to a second line, with the kit's height as its minimum.
- **Workaround:** The Sode class sets `height: auto` and `white-space: normal`, with the small control height as the minimum. A button whose words fit keeps the kit's height.
- **Found by:** agent
- **Reported:** no

### 2026-12-30 · gap · No button with a state strip for a panel

- **Kit version:** 0.2.5
- **Where:** web/sodeparts.css (`.sode-tile`), web/paneltile.js
- **What happened:** The buttons of the Multiview picker have a small name, one large text and a strip at the bottom for one state. The kit's `panels/SPEC.md` has rules for such keys, but it is a draft and the kit has no CSS for them. `bl-xpt` has a role fill, no place for a state and no text that grows with the button.
- **What was expected:** A button for a touch panel with a name area and a badge along the bottom, with text that follows the size of the button.
- **Workaround:** The Sode-owned part `sode-tile` reads the kit's tokens (ADR 0015 addendum, 2026-12-30). It differs from `panels/SPEC.md` in these points. The confirmed source says "Showing here" and not ACTIVE. The way back says "Back" and not EXIT. A strip with no state is not drawn, and the button's fill goes on through its room. The words are not in capital letters. Its kitlook `ALLOW` entry is "Multiview picker buttons". The cells of the other Buttons panels use the strip and the dashed ring of a viewed destination too.
- **Found by:** person
- **Reported:** no

### 2026-12-31 · gap · No look for the open page in an app toolbar

- **Kit version:** 0.2.5
- **Where:** web/panelsbar.js (`.sode-bar__tools`)
- **What happened:** The page header has an icon link for each page. The kit gives `aria-current="page"` a look only in `bl-pagination`, not in `bl-toolbar__group`.
- **What was expected:** A look for `aria-current="page"` on a ghost button in a toolbar.
- **Workaround:** The group of icons also has the class `bl-pagination`. This is a choice of the overnight run, not confirmed by the owner.
- **Found by:** agent
- **Reported:** no
