# Run 1 tickets (drafts, published after the owner approves)

Parent: the run 1 spec. Label: `ready-for-agent`. Each ticket is one branch and one merge into `integration/run1`.
All tickets: the spec's Testing section applies, and a `changelog.d` fragment when a person can see the change. "Blocked by" is about code. A skipped ticket frees the ones that wait for it.

## Stream 1: panels (one builder at a time, since the editor and the live page share files)

**T6. Belay Lab UI 0.2.5.** Blocked by: none. It goes first, and each other ticket waits for it.
- [ ] The release files replace the vendor folder, `panels/` for reference too. No page looks different except by the kit's own changes (gold in place of lemon, darker overlay shadow), shown in pictures. Sode's scroll bars and scale stay as they are until run 2.

**T25. A panel never acts out of sight.** Blocked by: T6. Hard rules 1 to 4, 9 and 10, on each Buttons panel.
- [ ] A check for each: a staged route on a different Page, a chosen destination on a different Page in Instant and in Take mode, a router that does not answer with a wait of 10 s, a caption on Take with Twice and with Hold.
- [ ] Panels with destinations on one Page and sources on the next still work as today. No button moves when the line or the count comes.

**T1. A small editor popup that closes with one Escape.** Blocked by: T25.
- [ ] The parts, order, facts line and size limits of the spec, measured for 3, 4 and 5 items. No kit height is overridden. No divider in the popup.
- [ ] A check for Escape from each focus place in LIST.md A5, with a real mouse press for the Type case. One press closes it and the grid has the focus. An open dialog keeps its Escape.
- [ ] The facts line and the row of buttons do not move when the selection changes. The Live Editor's own popup gets the same treatment.

**T2. Opens Page and New Source Page in the popup.** Blocked by: T1.
- [ ] One and many cells, one undo step, off at 16 Pages with its reason, and Page 1 as a target before the first save.
- [ ] A browser check goes from the switch to a changed window with no ready layout.

**T3. The editor shows the next step for Multiview.** Blocked by: T2.
- [ ] The line under the switch, and the mark on Destination cells that open no Page. No control moves when either comes or goes.
- [ ] A ready layout shrinks the grid only when no Page loses a cell, and says so before Apply.

**T4. The picker says what to do.** Blocked by: T3. The GLOSSARY.md row for window is in this ticket. In kiosk the row changes the height of the grid, so update that check. A run-ended note wins over the line.
- [ ] The line on both kinds of Page, "window" in the words that a producer sees, and "Next". Kiosk and phone too. Status and banner take its place, and no cell moves.
- [ ] Screen readers get the same words. The line is not read again at each tally.

**T5. Back to Multiview ends the change.** Blocked by: T4.
- [ ] Back clears the viewed pip. The check fails on the base in Instant mode and in Take mode after a take.
- [ ] After Back, a source press stages nothing and says why. The focus is on the window that was changed. Live update and reload work as before.
- [ ] The buttons, state words and white frame are as in the approved picture, at each Cell shape, with a name of one line, a source of two lines at most and one state, in kiosk and on a phone. No word moves when a badge comes or goes.
- [ ] States are clear in gray pictures and cannot be taken for a failure.

**T7. Artwork beside words and not behind them.** Blocked by: T5.
- [ ] A geometry check: on pips and Back to Multiview, artwork and words never overlap, in each Cell shape, for icon, glyph, tall, wide and clear-edged images, and a long name.

**T8. Heading cells.** Blocked by: T7.
- [ ] A Heading in the editor, the live panel, copy, Push, templates, export and the API. Screen readers get a heading.

**T26. No false signals.** Blocked by: T8. Hard rules 5 to 8 on Buttons panels, Home and the pickers, and the table of states, words, icons and colors.
- [ ] The rust fill for viewed and staged goes on each Buttons panel. Viewed is a dashed neutral ring, since the solid white frame means "Showing here". Staged is the yellow state word.
- [ ] The scans run in CI. A place that breaks a rule and is not in this ticket is in a list that run 2 empties.

**T9. A held Enter is one press, and Offline blocks keys.** Blocked by: T5.
- [ ] With Twice, a held Enter arms the Take and does not send it. The Offline cover blocks keys as it blocks the mouse.

## Stream 2: access and setup

**T10. A real PIN field.** Blocked by: none.
- [ ] All that sethdotfm/sode#1071 says for the PIN, on Home, Settings, Log and panel pages. It sends one time for typing, paste and a fill event.
- [ ] The field is found by its label. The error is announced and tied to the field. The look differs only in the focus mark. A phone does not open its own keyboard over the on-screen keys.
- [ ] VoiceOver is left for the owner and named in the report.

