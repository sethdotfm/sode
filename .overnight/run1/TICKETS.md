# Run 1 tickets (drafts, published after the owner approves)

Parent: the run 1 spec. Label: `ready-for-agent`. Each ticket is one branch and one merge into `integration/run1`.
All tickets: the spec's Testing section applies, and a `changelog.d` fragment when a person can see the change.

## T1. Docs replaces Manual in each place
Blocked by: none. Everything else is blocked by T1, since it touches files in each area.
- [ ] No UI text, doc, code name, file name, folder or test says "manual" for the help pages. A scan in the vocabulary tests fails on a new one. History files (CHANGELOG, `docs/research`, `docs/superpowers`) stay.
- [ ] `/docs/` works signed out, from GitHub Pages and from `file://`. `/manual/<page>#<anchor>` and the old Pages address go to the same place under `/docs/`.
- [ ] GLOSSARY.md has Docs and Manual as the spec says. The build, Pages workflow, embed list and picture script use the new folder.
- [ ] Search in the docs finds "manual" and leads to the front page, for people who type the old word.

## T2. A small editor popup that closes with one Escape
Blocked by: T1.
- [ ] Facts on one line, clip buttons as one row of icon buttons with accessible names and tooltips, no key text. Sizes within the spec's limits, measured in a check.
- [ ] A check for Escape from each focus place in LIST.md A5, with a real mouse press for the Type case. One press closes it and the grid has the focus.
- [ ] Items do not move when the selection changes from empty to one cell to many cells of the same count of items.
- [ ] The Live Editor's own popup gets the same treatment.

## T3. Multiview works with no ready layout
Blocked by: T2 (same menu).
- [ ] From a panel that already has Destination cells: switch on, select cells, New Source Page, add sources, back, save, open, change a window. A browser check does it with no ready layout, and one more does it on a panel that was never saved.
- [ ] Opens Page in the popup for one and many cells, New Source Page as one undo step, off at 16 Pages with its reason.
- [ ] The next-step line, the mark on cells that open no Page, and Page targets before the first save.
- [ ] A ready layout shrinks the grid only when no Page loses a cell.

## T4. The picker says what to do and which window changes
Blocked by: T1.
- [ ] The top line on both kinds of Page, the word "window", and Now and Next.
- [ ] The map on Back to Multiview, and its low and phone forms.
- [ ] Screen readers get the same information in the same words.
- [ ] No cell moves when the line, the map or a state changes.

## T5. Picker states, color and artwork
Blocked by: T4 (same files).
- [ ] After a confirmed change in Take and in Instant mode, a return to the Multiview Page shows no viewed mark and no rust tint. The check fails on the base.
- [ ] Waiting, done, failed and protected are clear in gray pictures. Contrast is measured in both themes.
- [ ] Artwork never overlaps words: a geometry check over each Cell shape, artwork kind and Label position, on pips, Source cells and Back to Multiview.
- [ ] The source's Cell color shows on its window.

## T6. A held Enter is one press
Blocked by: T5 (same press code).
- [ ] With Twice, a held Enter arms the Take and does not send it, on Buttons panels, Grid panels and Home where the guard exists.
- [ ] The Offline cover blocks keys as it blocks the mouse. The design document agrees.

## T7. A real PIN field
Blocked by: T1.
- [ ] All that sethdotfm/sode#1071 says for the PIN, on Home, Settings, Log and panel pages. It sends one time for typing, paste and a fill event.
- [ ] The field is found by its label. The error is announced and tied to the field. The look differs only in the focus mark.
- [ ] A phone does not open its own keyboard over the on-screen keys.
- [ ] A VoiceOver test is left for the owner and named in the report.

## T8. Home: level buttons, Router button and `A.`
Blocked by: T1.
- [ ] The three findings as sethdotfm/sode#1071 says, with the spec's answers. The key for the Router button works on Mac and Windows layouts and is in the shortcut list.
- [ ] The Grid Find boxes and the phone list one router in the same way.

## T9. History loads for as long as the person scrolls
Blocked by: T8 (same page and styles).
- [ ] As sethdotfm/sode#1071 says, on Home, the phone's Recent list and the Communication Log.
- [ ] A History Group across two routers shows a levels bar for each one.

## T10. Setup, tie lines and small leftovers
Blocked by: T7 (setup uses the PIN code).
- [ ] A press on Router salvo moves nothing in the setup dialog.
- [ ] The Add next tooltip does not cover the message.
- [ ] An open Confirm on a Grid panel follows the tally.
- [ ] sethdotfm/sode#919 is fixed or shown to be quiet.

## T11. Cold test
Blocked by: T2 to T10. Not a build ticket.
- [ ] Three new agents get a browser, a URL and one sentence each. They get no spec, no docs and no code. **Builder:** "Make a panel that lets Doug change the eight windows of multiviewer MV 8. Do not use a ready layout." **Producer:** "Put camera 5 in the big window." **Sally**, who has never seen a router: "Someone gave you this tablet. Put the replay picture in the top right box."
- [ ] Each one writes down each wait, wrong press and word that they did not know, with a picture. More than one wrong press on the way is a must-fix.
- [ ] Fixes go through one implementer, and new agents repeat the test. It passes when all three finish with no must-fix.
