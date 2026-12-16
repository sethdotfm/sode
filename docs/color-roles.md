# Color roles

Each color in Sode has one job. A normal, healthy state shows no color (dark cockpit). The reasons are in [ADR 0013](adr/0013-dark-cockpit-color-roles.md).

The rules:

1. A normal, healthy state shows no color.
2. Color shows only a state that needs attention or a change in progress.
3. Each color has one job.
4. Every colored state also has text, an icon or a shape. The red and green of Belay Lab UI, Sode's UI kit, are almost the same lightness. So this cue is what lets a color-blind user tell them apart.

There is no setting for a quieter or a louder mode.

Sode uses the color roles of Belay Lab UI (ADR 0014). The kit's rules are in `web/vendor/belay-ui/llms.txt` and `GUIDE.md`. Where the kit gives a role a different job, this page wins.

Colors are of two kinds. **Identity** colors say what a thing is. They can always show. **State** colors say what is happening. They follow the rules above on every page.

## Identity

| Role | Token or class | Where it can show | Non-color cue |
|---|---|---|---|
| Source | `--bl-source` (sage) | Source ends, patch boxes and chips on the main page and every page that is not a panel page | The word Source, the box label, the "from" side of a route |
| Destination | `--bl-dest` (khaki) | Destination ends, patch boxes and chips, the plan items in a Confirm | The word Destination, the box label, the "to" side of a route |
| Level | `--bl-signal-*`, or the level's own color (`levelStyle` in `web/levels.js`) | Only inside a level chip that shows the level's label. Never as a state, a fill or an outline anywhere else | The level's label in the chip |
| Tie line | `--bl-tieline` (slate) | Tie lines only: the chosen tie line, its dot and the cable in the Tie line picker, the wire of the tie confirm page, and the Via marks | The word Via, the tie line's name |
| Theme color | `--brand-color` from Branding (`[data-brand]` in `web/base.css`) | The border round the page: which server this is. Sode makes the accent from it (see Accent) | The site name in the title bar |

The Communication Log (`/log`) and later monitoring pages show no identity fills, only state colors. A level chip with its label is the one exception.

## State

