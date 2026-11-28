# Findings: gap captures, desk and touch sizes (#850)

Slice: every page at 2560x1440, 3440x1440, 1280x800, 1366x768, 1370x900 and 1390x900, and a 1920x1080 touch screen (touch emulation on, `pointer: coarse`). Pages: setup wizard (steps 1 to 3), lock screen, main page, Settings (each topic), /log, /panels, a Buttons panel page, a Grid panel page, and the panel editor for both panel types.

Branch reviewed: `integration/design-review-overnight` at fecb2133, with the fixes for the 198 findings merged.

Method: a temporary browser check on the `internal/app` harness (swp08sim, `simApp` with one Administrator, main and panel page locks on, a 4x8 Buttons panel and a Grid panel). It took 107 screenshots and ran a probe on each page: root font size, page scroll, controls under 30px (the patchbay `--pb-control-h` at a 16px root) on the touch screen, scrollers with and without a big scroll bar, and nodes past the right edge. Screenshots and scripts are in `.scratch/overnight/captures/850/` (out of git). Numbers are measured unless marked "from screenshot".

What is good:
- The 4K rule from owner call 1 is in: the root is 16.89px at 2560x1440 and at 3440x1440 (height bound), 15.2px on the Grid panel page. No page has a horizontal page scroll at any size.
- Nothing changes between 1370 and 1390 px. The Settings breakpoint is now 73.75rem (1180 px), and the Grid panel steps are at 1150, 1278 and 1438 px. The 1380 px step in the brief is gone.
- Every page scroller has a big bar on the touch screen, except the two in G850-10 and G850-11.
- Buttons panel cells, the lock pad keys and the Grid crosspoints are far above 30px.

Dropped as already covered: the Settings column at 3440 (B1-32, B2-27, owner call 1), the empty band between the lock Name box and pad (A1-11), the Instance name row on panel pages (C2-39), the title offset on a Buttons panel page (C2-36), /log chip heights on the phone (C1-05).

