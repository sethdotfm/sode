# List for the next overnight run

Started 2026-12-30. The owner adds to it. No run has a start date. Approve the shape and the ledger first (/overnight).
Checked on main at a6c84f82 with a scratch Sode on a simulator, at 1440 x 900.

## A. Panel editor popup (owner, 2026-12-30)

- [ ] **A1. The popup is too large.** For one selected cell it is 441 x 303 px, on a grid whose cells are about 80 px wide.
  - Make it as small as the kit's small parts allow. Report the size before and after.
- [ ] **A2. Remove every shortcut from the popup.** Cut, Copy, Paste and Delete each show a key, and Merge and Unmerge show Control+M.
  - The keys go on working. They stay in the shortcut list and in `aria-keyshortcuts`.
  - Code: `editorcliprow.js`, and `chord` and `keys` in `editormenu.js`.
- [ ] **A3. ID, Name and Type on one line.** The block is 107 px high and keeps room for four rows, so an empty square shows a large gap.
  - Proposed: `A.61 MV 3 PIP 1, Destination` on one line that ends in an ellipsis. Several cells show the count and the type.
  - Keep one fixed height, so the items under it do not move. Code: `editorfacts.js`, `cellfacts.js`.
- [ ] **A4. Cut, Copy, Paste and Delete are too large.** They are in a second box that is wider than the menu.
  - Proposed: one row of icon buttons inside the menu, each with a tooltip and an accessible name.
- [ ] **A5. Escape does not always close the popup.** Reproduced. The number of presses depends on the focus:

  | Focus | Presses to close |
  |---|---|
  | The grid | 1 |
  | A menu item, or the Find box | 2 |
  | Cut, Copy, Paste or Delete | Never |
  | After a pick in Type, when the menu is drawn again | Never |
  | Nothing on the page has the focus | Never |

  - Causes: `editormenu.js` listens on the list, and the row of buttons is outside it. A mouse press there gives the focus back to the grid, so that row fails with Tab only. Escape in the list only moves the focus to the grid. A redraw keeps the focus by position, and loses it when the list of items changes, as after a pick in Type.
  - Change: one Escape closes the popup from each of these places and puts the focus on the grid. An open dialog or select keeps its own Escape.
  - Test: a browser check with one case for each row of the table, and one that picks with a real mouse press.

## B. Multiview without a ready layout (owner, 2026-12-30)

- [ ] **B1. The editor gives no way forward without a ready layout.** Reproduced. After the switch goes on, nothing on the grid changes, and the only control it adds is Use a ready layout.
  - The manual way exists, but nothing points to it: add a second Page, select Destination cells, then choose Opens Page in the Cell tab.
  - The popup does not offer Opens Page.
  - On a new panel with one Page, the only choice in Opens Page is off: "Page 1 (save the panel first)".
- [ ] **B2. Proposed fix.** The owner approved the New Source Page choice on 2026-12-30.
  - Put Opens Page in the popup for Destination cells while Multiview is on, for one cell or many.
  - Give it a New Source Page choice. It adds the Page with Back to Multiview and, in Take mode, Take, then opens that Page. A ready layout still makes no Source Page (question 15).
  - Under the switch, say the manual way in one line and show Use a ready layout as the other option.
  - Mark each Destination cell that opens no Page, so a person sees what is left to do.
  - Let a person choose a Page before the first save.
- [ ] **B3. Test it as a person does.** A browser check turns on Multiview on a panel that already has Destination cells, uses no ready layout and no manual, and gets to a pip that opens its Page.

- [ ] **B4. A pip stays red after Back to Multiview** (owner, 2026-12-30). The take was good. The color is not a failure.
  - Cause: `pressBack` in `panelmodel.js` keeps the viewed pip, so the pip keeps the viewed ring (`data-s="view"`, `--bl-view`). In the light theme that color is a dark rust, and `panels.css` itself says that it reads as failure red.
  - Seen on a panel in Instant mode, where nothing is staged and the ring has no job left.

## C. Open owner findings (sethdotfm/sode#1071)

The details are in the issue. Check each one on main first, since later work can cover a part of it.

- [ ] **C1. Sign-in and Lock: a real password field for the PIN** (accessibility). Checked: still missing on main. Do this one first.
- [ ] C2. Setup wizard: a press on Router salvo can scroll the whole dialog.
- [ ] C3. Tie lines, Add next: the tooltip covers the message.
- [ ] C4. Main page: attach Select None to the level picks, and name levels in its label.
- [ ] C5. Main page: the Router button right under its text box, with a shortcut.
- [ ] C6. Source and Destination boxes: `A.` lists router A from number 1.
- [ ] C7. History: a scroll past the end loads one time only, and the animation is not the same each time.

## D. How the run checks its work

- [ ] **D1. Use each screen as a new person.** The Multiview review compared the code with the spec. It did not start from the switch and try to finish without a ready layout. For each item, one agent that did not build it does the job from the first screen, with no spec and no manual. It writes down each place where it got stuck.
