# Spec: style repair after the kit move

Status: draft for owner approval, 2026-12-17. Base `integration/overnight` 770374bd.
Inputs: audit/rubric.md, audit/summary.md, audit/consult.md, the seven finding files, audit/shots/.

Scope: style only. Markup classes, CSS, layout and words that show state the page already has. No change to what a press does, what is sent or stored, keys, Enter targets, timing or element types (a span stays a span, a button stays a button).

## 1. Decisions

Owner decisions (O1 to O5 in audit/rubric.md, plus the grilling on 2026-12-17):

| # | Decision |
|---|---|
| O1 | One chip look everywhere: 8px corners (`--bl-radius-control`), 1px dark rim, base fill, role bar on the left for route ends (source sage, destination khaki, tie line slate). |
| O2 | One level swatch everywhere: flat fill, no rim, no corners, square, more room round the number; the tall all-levels cell stays. |
| O3 | Strict dark cockpit outside panel pages. Identity shows as a role bar only. Panel pages keep their color. |
| O4 | Kit parts everywhere, unchanged. Sode CSS is layout, plus the Sode-owned parts named in this spec. |
| O5 | Grid panel: the old Grid field look (origin/main), with kit buttons and inputs. |
| G1 | Grid popup on the main page follows O3: the old field shape, names with role bars, no fills. |
| G2 | Scroll bars: build the big scroll bar into Belay Lab upstream; Sode moves to it when the kit ships it. Until then bigscroll.js stays as it is. |
| G3 | 4K: fix upstream (large-screen scale in the kit's prefs.js). Sode adds no own root-size rule. AGENTS.md is corrected to say so. |
| G4 | Level 1 stays green by default. Level colors are identity and are the stated exception to "green is routed only". |
| G5 | Numbers use the kit's mono digits (`--bl-font-num` default). Remove Sode's sans override. A number inside a sentence or a chip label is prose and uses the text font. Note: the kit text font (Atkinson Hyperlegible Next) draws a slashed zero by design, so prose zeros stay slashed; that goes to upstream (section 2), not this run. |
| G6 | A pressable chip looks the same as a display chip at rest; the kit hover and focus show that it can be pressed. |
| G7 | A Take that succeeded shows a neutral banner (kind `done`), not green. |
| G8 | A staged destination is orange (`--bl-view`, `--bl-view-idle`). Amber is Take only. |
| G9 | Chip and level swatch are Sode-owned parts now (`sode-chip`, `sode-level`), logged as kit candidates and moved upstream later. |
| G10 | History "Failed" shows as red error-tone text (no square). Other History statuses stay plain words. |

My calls under "use your discretion" (owner may veto):

- Allowed: words for state the page already knows (why disabled, why empty, which router is lost).
- Deferred: dialog footer reorder to the kit order (it changes tab order). Footers keep their order in this run.
- Deferred (needs new JS state): PIN dots, data age on alerts and uptime.
- Out: native number and datetime inputs, the switch used as a check box, Take on a protected destination, element-type swaps, dead-rule cleanup (separate change with no visual effect).
- Phone layout is in scope with the same rules. Density 3 on the desktop main page is supported (prefs.js offers it).
- Lost-link banner: use kit banner tones; do not restore the deleted wire colors (removed on purpose in ece41e8a).

## 2. Upstream work (belaylab/ui, owner is admin; local copy ~/Desktop/belaylab-ui)

Separate tasks in the kit repo, then a vendor bump in Sode:

1. Big scroll bar component (from web/bigscroll.js: always shown, sized in rem, works in Firefox and on macOS).
2. Large-screen scale in prefs.js (the old rule: root grows to 150% at 3840x2160 above 2400 px wide, limited by window height).
3. KIT-FEEDBACK entries: the menu current-item inset bar curves into "(" on rounded items; the text font (Atkinson Hyperlegible Next) draws a slashed zero in prose; chip with a role bar (O1) and a flat level swatch (O2) as kit candidates.

Sode work does not wait for these.

## 3. Phases

Each phase is one PR into `integration/style-repair` (off integration/overnight). Every PR: before and after screenshots from TestChromeAuditCapture, the a11y and tab-order check (section 4), a `changelog.d/` fragment.

### Phase 0: rules and baselines (one PR, first)

- AGENTS.md on integration/overnight already names Belay Lab and `bl-`; it only gains the ADR 0015 exception and G3.
- ADR: chip and level swatch are Sode-owned parts (`sode-chip`, `sode-level`), reading `--bl-*` tokens only. The kitlook guard allows exactly their rules.
- docs/color-roles.md: G4, G7, G8, O3 wording (identity is a role bar outside panel pages), the button role table (see phase 1.5).
- Make TestChromeAuditCapture repeatable: fixed clock, fixed port names in shown text, churning letter seeded. Write the accessibility tree and tab order per state into `.audit-NNN.json`.
- Baselines for this run are the a11y and tab-order files (text, the same on every machine). Pixel baselines (about 20, made in CI) come with the phase 3 guards.

### Phase 1: shared parts (parallel after phase 0; one agent owns base.css and index.html)

1. **Chip.** `endShow` and `endButton` in web/routes.js build every route end. Both get `sode-chip sode-chip--src|dst|tie` (O1, G6). Move every other chip builder to it: Staged, History, Confirm, Bookmarks, Last/Next, /log filters, router pill, the badges used as chips on panel pages ("2 staged", "Staged", Live). Identity fills leave the main page here (`bl-xpt--source|dest` off non-panel chips). Chip labels use the text font (G5).
2. **Level swatch.** One builder (web/levelbox.js) and one size variable. Square, flat, no rim, number with room (O2). Ink chosen by contrast with the fill, so levels 7, 13, 14 and 16 read in dark. Used by level picks, slots, History, /log, wizard preview, Grid deck, editor picks, Settings > Level colors.
3. **Dialog.** Delete the `.sode__scrim > .bl-modal` width rules (base.css:334-339) and give each modal a kit size class in the same change. Footer order unchanged (deferred). No accent ring round a dialog (the ring is focus on the dialog box; move focus to the first control as the kit does, without changing which control gets Enter).
4. **Status tone table.** One module maps each status kind to a kit class (`bl-badge--*`, `bl-alert--*`, `bl-note--*`, toast). Every builder reads it. Fixes: approval wait not red, refused save one tone in bar and field, external Protect not amber, down router red, purple only for no data, uptime strips grey when up.
5. **Button role table.** In color-roles.md and enforced by test: main action of a form or dialog `bl-btn` default plate; commit only for Take and Save of unsaved edits, and not on a disabled button; ok (green) only for a positive finish; danger only for irreversible; ghost icon buttons one size.

### Phase 2: screens (after their parts)

- **Grid field (O5, can start at once).** gridpanelnodes.js and gridpanel.css: restore the patch field, crosshairs, names with role bars and the kit control radius (owner, 2026-12-20), vertical SOURCES label, 26 columns at 1920, unbroken staged bands, amber "Staged" word as orange per G8. Keep the kit Take, find inputs, switch and result banner. Grid popup per G1.
- **Buttons panel colors.** Viewed destination not red in light; staged source not green; staged and routed distinct by more than the check mark. Split ALLOW entry 11.
- **Tables.** One kit table look; no `bl-grid` frame round a `bl-table`. History rows on a column grid with heads; no scroll bar under each level strip. Tie lines head not clipped.
- **Page shell.** One header for main, Settings, /log, /panels, editor and panel pages: same wordmark, title, width, Lock chip position (stays in the header when locked). Unknown-panel page gets the shell and a way back. Goes alone (six HTML files).
- **Settings structure.** One section pattern: heading style, help text position, rows, counts, tables, buttons. Preferences in one layout. Last, or a follow-up if large.
- **Words for state.** Disabled reasons as `bl-hint`; empty states as `bl-empty` with why; Lost link names each lost router; header status stays during Lost link.
- **Owner's own screenshots (recall check).** Lost-link banner: every column has its icon inline with its label (the Sode server column stacks today). Settings search: the dropdown matches the input's radius and rim, and the focus ring is the kit's. Disabled buttons (for example Free Sode's Protects…) stay readable (kit disabled look, no extra fade) and show their reason. Protects: the "Protect is off" line sits above the table, not in a table row.
- **Text room (last).** Protected badge not a circle; Last chip not over its label; History at Density 3; overlays get the kit rim and do not cover fields; save bar does not cover fields.