**T11. Setup and tie lines.** Blocked by: T10.
- [ ] A press on Router salvo moves nothing in the setup dialog. The Add next tooltip does not cover the message.
- [ ] sethdotfm/sode#919 is fixed or shown to be quiet over the last 20 runs.

## Stream 3: Home

**T12. The level buttons.** Blocked by: none. "All levels" and "No levels" as sethdotfm/sode#1071 says, in each place that has them.

**T13. The Router button and its key.** Blocked by: T12. As sethdotfm/sode#1071 says. The key works on Mac and Windows layouts and is in the shortcut list.

**T14. `A.` lists one router.** Blocked by: T13. As sethdotfm/sode#1071 says, also in the Grid Find boxes and on the phone. Enter right after `A.` picks nothing.

**T15. History loads for as long as the person scrolls.** Blocked by: T14. As sethdotfm/sode#1071 says, on Home, the phone's Recent list and the Communication Log. A History Group across two routers shows a levels bar for each one.

## Stream 4: trust (from the customer review, `CUSTOMER.md`)

Check first that each fault is still on the base. A fault that is gone is noted, with the check that proves it.

**T18. Who did it, and what changed under me.** Blocked by: none.
- [ ] A take by a signed-out browser says Guest in History, in stacked rows too, with no address. The word comes from GLOSSARY.md. Rights do not change.
- [ ] When the current route changes while a Confirm is open, the Confirm says so in words: what it was and what it is now. The new letter and lockout stay. No button moves. It works on Home, the phone, Grid panels and tie lines.

**T19. A refusal or a failure is seen.** Blocked by: T18.
- [ ] The refusal for a protected destination is in view at 1211 x 908, 1024 x 640 and on a phone, with no scroll.
- [ ] A take that failed in part says in its banner which levels changed and which did not. A simulator that stalls in the middle of a take proves it.
- [ ] Counts are right for one ("1 change"). After sign-out, the composer is empty for the next person.

**T20. A safe first hour.** Blocked by: T11.
- [ ] The Quickstart in the README and the docs names a version that has what they describe, and needs a setup code that the installer picks. With none set, compose stops and says so. No usable code is in the file. Compose uses `${SODE_SETUP_CODE:?Set SODE_SETUP_CODE}`. The `sim` profile and CI set a test code, and the command in AGENTS.md still works.
- [ ] The wizard warns about a PIN of one repeated digit or a simple run, and still accepts it. The step for the Access preset says in one sentence who can make takes with no sign-in.

## Stream 5: gear (the owner asked for these on 2026-12-30)

**T21. See a frozen router in 6 s.** Blocked by: T19.
- [ ] A simulator that stops answering shows as not answering in 6 s or less, idle or in a take. A slow but healthy one does not flap in a run of 10 minutes.

**T22. Windows keyboard check.** Blocked by: T6. Closes sethdotfm/sode#1026 and then 989, if each step passes. A step that a hosted machine cannot do is named for the owner.

**T23. Scheduled backup.** Blocked by: T20.
- [ ] As the spec says. A restore of a scheduled file on a new install gives the same panels, presets, users and settings. A full disk or a stop in the middle leaves the last good file.

**T24. Test kit for real gear.** Blocked by: T21. As the spec says. The report names the two commands for the owner.

## Last, one after the other

**T16. Docs replaces Manual in each place.** Blocked by: T1 to T15 and T18 to T26, merged or skipped. A mechanical rename, so it comes last.
- [ ] UI text, docs, file names, folder, code names, tests, embed list, Pages workflow (its path filter too) and picture script.
- [ ] `/docs/` works signed out, from GitHub Pages and from `file://`. `/manual/<page>#<anchor>` and the old Pages address go to the same place under `/docs/`.
- [ ] A scan fails on `/manual`, "the manual", "user manual" and code names that start with `manual`. The adjective stays legal. CHANGELOG, `docs/research` and `docs/superpowers` stay.
- [ ] GLOSSARY.md has Docs and Manual as the spec says. The docs search finds the front page for "manual".

**T17. Cold test.** Blocked by: T16.
- [ ] A seed makes a simulator with invented names (cameras, replay, graphics, an eight-window multiviewer), and a finished panel for the last two jobs.
- [ ] Three new agents get a browser, an address and one sentence each. They get no spec, no docs and no code. **Builder:** "Make a panel that lets a producer change the eight windows of multiviewer MV 3. Do not use a ready layout." **Producer:** "Put camera 5 in the big window." **Sally**, who has never seen a router: "Someone gave you this tablet. Put the replay picture in the top right box."
- [ ] Before each press the agent writes what it expects. A press with a different result is a wrong press. A missed click is not. More than one wrong press in a job is a must-fix.
- [ ] One builder fixes, and new agents repeat the test. The limit is three rounds. After that the ticket is `skipped`, the report says why in its first line, and the PR stays a draft.
