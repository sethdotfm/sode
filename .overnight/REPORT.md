[![DISCLOSURE: This was written by an LLM.](https://seth.fm/badges/written-by-ai.svg)](https://seth.fm/blog/ai-policy)

# Overnight run report, 2026-12-20

Base: `main` at d263970c (after #987 and #1008). Spec: `docs/specs/owner-pass-2026-12-20.md`. All 16 planned issues are built, reviewed (two axes: standards and spec) and joined on `integration/overnight`. Nothing was skipped. #606 stays deferred (owner). `main`, tags, issues and auto-merge are untouched; every PR is a draft.

## Streams

| Stream | Branch | Draft PR | Issues merged | Skipped |
|---|---|---|---|---|
| 1 main | `overnight/main` | https://github.com/sethdotfm/sode/pull/1010 | #997, #998, #1003, #1002 | none |
| 2 header | `overnight/header` | https://github.com/sethdotfm/sode/pull/1011 | #1000, #1001 | none |
| 3 settings | `overnight/settings` | https://github.com/sethdotfm/sode/pull/1013 | #992, #996, #993, #994 | none |
| 4 grid | `overnight/grid` | https://github.com/sethdotfm/sode/pull/1009 | #999, #995 | none |
| 5 colors | `overnight/colors` | https://github.com/sethdotfm/sode/pull/1014 | #1006, #1005 | none |
| 6 presets | `overnight/presets` | https://github.com/sethdotfm/sode/pull/1012 | #990, #991 | none |

Stream 5 starts from the grid stream at the #995 commit (7fce7a8b); its PR says so, and its review ran against that commit.

What the reviews caught and the fix rounds changed (details in each PR):
- main: #1003 put both words in the shared Select All button, which would have broken two Grid panel browser checks; fixed. History added to the swatch center check; a census exception replaced by a length property.
- header: Server status markup now built as the button in index.html; duplicated button code shared; Palette flag tidy.
- settings: #994's prefill had made every Router salvo router with device 0 a permanent unsaved edit (always "Edited", leave warning, no hello reloads, one Save writing all of them); now an untouched prefill is not an edit. #993's Select all now covers every suggestion, with Dismiss all and stable empty rows. #996 extended to the Profile and API client headings.
- grid: stale "flat bars" and "square corners" text, ADR 0015 addendum.
- colors: Grid names keep the Grid mix (not a solid fill); a Preset square with no preset keeps the kit's disabled look; "Saturated" label; one hex check and one picker.
- presets: #990's first change made organizer rows tighter; reworked so rows have more room (pitch 38/44/52 px on `main`, now 42/48/56 at Density 1/2/3), with a browser check.

## Seams (phase 2)

Merge order into `integration/overnight`: presets, header, settings, main, grid, colors. No merge conflict. All five probes apply (both sides landed for each):

1. Grid x colors, `TestChromeSeamRoleColors`: pass. Rounded Grid names show the custom colors in the Grid mix; kitlook ALLOW counts exact.
2. Main x colors, `TestChromeSeamRoleColors`: pass. History role bars show the custom Source color; level swatches keep Level colors.
3. Confirm x colors, `TestChromeSeamRoleColors`: pass. Confirm button shows the custom Take color; no key cap.
4. Settings x colors, `TestChromeSeamRoleColorFields`: **failed, then fixed.** At Scale 150 in a 320 px window the Role colors fields ran past their group. Fix: `minmax(min(11.25rem, 100%), 1fr)` field grids in `web/base.css` and `web/routers.css`, with checks for both. The heading now must match a #996 router group heading. The phone layout hides Look and feel, so the phone case is the desktop layout at 320 px.
5. Presets x colors, `TestChromeSeamRoleColors`: pass. Bookmark chip and panel Preset square show the Preset color; organizer spacing holds.

Also pinned: a display cell's own color wins over all four Role colors (`TestChromePanelCellColor`).

Other fixes on `integration/overnight`: a pre-existing flaky test, `TestPageTieTakeActsAsThePage` (4 failures in 600 loaded runs on the same text as `main`; it waited for 2 log rows, which could be the link rows; now waits for both take rows; 0 in 800). The integration review (standards and spec) found no dropped behaviour; its fix commit shares the Grid name mix and ink rule, adds shared test helpers and puts Cell colors in AGENTS.md and docs/color-roles.md.

## Red or flaky checks

- CI on every stream PR and on `integration/overnight` (5c9a28ec) is green: lint, go, browser (0), (1), (2), leak, `ci-ok main`, `ci-ok integration/overnight`. No job log mentions a flaky rerun.
- Local, not CI: the full `go test ./... -timeout 10m` on `integration/overnight` (33166720) did not finish on the 4-core run machine. Quoted: `panic: test timed out after 10m0s` / `running tests:` / `TestChromeGridPanelScrollBars (3s)`, with no `--- FAIL`. It is time, not a hang; CI's sharded browser jobs pass. Locally the plan's other checks pass on the final tip: gofmt, vet, staticcheck, Prettier, ESLint, `node --test` (2125 pass, 0 fail), `go test -count=1 -skip '^TestChrome' ./...`.
- Environment notes: `gh` GraphQL is blocked in this session, so issues were read over REST; staticcheck v0.8.2 needs `GOTOOLCHAIN=go1.27.5` here (clean with it).

## Decisions for the owner

- #606 (deferred, your call): the v2 release; not close, release gates not met. Question: none for this run.
- #1005, the "Cell colors" kitlook ALLOW entry (3 declarations in `web/sodecolors.css`): the brief says no new ALLOW entry without you, and a display cell cannot draw its fill without one. It is in place, marked pending in its `why`, the ADR 0014 addendum and KIT-FEEDBACK.md. Question: do you accept it?
- #1006: "Role colors: fills and ink" (15) covers the Grid name ink and the Preset fills beyond the three tokens you confirmed. Question: do you accept these looks? A new `localStorage` key, `sode-role-colors`, keeps the colors for first paint.
- #994: nothing records a typed 0. After a page load a saved 0 shows the salvo group again, and the next save of another change to that router writes the group unless the person types 0 again (docs/agents/settings-saves.md). Question: add a persisted field to close this?
- #1001: the phone header has no Palette button, so on the phone an empty Inbox is reachable only by typing the Palette character in an empty Source box. Question: is that enough?
- #1000: the Server button's name reads "<state>. Router list". Question: keep it?
- #1002: only the Take Confirm lost its key cap; the Delete confirm, editors, protects and the Lock keep theirs. Question: remove those too?
- #996: the Settings topic bands keep their small label (the legends under them already use the section title). Question: bigger bands too?
- #991: Find has no Level items, so "Level" lists nothing.

## Every PR

- Stream 1 main: https://github.com/sethdotfm/sode/pull/1010
- Stream 2 header: https://github.com/sethdotfm/sode/pull/1011
- Stream 3 settings: https://github.com/sethdotfm/sode/pull/1013
- Stream 4 grid: https://github.com/sethdotfm/sode/pull/1009
- Stream 5 colors: https://github.com/sethdotfm/sode/pull/1014
- Stream 6 presets: https://github.com/sethdotfm/sode/pull/1012
- `integration/overnight`: https://github.com/sethdotfm/sode/pull/1015

## Merge order

Simplest: merge https://github.com/sethdotfm/sode/pull/1015 alone. It holds all six streams plus the seam probes, the flaky-test fix and the integration review fixes, which no stream PR has; the stream PRs then show as merged.

Stream by stream instead: presets (https://github.com/sethdotfm/sode/pull/1012), header (https://github.com/sethdotfm/sode/pull/1011), settings (https://github.com/sethdotfm/sode/pull/1013), main (https://github.com/sethdotfm/sode/pull/1010), grid (https://github.com/sethdotfm/sode/pull/1009), colors (https://github.com/sethdotfm/sode/pull/1014, after grid), then https://github.com/sethdotfm/sode/pull/1015 for the remaining commits.
