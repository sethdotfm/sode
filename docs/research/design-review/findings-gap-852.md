# Findings: gap captures, features and states with no finding (#852)

Slice: the features and states that `second-pass.md` lists as not reached, at 1920x1080 (the Live Editor menu at 1440x900, the size `liveGridPanel` sets).

Branch reviewed: `integration/design-review-overnight` at 206e7b9d, with the fixes for the first pass and #850 merged.

Method: three temporary browser checks on the `internal/app` harness (swp08sim, `simApp`, `paletteApp`, `startSimStoppable` for router down, `FireMode: "native"` for native mode). They took 55 screenshots and read text and scroll values from the page. Screenshots and scripts are in `.scratch/captures/852/` (out of git). Numbers are measured unless marked "from screenshot".

Reached:
- Features: the Grid popup on the main page, Palette, Broken items (banner, chip and the take confirm), Swap results and their review, Compact view, native fire mode on the main page, editor Templates, Checkpoint sets (Push dialog), the panel live-update countdown banner.
- States: Step in and Step out, an Approval after Approve (Free another user's Protect), the confirmed Remove router (staged, review, saved), Free, the Clear History result, the editor's unsaved state, the Live Editor Smart menu and pick, router down on a Buttons panel, the lockout countdown.

Not reached: preset and filter set Share links, Name moved items (the moved name was not marked: the config held only a Broken list), the Remove tie line result, Import with a file loaded, Restore with a new PIN. Router down was captured on a Buttons panel only.

What is good:
- C2-41 is proven fixed: with the simulator stopped, a Buttons panel shows "Offline" and "The Router link is down. Presses do nothing." over a blurred grid, with a red frame. /panels shows the Lost link banner with the reason.
- Swap: the dialog names both items under the numbers (DSM1, DSM3), lists the found preset ticked, and the review row reads "Swap destination 3 for 5 / No Swap / 1 item: Everyone 1".
- Remove router: the staged router gets a struck-through name, a "Remove on Save" badge, disabled fields and a Keep button. The saved page reads "1 router. 1 connected."
- Step in: the violet frame and the "Bo stepped in / Step out" tab are clear. Step out goes back to Ana at once.
- The countdown banner counts down (10 s, then 7 s) with Snooze and Apply now, and a shrinking amber line.
- Palette, the Push dialog and the Templates dialog follow the dialog rules (one primary, Close on the right, the answer in the footer).

Dropped as already covered: the Routers topic wider than the save bar (G850-03), the No Administrator command scroller (G850-11), Find items next to Only Broken (B1-23), the Clear History confirm buttons gap (B2-25).

## Main page

### G852-01: Compact view moves the patch block over a page banner
- **Where:** main page, Compact view, with the No Administrator banner shown; `compact.png` (compare `main.png`)
- **Kind:** layout, overlap
- **Severity:** high
- **Problem:** The "Sode" heading is drawn inside the red No Administrator banner, at about y 390 to 440 of a banner that runs from y 308 to 460 (from screenshot). compactcentre.js nudges `#patch-view` up to put the boxes at the viewport centre. `centreNudge` (`compactrules.js:5-13`) stops the nudge only at the viewport top (`-view.top`), not at the bottom of the parts of `.sode` above `#patch-view`. Every in-flow banner there (`#no-admin`, `#conn-degraded`, `[data-notsaved]`, the Broken banner) can be covered. A failure or caution message under the heading is a message the operator does not read.
- **Change:**
  - `web/compactcentre.js`, in `update()` before the `centreNudge` call (line 24): find the lowest shown sibling above the view and pass it:
    ```js
    // Banners above the block stay in view: the nudge never lifts the block over them.
    let floor = 0;
    for (const n of sode.children) {
      if (n === view) break;
      const b = n.getBoundingClientRect();
      if (b.height) floor = Math.max(floor, b.bottom);
    }
    const n = centreNudge(box, shift(view.getBoundingClientRect()), innerWidth, innerHeight, floor);
    ```
  - `web/compactrules.js:5`: `export function centreNudge(box, view, vw, vh, floor = 0)`, and the y clamp lower bound `-view.top` becomes `floor - view.top`. Add a node case to `web/test/compactcentre.test.mjs`: a floor of 460 with a view top of 470 allows at most -10 up.
- **Also check:** the Lost link banner (`--sode-down-h` is already in the padding) and that the boxes still sit at the centre with no banner (TestChromeMainCompact).

### G852-02: The take confirm of a Broken preset does not name what it leaves out
- **Where:** main page, fire a preset with one Broken destination; `broken-fire.png`
- **Kind:** content, edge case
- **Severity:** medium
- **Problem:** The confirm says "Take Source 1 Black to 2 destinations: 2 PVW and 4 DSM2?". The left-out "Destination 3 GONE 3: not on the router" is only in the Broken banner, and the dialog covers that banner from x 592 (from screenshot: the line is cut at "not on the"). `plans.js:135` leaves marked parts out of `warnings` on purpose, since the banner names them, but the banner is under the dialog when it matters.
- **Change:** `web/plans.js:135`: keep the marked parts in the confirm's warnings with their own words:
  ```js
  const warnings = r.missing.map((m) => `${what(m)}: ${marked(m.kind, m.n, m.router) ? 'Broken, left out of the take' : 'not on the router'}`);
  ```
  Check that the result banner after the take does not show the line a second time (if it reads `warnings` too, filter there instead).
- **Also check:** the phone confirm (`mobileconfirm.js`) and a Broken filter set.

### G852-03: Native fire mode does not say if the routes fired together
- **Where:** main page, router in native mode, a two-destination preset; `native-confirm.png`, `native-result.png`
- **Kind:** content, feedback
- **Severity:** medium
- **Problem:** The confirm and the result ("Success: 2 destinations", then the routes) are the same as in sequential mode. The one thing native mode is for, one Go for all routes, is not shown. When the router refuses the salvo, Sode falls back to one route after another (`internal/app/fire.go:118`, logged as "salvo fallback") and the page still shows the same Success. An operator who set native mode for a clean cut cannot see that the cut was not clean.
- **Change:** server: add `fired: "salvo" | "fallback"` to the take results of a native take (where `fire.go:118` logs the fallback). `web/plans.js:228-229`: after the title, add a line: `Fired as one router salvo.` or, for a fallback, `The router did not take the salvo. Sode sent the routes one after another.` A fallback uses kind `warn` (amber is caution, docs/color-roles.md).
- **Also check:** docs/agents/salvos.md (the log rows stay as they are) and the Grid panel result line.

### G852-04: The Grid popup opens scrolled, and source 1 is under the name bar
- **Where:** main page, Ctrl+E with CAM 1 and DSM1 in the boxes; `gridpop.png`, `gridpop2.png`
- **Kind:** layout
- **Severity:** low
- **Problem:** The popup's scroller opens at `scrollLeft` 79. Source 1 (Black) is at x 153 to 225, under the Destinations name bar, so the first column shown is "2 Bars" and the PGM crosspoint is hidden. The cursor column (13 CAM 1) was in view with no scroll. `aim` (`gridpanelrun.js:868-873`) calls `jumped`, and `jump` (`gridpanelview.js:605-613`) centres the cursor with `centreFor` every time.
- **Change:** `web/gridpanelrun.js:872`: the popup's aim scrolls as little as it can, like the arrow keys. Replace `jumped({ c });` with
  ```js
  ptr = null;
  setCursor(c);
  g.reveal(c);
  ```
  (`reveal`, `gridpanelview.js:585`, uses `scrollFor`, which keeps the offset when the cell is whole in view.)
- **Also check:** a pair far off screen still scrolls into view, and the cursor checks in TestChromeMainGridPopup.

### G852-05: An approved action names only the person who asked
- **Where:** main page, Trusted Ana frees an API client's Protect, Administrator Ada approves; `fa-approval.png`, `fa-freed.png`
- **Kind:** content, audit
- **Severity:** medium
- **Problem:** The result says "Protect freed / 3 DSM1, every level". The History row says "Free Protect 3 DSM1 by Ana". Nothing on the page says Ada approved it. The Inbox flow has "Approved by" text (`approvalcardrules.js:23`); the name and PIN Approval does not. The row of the API client's own Protect (#0) shows no author at all.
- **Change:** server: store the approver's name on the History entry of an action that passed an `approval` (first check if the Communication Log row already has it). `web/plans.js` result text: add `Approved by Ada.` as a second line. History row: `by Ana, approved by Ada`. For a client entry, show `by Desk` as for users.
- **Also check:** Clear History with an Approval, and docs/agents/history.md for the entry fields.

## Settings

### G852-06: "History cleared" shows on the hidden main page, not in Settings
- **Where:** Settings > Look and feel > History, Clear History, confirm, PIN; `clearhistory-result.png`, `ch-result.png`
- **Kind:** feedback
- **Severity:** medium
- **Problem:** After the clear, Settings shows the Clear History button again and nothing else. The answer goes to `showResult('done', 'History cleared for everyone', '')` (`settings.js:158`), which draws into `#result` inside `#patch-view` (`index.html:161`). Measured: `#result` holds the text with `offsetParent` null while `data-view` is `settings`. The person does not know if the clear worked, so the next step is to press it again.
- **Change:** `web/index.html:368`, in `#clear-step1` after the button, add `<span class="sode__hint" id="clear-done" role="status" hidden></span>`. `web/settings.js:153-158`: also set it:
  ```js
  const done = $('clear-done');
  done.textContent = `History cleared for everyone at ${fmtTime(Date.now())}.`;
  done.hidden = false;
  ```
  Hide it again on the next press of Clear History (`resetClear`).
- **Also check:** the phone Settings copy, and the other Settings actions that use `showResult` (grep `showResult(` in `settings*.js`).

### G852-07: The note for a router that nothing uses is amber
- **Where:** Settings > Routers, Remove… on an unused router, then Remove router B; `rr-confirm.png`, `rr-after.png`
- **Kind:** color role
- **Severity:** low
- **Problem:** "Router B is in no preset, filter set, panel or tie line." is good news, but it sits in `pb-note pb-note--warn` (amber, `settingsrouterdetail.js:336-341`). After Remove router B the same line stays under "Router B is removed when you save…": two amber lines where one says something. Amber is for caution only (docs/color-roles.md).
- **Change:** `web/settingsrouterdetail.js:336-341` (the `list` note): use `'pb-note'` when `lines.length === 0`, else `'pb-note pb-note--warn'`. Lines 313-320 (the removed note): leave out `el('p', null, head)` when `lines.length === 0`.
- **Also check:** a router with uses keeps the amber note and its list.

## Lock screen

### G852-08: The lockout wait does not count down
- **Where:** lock screen, five wrong PINs with Wait after wrong PINs on; `lockout.png`, `lockout-later.png`
- **Kind:** feedback, edge case
- **Severity:** medium
- **Problem:** The pad shows "Too many wrong PINs" and "Try again in 30 seconds". 3.6 seconds later it still says 30 seconds. It never changes, and nothing shows when the wait ends. The keys and the name box look ready for the whole wait. The text is the server's error, put in the note one time (`lock.js:485-491`, `lockrules.js:118-125`).
- **Change:** `web/lockrules.js`: export `waitSecs(note)`, which reads the seconds from "try again in N seconds" or "N minutes M seconds", and a `waitText(s)` that matches `waitWords` in `internal/app/pin.go:94` (keep in step, comment on both). `web/lock.js` `refused()`: when `waitSecs(w.note)` is above 0, start a 1 s interval that sets the note to `Try again in ${waitText(left)}`, and at 0 sets `Try again now.` and clears the interval. Clear it on the next key and on sign-in. Add node cases to `web/test/lockrules.test.mjs`.
- **Also check:** the lock pad on panel pages (the same module), the 1366x768 wrap fix from stream 8, and that the keys keep working (the server is still the judge).

## Panels

### G852-09: The live-update banner abbreviates seconds
- **Where:** a Buttons panel page after a PUT to the panel; `p2-countdown.png`, `p2-countdown-later.png`
- **Kind:** wording
- **Severity:** low
- **Problem:** "Applies in 10 s." and "Snooze 60 s" use the abbreviation "s". The lock pad says "30 seconds", and docs/ste.md rule 7 says write the words in full.
- **Change:** `web/panelupdate.js:50`: `Applies in ${secs} seconds.` (and `1 second` for 1). The Snooze label: `Snooze 1 minute`. Update `web/test/panelupdate.test.mjs` and grep `TestChrome*` for `' s.'`.
- **Also check:** the Grid panel page's copy of the banner.

## Proposed follow-up tickets

No running ticket grows. Each group touches its own files.

| Ticket | Entries | Main files |
| --- | --- | --- |
| Compact view keeps banners in view | G852-01 | web/compactcentre.js, web/compactrules.js |
| Take confirm and result say what really happens | G852-02, G852-03, G852-05 | web/plans.js, internal/app/fire.go, the History entry |
| Grid popup opens with no extra scroll | G852-04 | web/gridpanelrun.js |
| Settings answers stay in Settings | G852-06, G852-07 | web/settings.js, web/index.html, web/settingsrouterdetail.js |
| Lockout countdown | G852-08 | web/lock.js, web/lockrules.js, internal/app/pin.go |
| Seconds in full on the panel update banner | G852-09 | web/panelupdate.js |
| Gap captures, part 2 | (no entries) | Share links, Name moved, Remove tie line result, Import with a file, Restore with a new PIN, router down on a Grid panel |

Totals: 9 entries, 1 high, 6 medium, 2 low.
