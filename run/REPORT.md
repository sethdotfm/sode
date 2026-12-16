# Overnight run 2026-12-15: Belay Lab UI, report

DISCLOSURE: This was written by an LLM.

Parent #932. Base `integration/overnight` (#931). Simulator only; no push to `main` or `integration/overnight`; no tags; issues left open; auto-merge off. All PRs are drafts into `main` with "Merge after #931" at the top.

## Streams

| Stream | Branch | Draft PR | Merged | Skipped |
|---|---|---|---|---|
| 1 foundation | `integration/belay-foundation` | https://github.com/sethdotfm/sode/pull/939 | #933, #934, #935, review fix round | none |
| 2 prefs-roles | `integration/belay-prefs-roles` | https://github.com/sethdotfm/sode/pull/942 | #936, #937, Branding removal (owner request in chat), review fix round | none |
| 3 panels | `integration/belay-panels` | https://github.com/sethdotfm/sode/pull/941 | #938, review fix round | none |
| merged | `integration/belay-ui` | https://github.com/sethdotfm/sode/pull/943 | the three streams, seam work, two review batches and four fix rounds | none |

## CI state of each PR (at the time of writing)

- #939 (`integration/belay-foundation` 52f0c85): green (push run 49751769696, PR run 49751820701).
- #942 (`integration/belay-prefs-roles` 2709f86): red, expected. PR run 49763706315 failed only Grid panel checks that still expect the old 90% root size; the panel stream updates them and the merged branch carries both:
  `--- FAIL: TestChromeGridPanelLook`, `--- FAIL: TestChromeGridPanelLiveUpdate`, `--- FAIL: TestChromeGridPanelScrollBars`, `--- FAIL: TestChromeGridPanelDesign`, `--- FAIL: TestChromeGridPanelFind`, `--- FAIL: TestChromeGridPanelScale`.
- #941 (`integration/belay-panels` acdc090): red, expected. PR run 49762725530: `--- FAIL: TestChromeGridPanelLook (16.84s)`; fixed on the merged branch by the seam work.
- #943 (`integration/belay-ui`): 9ecc01c: green. Push run 49824172035 and PR run 49824188464 pass every job (lint, go, leak, browser shards 0 to 2, ci-ok); no flaky reruns. Earlier runs on this branch: 1ea4367 green (run 49770220810); 26340b0 red on two checks (fixed, below); 0cb2032 red on one check, `settingsprotectslayout_browser_test.go:74: the link is "bl-btn bl-btn--outline sode-btn--fill", want a normal outline button` / `--- FAIL: TestChromeSettingsProtectsLayout (4.03s)`, fixed in 9ecc01c (the check expected the old class list).

## Seams (phase 2)

1. No `pb-` name or `vendor/patchbay` path (`TestNoOldKitNames`, `web/test/kitseams.test.mjs`): pass.
2. Every page loads with no failed request, font `AH…`, no console error, dark and light (`TestChromeSeamPagesLoadClean`): pass.
3. Scale 150 and Density 3 on main and Grid panel; Grid fits 2500x750 at scale 100 density 2; a panel's stored theme holds (`TestChromeSeamScaleDensityAndHeldTheme`): failed first, fixed (the Grid controls row used rem media queries that ignore Scale; now container queries).
4. Take amber with the churning-letter confirm on main and Grid panel; no `guard.js` (`TestChromeSeamTakesAmberWithConfirm`): failed first, fixed (`data-guard` on the Buttons panel Take renamed `data-sode-guard`).
5. Tooltips: owner then dropped the wrapper; the tips test fails on any `data-bl-tip`, `bl-tip-host`, `bl-tip--` or `.sode-tip` in web/: pass.
6. Screenshots, dark and light: https://github.com/sethdotfm/sode/tree/screens/belay-ui/merged (per issue: `934/`, `936/`, `937/`, `938/`).

## Reviews after the merge (owner asked) and fixes

