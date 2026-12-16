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
- Thermo-nuclear review (owner asked, Fable, 1ea4367): do not approve. (1) tip wrapper costs ~60 `.sode-tip:has(> X)` selectors, hostOf in 5 modules, a document-wide MutationObserver, a second tipArea mechanism, while Sode draws tips itself (owner question: drop wrapper for a Sode attribute, or display: contents); (2) hostOf guesses by structure, panelshare breaks it; (3) kitSet duplicated in prepaint.js/device.js, patches startViewTransition, prepaint sets data-theme against AGENTS.md; (4) Settings save state derived three times, frame written from two modules; (5) gridpanelnodes expandos, icon.go iconAccent copy of --bl-accent untested.
- UI review (owner asked, Fable, 1ea4367; shots in scratchpad ui-review/shots): (1) History chips cut "1…" (tip wrapper and button both max-width 45%, history.css:211-214); (2) phone header overlap (mobile.css:18-37); (3) phone History stray accent bar (.sode-m__redo, mobile.css:226-249); (4) /log pressed chips accent (kit bl-chip[aria-pressed]; KIT-FEEDBACK, use latched bl-btn); (5) density 3 at 1920 cuts Levels placeholder, Select None wraps, "by A", Communication Log clipped (base.css:2068); (6) --bl-view-idle reads red-brown/pink on Buttons panel and editor (KIT-FEEDBACK); (7) lock screen accent frame has no role (lock.css:20,47); (8) Grid light: unselected level picks outlines invisible; (9) phone panel pages titles cut, DESTINATIONS clipped, 8-col captions 4 px; (10) Buttons panel header icons past grid edge (panels.css); (11) minor: editor sidebar 30/36 px mix, /panels empty state not bl-empty, wizard Done address mono, Unsaved frame light weak (kit).
- Owner 2026-12-16 in chat: "Fix it all, use your recs. Advise with Fable when needed. Run a second full testing batch after these fixes to prove success and find more issues." Recs taken: drop the tip wrapper (option 1: `data-sode-tip` read by tooltip.js; no data-bl-tip anywhere; ADR 0014/AGENTS.md/tests change). Fix round on integration/belay-ui: A wrapper removal; B1 kit bridge + save state + review logic items; B2 visual items + UX findings after A. Then a second review batch (code, UI, UX).
- CI on integration/belay-ui 1ea4367 (run 49770220810): all jobs green (lint, go, leak, browser 0-2, ci-ok).
- UX review (owner asked, Fable, 1ea4367; shots in scratchpad ux-review/shots): (1) History names cut (wrapper, fix A); (2) phone swipe Undo/Redo gone (wrapper, fix A); (3) Grid Take clipped at 1024 s100, 1280 s130, 1440 s150 (gridpanel.css:1505 message column; B2); (4) Compact had hide-History + centred boxes, Density 1 only shrinks: rec = correct changelog and search words, owner question in REPORT; (5) density sizes: d3 level buttons 26 px, Undo/Redo 36; d1 Undo/Redo 24; d2 30 (B2); (6) offline pulse main vs panels: rec = kit pulse everywhere, drop override, docs agree (B2). Not regressions: no Settings Save key, wizard Access step focus to body, pointer on Panels after Settings.
- Fix B1 merged f1c4f42 (ff): one kit bridge in prepaint.js, saveState table + frameSaveState, Palette Theme refuses when held, offline frame on /panels, editor, /log, TestIconAccentIsTheKitAccent.
- Fix A merged a1b391e (ff): tip wrapper removed (data-sode-tip on the control; tiphost.js deleted; -486/+291 lines); History names whole, phone swipe Undo back, phone Grid Clear back. TestChromeGridPanelCursor PageDown fails locally (also on f1c4f42): B2.
- Fix B2 merged 813f924 (ff): all 14 visual/UX items; TestChromeGridPanelCursor fixed (PageDown counts rows not under the big scroll bar); MainBoxesLayout relaxed (Levels group may be wider). Orchestrator 26340b0: last Compact sentences out of users-locks.md and web-layout.md. CI running on 26340b0. Second review batch next.
- Final draft PR: https://github.com/sethdotfm/sode/pull/943 (integration/belay-ui into main, "Merge after #931"). Second review batch (UI, UX, thermo-nuclear) running on 26340b0.
