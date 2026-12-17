# Consult on the UI audit

Checked against the code at 770374bd and shots 123 and 149.

## 1. The cause grouping

**Missing cause A: the guard reads CSS only.** `kitlook.test.mjs` cannot see a class chosen in JS. The main-page identity fills come from `bl-xpt--source|dest` in `routes.js:60`, not from Sode CSS. The summary blames ALLOW entry 11 for cause 3, but entry 11 matches panel selectors only, and O3 lets panel pages keep color. ALLOW exempts 327 declarations, not about 200 (entry 11 is 107, confirmed).

**Missing cause B: the rules contradict each other.** O1 and O2 ask for Sode looks (rim, role bar, square swatch with a number). O4 and the guard forbid any Sode look. `sode__end--src/--dst` have no CSS because the guard would fail it. Until an ADR names the chip and the swatch as Sode-owned parts, as ADR 0014 did for the composer, the fix cannot pass its own guard.

**Missing cause C: stale rules.** AGENTS.md still says patchbay, `pb-` classes, `sode-btn--primary` and the 4K growth. Cause 12 is one symptom.

**Cause 3 is three causes.** Split it: identity fills (they go when the chip lands, cause 1), a status tone table (History, banners, uptime, router pill), and button roles (the same as cause 11, merge them). The Buttons panel items are S1 faults on panel pages, not O3. Move them beside cause 4.

**Claims that fail a check.**

- "No `bl-empty` anywhere" is false: `editorgridlist.js:83`, `gridpanelempty.js:40`, `panelslist.js:122`, `notfound.html`.
- "Green Open Sode and Finish" is not a finding. `docs/color-roles.md:99` lists both under `bl-btn--ok`, and K7 and K9 allow it. Ask the owner.
- "History Failed has no tone (`data-tone` unread)" is an earlier owner decision, written in `statustext.js:1`. Ask the owner.
- "Three tooltip mechanisms" overstates. `tooltip.js` serves 37 `data-sode-tip` uses with the kit's `bl-tip` look, and KIT-FEEDBACK records why the kit wrapper is not used. The finding is the 10 native `title` attributes.
- "Density 3 clips chip names" (shot 149) is a History column width, not a chip fault. Move it to cause 8.
- The Communication Log's "small button" chip is a recorded workaround: a pressed `bl-chip` takes the accent. The Sode chip needs a pressed look.

Confirmed: `base.css:334-339` beats `bl-modal--*` with `width: max-content`; no 4K rule exists in CSS; the Density 3 and protect badge faults show in shots 149 and 123.

## 2. Fix order

**Step 0, one change, first.** Rules and baselines. Write O1 to O5 and the answers into an ADR, color-roles.md and AGENTS.md. Make the capture test repeatable and take baselines before any style change.

**Step 1, shared parts.** One change each.

1. Chip. `endShow` and `endPick` in `routes.js` already build every route end. Change the look there with one `sode-chip` rule, then move the other chip builders to it. Identity fills leave the main page in the same change.
2. Level swatch. One builder (`levelbox.js`), one size variable, one ink-by-contrast function.
3. Dialog. Delete the `base.css:334-339` width rules and give each modal a kit size class in the same change.
4. Status tone table. One module, kind to kit class.
5. Button role table. A list in color-roles.md and a census test.

**Step 2, after their parts.** History and tables (need 1 and 2 for row height). Text room and Density 3 last, when chip and swatch sizes are final. Page shell, then Settings structure.

**Parallel.** After step 0: chip, swatch, dialog and tone table can run together if one agent owns `base.css` and `index.html`. The Grid field restore (`gridpanelnodes.js`, `gridpanel.css`) can start at once; its deck and `gridpanelconfirm.js` take the swatch and chip later. The page shell goes alone. It touches six HTML files and the Lock chip.

## 3. Keeping "style only" honest

