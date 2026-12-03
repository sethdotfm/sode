# Findings: gap captures, phone, dark theme, keyboard and reduced motion (#851)

Slice: the phone layout at 375x812 (touch on, `mobile: true`) in the light and dark themes for the main page with History, Settings, /log, /panels, a Buttons panel page and a Grid panel page (with `gridpanelphone.css`). Dark-theme contrast at 375x812 and 1920x1080 on those pages and both panel editors. Focus order and focus rings on every page at 1920x1080, with keyboard mode on the main page. Reduced motion (`prefers-reduced-motion: reduce`) on every page at both sizes.

Branch reviewed: `integration/design-review-overnight` at 206e7b9d, with the fixes for the 198 findings and #850 merged.

Method: two temporary browser checks on the `internal/app` harness (swp08sim, `simApp` with one Administrator, main and panel page locks on, a 4x8 Buttons panel, a Grid panel and three takes through `/api/v1/takes` so History and /log have rows). Theme and motion come from `Emulation.setEmulatedMedia`. Probes, all run in the page:
- Contrast: each visible element with its own text. The text color is blended with the opacity of the element and its parents over the first opaque background up the tree, then the WCAG 2.x ratio is computed. Level chips (`.sode__pick` and anything with a `--pb-signal-*` inline style) and disabled controls are always listed. A second probe resolves the patchbay tokens on `--pb-surface-raised` and `--pb-surface-sunken` in each theme.
- Focus: 45 real Tab presses (`Input.dispatchKeyEvent`) from the page start, recording `document.activeElement`, its outline, box-shadow and `:focus-visible`. Then Esc and Shift+Tab where a page looked stuck.
- Motion: every CSS rule with an animation or transition, outside a `reduce` block and outside a `no-preference` block, and the computed `animation-duration` and `transition-duration` of each element it matches under `reduce`.
- Phone: the #850 audit (root size, page scroll, scrollers with and without `data-bigscroll`, drawn `.sode-bigscroll` bars, controls under 30px).

Screenshots, scripts and raw JSON are in `.scratch/captures/851/` in the worktree (out of git). Numbers are measured unless marked "from screenshot".

What is good:
- Native scroll bars on the phone: confirmed on all six pages. No `.sode-bigscroll` bar is drawn, and `base.css:2423-2434` hides the native bar only off the phone. The /log table scroller (x) and the Grid scroller (x and y) show thin native bars. No page scrolls sideways at 375 px. This also closes seam probe 7.
- Dark theme, state colors: on the raised surface (rgb(15,15,15)) red `--pb-status-error` is 5.96:1, amber `--pb-status-warn` 10.71:1, green `--pb-status-ok` 9.84:1, accent 7.04:1, muted text 6.68:1. Light theme: 6.42, 6.29, 6.62, 6.87 and 6.99:1. No state text on any captured page is under 4.5:1.
- Level chips: the lowest filled chip is 4.75:1 (levels 2 and 9, black on rgb(76,105,253) and rgb(160,97,165)), then level 7 at 4.76:1. All pass, but with little margin (see G851-06, Also check). Unpicked chips in dark are 15.36:1. The History row's outlined chips pass in both themes.
- Focus rings: every button, link, tab and check shows a 2px accent outline with a 1px offset under `:focus-visible`. Fields show the accent border and a 1px accent shadow. The ring is 5.89:1 on the light page (rgb(58,68,196) on rgb(228,228,228)) and 6.12:1 on the dark page (rgb(139,147,255) on rgb(30,30,30)), above the 3:1 for focus indicators.
- Keyboard mode: Alt+Shift+K moves focus to History, the row cursor is a 2px accent box (`keys-main-j.png`), j moves it, and the empty boxes show their key notes `s`, `d`, `f` and the filter boxes `⇧s`, `⇧d`.
- Reduced motion: under `reduce`, no element on any page still has a running animation or a transition over 10ms. Patchbay's motion tokens go to 0, Sode's own `--sode-motion-*` and `--sode-lock-*` go to 0 (`base.css:142`, `lock.css:7`), and every pulse has its own stop: the panel pulse (`panels.css:111`, `gridpanel.css:616`, `gridpanel.css:1074`), the find hits (`gridpanel.css:692`), the wire flow (`base.css:316`), the toast ring (`base.css:2323`), the phone shake (`mobile.css:473`). The warn spinner (`bar.css:145`) runs only under `no-preference`.