| Role | Token or class | Where it can show | Non-color cue |
|---|---|---|---|
| Failure (red) | `--bl-status-error`, `bl-badge--error`, `bl-note--error`, `bl-alert--error`, `bl-toast--error`, `bl-state-offline`, `bl-conn--error` | A lost link (banner and the window's `bl-state-offline`), a failed or refused Take, invalid input, an offline panel page, a Degraded or Down router's icon (with one router of several lost, also the `bl-conn--error` chip). Nothing else is red | The banner's words and the wire glyphs, the failure text, the `circle-x` state glyph, "Offline", the invalid field's note |
| Caution (amber, the kit's yellow) | `--bl-status-warn`, `--bl-commit`, `--bl-commit-fill`, `bl-btn--commit`, `bl-badge--warn`, `bl-note--warn`, `bl-modal__header--warn`, `bl-state-commit` | A warning, unsaved work (unsaved Settings: the window's `bl-state-commit` and an amber Save), and every Take control (armed or not) on every page: the main page's Take and Confirm (and the Confirm's head, `bl-modal__header--warn`), the phone's Go, sheet and slider, the Grid popup's Take, the Buttons and Grid panels' Take, the staged label under a Grid panel destination. Also an Undo swipe and Save and reconnect. In the Tie line picker, the left bar and the count badge of a tie line whose take changes Affected destinations | The word Take with its key ("Take (T)"), the armed pulse, "Unsaved changes", "staged", the warning text, the `loader-circle` state glyph, the count badge ("3 change") |
| Routed (green) | `--bl-confirm`, `--bl-current-idle`, read by a `sode-` class (`sode-alert--routed` for the banner). The kit has no class for the current source | The current source on a destination (panel pages), and a Take that just succeeded (a Take resolved banner, a panel cell's connected ring). In the Tie line picker, the left bar of a tie line that carries the source already: the source is the current source on its upstream destination. Nothing else is green | The source name in the cell, the banner's words ("Take resolved"), the History row's "ok", the picker's "Has it" with its check |
| Selection, focus and the main action (accent) | `--bl-accent`, `sode-btn--primary` | The main action of a form or dialog, the selected item in a list (the panel on /panels and in the panel picker), focus rings, the Find result that was found | The button's words, `aria-current`, the focus ring's shape |
| Protected (teal in the kit) | `--bl-protect` | Protected destinations (a Protect or a Router lock), as today | The shield icon and the word Protected or Router lock |
| Viewed or staged destination (orange) | `--bl-view`, `--bl-view-idle` | A destination that is viewed or staged: the destination cells of the panel pages (see Panels), and a staged destination on the main page (its chip in the Staged list has the `--bl-view-idle` tint). The Take control stays amber | The destination name, the outline when viewed, "staged" |
| Override (blue, the kit's royal) | `--bl-status-override` (`.sode__stepframe`, `.sode__stepbar`) | Stepped in: the border and bar while a user is stepped in as another user. The kit's override is an override that is in force, and Step in puts aside the user who signed in. Nothing else has this blue | "Bo stepped in" with Step out in the bar |
| Busy (the kit's info blue, dashed) | `bl-state-busy` | A Settings Save between the press and the server's answer. Nothing else | "Saving…" in the save bar |
| No data (purple) | `--bl-status-idle`, `bl-badge--idle`, `bl-dot--idle` | A state that Sode does not know yet: a Router link before its first state comes, and router names before Sode reads them. Nothing else is purple | The words ("unknown"), the `circle-minus` state glyph |

Healthy states are neutral:

- The Server and Router state icons when connected (`--bl-text`, with the `circle-check` glyph).
- The ok bars of the uptime graph (`--bl-text-muted`).
- The ok PIN dots on the lock screen ("Welcome").
- The panel status when ok, and the toast timer ring.
- Online on /panels.
- Approval cards that wait, are approved or are cancelled.
- A result that is not a Take, for example "Theme changed", "History cleared for everyone", "Import done", "Protected" or "Router names updated". Its banner has the kind `done` in `web/banner.js`: neutral, and it closes itself as a Take's does. The banner's countdown bar is the accent.
- The "Yes" marks in the setup wizard's presets table.

The kit's `ok` status (`--bl-status-ok`, `bl-badge--ok`, `bl-alert--ok`, `bl-toast--ok`) is grey, so it agrees with the dark cockpit. It is never green. A Take that succeeded a moment ago is green through a `sode-` class that reads `--bl-confirm`.

Location and values are neutral too, and never have the accent:

- Location (`--bl-current`): the current tab, page or menu item, and a sort arrow. Also the current step of the setup wizard and of the phone's patch summary, and the name of who is signed in.
- Values (`--bl-latch`, `--bl-text-on-latch`): a pressed, checked or latched control, set from `aria-pressed` or `bl-btn--selected`. Examples are History's Filters while filters are on, a done step of the setup wizard and its picked preset.

Section headings (the Settings topic bands, the save review's topics) are neutral lines (`--bl-edge-hard`). Links have the kit's own link color.

## Window states

The kit's window states go on the window frame (`.sode__frame` in index.html, set by `web/windowstate.js`). It is a layer the size of the window, over dialogs and the page's big scroll bar. An outline on `<html>` would go under both (KIT-FEEDBACK.md). The kit shows the state with the highest priority. Each state also has words.

| State | When | Words |
|---|---|---|
| `bl-state-offline` | The Lost link banner shows: the Server link is lost, or every router link is lost. One router of several lost is the `bl-conn--error` chip, not this | The Lost link banner |
| `bl-state-commit` | Settings has unsaved edits | "Unsaved changes" in the `bl-savebar` |
| `bl-state-busy` | A Settings Save waits for the server. The Save takes off `bl-state-commit`; a refused field puts it back | "Saving…" in the `bl-savebar` |

The kit's `override` status (blue, `--bl-status-override`) is Stepped in, in the State table above. Sode uses no `bl-*--override` class: the step-in border and bar are `sode-` classes that read the token.

Info is neutral: info badges and notes are a plain `bl-badge` or text, with the badge's square. Your own Protect's chip is a plain `bl-badge` with its shield. A plain `bl-alert` or `bl-toast` is neutral too. Examples are a result banner of kind `info`, "Imported.", the Inbox toast, an approval card that waits and a panel back online. The kit makes them blue (`--bl-status-info`) and has no neutral alert or toast. Sode never changes a `bl-` class, so each plain one also has `sode-alert--plain` or `sode-toast--plain` (`web/base.css`, tokens only, a KIT-FEEDBACK.md entry). The info blue has no state job.

Write each status class (`bl-btn--commit`, `bl-alert--warn`, `bl-badge--error`) in full, never from a template such as `` `bl-alert--${kind}` ``. Map a kind to a class with a table, so `web/test/colorroles.test.mjs` sees every color.

A Tie line picker shows a Protected or a Reserved tie line in grey (`--bl-text-disabled`). Its words say who set it and when, or which panel reserves it. A person cannot pick a Protected one. A Reserved one has a caution badge "Reserved", and the tie confirm page names it.

Each choice of the Tie line picker shows its state at a glance (`choiceLook` in `web/tiepickrules.js`). The bar is on the left and has the width `--bl-accent-bar-w`, as the bars of the source and destination chips.

- Has it: the tie line carries the source already. Routed bar and "Has it".
- In use: the take changes Affected destinations. Caution bar and a `bl-badge--warn` with the count ("3 change").
- Free: the take changes nothing else. No bar and no color.
- Best: the first choice that the planner ranks usable. A plain `bl-badge` "Best" only, with no outline. It can have any other state.

## Accent

With a theme color, the accent (`--bl-accent`, `--bl-accent-hover`, `--bl-accent-wash`, and `--bl-accent-muted`, which the kit mixes from `--bl-accent`) is that color. This shows which server this is on every page that shows the brand: the main page, /log, /panels and the panel pages. With no theme color, the accent is the kit's periwinkle.

The rule is in `web/accent.js` (tests in `web/test/accent.test.mjs`):

- Sode keeps the OKLCH hue and chroma of the theme color, and moves only its lightness, for each theme. It moves it only as far as necessary for two checks. Accent text has at least 4.5:1 on every surface of that theme (`--bl-surface-*`). `--bl-text-on-accent` has at least 4.5:1 on an accent fill. Light makes it darker, dark makes it lighter. The sRGB gamut can lower the chroma.
- The hover color is 0.07 darker (light) or lighter (dark), with the same check.
- The page border itself keeps its own color. Only the accent changes.
- The Step in frame and the red lost-link outline do not change.
- `brand.js` sets the tokens on the root when the hello comes, and keeps them in the `localStorage` key `sode-accent`. `prepaint.js` sets them from that key before the first paint, so a reload shows no periwinkle first. No theme color removes the key.

### Reserved hues

These OKLCH hues are measured from Belay Lab UI 0.2.1 in both themes:

| State | Hue |
|---|---|
| Failure (red) | 20 to 28 |
| Caution (amber, Take) | 98 to 99 |
| Routed (green) | 156 |
| Protected (teal) | 182 to 186 |
| Tie line (`--bl-tieline`) | 286 to 288 |
| Override (Stepped in) | 264 to 267 |
| Busy (the kit's info blue, dashed) | `bl-state-busy` | A Settings Save between the press and the server's answer. Nothing else | "Saving…" in the save bar |
| No data (purple) | 300 to 302 |

A hue in a range or 30 degrees from it is in the reserved zone. An accent there can look like a state, or a selected tie line can look like any other tie line. A grey (OKLCH chroma below 0.02) has no hue and is never in the zone.

`RESERVED` in `web/accent.js` and the offered Branding colors were chosen against the hues of PatchBay 2.2.1, before Sode moved to Belay Lab UI. They are not checked against the hues above yet. Against them, Teal (hue about 191) is in protected's zone. Violet (about 298) and Lilac (about 315) are in the zones of the tie line and of no data. Blue (about 239) is in the zone of override, which Step in uses now.

Branding offers Blue, Teal, Violet and Lilac (`--bl-signal-16`, hue about 315), and Custom. In both themes, each offered color is at least 0.1 from each other one in OKLab distance (`distance` and `MIN_APART` in `web/accent.js`). So no two look alike (web/test/accent.test.mjs). Green, amber and pink are retired (`Retired` in `config.BrandColors`), since they look like states. Sky and Slate are retired, since they looked too much like Blue and Teal. A config with a retired color still loads and draws, and the picker shows it while it is the saved value. Sode never refuses a custom color. For a color in the reserved zone, Settings and the setup wizard show an amber caution note with an icon under the picker. The accent still uses the color.

### Buttons

- The main action of a form or dialog is `sode-btn--primary` (`web/base.css`): a `bl-btn` filled with `--bl-accent`, with `--bl-text-on-accent` text. The kit has no class for it. `bl-btn--ok` is not used, since green is routed only.
- A Save that switches to `bl-btn--commit` while changes are unsaved keeps doing that. With no unsaved changes it is `sode-btn--primary` (the Presets and Bookmarks editors). A failed or refused save shows in red in the note, not on the button.
- A button that only deletes or discards is `bl-btn--outline`. The Confirm (churning letter and lockout) guards it.
- A button that only opens something and saves nothing is a plain `bl-btn` (New panel on /panels).
- `bl-btn--danger` is left in one place, since it shows a failure: the panel editor's **Retry save** (`web/editortoolbar.js`), after a save failed twice.

## Panels

Panel pages (`/panels/<id>`, the Grid panel and the panel editor) keep their colors. A panel is an input device.

| Role | Token | Cue |
|---|---|---|
| Source cell, idle | `--bl-current-idle` (green wash) | The source name |
| Destination cell, idle | `--bl-view-idle` (orange wash) | The destination name |
| Current source | `--bl-confirm`, solid | The source name; "current" for a screen reader |
| Viewed destination | `--bl-view`, solid | The destination name, the outline when viewed |
| Staged destination, pending source | The pulse between the idle and the state color, with a ring | The ring, "staged" |
| Grid panel source and destination bars | `--bl-source`, `--bl-dest` | The bar's words, "Sources" and "Destinations" |
| Take cell and Take button | `--bl-commit` (amber), with the armed pulse | The word Take |
| Grid panel level pie | The level colors | The level picks' labels |

Panel status marks (Broken, Name moved) are an icon with optional text (docs/panels-design.md).
