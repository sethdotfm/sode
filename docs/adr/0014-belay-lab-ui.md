# Sode uses Belay Lab UI in place of PatchBay

Sode's web UI moves from PatchBay 2.4.0 (`web/vendor/patchbay`, `pb-` classes) to Belay Lab UI 0.2.2 (`web/vendor/belay-ui`, `bl-` classes). The owner chose Belay Lab UI over PatchBay on 2026-12-15. This closes the v2 gate #888. The kit's rules are its `llms.txt` and `GUIDE.md`. AGENTS.md gives the rules for Sode, and docs/color-roles.md gives the color roles.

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

## Owner decision (2026-12-16): Kit wins everywhere

Sode moved to the kit, but it still looked like Sode. The classes changed, but Sode CSS drew its own fields, buttons, chips and patch boxes beside the kit's (`sode-btn--fill` on 263 buttons, `sode-btn--primary` on 65, 4rem patch boxes). Sode had 12,460 lines of CSS against the kit's 3,418. The owner chose "Kit wins everywhere":

1. Every control is the kit's part as it is. A button is `bl-btn` or one of its variants, a field is `bl-input`, a chip is `bl-chip`, a heading in Settings is `bl-section`. Sode has no button classes of its own.
2. Sode CSS keeps only layout, as llms.txt says ("page CSS = layout"). `web/test/kitlook.test.mjs` reads each declaration in `web/*.css`. A property that is not layout fails, in every file and in a new file too, unless an `ALLOW` entry names it. The restyle waves took each file's count to zero, so the test has no per-file count now. AGENTS.md lists the properties.
3. The few looks that the kit has no part for are in the test's `ALLOW` list. Each entry gives its reason and its KIT-FEEDBACK.md entry or owner decision: the big scroll bars, the churning-letter confirm, the routed (green) Take result, the step-in frame, the level colors, the countdown of a timed close, the uptime graph, the phone's slide to take, Sode's logo, and the sticky heads of two Settings lists. Sans digits (`--bl-font-num`) were one until the owner chose the kit's mono digits (audit/spec.md G5).
4. Control heights are the kit's, which the Density pref sets. The 4rem patch boxes and the 2.5rem action height go.
5. The main page gets the kit's app toolbar and kit inputs at the Density size. Later waves do the pages.

The button variants follow the kit's GUIDE.md (docs/color-roles.md, Buttons): `bl-btn` is the default, `bl-btn--outline` is Cancel, `bl-btn--commit` applies unsaved changes and is every Take, `bl-btn--ok` completes a task and `bl-btn--danger` is an action that cannot be undone. A neutral alert or toast is the kit's grey `bl-alert--ok` or `bl-toast--ok`, not a Sode class.

For the owner to confirm. These two follow the kit's GUIDE.md, and they change ADR 0013:

- Green has a second job: `bl-btn--ok`, the finish of a task (Approve, Add, Make key, Send, Export). ADR 0013 and planner decision 1 above said that green is routed only, and that Sode does not use `bl-btn--ok`.
- Red has a second job: `bl-btn--danger`, an action that cannot be undone (Delete a page or an icon, Rotate, Revoke or Replace a key). ADR 0013 said that red is failure only.

Considered: keep `sode-btn--primary` and use green and red only as ADR 0013 says. Rejected: the owner chose the kit's look in all places, and a Sode button look is the thing that this decision removes.

## Owner decision (2026-12-16): The main page composer is Sode's own size

The owner liked the first demo (`integration/belay-ui`) more than the full integration. docs/research/kit-look-allowances.md compares the two, and its Status block gives the decisions. Points 1 to 3 of "Kit wins everywhere" stay. These changes apply:

1. **Point 4 changes.** Control heights are the kit's everywhere but the main page composer: the Source, Destination and Levels boxes, the + button, the arrow, Take and Clear. They are one tall height, `calc(var(--bl-control-h) + var(--bl-space-9))` (64 px at Density 2), so they follow Density and Scale. The boxes have large text (`--bl-text-xl`), and Take has `--bl-text-lg`.
2. **Point 5 changes.** The main page keeps the kit's app toolbar, placed in the page column, but its composer boxes are not kit inputs at the Density size. A large "Sode" title (`sode__mark`) is above the boxes, and the toolbar does not show the name a second time.
3. **The composer boxes** have the bright resting edge (`--bl-text-muted`) and the role strip inside the border, so that the border and focus ring go all the way round. The kit's `bl-rolebar--*` squares the corners of an input.
4. **Level colors come from the Level colors setting**, one source for the level picks, the History slots, the Grid pie and a Grid panel's picks. A level that is on fills its pick or slot with its color, with an ink that has contrast on that color.
5. **The Grid** keeps the kit's crosspoint buttons and gets more round (section 3 of the proposal), with a tint on a routed crosspoint.

