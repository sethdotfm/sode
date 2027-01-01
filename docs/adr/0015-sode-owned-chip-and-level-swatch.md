# Sode owns two visual parts: the chip and the level swatch

The owner decided on 2026-12-17 that Sode has exactly two Sode-owned visual parts. All other parts stay the kit's own (ADR 0014, "Kit wins everywhere"). The audit of `integration/overnight` is in `audit/summary.md`. The plan is in `audit/spec.md`.

## The two parts

1. **`sode-chip`** (decision O1). One chip look in every place. The corners are 8 px (`--bl-radius-control`). The rim is 1 px with the composer boxes' resting edge (`--bl-text-muted`; owner 2026-12-19, a black rim did not read as a button in dark). The fill is the base fill. A chip for a route end has a role bar on its left edge: sage for a source, khaki for a destination and slate for a tie line. The modifiers are `sode-chip--src`, `sode-chip--dst` and `sode-chip--tie`. A chip that a person can press looks the same as a display chip at rest. The kit's hover and focus show that it can be pressed.
2. **`sode-level`** (decision O2). One level swatch in every place. The fill is flat and has the level's color. It has no rim and no corners, and it is square. There is room round the number. The ink is black or white, chosen by contrast with the fill, so that every level reads in both themes. The tall cell that stands for all levels stays.

Both parts read only `--bl-*` tokens and the Level colors setting. They set no kit token and change no kit part.

## Why

The kit has no chip with a role bar and no flat level swatch. So each call site picked a kit part for itself, and the audit found 7 chip looks and 8 swatch looks. A person cannot learn one look from seven. One builder for each part, with one look, fixes this.

## Consequences

- Both parts are entries in KIT-FEEDBACK.md as kit candidates. They move upstream to Belay Lab UI later. When the kit ships them, Sode drops `sode-chip` and `sode-level` and uses the kit's parts.
- `web/test/kitlook.test.mjs` will allow exactly the rules of these two parts, each with the properties it sets. The test change comes in the first style-repair phase, not with this ADR. Until then the test does not allow them.
- Route ends are built only through `sode-chip`, and levels only through `sode-level`. A test checks this later.
- docs/color-roles.md gives the color of a chip or a swatch. Outside panel pages, identity shows as a role bar (O3). A level color is identity, so it fills a swatch.

Considered: keep a kit part at each call site. Rejected: this is how the seven looks grew. Also considered: wait for the kit to ship both parts. Rejected: the style repair does not wait for upstream work.

## Addendum (owner, 2026-12-19): marks the kit draws wrong

The owner looked at the style repair and found kit defaults that break O1 and the cursor rules. Sode owns these marks too. They are in web/sodeparts.css, they read only `--bl-*` tokens, and each has a narrow kitlook ALLOW entry and a KIT-FEEDBACK.md entry.

- **Role strip inside the rim.** The kit's `bl-rolebar--*` is a thick left border, so it meets the top and bottom border with a miter and squares the corners. `sode-role sode-role--src|dst|levels|error` and the role chips draw a straight strip inside the 1 px rounded rim. Inputs use `--bl-space-4`, chips `--bl-space-3`.
- **Cursor marks in the override color.** The kit's active menu item uses `--bl-current`, the location color. The owner asked for the kit's override color on a keyboard cursor, so `sode-cursor` draws it in `--bl-status-override`. The tie picker ring, the Grid popup's picked header rings and the uptime bar rings use it too. The Grid panel's own cursor keeps its look (O5).
- **Selection marks on the left.** The kit's vertical tab marks the right edge. `sode-here` draws a straight bar on the left, inside the round corners.
- **Rounded table heads.** A table head or block with a fill sits in a `bl-panel`, which has the panel radius, so it has no square corners next to rounded parts.

## Addendum (owner, 2026-12-20): Grid names use the kit control radius

The Grid panel's name bars have the kit's control corners (`--bl-radius-control`), not square corners. This replaces the square corners of decision O5 for the names only. The axis words are a kit part and stay as the kit draws them.

## Addendum (owner, 2026-12-22): two-tone level picks and Failed rows

- **Level picks.** A pick that is off has a pale wash of its color over the stripe. It is the same on the main page, in the Grid popup and on every other page with level picks. A level slot, for example in History, keeps the plain fill, so a table stays calm.
- **Failed History rows.** `sode-role--failed` draws the role strip in the error color on the left of the row, with a faint wash. It goes when a Retry goes through or when a person clicks the Failed badge.

## Addendum (owner, 2026-12-30): round corners on the main page's level block

The owner's words, through the planning session: "The home page main level chips should have the 4 rounded corners like the mini version." The mini version is the level grid in a History row, which is in a kit button.

- The four outer corners of the block have the kit's control radius (`--bl-radius-control`). A square has no corners of its own. Its size, its gaps and its place stay the same.
- This is for the main page: the level picks, the level strips under the boxes, and the same two parts on the phone. Other pages keep square corners.
- `web/levelcorners.js` finds the squares at the outside of the block, since a block wraps in a narrow window. With an odd number of levels, the tall first square has both left corners. When the last row is not full, the row over it also ends in a round corner.
- The kit has no part for this. It rounds a full control, or the two ends of a button group with one row. The kitlook ALLOW entry is "Level block corners".

## Addendum (2026-12-30): the Multiview picker buttons

`sode-tile` is a third Sode-owned part. It is each button of a Multiview Page and a Source Page but Take. The owner approved the picture of it on 2026-12-30.

What the picture and the run 1 spec give:

- The kit's button fill with a thin rim. A window has its name small and its source large. A source has its name only.
- A strip at the bottom for one state. Its room is always there, and an empty strip draws nothing.
- "Staged: CAM 5" on a window and "Staged" on a source, on the yellow fill of Take (the owner chose the word on 2026-12-31. It was "Next"). "Showing here" with a white frame. "Protected" in gray. "Back" with an arrow.

Choices of the overnight run, not confirmed by the owner:

- The frame reads `--bl-text-strong`. It is white in the dark theme and black in the light theme, where white does not show.
- "Sending" in gray while a take is out. "Router down" with its icon in the strip. A good Result as an icon in the strip for 5 seconds.
- A failure is a red strip with an x and a red frame.
- A plain Destination cell that is viewed has a dashed gray ring.
- Clear, Undo, a Preset and the Page cells on these Pages have the same look.
- On a phone the strip has room for two lines.

The part reads only `--bl-*` tokens. Its kitlook ALLOW entry is "Multiview picker buttons". The panel spec of the kit (`panels/SPEC.md`) is a draft for keys with a tile and a badge. The differences are in KIT-FEEDBACK.md, so that the kit can take the part.

## Addendum (2026-12-31): the state strip and the dashed ring on each Buttons panel

Hard rules 5 to 8 (AGENTS.md) take the rust fill of a viewed and a staged destination away. In its place, each Source, Destination, Preset and Undo cell of a Buttons panel has the state strip of `sode-tile`. The other parts of `sode-tile` stay on the Multiview Pages.

Choices of the overnight run, not confirmed by the owner:

- The strip on plain Buttons panels, with the words of the Multiview picker. It replaces the arrow line and the pulse of a staged cell.
- The dashed gray ring of a viewed destination on each of these panels.
- "Protected" in words, without the kit's dashed look. That look is almost the same as the dashed ring.
- The check of a good take is in the lower corner, in the room of the strip.
- The Broken icon and the "Panel updated" alert are gray. Yellow means Take only.

The kitlook ALLOW entry "Multiview picker buttons" also has the strip and the ring of these cells.
