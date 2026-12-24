# Ledger, 2026-12-24

| # | stream | status | branch | notes |
|---|---|---|---|---|
| #889 | 1 manual | merged | work/889 | brief 2026-12-24 in comment ; merged f3ec33a1 into overnight/manual, PR 1046, review done and fixed (958e52ac) |
| #906 | 2 panels | merged | work/906 | brief 2026-12-24 in comment ; merged ae6943d6 into overnight/panels, PR 1045, review done and fixed (40c296c3) |
| #885 | 3 stress | merged | overnight/stress | 9b4f01b6, PR 1050; review done and fixed |
| #886 | 4 audit | merged | work/886 | brief 2026-12-24 in comment ; merged a9fbf9a9 into overnight/audit, PR 1047, review done and fixed |
| #917 | 5 tests | merged | work/917 | brief 2026-12-24 in comment; after #906 ; merged 81efd9b7 into overnight/tests, PR 1048, review done and fixed |
| #1044 | 6 review | merged | overnight/review | brief in body; findings only ; 64 findings in docs/research/code-review-2026-12-24.md, PR 1049 |
| #606 | - | deferred | | the v2 release; owner gates not met |

## Phase 2

- `integration/overnight-2026-12-24`, PR 1051. Merge order: panels, tests, stress, audit, manual. No conflicts.
- Seam 1 (quick stress on the combined code): pass. Seam 2 (manual text and images): done on the branch. Seam 3 (manual with the build address and Sode down): pass. Seam 4 (log rows for each door): one gap, a take that Rights refuse did not name its destinations, fixed on overnight/audit (2f6110e0). Seam 5 (TestChromePagesDrawInPlace): pass.
- Stress fixes merged. Review of the branch done: one should fix (the same gap for a route across routers), fixed on overnight/audit (3da5a97b). First CI run of PR 1051 (9a650f4f): green. Last run (69f54228): green.
- Phase 2 done. CI is green on PR 1045 to 1051 (combined: 69f54228). Report posted on PR 1051.
