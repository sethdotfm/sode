# UI audit rubric

Base: `integration/overnight` at 770374bd. Every finding cites one rule id from this file. A finding with no rule is a "taste" finding and must say so.

Scope: style only. The fix may change markup classes, CSS and layout. It must not change behavior (what a press does, what is sent, what is stored, keys, focus order, timing).

## Owner decisions (2026-12-17). These win over every other source.

- **O1 Chips.** Every chip in Sode has one look: a rounded rectangle, radius `--bl-radius-control` (8px), a 1px rim (the composer boxes' bright resting edge, `--bl-text-muted`, owner 2026-12-19: a black rim does not read as a button in dark), a white/base fill, and a role bar on the left edge (`--bl-rolebar-w`) where the chip has a role (source sage, destination khaki, tie line slate). Not the kit's pill chip. Reference: the destination patch box on the main page. Any chip with a different radius, rim, fill or height is a finding.
- **O2 Level swatches.** Every level swatch in Sode has one look: the flat filled swatch (no rim, no radius, level color fill, bold number) as in the route panel's "Currently on" block, but square (1:1) and with more room around the number. The tall "0" (all levels) cell keeps its place. Any rounded, outlined or non-square level swatch is a finding.
- **O3 Dark cockpit, strict.** Outside the panel pages (`/panels`, `/panels/editor`, `/panels/<id>`), a normal state has no color. No identity fills (source/destination/tie line fills) outside panel pages: identity shows as a role bar only. Panel pages keep their color, since their users need it.
- **O4 Kit everywhere.** Use the Belay Lab kit component wherever one exists, unchanged: buttons, inputs, selects, checks, switches, tabs, menus, modals, tables, toasts, banners, alerts, badges, status, tooltips, scroll bars (`bl-scroll`, `bl-scroll--lg`). Sode CSS is layout only. A `sode-` class that sets color, border, radius, shadow, font or control size on a kit part is a finding.
- **O5 Grid panel.** Keep the old Grid patch look (`web/gridpanel.css` before the kit move, commit 793cbb4b) for the grid itself. Its buttons and inputs use the kit.
- **O6 Role strip inside the rim (2026-12-19).** A role bar on a chip or input is a straight strip inside the 1px rounded rim, never a border-left that miters with the top and bottom border (`sode-role`, ADR 0015 addendum).
- **O7 Cursor and selection marks (2026-12-19).** A keyboard cursor mark is the kit's override color, `--bl-status-override` (`sode-cursor`, owner 2026-12-19). The Grid panel's own cursor stays as O5 says. A cursor or selection mark starts on the left, inside the radius (`sode-here`). A countdown bar takes its toast's tone, never the accent.
- **O8 No square block beside rounded parts (2026-12-19).** A table head or block with a fill or edge sits in a rounded kit part (`bl-panel`).
- **O9 Motion kept (2026-12-19).** A motion the style repair took out comes back on the kit's motion tokens (the Next chip and the others in KIT-FEEDBACK.md).

## Kit rules (web/vendor/belay-ui/llms.txt, GUIDE.md)

- **K1** No hard-coded color, size, radius or shadow. Read `--bl-*` semantic tokens only, never `--bl-hue-*`.
- **K2** Corners from `--bl-radius-*` only: 8px controls and inputs, 10px panels and overlays, 4px marks. (O1 overrides the pill for chips.)
- **K3** Overlays (menus, modals, popups, dropdowns) have a 1px rim and `--bl-shadow-overlay`. A dropdown under an input matches the input's radius and rim.
- **K4** Never remove or restyle focus outlines. One focus ring look everywhere.
- **K5** Accent is focus and selected-to-act-on only. Current tab/page/menu item and pressed/checked values are neutral (`--bl-current`, `--bl-latch`).
- **K6** Status is ok/warn/error/info/override/idle only, always with text or icon. Status dots are `bl-dot`; no painted dots.
- **K7** Green is `--bl-confirm` only: positive finish, valid field, current source.
- **K8** Numbers use `--bl-font-num` (mono, slashed zero). Prose uses the text font, also when the sentence holds a number ("Sode set 0", "All 1" in a chip label are prose). `--bl-font-mono` is for code, hex and addresses.
- **K9** Button roles: `bl-btn` default, `--outline` cancel, `--ghost` toolbar, `--icon` square, `--commit` applies unsaved edits, `--ok` positive finish, `--danger` irreversible only. One look per role across the app. A disabled button must stay readable and say why (GUIDE 2).
- **K10** Every row of actions sits in `bl-toolbar`, `bl-toolbar__group` or `bl-header__actions`, and wraps. No nowrap flex rows of actions. No icon button made narrower to fit.
- **K11** Controls keep their size across states (`bl-btn--async` on any button that loads).
- **K12** Tables use `bl-table` borders. No heavier outer frame than the kit gives.
- **K13** Banners use `bl-banner--*`, alerts `bl-alert--*` with the inner div, toasts `bl-toast--*`, connection `bl-conn`.
- **K14** Icons are the kit's Lucide sprite at the kit size. No hand-drawn paths, no mixed icon sizes in one row.
- **K15** Long labels truncate inside their container with the full text in a tip; status words never truncate.
- **K16** Density and scale from `prefs.js`; sizes in rem; no zoom.
- **K17** Empty panes use `bl-empty` and say why. First loads use `bl-loading`.
- **K18** Touch targets at least 24 by 24 px.

## Sode rules (AGENTS.md, docs/color-roles.md, docs/agents/web-layout.md)

- **S1** Colors have one job each (docs/color-roles.md). Red failure only, amber caution and every Take, green routed only, purple no data only, orange viewed/staged destination.
- **S2** Big always-visible scroll bars where a user must scroll (kit `bl-scroll--lg` or `web/bigscroll.js`); little only for small secondary lists. Phone keeps native bars.
- **S3** Tooltips: one mechanism and one look app-wide.
- **S4** UI words follow GLOSSARY.md and docs/ste.md. One word per meaning on every screen.

## Generic design rules (taste, but name them)

- **G1 Alignment.** Items in one row share a centre line; items in one column share a left edge; an icon and its label sit on one line (not stacked unless every sibling stacks).
- **G2 Spacing.** Gaps come from `--bl-space-*`, and siblings of one kind have one gap.
- **G3 One look per thing.** The same kind of element (chip, swatch, count, badge, header, section title, empty state) looks the same on every page.
- **G4 Purpose.** Every element tells the user something or lets them do something. Repeated labels, dead controls and decoration are findings.
- **G5 Clarity.** A user under pressure can tell what each control does and what state it shows, without a tooltip.
- **G6 Missing information.** A state, a reason (why disabled, why empty, why off) or a label the user needs is missing.
- **G7 Hierarchy.** One primary action per form or dialog; headings, labels and values have distinct, consistent weights.

## Finding format

One line each, as a Markdown table row:

| id | area | screenshot or file:line | rule | severity | what is wrong | likely cause |

Severity: `high` (wrong meaning, wrong color role, unreadable, misleading), `medium` (visible inconsistency), `low` (polish). "Likely cause" names the CSS rule, class or component when you can, so findings group by cause.
