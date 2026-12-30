# Panel notes, 2026-12-30: spec for the cloud run

Source: the owner's notes after a user could not save a panel in the studio. "Owner" marks an answer they gave. "Decided" marks a choice made from the code and the standing rules, listed in the PR for their review.

## Rules of the run

- One orchestrator. It makes `integration/panel-notes` from `origin/main` and brings this file onto it. Each stream works on its own branch from there and merges back as soon as its local checks pass.
- Each implementer drives the `tdd` skill: one failing test, the least code that passes it, then the next. If the skill is not installed in the cloud, follow that loop by hand.
- Test seams (Owner approved): the pure rule modules in `web/test/*.test.mjs`, the REST API in Go, named `TestChrome*` checks for clicks, focus and layout, and the manual page tests. No test at another seam.
- AGENTS.md is the law, above all: Buttons stay in place, kit wins everywhere, Sode CSS is layout only, the 1000-line cap (`paneleditor.js` has 918 lines and `gridpanelrun.js` 952), docs/ste.md, GLOSSARY.md. A new kept look needs an owner decision, so find a kit part instead.
- Run `go test -short ./...`, vet, staticcheck, the Node tests, Prettier and ESLint, and only the browser checks added or changed. CI runs the rest.
- Models for subagents: opus for large work, sonnet for small and well-specified edits, haiku for lookups, fable for review.
- PRs and merges into `integration/panel-notes` do not wait for CI.
- Comments in code are short and say why, never what. No issue or PR numbers in them.
- Simulator only. Never contact a real router or a live Sode server. The names in tests and pictures are invented.
- At most 4 implementers at once, never two on the same files. Streams 1 and 2 share `paneleditor.js`, `gridmodel.js` and `editorcell.js`, so land the save fix (1.1) first, and sequence the items that share a file. 2.4 (Show ID) and 3.3 (Name position) both add a cell field in the same files (`editorcell.js`, `panelview.js`, `panels.css`, the server's cell checks, openapi.yaml, docs/api.md): one implementer does them, one after the other.
- Each user-visible change has a bullet in `changelog.d/`. Update the docs, the GLOSSARY and the manual in the same change. Never bump the version.
- Finish with one PR from `integration/panel-notes` to `main`, disclosure badge first (see Finish). Do not merge it and do not turn on auto-merge.

## Stream 1: saves, errors and warnings

**1.1 The save that failed.** Two causes give this same refusal. The picture does not show which one the user met, so fix both and say so in the PR.

Cause A: `place()` in `web/gridmodel.js` writes `n` but no `router`. `applyExtend` uses it for a drag of the corner grip. With two or more routers, each dragged cell has no router, so `blankLayoutRouter` (internal/app/storedrefs.go) refuses the save with `router_needed`. Reproduced in Node: extending two source cells with router `abc` gives cells with `n` and no `router`. With one router the server fills it in, and Find always sets the router, so a panel built with Find saves.

Cause B: `noRouterProblem` also refuses a cell that has `levels` and no `router`. `setKind` removes `n` and `router` but keeps `levels`, so a change of Type after a level choice makes such a cell. Levels set on a Source or Destination cell with no item yet do the same.

- The rule to hold and test: no cell leaves the editor with `n` or `levels` and no router. Decided for cause B: a change of Type to a kind with no levels removes them. A cell with levels and no item yet must save, so give it a router, or change the server's rule for an unassigned cell. Read docs/agents/panels.md and `levelsByRouter` before you choose. The levels must be right for the router of the item that the user picks later.
- An extended cell takes the router of the cell it continues. The step between the last two numbers counts only when both are on the same router, else the step is 1.
- The drag tip (`gripTip`) must name the cells on their own router.
- A cell pasted, merged or made from a template keeps its router too: check each path and add a test where one is missing.
- A user can have an unsaved panel open that holds such cells, but a page reload loses it, so no repair of old cells is needed.
- Test: the rule in Node, and a browser check with two routers that fills by the grip, saves, and reads the stored routers back.

**1.2 Errors that help.** The note read "Sode has two or more routers. Give each item its router, with a uid from GET /api/v1/routers Changes kept."
- The REST message stays useful to an API caller. The editor shows its own words, by error code, for a person: what is wrong, which cell (Page, row, column and its name), and what to do. No API path, field name or uid shows in the editor.
- Before it sends, the editor finds cells with a number or levels and no router while Sode has two or more, and names them. It selects the first one, so the user sees it.
- Go through every refusal that a panel save can get (`checkPanel`, `validatePanel`, `failWith`, rights, scope, artwork, size, name, link name) and give each a sentence a person can act on. An unknown code still shows the server's message.
- Join sentences with correct punctuation. "Changes kept." must say that the panel is not saved: for example "Not saved. Your changes are still here."
- A failed save shows as a kit error note or alert, not as plain grey text, in room that is already there.

**1.3 No Take button.** Decided: a Buttons panel that is not Instant (a missing `settings.mode` is Take) whose enabled Pages hold no Take cell asks before Save: "This panel has no Take button. Users can stage a route but cannot take it." Buttons: Save anyway, Cancel. It asks on each save by a person while that is true, for all ways to save (button, Ctrl+S, Live Editor, Authentication mode). A panel with only display, Page or Preset cells needs a look at the code: warn only when something on it can be staged. Cancel makes `save()` return a text that is not empty, since `''` reads as saved and the Authentication mode switch would keep the new mode. A Grid panel and mode Instant never ask. If some enabled Pages have a Take cell and others do not, do not ask.

**1.4 Dismissing a lost-instance toast keeps the selection.** `leave()` in `paneleditor.js` drops the selection on any press outside the grid. A press or focus in the toast stack (`.sode-toasts`, `panelwatch.js`) or in the Lost link banner must keep it, and the menu stays as it was.

**1.5 Leaving with unsaved changes.** Added 2026-12-30, relayed by the owner's planning session. The owner's words: "Leaving with unsaved and the press again needs a more clear warning". Now the first try puts "Unsaved changes. Choose again to discard." in the small status line, and a second try throws the edits away (`discardAsked`, `mayLeave`, the `ed-pick` change and `popstate`).
- Decided: one kit dialog replaces that for each way to leave inside Sode: another panel in the picker, New panel, the bar's links (Home, Panels, Settings), Back and Forward, and the Live Editor's own way out. A second try never discards by itself.
- Title: "Save your changes?" Text, fitted to docs/ste.md: "<panel name> has changes that are not saved. If you leave without saving, they are lost." An unsaved new panel says "This new panel is not saved."
- Buttons: Save and leave, Leave without saving (`bl-btn--danger`), Stay. Esc is Stay. Focus starts on Stay, or on Save and leave if that is the rule of the other dialogs in Sode. No danger button comes under the pointer that opened the dialog, and the second press rule (`guardNext`) holds.
- Save and leave runs the normal save, with the No Take warning (1.3) and the errors (1.2). If the save fails or the user cancels, the page and the edits stay, and the error shows.
- Stay puts the picker and the address back as they were. A read-only panel, or one with no edits, never asks.
- Closing the tab or a reload keeps the browser's own prompt. A choice in the dialog must not make that prompt appear a second time.
- The dialog is its own small module, since `paneleditor.js` is near the cap. Settings has its own warn-once rule: leave Settings as it is.
- Update the docs and the manual where they describe the old behaviour, and the changelog fragment.
- Tests: a TestChrome check for the picker, a bar link and Back, each with Stay, Leave without saving and Save and leave, and one save that is refused and keeps the page.

## Stream 2: the editor's popup and selection

**2.1 Never cover the selection.** The menu and its flyouts (Type, Find, Artwork) must not overlap the selected cell or cells. They can go over the rest of the app, the sidebar and the header too, when no other place is free. Order of preference: right, left, below, above, in the grid area; then the same over the rest of the window. Flyouts count: `fitSub`, `fit()` in `editorfind.js` and `flyoutShift` now move a flyout back over the selection. When the selection is so large that no place is free, use the place that covers least, and keep it off the anchor cell. Put the choice in one pure function and test it with rectangles: corner cells, a full row, a full column, all cells, Scale 150, a narrow window. The menu must not jump while a user types in Find.

**2.2 Fill order.** Users took the snake buttons for "move one over". The order buttons leave Find's foot. A "Multi-select" menu item holds them, with words beside each icon (the names in `FILL_ORDERS`) and a line that says what they do: "The order in which Sode fills the selected squares." It shows only when the selection has more than one square, or the last action was a drag of the corner grip. A single merged cell counts as one. Any other action ends the "after a drag" state. Its flyout obeys 2.1. The Artwork tool uses the same order, so it uses the same menu.

**2.3 Cut, Copy, Paste, Delete.** A row of four kit buttons floats directly below the popup, as part of it, for mouse users. Each has its icon, word and key. They run the same commands as the keys (`gridCommands`, `clearSelection`), one undo step each, and the same status lines. Cut, Copy and Delete are disabled with no cell selected.
- Paste needs a clipboard read. On plain HTTP the browser has no `navigator.clipboard`, and Sode is often served that way. Keep the last block that this page copied or cut, and paste that when the browser gives no clipboard. Say so in the status line only when both fail.
- Paste stays enabled, since the page cannot know what the clipboard holds.
- The row is part of the box that 2.1 places.

**2.4 Show what a cell holds.**
- Owner: in the editor grid, each Source and Destination cell always shows its ID beside its kind icon. The ID is the number that people see, with the router prefix (`numText`, for example A.12). It never replaces the name, and it stays readable on a small cell.
- Owner: a per-cell switch "Show ID", beside Hide text in the Cell tab, shows the ID on the live panel too. Off by default. Stored on the cell as a new optional field, checked by the server, kept by copy, paste, templates and Push, and in openapi.yaml and docs/api.md. It works for a selection of several cells.
- At the top of the popup and at the top of the Cell tab: a read-only block with ID, Name and Type (the kit's `bl-kv`). Name is the router's name now, and the caption shows as its own row when there is one. A Preset shows its name and scope, a Go to Page cell its Page. A cell that needs no ID shows no ID row. For several cells: the count, the shared Type or Mixed, and the range of IDs.
- The block has a fixed height in the popup, so its text never moves the items under it.

**2.5 Rename.** The toolbar's Rename moves focus to the Name field of the Panel tab, and people do not see it. Decided: the button says "Rename in sidebar" with an icon from the kit's sprite that points to the side. After the press, the field is scrolled into view, focused and selected, and it gets a short highlight from a kit class or kit state. With reduced motion the highlight does not move. Do not add a new look: if the kit has none that fits, use its focus ring and say so in the PR. The Page Rename button keeps its place.

**2.6 One Mode control.** Added 2026-12-30, relayed by the owner's planning session. The owner's words: "The enable take mode in panel editor is two steps but it should be one, combine the take mode and behavior toggles."

Now the Panel tab (web/editorpanel.js, Behavior) of a Buttons panel has Mode (Stage + Take, Instant) and under it Take button behavior (None, Hold, Twice). Make it one control with four choices (Decided): Instant, Take, Hold to Take, Press Take twice.

- Each choice has a short hint that says what a press does. If four do not fit the sidebar in one row at Scale 150, use the kit's select, not smaller text.
- The stored fields do not change: `settings.mode` and `settings.guard`. A choice writes both in one edit, so one editor undo takes it back. Instant writes `guard: none`. A stored panel with Instant and a guard shows Instant and is not written until someone changes it.
- A Grid panel keeps its three choices, since it has no guard. Use the same words for the same thing in both lists.
- The warning for a missing Take cell (1.3) must agree: its words name the choice as the control shows it.
- Update the words in the manual, docs/panels-design.md, the MCP help and the save errors that name Mode or Take button behavior.

## Stream 3: the live panel page

**3.1 Instances get an ID of their own, and Instance name is off by default.** Owner: the setting is off for new panels, and Undo must not depend on the name.
- "Ask users to set an instance name" is off on a new panel: the editor writes `askInstanceName: false` in a new panel. A stored panel with no value keeps asking, as now (`panelAskNameKey`), and so does a POST from another API caller that leaves it out. An existing panel does not change.
- Each browser makes a random instance ID once (`crypto.getRandomValues`, since `randomUUID` needs HTTPS), keeps it in `localStorage` and sends it with each panel call beside `X-Sode-Instance`. History stores it with the take. Undo, undone and the Undo cell's `next` match the ID first. An entry or a page with no ID uses the name, as now.
- With the ID, Undo works on a page with no name. Remove the "Undo needs an Instance name" state where it can no longer happen, with its texts and its test, and change the GLOSSARY and docs/agents/panels.md to match.
- The ID proves nothing: it is what the caller says. It never leaves the server, not in History, the Communication Log view, exports, the monitor or the hello, because someone who reads it could undo that page's takes. Check the length and the characters. Add a test that no answer holds it.
- Scope it to the panel: one ID in two panels does not undo across them, as now. Look at the Public panel case: there each page has the address as its name.
- One browser can hold pages opened with `?instance=A` and `?instance=B`, which are separate instances now. Keep one ID for each `?instance=` name and one for the stored device name, so they do not undo each other's takes. Test two such pages in one browser.
- An instance that is renamed, or sent to another panel with Assign, keeps its ID, also when the address is rewritten.
- New persisted and sent names need the owner's approval by AGENTS.md. Use `X-Sode-Instance-Id`, the localStorage key `sode-panel-instance-id` and the History field `instanceId`. List them in the PR under "Names to approve", and put them in docs/persisted-names.md if that file lists such names.

**3.2 The placeholder.** The Instance name field shows "Lobby tablet", which reads like a value. Remove the placeholder. The label stays "Instance name". Where there is room, a hint outside the field says what it is for: "A name for this instance, for example Lobby tablet."

**3.3 Name position on cells with artwork.** Owner: a cell setting "Name position" with Below, Above and Over art. Below and Above draw the art at full strength, in the room that the name leaves. Over art is the present look, dimmed behind the name.
- A stored cell with no value keeps Over art, so every panel looks the same after an update. New artwork put on a cell that had none starts as Below: the editor writes the value.
- Default artwork: look at how `withDefault` joins. A cell that only gets artwork from the default and has no value keeps Over art.
- Hide text still wins and gives the art the full cell. Name position is disabled while text is hidden.
- It works on image, icon, Icon B and a merged cell, in the editor grid, the preview in the Cell tab, thumbnails and the live page. A Grid panel's names are not cells: leave them.
- Long names, Scale 150 and a small cell: the name never gets cut to nothing and the art never overlaps it.
- `kitlook.test.mjs`: full strength is the absence of the dim, so no new look is needed.

Addition to 3.3, 2026-12-30, relayed by the owner's planning session. The owner's words: "Add the hide/top mid bottom label selector to the art popup too". Where it differs from the text above, this wins.
- One selector labelled "Label" with four choices: Hide, Top, Middle, Bottom. It replaces the Hide text button and the separate Name position control. Hide is the present `hideText`. Top is Above, Middle is Over art (the present dimmed look), Bottom is Below. The defaults stay: a stored cell with no value shows Middle, and new artwork on a cell that had none starts as Bottom.
- It is in two places: the Cell tab's artwork control (`web/editorart.js`) and the smart menu's Artwork flyout (`web/editorarttool.js`). Build it one time and use it in both. A Grid panel's rows keep their Hide text control, since their names are not cells.
- In the flyout it acts on every selected cell that has artwork, its own or its Default artwork, as one undo step. It previews on hover and focus as the icons there do, and the note says how many cells it changes and skips. The rule goes in `web/arttoolrules.js`. The shared value shows as pressed, and none is pressed when the cells differ. With no artwork in the selection it is disabled and keeps its room.
- Clear artwork also clears the stored position. A choice of Top, Middle or Bottom shows a hidden label again. Keep the `hideText: false` rule against a default that hides the text (`withDefault`).
- Tests: the rule in Node (mixed selection, default artwork, Hide then Top), and one TestChrome check that sets it from the flyout on two cells, undoes it once, and reads it back after a save.
- The manual and the changelog fragment match.

**3.4 The Offline message.** Now: "Sode is not answering… Presses do nothing." It must say what happened, that nothing was sent, and what to do. Decided words, to be fitted to docs/ste.md: for the server, "Sode does not answer. The routes on the router stay as they are. This page connects again by itself. If it does not, tell your engineer." For the router: "Sode cannot reach the router. ..." in the same form. For one of several routers, `routersDownText`: name the router, and say that its cells are off until it is back. Check it at 320 px and Scale 150: all of it can be read.

**3.5 Update messages on a phone.** `.sode__banner-body` in the panel foot is one line with an ellipsis. On the phone layout the full text must show in each state of `bannerLine`, with Snooze and Apply now at their full size. The foot has one height so that no cell moves (panels.css). Keep that rule: use two lines in a fixed room, or shorter words, and never let the banner push the cells. Check 320 px, Scale 150, with a status shown at the same time.

**3.6 Updates with no delay.** A panel setting "Apply updates immediately" in the Panel tab, off by default. Setting key `updateNow`, checked by the server, in openapi.yaml and docs/api.md. When on, an open page applies a new copy at once, with no countdown. Decided: a take in flight still ends first, and staged routes still hold the update until they are taken or cleared, since a cleared stage could surprise a user in the middle of work. The value of the new copy decides, so turning it on takes effect with the save that does it. Push and templates treat it as they treat the other panel settings. `updateStep` holds the rule, tested in Node. List `updateNow` and the cell fields under "Names to approve".

**3.7 One offline alert, one set of actions, and a stop for one instance.** Added 2026-12-30, relayed by the owner's planning session. The owner's words: "Make the device offline alerts consistent with the home page and elsewhere cards. Add a stop notifying for this instance." "Cards" is read here as the toast, the Home banner and the other cards with actions. The PR says so, so that the owner can correct it.

What is there now: one outage shows in three ways, all from `web/panelwatch.js`. A toast on every page (`toast`) has only Dismiss. A banner on Home, on both layouts (`bannerNode`), has Open panels and a Clear menu ("Clear alarm for now", "Stop notifying for this panel"). A badge on pages with no banner (`setBadge`) has no actions. The words differ too: the toast says "lost an instance" and "no contact for", the banner says "stopped responding". `clearNote` says "this panel" also when the row is one instance.

One alert:
- The toast, the Home banner and the badge's page use the same title, text, icon, tone and names of actions, from one place in `panelwatchrules.js`. A panel that is offline is an error. One lost instance of a panel that still has others is a warning, on Home also.
- The toast gets the actions: Open panel, Clear for now, Stop notifying for this instance, and Stop notifying for this panel. The Home banner gets the same ones. Use the layout of the app's other cards with actions (`web/approvalcards.js`: the text, then a row of buttons at the end), from kit parts. No new look in Sode CSS.
- Home does not show the same outage two times. If the banner has it, there is no toast for it there. A return ("is back") is still a toast on each page (Decided).
- With two or more outages, Home lists one row for each, and each row has its own actions. A long list scrolls in its box, by the big scroll bar rule. The present Clear acts on all of them at once: keep one "Clear all for now".
- An action on one page takes the alert away on all of this user's open pages, as `panelAlarm` and `panelsOffline` do now for the banner. A toast must go too.

Stop notifying for this instance:
- For a user who watches only the instance, it ends that watch, as `stop` with `instance` does now in `serveAlarm`.
- For a user who watches the whole panel it is new. There is no way now to leave one instance out, and `serveAlarm` refuses an instance that the user does not watch by name. Store a list of left-out instances for the user and the panel beside the watches in `panelwatch.yaml`. `watchersOf` and `offlineFor` leave them out. Other instances of the panel still notify. The panel going fully offline still notifies (Decided), and the alert's words then say that it is the panel.
- It must be easy to undo. On `/panels`, the "Notify me" box of that instance in Open now shows as off, and ticking it brings the notices back. Look at what that box shows now for a user who watches the whole panel: it must be true for them also.
- A rename of the instance moves the left-out entry, as it moves the watch now. A deleted panel or user drops it.
- Only the user's own notices change. Keep the server's checks: `ownUser`, `mayWatch`, no names or addresses to a reader who gets the alias (`instNamed`, `instAlias`).
- An older `panelwatch.yaml` loads as before.

Rules: a press that needs a second press in the same place calls `guardNext`, and no button moves under the pointer when an alert comes or goes while a pointer is down. Add a `TestChromeButtonsStayInPlace*` case. The buttons fit on the phone and at Scale 150 with a long panel name and a long instance name.

Tests. Node: the words and the actions for a panel, an instance, both, and many. Go: a whole-panel watcher who left out one instance gets no notice for it, gets one for another instance and gets one when the whole panel goes offline; the entry is still there after a restart; a rename moves it. TestChrome: stop from a toast on a page that is not Home, and see it leave Home also.

Update the manual, docs/panels-design.md (Monitoring) and the changelog fragment. Add each new stored name to "Names to approve".

**3.8 Panel text size: Small, Medium, Large.** Added 2026-12-30, relayed by the owner's planning session. The owner's words: "Panel text size doesn't appear to work on some devices and phones. I'd like that to be a small med large overall size for the panel."

The cause, from the code (check it on the screen first):

- Buttons panel: the text is `min(max(1em, 11cqi * size), 20cqi)` in web/panels.css. In a small cell the 20cqi cap (14cqi for the small line) is under 1em already, so the size changes nothing. On the phone the `--bl-text-2xs` floor then wins too. So the setting works only in large cells.
- Grid panel: `settings.fontSize` sets `--panel-fs`, and no Grid CSS or module reads it. It does nothing there, but the Panel tab shows it.

What to build:

- In place of the percent field, one control "Text size" with Small, Medium and Large for the whole panel. Each step must make a difference that a person can see, on each layout and each cell size: a tablet, a phone with 8 columns, a merged cell, a Grid panel. So the cap and the phone's floor scale with the size too. Medium looks as 100% does today.
- Store it in `settings.fontSize` as it is now, one number for each step (Decided: start from 80, 100 and 130, and set the numbers from what you see). A panel with another number keeps its look until someone picks a step. The control then shows no step as picked and says "Custom size, 115%". No new stored name.
- On a Grid panel the size applies to the names, the numbers and the header of the grid, and not to the viewer's Scale. A name that does not fit is cut as it is now, with its full name in the tip.
- The cell's own Font size stays a percent in the Cell tab, and it must work in small cells too, by the same fix.
- Text must not run out of a cell or over the artwork, the ID (2.4) or the Label (3.3). A long name breaks as now. What does not fit is cut at the cell's edge, never over another cell.
- Test it with a measured size: a named TestChrome check reads the computed font size of the same cell at each step and wants Small < Medium < Large, on the desktop and the phone layout, for a panel of 8 columns and for a Grid panel.

## Stream 4: Assign, manual and icons

**4.1 Assign needs no PIN recheck.** Owner. `lastingKeyFail` (internal/app/panelclient.go) asks a recheck for an Assign to a panel with its own client. Leave that one check out for Assign only. All its other checks stay: a user with a PIN, the scopes, and Rights within the caller's own. Making a panel key or a setup link by hand still asks. Keep the test for those, and add one that proves Assign refuses a caller without the Rights. The new key goes only to the instance and never to the caller: assert that. Update docs/agents/users-locks.md and the API docs.

**4.2 Manual version.** Decided: each manual page shows the Sode version that it is for at the top of `<main>`, for example "For Sode Beta 2.0.0", as a kit hint. `web/test/manualframe.mjs` writes it from `internal/app/version.go`, and `manual.test.mjs` fails when it is out of date. The pages also work from GitHub Pages and `file://`, so it is in the HTML and not fetched. RELEASING.md tells the release to run the generator.

**4.3 The Manual button.** Home has Manual only in the Lock menu, by a rule in `panelsbar.js` (`PAGE !== 'main'`) with no reason recorded. Show the book icon on Home as on the other pages, and take the Manual row out of the Lock menu on every page that has the icon. On the phone layout, where the header has no room for it, keep it in the menu. Look at the header at 1024 px and Scale 150.
- "Open it in a new tab": the icon has `target="_blank"` and the menu uses `window.open`. Both should already do it. Add a browser check that a real press on each opens a new tab and leaves the page. If one does not, fix it. Report which it was.

**4.4 Search words for icons.** The icon search (`artFilter`, `pickerSections`, `editorarttool.js`) matches names only. Add a map from an icon name to more words, in its own small module, used by both pickers. Owner: `video` also finds with camera and film, and `rotate-ccw` (and the other turn icons) with tape. Give each icon in `ART_ICONS` the words that broadcast people use, for example: tv and monitor: screen, display, multiviewer, program, preview; film and clapperboard: movie, clip, slate, VT; video: camera, film, cam, PTZ; refresh and rotate: tape, replay, VTR, EVS, reel; mic: microphone, audio, talent, lav; headphones: comms, intercom, IFB, PL; radio: RF, wireless, tally; cast: stream, encoder; globe: remote, web, feed; cable: SDI, fiber, tie line; layers: graphics, CG, key, overlay; image: still, slate, logo; users: guests, audience, talent; projector: LED wall, stage; layout-grid: multiviewer, quad. A match on a name comes before a match on a word. The tip shows the icon's name as now. Test that each key of the map is a real icon. If the vocabulary scan flags a search word, add a `vocabAllow` entry with its reason, as `settingsindex.js` has.

## Stream 5: History on the main page

**5.1 Find or Filter in the History search boxes.** Added 2026-12-30, relayed by the owner's planning session. The owner's words: "Main page history filters should get the find/filter buttons like grid". Now the two boxes over History (`data-search-src` and `data-search-dst` in `web/index.html`) only filter. On a Grid panel (`web/gridpanelfindbox.js`, rules in `web/gridpanelfind.js`) one switch says Find or Filter for both boxes. Find marks the matches in place, and Previous and Next step through them with "3 of 12". Filter shows only the matches.
- Give History the same: the same switch with the same words, the same step buttons and count, and the same keys where they are free (Enter and Shift+Enter, Ctrl+/ for the mode). Read docs/agents/web-layout.md and docs/agents/history.md for the keys in use. The boxes are comboboxes with a list, so Enter still picks from an open list. Where a key clashes, the present History key wins, and the PR lists it.
- Decided: the mode starts as Filter, as the boxes do today. The mode lasts for the visit, as on the Grid.
- In Find, all rows that the filter sets allow stay in the list. The matches get the mark that the Grid uses (an existing kit state or an approved kept look, no new look), and the current one scrolls into view. With text in both boxes a match is a row that fits both. A match inside a closed Group opens it or marks the Group: choose what fits `buildRows`, and say which.
- History loads in pages. Next at the last loaded match loads older pages until it finds one or reaches the end, with a limit and a busy state. The count must not claim more than it knows: for example "3 of 12 loaded". A new take at the top must not move the current match under the pointer (rowguard.js).
- The placeholder and the accessible name change with the mode: "Find a Source" or "Filter by Source".
- The Filters button, the filter sets and the Filters dialog do not change. The preference "Search in History uses filters" holds in both modes.
- Share the code with the Grid where it is the same part, such as the switch. Do not copy it.
- Buttons stay in place: the switch, the steps and the count have their room from the start, so a typed letter moves nothing and the row of boxes keeps its height. On the phone use the two named choices, as the Grid does there. Look at 1024 px, 320 px and Scale 150.
- Tests: the find rule in Node (both boxes, Groups, a match on a page that is not loaded), and TestChrome checks for the switch, the steps and that no control moves.
- Update the manual (History), F1 and shortcut lists if they name these boxes, docs/agents/history.md and the changelog fragment.

**5.2 Round corners on the main page's level block.** Added 2026-12-30, relayed by the owner's planning session. The owner's words: "The home page main level chips should have the 4 rounded corners like the mini version."
- Measured on the running page: in a History row the small level grid is a kit button (`sode__bar-pick`, web/desktophistory.js), so it has the kit's control radius (8 px) and `overflow: hidden`. The block has four round corners and the squares inside stay square. The main page's picks (`#lvl-pick`, `sode__levels`) have four sharp corners.
- Round the four outer corners of the block, not each square, with the same radius token (`--bl-radius-control`). The squares, their size, their gaps and their place do not change.
- Do the same for the level strips under the boxes (Sending to, Currently on), which are the same block at the same size, and for the phone's level picks where they form one block.
- With 17 levels the first square is two rows high, so it has both left corners. When the last row is not full, or the block wraps in a narrow window, round the corners of the squares that are really at the outside, so no corner looks cut or missing. Check 1, 5, 8, 16 and 17 levels.
- Prefer a kit part or a kit utility for the radius. If the kit has none that fits, add one narrow `ALLOW` entry in `web/test/kitlook.test.mjs` with the owner's words and the date, and an addendum to ADR 0015, since it says that the swatch has no corners. Both say that the words came through the planning session, and the PR lists the entry for the owner to confirm. Update the comment in `web/sodeparts.css` and docs/color-roles.md if they say the same as the ADR.
- Look at it in dark and light, with levels on and off, at each Density and at Scale 150. The round corners must not cut a keyboard focus mark.

**5.3 and 5.4: the Grid popup.** Added 2026-12-30, relayed by the owner's planning session. The owner's words: "We need a capture status mode in the grid editor where selecting inputs or outputs will enable the save a preset button. This way I could, without having to find their current sources, select 10 destinations and create a preset. Also, selected dests in the grid editor, their selection order number needs to move a few px right to be out of the way of the selection bar." "Grid editor" is read here as the Grid popup (`web/gridpopup.js`), the one grid with a Save as preset button. The PR says so, so that the owner can correct it.

**5.3 Capture status.**
- Now, Save as preset in the popup saves what Take would take, so it is off until a route is staged or the boxes hold one (`saveWhy` in web/desktop.js). To keep the present state of 10 destinations, a user has to find the source of each.
- Add a "Capture status" toggle to the popup's bar, beside Save as preset, desktop layout only, since the phone has no Save as preset. It uses a kit toggle look and `aria-pressed`. Its tip: "Pick destinations or sources, then save what they have now as a preset. Nothing goes to the router."
- While it is on, picks on the bars decide what is saved. Click, Shift, Ctrl or Cmd, drag, Space, `x` and the search work as they do now. A picked destination gives its present route. A picked source gives every destination that it feeds now. With both, the preset holds all of these, each destination one time (Decided).
- Levels: only the levels in the popup's Levels box. A destination with different sources on different levels gives one preset item for each, as `planItems` already makes them.
- The source of the state is the live tally, read when the user presses Save as preset. The dialog shows its usual preview (`planPreview`), so the user sees each route before the save. After it opens, a tally change does not change its routes.
- Build it as a plan for `savePreset`, with a pure function in its own small module or in `presetsaverules.js`. Do not make a second save path. The name comes from `suggestName`.
- Reuse what is there: `dstNow` and `srcNow` (web/gridpanelnow.js) give the present routes of a destination and of a source on the given levels, and Add to preset uses them in `pressItems` (web/gridpaneladd.js). Build the capture from those two over the picked names, and add only what they do not cover: the names of what was left out, and tie lines. In Capture status a name press picks, as in the normal grid. In Add to preset it adds at once. Keep that difference clear in the words and in the GLOSSARY.
- What cannot be captured is left out and named in the dialog: a destination with nothing routed, with an unknown state, on a router that is down, or with a source outside the user's Rights. When nothing is left, Save as preset is off and its tip says why.
- A destination that a tie line feeds: save its real source with the tie lines, as `planItems` does for a route across routers, using the Via fields of the tally. If that is not known, leave it out and say so. Never save the tie line's own end as the source without saying it.
- Protects do not matter, since nothing is sent.
- While it is on, a press on a crosspoint stages nothing and Take is off, with the reason in its tip. Use the press policy that Add to preset uses (`pressMode`, `addPolicy` in web/gridpaneladd.js), so there is one way to do this. Routes that were staged before stay staged and come back when the mode ends. They are not part of the capture.
- It ends when the user presses the toggle again, closes the popup, or starts Add to preset. After a save it stays on and drops the picks, so the user can make the next preset. Esc keeps its order: search, picks, then close.
- Show the state in words in the bar, for example "10 destinations, 12 routes to save". The toggle, Save as preset, Take and Clear do not move and do not change their size.
- A key: only if a free one fits `gridpanelkeys.js`; else a Palette command, and none if neither is simple.
- Add the term to GLOSSARY.md, the manual (Presets and the Grid popup), docs/agents/presets.md and the changelog fragment.
- Tests: the pure rule in Node (10 destinations, a split by level, a picked source, both kinds, nothing routed, two routers, a tie line, a Levels box with a part of the levels), and one TestChrome check that picks destinations, saves, reads the preset back, and proves that nothing was sent to the simulator.

**5.4 The number on a picked destination.** The order number on a picked name (`data-n`, the `::after` rule at `.sode-gridpanel__dst[data-n]` in web/gridpanel.css) sits against the role bar, which gets solid when the name is picked. Move the number a few pixels to the right with a kit space token, so that it is clear of the bar and its ring. The name must not move, and the number must not touch it.
- Look at the Source bar too, and fix the same fault there if it has it.
- Look at one-digit and two-digit numbers, a long name, a pinned name and a held name, at each Density and Scale 150, and on the phone layout. The rule is shared, so look at a Grid panel page and the Live Editor as well as the popup.

**5.5 The /panels page shows saved changes with no reload.** Added 2026-12-30, relayed by the owner's planning session, which says that the owner approved it ("Add it"). The owner's words: "Start a spike to see if we can make the /panels page live updating with changes to layouts and created panels. Currently I have to refresh and at the beginning of a show they are often being built fast!" The spike is commit 1ba2f426 on `spike/panels-live`, merged into the integration branch. `/panels` already read the full list every 2 s and used only the online marks. Now it applies new, changed and deleted panels too, with no server change.
- What is there: `web/panelslive.js` (`liveChange`, pure) with `web/test/panelslive.test.mjs`; `applyLive`, `redetail`, the `edits` counter (drops a read that began before this page's own change) and `polling` (one read at a time) in `web/panelslist.js`; `TestChromePanelsListLive`.
- Keep these rules. The open panel stays open and is redrawn only when it changed. A deleted or unshared open panel says so, and no other panel takes its place. A held press or a name field in use waits for the next read. The page's own Notify me value wins over an older read.
- Review it as a spike. Look at: a sign-out or another user while a read is out, a read that fails, and the Share, Push and Assign dialogs open while someone else saves or deletes their panel. A dialog must not save an old layout over a newer one: check that the server refuses it, or fix it.
- Item 3.7 changes the Notify me box for one instance on the same page. This item goes first, and the watch rule above stays true for the left-out instances also.
- Look at the screen: a panel that comes in while the list is scrolled, a long list, an active Find and chips, the deleted panel's words, and the phone layout.
- Add the behavior to docs/panels-design.md, the manual page on panels and the changelog fragment.
- Not in this item: a smaller answer or an ETag for the list. A rough measure gave about 175 KB a read for 100 full panels, the same as before. The PR names it as a possible follow-up.

**5.6 The ID is a chip in the Source and Destination boxes.** Added 2026-12-30, relayed by the owner's planning session. The owner's words: "Incrementing source and dest on the home page is clunky because if I change A.123 Camera A manually to A.123 Camera B (edit one letter) it doesn't work because the id isn't right. I propose we split the id to its own little chip and search can work against chips and names."

Now a pick puts its whole label in the box ("A.123 Camera A"). An edit of the name then searches for the number and the name together (`labelPrefix` in `boxSearch`, core.js), so "A.123 Camera B" finds nothing.

- After a pick, the box shows the ID ("A.123", or "123" with one router) as a small chip at its start, and only the name is text. Use `sode-chip`, as the owner allowed for chips (ADR 0015). It is on the desktop and on the phone.
- An edit of the name drops the pick and its chip, and searches names with what is in the box, as if it was typed. So "Camera A" to "Camera B" finds Camera B. The router of the pick is searched first, then the others. A name that starts with digits ("4 ME 1") is still a name when it comes from a pick.
- Search works on both (owner): "123", "A.123", "A123", "Camera B", "A.cam" and "123 cam" find what they find now. A pasted or typed full label ("A.123 Camera A") still finds it.
- To change the ID: a press on the chip, or Backspace at the start of the name, turns the chip back into text ("A.123") with the cursor at its end and the name gone. Then one digit can change (Decided).
- Focus on a box selects as it does now, and typing over a selected pick starts a new search: chip and name both go. Copy of a whole pick gives the full label.
- Screen readers hear the ID and the name. The chip has a name that says what a press does, and it is not a Tab stop, since Backspace does the same.
- Keep as they are: +, Ctrl+Enter, lists, Last, Next, the armed add, the box's router button, a name that changes while it is picked (`readPicks`), the red invalid mark, the History fill, and the additional destination chips. Each of them reads or writes `input.value` as a label now, so find each use (`sel`, `typeRouter`, `textRouter`, `routerOfBox`, `pickTyped`, `useLast`, mobile.js) before you start.
- The boxes, Take, Clear, + and the chips' slots do not move or change size when the ID chip comes or goes. A long name is cut in the box, and the ID always shows whole.
- Other fields that use `combobox` (the tie line editor, swap, the presets editor, the History search) stay as they are, unless the same small change is safe there. Name what you left in the PR.
- This is on the main page, where a wrong pick is a wrong take. Test the rules in Node, and add TestChrome checks for: the one-letter edit, the ID edit, a digit-first name, two routers with the same number, and that Take never sends the old pick after an edit.
- Add the behavior to docs/agents/web-layout.md, the manual and the changelog fragment.

## Finish

1. Merge the streams. Run the fast group, the linters and the browser checks that the run added or changed.
2. Look, do not only test. Take pictures over HTTP of every page and dialog that changed: dark and light, Scale 130 and 150, each Density, a phone at 320 and 390 px, a long name, an empty cell, one router and two. Check each picture against this file and fix what is wrong. Attach or list the pictures in the PR.
3. Run `code-review` (or, if it is not installed, two fresh reviewers) against `origin/main`, for standards and for this spec, and fix what it finds.
4. Open the PR to `main`. The first line of its body is exactly:

   `[![DISCLOSURE: This was written by an LLM.](https://seth.fm/badges/written-by-ai.svg)](https://seth.fm/blog/ai-policy)`

   Then it lists, by item number, what was done, what was left out and why, the "Decided" choices for the owner, the names to approve, and the exact text of any failing check.
5. Fix CI until it is green. Leave the PR open.
