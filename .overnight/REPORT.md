[![DISCLOSURE: This was written by an LLM.](https://seth.fm/badges/written-by-ai.svg)](https://seth.fm/blog/ai-policy)

# Overnight run report, 2026-12-22: presets phase 2 (nine keys)

Plan: `.overnight/PLAN.md` on `overnight/plan-2026-12-22`. One stream, three tickets, all built and merged into the stream.

## What happened to the stream PR

- The stream PR, https://github.com/sethdotfm/sode/pull/1028 (`presets/keys` into `integration/overnight`), was marked ready and merged by the owner at 03:40 UTC. The run was still checking it, and the branch was deleted after the merge. It held #1023, #1024, #1025 and the review fixes (head 827b3133).
- The full browser checks then found two checks broken by #1025. CI on the merge commit 910d3f7f has the same failures (below). The fix is on a new `presets/keys` branch, restarted from `integration/overnight`. Its PR is the new draft https://github.com/sethdotfm/sode/pull/1031.

## Stream 1 keys

Branch `presets/keys`. PRs: https://github.com/sethdotfm/sode/pull/1028 (merged), https://github.com/sethdotfm/sode/pull/1031 (draft, open).

| Issue | Commit | Result |
|---|---|---|
| #1023 Key maps link keys 1 to 9 to a preset (`presetKeys`) | b6bc4085 | merged |
| #1024 The strip is nine preset keys with a More button | a28b117c | merged |
| #1025 Remove Bookmarks | 91e9d034 | merged |
| Review fixes (both review axes) | 827b3133 | merged |
| Browser check fixes | 3f46948c | draft PR #1031 |

No issue skipped. Issues stay open.

## Review

A standards review and a spec review ran in parallel on the three commits. Neither found a blocker. One implementer fixed these in 827b3133:

- A stale `data-bl-tip` line in docs/agents/presets.md.
- `html[data-alt]`, which keys.js still set after #1024 removed its last reader.
- Two copies of the key map reads and the "live" rule. These are now one module, `web/presetkeymaps.js`.
- Duplicated loops in `internal/config/presetkeys.go`.
- A wide vocabAllow entry.
- **Spec c1:** a signed-in user's This browser preset got a key that never showed.
- **Spec c2:** the Key field read only the map of the preset's scope, so it showed None for a key the strip showed.
- Missing tests. These are now added: the hello before the PIN carries only Everyone's ids, the Guest export keeps the keys, and nine chips fit at 760 px and 390 px (`TestChromePresetKeysNineChipsFit`).
- An old changelog fragment that still named the Bookmarks strip.

The spec review found no breach in the "same save" rule. The server makes the delete, move and lowest free key changes in the same commit as the preset change. The Key field's second save runs only when the person picks a different key.

## Seams

| # | Probe | Result | Evidence |
|---|---|---|---|
| 1 | Save as preset gives the lowest free key, and the chip shows at once with its digit | pass, after the c1 fix | `TestChromePresetKeys` (Guest path), `TestChromePresetSaveAs`, server key tests |
| 2 | A signed-in user's own key beats Everyone's on the same digit; a Guest's This browser key does the same | pass in the rules | The shared case "the person's own key wins, per key" (Go and node, one JSON file), `presetkeystore.test.mjs`, `presetkeystrip.test.mjs`. There is no browser check for a signed-in user. |
| 3 | Deleting a preset on key 3 leaves keys 1, 2 and 4 to 9 where they were | pass | `TestPresetSavesKeepKeysInPlace`, `TestNormalizeDropsKeysOnGonePresets`, the delete step in `TestChromePresetKeys` |
| 4 | An export and import round trip keeps all three key maps; an old export with `bookmarks.yaml` still imports and drops it | pass | `TestExportImportKeepsEveryonePresetKeys`, `ownexport_test.go`, the Guest export test (added in review), `TestOldExportWithLinkListsImports` (the import check names `bookmarks.yaml` as unknown) |
| 5 | On a Mac (stubbed `navigator.platform`), Option+digit on an empty key is not prevented | pass | `presetkeystrip.test.mjs` with the platform stubbed |

## Checks

The full local run on 827b3133 took 1897 s:

- Lint, staticcheck, Prettier and ESLint: clean.
- Node: 2173 pass, 0 fail.
- Non-browser Go: all pass.
- Browser: 325 pass, 4 fail.

The 4 failures, quoted:

- `TestChromeExportDialog`: `exportdialog_browser_test.go:30: timed out waiting for eleven categories listed (document.querySelectorAll('.sode__xi-head').length === 11)`. Caused by #1025, which removed the `bookmarks` category. Fixed in #1031 (10 categories).
- `TestChromeOwnExportImport`: `ownexport_browser_test.go:39: timed out waiting for own rows listed (document.querySelectorAll('.sode__xi-own .sode__xi-head').length === 14)`. Same cause. Fixed in #1031 (13 rows).
- `TestChromeGridPopupTiePicker`: `tiepick_browser_test.go:163: ... Uncaught TypeError: Cannot read properties of null (reading 'click')`. This flake was already on `integration/overnight` before #1028: it failed 1 of 2 runs there. Fixed in #1031 by a wait for the crosspoint's pulse.
- `TestChromeBigScroll`: `bigscroll_browser_test.go:72: timed out waiting for a track press pages down (Math.abs(document.getElementById('src-menu').scrollTop - 1222) < 3)`. It also fails on `integration/overnight` in this container, where the view was 600 px high. Fixed in #1031 with a 1280x800 view.

Each changed check passed 3 of 3 alone.

**First full run, on 91e9d034:** it hit `-timeout 15m` while `TestChromePaletteFocus` was running. That check passes alone in 6 s. The second run had a 60 min timeout and finished.

**CI:**
- On 827b3133 (#1028): `lint`, `go` and `ci-ok integration/overnight` pass. `browser` and `leak` are skipped on PRs into `integration/*`.
- On the merge commit 910d3f7f: `browser (1)` fails `TestChromeOwnExportImport`, `browser (2)` fails `TestChromeExportDialog`, and so `ci-ok main` and `ci-ok integration/overnight` fail. Quoted lines as above. #1031 fixes both.
- CI on #1031 runs lint and `-short` only. The browser checks run again on the push after it merges.

**Note:** `gh issue` and `gh pr` are blocked here (GraphQL). check.py ran unchanged, with a `gh` wrapper earlier on PATH. The wrapper sends only `gh issue list` and `gh issue view` to the REST API.

## Decisions for the owner

None of these is a `skipped` or `deferred` issue. They are choices the briefs left open.

1. **Name changes beyond the approved list.** None were renamed further, and docs/persisted-names.md marks them as pending. Please confirm:
   - the `presetKeysResult` answer
   - the Communication Log reason `presetKeys`
   - `presetKeys` in the export's presets.yaml and browser.yaml
   - the removal of the export `bookmarks` category
   - the removal of `bookmarks` from the `filterSets` message
2. **A key map is a list of `{key, preset}`.**
3. **An own key with a gone preset or one outside Rights.** It falls through to Everyone's key on that digit. #1023 says "resolves to nothing for that key", so this is a reading of that line against "own wins".
4. **A Guest's This browser preset moved to Everyone gets a new Everyone key.** So one preset can show on two keys. Moves are found by id, so a copy that keeps its id counts as a move.
5. **The chip tip shows the preview as text lines** (at most 8), not the #1017 preview table that #1024 asks for.
6. **The chip digit is a `<kbd>`** in the kit's mono font, not `bl-num`.
7. **Words:** the button says "More", but its tip and the popup say "All presets".
8. **The Key field saves after the preset save.** If the second save fails, the preset keeps the key the server gave, and a toast shows the error. Two tabs that change keys at the same time: the last save wins.
9. **Signed in, a This browser preset gets no key.** The Key field is off and shows None (the c1 fix).
10. **Wording and removals in #1025:**
    - `/log` and panel addresses saved in a browser are now called "saved addresses".
    - Palette pick mode is removed. Only the Bookmarks editor used it.
    - The ⋯ menu now holds only Pin.

## #1026 (owner's Windows keyboard check)

Run the steps in #1026 as written. These parts carry the most risk in tonight's code:

- **Empty key:** Alt+digit on an empty key does nothing in Firefox. The page does not prevent the key, so check that the browser does not switch tabs.
- **AltGr:** on a German layout, AltGr+digit types its character in a text box and does not fire a key.
- **Bare Alt:** a bare Alt press and release does not move focus to the browser menu. The review fixes removed `html[data-alt]` (no reader was left), so check this again.
- **Mac:** Option+digit on an empty key types its character. A node test covers this with the platform stubbed.

## Skipped

- #1029 (one Presets dialog): the owner labelled it `ready-for-agent` at 03:44 UTC, after this plan was written. Another session is already building it in draft PR https://github.com/sethdotfm/sode/pull/1030 on `presets/dialog`, so this run did not start it. Question for the owner: should #1030 continue as it is? It builds on #1024's Key field and #1028's merge. It also has to keep #1031's export category count.

## Merge order

1. https://github.com/sethdotfm/sode/pull/1031 into `integration/overnight`. It turns the browser checks on `integration/overnight` green again.
2. #1030 (#1029), when it is done. Merge #1031 into it first.
3. Then `integration/overnight` into `main` through #1015, as planned.

## PR URLs

- https://github.com/sethdotfm/sode/pull/1028: stream PR, merged by the owner.
- https://github.com/sethdotfm/sode/pull/1031: browser check fixes, draft.
- #1015: `integration/overnight` into `main`, from the first run.

## Deferred (from the plan, unchanged)

- #750, #1017, #1018: built in #1022, merged into `integration/overnight`.
- #990, #991, #992, #993, #994, #995, #996, #997, #998, #999, #1000, #1001, #1002, #1003, #1005, #1006: built in draft PR #1015, which the owner is reviewing.
- #606: the v2 release. The owner says it is not close.
