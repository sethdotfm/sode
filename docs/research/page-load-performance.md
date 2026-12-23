DISCLOSURE: This was written by an LLM.

# Why moving between pages feels slow

Measured on `main` at `1157f64` (2026-12-22). Investigation only: no product code changed.

## 1. Short answer

Every move is a full page load, and every load asks Sode again for about 250 to 310 separate JavaScript files, even when none has changed. The page is nearly blank until the last one is in. Then sign-in and data come in one step after another, and each step redraws part of the page.

Causes, largest first ("usable" is the time from the click until the page shows its real data):

1. **Every file is checked again on every load.** At a 20 ms round trip over plain HTTP, a move takes 1.3 to 1.7 s. With files the browser is allowed to keep, the same moves take 0.27 to 0.46 s. This is most of the problem.
2. **Work runs in sequence after the modules.** The WebSocket opens only when all modules have run. A panel then makes about seven more round trips in a row. At 100 ms that chain is 0.8 to 0.95 s of a panel open.
3. **The page draws in 3 to 5 visible stages.** This shows even with no latency. The boxes move sideways, the `/panels` header jumps, "History is empty" shows when it is not, and panel cells first say "Source 10".
4. **A panel with its own theme** paints in the viewer's theme, then cross-fades about 250 ms later.

Server time is not a cause: each route measured answers in 1 to 4 ms.

**It did get worse at one point.** The v2 merge `4aded38` (2026-12-02) took the main page from 90 to 288 modules. At 20 ms, "modules run" went from 475 to 1,291 ms.

**Clear win:** versioned file addresses (fix 1). It needs no build step, no dependency and no kit change.

## 2. Measurements

Median ms until usable, warm cache, 200 by 120 router, 10 panels, signed in:

| Move | HTTP 0 ms | HTTP 20 ms | HTTP 100 ms | HTTPS 0 ms | HTTPS 20 ms | HTTPS 100 ms |
|---|---|---|---|---|---|---|
| `/` to `/panels` | 302 | 1340 | 5392 | 642 | 1104 | 1775 |
| `/panels` to `/` | 519 | 1732 | 6442 | 915 | 1395 | 1966 |
| `/panels` to Buttons panel | 268 | 1374 | 5677 | 609 | 1146 | 2099 |
| Buttons panel to `/panels` | 246 | 1289 | 5350 | 620 | 1026 | 1852 |
| `/panels` to Grid panel | 370 | 1494 | 5837 | 745 | 1258 | 2081 |
| Grid panel to `/panels` | 282 | 1378 | 5398 | 606 | 1043 | 1846 |

- n is 5 for each cell. HTTP is HTTP/1.1 on a name that is not a secure origin, so no service worker runs. HTTPS is HTTP/2 through a test proxy, with the service worker.
- First paint is early and nearly empty: 48 to 88 ms at 0 ms, 136 to 192 ms at 20 ms (HTTP).
- **Cold cache** is about the same as warm over HTTP (1,326 against 1,340 ms for `/` to `/panels` at 20 ms). The number of requests costs the time, not the bytes. No bandwidth limit was set.
- **Large router** (2000 by 2000): 290 to 530 ms at 0 ms over HTTP, about the same as the small one.
- Long tasks: 0 on `/panels` and Buttons, about 60 to 70 ms on a Grid, about 95 to 160 ms on `/`.
- Layout shift: `/` 0.10 to 0.12, Grid 0.12, Buttons 0.03, `/panels` 0.01.

What each page loads:

| Page | Modules | Import depth | JS raw / gzip | CSS files | Requests until usable |
|---|---|---|---|---|---|
| `/` | 307 | 7 | 1,939 / 716 KB | 19 | 337 |
| `/panels` | 252 | 6 | 1,462 / 548 KB | 11 | 274 |
| `/panels/<id>` | 252 | 6 | 1,462 / 548 KB | 13 | 282 to 284 |

Before and after the v2 merge (nobody signed in, HTTP, warm, n=7):

