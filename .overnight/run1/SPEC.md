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
11. As a producer, I want to see on the Source Page which window of the multiviewer I am changing and where it is, so that I do not change the wrong one.
12. As a producer, I want the words Now and Next beside the sources, so that I know what is on air on the multiviewer and what waits.
13. As a producer, I want a finished change to look finished, so that I do not think that it failed.
14. As a producer, I want cameras, replay and graphics to look different when the builder gives them colors, so that I find a source fast.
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
25. As a new user, I want Sode's help to be called Docs in each place, so that Manual can mean manual control.

## Decisions

### Words
- "Docs" replaces "Manual" for the help pages in all UI text, docs, code names, folder, addresses and tests. `/docs/` is the new address. `/manual/` and the old GitHub Pages address redirect, with the anchor kept. Old anchors stay valid.
- GLOSSARY.md: **Docs** (_Avoid_: manual, user manual). **Manual** is reserved for control by a person, in contrast to automatic control (_Avoid_: hand mode). Nothing in Sode is in hand mode today, so this adds the term only.
- In words that a producer sees, a pip is a **window**. "Pip" stays in code and in stored names. GLOSSARY.md records it. Names that come from the router, such as MV08 PIP01, stay as they are.

### Editor popup
- One line for the facts, one row of icon buttons for Cut, Copy, Paste and Delete inside the same box, and the menu items under them. No key text in the popup. The keys still work, and `aria-keyshortcuts` and the shortcut list keep them.
- Limit at Scale 100 and Density 2: 240 px wide, and 190 px high for one selected cell. If the kit's parts cannot do that, say why in the PR, with a picture.
- One Escape closes the popup and gives the focus to the grid, wherever the focus is. An open dialog, a select or the Live Editor keeps its own Escape. A redraw of the menu never drops the focus to the page body.

### Multiview in the editor
- Opens Page is in the popup for Destination cells while Multiview is on, for one or many cells. Its choices are the Pages and New Source Page.
- New Source Page adds a Page with Back to Multiview and, in Take mode, Take. It sets Opens Page on the selected cells and opens the new Page. It is one undo step. At 16 Pages it is off, with the reason. A ready layout still makes no Source Page.
- Turning Multiview on shows the next step under the switch in one line, with two equal ways: choose Destination cells, or use a ready layout.
- A Destination cell on a Multiview Page that opens no Page has a mark in the editor, with words. The live panel shows no mark.
- A Page has its id from the moment that it is made in the editor, so it can be a target before the first save. If the server must give the id, the editor keeps the link by the Page and not by its number.
- A ready layout can make the grid smaller, only when no cell on any Page is lost. The dialog says the new size before Apply.

### The picker
- On the Multiview Page, a line at the top says "Choose a window to change." On a Source Page it says "Choose a source for <window>." The line uses the room that the page already has, and it never moves a cell.
- The Source Page shows a small map of the Multiview Page with the chosen window filled, in the Back to Multiview cell when the cell has room. A low cell shows the arrow and the window's name.
- Sources show as "Now CAM 1" and "Next CAM 5". The words come first and the arrow goes.
- After a take is done, or in Instant mode after the change is confirmed, the window goes back to the idle look when the person returns. The eye and the viewed ring do not show on a Multiview Page when nothing is staged for that window.
- Waiting (staged), done, failed and protected each have a word and a shape. A healthy idle window has no signal color. No state uses a tint that reads as the failure red in either theme: measure it against `--bl-status-error` and show the pictures.
- Artwork never lies behind words. Image artwork fills the cell with the words on a solid strip. Icon and glyph artwork sits above the words, centered on the same axis. Show one long name, one image with a transparent edge, one tall image and one wide image in each Cell shape.
- Cell colors that the builder sets on Source cells also show as a bar on the window that has that source, so a group of sources can be told apart. No new color system.

### Known findings
- The PIN field, the setup dialog, Add next, the level buttons, the Router button, `A.` and History follow the text in sethdotfm/sode#1071.
- `A.` lists the sources also when Sode has one router. Nothing is highlighted until the person moves or types.
- A held Enter never counts as two presses, on each kind of panel and in each guard.
- The Offline cover blocks mouse and keys alike. Today Enter gets through on Go to Page, Next Page and Back to Multiview. The design document is corrected.
- Two questions from the report of 2026-12-24 get these answers: a History Group across two routers shows a levels bar for each router, and an open Confirm on a Grid panel follows the router's tally. Check on main first that each one is still open.
- sethdotfm/sode#919: fix the two flaky checks, or show from the last 20 runs that they are quiet.

## Testing

- Test what a person sees and does. Use the seams that exist: Node tests for rules modules, Go tests for the server, `TestChrome*` for the page. No new seam.
- Each ticket names a check that fails on the base.
- Each new button gets a case in the `TestChromeButtonsStayInPlace*` checks.
- Each UI ticket has pictures: dark and light, 1440 x 900, 3840 x 2160, 1180 x 820 touch, 390 x 844 touch, Scale 130, Density 1 to 3.
- The last ticket is a cold test by agents that did not build anything and get no spec and no docs.

## Out of scope

- The kit upgrade, the review of each page and the code cleanup (run 2).
- The multiviewer's own layout, live video on the panel, and a source to many windows in one press.
- sethdotfm/sode#606, 889, 894, 924, 925, 989 and 1026. The plan gives the reasons.
