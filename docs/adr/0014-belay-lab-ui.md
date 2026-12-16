# Sode uses Belay Lab UI 0.2.1 in place of PatchBay

Sode's web UI moves from PatchBay 2.4.0 (`web/vendor/patchbay`, `pb-` classes) to Belay Lab UI 0.2.1 (`web/vendor/belay-ui`, `bl-` classes). The owner chose Belay Lab UI over PatchBay on 2026-12-15. This closes the v2 gate #888. The kit's rules are its `llms.txt` and `GUIDE.md`. AGENTS.md gives the rules for Sode, and docs/color-roles.md gives the color roles.

Belay Lab UI comes from PatchBay. 262 of PatchBay's 303 class names and 160 of its 171 token names have a `bl-` twin, so most of the rename is mechanical. The real work is where a meaning or the markup changes: the status colors, the accent, tooltips and the prefs.

## Owner decisions (2026-12-15)

1. **Base.** The work starts from `integration/overnight` (last night's run, PR #931), and it merges after #931. That run is not on `main` yet, and the new UI must not undo it.
2. **Takes stay amber.** A Take is `bl-btn--commit`. A staged route is an unsaved edit, so this agrees with the kit. The churning-letter confirm stays. Sode does not load `js/guard.js` and adds no `data-guard`. The churning letter and its lockout already make a person read before a Take, and a second guard would ask two times.
3. **Prefs.** Sode loads `js/prefs.js` and drives it from Sode's own layered prefs: This browser, the user's profile, and Everyone's default in Settings. Theme stays a Sode pref. Scale (100, 115, 130 or 150%) and Density (1, 2 or 3) become Sode prefs. The Compact pref becomes Density 1 (the owner approved this rename of `compact`). Sode writes the resolved values with `window.blPrefs.set`. Sode does not mount the kit's own `data-bl-prefs` control. Sode's root font-size rules go: the 90% Grid panel page and the growth to 150% above 2400 px. The reason: `prefs.js` keeps one value for each browser, but Sode has a value for each browser, each profile and each server.
4. **All of the UI moves at one time.** The panel pages move too. `web/vendor/patchbay` is deleted at the end. Two kits side by side would give two meanings for one color.
5. **Panel pages follow the viewer.** A panel page uses the theme, scale and density of the person who looks at it. A panel that stores its own theme keeps it. The Grid panel must fit 2500x750 at scale 100 and density 2. A panel is often on a screen with a fixed size, so the fit is part of the decision.

## Planner decisions (from the rules that were in force)

1. **Green stays routed only** (ADR 0013). Sode does not use `bl-btn--ok`. The main action of a form stays `sode-btn--primary`. A green button would give green a second job.
2. **`web/bigscroll.js` stays.** The kit says that Firefox uses the scroll bars of the OS, and that is the reason bigscroll.js exists. It is an entry in KIT-FEEDBACK.md.
3. **Panel pages keep their icon-status exception** (docs/panels-design.md). It becomes `sode-` CSS and an entry in KIT-FEEDBACK.md. A panel cell has no room for a status word.

## Owner decision (2026-12-16): Sode's own tip

Sode does not use the kit's tooltip. The kit's tip sits on a `bl-tip-host` wrapper around the control. A modal or a scroller can cut it off, so Sode already drew every tip itself. Thus the wrapper only held a string. It also took the place of its control in flex and grid rules, so about 60 CSS rules and a document-wide observer were necessary for it. Now a control has its tip in `data-sode-tip` (`setTip` in core.js), and tooltip.js draws it in one fixed element on the body. KIT-FEEDBACK.md has the gap.

## What does not change

- The dark cockpit: a normal, healthy state shows no color.
- Red is failure only.
- Amber is caution and every Take.
- Green is routed only.
- The churning-letter confirm with its lockout.
- Big scroll bars, drawn by `web/bigscroll.js`.
- Status always has text, outside the panel pages.

## Gaps

Where the kit has no class for a need, Sode writes `sode-` CSS that reads only `--bl-*` semantic tokens, and adds an entry to KIT-FEEDBACK.md. Sode never edits a file in `web/vendor/belay-ui/`, never makes a new `bl-` class and never overrides one.

Considered: stay on PatchBay. Rejected by the owner. Also considered: the kit's `guard.js` in place of the churning-letter confirm. Rejected by the owner (decision 2). Also considered: the kit's own `data-bl-prefs` control. Rejected, since it stores one value for each browser and has no profile or Everyone's default.