New `ALLOW` entries in `web/test/kitlook.test.mjs`, the "main page composer" family. Each comes with the change that uses it, because the test fails an entry that exempts nothing:

| Entry | Property | Reason |
|---|---|---|
| `sode__input`, `sode__patch` | `font-size` | Large text in the boxes and on Take. KIT-FEEDBACK.md: No large field for a main entry box |
| `sode__lpick`, `sode__pick`, `sode__slot` | `color`, `background` | The Level colors setting fills a level that is on, with its ink. KIT-FEEDBACK.md: No level button, and no ink token for text on a signal color |
| `sode__mark` | its font | The large "Sode" title |
| `sode__input` | `border-color` | The bright resting edge. KIT-FEEDBACK.md: Control edge and outline button are too dim |
| `sode__input` | `background-image` | The role strip inside the border. KIT-FEEDBACK.md: The role bar squares the corners of an input |

Considered: keep "Kit wins everywhere" as it is. Rejected by the owner: without it, nothing on the main page shows a user where to start.

## Owner decision (2026-12-20): Role colors set kit tokens

The owner asked for Sode-wide colors for Source, Destination, Preset and Take ("Only adding globals, Sode wide for Source, Dest, Preset, and Take"). An Administrator sets them in Settings > Look and feel > Role colors (`sourceColor`, `destinationColor`, `presetColor`, `takeColor`). The owner confirmed two calls:

1. **The Take color also colors an unsaved Save.** docs/color-roles.md gives every Take and an unsaved Save one role, the kit's commit color.
2. **Sode may set the kit's `--bl-source`, `--bl-dest` and `--bl-commit` tokens** from these settings. This is the one exception to "Sode never sets a kit token". The rules are in `web/sodecolors.css` only, and they apply only while a color is set (a `data-sode-<kind>` mark on `<html>`, put there by `web/rolecolors.js`). They set the tokens and their hover, fill and ink tokens. A blank color takes the mark away, so the kit's own look shows again.

Preset has no kit token: it is a Sode property (`--sode-preset-c`). An idle Preset square fills with it, and a preset chip carries it as its role strip. Words on a chosen fill take black or white ink at 4.5:1 or more (`web/rolecolorrules.js`). Grid names keep the Grid's own mix of the role color into the control fill, so their hover and picked shades come from the chosen color as they do from the kit's. Their words take the black or white ink with more contrast on the mixed fill. State colors (failed, caution, routed, the view orange) do not change: viewed and current squares and names keep `--bl-view` and `--bl-confirm`.

New `ALLOW` entries in `web/test/kitlook.test.mjs`, with exact counts: "Role colors: kit tokens" (9, the token declarations) and "Role colors: fills and ink" (15). `web/test/kitseams.test.mjs` lets `sodecolors.css` set these nine tokens and no other. KIT-FEEDBACK.md: Role colors chosen by the user.

Considered: one color per item or per profile, named sets and name rules. Rejected by the owner: one color per kind only.

Cell colors: the owner asked for a color of its own on each display cell of a Buttons panel (2026-12-20). A fill cannot be drawn without a look, so this needs an `ALLOW` entry, "Cell colors" (3). The owner accepted it on 2026-12-21, and also the fills and ink of "Role colors: fills and ink" (15).

## Owner decision (2026-12-21): The pre-refresh Lock

The owner did not like the Lock as a kit dialog: "I don't like the new lock screen, can we use the old one? Like pre UI refresh." After a look at the old Lock, the owner added: "if we just update the shadows and round the keys a bit we will be in good shape." This exception is for the Lock and its PIN pad only (`web/lock.js`, `web/lock.css`, `web/lockbrand.js`).