| Build | Page | Requests | Modules run, 0 ms | Modules run, 20 ms | Layout shift, 20 ms |
|---|---|---|---|---|---|
| `e1cb093` (before) | `/` | 106 | 126 | 475 | 0.009 |
| `4aded38` (v2 merge) | `/` | 315 | 267 | 1291 | 0.085 |
| `1157f64` (now) | `/` | 337 | 291 | 1361 | 0.104 |
| `e1cb093` | `/panels` | 171 | 108 | 684 | 0.004 |
| `4aded38` | `/panels` | 260 | 139 | 996 | 0.006 |
| `1157f64` | `/panels` | 272 | 160 | 1051 | 0.015 |

Filmstrips at 20 ms over HTTP. `home` is `/panels` to `/`, and `buttons` is `/panels` to a Buttons panel. "After" has all the experiment parts: [home before](page-load-performance/home-before.jpg), [home after](page-load-performance/home-after.jpg), [buttons before](page-load-performance/buttons-before.jpg), [buttons after](page-load-performance/buttons-after.jpg). All medians with their spread are in [results.md](page-load-performance/results.md).

### Reproduce

Needs Go, Node 22 and Playwright. It touches only the simulator.

```
go build -o /tmp/sode ./cmd/sode && go build -o /tmp/sim ./cmd/swp08sim
cd docs/research/page-load-performance
./up.sh /tmp/std /tmp/sode /tmp/sim 8100 200 120
node bench.mjs --base http://127.0.0.1:8102 --origin sode.lan --seed /tmp/std/seed.json --label base-20 --reps 5 > out.jsonl
node sum.mjs out.jsonl
```

`up.sh` puts latency proxies on the next ports: +1, +2, +3 are HTTP at 0, 20, 100 ms, and +4, +5, +6 are HTTPS. Add `--mode cold` or `--film <dir>`. For the fixes, apply `experiment.patch` in a separate worktree, build, and start `up.sh` with `SODE_X` set to any of `v`, `p`, `b`, `s`. Stop everything with the process ids in `<dir>/pids`.

## 3. Evidence

### Cause 1: every file is checked again

Measured:

- `internal/app/static.go:87` sends `Cache-Control: no-cache` with an ETag. Every warm load gets a 304 per file: 274 requests and only 109 KB for `/panels`.
- At 100 ms over HTTP, the module requests run from 0.12 s to 4.80 s of a 5.37 s load. HTTP/1.1 allows six connections, so 274 requests take about 46 turns, which is 4.6 s.
- HTTP/2 removes the six-connection limit but not the import depth: 1.0 to 1.4 s at 20 ms.
- The service worker does not help here. It asks the network first for every file (`web/sw.js:96`). On plain HTTP with no latency it adds about 245 ms (302 to 547 ms for `/` to `/panels`). At 20 ms it added nothing.
- Files are gzipped. There is no `modulepreload`.
- `/panels` and `/panels/<id>` share one entry that imports the whole editor (`web/panelpage.js:8-14`). Without the editor imports, the graph is 196 modules, not 252.

### Cause 2: a chain of waits

Measured, from a Buttons panel at 100 ms over HTTP, ms after the click:

| Step | From | To | Code |
|---|---|---|---|
| Modules | 120 | 4852 | |
| `healthz` | 4862 | 4968 | `web/panelrun.js:420` |
| WebSocket and hello | 4862 | 5067 | `web/panelpage.js:69`, `web/core.js:369` |
| `hi`, then lock state | 5067 | 5169 | `web/signin.js:29` |
| Session key | 5172 | 5300 | `web/sessionkey.js:47` |
| Router list | 5301 | 5420 | `web/panelrun.js:156` |
| The panel | 5422 | 5524 | `web/panelrun.js:159` |
| Tally, names, protected, presets, status | 5540 | 5651 | `web/panelrun.js:291` |

The Public ask (`web/panelrun.js:126`) also comes before the session key is requested.

