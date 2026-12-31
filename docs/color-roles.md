# Color roles

Each color in Sode has one job. A normal, healthy state shows no color (dark cockpit). The reasons are in [ADR 0013](adr/0013-dark-cockpit-color-roles.md).

The rules:

1. A normal, healthy state shows no color.
2. Color shows only a state that needs attention or a change in progress.
3. Each color has one job.
4. Every colored state also has text, an icon or a shape. The red and green of Belay Lab UI, Sode's UI kit, are almost the same lightness. So this cue is what lets a color-blind user tell them apart.

There is no setting for a quieter or a louder mode.

Sode uses the color roles of Belay Lab UI (ADR 0014). The kit's rules are in `web/vendor/belay-ui/llms.txt` and `GUIDE.md`. Where the kit gives a role a different job, this page wins.

Colors are of two kinds. **Identity** colors say what a thing is. **State** colors say what is happening. They follow the rules above on every page. Outside panel pages, identity shows as a role bar only (decision O3, 2026-12-17). A role bar is the narrow bar on the left edge of a chip (`sode-chip`, ADR 0015) or of a patch box. Panel pages keep their fills, because a panel is an input device. The Grid popup on the main page is not a panel page. It also uses role bars: its names have role bars and no fills.

The style-repair phases bring the code to these rules. Where the code differs now, this page is the target.

## Identity

| Role | Token or class | Where it can show | Non-color cue |
|---|---|---|---|
| Source | `--bl-source` (sage) | The role bar of a source end, patch box or chip on every page that is not a panel page. The fills of the panel pages | The word Source, the box label, the "from" side of a route |
| Destination | `--bl-dest` (khaki) | The role bar of a destination end, patch box or chip, and of the plan items in a Confirm. The fills of the panel pages | The word Destination, the box label, the "to" side of a route |
| Level | The level's color from Look and feel > Level colors (`levelStyle` in `web/levels.js`), else the kit's signal color of its position. One source for level picks, level slots and the Grid panel's routed pie. Level 1 is green by default | The `sode-level` swatch (ADR 0015) of a level pick or slot that shows the level's label: flat, square, with no rim, and with black or white ink by contrast. On the main page the outer corners of the block are round (owner 2026-12-30). A level that is off shows as a stripe, and one that is on shows as a fill. A pick that is off also has a pale wash of its color (owner 2026-12-22). The Grid panel's routed pie. Never as a state or an outline anywhere else | The level's label in the swatch; on against off is a fill against a stripe |
| Tie line | `--bl-tieline` (slate) | Tie lines only: the dot of the chosen tie line and the cable in the Tie line picker, the wire of the tie confirm page and the role bar of a tie line chip. The chosen row has no fill (O3) | The word Via, the tie line's name |

The Communication Log (`/log`) and later monitoring pages show no identity fills, only state colors. A level swatch with its label is the one exception.

