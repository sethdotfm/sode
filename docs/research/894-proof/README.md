# Proof notes for #894 (package moves out of internal/app)

Checked against main at ae34d82 (2026-12-14). No production change. The trial move was done on a scratch worktree and was not pushed. This folder holds its output.

## Files

- `deps.go.txt`: go/types tool. For a set of files, it lists every package-level object, field and method they use from other files of `internal/app` (or, with `REV=1`, who uses them).
- `closure.go.txt`: declaration-level closure. Starts from every declaration in the named files, follows references, and adds all methods of each named type it reaches. It reports whether `App` is reached. With extra arguments, it exports the reached names, cuts them into `internal/<pkg>` and writes type, const and var aliases back into `internal/app`.
- `trial.sh.txt`: the trial driver (reset to origin/main, rename, move, goimports, build).
- `<pkg>-closure.txt`: declarations pulled in from outside the named files (after the rename, so names show capitalized).
- `<pkg>-app-errs.txt`: `go build -gcflags=-e ./internal/app` after the move. In each trial the new package builds clean. Every error left is in `internal/app`.

## Results in short

| Trial | Named files | Decls pulled from other files | Reaches `App` | New package builds | `internal/app` errors |
|---|---|---|---|---|---|
| logstore | history, sentlog, uptime, savelog | 17 (Actor, TieEnd, TieHop, TieAlso, ViaLevel, TieOneOff, apiTieRef, hopHide, ImportSave, importCount, History.Get, Entry.setActor, TieHop.lateFrom, distinct, actorSode) | no | yes | 38 |
| panel | panelstore, panelpagelist, refwalk, storedrefs | 114 (yamlDir, blobDir, panelSetStore, checkpoints, panelart, panelgrid, panelfixed, panelties parts) | no | yes | 263 |
| transfer | importplan, importremap, importrouters, importcheck, exportload, exportschema, filterterms | 249 (the whole panel model, plus importPlanner methods in importrest, importreplace, importbookmarks, exporttielines) | no | yes, after a manual fix to an iota block | 251 |

Every `internal/app` error is one of: an unexported field or method used from `App` code; a method declared in `internal/app` on a moved type (Go forbids this); a generic function that a var alias cannot hold. There are no import cycles when each group moves with its closure. History alone, with no tie types and no `Actor`, is an import cycle.

## Test time (4 CPUs, cold test cache)

- `go test -short ./internal/app`: 44.3 s of tests, 54.7 s wall. Compiling the test binary after a change in `app.go` takes 9.4 s.
- Tests that could move with logstore: 22 tests, 727 lines, 0.2 s. With panel: 5 tests, 222 lines, about 0 s. With transfer: 1 test, 41 lines. The 93 import/export tests (about 4,900 lines) use `App` and the WebSocket (importApp, postApply), so they stay.
- The five docs scans (TestAllowlistsMatchSomething 8.6 s, TestDocsUseGlossaryWords 4.0 s, TestIdentifiersUseGlossaryWords 3.3 s, TestSTE 1.8 s, TestUIStringsUseGlossaryWords 1.3 s) take 19 s, which is 42% of the run. They use nothing from `internal/app`.
