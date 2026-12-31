DISCLOSURE: This was written by an LLM.

# Belay Lab UI

Belay Lab UI is a CSS design system for broadcast signal-routing and device-control applications. It has dark and light themes. It contains no framework and has no build step.

Belay Lab UI is for mission-critical applications. `GUIDE.md` gives its user-experience rules. The rules make operator errors hard. They also make each control show the state that the device confirms.

Reference site: <https://belaylab.github.io/ui/>. The reference site shows each component, its markup, two example applications and a phone-size view of the reference site.

## Contents

| Path | Contents |
| --- | --- |
| `css/bl.tokens.css` | The design tokens: colour, type, space, size and motion. Do not change it. To change a value, set the token again in the CSS of your application. |
| `css/bl.css` | The components. This file reads values from the tokens only. |
| `fonts/` | `belay.css` and the fonts that it loads: Atkinson Hyperlegible Next, Atkinson Hyperlegible Mono and Inter. |
| `icons/lucide.svg` | The Lucide icon sprite, version 0.460.0. |
| `js/prefs.js` | Optional. Keeps the theme, density, scale and scrollbar setting that the operator selects. |
| `js/guard.js` | Optional. Makes a `data-guard` button operate on the second press only. |
| `js/bigscroll.js` | Optional. Draws a big scroll bar that always shows on each `data-bl-bigscroll` scroller, in each browser. |
| `js/number.js` | Optional. Makes the up and down buttons on a `bl-number-wrap` field operate. Without it, the browser shows its own buttons. |
| `llms.txt` | Rules and a class list for AI coding agents. |
| `GUIDE.md` | The user-experience rules for applications, and the gaps in the kit. |
| `panels/` | Draft rules and an example sheet for control panels: Stream Decks and touch panels. |
| `templates/app/` | A section for the `AGENTS.md` of an application, and a `KIT-FEEDBACK.md` file to copy. |
| `VERSION` | The release number. |
| `index.html`, `demo/` | The reference site. Do not copy these into your application. |
| `tools/` | The contrast check, the class check, the documentation check and the release script. |

## Add Belay Lab UI to an application

1. Download `belay-lab-ui-<version>.zip` and `SHA256SUMS` from the Releases page.
2. Make sure that the checksum is correct: `shasum -a 256 -c SHA256SUMS`.
3. Unzip the file. The zip contains one folder, `belay-ui/`.
4. Put the `belay-ui/` folder in your application, for example at `vendor/belay-ui/`. Do not change the names of the folders in it.
5. Add the links in the order that the example page shows.
6. Serve the application over HTTP. Do not open it as a `file://` page, because the browser then blocks the icons and the fonts.
7. If an AI agent writes code in your application, paste `templates/app/AGENTS-kit-section.md` into the `AGENTS.md` of your repository. Replace the placeholders in it.
8. Copy `templates/app/KIT-FEEDBACK.md` to the root of your repository.

The `belay-ui/` folder contains `css/`, `fonts/`, `icons/`, `js/`, `panels/`, `templates/`, `llms.txt`, `GUIDE.md`, `VERSION`, the licence files and the changelog. `js/` is optional. Keep `llms.txt` and `GUIDE.md` if an AI agent writes code in your application.

Do not change the copied files. To change a value, set the token again in the CSS of your application. When the kit has no class for a need, `GUIDE.md` tells you what to do.

### Example page

```html
<!DOCTYPE html>
<html lang="en" data-theme="dark">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="color-scheme" content="light dark">
  <title>My application</title>
  <link href="vendor/belay-ui/fonts/belay.css" rel="stylesheet">
  <link href="vendor/belay-ui/css/bl.tokens.css" rel="stylesheet">
  <link href="vendor/belay-ui/css/bl.css" rel="stylesheet">
  <link href="app.css" rel="stylesheet">
</head>
<body class="bl-page">
  <header class="bl-toolbar">
    <span class="bl-toolbar__title" role="heading" aria-level="1">My application</span>
  </header>
  <main class="bl-panel">
    <div class="bl-body">
      <button class="bl-btn bl-btn--commit">Apply</button>
      <button class="bl-btn bl-btn--danger" data-guard="Deletes the preset">Delete</button>
      <button class="bl-btn bl-btn--icon" aria-label="Play">
        <svg class="bl-icon" viewBox="0 0 24 24" aria-hidden="true"><use href="vendor/belay-ui/icons/lucide.svg#play"/></svg>
      </button>
    </div>
  </main>
  <script src="vendor/belay-ui/js/guard.js"></script>
  <script src="vendor/belay-ui/js/number.js"></script>
</body>
</html>
```