### Phase 3: guards (with or right after the parts they guard)

- kitlook.test.mjs: each ALLOW entry names file, properties and a maximum count; entry 11 split; no entry without a property list.
- Markup census test: where `bl-chip`, `bl-xpt`, `bl-level`, `bl-btn--commit`, `bl-btn--ok`, native `title=` may appear; one kit size class per `bl-modal`; no `bl-grid` round a `bl-table`; route ends only through `sode-chip`, levels only through `sode-level`.
- Computed-style census on a fixture page: one chip radius, rim and height; one swatch size.
- CI: Density 3 and 3840x2160 as overflow assertions (noClip), not pixel diffs.

## 4. Keeping it style only

- Tests select by class (about 2260 selectors; `.bl-btn` 71, `.bl-modal__footer` 35, `.bl-badge` 19) and JS selects `.bl-menu__item`, `.bl-check`, `bl-selected`, `.bl-modal-backdrop`. Keep every class a test or module selects, or change the selector in the same PR. Test diffs may change selector strings only.
- The a11y tree and tab order from the capture must match the baseline except for added words.
- Dialog footers keep their order (tab order and Enter target unchanged).
- Never swap `disabled` for `aria-disabled`. Never add `data-guard` (kit guard.js is not loaded; Sode has its own Confirm).
- Run before each push: `go test -short ./...`, `node --test 'web/test/*.test.mjs'`, the browser checks for the area by name; CI runs the rest.

## 5. Open items


- Settings structure size: estimate after phase 1; split into its own spec if over one PR.
- Capture gaps to fill in phase 0: setup wait page, multi-destination chips, router hold menu, kiosk/Public/Both panels and keyed links, native fire mode, Broken presets banner, editor art tool and icon library, tooltips, phone Source step (802 = 800).
