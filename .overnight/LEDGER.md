# Ledger, 2026-12-20

| # | stream | status | branch | notes |
|---|---|---|---|---|
| #997 | 1 main | merged | work/997 | brief in body; merged 284a1ab0 |
| #998 | 1 main | merged | work/998 | brief in body; after #997; merged 7529c244 |
| #1003 | 1 main | merged | work/1003 | brief in body; merged 639e9597 |
| #1002 | 1 main | merged | work/1002 | brief in body; merged 89c7eea9 |
| #1000 | 2 header | merged | work/1000 | brief in body; merged f32ce443 |
| #1001 | 2 header | merged | work/1001 | brief in body; merged 758fcf5b |
| #992 | 3 settings | merged | work/992 | brief in body; merged 84721692 |
| #996 | 3 settings | merged | work/996 | brief in body; merged e3568cd8 |
| #993 | 3 settings | merged | work/993 | brief in body; merged 76351ef4 |
| #994 | 3 settings | merged | work/994 | brief 2026-12-21 in comment; merged 144f2035 |
| #999 | 4 grid | merged | work/999 | brief in body; merged 528dd56b |
| #995 | 4 grid | merged | work/995 | brief in body; merged 7fce7a8b |
| #1006 | 5 colors | merged | work/1006 | brief 2026-12-21 in comment; owner confirmed both calls 2026-12-20; merged c55582cd |
| #1005 | 5 colors | merged | work/1005 | brief 2026-12-21 in comment; merged 14ea92dc |
| #990 | 6 presets | merged | work/990 | brief in body; part of #989 phase 1; merged 8fcf0adf |
| #991 | 6 presets | merged | work/991 | brief in body; part of #989 phase 1; merged cabd2b95; Find has no Level kind |
| #606 | - | deferred | | the v2 release; owner: not close, release gates not met |

## Phase 2 merges into integration/overnight

Order: presets, header, settings, main, grid, colors. No merge conflict in any of the six (git auto-merged docs/agents/browser-checks.md, web-layout.md, panels-design.md, color-roles.md, reference.md, settings-saves.md, web/index.html, web/base.css, web/history.css, web/test/kitlook.test.mjs, web/test/settingshtml.test.mjs). After all six: vet, gofmt, staticcheck, Prettier, ESLint clean; node 2125 pass.
Then merged: work/flaky-pagetie (8029b5b2, pre-existing flaky TestPageTieTakeActsAsThePage), work/seams (00c518a4, five probes; probe 4 failed and was fixed), work/integration-review (bc0529e8). Draft PR: https://github.com/sethdotfm/sode/pull/1015.

## Draft PRs

- grid (stream 4): https://github.com/sethdotfm/sode/pull/1009
- main (stream 1): https://github.com/sethdotfm/sode/pull/1010
- header (stream 2): https://github.com/sethdotfm/sode/pull/1011
- presets (stream 6): https://github.com/sethdotfm/sode/pull/1012
- settings (stream 3): https://github.com/sethdotfm/sode/pull/1013
- colors (stream 5): https://github.com/sethdotfm/sode/pull/1014
- integration/overnight: https://github.com/sethdotfm/sode/pull/1015