The `color-scheme` meta tag makes the browser paint the correct background before the CSS loads. Put only layout rules in `app.css`.

### Do a check of the installation

1. Open the page in a browser over HTTP.
2. Open the network panel of the developer tools.
3. Make sure that no request to `vendor/belay-ui/` fails.
4. Make sure that the page links `fonts/belay.css`. `bl.tokens.css` does not load the fonts. Without the link, the page shows system-ui and gives no error.
5. Make sure that the text shows in Atkinson Hyperlegible, not in a system font. In the developer tools, the computed font family starts with `AH`.
6. Make sure that the icons show. The `href` of `<use>` is relative to the page, not to the CSS. Write the path to your vendored sprite.

### Install a new release

1. Delete the old `vendor/belay-ui/` folder.
2. Copy the new release into its location.
3. Read `CHANGELOG.md` for the changes that can have an effect on your application.

## Settings

**Theme.** Without `data-theme`, the page uses the theme of the operating system. For a control room, set `data-theme="dark"` on `<html>`. Then the monitors do not change when the operating system changes.

**Scale.** All sizes are in `rem`. To make the full interface larger, set `html { font-size: 130%; }`. Do not use `zoom`. If you use `zoom` and a root font size together, the interface becomes too large.

**Large screens.** Set `data-scale="auto"` on `<html>` to let the window size set the scale. Up to 2400 px wide, the root is 100%. Above 2400 px, the root grows to 150% at 3840 by 2160. The window height also limits it, so an ultrawide window grows as a 16:9 window of the same height. `prefs.js` uses Auto by default.

**Density.** Set `data-density` on `<html>` or on one region. Use `1` for grids and logs, `2` for most pages and `3` for pages that the operator reads and for touch panels. The default is `2`.

**Phone layout.** Set `data-bl-layout="phone"` on `<html>`. This removes the minimum page width and puts splits, forms and dialogs in one column.

**Operator preferences.** `prefs.js` writes the theme, density and scale of the operator onto `<html>`. It removes a `data-theme` value and replaces a `data-density` value that the page sets. It also sets the font size of `html`, and it puts the scale in `data-scale` on `<html>`. The default scale is Auto (`data-scale="auto"`). A fixed step, for example 100%, keeps that size on each screen. A media query in `rem` does not change with the font size of `html`. To change a layout at a large scale, use a selector such as `[data-scale="150"]`. This selector does not apply in Auto. By default each scroller shows a full bar, and no bar covers text. The scrollbar setting "Auto" sets `data-scrollbars="auto"` on `<html>` and gives other scrollers back to the operating system. Use one of these two methods:

- Set the values in the page and do not load `prefs.js`.
- Load `prefs.js` as a classic script in `<head>`, before the style sheets. Then put `<span data-bl-prefs></span>` in a toolbar. The operator selects the values.

**Big scroll bars.** Load `bigscroll.js` at the end of `<body>`. Set `data-bl-bigscroll="y"`, `"x"` or `"xy"` on each scroller that the operator must use. The script draws a bar in `rem` that always shows, also in Firefox and on macOS. Add `little` to the value for a small secondary list. Set the attribute on `<html>` to give the page a big bar. The phone layout keeps native bars.

**Guarded actions.** Add `data-guard="<what the action does>"` to a button. With `guard.js`, the first press arms the button and shows the text. A second press does the action. It must come after 0.4 seconds and within 3 seconds. A held key or a double-click does not count. A disabled or `aria-disabled` control never arms. A link with `data-guard` arms on the first click and opens on the second. To give more time, set `--bl-guard-window`.

## Browser support

Belay Lab UI needs Chrome 123, Safari 17.5 or Firefox 121, or a later version. The tokens use `light-dark()`. Submenus and the dimmed labels of disabled controls use `:has()`, which needs Firefox 121.

## Rules

