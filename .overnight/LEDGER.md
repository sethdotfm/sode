# Ledger, 2026-12-24, second run

| # | stream | status | branch | notes |
|---|---|---|---|---|
| #1052 | 1 hardening | merged | fixes/hardening | brief in body; reviewed, fixed, PR open, on the combined branch; the item list is in the start prompt only |
| #1053 | 2 two routers | merged | fixes/two-routers | brief in body; reviewed, fixed, PR open, on the combined branch |
| #1054 | 3 main page | merged | fixes/main-page | brief in body; reviewed, fixed, PR open, on the combined branch; left: Grid panel Confirms are not live; after #1053; merge conflict with two-routers in tworouters.test.mjs, both kept |
| #1055 | 4 panels | merged | fixes/panels | brief in body; reviewed, fixed, PR open, on the combined branch |
| #1056 | 5 takes | merged | fixes/takes | brief in body; reviewed, fixed, PR open, on the combined branch |
| #1057 | 6 stores | merged | fixes/stores | brief in body; built; part 1 reviewed, 10 findings fixed; part 2 reviewed, 4 must-fix and the rest fixed; after #1052 and #1053 |
| #1058 | 7 ci | merged | fixes/ci | brief in body; reviewed, fixed, PR open, on the combined branch; when a slot is free |
| #1059 | 8 rights | merged | fixes/rights | brief in body; reviewed, fixed, PR open, on the combined branch; after #1052 |
| #885 | first run | merged | overnight/stress | in PR 1051, which waits for the owner |
| #886 | first run | merged | overnight/audit | in PR 1051, which waits for the owner |
| #889 | first run | merged | overnight/manual | in PR 1051, which waits for the owner |
| #906 | first run | merged | overnight/panels | in PR 1051, which waits for the owner |
| #917 | first run | merged | overnight/tests | in PR 1051, which waits for the owner |
| #1044 | first run | merged | overnight/review | PR 1049; its findings are this run |
| #606 | - | deferred | | the v2 release; owner gates not met |

## CI notes

- PR 1060 takes: green, no flaky warning (933b66f2).
- PR 1061 hardening: green (d14aa165). Flaky: TestChromeLostLinkOnEveryPage, a test race older than this run. The fix is in the ci stream.
- PR 1062 two routers: green (0737ebe9). Flaky: TestChromeLostLinkOnEveryPage, TestChromeRouterListManyRouters. Both go to the ci stream.
- PR 1063 panels: the first run was red on four Grid panel checks. Cause: the answer to a new panel had an old `rev`. Fixed (79bf73ad), CI runs again.
- PR 1063 panels: green at 79bf73ad, flaky TestChromePanelKeepalivesDoNotWaitUnderTheLock (a race of the test, fixed in 45b436ad).
- PR 1064 main page: green, no flaky warning (9134234d).
- PR 1063 panels at 45b436ad: green. Flaky: TestChromeRouterListManyRouters (third time over the PRs). Cause not proven; the ci branch has a version of the check that logs it.
- PR 1066 rights: green, no flaky warning (b2edd1c0).
- PR 1068 stores: green, no flaky warning (1c5edd28). The part 2 review fixes are pushed (f874c8e5), CI runs again.

## Combined branch

- `integration/fixes-2026-12-24`: hardening, takes, two routers, main page and panels are merged. Vet, staticcheck, the short Go tests, the Node tests, Prettier and ESLint pass.
- Conflicts: panels in docs/api.md (one table row, both texts joined) and internal/app/panelclient.go (two imports, both kept).
- rights and ci merged with no conflicts, before stores (a change of the plan order, to start the seam probes early). One stale sentence in docs/panels-design.md removed.
- CI at 2fa87f27 (seven streams): green, no flaky warning.
- stores merged locally at its built state; conflicts: the routerKeys comment in internal/app/importrouters.go (both named) and the import list in web/test/importrules.test.mjs (minus one export that ci removed). Vet, staticcheck, short Go, Node 2288, Prettier and ESLint pass. Its part 2 review fixes come next.
- CI at cb7135d6 (eight streams): green, no flaky warning.
- Seam probes 1 to 5 pass on the seven streams; probe 4 (files of the base) and the two new checks pass again with stores. `work/seams` merged.
- Final review of the whole branch: one must-fix (openapi.yaml lacked two Rights fields) and two optional findings, being fixed on `work/final`. The reviewer now covers access and five shared files that the first pass left. The part 2 fixes of stores run beside it.
- The three findings of the final review are fixed and merged (b7ffbd62, local). The second pass compared 2288 HTTP and 1206 WebSocket access cells with the base: none is wider. It found one layout fault: the History banner moves buttons sideways on the phone. Being fixed on `work/final`.
- fixes/stores f874c8e5 merged with no conflicts. Vet, staticcheck, short Go, Node 2291, Prettier, ESLint and probe 4 pass.
- Final tree a986eec4 pushed, with the phone fix. All TestChromeButtonsStayInPlace checks pass on it. CI runs.
- CI at a986eec4: `go` red on TestHistoryNewestEntriesAreInMemoryAfterAStart. Cause: the test opened the file again while a slow write still ran (12 tests had the same race; seen again with a slow disk). Fixed for all of them in fixes/stores, with no change to a release. Merged, CI runs at 0b179c04.
- CI at 0b179c04 (final): green, no flaky warning. fixes/stores 809f6473: green, no flaky warning.
- `merged` in the table means on the combined branch. Nothing is on `main`: every PR is a draft for the owner.
