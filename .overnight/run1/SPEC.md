# Run 1 spec: the editor popup, the Multiview picker and the known findings

Owner request, 2026-12-30. Base: `main` at a6c84f82 or later. Evidence and causes: `.overnight/LIST.md` and sethdotfm/sode#1071.

## Problem

- The editor's popup is 441 x 303 px for one cell. It shows keys that nobody needs there, spends four rows on three facts, and often ignores Escape.
- A person who turns on Multiview and does not want a ready layout has no way forward in the editor.
- A producer at the panel must know what "pip", "staged" and "viewed" mean. States differ by brown and rust tints and a small eye. A pip stays rust after the change is done, and reads as a failure. The artwork is behind the source name and makes it hard to read. On the Source Page, only a small line on the Back cell tells which pip changes.
- Seven findings from the owner's use of the beta are open. One of them stops people with a screen reader from signing in.

## Solution

Fix each cause. Make the popup small. Make Multiview work from the switch to the first take with no layout, no docs and no help. Make the picker clear to a person who has never seen a router.

## User stories

1. As a panel builder, I want a small popup, so that it hides little of my grid.
2. As a panel builder, I want the ID, name and type on one line, so that I read them at a glance.
3. As a panel builder, I want one Escape to close the popup from any place, so that I can trust the key.
4. As a panel builder, I want Cut, Copy, Paste and Delete as small buttons with no key text, so that the menu stays quiet.
5. As a panel builder, I want to turn Multiview on for the cells that I have, so that I need no ready layout.
6. As a panel builder, I want to make a Source Page from a Destination cell, so that I do not have to know that it needs a Back cell and a Take cell.
7. As a panel builder, I want to see which Destination cells open no Page yet, so that I know what is left.
8. As a panel builder, I want to choose a Page before the first save, so that no choice is locked for a reason that I cannot see.
9. As a panel builder, I want a ready layout to make the grid smaller when no Page loses a cell, so that the layout fills the screen.
10. As a first-time producer, I want the screen to say what to press first, so that I need no training.
11. As a producer, I want to see on the Source Page which window of the multiviewer I am changing, so that I do not change the wrong one.
12. As a producer, I want the word Next on a source that waits, so that I do not take it for the one that shows now.
13. As a producer, I want a finished change to look finished, so that I do not think that it failed.
14. As a producer, I want cameras, replay and graphics under their own headings, so that I find a source fast.
15. As a producer, I want artwork and words that never cover each other, so that I can read both.
16. As a color-blind producer, I want each state in words or shape too, so that color is never the only sign.
17. As a person with a screen reader, I want a real PIN field, so that I can sign in.
18. As a person with a password manager, I want it to fill my PIN one time, so that sign-in works.
19. As an operator, I want one held Enter to never send a take that is set to Twice, so that the guard means something.
20. As an operator, I want `A.` to list router A from number 1, so that I can browse one router.
21. As an operator, I want the Router button beside its box and a key for it, so that I can change the router without the mouse.
22. As an operator, I want "All levels" and "No levels" beside the level picks, so that I do not read "Select None" as "no takes".
23. As an operator, I want a long scroll in History to go on loading, so that I do not have to stop and start.
24. As an installer, I want the setup dialog to stay in place, so that Next does not move under my pointer.
25. As an engineer, I want History to say that a take came from a signed-out browser, so that I know who to look for.
26. As an operator, I want an open Confirm to say that the route changed under me, so that I do not undo the work of a colleague without knowing it.
27. As an operator, I want each refusal and each half-made take in view and in words, so that I do not think that a route is made.
28. As an installer, I want the Quickstart to give the version that it describes, with a setup code of my own, so that no stranger sets up my Sode.
29. As a new user, I want Sode's help to be called Docs in each place, so that Manual can mean manual control.

## Decisions

### Words
- "Docs" replaces "Manual" for the help pages in all UI text, docs, code names, folder (`web/docs`), addresses and tests. `/docs/` is the new address. `/manual/` and the old GitHub Pages address redirect, with the anchor kept. Old anchors stay valid.
- GLOSSARY.md: **Docs** (_Avoid_: manual, user manual). **Manual** is reserved for control by a person, in contrast to automatic control (_Avoid_: hand mode). Nothing in Sode is in hand mode today, so this adds the term only.
- In words that a producer sees, a pip is a **window**. "Pip" stays in code and in stored names. GLOSSARY.md records it. Names that come from the router, such as MV 3 PIP 1, stay as they are.

