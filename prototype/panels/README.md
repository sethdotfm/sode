# PROTOTYPE: Sode Panels UI (throwaway, wipe me)

Three structurally different panel views over one stub router and panel engine. No server, no Sode
connection, no persistence. Run: `node prototype/panels/serve.mjs` then open
8101 (A), 8102 (B), 8103 (C). Each view has a prototype toolbar for mode and multi-destination,
which stands in for the settings page that comes later.

## Editor prototype (settings and grid editing)

Three editor layouts over one editor state (`shared/ed.js`) and shared views (`shared/edview.js`).
Run `node prototype/panels/serve-editor.mjs`, then open 8111 (A inspector), 8112 (B paint), 8113 (C navigator).
"Test it live" swaps the edit grid for the working stub panel with the panel's settings applied.
"Viewer is Trusted" shows how API client panels are gated. Save only clears the Unsaved badge.

Variants D (8114), E (8115) and F (8116, smart menu) is the smart cursor: a floating chooser on the selected square, a grip that extends a run, and a gesture pad
for multi-square selections. Templates (toolbar, A and D) are saved layouts whose cells come back unassigned.

## Panels root page (overview)

`node prototype/panels/serve-overview.mjs` serves three variants of `/panels` on :8121 (A, table with tabs and bulk bar), :8122 (B, tile gallery with mini grids, grouped) and :8123 (C, list and detail). Every page has a Regular user / Trusted user switch; `?role=trusted` and `?share=<id>&tab=link` open those states directly. The share modal (People, Link with key) is shared by all three.

## Grid panel mode (Buttons vs Grid)

Question: what does a second panel mode, Grid, look like? Sources run along the top, destinations down the left, and the panel's lists are picked from any router source or destination. The current 4x8 mode is Buttons.
`node prototype/panels/serve-grid.mjs`, then open :8131 and flip with `?variant=A|B|C`, the yellow bar or ←/→. Edit grid (toolbar) shows each variant's editor; State (bottom left) shows the lists.

- A (picked): crosspoint field with square cells and thick, always-on scrollbars, 56 sources by 46 destinations. Sources (top edge) and Destinations (left edge) are labelled in their role colours, each with its own fuzzy filter beside it (s, d) that narrows the grid. Top bar: large level chips (V double wide) with Select All/None as on the home page (f), a big Take. Hover a name and press its pin to keep that row or column stuck at the edge while scrolling; pinned ones ignore the filter. Click, Shift-click or Cmd-click names to pick rows and columns; a click on a box in a picked row or column stages a 1:1 diagonal through that box (dashed preview on hover). Enter opens the main page's confirm: a letter that changes every time, locked for 500ms, Esc cancels. Every pulse runs off one clock. Right-click a box or destination smooth-scrolls to its current source; right-click a source steps through the destinations that have it. Light theme has a light patch field. Editor is a drawer with ordered lists (drag, up/down, remove) and a fuzzy add-from-router filter; headers also drag on the grid.
- B: cell matrix. Each crosspoint is a button cell, the destination header says what it has now, levels in a chip strip. Editor is in place: grips and remove on headers, "+" slots between headers open a find menu.
- C: level stripes. Each cell has one stripe per level (click a stripe for that level only, the top band for the chosen levels). Editor is a full-page two-list builder with multi-select, Top/Up/Down/Bottom, number ranges and sort.
  - Filter layouts for A, switched by `&filters=` or the yellow pill above the grid: `pair` (both filters side by side in the top bar, same size, role-colour bar on each), `corner` (picked, the default: both stacked in the corner cell, the Destinations label under them), `one` (a single box; on Both it narrows whichever edge the text matches, or pick Sources or Destinations; s and d set the scope). The earlier layout, with each filter on its own edge at a different size, was turned down.
  - Since: names use Buttons mode's colours (sources green, destinations orange; muted when idle, full when picked). Hover rings each target box, numbers them on a diagonal and outlines their names on both edges. The first Esc drops picks, a second drops pending routes. Mouse drags never select text.
