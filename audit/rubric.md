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

## Run 2 additions (frozen 2026-12-31, before the first review)

A rule marked **must** makes a finding a must. A later round cannot add or soften a rule.

### Owner decisions since 2026-12-19

- **O10 Staged.** "Staged" is the one word for a route that waits for Take, on each page and on each button (owner, 2026-12-31). "Next" stays only as the name of the chip that steps a box and in "Next Page". **must**
- **O11 Public.** A new panel is Public by default, with no question (owner, 2026-12-31). It is not a finding. A place that hides which panels are Public is one.
- **O12 Groups.** Each screen is judged for its group: Producer, Operator, Builder or Engineer (`.overnight/AUDIENCE.md`). A producer screen with engineer detail on its first view is a **must**. An engineer screen that hides an exact value is a **must**.

### Hard rules (AGENTS.md). Each is a **must**

- **H1** A press changes only what the screen names.
- **H2** Take says how many routes it sends when it sends more than one, or one that this page does not name.
- **H3** A failure stays until a person acts on it, and nothing covers it.
- **H4** A guard always says its next step.
- **H5** Finished looks finished. A state that is not a failure has no color that reads as failure.
- **H6** No bare color on a button or a tile looks like a status.
- **H7** One state has one word, one icon and one color on each page. One word, icon or color has one meaning.
- **H8** Sode shows what it already knows.
- **H9** A control that is off says why, in words.
- **H10** A panel that sends on one press says so in words.

### Place and size

- **P1** A press never moves or resizes a button or a field (AGENTS.md, Buttons stay in place, with its exceptions). **must**
- **P2** Nothing is cut off, covered or under something else at the sizes of the pictures. An action that cannot be reached is a **must**.
- **P3** Text does not run into other text or out of its box. A name that is cut short shows the full name in a tip, and the cut keeps the part that tells two names apart.
- **P4** Two pages that do the same job put the same parts in the same places (header, back, save, search, empty state).

### Words

- **W1** One word for one thing over all pages, as GLOSSARY.md has it. Two words for one thing is a finding on each page after the first.
- **W2** A label says what the control does or what the value is, with no tip needed. A button starts with a verb, except Take, Undo and names of places.
- **W3** An error says what happened, what did not happen, and what to do next. An error that leaves in doubt if a route was sent is a **must**.
- **W4** Sentence case. No ending period on a label or a button. A full sentence has one.
- **W5** The same action has the same word on its button, in its Confirm and in its result.

### Flow

- **F1** The next step is in sight when a job starts and after each press.
- **F2** A job takes at most its planned steps plus one (JOBS.md). More is a finding, and a job that cannot be done is a **must**.
- **F3** A press with a result that cannot be undone asks first, or can be undone from the place where it was done. **must**
- **F4** Work that is typed or staged is not lost without a warning. **must**
- **F5** After a press the page shows that something happened within one second.

### States

- **E1** Each list, picker and pane has an empty state that says why it is empty and what to do.
- **E2** Loading, offline, no router and no Rights each have a state of their own, and none of them looks like an empty list. **must** when a person can take the state for a good one.

### Access

- **A1** Each control works with the keyboard, and the focus is always in sight. The focus goes to a dialog when it opens and back to its control when it closes. **must**
- **A2** Each control and each image that says something has a name. The name holds the words on the control.
- **A3** Text has a contrast of 4.5:1 (3:1 for large text), and the edge or the mark of a control 3:1.
- **A4** A change that a person must know is said by a live region, one time.
- **A5** At Scale 150 on 320 px a row wraps and hides no action.

### Severity in run 2

**must**: breaks a rule marked must, or fails a job. **should**: a professional would not ship it. **nit**: small, and still fixed when the area is open. The words `high`, `medium` and `low` below are from the first audit.

A finding in run 2 has: a picture name and a box (or a page and the steps), one sentence that says what is wrong, the group that it hurts, a rule id or a job, a measured value where there is one, a severity and a fix.

## Finding format

One line each, as a Markdown table row:

| id | area | screenshot or file:line | rule | severity | what is wrong | likely cause |

Severity: `high` (wrong meaning, wrong color role, unreadable, misleading), `medium` (visible inconsistency), `low` (polish). "Likely cause" names the CSS rule, class or component when you can, so findings group by cause.