Measured, no change (settled or by design):
- Disabled text: patchbay's disabled button sets `color: var(--pb-text-disabled)` and `opacity: 0.55` (`patchbay.css:436-442`). Together they give 1.76:1 in dark (Clear on the main page, Save and Clear in the editor, Reload and Reload all on /panels, Clear on a Grid panel) and 1.62:1 in light. `--pb-text-disabled` alone is 2.65 to 2.89:1. WCAG does not cover disabled controls, and the README's "Disabled buttons use patchbay's own disabled look" is binding, so this is an owner question for patchbay, not a finding.
- The disabled Take on panel pages keeps a solid commit fill (6.91:1 dark, 8.63:1 light). That is `panels.css:301-307`, on purpose.
- Main page Tab: Tab goes Source, Destination, Levels and back to Source (the keyboard-first boxes). The rest of the page is reached through keyboard mode and its keys, as docs/agents/web-layout.md says.
- The countdown bar of a result banner (`base.css:2142`) still shrinks under `reduce`. It shows time left, so it is information, not decoration.

Dropped as already covered: phone /log layout and its chips (C1-05, C1-11, G850-06), the Instance name row on panel pages (C2-39), the uptime bar Tab stops (C1-03), the chip focus ring (B1-22), the phone main page filter row and Bookmarks head (C1-18), the phone Settings path (C1-24), the Grid title bar control sizes on touch (G850-09), level chip sizes on touch (G850-05), standalone desktop `pb-btn--sm` (B2-15).

## Keyboard

### G851-01: Tab on a Grid panel page never gets past the two search boxes
- **Where:** Grid panel page, desktop 1920x1080, both themes; also the Live Editor of a Grid panel, which runs the same code; `focus-grid-12.png`
- **Kind:** keyboard, focus order
- **Severity:** high
- **Problem:** Tab from the page start reaches Lock menu, Settings, Panels, Edit panel, Full screen, the Router status, the Levels box, then Find sources. From there, presses 9 to 22 go Find destinations, Find sources, Find destinations and so on (measured). The Find/Filter switch and the box buttons are out of the Tab order on purpose (`gridpanelfindbox.js:38-42`, `:63-68`), so nothing after the boxes is reached by Tab: not Clear, Take, the Instance name, Save, the grid or the Panels link. `findBoxAction` maps both `tab` and `shift+tab` to `swap` (`gridpanelkeys.js:100-101`), and `gridpanelrun.js:734-738` calls `preventDefault` on it. Esc clears the box and drops focus to the page start, so the next Tab starts again at Lock menu. Shift+Tab from the page start is the only way to the Instance name and Save. This is a keyboard trap (WCAG 2.1.2) for anyone who does not know the grid's own keys.
- **Change:** keep the swap only in the direction that stays inside the pair, and let the other direction leave. `web/gridpanelrun.js:734-735`, current:
  ```js
      const boxAct = findBoxAction(e);
      if (!boxAct) return;
  ```
  New:
  ```js
      const boxAct = findBoxAction(e);
      if (!boxAct) return;
      // Tab goes from Find sources to Find destinations and then on out of the pair; Shift+Tab is the reverse.
      if (boxAct === 'swap' && (box === 'dsts') !== e.shiftKey) return;
  ```
  Update the comment at `gridpanelfindbox.js:38` ("Tab goes between the boxes") to say Tab goes from the source box to the destination box and then on.
- **Also check:** the Tab order after the boxes on the desktop deck: Clear, Take, Instance name, Save, then the grid (`gridpanelnodes.js:287` keeps the grid scroller at -1, so the grid needs one Tab stop or a note that its keys reach it). The browser check is a Tab sequence on a Grid panel page that expects Clear or Take after Find destinations.

### G851-02: Every "Pin to the edge" button in the Grid editor lists is a Tab stop
- **Where:** panel editor, Grid panel, Sources tab (and Destinations), desktop 1920x1080
- **Kind:** keyboard, focus order
- **Severity:** medium
- **Problem:** The Sources list is one Tab stop (`#ed-sources-list`, `role="grid"`, `editorgridlist.js:75`) with its own keys (`editorgridlist.js:385`). But each row's Pin button is also in the Tab order: after the list, presses 16 to 26 are "Pin to the edge" at y 231, 267, 303 and on, one per row, 36px apart (measured). With the simulator's 200 sources, a keyboard user presses Tab about 200 times to reach the Destinations tab or the side drawer. Shift+Tab walks back up the same buttons. This is the C1-03 pattern in the editor.
- **Change:** `web/editorgridlist.js:325`, after `li.querySelector('[data-act="pin"]').setAttribute('aria-pressed', String(r.pinned));` add:
  ```js
    // The list is one Tab stop with its own keys (Ctrl+P pins), so the row's button is for the pointer only.
    li.querySelector('[data-act="pin"]').tabIndex = -1;
  ```
- **Also check:** the same row helper in the Buttons editor lists (Up, Down and Remove buttons, if they are Tab stops), and that Ctrl+P still pins from the list.

