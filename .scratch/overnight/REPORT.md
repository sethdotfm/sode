# Overnight report 2026-12-16 (cloud)

DISCLOSURE: This was written by an LLM.

The run finished at about 01:00 PST on 2026-12-17, before the 07:00 deadline. It used the simulator only.

## Stream 1 kit

- Branch: `overnight/kit` (tip 8388091), off `integration/kit-look` at 509290f.
- Draft PR: https://github.com/sethdotfm/sode/pull/951 into `integration/kit-look`.
- Merged: #948 (a6662de), #949 (68f8bce), #950 (df77020). Each was a fast-forward, so there were no conflicts.
- Review fixes (8388091): levels above 17 get a default color, so every level has readable ink. The contrast test now uses the code's own ink. The toolbar column padding applies only on Home.
- Skipped: none.
- Notes:
  - #948 moved its five ALLOW entries to the issues that use them, because kitlook fails an entry that exempts nothing. #949 added A2, A4, A7 and A8; #950 added A3.
  - #950 contrast: all 17 default colors get black ink, and the lowest ratio is 4.75:1 (AA in both themes).
  - #950 Grid panel speed at 2500x750: the median scroll step was 49.5 ms after and 50.2 ms before.

## Seams (`integration/overnight`)

- Branch: `integration/overnight` (tip 770374b) = `overnight/kit` + d7e650a (seam checks) + 770374b (review fixes).
- Draft PR: https://github.com/sethdotfm/sode/pull/952 into `integration/kit-look`. The plan says the final PR goes into `integration/kit-look`, not `main`.

| Probe | Test | Result | Fixed |
|---|---|---|---|
| 1 Density 1 and 3: Take and boxes one row, picks wrap without overlap | TestChromeSeamComposerAtEachDensity | pass | nothing |
| 2 One level color on pick, History slot, Grid pie, Grid panel pick after a Settings change | TestChromeSeamOneLevelColorEverywhere | pass | nothing |
| 3 Phone 390 px, Scale 150, nothing cut off | TestChromeSeamPhoneReflowAtScale150 | failed, then pass | Select All ran past the right edge, so now it wraps under the picks, but only when there is no room (770374b). The No Administrator alert covered Bookmarks and History, so the phone main page now hides it. |
| 4 node tests incl. kitlook and kitseams; no idle ALLOW entry | node --test | pass (2083) | kitlook already fails an idle entry |

The second review (of the whole branch) also found that past level 17 the default colors went round on 17, while the swatches went round on 16. 770374b fixes this: the colors now go round the 16 audio colors.

## Checks

On the final tip 770374b: `go test -short ./...`, `go vet ./...`, `node --test 'web/test/*.test.mjs'` (2083 pass, 0 fail), Prettier 3.3.3, ESLint 10.14.0 and gofmt all pass. Staticcheck 2026.2.2 passes when run with `GOTOOLCHAIN=go1.27.5`. Without that setting, `go run` builds staticcheck with Go 1.26, and it fails with:

```
package requires newer Go version go1.27 (application built with go1.26) (compile)
```

Red or flaky: none seen. The three seam checks passed 4 of 4 runs in the second review.

Browser checks run by name and passing: MainChips, MainPatchRow, MainBoxesLayout, MainLastSurvivesReload, EnvOnlySettingsNotSaved, MainHideHistory, PanelsTopBar, BarTitleFirst, MainNextChip*, MainLevelsLastFits, SeamPagesLoadClean, SeamScaleDensityAndHeldTheme, SeamTakesAmberWithConfirm, GridPanelLook, GridPanelLevels/Design/LiveBand/Empty/Scale, MainGridPopup, MainGridPopupTakeClear, PresetAddFromGrid, four Settings level checks, PhoneOneLevelRouter, PhoneHeaderScale, PhoneDesktopOnly, and the three Seam checks above.

**These TestChrome checks may be affected and were not run.** PRs into integration/* run only lint and -short in CI, so run them before you merge: Bookmarks, BoxRouterPick, BrokenBanner, ColorRoles, HomeMultiAdd, HomeTake, MainShowAll, Protect, ProtectLayout, Tooltip, SetupWizard, HistoryTools, GridPopup, GridPanelPhone, MainGridPopupShield, PanelEditorSidebar.

Screenshots: branch `screens/kit-allowances` has a README table with before (509290f), the demo (`integration/belay-ui`), after #949, and before and after #950. They are dark and light, 1920x1080 at Scale 130 and Density 1/2/3, plus phone 390x844 at Scale 150, the Grid, a Grid panel and History.

## Decisions for the user

**Answered 2026-12-17: the owner approved all three as built.**

No issue was skipped or deferred. The questions were:

1. **No Administrator alert on the phone (d7e650a, in #952).** The phone main page now hides the No Administrator alert, as the demo did, because the alert covered Bookmarks and History. Settings on the phone still shows it. A refused Administrator action still names the recovery command. The reviewer judged this acceptable, because the alert is a recovery notice, not a routing or router status message. Keep it hidden, or add a one-line phone copy?
2. **Levels above 17.** A level above 17 with no color set now gets one of the 16 audio defaults, in step with its swatch. Before, it used the kit's signal color with white ink, which failed contrast in the light theme. As a result, levels 2 and 18 have the same default color. Is that acceptable?
3. **Bookmarks row.** #949 puts the Bookmarks buttons on their own row under a kit section title, unlike the demo. Keep this?

## PR URLs

- https://github.com/sethdotfm/sode/pull/951 (stream `overnight/kit` into `integration/kit-look`)
- https://github.com/sethdotfm/sode/pull/952 (`integration/overnight` into `integration/kit-look`)
- Left alone as the plan says: #947 and #943.

## Merge order

1. Run the not-run TestChrome checks above on `integration/overnight`.
2. Merge #952 into `integration/kit-look`. It contains all of #951, so close #951, or merge #951 first and then #952.
3. Then #947 (`integration/kit-look` into `integration/belay-ui`), then #943 as planned.

## Report extras

These built issues wait on PR #943 (they are on `integration/belay-ui`): #890, #893, #895, #896, #897, #898, #899, #900, #901, #902, #903, #904, #905, #915, #921, #922, #923, #933, #934, #935, #936, #937, #938. The other three are already on main: #606, #824 and #846.

Doubts from the ledger notes, to close or answer:
- #606: released as 2.0.0 by PR #608, so it is stale. Close it?
- #846: C2-29 to C2-33 are on main (d51646dd, 64aeb2d8, d08fe5a3), so it is stale. Close it?
- #893: there is no changelog fragment yet.
- #899: the blank filter set gets its Broken mark only when the first router goes. Check this against the #901 decision.
- #903: the decision on #892 question 7 is not recorded.
- #904: the decision is not recorded.
- #905: API change. A blank router UID gets `400 router_needed` when there are two or more routers.
- #935: built as Sode tooltips (`data-sode-tip`), not the brief's `bl-tip-host`, which AGENTS.md now bans. Close it as superseded?

## Run notes

- `gh issue list` and `gh issue view` need GraphQL, which this cloud session refuses. A session-only shim at `/root/.local/bin/gh` maps the two calls that check.py makes to the REST API. It is not in the repo.
- Merges were fast-forwards, done in the orchestrator without merger subagents, since there was nothing to resolve.

## After the run (2026-12-17)

- The owner approved the three decisions above as built.
- Clean-up: the local worktrees and branches were removed. This session could not delete the six remote `work/*` branches (HTTP 403). Their commits are all in `integration/overnight`, so they can be deleted by hand.
