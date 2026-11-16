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
`node prototype/panels/serve-grid.mjs`, then open :8131 and flip with `?variant=A|B|C`, the yellow bar or ←/→. State (bottom left) shows the lists.

One grid view (`grid/gridview.js`) shown three ways; the earlier B (cell matrix) and C (level stripes) were dropped for it.

- A, panel with editor: the grid plus Edit grid, a drawer with ordered lists (drag, up/down, remove, pin) and a fuzzy add-from-router filter. Pins are a panel setting: pinned rows and columns stay stuck at the edge while scrolling, filter or not. Pin buttons show on names only while editing.
- B, shared panel (`/panels/<id>`): the same grid with the panel's own header (name, shared, router status, guest, full screen) and no editor.
- C, Sode main: the grid as a Grid tab beside History. Sode's Source, Destination and Levels boxes drive it: typing narrows the grid's columns or rows, Enter picks the best match, scrolls there and moves on; with both picked the route is staged and Enter opens the confirm. A click on the grid fills the boxes back; several pending routes list under the boxes.

The grid itself: square cells, 17 levels (V and 16 audio; level chips in two rows as on the home page, V double), level pies on crosshairs, 56 sources by 46 destinations, thick always-on scrollbars, no rubber-band or swipe-back on a trackpad. Names wear Sode's own source and destination colours (sage and khaki). Corner filters (s, d) stacked above the Destinations label narrow the grid. Click, Shift-click or Cmd-click names to pick rows and columns; a click on a box in a picked row or column stages a 1:1 diagonal through it. Hover rings each target, numbers them on a diagonal and outlines their names. Right-click a box or destination smooth-scrolls to its current source; right-click a source steps through the destinations that have it. Enter opens the main page's churning-letter confirm (500ms lockout). The first Esc drops picks, a second drops pending routes. Mouse drags never select text. Light theme has a light patch field.

Turned down on the way: filters on their own edges at different sizes; filters paired in the top bar; one filter box for both edges; pin buttons on the main view; the brighter green and orange role colours.
