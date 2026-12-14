# Test suite review (main @ ae34d82, 2026-12-14)

A review only. No fix and no refactor. Each mutation was made in a scratch worktree, run, and then reverted. No mutation was pushed.

## Baseline

- `go test -short ./...`: pass. 1529 pass, 310 skip (297 TestChrome, 11 slowTest in app, 2 in swp08). internal/app took 64 s with coverage on.
- Non-browser full run (`-skip '^TestChrome'`, like CI's `go` job): 1538 pass, 2 skip. Both skips are root-only (`fix_panelfile_test.go:92`, `iconlibdrop_test.go:232`), so they run on CI but never in a root container.
- `node --test 'web/test/*.test.mjs'`: 2066 pass, 0 skip or todo, 28 s.
- Statement coverage with `-short`: 90.6% overall. swp08 86.2%, config 94.6%, tieplan 96.6%, app 91.5%, cmd 40.8%. The non-browser full run gives 90.9%.

## Findings, most severe first

1. **SW-P-08 extended Connected/Tally decode is untested for destinations over 255 (M10).** `internal/swp08/msg.go:285` was changed to `Dst: int(d[3])`. It survives `-short`, the full swp08 and swp08sim runs, and the simulator tests (`TestTakeBigWithSimulator`, `TestBrokenWithSimulator`, `TestRouterTryStates`, `TestNativeFireRowsWithSimulator`). The real Ultrix has about 720 destinations (docs/agents/router-verified.md:4). With this bug, a Connected for dst 300 would land on dst 44. The fuzz seed `ExtConnected(0, 2, 300, 7)` (fuzz_test.go:8) checks only the range, not the value. The simulator's default size is 120 destinations, so no browser check goes past 255 either.
2. **Undo matching (rights.go:83, :88) is untested.** I removed `|| it.Router != "" && it.Router != e.Router` and all app `-short` tests passed (re-run by me). The subagent says rights.go:88 (levels) also survives. A matching undo skips the source Rights check, so this is a Rights bypass path with no test.
3. **Two tests cannot fail.**
   - `approval_test.go:109` `TestApprovalRefusedUnderLock`: it uses the correct PIN, which resets `pool.n` (pin.go:201). I deleted the Lock guard at approval.go:43-45 and the test still passed.
   - `panelmoninst_test.go:206` `TestAcceptedConnectionsGetTCPKeepalive`: Go turns keepalive on by default. The subagent changed `http.go:530` to `return ln` and the test still passed.
4. **Browser checks that pass with the element missing.**
   - `notsaved_browser_test.go:30-31` runs `.every` over `[data-notsaved-fix]`. I removed the attribute from index.html:63 and :760, which leaves the "How to fix this" link with no address. `TestChromeEnvOnlySettingsNotSaved` still passed in real Chrome with `SODE_REQUIRE_BROWSER=1`.
   - `colorroles_browser_test.go:74` uses the same `.every` pattern.
   - `gridpanelinstant_browser_test.go:20` checks `?.textContent !== ''`, which is true when the node is missing. That is a flake source.
   - `waitFor` (browser_test.go:357) counts JSON `0` as truthy. No call depends on it today.
5. **Other mutations that survived.** The held Lock in `pageAllowedMu` (users.go:169, M19). `waiter.awaited` ignoring the level (waiter.go:97, M21). AtomicWrite swallowing a write error (file.go:170, M15). Backoff reset after a stable session (client.go:197, M13). The Swap From label (swap.js:69 shows the To name, and TestChromeSwap and TestChromeSwapOnSecondRouter pass). Removing a little-bar SCROLLERS entry (bigscrollpages.test.mjs:22, where `findIndex` gives -1). The subagent also found: NAK to ACK on a bad frame (client.go:369), frame bounds and errors (frame.go:115, :124, ErrBTC, ErrFraming), dst 65535 (take.go:433) and the ID write-back (file.go:37).
6. **Flaky in CI.** `TestChromeEditorSignOutLeavesEditing` flakes about 15-19% of runs and is still on main today (run 49368999901, push 195068b). `TestChromeSetupFireModeHelp` is new on 12-14. `TestChromeGridPanelScale` uses a performance threshold. The cold Chrome start caused about 40% of all flakes, and it looks fixed since 9b072dc.
7. **Rule gaps.**
   - Six `-short` tests take over 1 s with no `slowTest(t)`: TestAllowlistsMatchSomething 19.1 s, TestDocsUseGlossaryWords 6.7 s, TestIdentifiersUseGlossaryWords 6.0 s, TestSTE 3.2 s, TestUIStringsUseGlossaryWords 2.4 s, TestIconLibraryLimits 1.3 s. Together they are about 39 s, roughly half of the app `-short` time.
   - 22 TestChrome checks never call `b.check()`, which browser-checks.md:146 asks for.
   - TestChrome naming, the leak-check names, UseTestCosts and the web module cap have no violations.

Raw data: CI logs and tables were in the session scratchpad. The mutation scripts were `mutations.py` and `runmut.py`.
