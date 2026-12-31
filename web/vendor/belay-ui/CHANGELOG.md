# Changelog

All changes that an application can see are in this file. The version numbers follow Semantic Versioning. `AGENTS.md` gives the rules for each type of release.

## Unreleased

## 0.2.5

- New folder `panels/`: draft rules for control panels (`SPEC.md`) and a sheet that shows each state (`tiles.html`). The sheet also simulates seven types of colour blindness. `GUIDE.md` rule 10 gives the short version. The classes in `panels/tiles.css` are not public API. Green on a panel key means attention: an important operation is in progress, for example a recorder that records. Only the badge is green, and it pulses slowly.
- New `data-bl-status="traditional"` scope for graphs and history bars. In it, `--bl-status-ok` and `--bl-lamp-ok` are green, and `--bl-status-idle` and `--bl-lamp-idle` are grey. New token `--bl-hue-green-lamp`. `tools/contrast.mjs` also checks the traditional colours. `GUIDE.md` rule 4: select one scheme, dark cockpit or traditional, for all the graphs in an application.
- New script `js/bigscroll.js` and attribute `data-bl-bigscroll="y|x|xy"`. The script draws a big scroll bar that always shows and is sized in `rem`. It works in Firefox, which cannot size a native bar, and on macOS, which hides native bars. Add `little` to the value for a small secondary list. Set the attribute on `<html>` for the page bar. New classes `bl-bigscroll`, `bl-bigscroll--y|x|little|page|drag`, `bl-bigscroll__thumb`, `bl-bigscroll__corner` and `bl-bigscroll-host`. New tokens `--bl-bigscroll-w`, `--bl-bigscroll-w-little`, `--bl-bigscroll-inset-little`, `--bl-bigscroll-thumb-min-little`, `--bl-bigscroll-page-w` and `--bl-z-bar`. New attributes `data-bl-bigscroll-room` (your CSS keeps the room of the bar) and `data-bl-bigscroll-ready` (the script sets it). For a scroller that your script makes, call `blBigScroll.attach()`.
- The toast stack keeps clear of the big page bar.
- `GUIDE.md` rule 9: give a big scroll bar where the operator must scroll.
- New scale choice Auto, the default in `js/prefs.js`. With `data-scale="auto"` on `<html>`, the root is 100% up to 2400 px wide. On a wider window it grows to 150% at 3840 by 2160. The window height also limits it. New value `data-scale="auto"` and new token `--bl-scale-auto`. A fixed step still keeps its size on each screen.
- `js/prefs.js` keeps only the values that the operator selects, so a new default reaches them. An operator with the old saved scale 100% gets Auto, because 100% was the old default. A `[data-scale="150"]` layout rule does not apply in Auto.

## 0.2.4

- The dark theme warn and commit colour, fill and lamp are gold (`#facc15`, hover `#fcd34d`), not lemon. The two themes now use one yellow hue.

## 0.2.3

- The light theme warn and commit colour is a deep gold (`#7e5e01`, hover `#624800`), not olive brown. Text contrast falls from 6.76:1 to 5.04:1 and stays above AA.
- The overlay shadow is darker in the dark theme, so menus, dialogs, tooltips and toasts stand out from the panels behind them.
- `llms.txt` describes `--bl-shadow-overlay` correctly: a 1px rim and a soft shadow, not a hard block.

## 0.2.2

- `js/prefs.js` sets `data-scale` on `<html>` to the scale that the operator selects. A page can change its layout at a large scale with `[data-scale="150"]`.
- `bl-header` and `bl-header__actions` wrap to a second row in a narrow pane. Status words and icon buttons stay on the screen at scale 150.
- `GUIDE.md` rule 9: put each row of actions in a row that wraps, and keep each action on the screen at scale 150 in a 320 px window.

## 0.2.1

- New class `bl-btn--async`. Put it on each button that can show `bl-btn--loading`: the button keeps room for the spinner at rest, so it does not change size and its label does not move. A guarded button keeps its size without it.
- The current tab and menu item no longer use bold text, because bold text made them wider. The bar and the strong text colour show them.
- Drawer content keeps the open width while the drawer moves, so it slides in whole and its text does not wrap again. New tokens `--bl-drawer-w` and `--bl-drawer-w-wide`.
- `GUIDE.md` rule 2: a control keeps its size, and panels move whole.