Not reached: dark theme, the phone, keyboard focus order and reduced motion (#851, #852 cover them). The lock screen was captured at 2560x1440 only; later sizes resumed the session.

## Setup wizard

### G850-01: Back and Next are below the window on the Router step
- **Where:** setup wizard step 2 at 1366x768, 1280x800 and 1370x900; `wizard-2-1366x768.png`, `wizard-2-1280x800.png`
- **Kind:** layout, touch
- **Severity:** high
- **Problem:** The Router step is 893px high at 1366x768, 897px at 1280x800 and 907px at 1370x900. At 1366x768 the footer with Back and Next is fully below the window. At 1280x800 only the top 27px of Next shows. A person on a 1366x768 touch panel sees no way forward until they scroll. Enter works only from a text field.
- **Change:** `web/setup.css`, after the `.sode-setup .pb-modal` rule (lines 25 to 28), add:
  ```css
  /* Short windows: Back and Next stay in view while the step scrolls under them. */
  .sode-setup .pb-modal__footer {
    bottom: 0;
    position: sticky;
    z-index: var(--pb-z-sticky);
  }
  ```
  Patchbay already gives `.pb-modal__footer` its own background and top border, so the fields scroll under it.
- **Also check:** the Restore from a backup page (A1-21 moves its buttons), and the 4rem bottom margin of `.sode-setup` (`setup.css:23`), which must not leave a gap under the stuck footer.

### G850-02: The wizard dialog is still as wide as the page bar at 2560 and 3440
- **Where:** setup wizard steps 1 to 3 at 2560x1440 and 3440x1440; `wizard-1-3440x1440.png`, `wizard-1-2560x1440.png`
- **Kind:** layout
- **Severity:** medium
- **Problem:** A1-15 capped the fields at 48rem, but the dialog keeps the page bar's width (`setup.css:20-24`, `--sode-head-edge`). At 3440x1440 the dialog is about 2210px wide, the fields end at about x 1426, and Next is at about x 2770: 1340px of empty white between the last field and the button (from screenshot). The step chips are centred on the 2210px width, not on the fields.
- **Change:** `web/setup.css:20-24`, `.sode-setup`: keep the bar's edge on narrow windows and cap the width at the Access sheet's 64rem (A1-15 Also check):
  ```css
  .sode-setup {
    align-self: center;
    --sode-head-edge: calc(max(0px, (100vw - var(--sode-page-bar) - var(--sode-head-max)) / 2) + var(--sode-head-x));
    margin: 0 0 4rem;
    width: min(64rem, 100% - var(--sode-head-edge) * 2);
  }
  ```
  Update the comment above the rule: the dialog has the bar's edges up to 64rem.
- **Also check:** Run setup again in Settings uses the same view.

## Settings

### G850-03: The save bar is 20rem narrower than the Routers topic
- **Where:** Settings > Routers, Tie lines and Protects, every desktop size; `settings-routers-1366x768.png`, `settings-routers-1280x800.png`, `settings-routers-2560x1440.png`
- **Kind:** alignment
- **Severity:** medium
- **Problem:** The Routers topic sections are `min(60rem, …)` wide (`base.css:997-1002`). The save bar stays in the 40rem column (`base.css:894-898`, `.sode__settings`). At 1366x768 the sections end at x 1312 and Save ends at x 990. At 2560x1440 they are 1013px and 676px wide. Save floats 322px (1366) to 338px (2560) left of the right edge of the fields above it, and the bar's top rule stops in the middle of the tables.
- **Change:** mark the topic in view and widen the bar with it.
  - `web/settingstoc.js`, in `mark(cur)` (line 79): add `form.dataset.inView = sections[cur]?.dataset.topic ?? '';`.
  - `web/base.css`, inside the `@media (min-width: 73.75rem)` block after line 1002, give the bar the same width as the Routers sections:
    ```css
    :root:not([data-layout="phone"]) .sode__settings[data-in-view="routers"] > .sode__savebar {
      width: min(
        60rem,
        100vw - var(--sode-page-bar) - var(--pb-space-4) - max(var(--pb-space-4) + 12.5rem + var(--pb-space-8), (100vw - var(--sode-page-bar) - 40rem) / 2)
      );
    }
    ```
    Keep the two `width` expressions in step (comment on both).
- **Also check:** a Ctrl+J/K step from Protects to Access must narrow the bar again with no jump of the Save button under the pointer.

### G850-04: The sticky save bar holds the page footer, 96px on a 768px window
- **Where:** Settings, every topic, 1366x768 and 1280x800; `settings-routers-1366x768.png`, `settings-preferences-1280x800.png`
- **Kind:** layout
- **Severity:** low
- **Problem:** `#settings-foot` (the version, Report a bug and a second Communication Log button) is inside `.sode__savebar` (`index.html:739`), so it is stuck to the bottom with Exit and Save. At 1366x768 the bar is about 96px high, one eighth of the window (from screenshot). Fields scroll under two rows where one is needed.
- **Change:** `web/index.html:739`: move `<div class="sode__foot" id="settings-foot">…</div>` out of `.sode__savebar`, to just after its closing `</div>` (still in the form). Then it ends the page and scrolls. `settings.js:88` finds it by id and needs no change. Update the comment at `about.js:12` ("the save bar's copy") to "the Settings copy".
- **Also check:** the phone Settings foot (C1-24) uses the same node, and settings search still finds `#open-log`.

## Touch on the desktop layout (1920x1080, pointer: coarse)

### G850-05: Level chips are 22px on a touch screen
- **Where:** main page Levels box, panel editor Default levels (both panel types); `main-1920x1080-touch.png`, `editor-grid-1920x1080-touch.png`
- **Kind:** touch
- **Severity:** high
- **Problem:** Each of the 17 level chips is 22 x 22px (level 1 is 22 x 46px). They are a main control of the patch row and are pressed under time pressure. The patchbay control height is 30px, and `touch.css` raises only the search box.
- **Change:** `web/touch.css`, inside the `@media (pointer: coarse)` block:
  ```css
  .sode__pick {
    height: var(--pb-control-h);
    min-width: var(--pb-control-h);
  }
  ```
- **Also check:** the Levels box grows from 46px to 62px high. Take and Select None sit beside it in the subgrid (`desktop.css:55-74`), so check they keep one height. The Grid panel page has its own larger chips and must not change. Level colors in Settings (B1-20) show chips that are not buttons (`.sode__slot`), so leave them.

### G850-06: /log chips are 22px and uptime bars 15 x 20px on a touch screen
- **Where:** /log at 1920x1080 touch; `log-1920x1080-touch.png`
- **Kind:** touch
- **Severity:** medium
- **Problem:** The period chips (1 hour, 24 hours, 7 days, 30 days) and all 14 Show chips are 22px high. Each of the 96 uptime bars is a 15.3 x 20px button (a press filters the log to that period). C1-05 fixes the chip height only in the phone layout, and a desktop touch screen keeps the desktop layout.
- **Change:** `web/touch.css`, inside the `@media (pointer: coarse)` block:
  ```css
  .sode-log__chip {
    min-height: var(--pb-control-h);
  }
  button.sode-up__bar {
    min-height: var(--pb-control-h);
  }
  ```
  The bar width comes from the bar count and stays.
- **Also check:** the Download buttons beside the count, and that the bar strip (`base.css:2340-2360`) still lines up with its legend.

### G850-07: The Router status button is 23.5px high
- **Where:** the top bar on every page with a bar, the wizard too; every touch capture
- **Kind:** touch
- **Severity:** low
- **Problem:** `.sode__conn-open` ("Router connected. Router list") is 70.1 x 23.5px (63 x 21.1px on the Grid panel page). It opens the router list, the first stop when a router goes down.
- **Change:** `web/touch.css`, inside the `@media (pointer: coarse)` block: `.sode__conn-open { min-height: var(--pb-control-h); }`. The negative margin in `bar.css:169` keeps the bar height.

### G850-08: Settings sidebar entries are 28.3px and the footer links 18px
- **Where:** Settings, every topic, 1920x1080 touch; `settings-routers-1920x1080-touch.png`, `settings-look-and-feel-1920x1080-touch.png`
- **Kind:** touch
- **Severity:** low
- **Problem:** Each sidebar topic and section is 192 x 28.3px (`base.css:977-983`, padding `--pb-space-3`). The GitHub icon link is 18 x 18px and Report a bug 65 x 18px (`about.js:16-18`). The Level colors swatch under each hex field is 50 x 27px.
- **Change:** `web/touch.css`, inside the `@media (pointer: coarse)` block:
  ```css
  .sode__toc .pb-tab,
  .sode__colorpick-under {
    min-height: var(--pb-control-h);
  }
  .sode__links a {
    align-items: center;
    display: inline-flex;
    min-height: var(--pb-control-h);
    min-width: var(--pb-control-h);
  }
  ```

### G850-09: Grid panel page title bar controls are 28.8px on a touch screen
- **Where:** Grid panel page at 1920x1080 touch; `grid-1920x1080-touch.png`
- **Kind:** touch
- **Severity:** medium
- **Problem:** The Grid panel page root is 90% (14.4px), so every patchbay control in its title bar is 28.8px: Settings, Panels, Edit panel, Full screen, the Lock menu chevron, the Instance name box and its Save. A wall tablet is the main use of this page.
- **Change:** keep the 90% root (the Grid sizes in `web/gridpanel.css` are the spec) and raise only the title bar controls. `web/touch.css`, inside the `@media (pointer: coarse)` block:
  ```css
  /* The Grid page root is 90%, so its controls are a tenth under the patchbay height. */
  :root:not([data-layout="phone"]) .sode-panels:has(.sode-gridpanel) :is(.sode-panels__head .pb-btn, #lock-chip-more, #panel-device-name, #panel-device-name ~ .pb-btn) {
    min-height: calc(var(--pb-control-h) * 10 / 9);
    min-width: calc(var(--pb-control-h) * 10 / 9);
  }
  ```
- **Also check:** the 2500x750 Grid speed check after the change, and that the head row does not grow taller than the Levels deck beside it.

## Big scroll bars

### G850-10: The Grid editor's Sources and Destinations lists get the little bar
- **Where:** panel editor, Grid panel, Sources and Destinations tabs, every size; `editor-grid-1366x768.png`, `editor-grid-1920x1080-touch.png`
- **Kind:** scroll bar rule
- **Severity:** medium
- **Problem:** The lists are `ol.sode-pages__list.sode-edge__list` (`editorgridlist.js:71`). In `SCROLLERS` the first match wins, and `['.sode-pages__list', 'y', 'little']` (`bigscroll.js:32`) comes before `['.sode-edge__list', 'y']` (`bigscroll.js:34`). So a 200-row list that fills the window height gets an 11px bar (12px at 2560). AGENTS.md keeps little bars for small secondary lists.
- **Change:** `web/bigscroll.js`: move `['.sode-edge__list', 'y'],` above `['.sode-pages__list', 'y', 'little'],`. Add a node test in `web/test` that `.sode-pages__list.sode-edge__list` resolves to a big bar.
- **Also check:** the Buttons editor's Pages list (`.sode-pages__list` alone) keeps its little bar.

### G850-11: The No Administrator command scrolls sideways with a native bar
- **Where:** main page banner when no user is an Administrator, every desktop size; captured in a first run at 2560x1440 and 3440x1440 (the fixture user had no role)
- **Kind:** scroll bar rule, readability
- **Severity:** medium
- **Problem:** The banner is capped at 60ch (`base.css:1794`), so the recovery command in its `<pre>` (`index.html:54`) is cut after `docker compose exec sode /sode -make-administrator "NAME" && docker c`. The rest is behind a thin native horizontal bar, which macOS hides. It is the one way to recover a locked-out install.
- **Change:** `web/base.css:1930-1933`, `.sode__lock-help > pre`: add
  ```css
  overflow-wrap: anywhere;
  white-space: pre-wrap;
  ```
  `user-select: all` stays, so one click still selects the whole command, with no line break added to the copy.
- **Also check:** the phone copy of the banner.

## Main page

### G850-12: At 3440 the patch row stops 240px short of the page edge
- **Where:** main page at 3440x1440; `main-3440x1440.png` (compare `main-2560x1440.png`)
- **Kind:** alignment
- **Severity:** low
- **Problem:** The Levels group is `grid-template-columns: minmax(6rem, 14rem) auto; justify-content: start` (`desktop.css:64-65`, from A2-06). On a page wider than the row needs, Clear ends at about x 2573 while the top bar, the History rule and Filters end at about x 2812 (from screenshot). At 2560x1440 the edges meet.
- **Change:** `web/desktop.css:65`: `justify-content: start;` to `justify-content: end;`. The text box keeps its 14rem cap, and Take and Clear end on the page edge. Update the comment above (lines 62 to 63).
- **Also check:** 1920x1080 and 3840x2160 (the Levels label moves with the box), and the Grid popup, which reuses the Levels box.

## Proposed follow-up tickets

No running ticket grows. Each group touches its own files.

| Ticket | Entries | Main files |
| --- | --- | --- |
| Setup wizard on short and wide windows | G850-01, G850-02 | web/setup.css |
| Settings save bar width and height | G850-03, G850-04 | web/base.css, web/settingstoc.js, web/index.html, web/about.js |
| Touch hit sizes on the desktop layout | G850-05, G850-06, G850-07, G850-08, G850-09 | web/touch.css |
| Big scroll bar gaps | G850-10, G850-11 | web/bigscroll.js, web/base.css |
| Main page patch row at ultrawide sizes | G850-12 | web/desktop.css |

Totals: 12 entries, 2 high, 6 medium, 4 low.
