# Ledger

| # | stream | status | branch | notes |
|---|---|---|---|---|
| #933 | 1 foundation | merged | integration/belay-foundation | brief body; merged 87a9e57 (ff); reviewer checks ADR vs #932 |
| #934 | 1 foundation | merged | integration/belay-foundation | brief body; merged 36f400c + fix 11a88cb (ff, 17 browser checks fixed); TipsOverModalEdge, LogUptimeStrip wait for #935; sode-server-nas approved by owner 2026-12-16; base.css control-h tokens cancel Density (#936/#937); --bl-commit vs --bl-commit-fill (#937); review: scoped .bl-chip__remove and .bl-btn sizing rules in Sode CSS |
| #935 | 1 foundation | merged | integration/belay-foundation | brief body; merged 2367d0a (ff); CI on 11a88cb only failed the two #935 checks; seam-5 test skips panel files until #938; screenshots not done |
| #936 | 2 prefs-roles | merged | integration/belay-prefs-roles | brief body; merged 13eef59 (ff); device.js hook holdTheme/themeHeld for panelrun.js (stream 3); GridPanelScale/Look/Scroll red on stream 2 until stream 3 merges; kitprefs.test.mjs exempts panelrun.js until it uses the hook |
| #937 | 2 prefs-roles | merged | integration/belay-prefs-roles | brief body; merged 8097ef7 (ff); shared CSS/JS panel pages load: base.css .sode__frame, .sode-alert--routed, slide handle; bar.css .sode__conn-open; banner.js, connview.js, routerlinkrules.js barMark, lock.css; panel files still use header--error and --bl-status-ok (stream 3 or phase 2); GridPanelLiveUpdate red on stream 2 base too |
| brand | 2 prefs-roles | merged | integration/belay-prefs-roles | owner 2026-12-16 in chat: "Drop branding colors from Sode", then "drop brandText too. Embrace Dark Cockpit and BL fully". Remove the whole Branding topic: `brandBorder` (page border, accent from it, tinted icon) and `brandText` (logo text, page title, manifest name become plain Sode), the Settings topic and wizard fields, GLOSSARY rows. Accent is the kit default. List both removals in persisted-names.md; old config.yaml with the keys must still load. After #937; panel page file bits in phase 2. Merged dc770af (ff). At phase 2 merge: delete empty web/brand.js and its import in panelpage.js:3, on('brand') at panelpage.js:29, comments panelsbar.js:154, paneleditor.html:31 |
| #938 | 3 panels | merged | integration/belay-panels | brief body; merged 9a669a8 (ff); speed 2500x750 unchanged (page 45ms, stage 31ms, take 141ms); at phase 2 merge: drop panelrun.js holdTheme fallback and kitprefs.test.mjs exemption, colorroles.test.mjs conflict keep both, brand reads in panelpage.js (brand.js, on('brand')) and panelsbar.js:154, panels-design.md still says Grid root 90% |
| #932 | - | deferred | | parent tracker for this run, no code of its own |
| #890 | - | deferred | | done last night in #929 and #931, waiting for the owner's merge |
| #893 | - | deferred | | done last night in #929 and #931, waiting for the owner's merge |
| #898 | - | deferred | | done last night in #929 and #931, waiting for the owner's merge |
| #895 | - | deferred | | done last night in #928 and #931, waiting for the owner's merge |
| #896 | - | deferred | | done last night in #928 and #931, waiting for the owner's merge |
| #897 | - | deferred | | done last night in #928 and #931, waiting for the owner's merge |
| #899 | - | deferred | | done last night in #930 and #931, waiting for the owner's merge |
| #900 | - | deferred | | done last night in #930 and #931, waiting for the owner's merge |
| #901 | - | deferred | | done last night in #930 and #931, waiting for the owner's merge |
| #902 | - | deferred | | done last night in #930 and #931, waiting for the owner's merge |
| #903 | - | deferred | | done last night in #930 and #931, waiting for the owner's merge |
| #904 | - | deferred | | done last night in #930 and #931, waiting for the owner's merge |
| #905 | - | deferred | | done last night in #930 and #931, waiting for the owner's merge |
| #922 | - | deferred | | done last night in #926 and #931, waiting for the owner's merge |
| #846 | - | deferred | | done last night in #927 and #931, waiting for the owner's merge |
| #915 | - | deferred | | done last night in #927 and #931, waiting for the owner's merge |
| #921 | - | deferred | | done last night in #931, waiting for the owner's merge |
| #923 | - | deferred | | done last night in #931, waiting for the owner's merge |
| #824 | - | deferred | | parent tracker; its only open work was #846 (owner, 2026-12-14) |
| #606 | - | deferred | | owner holds rc.1 for critical bugs and the v2 gates (2026-12-14) |

