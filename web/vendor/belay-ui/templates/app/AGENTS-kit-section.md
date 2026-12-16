<!--
Paste the section below into the AGENTS.md of an application repository.
Replace <app> with the CSS prefix of the application, for example "rtr".
Replace <version> with the kit version in vendor/belay-ui/VERSION.
-->

## User interface: Belay Lab UI

This application uses Belay Lab UI <version>, a CSS kit for broadcast-engineering applications. The kit is in `vendor/belay-ui/`.

### Read first

Before you write or change a screen, read these files:

1. `vendor/belay-ui/llms.txt`: the classes, tokens, attributes and markup.
2. `vendor/belay-ui/GUIDE.md`: the rules for the operator. Each rule has a "Gap" line when the kit does not support it yet.

Copy markup from `llms.txt`. Do not guess a class name. When `llms.txt` and `GUIDE.md` do not agree, obey `GUIDE.md`. Record the problem in `KIT-FEEDBACK.md`.

### Do not change the kit

- Do not edit a file in `vendor/belay-ui/`.
- Do not make a new `bl-` class. Do not override a `bl-` class in application CSS.
- When the kit has no class for a need:
  1. Write the CSS in the application under the prefix `<app>-`.
  2. Read only `--bl-*` semantic tokens in that CSS. Do not write a colour, size, radius or shadow. Do not read `--bl-hue-*`.
  3. Add an entry to `KIT-FEEDBACK.md`.

### Load order

In `<head>`, in this sequence:

```html
<meta name="color-scheme" content="light dark">
<script src="vendor/belay-ui/js/prefs.js"></script>
<link href="vendor/belay-ui/fonts/belay.css" rel="stylesheet">
<link href="vendor/belay-ui/css/bl.tokens.css" rel="stylesheet">
<link href="vendor/belay-ui/css/bl.css" rel="stylesheet">
```

At the end of `<body>`, load `vendor/belay-ui/js/guard.js` and `vendor/belay-ui/js/number.js`. Put `<span data-bl-prefs></span>` in the top toolbar. With `prefs.js`, do not set `data-theme`, `data-density`, `data-scale`, `data-scrollbars` or a font size on `<html>`. Put each row of actions, the top header too, in `bl-toolbar` or `bl-header__actions` so that it wraps at a large scale.

Icon paths in `<use href>` are relative to the page: write `vendor/belay-ui/icons/lucide.svg#name`. Use only icon ids that are in the sprite.

### Rules that agents break most

- A control shows device state, not the state that the operator asked for. Keep the old state and set `aria-busy="true"` until the device confirms.
- Put `data-guard="<what the action does>"` on each action that is dangerous or that you cannot undo. Examples are: take a source to a destination on air, delete a preset, restart a device, and remove a lock.
- Do not apply a change to a device when the operator edits a field. Collect the edits, show them with `bl-state-commit` and a `bl-savebar`, and apply them with a `bl-btn--commit` button.
- The kit gives no keyboard scripts for menus, tabs, dialogs or grids yet. Write them in the application. Follow the WAI-ARIA Authoring Practices.
- Blue (`--bl-accent`) is only for focus and for items that the operator selects to act on. Location and values have no colour.
- "OK" is grey and "no data" is purple. Green is for a confirm button, not a status.
- Always show a status with a word or an icon, not with colour only.
- Show old data as old. Show the time of the last update.
- Use one word for one meaning on all screens. Use the words in `GLOSSARY.md` if this repository has one.
- A control never changes size when it is pressed or its state changes. Put `bl-btn--async` on each button that can show `bl-btn--loading`. Keep its label the same while it loads.
- Put `bl-modal` inside `bl-modal-backdrop`. Put a floating menu in `bl-menu-wrap`. Put `data-bl-tip` on a `bl-tip-host` wrapper, never on the control.

### Before you say a screen is done

Look at the screen in a browser over HTTP, not `file://`. Make sure of each item:

- The screen works in the dark theme and in the light theme.
- The screen works at 130% scale and with reduced motion.
- On a touch panel, the screen works at density 3.
- No request to `vendor/belay-ui/` fails.
- The text uses Atkinson Hyperlegible. In the developer tools, the computed font family starts with `AH`.
- A long device name, a long list and an empty list do not break the layout.
- Each control works with the keyboard, and the focus outline shows.

### Report problems

Add an entry to `KIT-FEEDBACK.md` when one of these occurs:

- A rule in `GUIDE.md` or `llms.txt` is wrong or not clear.
- You wrote `<app>-` CSS to fill a gap in the kit.
- A kit component broke with real data.
- You did the wrong thing because of the kit, and a person corrected you.
- A screen is hard to read or to operate, for example because of spacing, contrast or a small target.

Do not open issues on `belaylab/ui`. A person reads `KIT-FEEDBACK.md` and reports the entries.

### Update the kit

Do this only when a person asks:

1. Delete `vendor/belay-ui/`.
2. Unzip the new release into `vendor/`. The zip holds one `belay-ui/` folder.
3. Read `vendor/belay-ui/CHANGELOG.md`.
4. Fix each change that has an effect on this application.
5. Change the kit version in this section.
