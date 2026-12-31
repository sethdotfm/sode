# Report, run 1 (in progress)

## Before and after

Pictures of the editor popup, the Multiview picker and the panel states: [gallery of run 1](https://github.com/sethdotfm/sode/blob/overnight/gallery/run1/README.md).

## The owner must confirm
- **T10:** the PIN field needs five more looks in the Lock's `ALLOW` entry (40 to 45): no border, transparent background and text, text size, and opacity 0 on a filled field. The owner asked for a transparent field over the dots, but did not see these entries. ADR 0014, addendum 2026-12-31.
- **T10:** the Name box on the Lock is not in the PIN's form. sethdotfm/sode#1071 asks for both in one form. With a name beside the PIN, Chrome sends a check of the PIN to Google's leaked password service after each sign-in. The browser checks lost all mouse and key input when that service could answer. So the PIN has its own form, and Chrome sends nothing. A password manager still finds the field, but it can save the PIN without the name.

- **T12:** the owner asked for narrower level picks. With 17 levels they are already at 24 px, the least for a touch, so the Levels group got wider. Home goes to two rows, and to one column, at windows 3.5 to 4 rem wider than before. At Density 3 a 1280 px window now has two rows. Two layout checks follow this.

- **T20:** the simulator command changed. Compose stops on a missing code before it looks at profiles, so a profile cannot set one. The command is now `docker compose --env-file sim.env --profile sim up --build`, and `sim.env` holds the test code.
- **T20:** the Quickstart names `2.0.0-rc.2`, a release candidate. It is the first published image with the setup wizard, since there is no 2.0.0 release yet.
- **T26:** the strip replaces your arrow line of 2026-12-23 on plain Buttons panels. The dashed line is new there too.

## The owner must test
- **T10:** VoiceOver, a real phone and a real password manager.

- **T22, #1026:** all five Windows steps passed in Chrome, Edge and Firefox on a hosted Windows machine ([run](https://github.com/sethdotfm/sode/actions/runs/52885164379), [proof that it can fail](https://github.com/sethdotfm/sode/actions/runs/52884356854)). Left: the Mac step (Option+digit on an empty key types its character). The keys come from SendInput and not from a physical keyboard. #1026 and #989 stay open until the owner says that this is enough. Nobody looked at the screenshots, since this session cannot reach the artifact host.
- **T24, #884 and #788:** the two commands for real gear are in `docs/reference.md`, "Checks on real gear": `go run ./cmd/gearcheck watch` (reads Sode only) and `go run ./cmd/gearcheck connect` (one connect, asks two times). They ran on the simulator only. The first one also answers if the 2 s link check of T21 is too strict for the real Ultrix.

## Choices
- **T6:** the kit's docs, `templates/` and `panels/` are in the repo and are not embedded. The manual sets Scale 100, since the kit's default is now Auto.
- **T10:** the PIN field opens no phone keyboard (`inputmode="none"`). A PIN that is too long is refused and not cut. A browser that saved a PIN can fill it on the Lock, and that signs in.

- **T11:** the hidden Router salvo row in setup leaves blank room, so nothing moves.
- **T11, #919:** both flaky checks had no failure and no rerun in the last 20 CI runs (about 4 hours of 2026-12-30), nor in all 54 runs found since 2026-12-25. Nothing was changed for them.
- **T25:** the row over the cells uses router names and not captions. A failure ends at the next press on a cell that opens no Page. A press on a cell that is off shows its reason for 4 s. The Instant line gives way to the Instance name form.
- **T18:** with no users in Sode, History shows no Guest, since nobody can sign in. The Confirm's "it was" is the source when the Confirm opened. Undo's Confirm says "by Guest, in another browser or tab".
- **T22:** the check is in `.github/winkeys` and `windows-keys.yml`. It is not a required check. It runs by hand or when its own files change.
- T20 and T23 moved to the access stream, which was free. They share no files with the trust stream.
- **T13:** `Alt+r` changes the router of the box. The phone has no key. A hidden status line names the router for screen readers. Any other key closes the router list. AMD and NVIDIA overlays can use Alt+R on Windows (from memory, not tested).
- **T20:** the wording of the PIN warning and of the sentence on the Access step.
- **T1:** the popup for one cell went from 540 x 303 px (4 items, with the row of buttons) to 240 x 188 px. With 4 items it is 224 px high and with 5 items 260 px. The items have no icons. In the Live Editor the row has only Pin and Remove, and Escape drops the picks. The editor has no shortcut list, so the keys are in the tooltips and in `aria-keyshortcuts`.
- **T19:** the result of a take sticks in view. In a short window (1024 x 640 with a lost link) it lies over Take and Clear until it is dismissed. The title is "Take partly failed" for one route too. Sign-out empties the composer. The Lock, Step in and a Guest who signs in keep the picks. `SIM_STALL_DSTS` is a new simulator option.
- **T14:** with two or more routers, `A ` (a space) and a router title list that router too, on Home and the phone. Grid Find shows the count ("2690 matches") and marks nothing until a step.
- **T23:** the backup runs at 03:00 in the time zone of the server. One that was missed runs a minute after the start, and a failed one again each hour. It needs free space of twice the larger of the last and the new file. Sode keeps 1 to 100 files. "This browser" settings are not in the file. The pages show a failure only to an Administrator, but the server sends its cause to each page.
- **T21:** the Communication Log gets one row for each 10 s of good link checks, and a row for each check that failed. A take now lets the router be silent for 3 s before the link drops. It was 6 s.
- **T15:** slow wheel clicks add up until a pause of 1.5 s. Loaded rows come in with the kit's short motion, and the spinner shows only while the server loads. The levels bars of a Group across routers have the router's prefix (A, B).
- **T24:** `GET /api/v1/status` gives the memory and the log size, for a key with the scope `log` only. `watch` lists what to look at and has no pass or fail, since #884 leaves the limits open.
- **T2:** the popup's Opens Page has New Source Page first, and leaves out None and the Page that the cells are on (the Cell tab has both). A new Source Page has Back to Multiview in the first square and Take in the last. An undo of it puts the whole Page list back, so a rename made after it goes too, until a redo.
- **T3:** the words of the line under the Multiview switch after the first one. The mark on a cell that opens no Page is a file icon with a question mark, and a cell whose Page is deleted or disabled has it too. A ready layout makes the panel smaller by itself when no other Page loses a cell, and the button then says "Make smaller and apply".
- **T4:** the line takes the place of "Changing X." on Multiview, which comes back beside a status or the update banner. In kiosk the row is over the grid on every Buttons panel. A Source Page with no open window says "Choose a window first." A window is named by its cell's own text when it has one. In Instant mode the row names what sends. The Instance name form stays beside a refusal on a phone. The row's text has the kit's size, smaller than in the picture.
- **T5 (the picker's look):** "Sending" is gray while a take is out, so yellow only means "waits for Take". "Router down" is in the strip, and a good Result is an icon there for 5 seconds. A failure is a red strip with an x and a red frame. Order of the states: Router down, Failed, Sending or Next, Protected, good Result. The "Showing here" frame is black in the light theme, since white does not show there. A viewed plain Destination cell has a dashed gray ring. The Source, Destination and Preset Role colors do not apply on these buttons. Clear, Undo, Preset and Page cells there have the same look. The eye mark of the viewed window is gone. A Page from New Source Page or a ready layout starts with Default artwork off, and the Cell tab has a switch for it (`defaultArt` on the Page, also in the API). A protected window says "Window 7 is protected. Choose a different window."
- **T7:** beside artwork the large text is a little smaller, so a long name leaves room for the artwork. In a cell lower than 4.5 rem the artwork goes and the words stay, but with Label at Hide the artwork stays. Back to Multiview with Label at Middle shows its artwork above the words. The smaller text and the 4.5 rem also apply to Source cells with Label at Top or Bottom.
- **T9:** the Offline cover closes an open Confirm, since its Take could still be pressed over the cover. The staged routes stay. On all pages a held Enter on a button is one press, so a held Enter on a next-match arrow moves one step. Page buttons do not work under the Offline cover, and the design document said that they do.
- **T8:** a Heading is a part of the Info cell (`show` has `heading`), and its text is the cell's own text. It is bold, muted, right-aligned and at heading level 2. It takes no Cell color. With no text the panel shows nothing there. Find has "Heading" as an entry, and Type does not. A template always keeps the text of a Heading. The cells of each panel are in reading order now, so Tab goes row by row on every panel.
- **T26:** each Buttons panel says its states in words at the bottom of the cell ("Next" on yellow, "Protected", "Router down"). A dashed line is around the destination that a source press changes. "Protected" has no dashed look any more, since the two were almost the same. The check of a good take is in the lower corner. The Broken icon and "Panel updated" are gray. A color picker warns when a color looks like a status, and never refuses it.
- **Lock:** no key of the page acts under the Lock now. So Alt+Shift+T no longer changes the theme there. Ctrl+, opened Settings behind the Lock before (`main` too).
- **T16:** the owner decided during the run to drop the old help links totally. So `/manual/` gives "not found" in Sode and on GitHub Pages, which replaces the redirect that the spec and issue 1111 asked for. The Palette's saved key `page:manual` stays, since a new name would drop saved pins of the Docs row. The Docs search and the Palette still find the Docs for the word "manual".
- **T17, cold test, round 1:** passed. Three new testers (Builder, Producer, Sally) finished their jobs with no wrong press: 12, 4 and 4 presses. The simulator confirmed each result, and the judge changed two windows with the Builder's panel. The Builder made a Grid panel. Two changes came from their notes: after a good take the line says "CAM 5 is now in MV 3 BIG." for a few seconds, and Panel type says what each type is for.
- **Models:** the owner asked for Sonnet and Opus in place of Fable but for the key reviews. So Sonnet did the cold test, and the session that ran the build judged it. The testers are agents and not people. Their context had the repo's notes, which they were told not to use.

## Faults that the run made and fixed
- **T12** left the boxes of Home 1.3 px off center with Hide History on. T19's builder found it, and it is fixed on T19's branch.
- **T11** made the setup dialog scroll when a choice out of view was selected. T20's builder found it, and it is fixed on T20's branch.
- **T23:** a sign-out right after Settings opened left a read of the backups on its way, and it ended in an error in the browser's console. The sign-out ends the read now.
- **T10:** with the name and the PIN in one form, Chrome asked Google's leaked password service about the PIN after a sign-in. This made up to six browser checks flaky, and a person could have lost the mouse and the keys right after a sign-in. `main` never had it. It is fixed on the Lock, and the checks start Chrome with its password services off. Proof: in 186 runs with a network log, the check failed in the 3 runs in which Google answered (HTTP 200), and passed in the 173 with "quota used up" (HTTP 429) and in 10 with no logged answer.
- **T9** found the same fault on a Grid panel in Take mode with no Confirm: a held Space staged a route and then sent it, again and again. A held key is one press there now.
- **T21:** the early review found that one late answer to a check could drop a healthy link, right after two commands that the router ignored. It is fixed, with a check.
- **T24:** `gearcheck watch` counted about one in five of the slow or repeated answers to a check, since Sode wrote no row for the others. One slow answer always has its row now.
- **CI:** one browser shard went over its 20 minutes, so there are six shards now and not four. `TestNewestRestoreUploadGetsTheSlot` found an old fault in the product: a restore upload in setup that another one replaced could keep its connection for a minute. It is fixed.
- Two checks did not fit the window and the speed of the CI machines: the panel editor's menu lay over the square that the check pressed (T1 made the menu smaller, so it goes to a new place), and a banner check counted one frame too many.
- **Final review:** two must-fix faults, both fixed. The new line "CAM 5 is now in MV 3 BIG." stayed when another person changed that window. An Undo cell marked and named the wrong destination when the take was on a second router (`main` has it too). Also fixed: a double press on Remove in the Live Editor removed two names, and Restore on a phone could show the import under "desktop only".

## Left
- **T14:** `B.cam` in Grid Find finds nothing, as before run 1.
- **T19:** a Grid panel still says only "Take failed" for a take that failed in part, with no levels.
- **T1, for run 2:** the fill grip in the editor stays at its old place after a window resize. It was so before run 1.
- **For run 2:** at Density 3 the Access table of the setup wizard is cut off at the right edge. It was so before run 1.
- The manual's setup picture is the old one.
- **T22:** comments in `web/presetkeys.js` and `web/presetstriprules.js` say that Firefox switches tabs on Alt+digit. On Windows it does not. Linux was not tested, so the comments stay.
- **T18:** a change of what the tie line itself carries does not show while the tie page is open. The server checks it at the take, as before.
- **T6:** the pictures in the manual show the old yellow.
- **T10:** at 568 x 320 the keys of the Lock overlap the dots. It was so before.
- #606 is deferred: the release is the owner's step. #889 is deferred: brief 2026-12-24 is built, and the owner edits the words.
- **T21:** the time until a panel page shows a frozen router was not measured. Home shows it in 3.0 to 4.1 s.
- **T15:** the touch pull at the end of a list is as before. Loaded rows of the Communication Log do not move in when another column sorts the table.
- **T2, for run 2:** a long list in the editor's popup has the kit's thin scroll bar and not Sode's big one.
- **T3:** New Source Page puts Take in the last square, so a ready layout that is applied after it usually keeps the old size, and the dialog does not say why. At 1180 px with Scale 130, names in low cells are cut off, as before run 1.
- **T4:** at 320 px and Scale 150 with the Instance name form open, a very long window name scrolls inside the row.
- **T5:** in very low cells (12 rows at Scale 130) "Showing here" is cut to "Showing…", and the frame still shows. On a phone a long failure is cut in the strip, and the row over the cells gives it in full. The editor's squares keep the kit's crosspoint colors.
- **T7:** the editor's square of a pip still has its artwork dimmed behind the name. Source cells with Label at Middle keep the artwork behind the name, as the spec says (run 2 looks at it). In cells about 56 px high, the second line of a source name is cut a little.
- **T9:** when the layout of a panel changes while the Offline cover shows, the focus does not come back to its cell. The second Take for a tie line and the Tie line picker's second confirm had the held-Enter fault from a reading of the code. The shared fix covers them, but they have no check of their own.
- **T24:** `gearcheck connect` can put back a take that another person makes in the milliseconds between its last read and its connect. Its result says so.
- **T22:** `.github/winkeys` is in a directory that `go vet ./...` and the tests do not see. Only its own workflow builds it.
- **T8:** New Source Page and the ready layouts add no Headings. The small picture of a panel still draws a box for a Heading. An Info cell with many parts in a low cell cuts its last line. The run did not check if it did so before.
- **T26:** `web/test/falsesignals.mjs` lists each place that still breaks a hard rule, with its reason. The main ones: "Staged" in orange on Home and on Grid panels, but "Next" in yellow on buttons (the owner decided the orange, so one word needs the owner). Take on a Grid panel stays on while its router is down. Match lists and preset chips have no mark for a router that is down.
- **T17, notes of the testers for run 2:** no tooltip came in about a second on the Panels icon of Home, and Home has no word "panel". A new panel is Public at its first save, and the tester did not expect that ("I never chose that"). "Choose a window to change." is small. The current source looked darker under the pointer, as if it was picked. The pictures in the Docs are from before the new name.
- **Final review:** with the focus in a field of the Cell tab, Escape closes the popup and drops the selection, so the Cell tab empties. Issue 1086 asks for Escape "from any place", so it stays. The review did not use a browser, and it did not cover the CSS and four editor modules.