## Stream 1 review findings to fix (after #935, one fix round)

- #933 review: color-roles.md:61 says no Sode state uses `override`; brief item 2 asks to name one (blue). AGENTS.md:46 widens Density 3 beyond #932 (kit: touch panel). web-layout.md:50 and color-roles.md:63 describe base.css overriding kit `bl-` rules with no KIT-FEEDBACK entry. Compact text in web-layout.md goes with #936.
- Owner question from #933 (Branding colors vs kit state hues): answered 2026-12-16, drop branding colors (row `brand`).
- Owner 2026-12-16 in chat: "Embrace Dark Cockpit and BL fully". Applies to #936, #937, #938 and `brand`: where the kit has a class, token or pattern for a job, use it and delete the Sode one; no Sode color that the kit or ADR 0013 does not give a job.
- Owner 2026-12-16 in chat: `sode-server-nas` approved (option 1, keep Lucide server-nas in web/sodeicons.svg). Stream 1 fix round: AGENTS.md's Sode-owned icons line names it with `sode-grid`.
- Stream 1 fix round merged 52f0c85 (review items A1-6, B7-11 done; CI 2367d0a failures fixed). Streams 2 and 3 branched from 52f0c85.
- Stream 1 draft PR: https://github.com/sethdotfm/sode/pull/939 (into main, "Merge after #931").
- Stream 3 review (9a669a8): Grid 11% larger at scale 100 after the 90% root went (owner question); fit check sets inline root font-size (fix in phase 2 seam probe 3); tip-area check, Select All tip, share tip: fixing on work/938-fix.
- Owner 2026-12-16 in chat: "keep the larger grid size" (72 px crosspoints at scale 100 after the 90% root went). Fix the gridpanel.css comment that calls 72 px "the prototype's" to say this in phase 2.
- Stream 3 fix round merged acdc090. Stream 3 draft PR: https://github.com/sethdotfm/sode/pull/941.
- Stream 2 fix round merged 2709f86. Stream 2 draft PR: https://github.com/sethdotfm/sode/pull/942.
- Phase 2 started: integration/belay-ui off integration/overnight; merges foundation, prefs-roles, panels.
- Phase 2 merge: foundation and prefs-roles merged clean; panels conflicted in changelog.d/belay-lab-ui.md (kept both) and web/test/colorroles.test.mjs (kept both: no --bl-status-ok anywhere, panels.css and tiepicker.css read --bl-confirm). Pushed integration/belay-ui.
- Phase 2 seams merged 1ea4367: part A merge items done; probes 1-5 pass (3 and 4 failed first, fixed: Grid controls row container queries at scale 150; Buttons panel Take `data-guard` renamed `data-sode-guard`); probe 6 screenshots at screens/belay-ui/merged; CI e5341bb failures (TestSTE, GridPanelLook/Find/LiveUpdate/Design) fixed.
- Owner 2026-12-16 in chat: "run a couple review with Fable focusing on UX and UI" on integration/belay-ui (1ea4367). Two read-only reviews running; findings get one fix round on the merged branch.
- Phase 2 code review (1ea4367), for the fix round with the UX/UI findings: (1) palette.js:480-483 Theme row ignores themeHeld() on panel pages; (2) panels.css:354-357 `animation-name: none` on .bl-state-offline overrides the kit pulse, lock.css:61 and users-locks.md:81 disagree; (3) no offline window state on /panels, /panels/editor, /log (panelsbar.js paintDown; add .sode__frame + setWindowState); (4) gridpanel.css:1541-1545 sets line-height on .bl-alert__title (bl- override, no KIT-FEEDBACK).