### Editor popup
- Top to bottom: one line of facts, one row of icon buttons (Merge or Unmerge, Cut, Copy, Paste, Delete), then the items Type, Find, Artwork and, when it applies, Opens Page and Multi-select. No key text in the popup. The keys still work, and `aria-keyshortcuts`, the tooltips and the shortcut list keep them.
- Limit at Scale 100 and Density 2: 240 px wide and 80 px plus 36 px for each item high. That is 188 px for a plain cell. The kit's parts keep their own heights: do not override one to meet the limit.
- The facts line for each case: one cell, `A.61 MV 3 PIP 1, Destination`. A kind with no router item, its kind and its text or Page. Several cells, the count, the shared kind or Mixed, and no ID ranges. The Cell tab keeps `cellFacts` as it is.
- One handler on the document closes the popup with one Escape and gives the focus to the grid while the popup shows. It leaves the key to an open dialog, an open select, the Live Editor and any part that has already used it.

### Multiview in the editor
- Opens Page is in the popup for Destination cells while Multiview is on, for one or many cells. Its choices are the Pages and New Source Page.
- New Source Page adds a Page with Back to Multiview and, in Take mode, Take. It sets Opens Page on the selected cells and opens the new Page. It is one undo step. At 16 Pages it is off, with the reason. A ready layout still makes no Source Page.
- Turning Multiview on shows the next step under the switch in one line, with two equal ways: choose Destination cells, or use a ready layout.
- A Destination cell on a Multiview Page that opens no Page has a mark in the editor, with words. The live panel shows no mark.
- Page 1 of a panel that was never saved gets its id in the browser, as added Pages already do. Then it can be a target.
- A ready layout can make the grid smaller, only when no cell on any Page is lost. The dialog says the new size before Apply.

### No false signals
`.overnight/HARD-RULES.md` applies to each ticket. Panels behave as those rules say in T25 and T26.

### The picker
This screen is for a producer (`.overnight/AUDIENCE.md`). The approved picture is `.overnight/picker.png`. It uses the kit's rules for control panels (Belay Lab UI 0.2.5, `panels/SPEC.md`) in a simpler form.
- **Buttons.** A window has its name in small text and its source in large text. A source has its name only. The room for a state is at the bottom of each button, always kept and not drawn when it is empty, so the words never move.
- **State words.** "Next: CAM 5" on a window and "Next" on a source that wait, on the yellow fill. "Showing here" with a white frame on the source that the router confirms. "Protected" in gray. Sending and failure as today, in the same place. Green is not used on Multiview and Source Pages. Other panels keep it until run 2. ADR 0014 gets an addendum.
- **Back and Take.** Back to Multiview shows an arrow and "Back". Its full name stays for screen readers and in the editor. Take shows "Take", and a number when two or more routes wait, or one that this Page does not name.
- **Defaults.** New Multiview Pages and Source Pages show no ID and no artwork. A builder can turn them on. Panels that exist keep what they have.
- The kit has no public classes for this, so it is a Sode-owned part that reads kit tokens. The owner's yes to the picture approves its `ALLOW` entries, an ADR 0015 addendum and the line in AGENTS.md. It gets a KIT-FEEDBACK.md entry, also for the differences: "Showing here" for ACTIVE, "Back" for EXIT, and an empty strip that is not drawn.
- **One line says what to do.** It is in the row over the grid (`#panels-note`). On a Multiview Page: "Choose a window to change." On a Source Page: "Choose a source for <window>." The row always has its room on a panel with Multiview on, in kiosk and on a phone too. A status or the update banner takes its place while it shows, and a failure stays until a person acts on it.
- **The current source stays the largest text, with no word before it** (owner, 2026-12-30). On plain Destination cells a staged source reads "Next CAM 5" in place of an arrow.
- **Back to Multiview clears the viewed pip in the model.** Then no hidden window is the target of a source press. The return of the focus, a live update and a reload use the saved place and the trail. So no eye, viewed ring or rust tint is on a Multiview Page, except on windows with a staged source. Only Back clears the view. After Back to a Page that also holds Source cells, a source press is refused as `no-destination`, with the words "Choose a window first".
- **Artwork on pips and Back to Multiview never lies behind words.** It has its own row above the words, centered on the same axis. Nothing overlaps. The exit icon of the kit is the one exception. In a low cell the artwork goes first. Images keep their shape and are not cut. Other cells keep their watermark, which run 2 reviews.
- **Headings.** A Heading is the Info cell with one more part: a short text of the builder, such as Cameras, Replay or Graphics. It has the heading role for screen readers and no button look. Words make the groups. No color does.

