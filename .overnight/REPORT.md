# Report, 2026-12-24, second run

All eight streams of the deep review are built, reviewed and green in CI. Nothing is merged to `main`: each PR is a draft for the owner. The combined branch, https://github.com/sethdotfm/sode/pull/1067, holds all of them.

## Merge order

1. https://github.com/sethdotfm/sode/pull/1051 (the first run). All branches here start from it.
2. Then PR 1067 alone. This is the better way: only this branch has the seam checks and the fixes of the final review.
3. The other way is one PR for each stream, in this order: 1061, 1060, 1062, 1064, 1063, 1068, 1066, 1065. It then needs the two merges `work/seams` and `work/final`, and the conflicts below again.

## Streams

| Stream | Issue | PR | Findings |
|---|---|---|---|
| Hardening | sethdotfm/sode#1052 | https://github.com/sethdotfm/sode/pull/1061 | all 16 items of the private list for this issue are fixed, each with a test |
| Two routers | sethdotfm/sode#1053 | https://github.com/sethdotfm/sode/pull/1062 | 8 of 8 fixed: gapsweb-1, web-3, gapsweb-2, gapsweb-9, web-10, gapsweb-5, gapsweb-6, gapsweb-13 |
| Main page | sethdotfm/sode#1054 | https://github.com/sethdotfm/sode/pull/1064 | 10 of 10 fixed: web-1, web-2, web-4 to web-9, web-11, gapsweb-3 |
| Panels | sethdotfm/sode#1055 | https://github.com/sethdotfm/sode/pull/1063 | 9 of 9 fixed: panels-1, panels-2, panels-3, panels-5, panels-6, arch-1, api-1, gapsweb-7, gapsweb-10 |
| Takes | sethdotfm/sode#1056 | https://github.com/sethdotfm/sode/pull/1060 | 10 of 10 fixed: ties-1 to ties-4, gapsweb-4, swp08-1, swp08-3, tests-3, tests-4, tests-5 |
| Stores | sethdotfm/sode#1057 | https://github.com/sethdotfm/sode/pull/1068 | 18 of 19 fixed: logs-1, logs-2, logs-4 to logs-6, stores-1 to stores-6, panels-4, gaps-1, gaps-2, gapsweb-11, gapsweb-12, gapsweb-14, swp08-2. logs-3 was already fixed on the base. |
| CI, dead code, docs | sethdotfm/sode#1058 | https://github.com/sethdotfm/sode/pull/1065 | 7 of 7 worked, arch-3 in part: tests-1, tests-2, tests-6, tests-7, arch-2, arch-3, users-1 |
| Rights | sethdotfm/sode#1059 | https://github.com/sethdotfm/sode/pull/1066 | 1 of 1 fixed: gapsweb-8 |

Each stream had one review by an agent that did not write it, and its must-fix findings are fixed. #606 (the v2 release) is deferred: its owner gates are not met.

Left inside #1058: six exports that only tests use stay, and the unused branches in `web/reviewsheet.js` wait until the other PRs merge. No release workflow and no image build ran here, so watch the first `rc` build after the merge.

## Questions for the owner

1. A History Group across two routers shows the levels bar of the first router. Which bar must it show?
2. For a preset with blank levels, a panel sends every level, and the page and the API send the default levels. Which one is right?
3. The Confirms of a Grid panel do not follow the router while they are open: they send the routes that they show, but Currently can be old. Do you want an issue for this?

## Decisions to check

- **History** keeps at most 128 MB (`SODE_HISTORY_MB`), then the oldest entries go. When it cannot be written, takes go on and a banner says so on the main page, the phone and the log, but not in Settings or on panel pages.
- **Start:** Sode does not start with a data file that it cannot read, or with a `config.yaml` that has no `format: 2` line and no v1 setting. A damaged file is set aside and named in the log.
- **Imports:** a full import or restore runs one at a time and needs free disk space for twice the file plus 64 MiB.
- **Takes:** two sources for one destination level are refused whole (409), also in a Redo. A tie take is refused when its tie line changed while it waited. A plain take that waits does not look again for tie lines added since.
- **Protect:** when its record cannot be saved, the answer stays `ok: true` with a warning.
- **Panels:** a press that waits in Instant mode is dropped after a refusal, no answer, Offline, a new limit or 5 seconds. A stale save whose content is already stored answers 200.
- **Confirm:** when it grows, its lower edge stays in place. When the link drops it stays open, and the server refuses the take.
- **Rights:** All on every router means no limit, also for a router that you add later. The hint says so. Rights that an import stored as All for each router by name cannot become "no limit" in the editors.
- **Browser items:** Copy this browser sends items as they are, and does not match them by name.

## Evidence

- Reviews: one for each stream (two for stores), then one for the whole branch. The last one found one must-fix and two smaller points, and a second pass found a sideways move on the phone. All are fixed.
- Seams: five probes pass. Two of them are now browser checks. Access was compared with the base over 2288 HTTP and 1206 WebSocket cases, and none is wider. Those cases used empty bodies.
- Local checks on the final tree: vet, staticcheck, the short Go tests, 2291 Node tests, Prettier, ESLint, and all `TestChromeButtonsStayInPlace*` checks.

## CI

All nine PRs are green on their last commits. PR 1067 (0b179c04) and PR 1068 (809f6473) have no flaky warning there.

- **Red once:** PR 1063, four Grid panel checks. The answer to a new panel had an old `rev`. Fixed.
- **Red once:** PR 1067, `TestHistoryNewestEntriesAreInMemoryAfterAStart`. The test opened the History file again while a slow write still ran. Eleven more tests had the same race. Fixed for all of them in the tests' own settings; a release does not change.
- **Flaky, fixed:** `TestChromeLostLinkOnEveryPage` (PRs 1061 and 1062) and `TestChromePanelKeepalivesDoNotWaitUnderTheLock` (PR 1063). Both were races in the test.
- **Flaky, cause not proven:** `TestChromeRouterListManyRouters` (PRs 1062 and 1063). `#conn-degraded button` was not there. The check now uses a safer dead address and logs the note. It has not failed since.

## Conflicts on the combined branch

- Two routers with main page, in `web/test/tworouters.test.mjs`: both test sets stay.
- Panels, in `docs/api.md` and `internal/app/panelclient.go`: both sides stay.
- Stores, in `internal/app/importrouters.go` (a comment) and `web/test/importrules.test.mjs` (the import list, without an export that the CI stream removed).
- Rights and CI merged before stores, a change from the plan, so that the seam probes could start early.