On `/` the hello carries everything the page needs, so its chain is shorter: socket, hello, sign-in state.

### Cause 3: visible stages

Seen in the filmstrips and the layout shift entries:

- **Boxes move sideways on `/`.** At 1440 px the Levels box starts at x = 970 and ends at 948. The room for the big scroll bar comes from `web/base.css:2097`, which applies only after JS sets `data-bigscroll` (`web/bigscroll.js:69`). This happens on every load, and it goes against the spirit of the "Buttons stay in place" rule.
- **"History is empty" shows before the hello.** `web/searchbox.js:12` cannot tell "not loaded yet" from "empty".
- **The Presets section appears late** and pushes History down.
- **Take changes look during the load** on `/`: enabled, disabled, enabled. On a Buttons panel it fades from full yellow to disabled.
- **The `/panels` header jumps to the top.** JS adds its `sode-bar` class (`web/panelsbar.js:122`), and the HTML does not have it (`web/panels.html:30`).
- **Panel cells show "Source 10", then the real name** (`web/panelrules.js:133-134`). The panel draws before the names are in.
- **Icons come last.** They wait for a 370 KB sprite (66 KB gzipped), fetched only after the modules run (`web/sprite.js:6`).
- **Late CSS.** `lock.css` and `approvalcards.css` are added from JS (`web/lock.js:77`, `web/approvalcards.js:12`).

### Cause 4: theme

Measured with one dark panel on a light viewer: one view transition starts at 250 ms (HTTP, 0 ms), and the page is still fading at about 560 ms. The panel's theme is known only after the panel is read (`web/panelrun.js:220`), and the kit cross-fades each change (`web/vendor/belay-ui/js/prefs.js:68`). It repeats on every load, since `web/prepaint.js:77` keeps the viewer's theme for the next page. A panel with no theme of its own starts no transition.

### Checked and not a cause

- **Server time.** 1 to 4 ms median for each page, file and API route, with both router sizes.
- **What blocks first paint.** 11 to 19 stylesheets and two short head scripts. First paint is early, so this is minor. Fonts use `font-display: swap` and do not block.
- **API size, on a normal router.** API replies are not compressed. A 2000 by 2000 router sends a 1.1 MB tally on each panel open, and a 527 KB hello on every page. This did not matter here with no bandwidth limit. It can matter on Wi-Fi.

## 4. Fixes, ranked

Gain of each part, as the mean of the six medians, warm, 20 ms. Every experiment build has the parallel panel reads, so compare the parts with that row, not with `main`:

| Build | HTTP | HTTPS |
|---|---|---|
| `main` | 1435 | 1162 |
| Parallel panel reads only | 1392 | 1088 |
| + module preload | 1326 | 688 |
| + render blocking | 1321 | 912 |
| + early WebSocket | 1317 | 874 |
| **+ versioned files** | **328** | **392** |
| Versioned + preload | 298 | 374 |
| Versioned + render blocking | 293 | 365 |
| **Versioned + early WebSocket** | **250** | **311** |
| All parts | 304 | 408 |

Two cautions. HTTPS runs vary by about 150 ms, so small HTTPS differences mean little. All parts together are slower than versioned files with the early WebSocket, so do not add every part by default.