An Administrator can choose the Source, Destination and Take colors and a Preset color in Look and feel > Role colors (ADR 0014 addendum, 2026-12-20). A chosen Source, Destination or Take color takes the place of the kit's token wherever that token shows. So the roles above stay the same: Take is still every Take and an unsaved Save. A chosen Preset color fills an idle Preset square on the panel pages and is the role strip of a preset chip. Words on a chosen fill are black or white, whichever reads at 4.5:1 or more. Grid names keep the Grid's mix of the role color into the control fill, now with the chosen color. They take the ink for that fill. A blank color keeps the kit's look. State colors do not change: a viewed square or name keeps `--bl-view`, and a current or routed one keeps `--bl-confirm`, whatever the Role colors are. A Preset square with no preset keeps the kit's disabled look. A display square on a Buttons panel can have a Cell color of its own (the editor's Cell tab). The display squares are Current Source, Panel Name, Instance Name, Page Name and Info. Muted mixes it into the control fill and Saturated fills with it, with black or white words. No Role color applies to these squares, so their own color always wins. The owner accepted this on 2026-12-21 (ADR 0014 addendum).

Level colors are identity, and level 1's default green is a stated exception to "Green is routed only" (decision G4). A level color is not a state, so a green level 1 does not say that anything is routed.

## State

| Role | Token or class | Where it can show | Non-color cue |
|---|---|---|---|
| Failure (red) | `--bl-status-error`, `bl-badge--error`, `bl-note--error`, `bl-alert--error`, `bl-toast--error`, `bl-state-offline`, `bl-conn--error` | A lost link (banner and the window's `bl-state-offline`), a failed or refused Take, invalid input, an offline panel page, a Degraded or Down router's icon and the Degraded note (with one router of several lost, also the `bl-conn--error` chip). A History row with the status Failed has a `bl-badge--error` badge, a red strip on the left and a faint red wash (`sode-role--failed`; owner 2026-12-22, in place of decision G10). A Retry that went through makes it Resolved, in plain words, and a click on the badge takes the strip and wash off. The other History statuses are plain words. The kit's cannot-undo button, `bl-btn--danger`, is red too (see Buttons) | The banner's words and the wire glyphs, the failure text, the word Failed, the `circle-x` state glyph, "Offline", the invalid field's note |
| Caution (amber, the kit's yellow). Amber is Take only (decision G8), apart from a warning and unsaved work | `--bl-status-warn`, `--bl-commit`, `--bl-commit-fill`, `bl-btn--commit`, `bl-badge--warn`, `bl-note--warn`, `bl-state-commit` | A warning, unsaved work (unsaved Settings: the window's `bl-state-commit` and an amber Save), and every Take control (armed or not) on every page: the main page's Take and Confirm (the Confirm's head is the kit's plain head: the kit keeps `bl-modal__header--warn` for device state), the phone's Go, sheet and slider, the Grid popup's Take, the Buttons and Grid panels' Take. Also an Undo swipe and Save and reconnect. In the Tie line picker, the left bar and the count badge of a tie line whose take changes Affected destinations | The word Take with its key ("Take (T)"), the armed pulse, "Unsaved changes", the warning text, the `loader-circle` state glyph, the count badge ("3 change") |
| Routed (green) | `--bl-confirm`, `--bl-current-idle`, read by a `sode-` class. The kit has no class for the current source | The current source on a destination (panel pages), and a panel cell's connected ring. A Take that succeeded does not show green: its banner is neutral, as a `done` result is (decision G7). In the Tie line picker, the left bar of a tie line that carries the source already: the source is the current source on its upstream destination. The kit's finish button, `bl-btn--ok`, is green too (see Buttons) | The source name in the cell, the History row's "ok", the picker's "Has it" with its check |
| Selection and focus (accent) | `--bl-accent` | The selected item in a list (the panel on /panels and in the panel picker), focus rings, the Find result that was found | The button's words, `aria-current`, the focus ring's shape |
| Protected (teal in the kit) | `--bl-protect`, read by the kit's `bl-xpt--protected` | A protected crosspoint of a Grid. Elsewhere a Protect or a Router lock shows its words in the text color, with the shield icon outside the buttons of a panel: the kit has no protect class for a mark (KIT-FEEDBACK.md) | The word Protected or Router lock |
| Staged destination (orange) | `--bl-view`, `--bl-view-idle`, `sode-badge--staged` | A staged destination on the main page and on a Grid: its chip in the Staged list (the `--bl-view-idle` tint), the staged label under a Grid panel destination and the "Staged" badge of a plan item in the Confirm (decision G8). The buttons of a panel do not use it (see Panels). The Take control stays amber | "Staged" |
| Override (blue, the kit's royal) | `--bl-status-override` (`.sode__stepframe`, `.sode__stepbar`) | Stepped in: the border and bar while a user is stepped in as another user. The kit's override is an override that is in force, and Step in puts aside the user who signed in. The keyboard cursor mark (`sode-cursor`) and the pick rings use it too (owner 2026-12-19) | "Bo stepped in" with Step out in the bar |
| Busy (the kit's info blue, dashed) | `bl-state-busy` | A Settings Save between the press and the server's answer. Nothing else | "Saving…" in the save bar |
| No data (purple) | `--bl-status-idle`, `bl-badge--idle`, `bl-dot--idle` | A state that Sode does not know yet: a Router link before its first state comes, router names before Sode reads them, and a bar with no data in the uptime strip. Nothing else is purple | The words ("not known"), the `circle-minus` state glyph |

Healthy states are neutral:

- The Server and Router state icons when connected (`--bl-text`, with the `circle-check` glyph).
- The ok bars of the uptime graph (`--bl-text-muted`).
- The ok PIN dots on the lock screen ("Welcome").
- The panel status when ok, and the toast timer ring.
- Online on /panels.
- Approval cards that wait, are approved or are cancelled.
- A Take that succeeded: its banner (Take resolved) has the kind `ok` in `web/banner.js`, which is neutral as `done` is (`web/tones.js`, decision G7).
- A result that is not a Take, for example "Theme changed", "History cleared for everyone", "Import done", "Protected" or "Router names updated". Its banner has the kind `done` in `web/banner.js`: neutral, and it closes itself as a Take's does. The banner's countdown bar has the result's tone: grey for a neutral result (`bl-progress__bar--ok`), never the accent (owner 2026-12-19).
- The "Yes" marks in the setup wizard's presets table.

The kit's `ok` status (`--bl-status-ok`, `bl-badge--ok`, `bl-alert--ok`, `bl-toast--ok`) is grey, so it agrees with the dark cockpit. It is never green. A Take that succeeded is not green either: its banner is neutral.

Location and values are neutral too, and never have the accent:

- Location (`--bl-current`): the current tab, page or menu item, and a sort arrow. Also the current step of the setup wizard and of the phone's patch summary, and the name of who is signed in.
- Values (`--bl-latch`, `--bl-text-on-latch`): a pressed, checked or latched control, set from `aria-pressed` or `bl-btn--selected`. Examples are History's Filters while filters are on, a done step of the setup wizard and its picked preset.

Section headings (the Settings topic bands, the save review's topics) are neutral lines (`--bl-edge-hard`). Links have the kit's own link color.

## Window states

The kit's window states go on the window frame (`.sode__frame` in index.html, panels.html, paneleditor.html and log.html, set by `web/windowstate.js`). It is a layer the size of the window, over dialogs and the page's big scroll bar. An outline on `<html>` would go under both (KIT-FEEDBACK.md). The kit shows the state with the highest priority. Each state also has words.

| State | When | Words |
|---|---|---|
| `bl-state-offline` | The Lost link banner shows: the Server link is lost, or every router link is lost. One router of several lost is the `bl-conn--error` chip, not this | The Lost link banner |
| `bl-state-commit` | Settings has unsaved edits | "Unsaved changes" in the `bl-savebar` |
| `bl-state-busy` | A Settings Save waits for the server. The Save takes off `bl-state-commit`; a refused field puts it back | "Saving…" in the `bl-savebar` |

The kit's `override` status (blue, `--bl-status-override`) is Stepped in, in the State table above, and the keyboard cursor mark (owner 2026-12-19, ADR 0015 addendum). Sode uses no `bl-*--override` class: the step-in border and bar are `sode-` classes that read the token.

Info is neutral: info badges and notes are a plain `bl-badge` or text, with the badge's square. Every Protect's and Router lock's chip, yours or another system's, is a plain `bl-badge` with its shield. A change that waits for an Approval is neutral too: its note under the field and the save bar's "not saved" line are plain `bl-note`. A refused save is red in both places. A neutral alert or toast is the kit's grey `bl-alert--ok` or `bl-toast--ok`. Examples are a result banner of kind `info`, "Imported.", the Inbox toast, an approval card that waits and a panel back online. A plain `bl-alert` or `bl-toast` is the kit's info blue, so Sode does not use one. The info blue has no state job.

Write each status class (`bl-btn--commit`, `bl-alert--warn`, `bl-badge--error`) in full, never from a template such as `` `bl-alert--${kind}` ``. The status tone table, `web/tones.js`, gives each status kind its class on each surface (badge, alert, note, toast, banner, dot, text). So one kind has one color on every page. A builder that shows a status reads its class there, and `web/test/colorroles.test.mjs` sees every color.

A Tie line picker shows a Protected or a Reserved tie line in grey (`--bl-text-disabled`). Its words say who set it and when, or which panel reserves it. A person cannot pick a Protected one. A Reserved one has a caution badge "Reserved", and the tie confirm page names it.

Each choice of the Tie line picker shows its state at a glance (`choiceLook` in `web/tiepickrules.js`). The bar is on the left and has the width `--bl-accent-bar-w`, as the bars of the source and destination chips.

- Has it: the tie line carries the source already. Routed bar and "Has it".
- In use: the take changes Affected destinations. Caution bar and a `bl-badge--warn` with the count ("3 change").
- Free: the take changes nothing else. No bar and no color.
- Best: the first choice that the planner ranks usable. A plain `bl-badge` "Best" only, with no outline. It can have any other state.

## Accent

The accent (`--bl-accent`, `--bl-accent-hover`, `--bl-accent-wash` and `--bl-accent-muted`) is always the kit's periwinkle. Sode sets no accent tokens and has no server color: the owner removed the Branding settings (2026-12-16). The app icon is the kit's dark accent on a dark tile (`internal/app/icon.go`).

### Buttons

Every button is a Belay Lab UI button as it is (ADR 0014, "Kit wins everywhere", 2026-12-16). Sode has no button classes of its own. The kit's `GUIDE.md` gives the variants. This table says which job each variant has in Sode:

| Job | Class | Rule |
|---|---|---|
| Main action of a form or dialog | `bl-btn` | The default plate |
| Take | `bl-btn--commit` | Every Take with a route to take, and Save while edits are unsaved (not the Presets dialog's Save, see below). Never on a disabled button. The main page's Take with empty boxes is a plain `bl-btn` (owner, 2026-12-21) |
| Positive finish of a task | `bl-btn--ok` | Only for a finish, such as Approve, Send or Finish |
| Irreversible action | `bl-btn--danger` | Only for an action that cannot be undone |
| Cancel, Close | `bl-btn--outline` | The dismiss button of a dialog (Cancel or Close) only |
| Icon only | `bl-btn--ghost` with `bl-btn--icon` | One size for all |

`web/test/buttonroles.test.mjs` enforces this table: it lists each use of these classes with its reason. A disabled button never shows amber: `commitLook` in `web/core.js` takes `bl-btn--commit` off while the button is disabled. A button that waits for the server is the kit's `bl-btn--async`, with `bl-btn--loading` while it waits (`loadingLook`), and keeps its label.


- `bl-btn` (raised grey): the default. A button that only opens something, steps through a flow or saves nothing.
- `bl-btn--outline`: Cancel, and Close in a dialog footer.
- `bl-btn--commit` (amber): applies unsaved changes, and every Take. It is never on a disabled button. A Save is `bl-btn--commit` while changes are unsaved and a plain `bl-btn` when nothing is unsaved (Settings, the Filters dialog). The Presets dialog's Save is always a plain `bl-btn`, because it is beside Take and sends nothing (owner, 2026-12-21). The panel editor's Save and Retry save are `bl-btn--commit` whenever they take a press. A failed save shows in red in the note, not on the button.
- `bl-btn--ok` (green, `--bl-confirm`): completes a task. Examples are Approve, Add (a preset from History or the patch boxes), Make key, Send, Export, Copy, Copied and Assign. Open Sode at the end of setup is green too. Finish in the setup wizard and the Lock's Sign in key are green too. The owner must confirm this second job for green (ADR 0014 addendum).
- `bl-btn--danger` (red): an action that cannot be undone. The owner must confirm this second job for red (ADR 0014 addendum). The files that use it:
  - `web/editorchanged.js`: Load new copy, which drops the unsaved edits of a panel that changed elsewhere.
  - `web/editorleave.js`: Discard and exit, which drops the unsaved edits of a panel.
  - `web/editorlib.js`: Delete an icon from the library.
  - `web/editorpagebar.js`: Delete a page and its cells.
  - `web/editortemplates.js`: Confirm delete of a template (the armed Delete).
  - `web/panelkeytab.js`: Rotate, Revoke or Replace a panel's key.
  - `web/panelslist.js`: the armed Delete of a panel (Press again to delete).
  - `web/importtab.js`: Replace and restore, which replaces what the backup holds.
  - `web/keyview.js`: Confirm revoke of an API key.
  - `web/myclients.js`: Confirm remove of one of My API clients (it deletes the client and its keys at once).
  - `web/presetdialog.js`: Delete a preset in the Presets dialog (the armed Delete, Confirm delete).
  - `web/profiles.js`: Confirm remove of a preset or a filter set in a Profile.
  - `web/users.js`: Confirm remove of a user in Manage users (the armed Remove).
  - `web/index.html`: Clear History for everyone (Settings > Look and feel > History).
- `bl-btn--ghost`: a quiet button with no plate, such as an icon in a toolbar.
- `bl-btn--selected` or `aria-pressed`: a toggle.

## Panels

Panel pages (`/panels/<id>`, the Grid panel and the panel editor) keep their colors. A panel is an input device.

| Role | Token | Cue |
|---|---|---|
| Source cell, idle | The kit's source crosspoint, `bl-xpt--source` (`--bl-source`) | The source name |
| Destination cell, idle | The kit's destination crosspoint, `bl-xpt--dest` (`--bl-dest`) | The destination name |
| Current source on a Buttons panel | `--bl-confirm`, solid | "Showing here" at the bottom of the cell |
| Viewed destination | A dashed ring in `--bl-text-muted`, with no fill. It ends over a strip that has words. A solid frame means Showing here | The dashed ring, and the row over the cells |
| Waits for Take, each button of a panel | A strip in `--bl-commit-fill`, as Take is (owner, 2026-12-30, for the Multiview picker) | "Staged", with the source on a destination |
| Current source on a Multiview Page and a Source Page | A frame and a strip in `--bl-text-strong`, white in dark and black in light. No green on these Pages (ADR 0014 addendum) | "Showing here" |
| Protected, Sending, each button of a panel | Muted text on the button, no fill | "Protected", "Sending" |
| Failed, each button of a panel | A strip and a frame in `--bl-status-error` | An x and "Failed" |
| Grid popup on the main page | Not a panel page: names with role bars and no fills (decision G1) | The names and the role bars |
| Grid panel crosspoints | Bare crosspoints on the sunken patch field with a thin crosshair, no role color at rest (decision O5). A Via has the `--bl-tieline` mark. A routed crosspoint is its pie alone: the `--bl-current-idle` tint has the source sage's hue, so it is not used. A protected destination's row is a grey band of the field | The crosspoint's routing marks; the pie of a routed crosspoint |
| Grid panel source and destination bars | Bars with the kit control radius (owner, 2026-12-20): the role color (`--bl-source`, `--bl-dest`) mixed into the control fill, with a role bar on the grid edge. A picked name is the solid role color with a ring. The corner words have `bl-rolebar--source` and `bl-rolebar--dest` | The bar's words, "Sources" and "Destinations" |
| Panel editor's selected squares | The accent ring (`--bl-accent`), inside the square | The Cell tab's heading, such as "3 Source cells selected" |
| Take cell and Take button | `--bl-commit` (amber), with the armed pulse | The word Take |
| Grid panel level pie | The Level colors setting, as the level picks | The level picks' labels |

Panel status marks (Broken, Name moved) are an icon with optional text (docs/panels-design.md). They are gray: a Broken item is not a failure and does not wait for Take.

### One word for one state

`web/statewords.js` is the one table of the states with the word, the icon and the color of each page. The panel pages read their words from it. `web/test/statewords.test.mjs` fails on a second word, icon or color for a state. It also fails on yellow that is not Take or "waits for Take" on a panel. A place that still breaks the rule is in `web/test/falsesignals.mjs` with its reason. An entry there that exempts nothing fails too.

### Colors that people choose

The Role colors and the Cell color are free. When a color looks like a status, a line under the box names the status, for example "This color looks like a failure." It never refuses the color. `web/statuscolor.js` compares the hue with the hues of the kit. A pale or gray color gives no warning. The Take color can be yellow.