### G851-03: Tab from the Lock menu button loses the focus for one press
- **Where:** every page with the Lock bar that was captured: /panels, the editor, Buttons and Grid panel pages; desktop 1920x1080
- **Kind:** keyboard, focus
- **Severity:** medium
- **Problem:** Tab onto Lock menu opens its drop-down (`lockchip.js:147-149`, opened by Tab). The next Tab does not reach the next bar control: `document.activeElement` is `<body>`, `document.querySelector(':focus')` is null and `document.hasFocus()` is false (measured on /panels, the editor and both panel pages). The press after that reaches the Home link (/panels) or Kiosk mode (Buttons panel). Shift+Tab has the same dead stop in reverse. A screen reader user hears nothing on that press, and a sighted keyboard user sees no ring.
- **Change:** close the drop-down before the focus moves, so the browser never lands in the closing menu. `web/lockchip.js`, in the `group` keydown listener (line 163 onward), before `const list = items();` add:
  ```js
    // Tab from the button itself: close first, so the focus goes on to the next control and not into the menu.
    if (e.key === 'Tab' && document.activeElement === lockBtn && isOpen()) close(false);
  ```
- **Also check:** the cause is not proven: the menu items are `tabIndex = -1` (`lockchip.js:46`) and the menu is not a scroller. Confirm with a browser check that presses Tab twice from Lock menu and expects the next bar control in `document.activeElement`. If the dead stop stays, look at what `close()` hides during the focus move.

## Phone

### G851-04: A Buttons panel on the phone has 6px labels in 38px cells
- **Where:** Buttons panel page, phone 375x812, both themes; `phone-light-buttons.png`
- **Kind:** legibility, touch
- **Severity:** high
- **Problem:** The 8-column panel fills 375 px, so each cell is about 38 px wide (from screenshot). The cell label is `min(max(1em, 6.5cqi), 20cqi)` (`panels.css:424-426`), and 20cqi of a cell with about 30 px of content box is about 6 px: "DSM1", "Zoom 1", "CG1 Key" and "Take" cannot be read at arm's length. 38 px is also under the 44 px touch size. The desktop width cap (`panels.css:162-165`) is off on the phone, and nothing on the phone gives the cells a floor.
- **Change:** `web/panels.css`, after line 165 add:
  ```css
  /* The phone: a cell is never under a touch size. A wide panel scrolls inside its own box, with the native bar. */
  :root[data-layout="phone"] .sode-panels > .sode-panel__grid:not(.sode-gridpanel) {
    grid-template-columns: repeat(var(--sode-cols), minmax(4.5rem, 1fr));
    overflow-x: auto;
  }
  ```
  At 4.5rem (72 px) the label cap is about 12 px.
- **Also check:** where `panelview.js` sets the grid columns (an inline `grid-template-columns` wins over this rule; then set the floor there for the phone layout). The Live Editor phone view, a 4x4 panel (which must not scroll at 375 px) and kiosk mode.

### G851-05: Small buttons are 24px high on the phone
- **Where:** phone 375x812: Buttons panel header (Kiosk mode, Full screen, Normal width, 30 x 24), Grid panel band (Levels 1–2, 81 x 24), main page (Cancel 88 x 24, History Changes 82 x 24), Settings and /panels (Use desktop layout 124 x 24), /panels (Allow notifications 122 x 24; the Notify check is 18 x 18)
- **Kind:** touch
- **Severity:** medium
- **Problem:** `pb-btn--sm` keeps patchbay's small height on the phone. The rule that makes it full height (`base.css:122-127`) is `:root:not([data-layout="phone"])`, and mobile.css does not lift it. So these standalone buttons are 24 px high on the layout that is used by touch only. Cancel is the one way out of a half-typed route on the phone. B2-15 drops `pb-btn--sm` from standalone desktop buttons; these are phone ones, and some (Cancel, Use desktop layout) are phone only.
- **Change:** `web/mobile.css`, add:
  ```css
  /* The phone is touch only: a small button keeps its small text but not a small hit size. */
  :root[data-layout="phone"] .pb-btn.pb-btn--sm {
    min-height: var(--pb-control-h);
  }
  :root[data-layout="phone"] .pb-btn--sm.pb-btn--icon {
    min-width: var(--pb-control-h);
  }
  ```
- **Also check:** dense rows that use `pb-btn--sm` on purpose (History row buttons, list rows) still fit at 375 px, and the History row's Changes and Undo do not wrap.