## 0.2.0

- New class `bl-menu--end`: the menu opens towards the start, for a trigger near the end of the page.
- A button in a `bl-tip-host` inside `bl-btn-group` loses its inner corners.
- `js/guard.js`: a second press after 0.4 seconds fires, also when the operating system counts it as a double-click. A held Tab or arrow key moves past a guarded control.
- A latched commit button has no yellow rim. In forced colours, a latched button shows the system highlight on hover too.
- With reduced motion, `bl-dot--pulse` keeps a still halo, so an alarm that is not acknowledged still looks different.
- Inline `code` goes to the next line whole, and breaks only when it is longer than the line.
- Right-to-left: tooltips stay centred, and the current menu item and the toast exit mirror.
- New folder `templates/app/` in the release. `AGENTS-kit-section.md` is a section for the `AGENTS.md` of an application. `KIT-FEEDBACK.md` is the file for feedback from the trial.
- The licence is now the Unlicense. The kit is in the public domain, and closed-source applications can use it. The fonts (SIL OFL 1.1) and the icons (ISC and MIT) keep their own licences. Each source file has `SPDX-License-Identifier: Unlicense`.

## 0.1.0

- The version number starts again at 0.1.0. No release of 1.0.0 came from this repository. Until the trial in three applications ends, a minor release can remove or rename part of the public API. `AGENTS.md` lists the public API.
- The files come from Belay Lab UI 1.0.0 in the belay-lab repository. The licence is the GNU General Public License, version 3 or later.
- Each source file has an SPDX licence identifier.
- `NOTICE.md` lists the licences of the fonts and the icons.
- `bl-state-offline` is now only for the link that all data on the screen comes from. For one device, use `bl-conn--error` and show the age of its data.
- `data-agent-secret` and `data-agent-hidden` are labels only. The kit does nothing with them.
- `js/guard.js` keeps an `aria-describedby` value that the application sets.
- The scale examples use 130%, a step that `js/prefs.js` gives. `prefs.js` sets the font size of `html`. Do not also set it in your CSS.
- Dark cockpit for location and values: the current tab, sub tab, vertical tab, menu item, page and sort arrow, and a pressed, checked or on control, are now neutral. The current tab and menu item also use bold text. They do not use the accent. New tokens `--bl-current`, `--bl-latch`, `--bl-latch-hover`, `--bl-latch-muted` and `--bl-text-on-latch`. Removed: `--bl-accent-tab` and `--bl-accent-subtab`.
- Status dots are bright lamps. New tokens `--bl-lamp-ok`, `--bl-lamp-warn`, `--bl-lamp-error`, `--bl-lamp-info`, `--bl-lamp-override` and `--bl-lamp-idle`. A rim in the status colour keeps 3:1 contrast on a light surface. `bl-dot` is now 12px. The dot in a `bl-badge` uses the same lamp colour.
- `bl-dot--pulse` shows a halo around the dot. The dot does not fade.
- Put `bl-modal` inside `bl-modal-backdrop`. The backdrop now covers the window, dims the page and centres the dialog. A modal stops at the height of the window, and its body scrolls.
- Put a floating menu and its trigger in `bl-menu-wrap`. A `bl-menu` is now absolutely positioned: outside `bl-menu-wrap`, it leaves the page flow. A menu has no list marks, stops at 20rem high and scrolls. New tokens `--bl-menu-max-h`, `--bl-menu-max-w` and `--bl-overlay-margin`.
- `--bl-z-dropdown` is now 700, below the modal scrim. An open page menu no longer shows over a dialog.
- Put `data-bl-tip` on a `bl-tip-host` wrapper around the control. A tip on the control itself shows nothing. The tip text wraps at `--bl-tip-max-w`. A tip no longer removes the guard mark, the spinner or the arrow of its control. New token `--bl-tip-max-w`.
- Light theme: the commit button and warn alerts, banners, toasts and progress bars have a yellow surface with dark text. They no longer look brown. New tokens `--bl-commit-fill`, `--bl-commit-fill-hover`, `--bl-text-on-commit`, `--bl-status-warn-wash` and `--bl-hue-yellow-fill-hover`. `--bl-status-warn-fill` is clear yellow in the light theme.
- `bl-btn--selected` and `aria-pressed="true"` show on each button variant. A pressed button keeps readable text on each variant.
- `bl-btn--loading` shows the spinner before the label. The label stays visible, and the button becomes a little wider. Removed: `--bl-loading-ink`.
- A guarded control shows a shield mark. An armed control has a heavy neutral rim. New tokens `--bl-guard-glyph` and `--bl-guard-delay`. `--bl-guard-mark` is now 1rem.
- A held key, a double-click or a second press in less than 0.4 seconds does not fire a guarded control. A control with `aria-disabled="true"` never arms. A link with `data-guard` arms on the first click and opens on the second.
- Buttons, chips, badges, status labels and tabs stop at the width of their container. Put `bl-truncate` on the label text to show an ellipsis. Inline code no longer breaks inside a class name.
- In the phone layout, a table keeps its content width and the grid scrolls sideways. A status keeps its word.
- `llms.txt` gives the full `bl-alert` markup, the `.active` rule for `bl-tabpanel`, the width rule for `bl-field`, the icon sprite path and the font link. Firefox 121 is the minimum.
- New check `node tools/llms.mjs`. It fails when `llms.txt` or `GUIDE.md` names a class, token or attribute that the kit does not define. CI runs it.
- `bl-chip__remove` holds an `<svg class="bl-icon">` with the `x` icon, not a "×" character. The icon centres on the chip label.
- New class `bl-check-group` for a row of check boxes, radios or switches. The space between two items is wider than the space between a box and its label.
- Hover fills, rims and text colours fade in over `--bl-motion-fast` (0.1 seconds). With reduced motion, they change at once.
- Each scroller, the page included, shows a full bar by default. The bar takes its own space, so it does not cover text, and it does not wait for hover. New `prefs.js` setting "Scrollbars": Always (default) or Auto (`?scrollbars=auto`). Auto sets `data-scrollbars="auto"` on `<html>` and gives scrollers other than `bl-scroll`, `bl-pane`, `bl-grid-body` and `textarea` back to the operating system.
- Toasts close with an animation: add `bl-toast--leaving`, then remove the toast after `--bl-motion-exit` (new token, 200 ms). Error toasts, alerts and banners use the new `--bl-status-error-wash`.
- New file `GUIDE.md`. It gives the user-experience rules for applications and lists the gaps in the kit. The release zip contains it.
- Status colours follow the dark cockpit rule. `--bl-status-ok` is grey, `--bl-status-warn` and `--bl-commit` are yellow, `--bl-status-idle` (no data) is purple and `--bl-protect` is teal. `--bl-status-error` stays red.
- New status state: override. Use `--bl-status-override` and the `--override` variant of `bl-dot`, `bl-badge`, `bl-alert`, `bl-banner`, `bl-toast`, `bl-icon` and `bl-modal__header`.
- New token `--bl-confirm` and `--bl-confirm-hover`. These keep the green for `bl-btn--ok`, `bl-field--ok` and `bl-input--valid`. No kit class shows the current routing source yet. Use `--bl-confirm` for it.
- New class `bl-badge--idle`. A `bl-badge` with no state is now neutral grey.
- Removed: `--bl-status-ok-hover`, `--bl-hue-amber`, `--bl-hue-amber-hover`, `--bl-hue-amber-fill` and `--bl-hue-magenta`. Use `--bl-confirm-hover`, `--bl-commit`, `--bl-status-warn` and `--bl-status-warn-fill`. `--bl-hue-magenta` has no replacement.
- Window states: new `bl-state-fault`, `bl-state-warn`, `bl-state-busy` and `bl-state-standby`. Each frame is an inset outline, thus the content does not move. When more than one state is on, the frame shows the state with the highest priority.
- New optional `js/number.js`. It makes the up and down buttons on a `bl-number-wrap` field operate.
- A form label column grows to fit its labels. Removed: `bl-form__label--after`.
- On-accent text stays visible when the operator hovers over a commit, ok or danger button.
- The reference site has no router demo. The log demo is new, and the phone demo shows the reference site at phone size.
- `bl-alert`, `bl-toast` and `bl-conn--ok`/`--warn` have a full rim in the status colour. They have no coloured bar on the left edge. The icon and the words show the status.