- A frosted overlay covers the whole window, with no dialog box. The root keeps `bl-modal-backdrop`, so that key handlers skip it.
- A frame goes round the window in the color of the list cursor (`--bl-status-override`, sodeparts.css). The owner asked for the selected color. Offline, the frame is red and the kit's `bl-state-offline` stays on. This is the one place where a locked state shows a color.
- The old motion comes back. The frame and the blur grow in over 700ms, then the pad fades in, and the chip slides with the frame. The way out takes 1.5 times as long.
- The old sizes and spacing come back, in rem, so Density does not change them. The pad is a little wider than before, so a 24-character name fits.
- The keys are the kit's buttons with the kit's corners and shadow. Sign in is `bl-btn--ok` and Cancel is `bl-btn--outline`. The old keys were one grey.

New `ALLOW` entry in `web/test/kitlook.test.mjs`: "Pre-refresh Lock" (40). The Lock's motion moved there from "Motion restored". KIT-FEEDBACK.md: The Lock is not a dialog.

## Addendum (2026-12-31): A real PIN field on the Lock

The owner asked for a real PIN field on 2026-12-30. The PIN pad gets one, so that a screen reader, voice control, a paste and a password manager can use it. The field is transparent and lies over the dots at their full size. The look of the Lock does not change, but for the kit's focus ring on the dots row.

The five looks that it needs are a choice of the overnight run, and the owner has not confirmed them yet. The "Pre-refresh Lock" entry goes from 40 to 45: no border, transparent background and text, the text size (iOS zooms in on less than 16 px), and opacity 0 while Chrome shows its own fill colors.

## Update (2026-12-31): the kit is 0.2.5

`web/vendor/belay-ui/` holds the files of the 0.2.5 release as they are. The warn and commit yellow is gold, and the overlay shadow is darker in the dark theme. Two new parts of the kit are not in use yet: the big scroll bar (`js/bigscroll.js`) and Scale Auto. Sode keeps `web/bigscroll.js` and its fixed Scale steps. `panels/` is a draft for control panels and is there for reference. Sode embeds only the kit's `css/`, `fonts/`, `icons/`, `js/` and license files, so a browser gets none of the kit's docs.

## Addendum (2026-12-30): no green on the Multiview picker

- Green is not used on a Multiview Page and a Source Page (run 1 spec, 2026-12-30). The owner approved the picture of these Pages on 2026-12-30. The current source there has a frame in the strongest text color and the words "Showing here". This is for the source that the router confirms.
- Other panels keep green for the current source and for a good Result.
- The orange of a viewed or staged destination is on no button of a panel (hard rules 5 to 8, 2026-12-31). See the last addendum of ADR 0015.
- The orange of a viewed or staged destination and the Role colors of Source, Destination and Preset are not on these buttons either. The Take color is: "Staged" has the fill of Take. The Role colors are a choice of the overnight run, not confirmed by the owner.
- ADR 0015 has the part (`sode-tile`).

## Addendum (2026-12-31): The Lock holds nothing back

The owner asked for an audit of the motions: they "can also be pointless delay" (docs/research/motion-2026-12-31.md). The motion of the pre-refresh Lock stays, with these changes. They are choices of the overnight run, not confirmed by the owner.

- The page takes each press and key in the first frame of the way out. "Welcome" shows while the Lock fades, not before it.
- The frame, the blur and the site name keep 1.5 times the time, about 1 s. The owner's target for a motion is 1 s (2026-12-31): "Too fast and it breaks the point."
- The pad fades in with the frame, not after it.
- The chip slides in with the frame. On the way out it is in its place at once.

## What does not change

- The dark cockpit: a normal, healthy state shows no color.
- Red is failure only. The addendum "Kit wins everywhere" adds `bl-btn--danger`, for the owner to confirm.
- Amber is caution and every Take.
- Green is routed only. The addendum "Kit wins everywhere" adds `bl-btn--ok`, for the owner to confirm.
- The churning-letter confirm with its lockout.
- Big scroll bars, drawn by `web/bigscroll.js`.
- Status always has text, outside the panel pages.

## Gaps

Where the kit has no class for a need, Sode writes `sode-` CSS that reads only `--bl-*` semantic tokens, and adds an entry to KIT-FEEDBACK.md. Sode never edits a file in `web/vendor/belay-ui/`, never makes a new `bl-` class and never overrides one.

Considered: stay on PatchBay. Rejected by the owner. Also considered: the kit's `guard.js` in place of the churning-letter confirm. Rejected by the owner (decision 2). Also considered: the kit's own `data-bl-prefs` control. Rejected, since it stores one value for each browser and has no profile or Everyone's default.