| # | Fix | Gain | Effort | Risk | |
|---|---|---|---|---|---|
| 1 | **Versioned file addresses.** The HTML names its files under `/_b/<build>/`, and those are kept for good (`immutable`). Relative imports follow by themselves. The worker answers them from its cache. HTML still shows a new build at once. | Measured: 1,435 to 328 ms (HTTP 20 ms). At 0 ms, `/` to `/panels` 302 to 152 ms. | Small to medium | Low. An old open tab that imports a file after an upgrade gets a 404 until its reload. | **Clear win** |
| 2 | **Stop the jumps.** Reserve the scroll bar's room and put `sode-bar` in the HTML. Keep the Presets room. Show "History is empty" only after the hello. Hold Take disabled until the data is in. Draw a panel only when its names are in. | Not built. Estimate: most of the 0.10 shift on `/` and the visible stages. | Small | Low | **Clear win** |
| 3 | **Open the WebSocket early**, from a short head script that `core.js` takes over. | Measured on top of fix 1: 78 ms (HTTP), about 80 ms (HTTPS). | Small | Low to medium: reconnect code | **Clear win** |
| 4 | **Panel reads in parallel**: session key with the Public ask, then routers, panel and first data together; no wait for `healthz`. | Measured: Grid 138 ms and Buttons 26 ms at 20 ms HTTP; 297 and 213 ms at 100 ms. Grid layout shift 0.123 to 0.001. | Medium | Medium | **Owner decision**: the Offline cover then follows the first failed read, not `healthz`. |
| 5 | **Module preload**, listed by the server from the import graph. | On its own, HTTPS: 1,088 to 688 ms warm; first load of a build about 1,072 to 847 ms. After fix 1: about 20 to 30 ms warm. No real help over HTTP/1.1. | Small | Low | Worth it for HTTPS installs, for the first load after an upgrade |
| 6 | **Fewer modules per page.** Give `/panels`, the editor and the panel run their own entries, and load Settings on `/` when it opens. | Estimate: `/panels` 252 to 196 modules or fewer, so about 20% off the first load over HTTP. | Medium | Medium | Do it after 1 to 4 |
| 7 | **Hold first paint until the modules have run** (`blocking="render"`). | Little time. Removes the half-built first frame, and `/` shift goes from 0.10 to 0.06. | Very small | On a cold HTTP load at 20 ms, first paint moves from 148 to 1,164 ms. | **Owner decision**, and only after fix 1 |
| 8 | **Know a panel's theme before first paint**, for example keep it by panel id in the browser. | Not built. Removes the cross-fade after the first visit. | Small | Low | **Owner decision**: it adds a stored name |
| 9 | Gzip API replies and the hello. | Not measured. Matters for large routers on slow links. | Small | Low | Later |

Suggested order: 1, 2 and 3 together, then 4.

**After fix 1, the first load of each new build stays slow over plain HTTP** (about 1.3 to 1.9 s at 20 ms), because the number of files is the limit there. The real cures are HTTP/2 through a TLS proxy, fix 6, or joining files. Joining files needs an exception to the no-build rule, so it is an owner decision. I do not recommend it before fix 1 has been tried.

A single page app would also remove the reloads, but it is a large rewrite. Fix 1 with fix 3 already gives 0.2 to 0.3 s for most moves.

## 5. What I could not measure

- **The owner's real setup.** I do not know its round trip, or whether it uses plain HTTP or a TLS proxy. These decide which column in section 2 applies.
- **Real devices.** All runs were headless Chrome on a 4-core cloud machine. No Safari, Firefox, tablet or phone.
- **Bandwidth.** Only latency was added, so byte sizes cost nothing here.
- **The HTTPS service worker alone.** Runs with the worker blocked failed at sign-in and were dropped. Plain HTTP on localhost stands in. Part of the HTTPS time is the Node test proxy, so HTTPS at 0 ms reads too slow.
- **A true first load over HTTPS with fix 1.** The "cold" runs cleared the HTTP cache but not the worker's cache, so cold HTTPS numbers for versioned builds are too good. They are in results.md and are not used as a gain above.
- **Back button.** Chrome did not restore either page from its back/forward cache, and gave only the reason "masked". The open WebSocket is a likely cause, but this is not proven.
- **Font swaps.** None was visible in the warm filmstrips I looked at. Cold ones were not checked.
- **Fixes 2, 6, 8 and 9** were not built. The experiment patch is a trial: it ran no test suite, and it did not cover several routers, Public panels or link keys.
- Runs in a latency pair shared the machine. Zero-latency runs were alone, apart from idle test servers.
- Large parts of the long agent docs were searched, not read in full.
