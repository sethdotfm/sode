# Deep review of the whole code, 2026-12-24

[![DISCLOSURE: This was written by an LLM.](https://seth.fm/badges/written-by-ai.svg)](https://seth.fm/blog/ai-policy)

Findings only (sethdotfm/sode#1044). The base is `main` at c2b23bf4, before the other changes of that night. One reviewer read each area, and two more passes read files that the first ones did not reach. A second reviewer then tried to disprove each finding. One finding was wrong and is not here.

**After the review:** the fixes for these findings came to `main` with sethdotfm/sode#1051 and sethdotfm/sode#1067. The text below is as it was on the night of the review.

**Result:** 64 findings: 1 critical, 13 major, 50 minor. **15 security findings are not in this file.** The owner has them in the final message of the session.

Six of the 14 critical and major findings are one kind of bug: with two or more routers, an item loses its router and the page takes the first one (gapsweb-1, -2, -8, -9, web-3, arch-1). With one router, those cannot happen.

"Holds by code read" in a verdict means that nobody ran it. Run it before you fix it.

## Ranked list

Critical: a wrong, lost or doubled route, data loss, or a Protect or Rights breach in normal use. Major: an operator gets a wrong picture or loses work in a likely case. Minor: the rest.

### Critical (1)

| Finding | What goes wrong | Size | Stream |
|---|---|---|---|
| gapsweb-1 | History stacks changes of two routers into one row when the destination number is the same, and its Undo sends the Before source of the other router | S | A |

### Major (13)

| Finding | What goes wrong | Size | Stream |
|---|---|---|---|
| web-3 | Add from History in the Presets dialog stores an entry of another router on the default router | S | A |
| gapsweb-2 | A Group row of another router names the first router's equipment: "Add all as destinations" stages A.11 and A.12 for a take that went to B.11 and B.12 | S | A |
| gapsweb-9 | Copy this browser to My user puts a preset of another router on the first router, takes the router off a filter set, and then deletes the originals from the browser | M | A |
| web-1 | A picked source or destination keeps its old name after the router renames it, and the Confirm asks with the old name | S | B |
| web-2 | An open Confirm does not follow the router: its Currently column, Already there and Protect rows stay as they were at open | M | B |
| panels-1 | A save from a panel editor that holds an old copy overwrites a newer stored copy, with no warning | M | C |
| panels-2 | Buttons panel, Instant mode: a Source press while the last take is not yet answered is staged and never sent | S | C |
| panels-3 | A panel page shows no Offline cover when Sode stops answering with no reset: the old tally stays, with no hint | S | C |
| arch-1 | A paste in the panel editor drops each cell's `router` and a Preset cell's `id` | S | C |
| ties-1 | The REST Undo of a hop entry switches a tie line back with no put-back guard, and docs/api.md tells callers to do it | S | D |
| gapsweb-4 | A tie take whose answer is lost with the Server link says "Not sent", but Sode ran it | S | D |
| logs-1 | When the History file cannot be written, takes go on, each unsaved row shows as `#-1` and replaces the one before, and nothing tells the operator | M | E |
| gapsweb-8 | Manage users, Rights: the Sources and Destinations lists show only the first router, and a limit there takes away every item of the other routers | M | G |

### Minor (50)

| Finding | What goes wrong | Size | Stream |
|---|---|---|---|
| web-10 | A move of a preset to This browser deletes it from Everyone or Me when the browser's storage cannot write, and the note says "Saved for This browser." | S | A |
| gapsweb-5 | /log: the Source and Destination number filters and the CSV downloads use the first router's number offset for rows of every router | S | A |
| gapsweb-6 | A filter set whose Router alone changed does not count as changed | S | A |
| gapsweb-13 | Filters dialog with two or more routers: no place to give a filter its router, so no number or range filter can be made, and Save closes with nothing stored | M | A |
| web-4 | A held Esc goes through two guards: it cancels the Confirm and then clears the boxes and the staged routes, and in Settings it passes the unsaved warning and discards the edits | S | B |
| web-5 | The phone's Confirm sheet stays open through a Lock, with its slider unlocked | S | B |
| web-6 | A name read while a match list is open puts the highlight back on the first match | S | B |
| web-7 | Confirm and keyboard or screen reader: Tab is dead in the desktop Confirm, and the phone sheet takes no focus, has no Esc and names its slider "Slide to take" for every verb | S | B |
| web-8 | Some picks drop the router of an end (two or more routers) | S | B |
| web-9 | Phone, 320 x 640 at Scale 150: the Confirm sheet shows one line of the preview, and the Not saved banner takes most of the screen | S | B |
| web-11 | The Confirm letter does not answer on a keyboard layout with no Latin letters | S | B |
| gapsweb-3 | The Confirm of an Undo names the source with the first router's prefix and name | S | B |
| gapsweb-7 | Restore in the Push dialog has no press guard: the list gets a new first row, so a second press restores another checkpoint | S | C |
| gapsweb-10 | Templates dialog: Delete has no second press and no press guard, so two presses at one place delete two templates | S | C |
| panels-5 | A Session panel under the Lock queues one keepalive each 15 s and sends them all at the next sign-in | S | C |
| panels-6 | An artwork upload or delete, and a Users rename, make every open page of the panel count down and apply a copy that did not change | S | C |
| api-1 | A Push to several panels that fails part way changes the first panels, answers only an error and writes no `panelPush` row | S | C |
| swp08-1 | A Free Protect that waits on two device numbers can block every Protect until a restart | S | D |
| swp08-3 | `protectSend` does not refuse after a router change, as takes do | S | D |
| ties-2 | One take with two sources for one destination level reports both routes connected | S | D |
| ties-3 | A tie line that is edited while a tie take waits for its lock is taken through its old ends | S | D |
| ties-4 | A failed write of protects.json is only in the server log | S | D |
| tests-3 | The put-back Rights rule has three parts that no test holds | S | D |
| tests-4 | `refuseHeld` is tested only when the Protected route is the first route of the tie take | S | D |
| tests-5 | The "Sode holds some levels with device N; free them first" refusal has no test | S | D |
| swp08-2 | An External change to "nothing routed" writes no History entry | S | E |
| gapsweb-11 | Import from file: This browser's presets and filter sets do not get the remap choices that the other categories get | S | E |
| gapsweb-12 | Import from file: "n items were not written" does not say which items or why | S | E |
| gapsweb-14 | The uptime of every router but the first is only in memory: a restart of Sode empties its graph on /log | M | E |
| panels-4 | A Checkpoint set file that does not load is erased by the next set save, and the load says nothing | S | E |
| stores-1 | A damaged index file loads as empty, and the next change writes over it | S | E |
| stores-2 | A v2 config.yaml that loses its `format` line makes the next start move the whole v2 install to `v1/` | S | E |
| stores-3 | Back up everything fails above 512 MiB, and each export is built whole in memory | M | E |
| stores-4 | An export leaves out an image it cannot read and says nothing; the import then refuses that whole panel | S | E |
| stores-5 | Use new on an icon writes the new image before the index, so a failed index write leaves the new image under the old entry | S | E |
| stores-6 | Stores that follow a saved config change have no repair at start | M | E |
| logs-2 | History has no size cap, and three paths get slower with it | M | E |
| logs-3 | A hello built from a History page that was read too early takes a new entry off every open page | S | E |
| logs-4 | Uptime lines of a failed write are dropped, so after a restart the graph shows a wrong state | S | E |
| logs-5 | After Clear History and a restart, History ids start at 0 again, so an id that an API client kept names another take | S | E |
| logs-6 | A Settings saves line over 4 MiB, or a read error, hides every later row at the next start, and ids are given out twice | S | E |
| gaps-1 | A store write that the disk does not answer stops every take: App.mu waits for a store lock that is held across the write | M | E |
| gaps-2 | A source or destination that the router no longer has stays in Sode's lists, also after a restart, while the Broken check says it is gone | S | E |
| users-1 | docs name the wrong Role for `exportSession` | S | F |
| tests-1 | A browser shard that stops on a panic or a timeout goes green, and the checks after the stop never ran | S | F |
| tests-2 | `rc.yml` moves the `rc` tag before the scan and the signature, and it can move it back to an older line | S | F |
| tests-6 | The simulator cannot say "nothing routed", and only its Protect messages have tests | M | F |
| tests-7 | There is no .dockerignore, and the base images are tags, not digests | S | F |
| arch-2 | About 60 "keep in step" pairs between Go and JS, and few have a test that reads both sides | M | F |
| arch-3 | Dead web code: 4 exports with no use, 20 exports that only tests use, 3 CSS classes with no markup | S to M | F |

## Proposed streams for the next run

The streams touch different files, with these exceptions. `web/index.html` is in A and B: keep each change there small. `protectstore.go` is in stores-1 and gaps-1 (E), and `protect.go` is in D. The browser half of logs-1 (`web/history.js`) waits for A.

Start with A and D: they hold the findings that can send or hide a wrong route. G needs an owner decision first: one list of Rights for each router, or one list for all.

| Stream | Name | Findings |
|---|---|---|
| A | Two routers in the browser: History, presets, filters, log | gapsweb-1, gapsweb-2, gapsweb-5, gapsweb-6, gapsweb-9, gapsweb-13, web-3, web-10 |
| B | Main page, Confirm and keyboard | web-1, web-2, web-4, web-5, web-6, web-7, web-8, web-9, web-11, gapsweb-3 |
| C | Panels | panels-1, panels-2, panels-3, panels-5, panels-6, arch-1, api-1, gapsweb-7, gapsweb-10 |
| D | Takes, tie lines and Protect | ties-1, ties-2, ties-3, ties-4, swp08-1, swp08-3, gapsweb-4, tests-3, tests-4, tests-5 |
| E | Stores, logs, import and export on the server | logs-1, logs-2, logs-3, logs-4, logs-5, logs-6, stores-1, stores-2, stores-3, stores-4, stores-5, stores-6, panels-4, gaps-1, gaps-2, gapsweb-11, gapsweb-12, gapsweb-14, swp08-2 |
| F | CI, simulator, dead code and docs | tests-1, tests-2, tests-6, tests-7, arch-2, arch-3, users-1 |
| G | Rights lists for each router | gapsweb-8 |

## Coverage

| Area | Read | Findings |
|---|---|---|
| `internal/swp08` and the take path | To the end | None in the client, the take engine or native fire. Three minor ones in Protect and External |
| Tie lines and `internal/tieplan` | Planner, tie takes, locks, Undo, Put back | None in the planner |
| Users, PINs, locks, Rights, sessions | Policy table, sessions, guests, sharing | One about docs. The rest are security findings |
| REST API, API keys, MCP | Routes, scopes, keys, streams, MCP takes | One minor |
| Stores, config, import, export | Stores, the one Save, import and export | Six minor |
| Panels | Both kinds, the editor's save, monitoring | See the list |
| Web core, main page, keyboard, Confirm | To the end, and run in Chrome | Each take goes through a Confirm and sends what the Confirm drew |
| History, logs, uptime | Stores to the end; pages in part | None in the Communication Log store |
| Tests and CI | Workflows, harness, simulator, 16 broken rules | See the list |
| Architecture | Import graph, locks, dead code | No deadlock: 51 pairs of locks in the short tests, none taken in both orders. No data race in the short tests |

**Not reached:** most of the Grid panel's own modules, the real Tie line picker in Chrome, Manage users in Chrome, an import run in Chrome, `/log` on a phone, most of the Config validation, and the check of docs against the code by sample. There was no accessibility pass but for the Confirm, and no run in Firefox or Safari.

## The findings

Each block has the words of the first reviewer. The Verdict line is from the second reviewer, who tried to disprove it. The severity in the heading is the final one.

### gapsweb-1: History stacks changes of two routers into one row when the destination number is the same, and its Undo sends the Before source of the other router

Critical (first: major). Stream A.

- Where: web/history.js:179-186 (`mergeRuns` with `lane: (r) => r.e.dst` and a key of levels, found and `stackVia`: no router), web/history.js:218-231 (`stackRow` takes `prev` from the oldest entry of the run), web/plans.js:57-80 (`undoItem` reads that `prev` with the router of the newest entry).
- Failure: two routers. Within the stack gap (30 s by default) A.6 and B.6 each change on the same level. History shows one row for B.6, "2 changes". The change on A.6 has no row and no Undo of its own. "Undo 2" puts B.6 on the source number that A.6 had before, not on what B.6 had before.
- Evidence: run in Chrome. Takes `A: src 50 → dst 5, level 1` (prev `[[1,1]]`) and then `B: src 60 → dst 5, level 1` (prev `[[1,2]]`). The row: `#7–#8 … B.2 Bars to B.61 SRC 061 → B.6 DSM4 (2 changes) OK 2 Undo 2`. The Confirm: "Undo 2 changes on Destination B.6 DSM4, back to before 10:34:01? B.2 Bars → B.6 DSM4". After the letter, entry #9 is `{router: B, src: 1, dst: 5, prev: [[1,60]]}`: B.6 is on B.2 (index 1), and it was on B.3 (index 2) before the two changes. A.6 stays on A.51. The new entry #9 also joined the row ("3 changes"). docs/agents/history.md says "changes to one dst"; it has no rule that a number on two routers is one destination.
- Fix: make the lane `${e.router} ${e.dst}` (the lane is a Map key, so a string works). Size S. Touches: web/history.js, web/test (a mergeRuns case with two routers).
- Verdict: holds, run by the finder. Ran the two takes through the page's socket on two simulators, read `S.hist`, the row text and the Confirm, pressed the letter and read the new entry (src 1 on B, not 2). I tried to disprove it with the level sets (A has 17 levels, B has 4): the key uses only the levels of the entry, so they still join.
- Verdict (second reviewer): holds, and critical by the scale for an install with two routers. Own run (temporary Chrome test, two simulators, takes over REST): B.6 was on B.3; after A.6 and then B.6 changed on level 1, the row read `#2–#3 B.2 Bars to B.61 SRC 061 → B.6 DSM4 (2 changes) Undo 2`, the Confirm read `Undo 2 changes on Destination B.6 DSM4, back to before 10:50:40? B.2 Bars → B.6 DSM4 Replacing B.61 SRC 061`, and the result was `Undone B.2 Bars → B.6 DSM4`: tally B dst 5 = src 1, not 2. The Confirm names the route that is sent, but it says this is the state before, which is false, and the row says the same, so an operator who reads it cannot see the error and ends on a wrong route. It needs the same destination number and levels on both routers inside the stack gap; my two setup takes (A.6, then B.6) stacked the same way, so with like-numbered routers this is normal use. One router: not reachable.

### web-3: Add from History in the Presets dialog stores an entry of another router on the default router

Major. Stream A.

- Where: web/presetstore.js:329-337 (`itemsFromEntries` reads `t.src`, `t.dst`, `t.levels` and no `t.router`; its key `src|levels` also joins entries of two routers), web/presetadders.js:87, web/presetstore.js:43 (`saved` then gives each row the default router: `itemRefs(it, routerData('').uid, ...)`).
- Failure: with two routers, choose a History entry "B.2 → B.6" in Presets > Add from History. The preset gets the row "source 2 → destination 6" on Router A. A fire of the preset then asks for (and takes) other equipment than the entry that was chosen. An entry of A with the same source number and levels is joined with it in one row. `ok: canRedo` lets the entry of B be chosen. The destination entry of a tie take also gives its hop source (`src`), not its `origin`.
- Evidence: temporary Node test on the real modules. Entries `{router:'BBBB…', src:1, dst:5, levels:[1]}` and `{router:'AAAA…', src:1, dst:6, levels:[1]}` gave `items: [{"src":1,"dsts":[5,6],"levels":[1]}]` and `stored: [{"src":{"router":"AAAA…","n":1},"dsts":[{"router":"AAAA…","n":5},{"router":"AAAA…","n":6}],"levels":[1]}]`. Also run in Chrome with two simulators (Router A and B added in Settings): a take B.2 Bars → B.6 DSM4, then Presets > New preset > Add routes > From History, that entry, Add 1. The note said "Added 1 entry from History." and the preset's table showed its destination as "A.6 DSM4" (screenshot looked at, not kept).
- Fix: keep `router` in the key and in the item (`{ router: t.router, src, dsts, levels }`, with `origin` and `dstRouter` for a tie take, or leave tie takes out with a note). Size S. Touches: web/presetstore.js, web/test/presets.test.mjs.
- Verdict: holds. Node on the real module: entries of routers BBBB and AAAA with the same source and levels gave one item `{src:1,dsts:[5,6],levels:[1]}` with no router; `saved` (presetstore.js:43) then gives the default router. Only with two or more routers. Chrome run not repeated. docs/agents/presets.md has no rule that History adds are for the first router.

### gapsweb-2: A Group row of another router names the first router's equipment: "Add all as destinations" stages A.11 and A.12 for a take that went to B.11 and B.12

Major. Stream A.

- Where: web/historyrows.js:106-126 (`GROUP.route`: `dsts` is a Map by `e.dst` alone, `dstItem(es[0].dst, es[0].dstName)` and `dstItem(n, name)` have no router; `srcs` is a Set of `e.src` alone), web/desktophistory.js:222-235 (`routeBox` with `all` adds each item).
- Failure: two routers. (a) A take of B.8 to B.11 and B.12 gives the row "B.8 CG3 Key → 2 destinations". A click on "2 destinations" (tip "Add all as destinations") stages A.11 and A.12, other equipment. The staged list shows the A prefix, so a careful operator can see it before Take. (b) One take to A.21 and B.21 (same number) gives the row "A.9 Replay A → A.21 MV 8": one destination, and nothing in the closed row says that B.21 changed too.
- Evidence: run in Chrome. (a) After the click: `STAGED: A.11 TX 2 A.12 Rec A RECEIVING FROM 2 CURRENTLY ON A.11 TX 2 … A.12 REC A …`. (b) Entries `{id 4, router B, src 8, dst 20}` and `{id 5, router A, src 8, dst 20}` in one Group show as `#4–#5 … A.9 Replay A → A.21 MV 8 OK 2 Undo all`.
- Fix: key `dsts` and `srcs` by router and number, and pass `e.router` to `dstItem` (as `TAKE.route` does at historyrows.js:76). Size S. Touches: web/historyrows.js, web/test.
- Verdict: holds, run by the finder. Clicked the chip in Chrome and read the staged list; read the row text of the two-router Group. Not a repeat of web-8: that names `useRowSrc`, `pickSrc`, `nextTake` and `lastChip`.
- Verdict (second reviewer): holds, major. Own run (temporary Chrome test): one REST take B.8 to B.11 and B.12; the row read `B.8 CG3 Key → 2 destinations`; a click on it gave the chips `A.12 Rec A, A.11 TX 2` ("Receiving from 2"). Not critical: nothing is sent, and the chips and the Confirm show the A prefix before Take. Part (b) is from the code only (`dsts` is a Map by `e.dst`): it follows.

### gapsweb-9: Copy this browser to My user puts a preset of another router on the first router, takes the router off a filter set, and then deletes the originals from the browser

Major. Stream A.

- Where: web/browsercopy.js:25-31 (`srcName` and `dstName` read `routerData('')`; `buildExport`), web/exportfmt.js:14-24 (`filterOf` has no `router`), :36-47 (`itemOut` writes `src` and `dsts` as numbers, no `router`, `dstRouter` or `ties`), web/reviewsheet.js:80 (`live` is the first router), :148 and :180 (`saved`, presetstore.js:39-43, gives each item the first router), web/browsercopy.js:16-22 (`clear` removes the moved sets and presets from the browser).
- Failure: two routers. This browser holds the preset "News B" (B.8 → B.11) and the filter set "B only" (Router B, sources 1-10). The user runs Copy this browser to My user. The review says "Numbers and names match this router". Me gets "News B" as A.8 → A.11, with A's names, and "B only" with no router (with two routers its number terms match no entry, and the Filters editor says "Number terms need a router"). Without "keep", the browser's copies are deleted. A fire of the preset then asks for other equipment. A route across routers loses its tie lines the same way.
- Evidence: Node on the real modules (web/test/all.mjs, exportfmt.js, browsercopyrules.js), with the steps of browsercopy.js and reviewsheet.js: `local preset [{"src":7,"dsts":[10],"levels":[1],"router":"bbbb…","srcName":"CAM B8",…}]`, `review says same`, `preset sent to Me [{"src":{"router":"aaaa…","n":7,"name":"CAM A8"},"dsts":[{"router":"aaaa…","n":10,"name":"MON A11"}],"levels":[1]}]`, `filter set sent to Me {"name":"B only","src":"1-10","dst":"","sode":true,"ext":true,"hidden":false}`. Then run in Chrome on the two simulators, signed in as an Administrator: with that preset and set in `localStorage`, Copy this browser to My user, Keep off, Move. After it: `Me presets [{"id":"p1","name":"News B","items":[{"src":{"router":"ee9a…" (Router A),"n":7,…},"dsts":[{"router":"ee9a…","n":10,…}],"levels":[1]}]}]`, `Me filter sets [{"id":"f1","name":"B only","src":"1-10",…}]` (no router), `browser [null,null]`. The sheet said "Numbers and names match this router".
- Fix: a copy inside one Sode needs no match by name: send the stored items as they are (`saved` of the local preset, `normFilter` of the set), and keep the review only for the clashes of names. Size M. Touches: web/browsercopy.js, web/reviewsheet.js, web/exportfmt.js, web/test.
- Verdict: holds, run by the finder. Ran the chain in Node, and the real dialog in Chrome (Move), with a stored This-browser preset and set of Router B. I checked that `buildExport` has no other caller (the file export and import are made by the server and keep routers), so this is only the browser copy.
- Verdict (second reviewer): holds, major. Code read of the whole chain (browsercopy.js `buildExport` with first-router names, exportfmt.js `filterOf` and `itemOut` with no router, reviewsheet.js `live` and presetstore.js `saved` with `routerData('').uid`, `clear`). Own run in Node of `buildExport` with a Router B preset and set: the output has no `router` in either. The dialog itself was not run again by me. It needs a This browser preset or set of a second router; the fire of the moved preset shows the A prefix in its Confirm, so not critical.

### web-1: A picked source or destination keeps its old name after the router renames it, and the Confirm asks with the old name

Major. Stream B.

- Where: web/desktop.js:738 (`on('names')` redraws the lists, never `sel.src`, `sel.dst` or `dsts`), web/desktop.js:607 (`patchPlan(sel.src, allDsts(), levels)`), web/plans.js:794 (the take sends `g.src.n`); the phone the same at web/mobile.js:590 (`M.sel.src`, `M.dsts`).
- Failure: pick source "1 CAM A". The router renames source 1 to "VTR Z" (a name read comes every 60 s by default). The Source box still says "1 CAM A", Take opens "Take Source 1 CAM A to Destination 2 NEW?", and the take sends number 1, which is VTR Z now. The match list of the same box says "1 VTR Z". An item object holds its label from the time of the pick.
- Evidence: run (SIM_NAMES_FILE, name read 10 s). Output: `after rename: src box 1 CAM A` / `confirm: Take Source 1 CAM A to Destination 2 NEW? ... WILL GET 1 CAM A` / `menu now 1 VTR Z`. The same destination was renamed to NEW after it was typed, and that one showed the new name, since it was picked at Enter.
- Fix: on `names` and `hello`, read each pick again with `srcItem(n, '', router)` / `dstItem(...)` and write the box and chips again; a number that is gone clears with a note. Size S. Touches: web/desktop.js, web/mobile.js.
- Verdict: holds. Run again in Chrome on swp08sim (names read 10 s): after the router renamed source 14 to VTR Z the page's names had VTR Z, the Source box still said `14 CAM 2` and the Confirm asked `Take Source 14 CAM 2 to Destination 4 DSM2?`. No doc or ADR makes the picked label a kept copy. Near web-2 (the Confirm shows the same old label) but a different cause: the pick's item object, not the Confirm's one draw.

### web-2: An open Confirm does not follow the router: its Currently column, Already there and Protect rows stay as they were at open

Major. Stream B.

- Where: web/keyconfirm.js:60-88 (`open` draws `summary(plan, { prot })` one time; no listener for `tally`, `names` or `protectedRows`), web/desktop.js:613 (`prot` from `planBlocked` at open), web/mobileconfirm.js:23-31 (the phone sheet the same).
- Failure: operator P opens the Confirm for 3 CG1 Fill to 4 DSM2; it says "Currently 4 CG1 Key". Operator Q takes 9 Replay A to 4 DSM2. P's Confirm still says "Currently 4 CG1 Key", while the page behind it says "Currently on 4 DSM2: 9 Replay A". P confirms and replaces Q's route with a wrong picture of what goes away. A Protect that comes while the Confirm is open is not shown either (the server then refuses, with words).
- Evidence: run, two pages. `q result Success 9 Replay A → 4 DSM2` then `p confirm body after other take: ... 4 DSM2 ... 4 CG1 Key ... 3 CG1 Fill` and `p under (live): CURRENTLY ON 4 DSM2 ... 9 Replay A`.
- Fix: while a Confirm is open, on `tally`, `protectedRows` and `names` draw its body again from the same plan (`planBlocked(plan).prot` again); when a row changed, start the lockout again so the letter cannot be pressed on a picture that just moved. Size M. Touches: web/keyconfirm.js, web/mobileconfirm.js, web/desktop.js.
- Verdict: holds. Run again in Chrome: with the Confirm open on 4 DSM2 (`Currently 4 CG1 Key`), a REST take of source 21 to that destination reached the page's tally (levels 1-4 = 20) and the Confirm still said `4 CG1 Key`. docs/, docs/adr/ and the git log have no decision that a Confirm does not follow the router; web-layout.md only says how the table is built. Not the same cause as web-1.

### panels-1: A save from a panel editor that holds an old copy overwrites a newer stored copy, with no warning

Major. Stream C.

- Where: internal/app/apipanels.go:311-357 (`apiPanelUpdate`, `readPanelUpdate`: `p.Rev = old.Rev`), internal/app/panelstore.go `replaceBody`; web/paneleditor.js:604-625 (`saveNow`), web/editorrules.js:92-117 (`saveBody` sends `{...loaded}`); web/paneleditor.js:725-731 (`recheckEdit` reads the panel but compares only `canEdit`)
- Failure: an editor tab has panel P open. Then P changes elsewhere: a Push or a Checkpoint set, a restore, a second editor tab or a second user (owner and a Trusted user), a Share change on `/panels`, or a Users rename that `followUsers` writes into `share.users`. The first tab saves one small edit. The PUT carries the whole old panel (pages, settings, share, slug, acts, tieLines) and Sode stores it: the other change is gone, the answer is 200 and `rev` moves on. No page says so. If the old copy has another `acts`, the same PUT also makes or removes the API client (`panelClientChange`), and a removed client ends every key of the panel's instances.
- Evidence: temporary test (not committed), a PUT of a copy read at rev 1 after another save: `stale body rev 1, stored rev before it 2: PUT answers 200; name now "Desk", cell n now 1, rev 3` (the other save had set the name "Desk B" and the cell to 7). The body already carries `rev`; nothing compares it.
- Fix: `readPanelUpdate` answers 409 `conflict` when the body has a `rev` that is not the stored one (a body with no `rev` keeps today's behaviour). The editor shows "This panel changed elsewhere" and offers a reload; `recheckEdit` can show it before the save. Size M. Touches: internal/app/apipanels.go, web/paneleditor.js, web/editorrules.js, docs/api.md, openapi.yaml
- Verdict: holds. My test: POST a panel (rev 1), PUT name "Desk B" (rev 2), then PUT the first copy with `rev` 1: 200, rev 3, name "Desk" again. No doc, ADR or commit makes last-save-wins a decision; commit 4ed31831 ("Share: save from the stored panel, so an edit ... is not overwritten") shows the owner treats such an overwrite as a bug. The Settings save has version conflicts (settings-saves.md); the panel save has none.

### panels-2: Buttons panel, Instant mode: a Source press while the last take is not yet answered is staged and never sent

Major. Stream C.

- Where: web/panelmodel.js:140-143 (`pressSourceOne`), :200 and :216-218 (`ready` is false while `busy`, so `startInstant` gives null), :255-259 (`finishTake` keeps the new route); web/panelbuttons.js `onPress` (no send after the answer)
- Failure: Instant mode, destination 10 in view. Press Source 2: the take goes out. Before Sode answers (a slow router, a take that waits for the take lock), press Source 3. The press is staged, nothing is sent, and after the first answer the route stays staged. Source 3 shows the pending mark for good and the router stays on Source 2. An Instant panel has no Take cell to send it; only a second press of Source 3 sends it. The staged route also holds every live update back ("Applies after you take or clear the staged routes").
- Evidence: node script on the model (not committed): `first press sends [{"src":2,"dst":10,"levels":[1]}]`, `second press sends null`, `after the answer: staged [{"dst":10,"src":3,"levels":[1]}] busy false`, `source 3 state pending`. The Grid body ignores a press while busy (gridpanelrun.js `onPress`), so the two types differ.
- Fix: in `send`, after `finish`, an Instant panel with routes still staged and no error calls `startInstant` again (the newest press wins). Or refuse the press while busy with a status line. Size S. Touches: web/panelbuttons.js, web/panelmodel.js, web/test/panelmodel.test.mjs
- Verdict: holds. Node on panelmodel.js, Instant mode: first press sends `[{src:2,dst:10}]`, a second press while busy gives `startInstant` null, and after the answer `staged [{dst:10,src:3}]`, `busy false`, source 3 `pending`; panelbuttons.js `send` does not call `startInstant` again. panels-design.md says only "a new press replaces a failed one"; the comment in `finishTake` shows the press while busy is expected, but no doc says it must stay unsent. Needs a slow answer, so the window is short on a healthy router.

### panels-3: A panel page shows no Offline cover when Sode stops answering with no reset: the old tally stays, with no hint

Major. Stream C.

- Where: web/panelrun.js:262-321 (`poll`: `polling` stays true while a read is out, and a later poll only sets `again`), :365 (`wsclose` only sets `feed.live` false); no call has a time limit (web/sessionkeyrules.js `guardFetch`, web/sessionkey.js `sendRead`, the keyed `fetch` in `makeDoor`)
- Failure: the Sode host freezes, loses power, or a switch or firewall drops the packets, so no connection is closed. The page's socket check (core.js `STALE_MS`, 15 s) sees it, but the panel page does nothing with that. The poll that is out never ends, so `showOffline` never runs and `ready` stays true. The grid keeps the last tally as if it was live. A kiosk shows a wrong source for as long as the browser keeps the request (minutes). A take pressed then stays busy with no answer.
- Evidence: temporary Chrome check (not committed): a Buttons panel is open and drawn, then every request hangs and the socket is closed, then destination DSM1 gets another source on the router. `after +10s`, `+30s`, `+60s` (100 s in all): `{"offlineCoverHidden":true,"mainOffline":false,"shownSource":"CG1 Fill","status":""}`. The router had "Zoom 1" there.
- Fix: give each poll read a time limit (`AbortSignal.timeout`, for example 2 poll periods), so a hung read fails and paints Offline. Also paint Offline when the socket is down and no poll answered for N seconds. Size S. Touches: web/panelrun.js, web/panelrules.js (the rule), a Chrome check
- Verdict: holds. Run again in Chrome on swp08sim: every fetch hangs, the socket closes and cannot reopen, the router moves DSM1 to Zoom 1. At +10 s, +30 s and +50 s the page said `offlineHidden: true`, shown source `CG1 Fill`. panels-design.md says the page goes Offline "when a poll fails with no answer", so a hung read with no Offline is against the doc, not a decision. No read has a time limit (no AbortSignal in panelrun.js).

### arch-1: A paste in the panel editor drops each cell's `router` and a Preset cell's `id`

Major. Stream C.

- Where: web/gridclip.js:33-52 (`CELL_FIELDS`), :55-64 (`cleanCell` keeps only those keys); the Go twin internal/app/mcppanels.go:23-26 (`mcpCellKeys`) has `router` and `id`.
- Failure: Sode has two routers. Copy a Source cell of router B (`{kind:'source', router:'rB', n:5}`) and paste it. The pasted cell has no `router`. With one router the server fills it (panelrefs.go:71 `withRouter(r, n.blank)`). With two or more, `n.blank` is "" (panelrefs.go:15-17) and the comment there says `checkPanel` refuses the request (`blankLayoutRouter`), so the save fails with the API text "Give each item its router, with a uid from GET /api/v1/routers", which names nothing the editor user can do. A Preset cell loses its `id`, so the server finds the preset by name one time (panelrefs.go:132-150): a cell whose stored name is old points at no preset.
- Evidence: run in web/: `readBlock` of a block with those two cells gives `cells:[{"r":1,"c":1,"rs":1,"cs":1,"kind":"source","n":5,"name":"CAM 5"},{"r":1,"c":2,"rs":1,"cs":1,"kind":"preset","scope":"me","name":"News"}]`: no `router`, no `id`. web/test/gridclip.test.mjs has no case with either key. The refusal of the save is read from the code, not run. No open issue names paste.
- Fix: add `router` (string, UID shape) and `id` (string, id shape) to `CELL_FIELDS`, with a test case. Size S. Touches: web/gridclip.js, web/test/gridclip.test.mjs.
- Verdict: holds. Node on gridclip.js: `readBlock` of a block with a Source cell `{router, n:5}` and a Preset cell `{id}` gave cells with no `router` and no `id`. The last step, run: with two routers, a PUT of the panel plus one such pasted cell answers 400 `router_needed` "Sode has two or more routers. Give each item its router, with a uid from GET /api/v1/routers" (and saveBody in editorrules.js sends Buttons cells as they are). So the editor cannot save after a paste until the cells are made again. Only with two or more routers; with one the server fills the router. No doc decision. arch-2 is the same cause seen wider (the untested `mcpCellKeys` / `CELL_FIELDS` pair).

### ties-1: The REST Undo of a hop entry switches a tie line back with no put-back guard, and docs/api.md tells callers to do it

Major. Stream D.

- Where: internal/app/apitake.go:346-357 (`apiHistoryAction`: the `verb == "undo"` block returns `planUndo` before the `e.Tie != ""` refusal at line 360 is reached); docs/api.md:338 ("To undo a Group, call `GET /history/groups/last`, then undo each returned entry"); internal/app/apihistory.go:85 (the last Group keeps hop entries).
- Failure: a tie take A.4 to B.2 through TIE 3 leaves a hop entry (A.4 to A.10, all 17 levels). Another system then routes CAM 9 to A.10 on level 1. `POST /history/{hop}/putback` refuses, as designed ("not sent: TIE 3 now carries CAM 9, not CAM 4, on levels 1"). `POST /history/{hop}/undo` on the same entry answers 200 `ok:true` and sends A.3 to A.10 on all 17 levels: it overwrites CAM 9 and changes every destination on B that takes TIE 3, with no word on them. The design rule is "Undo never switches a tie line back by itself" (tieundo.go head, docs/tielines-design.md Undo), and Put back is "only while the tie line still carries what the take set". A client that follows docs/api.md:338 for the Group of a tie take undoes the hop entry first. The refusal text at apitake.go:361 ("is a hop of a tie take; undo its destination entry, or put the tie line back") shows the intent, but for undo it is dead code. The MCP tool already refuses this case and says why (mcpfire.go:240-242). The put-back Rights (`putBackRights`) are skipped too; the plain Rights of the hop's ends apply, so this is not a Rights breach.
- Evidence: temporary test on `partialTie`, after `fa.seed(10, 8, level 1)`: `putback: 200 {"ok":false,... "error":"not sent: TIE 3 now carries CAM 9, not CAM 4, on levels 1"} connects 0`, then `undo: 200 {"ok":true,"results":[{"id":1,"src":3,"dst":10,"levels":[1..17],"result":"connected","ok":true,"entry":4}]}` and `connects [A 3>10 x17]`.
- Fix: in `apiHistoryAction`, refuse `e.Tie != ""` before the undo block (409 `conflict`, the text is there). Do the same for a page take item with `undo` of a hop entry and no `putBack` (take.go, beside `tieUndoesHold`). Correct docs/api.md:338 and the 409 `conflict` row (line 314). Size S. Touches: internal/app/apitake.go, take.go or tieputback.go, docs/api.md, a test in tieputback_test.go
- Verdict: holds. Run again on `partialTie` after another system put CAM 9 on TIE 3: putback 200 `ok:false` "not sent: TIE 3 now carries CAM 9", 0 connects; undo of the same entry 200 `ok:true`, 17 connects `A 3>10`. `GET /history/groups/last` gives the hop entry (`tie: t1`), so a client that follows docs/api.md:338 calls it. The 409 row of docs/api.md names only Redo and Retry of a hop entry, and mcpfire.go:240 refuses the same case, so no doc makes this a decision. It needs no change by another system: the plain Undo of a hop switches the tie line under every destination that takes it.

### gapsweb-4: A tie take whose answer is lost with the Server link says "Not sent", but Sode ran it

Major. Stream D.

- Where: web/core.js:452-455 (`request` answers `{ ok: false, err: LINK_DOWN }` when the socket closes, the same answer as for a message that was never sent), web/tieflow.js:251-276 (`send` and `answer`: no results and no `tie_line_changed` gives `showResult('error', 'Not sent', …)`, and `noteSent` and `onSent` do not run).
- Failure: the operator confirms a take across routers and the socket drops before `tieTakeResult` comes (Wi-Fi, a proxy, a sleep). The server goes on: the tie line and the destination change. The page says "Not sent: The Server link is down." A take on one router says in that state "Connection lost: Take sent, Result unknown. Check History." (plans.js:842). The operator believes nothing changed and takes again, or leaves a tie line switched. Ctrl+Z (step back) does not know the take either.
- Evidence: run in Chrome on two simulators with TIE 1 (A.100 to B.30). In the page: `tiePlan` for A.4 → B.71, `takeRoute` of the first path, then `request('tieTakeResult', { t: 'tieTake', routes })` and `S.ws.close()` in the same turn. The answer: `{"ok":false,"err":"The Server link is down."}`. After a reload, History has `#10 {router A, src 3, dst 99, tie: a05a…, ok: true}` and `#11 {router B, src 29, dst 70, origin: A.4, ok: true}`, row `#11 … A.4 CG1 Key Via TIE 1 → B.71 MV 58 OK`. The wording of the banner is read from `answer` (the request was made with the page's modules, not with the picker).
- Fix: let `request` tell "never sent" from "sent, no answer" (for example `sent: true` on the answers that `wsclose` gives), and show the plain take's "Take sent, Result unknown. Check History." for a `tieTake`. Size S. Touches: web/core.js, web/tieflow.js. The same answer reaches `tieLines` (settingstielines.js:269, "Not saved: The Server link is down." for a list that can be saved), which is minor.
- Verdict: holds, run by the finder. Ran the request and the close in Chrome, read the answer and then the two History entries after a reload. I tried to disprove it with the server: it does not stop a take when its socket closes (the entries are `ok: true`).
- Verdict (second reviewer): holds, major. Own run (temporary Chrome test, TIE 1 A.100 to B.30): `request('tieTakeResult', { t: 'tieTake', … })` and `S.ws.close()` in one turn answered `{"ok":false,"err":"The Server link is down."}`; the server log had both TAKE lines `result="ok"`, and the tally went from B.71 on src 70 to src 29 and A.100 to src 3. `answer` (tieflow.js:282) shows that answer as "Not sent". The time window is the run of the tie take only (longer with a Protect), so it is not frequent, but the banner then says a false thing about a take. The picker was not driven; the wording is from the code.

### logs-1: When the History file cannot be written, takes go on, each unsaved row shows as `#-1` and replaces the one before, and nothing tells the operator

Major. Stream E.

- Where: internal/app/historypage.go:14-30 (`record`: the error of `hist.Append` goes only to `log.Printf`, and the entry is broadcast all the same); internal/logstore/history.go:219-241 (`Append` sets `e.ID = -1` on an error, line 226); web/history.js:440 (`putEntry` finds a row by id and replaces it)
- Failure: /data is full (History is the one log with no cap, see logs-2) or the write fails for another reason. A take goes to the router and its result is OK. `record` sends the `entry` message with id -1. On every open page the row reads `#-1`. The next take, External or Protect also has id -1, so `putEntry` puts it in the place of the first: History shows one row for all of them. The row's Undo, Redo-by-API and Put back name id -1, which `History.Get` does not have. No banner, no Communication Log row and no count says that History is not saved (the Communication Log has `Lost` for its own failed writes; History has nothing). After a restart all these takes are gone, and so is what the router had before them (Prev), which Undo needs.
- Evidence: temporary test in internal/logstore (a closed file stands in for the write error): `FAILAPPEND err=true id=-1` two times, for two different entries. Then the code path above: `record` does not look at the error before `a.broadcast(recentMsg{T: "entry", E: e})`.
- Fix: keep the entry in memory with a real id when the file write fails (as the no-file mode does), count the failures, and show them: a `server` event row plus a field in the hello or the `entry` message that the main page turns into a banner ("History is not saved: disk full"). Size M. Touches: internal/logstore/history.go, internal/app/historypage.go, internal/app/messages.go, web/history.js, one web status module.
- Verdict: holds. My test in internal/logstore (the file closed under the store): two appends both gave an error and `id=-1`, and `Get(-1)` finds nothing. `record` (historypage.go) only logs the error and broadcasts the entry; web/history.js `putEntry` replaces a row with the same id. docs/agents/history.md has no rule for a failed History write; the code comment "On error e.ID is -1" explains the id, not the silence. Needs a full or failing disk, so the trigger is not common, but the result (no saved History, no Undo, no notice) keeps it major. Same trigger as logs-2 (no cap), separate fix.

### gapsweb-8: Manage users, Rights: the Sources and Destinations lists show only the first router, and a limit there takes away every item of the other routers

Major. Stream G.

- Where: web/rightsrules.js:92-106 (`draftOf`: the text holds only the first router's entries), :127-131 (`rightsOf` writes each typed number with the first router's UID), web/usersrights.js:37, :177-183 (always `routerData('').uid`; the tab has no word about routers). Server rule: internal/config/api.go:81-87 (one list for all routers; a list with no entry of a router allows nothing on it). Levels are stored for each router (`putLevels`), so only Sources and Destinations have this.
- Failure: two routers. An Administrator gives Bo "Sources: Only these 1-10". Bo can now take no source of Router B. The tab does not say so, and it has no place to allow a source of B: the only way back is "All", which also ends the limit on A. The same holds for Destinations, for an API client and for Guest.
- Evidence: Node on the real module. `rightsOf` of a draft with Sources "1-10" for router A gives 10 entries `{n, router: A}`; then `A.5 allowed true | B.5 allowed false | B.150 allowed false`, and the editor shows `{"all":false,"text":"1-10","kept":[]}`. `inRefs` (api.go:81) needs an entry with the same router, as `allowed` (rightsrules.js:19) does.
- Fix: one block of lists for each router in the Rights tab (as the levels are stored), or a router picker over the lists, and a line that says what the other routers have. Size M. Touches: web/rightsrules.js, web/usersrights.js, docs/agents/users-locks.md; with "All" for one router and a list for another, also internal/config/api.go.
- Verdict: holds, run by the finder. Ran `draftOf`, `rightsOf` and `allowed` in Node with the result above. I looked for an owner decision: the comment in rightsrules.js says the lists edit the first router, and no doc or open issue says that a limit on A closes B.
- Verdict (second reviewer): holds, major. Own run in Node on web/rightsrules.js: Sources "1-10" with router A gives 10 entries `{n, router: A}`; `A.5 true, B.5 false, B.150 false`; the draft reads back `{"all":false,"text":"1-10","kept":[]}`. api.go `inRefs` has the same rule. usersrights.js passes only `routerData('').uid` and shows no word about other routers. No doc and no open issue states it as a decision (docs/tielines-design.md says only that a right on A does not allow B). It fails closed, so no Rights breach: a wrong picture for the Administrator and no way to allow B with a limit on A.

### web-10: A move of a preset to This browser deletes it from Everyone or Me when the browser's storage cannot write, and the note says "Saved for This browser."

Minor (first: major). Stream A.

- Where: web/presetstore.js:130-133 (`saveLocalPreset` drops the answer of `writeJSON`, which is false when `localStorage` is full or blocked, web/store.js:22-31), web/presetdialog.js:494-510 (`landed()` runs after it with no check, and for a move calls `removeIn(from, was, finish)`; the comment says "Copy first, remove after: a refused or lost save never loses the preset"). The same dropped answer: web/presetsave.js:190-193 ("Preset saved" banner), web/presetstore.js:146 and :153, web/filterstore.js:107 (This browser filter sets), web/presetorder.js:24, web/pinstore.js:30.
- Failure: storage that cannot write (the quota is full, or the browser blocks site data). Open an Everyone preset, set Save for to This browser, Save. The copy is not written, the preset is then removed from Everyone for every user, and the dialog says "Saved for This browser." The preset is gone. Without the move, a new This browser preset or filter set says saved and is not there after the dialog closes.
- Evidence: run, the real dialog, `Storage.prototype.setItem` made to throw QuotaExceededError before the move. `1 saved for Everyone: Saved for Everyone. || Everyone: ["…Show"] This browser: []` then `2 after the move to This browser: Saved for This browser. || Everyone: [] This browser: []`. A lower severity is fair if a full or blocked storage counts as rare.
- Fix: `saveLocalPreset`, `putLocalPresets`, `saveLocals` return what `writeJSON` gives; the callers stop with "Not saved: this browser's storage is full or blocked." and do not call `landed()` / `done()`. Size S. Touches: web/presetstore.js, web/presetdialog.js, web/presetsave.js, web/filterstore.js, web/filters.js.
- Verdict: overstated (minor). The cause holds: on the real module with a `localStorage` that throws, `saveLocalPreset` returned undefined and stored nothing, and presetdialog.js `saveHere` calls `landed()` right after it, which removes the Everyone copy on a move. But it needs storage that cannot write (full quota or blocked site data), which is not a likely case. The dialog run was not repeated. No doc decision. The false "Saved" note and the lost shared preset make it worth the S fix all the same.

### gapsweb-5: /log: the Source and Destination number filters and the CSV downloads use the first router's number offset for rows of every router

Minor. Stream A.

- Where: web/log.js:79 (`const off = () => routerData('').off`), :89 (`logPasses(e, pageFilter(), off(), …)`), web/logfilter.js:28-29 (`e.dst + off`); the row itself shows the number with its own router's offset (log.js:365 `item(n, name, uid)`, core.js:323). The Download of filtered rows uses the same `passes`.
- Failure: Router A has Number offset 1 and Router B has 0. A row of B shows "B.5". The Destination filter `5` hides it and `6` shows it. The filtered download has the same rows.
- Evidence: Node on the real modules, a row of Router B with `dst: 4` (the page shows B.4 when B has offset 0) and the first router's offset 1: `filter 4 passes false | filter 5 passes true`. `logCSV` (web/logfile.js:64, called with `off: routerData('').off` at logdownload.js:54) writes `destination 5, source 10` for it with `router B`, so both downloads give another number than the page. Not run in Chrome: both simulators had offset 1.
- Fix: pass the offset of the row's router (`routerData(e.router).off`) to `logPasses` and to `logCells`. Size S. Touches: web/log.js, web/logfilter.js, web/logdownload.js, web/logfile.js, web/test/log_filter.json.
- Verdict (second reviewer): holds, minor. Code read: log.js:79 `off` is `routerData('').off`, logfilter.js:27-28 add it to every row. It needs routers with different Number offsets.

### gapsweb-6: A filter set whose Router alone changed does not count as changed

Minor. Stream A.

- Where: web/filterstore.js:77 (`sameFilter` compares the keys of `FILTER_DEFAULT`, which has no `router`), used by `activeSet().edited` (:147), `followGlobal` (:262) and `followProfile` (:284).
- Failure: two routers. An Administrator changes only the Router of an Everyone filter set from A to B. A browser that has this set active does not follow (`sameFilter(s.f, active.base)` is true), so its History still filters with the numbers of A, and the set shows as active and not edited. In the Filters dialog, a change of only the Router of the active set does not mark it edited.
- Evidence: code path only.
- Fix: compare `router` too (`(a.router || '') === (b.router || '')`). Size S. Touches: web/filterstore.js, web/test.
- Verdict (second reviewer): holds, minor. Code read: `FILTER_DEFAULT` (filterstore.js:12) has no `router`, and `sameFilter` compares only its keys. No proof run; gapsweb-13 says the dialog cannot set a router, so the case needs a set from the API or an import.

### gapsweb-13: Filters dialog with two or more routers: no place to give a filter its router, so no number or range filter can be made, and Save closes with nothing stored

Minor. Stream A.

- Where: web/filters.js (no router control; the word "router" is not in the file), web/index.html:908-945 (the dialog), web/filtereditor.js:34-36 (`store` does nothing while `ed.error`), :40 (`filterProblem(ed.text, read().router, S.routers.length)`), :58-70 (the preview always counts the first router's list with the first router's offset). docs/agents/history.md names a router select only for Hidden destinations in History (`cfg-hidden-router`).
- Failure: two routers. In Filters, Sources `1-10` shows both the preview "10 of 200: A.1 Black, A.2 Bars, …" and the error "Number terms need a router." The dialog has no router field. Save closes the dialog and History is not filtered. A set that has a router (from the API or an import) shows the first router's items in the preview, whatever its router is.
- Evidence: run in Chrome as an Administrator on two simulators. The controls of the dialog: Filter set, Name, Save for, Save as…, Delete, the three kinds, Visual, Code, Add rule, Clear all, Cancel, Save. After `1-10` in Sources: `SRC BOX: SOURCES 10 of 200: A.1 Black, A.2 Bars, A.3 CG1 Fill, A.4 CG1 Key, … Number terms need a router.` After Save: `stored filter: null | dialog open: false`.
- Fix: a Router select in the Filters dialog with two or more routers (as `cfg-hidden-router`), the preview from that router's list, and Save disabled with a why tip while a side has an error. Size M. Touches: web/index.html, web/filters.js, web/filtereditor.js, docs/agents/history.md. This also gives gapsweb-6 its case.
- Verdict (second reviewer): holds, minor. Code read: web/filters.js has no word "router"; filtereditor.js:36 does not store while `ed.error`, and :40 gives the error with two routers. The run in Chrome is the finder's.

### web-4: A held Esc goes through two guards: it cancels the Confirm and then clears the boxes and the staged routes, and in Settings it passes the unsaved warning and discards the edits

Minor. Stream B.

- Where: web/keyconfirm.js:103 (Esc closes before the `e.repeat` check on :104), web/desktopkeys.js:174-180 (Esc in a box clears, no `e.repeat` check), web/settings.js:200-205 with `exitSettings` :44 (`guardNext()` stops only a click, not the next keydown).
- Failure: (a) the Confirm is open over source, two destinations and levels "1-2". Esc held past the key repeat delay: the first keydown closes the Confirm and focus goes to Levels; the first repeat runs `clearEverything()`. All boxes and all staged routes are gone. docs/agents/web-layout.md says "An open Confirm ... takes Esc first, and Esc only closes it". (b) Settings with an unsaved edit: the first keydown shows "Unsaved changes", the first repeat leaves and discards them.
- Evidence: run, with a keydown that has `autoRepeat`. (a) `after Esc down {"src":"3 CG1 Fill","dst":"6 DSM4","lvl":"1-2","chips":"5 DSM3","confirm":false}` then `after 1 repeat {"src":"","dst":"","lvl":"","chips":""}`. (b) `Esc down {"view":"settings","unsaved":true,"val":"900"}` then `Esc repeat {"view":"","unsaved":false}`; reopened, the field was 500 again. Code only: the Presets dialog's close (web/presetdialog.js:596, through `trapDialog` in web/dialogkeys.js:117) warns one time and discards on the next Esc in the same way. The Home key does check `e.repeat` (web/homekey.js:26).
- Fix: ignore `e.repeat` for Escape in desktopkeys.js, settings.js and the phone's handlers (a new press is needed for each step). Size S. Touches: web/desktopkeys.js, web/settings.js, web/keyconfirm.js, web/dialogkeys.js.
- Verdict: holds (code read, not run). keyconfirm.js `key` closes on Escape before the `e.repeat` test, and desktopkeys.js clears on Escape with no `e.repeat` test. web-layout.md says Esc only closes the Confirm, so this is no decision.

### web-5: The phone's Confirm sheet stays open through a Lock, with its slider unlocked

Minor. Stream B.

- Where: web/mobileconfirm.js (no `on('locking')`, and the sheet is no `trapDialog`); compare web/keyconfirm.js:16 (`on('locking', () => shown?.close())`) and web/lock.js:413-417 (`closeModals`).
- Failure: on the phone layout a person opens the Confirm sheet and leaves it. The Lock goes up (idle time, or the Lock button). When the Lock goes away, also for another user who signs in, the old sheet is still there and its lockout is long over: one slide sends the first person's take. The desktop closes its Confirm on a Lock for this reason. The server still checks the Rights of the user who slides, so this is no Rights breach.
- Evidence: run on the phone layout, with what `closeModals` does (`emit('locking')`, `closeShown()`) called from the page: `sheet open after locking: true, slide locked: false`; then ArrowRight on the slider: `Success / 3 CG1 Fill → 7 DSM5 (levels 1–4)`. The real Lock screen was not run (no users in this setup).
- Fix: `on('locking', closeSheet)` in mobileConfirm. Size S. Touches: web/mobileconfirm.js.
- Verdict: holds (code read, not run). mobileconfirm.js has no `locking` listener and is no trapDialog, so `closeModals` (lock.js) does not reach the sheet. The server checks the Rights of the user who slides, so minor is right.

### web-6: A name read while a match list is open puts the highlight back on the first match

Minor. Stream B.

- Where: web/desktop.js:738-745 (`showList(k, ..., true)`), :670-674 (`showList` calls `b.cb.refresh()` for typed text), web/widgets.js:236-241 (`refresh` shows from `items.start || 0`); the phone: web/mobile.js:591 (`matches.refresh()`).
- Failure: type "cam" in Source, press ↓ two times to "14 CAM 2". A `names` message comes (any name of the router changed). The highlight is on "1 CAM A" again; Enter picks CAM A. The Confirm names it, but the operator's place in the list is lost under the hand.
- Evidence: run. `highlight before names: 14 CAM 2`, `highlight after names: 1 CAM A`.
- Fix: in the typed case, find the old `current()` in the new matches and keep it (`show(items, indexOf same n and router, ...)`). Size S. Touches: web/widgets.js, web/desktop.js, web/mobile.js.
- Verdict: holds (code read). widgets.js `refresh` shows from `items.start || 0` each time. Minor.

### web-7: Confirm and keyboard or screen reader: Tab is dead in the desktop Confirm, and the phone sheet takes no focus, has no Esc and names its slider "Slide to take" for every verb

Minor. Stream B.

- Where: web/keyconfirm.js:98-100 (`key` calls `preventDefault` for every key, Tab too), web/mobileconfirm.js:23-31 (sets the visible label only; `aria-label="Slide to take"` in web/index.html:1063 never changes; no focus move, no key handler for Esc), web/mobile.js:201 (`inputs.lvl.blur()` before the sheet).
- Failure: (a) desktop: with the Confirm open, Tab and Shift+Tab do nothing, so Cancel and Take cannot get focus; the dialog has no `aria-describedby`, so a screen reader says "Confirm take" and not the question or the letter. (b) phone: after Go the focus is on `body`, behind an `aria-modal` dialog; Esc does not close the sheet; for an Undo, a Protect or a Free Protect the slider's name is still "Slide to take".
- Evidence: run. (a) `after Tab active: confirm-dialog`, `after Shift+Tab active: confirm-dialog`. (b) `focus after sheet opens: BODY#`, `sheet open after Esc: true`; (b, name) code only.
- Fix: let Tab through in `key` (the dialog's two buttons; trap as trapDialog does) and add `aria-describedby="confirm-body"`; in showSheet focus the slider, set its `aria-label` from `planVerb`, close on Esc. Size S. Touches: web/keyconfirm.js, web/mobileconfirm.js, web/index.html.
- Verdict: holds (code read, not run). keyconfirm.js `key` calls preventDefault for every key, Tab too; mobileconfirm.js has no focus move and no Escape handler.

### web-8: Some picks drop the router of an end (two or more routers)

Minor. Stream B.

- Where: web/desktophistory.js:251-253 (`useRowSrc(n)` → `srcItem(n)`, used by `stackFrom` :119 and `stackSteps` :149, while :153 passes `e.router`), web/mobile.js:296-300 (`pickSrc(n)` → `srcItem(n)`), web/plans.js:692-694 (`nextTake` takes the next destination from the list of the source's router), web/plans.js:758-759 (`lastChip` compares `n` only).
- Failure: (a) in the Changes steps of an entry of Router B, "Use as source" on source 5 fills Source with A.5, other equipment with the same number. (b) After a take across routers (source on A, destinations on B), the Next destination chip is the next number of A's list. (c) With B.5 in the Source box and Last = A.5, the Last source chip is disabled with "Nothing to fill now".
- Evidence: (c) run with two simulators: after a take B.2 → B.6, with "A.2 Bars" in the Source box, `Last source chip: Last (disabled) tip=Last source (Ctrl+s). Nothing to fill now.` (a) and (b) code only. The Source box shows the prefix, so (a) can be seen before Take.
- Fix: pass the router with the number (`onPickSrc(src, uid)` in widgets.js `stackSteps`, as `currentlyNodes` does), use `routerOfItem(t.dsts[0])` in `nextTake`, compare with `sameEnd`. Size S. Touches: web/widgets.js, web/desktophistory.js, web/mobile.js, web/plans.js.
- Verdict: holds for (a) and (c) by code (`useRowSrc(n)` → `srcItem(n)` with no router; `lastChip` compares `n` only); (b) not checked. Two or more routers only. Same family as web-3 (an end loses its router), not one fix.

### web-9: Phone, 320 x 640 at Scale 150: the Confirm sheet shows one line of the preview, and the Not saved banner takes most of the screen

Minor. Stream B.

- Where: web/mobile.css (the sheet body and `.sode-m__sheet`), web/notsaved.js with the banner markup web/index.html:827.
- Failure: at the size that AGENTS.md names (Scale 150 on 320 px), the sheet's preview table is a box about one row high with a small native scroll bar: the destination and its level row show, and Currently and Will get are under the fold of that box. Nothing is cut off for good, but the facts to read before the slide are the ones not in view. On the same screen the "Not saved: SODE_CONFIG is not set" banner wraps one word to a line beside its button and covers about two thirds of the screen (only when Sode runs without SODE_CONFIG).
- Evidence: run, screenshots looked at (not kept): sheet body shows "7 DSM5" and the four level marks only; root font 24 px, no sideways overflow (`320 vs 320`).
- Fix: let the sheet body take the free height (the sheet at the full visual viewport on a small screen) and put the banner's button under its text on the phone. Size S. Touches: web/mobile.css, web/bar.css or the banner's CSS.
- Verdict: not checked: no run at 320 px at Scale 150 in my time. Take it as unproven until someone looks at the screen.

### web-11: The Confirm letter does not answer on a keyboard layout with no Latin letters

Minor. Stream B.

- Where: web/keyconfirm.js:109 (`e.key.toLowerCase() === cur.key`), web/confirmbox.js:49 (the same test). keys.js reads letters by `e.code` for other keys (`chord`).
- Failure: with a Russian, Greek, Hebrew or Arabic layout active, the key under the shown letter sends another `e.key`, so the Confirm stays open and says nothing. The operator must click, change the layout, or turn on Enter.
- Evidence: run. Letter V: a keydown with `code: 'KeyV'` and a Cyrillic `key` left `confirm still open = true`, no result; the Latin key then gave `Success`.
- Fix: accept the letter by `e.key`, or by `e.code === 'Key' + letter` when `e.key` is not a Latin letter. Size S. Touches: web/keyconfirm.js, web/confirmbox.js.
- Verdict: holds (code read). keyconfirm.js compares `e.key.toLowerCase()` with the letter, so a layout with no Latin letters cannot answer. Minor; Enter (optional) and a click still work.

### gapsweb-3: The Confirm of an Undo names the source with the first router's prefix and name

Minor. Stream B.

- Where: web/plans.js:411 (`srcItem(plan.at.src, plan.at.srcName)`), :418 (`srcItem(i.undo.src, i.undo.srcName)`, and `uniq` by `n` alone).
- Failure: two routers. Undo of the entry "B.41 SRC 041 → B.61 MV 48" asks "Undo the take of A.41 SRC 041 to Destination B.61 MV 48?". With real routers the name is that of A's source 41 too. The preview under the question is right.
- Evidence: run in Chrome: `CONFIRM1: Confirm undo Undo the take of A.41 SRC 041 to Destination B.61 MV 48? … B.61 SRC 061 → B.61 MV 48 REPLACING … B.41 SRC 041`.
- Fix: pass `i.undo.router` (and `plan.at.router`), and the origin of a tie take. Size S. Touches: web/plans.js.
- Verdict (second reviewer): holds, minor. Code read: plans.js:411 and :418 call `srcItem` with no router, and `uniq` keys on `n` alone. The preview line under the question uses the router, so no wrong route.

### gapsweb-7: Restore in the Push dialog has no press guard: the list gets a new first row, so a second press restores another checkpoint

Minor. Stream C.

- Where: web/panelpush.js:285-299 (the click on `[data-cp]` runs the restore with no `guardNext`, then `loadCps` draws the list again with the new checkpoint in it), against the rule in AGENTS.md ("So does a Remove whose next row comes under the pointer").
- Failure: a double press on Restore. The first press restores checkpoint X and keeps what it replaced as a new checkpoint. The list is drawn again and another Restore button is at the same place. The second press restores that one. Each press also uses one of the 10 checkpoints of the panel. The note says only "Restored <panel>. Checkpoint kept."
- Evidence: run in Chrome as an Administrator: two panels, two pushes, then the Restore tab with 2 checkpoints. Two mouse presses 300 ms apart at the place of the first Restore gave 4 checkpoints, the two new ones both "before restore": the second press restored the checkpoint that the first press had just made, so the first restore was put back with no word, and 2 of the panel's 10 checkpoints were used.
- Fix: `guardNext(e)` at the press, as Delete set has. Size S. Touches: web/panelpush.js, a `TestChromeButtonsStayInPlace` case.
- Verdict (second reviewer): holds, minor. Code read: the Restore click (panelpush.js:288-299) has no `guardNext`, and Delete set at :257 has it. Not run again by me.

### gapsweb-10: Templates dialog: Delete has no second press and no press guard, so two presses at one place delete two templates

Minor. Stream C.

- Where: web/editortemplates.js:101-109 (the Delete button, `bl-btn--ghost`, calls `remove(t)` at the first press), :120-133 (`remove` then draws the list again, so the next template's Delete is at the same place). AGENTS.md, Buttons stay in place: "So does a Remove whose next row comes under the pointer".
- Failure: a double press (or a press, then a second one because nothing seemed to happen) on Delete of the first template. Both the first and the second template are deleted, also templates of Everyone. A template delete cannot be undone, and the button does not have the look of such an action (`bl-btn--danger`).
- Evidence: run in Chrome in the panel editor as an Administrator. Saved T1, T2, T3. Two mouse presses 250 ms apart at the place of T1's Delete: `after two presses 250 ms apart at one place T3 | note: Deleted T2.`
- Fix: "Press again to delete" with `guardNext(e)`, as Delete set in the Push dialog has (panelpush.js:255-259), or at least `guardNext`. Size S. Touches: web/editortemplates.js, a `TestChromeButtonsStayInPlace` case.
- Verdict (second reviewer): holds, minor. Code read: `del` calls `remove(t)` at the first press (editortemplates.js:106-109), with no second press and no `guardNext`; the list is drawn again after the delete. Not run again by me.

### panels-5: A Session panel under the Lock queues one keepalive each 15 s and sends them all at the next sign-in

Minor. Stream C.

- Where: web/panelkeepalive.js:95-96 and :111-112 (`beat` on a plain `setInterval`), web/sessionkey.js:104 (`keyReady` puts each call in `waiting`) and :141-146 (`sessionFetch` waits unless `noWait`; only a GET is stopped when the key drops)
- Failure: a panel page that acts as the signed-in user is under the Lock, or signed out, for hours (a kiosk at night). Each keepalive POST waits for the next key and none is dropped. At the sign-in all of them go out at once: 240 for each hour. After 2.5 hours that is more than the default API rate limit (600 a minute for one key), so Sode answers 429 and `guardFetch` then holds every call of the page, a take too, until Retry-After has passed. The memory of the waiting calls also grows until then.
- Evidence: temporary Chrome check (not committed) with the 15 s interval run 100 times faster: `keepalives that reached Sode in 20 s under the Lock: 0; in the 3 s after the PIN: 161`. The 429 step is from the code (config.DefaultRateLimit, sessionkeyrules.js `guardFetch`), not run.
- Fix: send the keepalive with `noWait`, or skip a beat while the last one is not answered. Size S. Touches: web/panelkeepalive.js
- Verdict: holds as a code path (`beat` on a plain interval, `sessionFetch` waits for a key unless `noWait`); not run. The 429 step is unproven. Minor.

### panels-6: An artwork upload or delete, and a Users rename, make every open page of the panel count down and apply a copy that did not change

Minor. Stream C.

- Where: internal/app/panelart.go `addArt`, `delArt`, `putArtAs` and internal/app/panelstore.go `followUsers`, `moveOwners` (each goes through `writeLocked`, which moves `Rev`); web/panelupdate.js `revOf`, web/panellive.js `check`
- Failure: a person uploads one image in the editor and has not saved. `rev` moves, so each open page of that panel shows "Applies in 10 s" and then builds the panel again. On a Buttons panel `apply` makes a new state: the Results and the first press of a double-press guard go. With routes staged, the banner stays until the operator takes or clears. A rename of a user in a panel's `share.users` does the same to every page of that panel.
- Evidence: the code path. `revOf` compares only `rev` and `artDefaults`; the page draws nothing from `art`, `owner` or `share`.
- Fix: keep `Rev` for writes that change only `Art`, `Owner` or `Share.Users` (a `writeQuietLocked`), or let the page compare a layout hash. Size S. Touches: internal/app/panelstore.go, internal/app/panelart.go
- Verdict: holds (code read): `revOf` compares `rev` and `artDefaults` only, and art writes go through `writeLocked`. Minor; panels-design.md says `writeLocked` moves `rev` on every stored change, so the countdown is by design and only the needless apply is the finding.

### api-1: A Push to several panels that fails part way changes the first panels, answers only an error and writes no `panelPush` row

Minor. Stream C.

- Where: internal/app/apipush.go:113-124 (`apiPanelPush`), and the same shape at internal/app/apipush.go:385-396 (`apiSetPush`)
- Failure: `POST /panels/{id}/push` with `targets: [A, B]`. A is pushed (artwork copied, layout replaced, checkpoint made). Then `pushLayout` for B gives an error: B was deleted after the `editable` check (`errNoPanel`, panelpush.go:127), the layout does not pass `validatePanel` on B (panelpush.go:134), or the disk write fails (panelpush.go:154, 158). The handler returns at once through `failStore`. The caller gets one error body with no `pushed` list, so it cannot know that A changed. The `apiEvent(... "panelPush" ...)` line comes after the loop, so the Communication Log has no row for the change to A. A checkpoint set Push does the same with `applyLayout` and `panelSetPush`.
- Evidence: the code path. The loop at apipush.go:115-123 has `failStore(w, err, panelSaveFail); return` inside it, `done` is dropped, and line 124 (the only `panelPush` row) is not reached. Not run: read only.
- Fix: on an error, write the `panelPush` row for the panels in `done` and put `pushed` (and the failed panel) in the error body, or answer 200 with `pushed` and `skipped` as `apiSetPush` already does for a panel that is gone. Size S. Touches: internal/app/apipush.go, docs/api.md, internal/app/openapi.yaml
- Verdict: holds, from the code only. The `return` after `failStore` is inside both loops (apipush.go:115-123 and 386-392), `done` is dropped and the `panelPush` or `panelSetPush` row comes after the loop. The targets are checked before the loop, so it needs a panel that goes, or a write that fails, between the check and the loop.

### swp08-1: A Free Protect that waits on two device numbers can block every Protect until a restart

Minor. Stream D.

- Where: internal/app/protect.go:118-124 (`protectSend`, the wait loop)
- Failure: `deadline := time.After(u.routeTimeout)` is one channel that gives one value, but the loop selects on it one time for each `protWait`. `clearOne` (protect.go:497-512) makes one wait for each device number: the number the router reports for Sode's own levels, and `rec.Device` for the record's levels that the router does not report. With two device numbers and no 0x8F for either (a silent or dropped link, or a router that does not answer a clear of a level it does not hold), the first wait takes the one timeout value and the second wait blocks for ever. `protectSend` runs under `protMu`, so every later Protect, Free Protect, Free Sode's Protects and tie-take Protect blocks too. The page message never calls `m.finish()`, so shutdown waits its whole drain limit. The page gets no result.
- Evidence: a temporary test (not kept): `protectApp`; the router reports dst 4 level 1 held by device 126 (Sode's number) and does not answer its clear; the record of dst 4 is `{Device: 50, Levels: [2]}`; an Administrator calls `protectClear`. Output: `protectClear still blocked after 5s (routeTimeout is 40ms); protMu is held`. With one device number the same call returns after routeTimeout. The state needs a record whose device differs from the device on the router's levels (the number changed in Settings after a set that left levels, and another system holds a level with the new number), so it is rare; the result is not.
- Fix: make one timer and read it without using it up: `t := time.NewTimer(u.routeTimeout)`, and after the first timeout stop waiting (`break` out of the loop), or wait on a `context.WithTimeout` `Done()`. Size S. Touches: internal/app/protect.go, protect_test.go
- Verdict: holds (minor is right). The one `time.After` value is read in a loop over one `protWait` for each device number (protect.go:118-124), so a second open wait never ends and `protMu` stays held until a restart. The precondition is two things at once: a record whose `Device` differs from the device the router reports on other levels of the same destination, and no 0x8F for either number. A healthy router answers the first, and then the second wait takes the timeout. Rare state, heavy result, fix S: do it, but not above minor.

### swp08-3: `protectSend` does not refuse after a router change, as takes do

Minor. Stream D.

- Where: internal/app/protect.go:107-113 (`u.sendMsg` direct, no `u.ext` check; compare `sendTracked`, take.go:496-507)
- Failure: an address change of the router (reconnectMu) during a Protect or Free Protect. Takes in flight are cut and their later sends are refused ("the router changed"). The Protect's remaining 0x8C or 0x8E messages are not: once the new link is up inside the same call (many levels, or a rollback after routeTimeout), they go to the new router, and the record and History entry name levels of the old one. The window is small, since Send refuses while the link is not up.
- Evidence: code path only; not run.
- Fix: capture `u.ext` at the start of `protectSend` and send through `sendTracked`. Size S. Touches: internal/app/protect.go
- Verdict: holds (minor), from the code only. `protectSend` calls `u.sendMsg` with no `u.ext` check, and `reconnectMu` swaps `u.ext` and the state. The first sends go out in one tight loop, so only the rollback after routeTimeout can reach a new router that came up in that time. Not shown in a run.

### ties-2: One take with two sources for one destination level reports both routes connected

Minor (first: major). Stream D.

- Where: internal/app/tietake.go:106-196 (`planTieTake`: the two conflict loops at 175-194 guard only the upstream ends of tie lines, not the destination asked for); the plain path has no guard either (internal/app/apitake.go, `POST /takes` with `routes`; take.go `takeAllowed`).
- Failure: `POST /takes` with route 1 A.4 to B.2 level 1 through TIE 3 and route 2 A.6 to B.2 level 1 through TIE 4 (a second tie line A.11 to B.6). Sode sends both hops (34 connects on A), then `B 6>2` and `B 5>2` in one wave. The answer is 200 `ok:true` and both results are `connected` with their own entry. B.2 has one source (B.5 in the run), so one result and one History entry are false, and TIE 4 was switched for a route that is not there. The same body on one router (`7>21` and `8>21`, level 1) also gives two `connected`.
- Evidence: temporary test: `tie: 200 {"ok":true,"results":[{"id":1,"src":4,"dst":2,...,"result":"connected","ok":true,"entry":3,...},{"id":2,"src":6,"dst":2,...,"result":"connected","ok":true,"entry":2,...}]}`, `connects [... B 6>2 B 5>2]`, `B.2 now 5`. Plain: `{"ok":true,"results":[{"id":1,"src":7,"dst":21,...,"result":"connected","ok":true,"entry":4},{"id":2,"src":8,"dst":21,...,"result":"connected","ok":true,"entry":5}]}`. No doc names this as a decision. The fake router confirms every connect, as a real router does; which source wins there depends on the send order.
- Fix: refuse a take (400 `bad_request`, or 409 `conflict` as the tie guards do) when two of its routes name the same router, destination and level with different sources; one check for the plain plan and for `planTieTake` (the last step of each route). Size S. Touches: internal/app/apitake.go (or apiplan.go), tietake.go, take.go for the page path, tests
- Verdict: overstated (minor). The failure is true: run again on one router, `POST /takes` with 7>21 and 8>21 on level 1 gives two `connected` and two OK entries, and the page message `take` with the same two routes does too. But only a request that names two sources for one destination level gets there. A preset cannot (`presetConflict`, config/presets.go:235 refuses it for this reason), and I found no page path that stages it. So it is a missing refusal of a bad request, not a likely case. The tie form costs more (a second tie line is switched for nothing), so fix both in one check.

### ties-3: A tie line that is edited while a tie take waits for its lock is taken through its old ends

Minor. Stream D.

- Where: internal/app/tietake.go:204 (`t.again` keeps the `rt` from before the lock); internal/app/tielock.go:98-121 (`tieTakeBegin` passes the same `rt` to `readTieLines`, `tieChanged` and `again`); internal/app/tielines.go:24 (`SaveTieLines` takes no tie lock).
- Failure: a plain take to A.10 holds the lock of TIE 3. A tie take A.4 to B.2 through TIE 3 waits for it. An Administrator saves TIE 3 with its upstream end moved to A.12. The lock opens. The stale check and the second plan read the settings from before the wait, so Sode sends the hop to A.10 (no tie line now) and `B 5>2`. The answer is 200 `connected` for source A.4 and the entries name TIE 3, but B.2 gets what A.12 carries (A.6 in the run), and A.10 was switched for nothing. The window is the lock wait (up to the deadline of the take in front), so it is rare.
- Evidence: temporary test with `gateConnects`: `tie line now {Router:… N:12}`, `tie: 200 {"ok":true,"results":[{"id":1,"src":4,"dst":2,...,"result":"connected","ok":true,...,"hops":[{...,"src":4,"dst":10,...,"tie":"t1",...}]}]}`, `connects after: [A 4>10 x17, B 5>2]`, `Via of B.2 now: origin {A 6} via [t1]`.
- Fix: after the locks, `tieTakeBegin` takes `a.r()` again and uses it for `readTieLines`, `tieChanged` and the second plan (`again` gets the runtime as a parameter). A tie line that is gone or moved then gives 400 or 409 `tie_line_changed`. Size S. Touches: internal/app/tielock.go, tietake.go, tieretry.go (its `again` wrapper)
- Verdict: holds (minor), from the code only. `tieTakeBegin` and `t.again` use the `rt` from before the lock wait, and `SaveTieLines` takes `cfgMu`, not a tie lock. The window is one lock wait and needs a tie line edit in it. Not run again.

### ties-4: A failed write of protects.json is only in the server log

Minor. Stream D.

- Where: internal/app/protect.go:639-643 (`protectDone`: `log.Printf` on the error of `protects.put`); internal/app/protectstore.go:106-116 (`put` changes memory, then writes).
- Failure: the disk is full or /data is read-only when a user sets a Protect. The router holds the Protect, the History entry is OK and the page shows the user as the holder, from memory. Nobody is told that the record is not on disk. After the next restart the record is gone: the Protect shows as Sode's with no holder, and the user who set it cannot free it (`protectClear` needs the record's user or client, else an Administrator). A Free Protect whose write fails comes back after a restart as a record of a Protect that is gone.
- Evidence: code path only; not run.
- Fix: put the write error in the result of the Protect (the entry's `Err` note or the `notSaved` flag that messages.go already has for the page), and in the Communication Log. Size S. Touches: internal/app/protect.go, protectserve.go, a test
- Verdict: holds. `protectDone` only logs the error of `protects.put`, and `put` changes memory before the write, so the page shows a holder that is not on disk. From the code only.

### tests-3: The put-back Rights rule has three parts that no test holds

Minor (first: major). Stream D.

- Where: internal/app/tieputback.go:71-73 (tested by internal/app/tieputback_test.go:120-149, 152-200)
- Failure: `putBackRights` asks for three things on each destination entry: the caller sees the entry, has the source of the typed origin, and has the typed destination. Each of the three can be deleted alone and every non-browser test passes. So a later change that drops one lets a caller with Rights on only one end (or with a History view that hides the entry) switch a tie line back, and CI says nothing. No browser check covers it: `grep -l 'PutBack\|putback\|Put back' internal/app/*_browser_test.go` is empty, and the text "put back is outside your rights" is in no test.
- Evidence: three breaks, each alone, `go test -count=1 -skip '^TestChrome' ./internal/app`:
  - line 73 `|| !rt.AllowsDst(...)` deleted: `exit 0 fails: []`
  - line 72 `!rt.AllowsSource(...)` made `false`: `exit 0 fails: []`
  - line 71 `!seen` made `!seen && false`: `exit 0 fails: []`
  The reason: every refusal case in the tests uses `Rights{Sources: &[]Ref{}, Dsts: &[]Ref{}}`, so the other end always refuses. (The Use tie lines part is held: its break fails `TestPutBackNeedsRightsOnTypedEnds`.)
- Fix: in `TestPutBackNeedsRightsOnTypedEnds` add three cases: the typed source only, the typed destination only, and both ends with a History view that hides the destination entry. Size S. Touches: internal/app/tieputback_test.go
- Verdict: holds, overstated (minor). Run again: each of the three breaks alone, `go test -count=1 -skip '^TestChrome' ./internal/app` gives exit 0 with no failed test. The code is right today, so this is a missing test, not a wrong picture for an operator.

### tests-4: `refuseHeld` is tested only when the Protected route is the first route of the tie take

Minor. Stream D.

- Where: internal/app/tietake.go:313-331 (tests: internal/app/tiehop_test.go:42, :82)
- Failure: the rule is "the Protect check on every hop of each route, before Sode sends anything". With the check limited to route index 0 (`len(held) > 0 && i == 0`), every non-browser test passes. A tie take whose second route has a Protected hop or destination would then send that route's earlier hops first, and CI would not see it. (The usual guard at send still refuses the Protected step itself, so this is a wrong order and a moved tie line, not a Protect breach.)
- Evidence: `M7 tie step protect only first route => exit 0 fails: []`
- Fix: one test with two routes across routers, the second with a Protected destination: no connect is sent for it. Size S. Touches: internal/app/tiehop_test.go
- Verdict: holds. Run again (this break and the one of tests-5 together): exit 0, no failed test.

### tests-5: The "Sode holds some levels with device N; free them first" refusal has no test

Minor. Stream D.

- Where: internal/app/protect.go:424-426
- Failure: after the owner changes Sode's device number, a destination with a Protect from the old number must refuse a new Protect, since the new one would hold levels with two device numbers. With the branch made dead (`&& false`), every non-browser test passes. This is the state that swp08-1 (a Free Protect that waits on two device numbers) starts from.
- Evidence: `N4 setCheck allows other device rec => exit 0 fails: []`
- Fix: one test: Protect some levels, change `ProtectDevice`, Protect again, expect 409 `protected` and no 0x8C sent. Size S. Touches: internal/app/protect_test.go
- Verdict: holds. Run again (together with the break of tests-4): exit 0, no failed test.

### swp08-2: An External change to "nothing routed" writes no History entry

Minor. Stream E.

- Where: internal/app/ext_burst.go:83 (`burst.entries`: `|| l.src < 0` skips the level)
- Failure: another system disconnects a destination level (the router reports source 0xFFFF, which `applyUnitTally` stores as -1). The tally cache and the pages change, but `entries` drops the level, so History has no External or found row for it. The operator sees the destination empty and History does not say when or that it changed. The next take on it has Prev -1, which Undo skips (plans.js `undoItem`, `s < 0`). docs/agents/history.md does not name this as a decision.
- Evidence: code path only: routerevents.go:124-126 (0xFFFF to -1) then `classify` gives `verdictExt`, `burst.add` keeps it, and ext_burst.go:83 leaves it out of every entry. Not run.
- Fix: either write the entry with the source "nothing" (the page already shows -1 as nothing in `entryErr` and Prev), or say in docs/agents/history.md that a disconnect is not logged. Size S (doc) or M (entry and page row). Touches: internal/app/ext_burst.go, web History row, docs/agents/history.md
- Verdict: holds. Run again as a test: tally 5/level 1 on source 1, then a Connected with 0xFFFF: the cache holds -1 and History has 0 entries; the next real change writes 1. No doc names it as a decision.

### gapsweb-11: Import from file: This browser's presets and filter sets do not get the remap choices that the other categories get

Minor. Stream E.

- Where: web/importtab.js:76-83 (`load` asks the check with `{ mode: 'add', categories, routers }` only), :250-256 (`review` sends `fullReq()` with the choices, and keeps only `got.plan`), :349 (`applyBrowser(check.browser, …)` uses the answer of `load`); internal/app/importremap.go:340-369 (`move` reads `p.req.Names`; with no choice the reference keeps its number), :383-398 (`p.req.Filters`); internal/app/exportroute.go:190 (the check answers `Browser`), internal/app/importapply.go:21-25 (the apply answer has no `browser`).
- Failure: an export of another install holds an Everyone preset and a This browser preset, both with source "CAM 5" at number 5. Here "CAM 5" is number 12, and the person chooses 12 in the Remap step. After the import the Everyone preset has source 12 and the This browser preset has source 5, other equipment. A filter set of This browser keeps its file text in the same way.
- Evidence: code path only (not run). A change of a row's choice calls only `render()` (importtab.js:173, `onChange`), so no new check is read; and a new check would not have the choices either.
- Fix: apply `got.browser` of the review answer (the server already maps it with the choices), or add `browser` to the apply answer as `setuprestore.go:204` does. Size S. Touches: web/importtab.js, internal/app/importapply.go.
- Verdict (second reviewer): holds, minor, from the code only, as the finder says: importtab.js:349 applies `check.browser` of the first check, which had no choices. Not run by anyone, so the wrong number after a Remap is not shown by a run.

### gapsweb-12: Import from file: "n items were not written" does not say which items or why

Minor. Stream E.

- Where: web/importtab.js:347 (`failed = Object.keys(got.failed || {}).length`), :365 (`Imported. ${failed} items were not written.`); the server sends the reason for each key (internal/app/importapply.go:24, :233; importrest.go:411-440).
- Failure: an import where the panel store cannot write some panels (a full disk, a bad image). The page says "Imported. 3 items were not written." and a table of counts. The operator cannot see which panels are missing or the error text, and the dialog is the only place that has them.
- Evidence: code path only.
- Fix: list each failed key with its name from the plan and its reason under the alert. Size S. Touches: web/importtab.js.
- Verdict (second reviewer): holds, minor. Code read: importtab.js:347 keeps only the count of `got.failed`, and :365 prints it.

### gapsweb-14: The uptime of every router but the first is only in memory: a restart of Sode empties its graph on /log

Minor. Stream E.

- Where: internal/app/routerunit.go:62-64 (`newRouterUnit`: `logstore.OpenUptime("")`, "The uptime is in memory until SetUptime gives the file"), cmd/sode/main.go:174 (one `SODE_UPTIME` file), internal/logstore/uptime.go:142 (`<path>.router` names the one router of the file). Seen on web/log.js (one line for each router).
- Failure: two routers, both linked for 13 minutes, with two restarts of Sode in that time. /log shows "ROUTER A Recorded 13 min of 1 h. 97.1% up in the recorded time, 2 drops" and "ROUTER B Recorded 5 min of 1 h. 99.9% up in the recorded time, no drops": B has "No data" for the time before the last restart, and its two outages are gone. The uptime CSV of Download full log has the same gap. docs/agents/comm-log.md describes the uptime file but does not say that only one router has one.
- Evidence: run (the screenshot was looked at, not kept). The data folder holds `uptime`, `uptime.alive` and `uptime.router` (`ee9a…`, Router A) and nothing for Router B.
- Fix: one uptime file for each router (`<path>.<uid>`), opened in `newRouterUnit` and removed with the router. Size M. Touches: internal/app/routerunit.go, internal/logstore/uptime.go, cmd/sode/main.go, the export, docs/agents/comm-log.md.
- Verdict (second reviewer): holds, minor. Code read: `newRouterUnit` opens the uptime in memory, and `SetUptime` (app.go:384-388, one call in cmd/sode/main.go:187) gives the one file to the router it was written for. The comment there shows it is on purpose for the file, but docs/agents/comm-log.md does not say that the other routers lose their uptime on a restart.

### panels-4: A Checkpoint set file that does not load is erased by the next set save, and the load says nothing

Minor. Stream E.

- Where: internal/app/panelpush.go `loadPanelSets` (a read error or a YAML error is `continue` with no log; a set with a bare router reference is skipped), `persistLocked` (writes the file from memory only)
- Failure: `panelsets/everyone.yaml` (or a `me-*.yaml`) has one bad line, or cannot be read at start. Sode starts with no sets of that file and logs nothing. A user then saves one new set of that scope: `persistLocked` writes the file with only the new set, and all the old sets are gone from the disk. A panel file that fails to load stays on disk (it is one file each); a set file does not.
- Evidence: temporary test (not committed): a file with two sets and one bad indent: `sets loaded: 0`; after `create` of one set the file holds only `s-ab6ce28b New`.
- Fix: on a file that does not load, log it, keep a list of such files and refuse (or write beside, for example `everyone.yaml.bad`) before the first overwrite. Size S. Touches: internal/app/panelpush.go
- Verdict: holds (code read). `loadPanelSets` skips a file on a read or YAML error with no log line; the next write is from memory. Minor (needs a damaged file). Compare commit 7ad4d45f, which sets damaged keys.json aside: the same care is missing here.

### stores-1: A damaged index file loads as empty, and the next change writes over it

Minor (first: major). Stream E.

- Where: internal/app/iconlib.go:74-85 (icons.yaml), internal/app/artdefaults.go:137-148 (artdefaults.yaml), internal/app/panelpush.go:253-260 (panelsets/*.yaml), internal/app/panelpush.go:91-94 (panels/<id>.checkpoints), internal/app/protectstore.go:60-71 (protects.json), internal/app/panelmon.go:195-206 (panelwatch.yaml)
- Failure: one of these files does not parse at start (a hand edit with a tab, or a read error that is not "no such file"). The store starts empty. The next change (an icon upload, a drop-in file at the same start, a new Checkpoint set, a Push, a Protect, a watch) writes the file again from the empty memory. Every record that was in the file is gone, and no copy is kept. For Checkpoint sets and checkpoints there is not even a log line. The same happens to one record that the loader skips (an icon entry with a bad name, a Default artwork entry, a Checkpoint set that `noRouterProblem` refuses): the next write of the file drops it. keys.json and tokens.json do it right: `setAsideDamaged` (apikeys.go:176) keeps the file as `.damaged-<time>`.
- Evidence: temporary test (icons.yaml with three icons, then one bad first line, then `loadIconLib` and one `add`):
  `icon library: .../icons.yaml is not valid YAML, so no icons were read` / `after load of damaged index: 0 icons` / index now: `rev: 1`, one icon `d`. The same test on panelsets/everyone.yaml with two sets: `after load: 0 sets` with no log line; after one `create` the file holds only the new set.
- Fix: call `setAsideDamaged` in these loaders when the file is there but does not read or parse; log it for the sets and the checkpoints; put it in the start row's Problems as loadPanels does. Size S. Touches: iconlib.go, artdefaults.go, panelpush.go, protectstore.go, panelmon.go
- Verdict: overstated (minor). The failure is true: run again on protects.json (three records, one bad byte at the start, load, one `put`): `after damaged load: 0 records`, and the file then holds only the new record, with no copy beside it. But Sode writes each of these files whole and by rename, so the state needs a hand edit or a disk fault: that is not a likely case. The fix is S and `setAsideDamaged` is the owner's own pattern, so it is worth doing.

### stores-2: A v2 config.yaml that loses its `format` line makes the next start move the whole v2 install to `v1/`

Minor (first: major). Stream E.

- Where: internal/config/format.go:54-66 (`IsV1`), internal/app/v1move.go:28-83, cmd/sode/main.go:154
- Failure: the file header says "hand edits apply on restart". A person edits config.yaml and removes or mistypes the key of the `format: 2` line (line 2 of the file), or puts back a file that a tool wrote without it. On the next start `IsV1` is true, and `MoveV1Files` moves config.yaml, its `.prev` and `.before-*` copies, tokens.json, keys.json, panels/, panelsets/, templates/, icons, artwork and the three log files to `v1/`. Sode then starts as a new install: the setup wizard runs, and History, panels, users and keys look lost. One log line says the file "is a Sode v1 configuration". A person must move the files back by hand.
- Evidence: temporary test: `config.Save` of a v2 config with one user, panels/ and keys.json beside it; remove `format: 2\n`; `MoveV1Files` logs `is a Sode v1 configuration; moved 3 v1 files to .../v1, so Sode starts as a fresh install`; the folder then holds only `v1`; `config.Load` answers `exists=false`.
- Fix: a file with no `format` key is v1 only when it has no key that only v2 writes (`installUid`, `routers`). When it has one, stop the start with "config.yaml has no format key: add `format: 2`". Size S. Touches: internal/config/format.go, its test, docs/agents/server.md
- Verdict: overstated (minor). The failure is true: run again, a saved v2 config.yaml without its `format: 2` line (or with `Format: 2`) gives `IsV1` true, `MoveV1Files` moves the config and the stores to `v1/`, and `Load` answers `exists=false`. `format:2` with no space is not v1. But "a file with settings and no `format` key is v1" is the rule of docs/agents/server.md (lines 46 and 69), the state needs a hand edit of line 2, nothing is deleted (a move back restores all), and the log line names the folder. The finding is the missing guard for a file with v2-only keys; the fix is good.

### stores-3: Back up everything fails above 512 MiB, and each export is built whole in memory

Minor. Stream E.

- Where: internal/app/exportfile.go:371-373 (the cap), :140-373 (`files` plus the zip buffer), internal/app/exportitems.go:234-247 (the size route builds the whole zip for a number)
- Failure: the stores allow 64 MiB of artwork for each of 500 panels, plus 64 MiB of icons and 64 MiB of Default artwork. With nine panels at their artwork total the zip is over `exportMaxUpload`. `POST /api/export` answers 400 "export over 512 MiB: pick fewer items". So "Download a backup" (offered before a Critical save) and Back up everything fail, and Setup restore, which needs a Back up everything file, has no file to take. Before the refusal the server holds every image twice in memory (the `files` list and the zip). No doc gives this limit.
- Evidence: the code path; `buildExport` checks the size only after `writeZip`.
- Fix: stream the zip to the response (and count for the size route with a counting writer); keep the cap for uploads only, or let a backup span the cap. As a first step, say the limit in docs/reference.md and show the total in the Export dialog before the download. Size M. Touches: exportfile.go, exportroute.go, exportitems.go, web/exportcalls.js, docs
- Verdict: holds (minor), from the code only. The cap is checked after `writeZip` (exportfile.go:371), `exportMaxUpload` is 512 MiB, and the artwork cap is 64 MiB for each panel, so nine full panels pass it. No doc gives the limit.

### stores-4: An export leaves out an image it cannot read and says nothing; the import then refuses that whole panel

Minor. Stream E.

- Where: internal/app/exportfile.go:244 (panel artwork), :287 (Default images), :297 (icons); internal/app/importrest.go:485-486
- Failure: a panel lists artwork `a-1234abcd` and the file `panels/<id>.art/a-1234abcd` is gone or does not read (deleted by hand, a volume problem). The export writes the panel with the art entry, writes no image, and answers 200. Later the import refuses the panel: "an artwork image is not in the file or is not the image its type says". The backup looked good when it was made, and the panel's cells and settings cannot come back from it with the import.
- Evidence: the code path: `if ext := artExt[meta.Type]; ok && ext != ""` has no else; `planPanels` refuses when `panelArt` is not ok for any entry of `fp.Art`.
- Fix: on import, drop the art entry that has no image and give the item a note, as `storePanel` already reports "artwork not written"; on export, answer the skipped images in a header or in the manifest so the dialog can show them. Size S. Touches: importrest.go, exportfile.go, web export dialog
- Verdict: holds, from the code only. exportfile.go:244 has no else for an image that does not read, and importrest.go:485 refuses the whole panel for one missing image.

### stores-5: Use new on an icon writes the new image before the index, so a failed index write leaves the new image under the old entry

Minor. Stream E.

- Where: internal/app/iconlib.go:185-199
- Failure: an import with Use new on an icon of the same id and type calls `put`. `s.files.Put(ic.fileName(), data)` writes over the live file. Then `saveLocked` fails (disk full, read-only icons.yaml). The clean-up deletes the file only when the name differs, so the live icon now has the new bytes with the old name and the old size, and the import lists the icon in `failed`. The comment "the index goes first" and the type's "every change writes the index before memory moves" do not hold for this path.
- Evidence: the code path.
- Fix: for a replace with the same file name, write the new bytes to a second name, save the index, then rename over the old file; or keep the old bytes and put them back on the error. Size S. Touches: iconlib.go
- Verdict: holds, from the code only. `files.Put` writes over the live file before `saveLocked`, and the clean-up skips a file of the same name. It needs Use new on the same id and type, and a failed index write.

### stores-6: Stores that follow a saved config change have no repair at start

Minor. Stream E.

- Where: internal/app/onesave.go:334-343 (after the commit: `routersGoneStores`, `panelsFollowUsers`, `moveOwners`), internal/app/importapply.go:203-213, internal/app/users.go:400-404, internal/app/routeradd.go:307-322
- Failure: config.yaml is written first; the panel files, protects.json, artdefaults.yaml and the names table follow, each with its own write. When Sode stops between the two (power, kill), or one of the later writes fails (full disk), the change is half done and nothing completes it at the next start. Examples: a removed user's panels keep the id of a user that no longer exists as owner; a removed router keeps its Protect records, its names table file and its Default artwork; a panel is not marked for the removed router; a Swap changes the presets in the config and a panel file is not written (swap.go:259, `rewrite` counts the panel before its write, so the Settings saves row counts it as swapped). A failed write is only a `log.Printf` line: the Save answers "saved" for every field, and the Settings saves row does not show it.
- Evidence: the code path; `moveOwners` and `followUsers` return the first error to a caller that only logs it.
- Fix: at start, run the same follow-up against the loaded config (owners that do not exist go to the first Administrator, records of routers that do not exist go). Put a failed follow-up write in the save's answer and in the Settings saves row. Size M. Touches: app.go (start), onesave.go, users.go, routeradd.go, swap.go, savesrecord.go
- Verdict: holds (minor), from the code only. The follow-up stores run after the commit (onesave.go:334-343), each error is only a log line, and nothing at start repairs them. It needs a stop between two writes or a failed write.

### logs-2: History has no size cap, and three paths get slower with it

Minor. Stream E.

- Where: internal/logstore/history.go (no cap anywhere; `rewrite` :290 copies the whole file under `h.mu`, called from `Update` :250); internal/app/late.go:99 and internal/app/tieretry.go:46 (the callers of `hist.Update`); internal/app/apihistory.go:74 (`apiLastGroup` reads back to id 0 when no Group passes); docs/reference.md:147 names a cap only for the Communication Log
- Failure: the Communication Log (64 MB), Settings saves (5 MB) and uptime (5 MB) are capped; history.jsonl is not. Externals are entries too, so a router with a busy automation writes all day. With 600 000 entries (about a year at 1 600 a day) the file is 173 MB. (a) It is the file that fills /data, which gives logs-1 and the failed saves of the stores review. (b) Each late confirm and each tie Retry (`hist.Update`) writes the whole file again and holds the History lock, so every `record` of a take in that time waits: 233 ms measured, more on slow storage with fsync, and it needs the file's size free a second time. (c) `GET /api/v1/history/groups/last` with no Group the caller can see reads every entry in pages of 50: 5.2 s of CPU for one call.
- Evidence: temporary test, 600 000 External entries with 8 levels: `BIG size=173MB entries=600000 Update=233.056069ms`, `BIG open=385.965129ms`, `BIG walk all in pages of 50 (apiLastGroup with no Group)=5.198326808s`. For comparison the Communication Log at its cap: `SENT 400k appends=1.497s total=167406 oldest=232594`, `SENT Each 167406 rows=652ms`, `SENT open=72ms`, `SENT page=2.05ms n=500 more=true`: no finding there.
- Fix: an owner decision on a History cap (rotate to `.1` as the Communication Log does, or drop the oldest by age). Smaller steps: write a late confirm as an appended amendment line and not a rewrite; stop `apiLastGroup` after a fixed number of entries. Size M. Touches: internal/logstore/history.go, internal/app/apihistory.go, docs/reference.md.
- Verdict: holds (code read; the timings were not measured again). history.go has no cap and `Update` rewrites under `h.mu`. An owner decision on the cap, so minor is right.

### logs-3: A hello built from a History page that was read too early takes a new entry off every open page

Minor. Stream E.

- Where: internal/app/settings.go:101-105 (`commit`: `readHello` at :103, before `a.mu.Lock()`), internal/app/http.go:261-264 (the same for a new connection); internal/app/hello.go:18 (`readHello`); web/core.js:484 (`S.hist = m.history`)
- Failure: a Settings save that sends a hello (most shared settings, a user change) runs while a take or an External is recorded. The History page of the hello is read, then the entry is appended and broadcast, then the hello goes out. Each page first shows the new row and then replaces its History with the older page, so the row is gone on every browser until a reload or the next hello. The Undone mark, Step back (Ctrl+Z) and the stacked row of that destination then work without it. A page that connects in the same window never gets the entry at all. The window is short (the time `commit` or the connect waits for `a.mu`), so it needs load: a burst of Externals or a salvo during a save.
- Evidence: temporary test in internal/app with `swapHook` (the hook sits in this window; `applyHeld` of commit_tokens_test.go): one client (`registerAll`), one entry before, `a.record` of a second entry in the hook during a save that flips `Locks.Log`. The client got, in this order: `ZZ entry id 1`, then `ZZ hello history ids [0]`; `ZZ store has 2 entries`.
- Fix: read with the page the id after its newest entry, and after the hello is queued under `a.mu`, send as `entry` messages what `hist.Page` has above that id. Or let the page keep loaded entries that are newer than the hello's newest. Size S. Touches: internal/app/hello.go, internal/app/settings.go, internal/app/http.go or web/core.js.
- Verdict: holds as a code path (settings.go reads the hello's History page before `a.mu`); the race was not run again. Minor, a short window.

### logs-4: Uptime lines of a failed write are dropped, so after a restart the graph shows a wrong state

Minor. Stream E.

- Where: internal/logstore/uptime.go:313 (`flush` empties `pend` before the write), :323 and :329 (the error is only logged)
- Failure: the write of the uptime file fails one time (disk full for some seconds, a volume hiccup). The state changes and minute counts of that flush stay in memory and never reach the file: a later flush appends only newer lines. While Sode runs, the graph is right. After the next restart the file has the state from before, so a link that came up in that flush reads as down until the next change, and `u.size` has counted bytes that are not in the file.
- Evidence: temporary test: open, `State(true)`, a `flush` that fails because the folder was moved away (log line `uptime: not saved: open .../sub/u.jsonl: no such file or directory`), folder back, `State(false)`, a good `flush`. The file then held two lines, `{"t":…281,"s":"down"}` and `{"t":…286,"s":"down"}`; the `up` line is not in it.
- Fix: on a failed write put the lines back in front of `pend` (and do not add them to `size`); the over-cap rewrite already writes all lines. Size S. Touches: internal/logstore/uptime.go.
- Verdict: holds (code read): `flush` sets `u.pend = nil` and adds to `u.size` before the write, and a failed write only logs.

### logs-5: After Clear History and a restart, History ids start at 0 again, so an id that an API client kept names another take

Minor. Stream E.

- Where: internal/logstore/history.go:344-353 (`Clear` moves `base` in memory only), :211-215 (`OpenHistory` reads `base` from the first line, so an empty file gives 0); internal/app/apitake.go:336 (`POST /history/{id}/undo|redo|retry|putback` looks up by id alone)
- Failure: the comment on `base` says "an id from before the Clear never names a new entry". That holds only until a restart with the file still empty (Clear History, then an update or a reboot before the next take). Then ids count from 0 again. An API or MCP client that kept id 12 from before and calls Undo gets the Undo of the new #12: another route goes back. The page guards itself against this (`entryKey` has the time, docs/agents/history.md, Step back); the REST and MCP calls have no such guard. Without `SODE_HISTORY` every restart does this, which is the documented no-file mode.
- Evidence: temporary test: 13 entries, `Clear`, one append: `CLEAR same run: new id 13` (right). `Clear` again, `OpenHistory` on the same file, 13 appends: `CLEAR+restart: id 12 is now dst 112 true`.
- Fix: keep the base across an empty file: `Clear` writes one marker line (or a `<path>.base` file) that `OpenHistory` reads. Size S. Touches: internal/logstore/history.go (and bytes_test.go if a marker line is a new stored form).
- Verdict: holds (code read): `Clear` moves `base` in memory only and `OpenHistory` takes `base` from the first line. Minor.

### logs-6: A Settings saves line over 4 MiB, or a read error, hides every later row at the next start, and ids are given out twice

Minor. Stream E.

- Where: internal/logstore/savelog.go:98-107 (`sc.Buffer(..., 1<<22)`; `sc.Err()` is never read); the same unread `sc.Err()` at internal/logstore/uptime.go:95-97
- Failure: `Append` writes a row of any size, but the reader stops at the first line over 4 MiB (bufio.ErrTooLong) or at an I/O error, with no log line. Every row after it is not loaded, `next` restarts below ids that are in the file, and the first prune that rewrites the file (cap or 365 days) deletes those rows for good. A row is one line with the old and new values of every changed field, so it needs a very large save (an import or restore that changes large lists in one save). I did not find a normal Settings save that reaches 4 MiB (a page message is at most 64 KiB, `wsReadLimit`), so this is a robustness gap more than a likely case.
- Evidence: temporary test: three appends, the second with a note of 4 MiB + 10 bytes; after `OpenSaveLog` again: `SAVELOG rows after reopen: 1 next id 2` (three rows are in the file, and ids 2 and 3 are taken).
- Fix: read with `bufio.Reader.ReadBytes` as history.go does, or check `sc.Err()` and refuse to rewrite after a read that did not reach the end. Size S. Touches: internal/logstore/savelog.go, internal/logstore/uptime.go.
- Verdict: holds (code read): the scanner has a 4 MiB limit and `sc.Err()` is not read. Minor, and the finder found no normal save that reaches it.

### gaps-1: A store write that the disk does not answer stops every take: App.mu waits for a store lock that is held across the write

Minor. Stream E.

- Where: the stores that write under their own lock: internal/app/protectstore.go:106-115 (`put` -> `writeMu` -> `config.AtomicWrite`, fsync at internal/config/file.go:167), internal/app/tiechanges.go:113-140 (`write`), internal/app/panelwatch.go:16-30 (`saveLocked` under `panelMon.mu`), internal/logstore/sentlog.go:192-233 (`Append`, also `rotate`), and the `filestore.YAMLDir` stores (panels, inbox). The same locks are taken under `App.mu`: `protects.list` from `helloRouters` (hello.go:139, protectserve.go:175) and `tieInput` (tieroutes.go:65); `tieChanges.set` from `applyUnitTally` (routerevents.go:146, tiechanges.go:151) and `tieChanges.dirtyNow` on each flush (fanout.go:58); `sent.Total` from `broadcastSent` on each flush (sent.go:196, fanout.go:54); `panelMon.offlineKeys` (panelnotify.go:26, :115); `inbox.cards` (inboxsend.go:143).
- Failure: /data is on a disk that stops answering for a time (a network share, a worn SD card, a full write-back queue). One of these writes is in progress and holds its store lock. The next flush tick, hello or router message takes `App.mu` and then waits for that store lock. Now `App.mu` is held for as long as the disk is silent. `sendTracked` (take.go:518) needs `App.mu`, so no take is sent, no router message is read (`onUnitMsg`, routerevents.go:93) and no page gets tally. The operator sees a page that is up and does nothing. A full disk is not this case: it gives an error at once.
- Evidence: (a) the lock-order run below shows the pairs `App.mu -> protectStore.mu` (205 sites), `App.mu -> tieChanges.mu` (51), `App.mu -> panelMon.mu` (296), `App.mu -> YAMLDir.mu` (301), `App.mu -> SentLog.mu` (1, flush). (b) A temporary test (not kept): `protectApp`; hold `a.protects.mu` (it stands for `put` in its fsync); one goroutine does what `serveWS` does (`a.mu.Lock(); a.hello(page)`); then `a.mu.TryLock()` and `a.sendTracked(...)`. Output: `App.mu free while a hello waits for the protects.json write: false` and `a take's send (sendTracked) did not return in 1 s: it waits for App.mu`.
- Fix: write outside the store lock, as `tokenStore.save` (tokens.go:95), `keyStore.save` (apikeys.go:268-286) and `Uptime.flush` (logstore/uptime.go:309-328) already do: marshal under `mu`, give the write a sequence number, write under a second `fileMu`. For the sent log, keep the total in an atomic counter so `broadcastSent` does not take `SentLog.mu`. Size M. Touches: protectstore.go, tiechanges.go, panelwatch.go, logstore/sentlog.go, filestore/yamldir.go (or copy the list in `inbox.cards` callers before `mu`).
- Verdict: holds, with a smaller reach. The take is late, not lost and not doubled: `sendTracked` waits and sends when the disk answers, and the confirm wait starts after the send (take.go:497). Each lock by how often `App.mu` asks for it: `tieChanges.mu` is the only one on every flush (`dirtyNow`), but the flush goroutine does the write itself after it frees `App.mu` (fanout.go:11), so the waiter is a tally of a tie line's upstream destination (`set`) or a tie lines read (`snapshot`), only with tie lines; `SentLog.mu` only when a page has the Communication Log open and rows are pending, and `Append` has no fsync; `protectStore.mu` only while a Protect is saved and a hello or tie input comes; `panelMon.mu` and `YAMLDir.mu` only during a watch, panel or inbox save. With a disk that is only slow, the hold is one fsync.

### gaps-2: A source or destination that the router no longer has stays in Sode's lists, also after a restart, while the Broken check says it is gone

Minor. Stream E.

- Where: internal/app/names.go:60-75 (`refreshed`: a reply with fewer names than before is laid over the old names), :118-130 (`unitNamesTickMu` uses it for a quiet, full read too), :148 (the laid-over list is saved to the names table)
- Failure: the router's list gets shorter (its database now has 2 sources, it had 3). Every later full read gives 2 names. `refreshed` sees `len(got) < len(old)`, copies the old "CAM 3" back and, as the result equals the old list, reports no change. So "CAM 3" stays in the source list of every page and in `names/<uid>.yaml`, and it comes back after a restart. The Broken check works from the raw read (`lastPoll`), so a preset with CAM 3 gets the Broken mark ("no name at that number"), while the same source is still offered in the boxes and can be staged and taken. The two pictures do not agree, and there is no way to clear the name but to delete the names table by hand. docs/agents/router-verified.md does not say if the Ultrix sends a removed name as blank or leaves it out, so I do not know which case the real router gives. A name that the router sends as blank is not this case: it replaces the old name.
- Evidence: a temporary test (not kept) with `futureApp` and `readNames` (namestable_test.go): one read with CAM 1, CAM 2, CAM 3, then three full reads with CAM 1, CAM 2. Output: `shown source names after three full reads with two names: map[0:CAM 1 1:CAM 2 2:CAM 3]`, `last counted poll (Broken check): map[0:CAM 1 1:CAM 2]`, `names table on disk has CAM 3: true`. The code comment says the overlay is for "a read cut short"; `TestRefreshedPartialKeepsOld` holds that case. Owner question: the overlay is wanted for a short read, so the fix must keep it.
- Fix: in `unitNamesTickMu`, when the read was quiet (not the timeout) and `countPollMu` counted it with no fault, and the last counted poll had the same shorter list (two polls agree, the rule the Broken check already uses), take the read as it is and do not lay the old names over it. Size S. Touches: internal/app/names.go, names_test.go
- Verdict: holds. Read: `refreshed` (names.go:64) lays the old names over every shorter read, also a quiet full one, and names.go:148 saves the result. Not shown on a real router: a list that only gets shorter needs a smaller router database.

### users-1: docs name the wrong Role for `exportSession`

Minor. Stream F.

- Where: docs/agents/users-locks.md:18; internal/app/policy.go:202
- Failure: the policy table section lists `exportSession` under Administrator. The rule is `role: config.RoleStandard`, and the handler (exportitems.go:250) gives a token to each signed-in user, because the own export routes (`httpOwn`) take any Role. A reader who trusts the doc thinks a Standard user gets no token for the HTTP routes.
- Evidence: policy.go:202 `"exportSession": {crit: critNever, role: config.RoleStandard, ...}`; the comment above it says the routes check the Role themselves (`httpAdmin`, exportroute.go:76).
- Fix: move `exportSession` to the Standard user line of the doc and say that the routes check the Role. Size S. Touches: docs/agents/users-locks.md
- Verdict: holds. docs/agents/users-locks.md:18 lists `exportSession` under Administrator; policy.go:202 has `role: config.RoleStandard`.

### tests-1: A browser shard that stops on a panic or a timeout goes green, and the checks after the stop never ran

Minor (first: major). Stream F.

- Where: .github/scripts/browser-checks.sh:32-42
- Failure: one check panics (or the shard reaches `-timeout 20m`). The test binary stops, so every check after it in the shard does not run. The script reads only `Action=="fail"` events, which name only the check that was running. It runs that one check again. When it passes, the script prints a `flaky` warning and exits 0. `browser` is green, `ci-ok main` is green, and an unknown number of browser checks did not run. A real failure in one of them merges.
- Evidence: a three-test package (A passes, B writes to a nil map, C calls `t.Fatal`), run as the script runs it:
  `go test -count=1 -json -run '^(TestChromeA|TestChromeB|TestChromeC)$' .` gives exit 1, and
  `jq -r 'select(.Action=="fail" and .Test != null) | .Test'` gives only `TestChromeB`. `TestChromeC` has no event at all. The rerun list is then `TestChromeB` only. The harness has goroutines that can panic outside a test's own `t.Fatal` path (browser_test.go `read`, `watchChrome`), and the script's own text at line 36 knows the case "build error, panic or timeout" only when no test is named.
- Fix: after the first run, compare the names that have a `pass`, `fail` or `skip` event with `mine`; rerun every name that has none together with the failed ones (or fail the job). Size S. Touches: .github/scripts/browser-checks.sh
- Verdict: overstated (minor). Run again on go1.27.5 (the toolchain of go.mod): a panic in the check's own goroutine names only that check (`fail TestChromeB`, no event for C), so that part holds when the rerun passes. A panic in another goroutine and a `-timeout` give a `fail` event with no test name, so the script exits 1 at line 32: the timeout case and the harness goroutines (`read`, `watchChrome`) are wrong.

### tests-2: `rc.yml` moves the `rc` tag before the scan and the signature, and it can move it back to an older line

Minor (first: major). Stream F.

- Where: .github/workflows/rc.yml:66-81 (the build step pushes `:<version>` and `:rc`), then :84-101 (scan, attest, sign)
- Failure: (a) a candidate whose Trivy scan fails (or whose attest or sign step fails) is already pushed as `ghcr.io/sethdotfm/sode:rc`. RELEASING.md:30 tells Frontier users to follow `rc` "(signed candidates)", and step 3 tells the owner to `docker pull ...:rc`. They get an unsigned image that failed the scan, until the next good candidate. RELEASING.md:68 records that rc.2 and rc.3 of 1.5.0 failed at exactly this step. (b) a candidate for an older line (`v1.4.9-rc.1` on `release/1.4`, cut after `v1.5.0-rc.4`) moves `rc` back to 1.4.9. promote.yml has the `top` guard for `latest`, `X.Y` and `X`; rc.yml has none, and the table (RELEASING.md:25) says `rc` is "the newest candidate".
- Evidence: the code order above. `push: true` with both tags is the build step; nothing after it removes or moves `rc`.
- Fix: build with only the `X.Y.Z-rc.N` tag. After `cosign sign`, add `rc` with `docker buildx imagetools create -t $IMAGE:rc $IMAGE@$DIGEST`, and only when the version is the highest rc (the `sort -V` test of promote.yml). Size S. Touches: .github/workflows/rc.yml, RELEASING.md
- Verdict: overstated (minor). The order is written down: RELEASING.md:40-43 lists the push of `X.Y.Z-rc.N` and `rc` as step 5, before the scan, and :64 and :68 say a failed candidate stays in the registry unsigned and cannot be promoted. The table gives `rc` "Moves: yes", not "forward only" as for `latest`, so (b) is the newest by time. What is left: RELEASING.md:30 calls `rc` "signed candidates", and after a failed scan or sign step it is not. A docs line or the small fix.

### tests-6: The simulator cannot say "nothing routed", and only its Protect messages have tests

Minor. Stream F.

- Where: cmd/swp08sim/main.go:186-195 (each destination starts on a source), :343-356 (interrogate), cmd/swp08sim/main_test.go (five tests, all Protect)
- Failure: docs/agents/router-verified.md says the Ultrix answers source 0xFFFF for a destination with nothing routed. No simulator option gives that state, so every check that runs against the simulator (the browser checks, `TestTakeBigWithSimulator`) never sees it: a page that shows 65535 or a wrong name for it would pass. swp08-2 is a bug in exactly that state. The rest of the documented behaviour that Sode depends on (no Connected for a connect that changes nothing, 64 destinations for each dump message, a Go with no Connected, 122/123/250 answers, the deaf, silent and slow destinations) has no test in cmd/swp08sim, so a change to the simulator can make the app's tests pass for the wrong reason.
- Evidence: `grep -n '^func Test' cmd/swp08sim/main_test.go` gives only the five Protect tests. I read main.go to its end against router-verified.md and found no behaviour that disagrees with the document.
- Fix: a `SIM_EMPTY_DSTS` option (tally 0xFFFF), and three or four tests in main_test.go for connect, dump and Go. Size M. Touches: cmd/swp08sim/main.go, cmd/swp08sim/main_test.go, docs/reference.md
- Verdict: holds. main_test.go has only the five Protect tests, and main.go has no option for a destination with nothing routed (read, not run).

### tests-7: There is no .dockerignore, and the base images are tags, not digests

Minor. Stream F.

- Where: Dockerfile:1, :7, :13, :19; no .dockerignore in the repo
- Failure: `COPY . .` sends the whole checkout to the build: `.git`, `.claude/worktrees` (a full copy of the repo for each agent), `.scratch`, and any local `data/` or env file. `docker compose up --build` in a working checkout is slow, and a change to any of those files ends the layer cache of the build step. The signed rc image is built from `golang:1.27-alpine` and `distroless/static-debian12:nonroot` as they are on that day, so two runs of rc.yml on one commit can give different images, although rc.yml takes care to use no cache and to pin every action and the Trivy image by digest.
- Evidence: `ls -a` at the root; Dockerfile lines above. Dependabot's `docker` entry can keep digests fresh.
- Fix: add .dockerignore (`.git`, `.claude`, `.scratch`, `docs`, `audit`, `*.md`); pin both base images with `@sha256:`. Size S. Touches: .dockerignore, Dockerfile
- Verdict: holds. No .dockerignore at the root; Dockerfile:1, :13 and :19 use tags and :7 is `COPY . .`.

### arch-2: About 60 "keep in step" pairs between Go and JS, and few have a test that reads both sides

Minor. Stream F.

- Where: `grep -rni 'keep in step' internal web/*.js` gives 60+ comments. Tested pairs: PREFS (TestPrefTable), export categories (web/test/exportrules.test.mjs reads exportfile.go). Not tested: `mcpCellKeys` and `CELL_FIELDS` (arch-1 is the drift), `mcpCellKinds` and `KINDS`, `cellShowParts` and `SHOW_PARTS`, `colorCellKinds` and `SHOW_KINDS`, `panelPageNames` and `PAGE_NAMES`, the page limits (panelpagelist.go:21-24, web/panelpages.js:3-4), `planPreset`/`planUndo` (apiplan.go:15,138) and web/plans.js.
- Failure: a new cell field or kind added on one side passes all tests and fails at run time, as in arch-1. The pairs listed are equal at this base (I compared kinds, show parts, page names, limits, display kinds).
- Evidence: arch-1; the lists as read.
- Fix: one Node test in the style of exportrules.test.mjs that reads the Go literals and compares them with the JS constants, for the list pairs. Size M. Touches: web/test/ (new file) only.
- Verdict: holds as a maintenance note, not a failure of its own: its one concrete failure is arch-1. Minor.

### arch-3: Dead web code: 4 exports with no use, 20 exports that only tests use, 3 CSS classes with no markup

Minor. Stream F.

- Where: no use at all: web/device.js:20 `globalPref`, web/routerlevelrules.js:65 `numberingText`, web/presetdialog.js:666 `openPresets`, web/palette.js:730 `paletteOpen`. Only web/test imports them and their own file does not call them: `groupActor` (lockrules.js), `pushTargets` (panelpushrules.js), `absoluteLink` (panelkeyrules.js), `criticalNames` (importrules.js), `liveCells` (gridmodel.js), `nameArtKey` (gridpanelart.js), `defaultLevelsText`, `readRouterLevels`, `routerFields`, `routerLevelsProblem` (routerlevelrules.js), `heldDialogs` (dialogkeys.js), `LIVE_SCOPES` (assistantrules.js), `isBlankRow`, `presetTip` (presetstore.js), `wireNumber` (tielinerules.js), `resetNext` (plans.js), `unitsOf` (gridpanelline.js), `orderProblem` (striporder.js), `guessCategories` (paletterules.js), `pressCrosspoint` (gridpanelstage.js). CSS: `.sode-gridpanel__plan-row` (gridpanel.css), `.sode__checks` (lock.css), `.sode__pop-help` (history.css) appear in no JS, HTML or Go.
- Failure: the tests of the 20 pass while the page does not use the rule, so a green test says nothing about the screen (for example `routerLevelsProblem`: four tested exports of routerlevelrules.js that no page calls). A whole-word search over web/*.js, web/*.html found the names; a name built from parts would be missed, so check each before removal.
- Evidence: the script output above (word search per export).
- Fix: remove, or wire the rule to the page that was meant to use it. Size S to M. Touches: the files named.
- Verdict: not checked name by name. Dead code, minor; check each name before removal as the finder says.
