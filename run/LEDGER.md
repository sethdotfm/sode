# Ledger

| # | stream | status | branch | notes |
|---|---|---|---|---|
| #890 | 1 config | merged | work/890 | f0614f2 (test port) + 4ac8f61 (delete); ~20 test files moved to the one Save; 8 tests deleted with named twins; new TestConfigMessageSavesNothing builds the type from a variable (review: acceptance grep) |
| #898 | 1 config | merged | work/898 | red c2bab74, fix 38e726d; both windows shown failing (swapHook seam); promote moved INTO the swap (spec said after; after reopens the window), settleTokens after mu; open: issueTokenFor and panel replaceInstance read config before the lock |
| #893 | 1 config | merged | work/893 + work/893-fix | spec in body; after #898 and #890 ; impl fd6da32+05069a4; review: Users-field saves lost the hello (outside the six) -> fix round on work/893-fix (restore hello, no new message), plus #898 issue() stale-cfg window ; fix a7bdc6b: hello again when users part changes (back to main), issueTokenFor re-checks live config under mu (closes #898 leftover window); reviewer-confirmed within the six after fix; no changelog (spec waits on owner q1) |
| #895 | 2 takes | merged | work/895 | de44511; way 1 (recommended; #891 q2 unanswered): unexported step mark routeReq->routeResult, stepTaps.take checks mark; proof tests renamed in takeids_test.go |
| #896 | 2 takes | merged | work/896 | tests c2d5f18, engine 9474eb0; caller.go, pageCaller, sinkResults; stepTaps and #895's step mark deleted; temp inProcessCaller; #891 q1 assumed: page identity live (TestPageRightsLiveDuringTake); deviation: TestRightsAPICaller edited (criterion said no API test changes) |
| #897 | 2 takes | merged | work/897 | b9215fb; apiTakeCaller + resultStore, apiCtx.client/sink, client.api/forPage, inProcessCaller deleted; caller field api renamed apiCl (review: acceptance grep) |
| #900 | 3 routers | merged | work/900 | d99688a; page guard on 4 cases; server hello order already safe (applyConfigWith holds mu), no server test added |
| #899 | 3 routers | merged | work/899 | 263a298; ran after #901; blank set with number terms listed+marked Broken only when the removed router is the first (ticket criteria); owner to confirm this fits the no-router meaning |
| #901 | 3 routers | merged | work/901 | 7645c8f; blank = no router (revised decision); Settings router select + refuse; Broken/swap skip blank number terms with 2+ routers; left for #905: blank set's exact terms still checked on default router only |
| #904 | 3 routers | merged | work/904 | 3c7031f; unknown UID -> nil unit; callers refuse 404 unknown_router; used ticket's recommendation (refuse old UID after restore; no owner answer on #904/#892); blank still -> default in unitOrFirst, for #905 |
| #902 | 3 routers | merged | work/902 | e1053ca; one routerMap by UID, S.prot/S.protBy/FIRST gone, isDefaultRouter helper, protectedOther dropped; firstLinked kept (no owner OK in #892) |
| #903 | 3 routers | merged | work/903 | acca35b; every item has router, home gone, takes/Protects send default router's UID; used #892 q7 recommendation (no explicit owner answer); 8 browser checks by name pass |
| #905 | 3 routers | merged | work/905 -> work/905b | blocked by #901, #904; blank never maps to default router (revised decision) ; orchestrator reading: blank = the one router with 1 router, refused with 2+; never the default router ; round 1 (280b412..5565959): resolver + WS, API, History load, inner rules; round 2 on work/905b: Normalize request bodies, apiplan, record(); owner Qs: old uptime file with no router, blank set exact terms vs default router ; round 2 79f40a9..d56f002: request bodies via requestRouters, panel/template bodies, planPreset; record() callers already name router; config load unchanged; left by design: preset item on unknown router accepted (Broken), inbox card blank refused at save; review fixes a2e8945..431ad42 (log uptime UID, Rights UIDs, blank exact terms on every router) |
| #922 | 4 filestore | merged | work/922 | 287f4ba; internal/filestore YAMLDir[T]+BlobDir, Lock/Unlock + *Locked API, ErrBlobName; no fragment (not user-visible) |
| #846 | 5 misc | merged | work/846 | 6e53118; Grid editor tab reads Artwork, Buttons keeps Cell (same control, label by panel type); no screenshot |
| #915 | 5 misc | merged | work/915 | 53d91c0; revised decision: shared read + per-regexp literal prefilter, six scans ~30 s -> ~3 s, all under 1 s so no slowTest/ci.yml/AGENTS.md change; TestScansFailOnPlantedWords added |
| #921 | phase3 | merged | work/921 | 8da79f4 into integration/overnight; move-only, 935 non-blank lines out = 935 in; app.go 404 lines; hello helpers added by config stream moved to hello.go too; phase 2 checks green |
| #923 | phase3 | merged | work/923 | 7ae8578 byte pins (before move), 88e8f82 move, 496d359 docs into integration/overnight; internal/logstore with own Actor record + JSON equality test; History-load resolver injected via SetOldRouter; review clean; one unnamed -race failure seen by reviewer (1 of 5 runs, name not captured); 6 internal/app + 3 all-package -race reruns green, not reproduced; uptime doc nit fixed 26f6430 |
| #606 | - | deferred | | owner holds rc.1 for critical bugs (2026-12-14) |
| #824 | - | deferred | | parent tracker; its only open work is #846 (owner, 2026-12-14) |

## Phase 2 conflicts

| step | conflict | resolution |
|---|---|---|
| merge misc, filestore, takes, config | no textual conflicts | - |
| vet after config | takecaller_test.go `setUserRights` (takes) called `a.update`, deleted by #893 (config) | ported to `a.nextRuntime(mutate, true)` + runtime store, same silent swap as before |
| merge routers (7b03656) | 15 files: take.go, server.md, 13 tests (takes caller engine vs routers resolver; config `update`/`applyConfig` removal vs routers tests) | both kept: `routersOfTake` takes `*caller`; `takeResolved`/`ApplyConfig` test helpers wrap `pageCaller`/`a.commit`; `requestRouters` runs in `nextRuntime`; 3 semantic test fixes; build/vet/staticcheck/-short/node green |
| review fixes (b5beba1) | TestTakeResultWithoutMu items had no router after merge (asserted less); stale blank-router docs | items name router, sends>0 asserted; docs reworded |
| CI routers (ad25be1) | TestChromeAccentDownRouter failed: grid panel create with no router on 2 routers -> 400 router_needed (new #905 rule) | test names the router (6b4134b), merged into integration e67b111 |
