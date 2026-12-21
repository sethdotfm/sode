# Overnight run report, 2026-12-21: presets phase 1

Base: `integration/overnight` (draft PR #1015). Plan: `.overnight/PLAN.md` on `overnight/plan-2026-12-21`. All three phase 1 tickets are merged and every PR is a draft. No issue was closed, nothing was pushed to `main` or `integration/overnight`, no tags.

## Streams

| Stream | Branch | Draft PR | Merged | Skipped |
|---|---|---|---|---|
| 1 preview | `presets/preview` | https://github.com/sethdotfm/sode/pull/1021 | #1017, #750 | none |
| 2 save-for | `presets/save-for` | https://github.com/sethdotfm/sode/pull/1019 | #1018 | none |
| phase 2 | `integration/presets-p1` | https://github.com/sethdotfm/sode/pull/1022 | both streams + seam tests + fixes | none |

### Stream 2, save-for (#1018)
- A new preset, a Save as… copy and Save as preset start Save for on Me for a signed-in user, and on This browser for a Guest. A saved preset keeps its scope. Filter sets keep This browser.
- The review found 4 judgement calls, all fixed (c97fad6).

### Stream 1, preview (#1017, #750)
- #1017: one preview table (`web/previewrules.js` model, `web/preview.js` view) in the main page, phone, Grid panel and tie Confirms.
- #750: a Save as preset button above Take, beside Go on the phone's Levels step, in the Grid popup and on each History Group. Its dialog shows a name, Save for and the same preview table.
- The review found 12 must-fix items and 5 should-fix items, all fixed (cb0cbe86). The worst were: the Save dialog table did not match the Confirm, Save as preset had take side effects (patchNow, push, focus moves), Save stayed amber while disabled, the phone table scrolled sideways at Scale 150, and the Grid panel counts did not agree.

## Seams (phase 2)

| Probe | Result | Test |
|---|---|---|
| 1. Save as preset x Save for: signed in starts on Me, Guest on This browser | pass | `TestChromePresetSaveFor` (extended) |
| 2. Save dialog table equals the take Confirm table | pass | `TestChromePresetSaveAs`: compares head and table HTML; extended to 2 routes plus a left-out row |
| 3. Preview swatches follow #997/#998, no key cap (#1002) | pass, in part | `TestChromeLevelSwatchNumberCentered` (extended): centred bold number, one size, no key cap. #998's smaller History size is not exercised by the preview. |

The merge had one conflict, in the `web/presets.js` imports. Both sides were kept. Both streams added the same `presetScope`, so it merged as one. No probe found a code fault. A phase 2 review found doc and changelog gaps and a thin probe 2 test, all fixed (e92178c0).

## Red or flaky checks

- **Lint was red on the base** `integration/overnight`: `[warn] web/test/buttonroles.test.mjs` / `[warn] Code style issues found in the above file. Run Prettier with --write to fix.` It is fixed on both stream branches (Prettier format only).
- **Browser shard 0 is red on the base** (CI run on 686711c9), and the same checks failed locally on the base and on `integration/presets-p1`:
  - `gridpanellive_browser_test.go:89: timed out waiting for the pick goes (!document.querySelector('.sode-gridpanel__dst[data-picked]:not([hidden])'))` (`TestChromeGridPanelLiveUpdate`)
  - `rolecolors_browser_test.go:91: timed out waiting for the Take shows the Take color` (`TestChromeRoleColors`)
  - Both checks were behind owner decisions already on the base: 7a4a378f (the first Esc clears the search and keeps the pick) and 75130d5 (Take is amber only with a route to take). Fixed in the checks, not the app, on `integration/presets-p1` (48b2d1b1).
- **Local only:** `bigscroll_browser_test.go:72: timed out waiting for a track press pages down (Math.abs(document.getElementById('src-menu').scrollTop - 1222) < 3)` (`TestChromeBigScroll`). It passes in CI. This container's Chrome window is 600 px tall, so the press point (y=632) falls below it. This is not a race, so it was not changed.
- Full local run on `integration/presets-p1` before the fixes, with `go test ./internal/app -timeout 40m`: those three failures and nothing else (1796 s). `go test ./... -timeout 10m` cannot finish the browser package serially in this container: `panic: test timed out after 10m0s`. CI splits it into 3 shards.
- After the fixes: GridPanelLiveUpdate, RoleColors, PresetSaveAs, PresetSaveFor, LevelSwatchNumberCentered and TakePreview pass by name. `go test -short ./...`, vet, staticcheck, gofmt, Prettier, ESLint and the node tests (2158 pass, 0 fail) all pass.
- CI on `integration/presets-p1` (57799cd0) is green: lint, go, browser (0), (1) and (2), leak, govulncheck, `ci-ok integration/presets-p1` and `ci-ok integration/overnight`. No flaky rerun is in the shard logs. On the stream PRs (#1019, #1021), CI ran lint plus `-short` (browser skipped for PRs into `integration/*`), all green. Chrome is in this container (`/opt/pw-browsers/chromium`, run with `--no-sandbox` as root), so the browser checks also ran locally.

## Decisions for the owner

- **#1017**
  - The table has three columns. The levels sit under the destination name, not in a column of their own, so it fits a phone. Keep this?
  - A preset's Broken parts are now left-out rows with a reason (from the brief's left-out list). TestChromeBrokenBanner and two node tests changed to match. Is that right?
  - Outside Rights still refuses a whole plain take before the Confirm, so it never shows as a left-out row there (existing behaviour). Should it become left-out rows?
  - A tie route never shows as already there, and the head line counts it as a change. Is that OK?
- **#750**
  - The phone and History Save as preset buttons are icon-only default `bl-btn`, as the brief asks. That needed two `ICON_ALLOW` entries in `web/test/buttonroles.test.mjs`, because the repo's rule wants icon-only buttons ghost. Default or ghost?
  - Save as preset counts only picked matches. Typed text that was never picked does not count, and the button stays off until a match is picked. Is that right?
  - Phone History has no Save as preset button. Should it get one?
- **#1018**
  - Save as… (a copy of a preset) also starts on Me for a signed-in user. The brief names only a new preset, and #989 says "Save for defaults to Mine". Keep it?
  - The filter-set default has no node test, because `askName` in `web/filters.js` needs the DOM. `TestChromePresetSaveFor` covers it.
- **Deferred, not built in this run** (owner's word):
  - #990, #991, #992, #993, #994, #995, #996, #997, #998, #999, #1000, #1001, #1002, #1003, #1005, #1006: built by the first run in draft PR #1015, which the owner is reviewing. They close when it merges.
  - #606: the v2 release. The owner says it is not close (release gates not met).
- **Still open, as the plan says** (#989 "Still open"): no Ctrl+S, no preset keys or strip, no Share.

## PRs

- https://github.com/sethdotfm/sode/pull/1019 (stream 2, `presets/save-for` into `integration/overnight`)
- https://github.com/sethdotfm/sode/pull/1021 (stream 1, `presets/preview` into `integration/overnight`)
- https://github.com/sethdotfm/sode/pull/1022 (phase 2, `integration/presets-p1` into `integration/overnight`)
- https://github.com/sethdotfm/sode/pull/1015 (the base, first run; not changed by this run)

## Merge order

1. #1015 (`integration/overnight`) as the owner decides. This run's PRs are built on it.
2. Then either merge #1022 alone (it holds both streams, the seam tests and the base-red check fixes), or merge #1019 and then #1021 and close #1022. #1022 is the tested combination.

## Notes on the run

- `gh issue` and `gh pr` are refused in this session (GraphQL). Issues were read and PRs opened through `gh api` (REST). `check.py` ran through a small REST shim for `gh issue list/view` on PATH. check.py itself is unchanged.
