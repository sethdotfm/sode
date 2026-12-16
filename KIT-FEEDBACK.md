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

<!-- Add the newest entry below this line. -->

### 2026-12-16 · gap · prefs.js drops the view transition of a theme change

- **Kit version:** 0.2.1
- **Where:** web/prepaint.js (`kitSet`), web/vendor/belay-ui/js/prefs.js:64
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
- **Workaround:** prepaint.js puts `data-theme` on `<html>` before it calls `set`. Its `sodeKit.apply`, the one bridge that device.js calls, writes the viewer's theme back into `belay-ui-prefs` after it gives the kit a held theme.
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
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · No neutral alert or toast

- **Kit version:** 0.2.1
- **Where:** web/base.css:741 (`.sode-alert--plain`, `.sode-toast--plain`), web/banner.js:52, web/inbox.js:41
- **What happened:** A plain `bl-alert` or `bl-toast` has the info blue (`--bl-status-info`). Sode shows info and a healthy result with no color (dark cockpit), and an app must not change a `bl-` class.
- **What was expected:** A neutral alert and toast, for example a `--neutral` modifier, or a plain one that is grey as `ok` is.
- **Workaround:** A `sode-alert--plain` or `sode-toast--plain` class beside each plain one sets the fill and the edge from `--bl-surface-raised`, `--bl-edge` and `--bl-text-muted`.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · An app that draws its own tip cannot turn off the CSS tip

- **Kit version:** 0.2.1
- **Where:** web/base.css:483 (`.sode-tip::after`), web/touch.css, web/lock.css
- **What happened:** Sode draws every tip in one fixed element on the body, so that no modal or scroller cuts it in a browser with no anchor positioning. The wrapper's `::after` still draws the kit's tip, and the kit gives no attribute, class or token to turn it off.
- **What was expected:** A way to keep `bl-tip-host` and `data-bl-tip` with no CSS tip, for example a token that sets its `content`, or a `bl-tip-host--script` modifier.
- **Workaround:** Each wrapper also has `sode-tip`, and `.sode-tip::after { content: none }` turns the kit's tip off. Rules that hide a tip set `display: none` on `.sode-tip::after`, which tooltip.js reads.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Tip wrapper changes the layout of its control

- **Kit version:** 0.2.1
- **Where:** web/base.css (`.sode-tip`, `.sode__next-slot > .sode-tip`, `.sode-up__bars > .sode-tip`), web/gridpopup.css, web/history.css, web/lock.css
- **What happened:** `bl-tip-host` is an inline flex box. It becomes the flex or grid item in place of its control. A control that is absolute, a flex child with `flex: 1`, a grid item with a `grid-area` or a target of a `>` selector loses that rule. A host around a hidden control still takes room and a gap.
- **What was expected:** A host that takes no box of its own (for example `display: contents` with an anchor on its child), and a host that hides with its control.
- **Workaround:** Each host also has `sode-tip`. Sode CSS moves the layout rule to the host (`.sode-tip:has(> [hidden])` hides it). Selectors with `>` now use a descendant.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Tip side and edge cannot be read from the computed style

- **Kit version:** 0.2.1
- **Where:** web/tooltip.js:54 (`tipLook`)
- **What happened:** The kit places the tip with CSS anchor positioning. `getComputedStyle(host, '::after')` gives `auto` for `top`, `bottom`, `left` and `right` in each case. A script cannot read the side or the edge of the tip from it. Sode draws every tip in one fixed element, so that no modal or scroller cuts it.
- **What was expected:** The kit does not clip a tip in a modal or a scroller, or it gives a way to place the tip with a script that reads the kit's `bl-tip--*` classes.
- **Workaround:** `tipLook` reads the wrapper's `bl-tip--top`, `bl-tip--start` and `bl-tip--end` classes. It reads wrap and width from the `::after`.
- **Found by:** agent
- **Reported:** no

### 2026-12-16 · gap · Tip on a table cell or a bar in a strip

- **Kit version:** 0.2.1
- **Where:** web/uptimebars.js:12, web/settingsprotects.js:100
- **What happened:** A tip on a cell, a bar of the uptime strip or a text span needs a host around it. In a strip of many thin bars the host must take the width and the flex rule of the bar.
- **What was expected:** A kit pattern for a tip on a part of a row or a strip, without a wrapper.
- **Workaround:** `.sode-up__bars > .sode-tip` takes the flex rule of the bar.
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