- Round 1 (Fable): code review, UI review, UX review, thermo-nuclear code quality review ("do not approve").
- Fix A: tooltip wrapper removed (owner decision), `data-sode-tip` on the control; History names whole; phone swipe Undo back.
- Fix B1: one kit-prefs bridge in `prepaint.js`; one Settings save-state table; Palette Theme refuses on a panel with its own theme; offline frame on /panels, editor, /log; icon accent tied to the kit by a test.
- Fix B2: 14 visual and UX items (Grid Take in narrow windows, phone header, /log chips latched grey, control sizes follow Density, idle destinations no color, lock frame neutral, Grid light outlines, phone panel text, offline pulse from the kit everywhere, Compact wording).
- Round 2 (Fable): UI 9 of 11 first-round findings fixed, 2 partly; UX all fixed or changed as decided; thermo-nuclear "do not approve, narrowly" (round-one structure fixed; three small blockers).
- Fix C (after round 2): kit class and token overrides moved to `sode-` classes, with scan tests in `web/test/kitseams.test.mjs` (three app-set tokens allowlisted: `--bl-font-num`, `--bl-border-w`, `--bl-accent-bar-w`; 146 rules that style a kit part inside a Sode container are counted per file and may only go down); Settings "saving" kept in one place; wrapper residue removed; one `setOffline` in `windowstate.js`; `data-fill` in place of expandos.
- CI fix: Free button width; `TestChromePanelsTopBar` now expects the two-row phone bar that fix B2 made on purpose (title on its own row so it is not cut); the Levels group narrows to 4 columns in narrow windows (partial fix for Source and Destination collapsing at Density 3 or Scale 130/150).

## Red or flaky checks

- CI on `integration/belay-ui` 26340b0 (push run 49788575519, PR run 49788700172):
  `protectlayout_browser_test.go:59: Free: button.bl-btn.bl-btn--ghost "Free": content 70x36 in 64x36; cut with an ellipsis` / `--- FAIL: TestChromeProtectUnderDestination (4.12s)`;
  `panelsbar_browser_test.go:109: timed out waiting for the phone bar is one row: the title, the icons and the status dots, with no words and no side scroll` / `--- FAIL: TestChromePanelsTopBar (21.64s)`. Both fixed in 0a38344 (see above); the merged tip's CI is in the #943 line.
- No check was reported as flaky by CI's rerun step tonight.
- Interruption: the org's usage limit stopped every agent from 11:50 to 14:20 UTC.

## Open follow-ups (not fixed before the deadline)

From round 2 reviews (all Sode's, none the kit's):
- Thermo-nuclear round 2, not done by fix C: the kit-prefs bridge still rewrites the kit's stored `belay-ui-prefs` (check whether it can go); three tip setters and two tip placers (`core.js`, `gridpanelnodes.js:43`, `tooltip.js:148-159`); formula copies in `panels.css`; size-class plumbing in `widgets.js`; `lock.css` copies the kit's offline keyframes; the 146 kit-part-in-container rules still need `sode-` classes.
- Main page after a Take at Density 3 or Scale 130/150 (and 1024x768): Source and Destination boxes collapse and the Last chips overlap their labels (`web/desktop.css:65-69`); only partly fixed.
- 1024x768: Settings tab strip overflows with no bar; /log title and BYTES column cut; Grid Find/Filter loses labels.
- Phone at Scale 150: header runs off screen (Settings unreachable), panel pages cut.
- Phone Buttons panel, 8 columns: names break inside words.
- Density 3 with two routers: "Router B" label over "Show all destinations".
- Wizard Router step level picks 24 px at density 2; Palette search "touch" does not find Density.
- Grid at 2500x750 scale 150 density 3 shows about 2.5 destination rows (owner kept the larger Grid).

## Decisions for the owner

- #932, #890, #893, #895, #896, #897, #898, #899, #900, #901, #902, #903, #904, #905, #915, #921, #922, #923, #846, #824, #606: deferred as planned (#932 is tonight's parent tracker; the others are done in #926 to #931 and wait for your merge, or are on hold by your word). No question beyond merging #931.
- Phone and Scale: AGENTS.md says the phone stays at 100%, but the Scale pref now applies on the phone too, and at 150 the phone header runs off screen. Should the phone ignore Scale?
- Compact view: it hid History and centred the boxes; Density 1 only makes controls smaller. Do you want a separate "hide History" pref back?
- Kit feedback: KIT-FEEDBACK.md lists every gap found tonight (no issues were opened on belaylab/ui).

Owner decisions taken in chat on 2026-12-16 (in the ledger): Branding removed entirely; "Embrace Dark Cockpit and BL fully"; `sode-server-nas` kept; larger Grid kept; tooltip wrapper dropped; fix all review findings with the orchestrator's recommendations.

## Merge order

1. #931 (`integration/overnight`, last night).
2. Then either #943 alone (all of tonight, recommended), or #939, then #942, then #941 (each red only where the next fixes it; #943 holds the seam and review fixes the stream PRs lack).

## Final CI

`integration/belay-ui` 9ecc01c, the head of #943: CI green on push (run 49824172035) and on the PR (run 49824188464); vuln and Claude Code Review green.