### Known findings
- The PIN field, the setup dialog, Add next, the level buttons, the Router button, `A.` and History follow the text in sethdotfm/sode#1071.
- `A.` lists the sources also when Sode has one router. Nothing is highlighted until the person moves or types.
- A held Enter never counts as two presses on a Buttons panel with Twice (`guardNext` is missing in that branch). Check Grid panels too. Home already ignores it.
- The Offline cover blocks mouse and keys alike. Today Enter gets through on Go to Page, Next Page and Back to Multiview. The design document says that this is on purpose, so it changes too.
- A History Group across two routers shows a levels bar for each router. Check on main first that it is still open.
- sethdotfm/sode#919: fix the two flaky checks, or show from the last 20 runs that they are quiet.

### Trust (from the customer review, `.overnight/CUSTOMER.md`)
- History says Guest for a take by a signed-out browser. Rights, the Access presets and who can open the Communication Log stay as they are.
- A Confirm that draws again since the current route changed says what it was and what it is now. The new letter and lockout stay.
- A refusal is in view with no scroll. The banner of a take that failed in part names the levels that changed. After sign-out, the composer is empty.
- The Quickstart names a version that has the setup wizard. The compose file has no usable code in it: the installer must set one, and compose stops with a message if it is not set. The simulator profile and CI set a test code. The wizard warns about a simple PIN and accepts it.

### Trust, second part
- **Frozen router.** The 14 s are 10 s of quiet, up to 1 s for the check and 3 tries of 1 s. Use 2 s of quiet and a check each 250 ms, so the server knows in 5.25 s and the page in 6 s. A take that waits fails with the dropped link and not with its own long limit. The Ultrix check is in the test kit for real gear.
- **Scheduled backup.** Sode writes the same file as "Back up everything" each night into its data folder and keeps the last 14. Settings has on or off, how many, the time of the last good one, a download and a restore with the checks of today. On by default when Sode has a config path. It holds users with PIN hashes and API clients, and no History and no Log, and Settings says so. It is skipped and reported when the free space is under twice the last file. A failed backup shows in status. It has the same secrets as the data folder and never leaves it.
- **Windows keyboard.** The steps of sethdotfm/sode#1026 run on a hosted Windows machine with real Chrome, Edge and Firefox windows, and keys sent through the operating system.
- **Test kit for real gear.** One command does the read-only part of sethdotfm/sode#884 for a given time: memory, reconnects, late answers, log size and uptime, with a report. A second one does the openGear step of sethdotfm/sode#788 on one destination that the person names, and asks before it sends. The runs test both on the simulator only.

## Testing

- Test what a person sees and does. Use the seams that exist: Node tests for rules modules, Go tests for the server, `TestChrome*` for the page. No new seam.
- Each ticket names a check that fails on the base.
- Each new button gets a case in the `TestChromeButtonsStayInPlace*` checks.
- Each UI ticket has pictures of what it changed: dark and light at 1440 x 900, then one each at 3840 x 2160, 1180 x 820 touch, 390 x 844 touch, Scale 130, and Density 1 and 3.
- The last ticket is a cold test by agents that did not build anything and get no spec and no docs.

## Out of scope

- The kit's big scroll bars and Scale Auto, the review of each page and the code cleanup (run 2).
- The multiviewer's own layout, live video on the panel, and a source to many windows in one press.
- sethdotfm/sode#606. Runs 2 and 3 do 887, 889, 894, 907, 924 and 925.
