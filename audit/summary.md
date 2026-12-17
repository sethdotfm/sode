# UI audit summary

Base `integration/overnight` 770374bd. Rules: audit/rubric.md (owner decisions O1 to O5). Raw findings:

| File | Source | Findings |
|---|---|---|
| visual-main.md | screenshots 100-149, 400-425 | 124 (14 high) |
| visual-settings.md | screenshots 200-299, 300-399, 900s | 176 (22 high) |
| visual-panels.md | screenshots 500-799 + old Grid refs | 71 (6 high) |
| visual-census.md | whole-app variants per kind | 44 |
| code-main.md | base/desktop/bar/mobile/lock/setup CSS + JS | 60 (CM-002, CM-003 are wrong: layout.js does set data-bl-layout) |
| code-settings.md | History, Settings, log, tie picker | 58 |
| code-panels.md | panels, editor, Grid | 33 |

About 560 rows with much overlap. They reduce to the causes below. Screenshots: audit/shots/ (263, index.md), rerun with `SODE_AUDIT_DIR=$PWD/audit/shots go test ./internal/app -run '^TestChromeAuditCapture' -timeout 30m`.

## What the sweeps agree on

The Sode CSS is mostly clean of raw values: `web/test/kitlook.test.mjs` fails non-layout declarations. The regression comes from (a) kit parts chosen per call site where Sode needed its own part (chip, swatch, dialog, table, page shell), (b) kit parts that do not fit Sode's states (`bl-xpt` on the Grid and on main-page route ends), and (c) the guard's ALLOW list, which lets about 200 visual declarations through (one regex covers 107 in panel CSS).

## Causes, largest first

1. **No Sode chip (O1).** 7 chip looks: kit pill, `bl-xpt` filled rectangle, small button, outlined pill, badge, grey pill, router pill. None has the O1 rim, radius or role bar. `sode__end--src/--dst` are in the markup with no CSS. Density 3 clips chip names to 3 letters. About 60 findings.
2. **No Sode level swatch (O2).** 8 looks: kit small buttons with a stripe (picks), flat non-square slots, bare digits, log cells, wizard preview, Grid deck picks, editor picks. Sized in 4 places with 4 values. Level 1 defaults to the routed green. Black numbers on dark fills (levels 7, 13, 14, 16) are unreadable in dark. About 35 findings.
3. **Color in the wrong job (O3, S1).** Identity fills on main-page route ends, Staged, History, Grid popup; slate fill on the chosen tie card; purple chosen card; green success banner; green "Open Sode" and Finish; accent on the current router pill and dialog frames; yellow for Protect and for a down router; uptime strips solid purple beside "99.4% up"; Buttons panel viewed destination reads red in light, staged source turns routed green, staged and routed look the same; amber commit on non-Take or disabled buttons; History "Failed" has no tone at all (`data-tone` unread). Root: each builder picks a tone; no kind-to-class table; ALLOW 11 regex. About 70 findings.
4. **Grid lost its field (O5).** `gridpanelnodes.js` builds `bl-btn bl-xpt` tiles: rounded, rimmed, shadowed, 23 columns instead of 26, staged bands chopped by gaps, solid role-fill names, no vertical SOURCES label. The new Grid keeps some wins (grey Take at rest, kit find/switch/banner). code-panels.md section 2 lists what to restore.
5. **No dialog frame.** `base.css:334-339` overrides `bl-modal--*` sizes, so 11 widths; 6 footer orders; accent ring on Share, Push, Templates; heights jump between tabs; main actions inside the body. About 25 findings.
6. **No page shell.** Header, wordmark, title, column width and heading styles differ per page; the Lock chip leaves the header when locked and on panel pages; the unknown-panel page has a broken header and no way back. About 15 findings.
7. **Settings has no single structure.** Preferences in 3 layouts, 4 sub-heading styles, help above/beside/below, band and section with the same name, counts left or right. About 20 findings.
8. **Tables.** 6 looks, 2 frames for one kit table (`bl-grid` frame in Protects and Tie lines: the heavy black border); History rows are flex rows with drifting columns, no heads and a scroll bar under every level strip; Tie lines head clipped to "FROM (DESTIN TO (SOURCE)". About 20 findings.
9. **Silent disabled, empty and waiting states.** No `bl-empty` anywhere; disabled buttons faint and with no reason; no PIN dots on the sign-in and lock pads; no data age on alerts and uptime during an outage; lost-link banner wire and node colors deleted (ece41e8a) so its states look the same; header status vanishes during Lost link. About 45 findings.
10. **Text with no room.** "Protected by another system (device 99)" badge squeezed into a circle and cut; Last chip covers the DESTINATION label; Undo cut off at Density 3; overlays with no rim cover fields (Settings search list, approval name list hides the PIN field); save bar covers fields. About 25 findings.
11. **Button roles per caller.** Main action amber, green or default by dialog; Remove ghost or default; icon buttons in 4 size/plate combinations; no `bl-btn--async` anywhere; 4 buttons swap labels while loading. About 20 findings.
12. **Scale.** No root font growth at 3840x2160 on any page; AGENTS.md describes code that is gone.
13. **Leftovers.** Three tooltip mechanisms (`data-sode-tip`, native `title`, no kit tip); no `bl-scroll` (Sode uses bigscroll.js); native number spinners and datetime inputs; a switch used as a check box; slashed zeros in prose although `--bl-font-num` is set to the sans font (cause not yet found); kit menu's current-item inset bar curves into "(" on rounded items (kit bug, KIT-FEEDBACK); dead and duplicate rules; 6 copies of the Grid deck column template.

## Questions only the owner can answer

1. Grid popup on the main page: O3 (no identity fills) or O5 (old Grid look)?
2. Level 1 default color: keep green (reads as routed) or move to a non-green palette color?
3. Staged destination color: amber (now) or orange `--bl-view` (color-roles.md, old Grid)?
4. Take success banner: green (color-roles.md allows) or neutral (strict O3)?
5. Scroll bars: kit `bl-scroll--lg` (O4) or Sode's bigscroll.js (AGENTS.md big-bar rule)?
6. "Style only": may the fix add text that shows existing state (disabled reasons, empty-state words, PIN dots, data age), or is that out of scope? Take staying enabled on a protected destination is behavior and stays out.
7. 4K growth: restore 150% at 3840x2160, or drop it and fix AGENTS.md?
8. O1 details: white fill on every chip; role bar on every route-end chip; same look for a pressable chip (button) and a display chip?
9. Numbers: kit default mono digits, or Sode's sans digits?

## Not covered

Setup wait page, multi-destination chips, router hold menu, kiosk/Public/Both panels and keyed links, native fire mode, Broken presets banner, editor art tool and icon library, most tooltips. Some dark twins were not opened by every reviewer (census covered a spread). Duplicate shots: 330=334, 412=410, 504=506, 510=512, 802=800 (phone Source step never captured).