- **One accent colour.** The accent colour shows focus and the items that the operator selects to act on, for example table rows. Do not add a second accent colour.
- **Location and values have no colour.** The current tab, page and menu item, and a pressed, checked or on control, are normal states. They use the neutral `--bl-current` and `--bl-latch` tokens.
- **Six status states.** The states are ok, warn, error, info, override and idle. Always show a status with text or an icon, not with colour only.
- **Dark cockpit.** A system that is good stays grey. Only states that need the operator have a colour: warn is yellow, error is red, override is blue and idle (no data) is purple. Info uses the accent blue.
- **Graphs have two colour schemes.** Use one scheme for all the graphs in your application. Dark cockpit is the default. For traditional, put `data-bl-status="traditional"` on the element that holds the graph. In that element, ok is green and idle (no data) is grey. `GUIDE.md` gives the rules.
- **Green confirms.** `--bl-confirm` is the colour of `bl-btn--ok`, `bl-field--ok` and `bl-input--valid`. Use it also for the current routing source. The kit has no class for that yet, so write your own class.
- **Yellow is for changes that are not saved.** `bl-btn--commit` applies changes that the operator made. It has the same yellow as warn. Green `bl-btn--ok` completes a task, for example Done or Unlock. Do not use the two classes on one action.
- **Red buttons are for actions that you cannot undo.** Use `bl-btn--danger` for these actions only.
- **Corners come from tokens.** Controls have 8px corners and panels have 10px corners. Only menus, dialogs, tooltips and toasts have a shadow.
- **Icons come from the sprite.** Use only the icon names in `icons/lucide.svg`. Always set `viewBox="0 0 24 24"`.
- **Class names start with `bl-`.** The names use the BEM pattern, for example `bl-btn--commit` and `bl-form__label`.

## Window states

A window state puts a frame around the full window. Use it for a state that the operator must see when they work in a submenu. Put the class on the outermost element. Also show the state in words, for example in a `bl-banner` or a `bl-conn`. The frame is an inset outline, thus the content does not move when the frame comes on.

More than one state can be on at the same time. The frame shows the state with the highest priority:

| Priority | Class | Frame | Meaning |
| --- | --- | --- | --- |
| 1 | `bl-state-offline` | Red, solid, pulses | The link that all data on the screen comes from is down. Do not trust the data on the screen. For one device, use `bl-conn--error`. |
| 2 | `bl-state-fault` | Red, dashed | The device reports a fault. |
| 3 | `bl-state-protect` | Teal, solid | The database has write protection. The operator cannot apply changes. |
| 4 | `bl-state-commit` | Yellow, solid | This session has changes that are not saved. |
| 5 | `bl-state-warn` | Yellow, dashed | The device reports a warning. |
| 6 | `bl-state-busy` | Blue, dashed | The device applies a change or does a synchronization. |
| 7 | `bl-state-standby` | Grey, dashed | The device is in standby or maintenance. |

A solid frame shows a state of this session: the link, the lock or changes that are not saved. A dashed frame shows a state of the device.

## Accessibility

Belay Lab UI meets WCAG 2.2 level AA in the dark theme and in the light theme.

- Text has a contrast ratio of 4.5:1 or more. The lowest ratio is 5.40:1 in the dark theme and 5.04:1 in the light theme.
- Control outlines, focus rings and scroll bars have a contrast ratio of 3:1 or more. Disabled controls are not included.
- Each control shows a 2px focus ring when the keyboard moves focus to it.
- Each button is 24px wide or more.
- When the operating system asks for less motion, transitions stop. Spinners turn slowly but do not stop, because they show that work continues.
- In Windows High Contrast mode, focus, selection and the check box marks stay visible.

Your application must also do these tasks:

- Connect each `bl-form__label` to its control with `for` and `id`.
- Give a text alternative to each status dot, colour sample and icon button.
- Add the ARIA roles and the keyboard operation for tabs, menus and dialogs. The reference site shows the roles. Your JavaScript must move the focus.
- Put `data-bl-tip` on a `bl-tip-host` wrapper around the control, not on the control. Give the control its own accessible name. Screen readers do not read `data-bl-tip` text.
- Give a toast stack `aria-live="polite"`. Give an error toast `role="alert"`.

## Development

Serve the repository over HTTP and open the reference site:

```sh
python3 -m http.server
```

Before you push a change, do the three checks. Each check stops with an error if it finds a problem.

```sh
node tools/contrast.mjs
node tools/classes.mjs
node tools/llms.mjs
```

`contrast.mjs` calculates the contrast of each documented colour pair in the two themes. `classes.mjs` makes sure that the reference site shows each class in `bl.css` and uses no class that `bl.css` does not have. `llms.mjs` makes sure that each class, token and `data-` attribute in `llms.txt` and `GUIDE.md` exists in the CSS or the scripts.

`AGENTS.md` has the rules for changes to this repository.

## Licence

Belay Lab UI is in the public domain under the Unlicense. You can copy, change and use it in open or closed applications. You do not have to give credit. Refer to `LICENSE`.

The fonts and the icons have their own licences. Refer to `NOTICE.md`.