- **Tests select by class.** `internal/app/*_test.go` holds about 2260 class selectors: `.bl-btn` 71, `.bl-modal__footer` 35, `.bl-tab` 20, `.bl-badge` 19, `.bl-menu__item` 17. Rule for this run: a diff in a `_test.go` file may change a selector string and nothing else, and a reviewer reads those diffs apart. Keep old `sode__` hooks on new parts.
- **JS selects by class.** `.bl-menu__item`, `.bl-check`, `input.bl-input`, `bl-selected`, `.sode__hist-row.bl-selected`, and `.bl-modal-backdrop:not([hidden], #grid-pop)` in the Escape stack. Grep a class before you change it.
- **Element type.** `endShow` is a span and `endPick` is a button. One look must not become one element. Check: the count and order of tab stops in each captured state are equal before and after.
- **Footer order.** DOM order is Tab order and decides the Enter default. Six orders to one changes focus order, which the rubric forbids. The owner must allow it by name. CSS `order` is worse: sight and Tab then disagree.
- **Guard.** No page loads `guard.js`. A kit `data-guard` without it shows a shield and fires on the first press. Add neither. `data-sode-guard` and the churning letter stay.
- **Disabled reasons.** Add text. Do not change `disabled` to `aria-disabled`: the press then fires.
- **Row heights.** A square swatch makes rows taller. Check each virtual list constant (`editorrouterlist.js:112`, `ROW_REM`).
- **Do not do.** The kit tip wrapper (breaks `>` selectors), History rows to `<table>`.
- **Check.** Extend the capture test to write, for each state, the accessibility tree (role, name, state) and the tab order into `.audit-NNN.json`. The fix must leave that file equal except for added text.

## 4. Guards

**ALLOW list.** Add a `file` field so a panel entry cannot match `base.css`. Give every entry a `prop` list. Add `max` per entry so growth fails. Split entry 11 into marks, rings and animation. Add `sode-chip` and `sode-level` with exact properties.

**Markup census (node test over strings in `web/*.js` and `*.html`).**

- `bl-chip` and `bl-xpt` appear only in the chip module and panel files.
- `bl-xpt--source|dest|tieline` appear only in panel files (O3).
- `bl-level` appears only in the swatch module.
- Every `bl-modal` has exactly one kit size class, and no Sode CSS sets a width on `.bl-modal`.
- `bl-btn--commit` and `bl-btn--ok` appear only in listed files.
- No `title=` outside a short list.
- No `bl-grid` around a `bl-table`.
- AGENTS.md has no `pb-`.

**Computed-style census (one browser check).** A fixture page shows every chip and swatch kind. Assert one set of radius, border, height and aspect ratio.

**Screenshots.** The capture is not repeatable yet: wall-clock times, a random port in the header, the churning letter. Fix those, then keep about 20 baselines made on the CI image, compared with a tolerance. Do not baseline all 263.

**Density 3 and 3840.** Test overflow, not pixels: at Density 1, 2, 3 and widths 1280, 1920, 3840, no element has `scrollWidth > clientWidth` unless it is `bl-truncate` with a tip, and no button leaves its container. Five pages, in the existing browser shards.

## 5. The owner questions

1. Grid popup: O3. It is on the main page. Keep the old field shape with role bars and no fills.
2. Level 1: move off green. Green is routed only. Which color is a real taste call.
3. Staged destination: orange `--bl-view`, as color-roles.md says. Amber is every Take.
4. Success banner: keep green. It is the routed result and not a resting state.
5. Scroll bars: bigscroll.js. The swap changes behavior and Firefox cannot size kit bars. Amend O4's wording.
6. Text for existing state: yes where no new JS state is needed (empty words, disabled reasons). PIN dots and data age need new state, so they go to another run.
7. 4K: drop it. The kit says set no html font size with prefs.js. Offer the kit Scale and fix AGENTS.md.
8. O1 details: base surface fill (not literal white, so dark works), a role bar only where a role exists, one look for both. Whether a pressable chip gets a visible cue is a real taste call.
9. Numbers: sans digits with tabular figures. Real taste call.

**Missed questions.**

- May Sode own the chip and swatch CSS now (an O4 amendment), with a kit request filed?
- Do `bl-btn--ok` buttons stay green outside panel pages?
- Does History "Failed" get red text?
- Are level colors a stated exception to O3?
- May dialog footers change order?
- Is Density 3 supported on the desktop main page, or is it for touch panels only?
- Is the phone layout in this run?

## 6. What to drop

- CM-002 and CM-003, and the three-tooltip finding (keep the 10 `title` uses).
- Send to KIT-FEEDBACK.md, do not patch: slashed zeros (they show in sans digits in shot 123, so the font draws them), the menu inset bar, a pressed look for chips. "Viewed destination reads red" is already there ("The muted view tint reads as red").
- Behavior, so out: native number and datetime fields, the switch used as a check box, `bl-scroll`, Take enabled on a protected destination.
- Dead and duplicate rules: a separate change with no visible effect, after baselines exist.
- Settings structure (cause 7): much markup churn for medium findings, and Settings search and the one Save depend on it. Defer it.
- Before you restore the lost-link wire colors, note that ece41e8a removed them on purpose under ADR 0014. Use kit banner tones, not the old colors.