### G851-06: Launch on the phone shows "Ctrl+Enter"
- **Where:** /panels, phone 375x812; `phone-light-panels-full.png`
- **Kind:** content
- **Severity:** low
- **Problem:** The phone drops Edit and the other actions (`panelslist.js:155-157`), but Launch still gets its key hint, `keyLabel('mod+enter')` (`panelslist.js:159`). A touch user sees "Launch Ctrl+Enter" in a full-width button.
- **Change:** `web/panelslist.js:159`, current `main.append(link('Launch', 'play', 'sode-btn--primary', launchHref(p.id), keyLabel('mod+enter')));`. New: `main.append(link('Launch', 'play', 'sode-btn--primary', launchHref(p.id), phone ? '' : keyLabel('mod+enter')));`. Check that `link` adds no empty key chip for `''`.
- **Also check:** level chip margin: the filled chips for levels 2, 7 and 9 are 4.75 to 4.76:1 with black text. A small change that darkens `--pb-signal-2`, `-7` or `-9` takes them under 4.5:1. `inkFor` (`levels.js:124`) runs only for custom colors; consider a test that holds every signal swatch at 4.5:1 or more with its ink in both themes.

### G851-07: The Panels link floats in the middle of a phone Buttons panel page
- **Where:** Buttons panel page, phone 375x812; `phone-light-buttons.png`
- **Kind:** layout
- **Severity:** low
- **Problem:** The design puts the Panels link "in the flow at the end" on the phone (docs/panels-design.md). With a two-row panel it sits alone at about y 330, 130 px under the last cell and 480 px above the bottom, with no label (from screenshot). It reads as a stray icon.
- **Change:** `web/panels.css`, in the phone part of the `.sode-panels__home` rule (line 2048), add `margin-block-start: auto;` so the link goes to the page foot. This needs `.sode-panels` to be a column flex box one window high on the phone; if it is not, add `display: flex; flex-direction: column; min-height: var(--vvh, 100dvh);` to `:root[data-layout="phone"] .sode-panels:not(.sode-ov, .sode-ed, :has(.sode-gridpanel))`.
- **Also check:** kiosk mode still hides it, and a 4-row panel that fills the window.

## Focus order (1920x1080, Tab from the page start)

The ring is the 2px accent outline on every stop unless noted. Fields get the accent border and a 1px accent shadow.

- **Main page:** Source, Destination, Levels, then back to Source (by design). Keyboard mode (Alt+Shift+K): focus on History, row cursor shown, key notes s, d, f, ⇧s, ⇧d; j moves the cursor.
- **Settings:** Preferences, This browser, My user, Look and feel, Routers, Access, Server (the contents list), then the form: Theme, Save for me, Layout, Save for me, Clock and so on down Preferences, then Change my PIN, My API keys, My API clients, My profile, Copy this, Export, Sign out, Lock, then the This browser fields.
- **/log:** Sode, Palette, Settings, Router status, the four range chips, one uptime bar (one stop per strip, C1-03 is done), the Show chips, From (the date field keeps Tab inside its parts), To, the filter boxes.
- **/panels:** Lock menu, (dead stop, G851-03), Sode, Palette, Settings, Inbox, Router status, Find a panel, New panel, each panel in the list, Launch, Edit, Delete, Push to panels, Send a copy, Assign to, Share, Notify check, Allow notifications, then back to Lock menu.
- **Buttons panel page:** Lock menu, (dead stop), Kiosk mode, Full screen, Normal width, Instance name, Save, each cell in reading order, Panels (bottom left), then back to Lock menu.
- **Grid panel page:** Lock menu, (dead stop), Settings, Panels, Edit panel, Full screen, Router status, Levels box, Find sources, Find destinations, and then the two boxes again and again (G851-01). The level picks are not Tab stops (the Levels box takes them as text).
- **Panel editor, Buttons:** Lock menu, (dead stop), Sode, Panels, Palette, Settings, Inbox, Router status, panel picker, Rename, Templates, Share, Copy link, Open panel, Live Editor, Page 1, its switch, Rename, Add Page, the panel grid (one stop, 2px offset), Panel tab, Name, Slug, Columns, Rows, Item link, Copy link, Title bar, Font size, Theme, Take mode, Guard, Fixed destination, Multi, then the level picks one by one (17 stops).
- **Panel editor, Grid:** as Buttons up to Live Editor, then the Sources list, then one "Pin to the edge" per row (G851-02).

## Proposed follow-up tickets

No running ticket grows. Each group touches its own files.

| Ticket | Entries | Main files |
| --- | --- | --- |
| Grid panel Tab order out of the search boxes | G851-01 | web/gridpanelrun.js, web/gridpanelfindbox.js |
| Tab stops in the Grid editor lists and the Lock menu | G851-02, G851-03 | web/editorgridlist.js, web/lockchip.js |
| Phone Buttons panel and phone touch sizes | G851-04, G851-05, G851-07 | web/panels.css, web/mobile.css |
| Phone Launch key hint | G851-06 | web/panelslist.js |

Totals: 7 entries, 2 high, 3 medium, 2 low. Measured contrast failures: none for enabled text or state colors in either theme; disabled controls are 1.62:1 (light) and 1.76:1 (dark), settled.
