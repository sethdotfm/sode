# AGENTS.md

Notes for AI agents working in this repo. Only the non-obvious is here; code and git history hold the rest.

Sode: keyboard-first web patching for one or more SW-P-08 routers (Ross Ultrix). Settings table and protocol summary are in docs/reference.md.

## Commands

```
go test -short ./...   (fast group, about 25s: run before every commit)
go test ./internal/app -run TestName -v   (while editing)
go test ./internal/app -run '^TestChromeName$' -v   (only the browser checks you added or changed; CI runs the rest)
SODE_STRESS=quick go test ./internal/stress -run '^TestStress$' -v -count=1   (30 people and 20 agents, about a minute; `soak` and `limit` too, docs/research/stress-2026-12-24.md)
go test ./...   (everything, several minutes: only when touching the browser harness, swp08sim or timing code; use run_in_background)
```

Develop fast: do not run area-wide or full browser suites locally, push and let CI run them (owner's rule). Pass -timeout (10m for the full run) so a hang fails early. Rerun a failing browser check alone before you call it a regression.

```
go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...   (2026.2.2; CI runs it in lint, so it must be clean)
node --test 'web/test/*.test.mjs'
go run ./cmd/swp08sim   (simulator on :8910, SIM_* env in cmd/swp08sim and docs/reference.md)
SODE_ROUTER=127.0.0.1:8910 SODE_DEBUG=true go run ./cmd/sode   (:8080, SODE_DEBUG hex-dumps SW-P-08)
docker compose --env-file sim.env --profile sim up --build   (the setup code is `test`; compose stops with no code)
```

Format and lint run as a PostToolUse hook (.claude/settings.json, .claude/hooks/lint.sh). On .go: gofmt + go vet. On web/*.js, web/test/*.mjs, web/*.css: Prettier 3.3.3 through npx (config .prettierrc.json, no package.json) + node --check. On web/*.js and web/test/*.mjs: ESLint 10.14.0 through npx (eslint.config.mjs, `no-undef` and `no-unused-vars` only, browser globals listed by hand). CI's lint job fails on drift: `gofmt -l`, `prettier --check` on the same globs, and `npx --yes eslint@10.14.0 web`. Never `eslint .`, since .claude/worktrees holds a repo copy. The first npx run per machine downloads ESLint and can look hung. Exit 2 reports back. Do not hand-format. Web modules are capped at 1000 lines (imports.test.mjs); split a module before it crosses the cap.

Test groups: fast is what `-short` runs. Browser checks are named `TestChrome*`, since CI selects them by name; browserTest fails any other name that starts Chrome. Leak checks are `TestChrome*HoldsNoMemory`. Slow non-browser tests call slowTest(t); add it to any test over about a second. internal/app's TestMain calls config.UseTestCosts (1000 PBKDF2 rounds, no fsync), so a test that needs a slow PIN check stores a full-cost hash itself (lock_held_test.go). CI (ci.yml): `lint`, `go` (all non-browser), `browser` (6 shards by `-list`, failures rerun once and reported as flaky), `leak`. Its `stress` job is the quick stress test with `-race`. PRs into integration/* and docs-only PRs run lint plus `-short`. `ci-ok main` is the one required check. A flaky warning in CI is a bug to fix, not to ignore.

Without SODE_CONFIG, config comes from SODE_* env and is not persisted. The web UI is go:embed (web/web.go): restart after frontend edits.

## Key decisions

- Go, stdlib-first. Deps only coder/websocket and yaml.v3; no new deps or frameworks without asking. Distroless image, HTTP :8080 (TLS is the user's proxy).
- SW-P-08 over TCP to one or more routers (`routers` in config.yaml, one matrix each), always extended commands (16-bit src/dst). Protected destinations are refused before sending. Auto-reconnect and keepalive. Names come from the router, re-polled (default 60s).
- Levels: wire = level + offset. Internally levels are UI 1..N everywhere. levelNumbering (1, 0, va) only changes display (Level.Label) and typing (parseLevels in levelview.js). No free-text level names (user asked for removal).
- Config lives in /data/config.yaml, edited in Settings. A config path with no users runs the setup wizard (docs/agents/server.md), whose Finish writes the file; SODE_* env only fills the wizard. Save stays open; leaving with unsaved server settings warns once, a second try discards.
- Frontend: vanilla ES modules, no build. The UI kit is Belay Lab UI 0.2.5 in `web/vendor/belay-ui/` (VERSION file). Its docs, `templates/` and `panels/` are not embedded. ADR 0014 gives the owner's decisions for it. Before you write or change a screen, read `web/vendor/belay-ui/llms.txt` (classes, tokens, markup) and `GUIDE.md` (rules for the user). Copy markup from llms.txt; never guess a class name. When the two do not agree, obey GUIDE.md and add a KIT-FEEDBACK.md entry.
  - Kit wins everywhere (owner, ADR 0014 addendum). Every control is the kit's part as it is. Do not change the kit: never edit a file in `web/vendor/belay-ui/`, never make a new `bl-` class, and never override one in Sode CSS. Put the `sode-` class beside the kit's on the element (web/test/kitseams.test.mjs).
  - The one exception to "kit wins everywhere" and "Sode CSS is layout only" is the Sode-owned parts: `sode-chip`, `sode-level` (owner, ADR 0015) and `sode-tile`. `sode-tile` is the buttons of a Multiview Page and a Source Page (ADR 0015 addendum). The owner approved the picture of it on 2026-12-30. Its 2026-12-19 addendum adds three marks. They are the role strip inside the rim (`sode-role`), `sode-cursor` in the override color and `sode-here` on the left. A table head with a fill sits in a `bl-panel`. They read only `--bl-*` tokens, but `sode-chip--preset` also reads `--sode-preset-c` (Role colors, web/sodecolors.css). They are KIT-FEEDBACK.md candidates and they move upstream later. No other Sode look is allowed.
  - Large-screen scale is the kit's job (upstream work in its `prefs.js`). Sode sets no root size.
  - Sode CSS is layout only. A declaration in `web/*.css` sets only layout: the box (display, grid, flex, gap, margin, padding, sizes, overflow) and its place (position, inset, z-index, alignment, order). Text flow and pointer behaviour count as layout too (white-space, text-overflow, text-align, list-style, cursor, touch-action, user-select, overscroll-behavior, isolation). `LAYOUT` in the test has the full list. `content: ""` or `none` is layout. A border or outline of 0 or none is a look: it takes away the edge of a kit part. Never reset a kit part's edge; use markup that has no edge in the kit (a plain element, the `--flush` variant, `bl-kv`). A custom property is layout when its value is only lengths, calc() and the kit's size, space, edge width or stacking tokens. Never set a kit token (`--bl-*`) in Sode CSS or JS: it changes every kit part that reads it. The one exception is the Role colors (owner, ADR 0014 addendum 2026-12-20). `web/sodecolors.css` sets `--bl-source`, `--bl-dest`, `--bl-commit` and their hover, fill and ink tokens. It does this only while `web/rolecolors.js` marks `<html>` with `data-sode-<kind>`. The Cell colors also live in `web/sodecolors.css`. A display square on a Buttons panel fills with its own color. `web/cellcolor.js` gives it `--sode-cell-c` and a `data-tone` mark. The owner accepted their `ALLOW` entry on 2026-12-21 (ADR 0014 addendum). Color, background, border, shadow, outline, font, opacity, filter, transform, transition and animation are a look. For a look, put the kit part, a kit utility or a kit modifier in the markup. Examples are `bl-label`, `bl-hint`, `bl-note--error`, `bl-badge` and `bl-enter`. `web/test/kitlook.test.mjs` fails on any look outside `ALLOW`, in every `web/*.css` file (a new file too). The few kept looks are in its `ALLOW` list, each with its reason and a KIT-FEEDBACK.md entry or an owner decision. A new entry needs the owner. The main page composer is a kept look (ADR 0014, "The main page composer is Sode's own size"). The Source, Destination and Levels boxes, Take and Clear are one tall height with large text. The boxes have a bright edge and the role strip inside the border. A large "Sode" title is above them. Its `ALLOW` entries are the "main page composer" family. Everywhere else, heights are the kit's. Never open issues on belaylab/ui: a person reads KIT-FEEDBACK.md and reports them.
  - Icons: only ids that are in the kit's `icons/lucide.svg`; never fake one. The one exception: Sode-owned icons (`sode-` names, owner-approved) live in web/sodeicons.svg, outside web/vendor: `sode-grid` and `sode-server-nas`. The second is a copy of Lucide's `server-nas`, the owner's pick for a router, since the kit's sprite lacks it.
  - Prefs: Sode's layered prefs (Theme, Scale, Density) resolve the values and write them with `window.blPrefs.set`; the kit's `js/prefs.js` puts them on `<html>`. No Sode CSS or JS sets `data-theme`, `data-density`, `data-scale`, `data-scrollbars` or a font size on `<html>`. The one exception is `data-theme` from prepaint.js for the first paint. The kit applies a theme in a view transition after the first frame. prepaint.js holds the one bridge to the kit (`sodeKit.apply`); device.js calls it. The kit's `data-bl-prefs` control is not used. Panel pages follow the viewer. The phone uses Scale too (WCAG 1.4.4). At Scale 150 on a 320 px screen, a row that does not fit wraps. It never hides or cuts off an action (WCAG 1.4.10). Never zoom.
  - Do not load the kit's `js/guard.js` and do not add `data-guard`: the churning-letter confirm already guards each Take (owner decision).
  - Sizes in rem; numbers use `--bl-font-num`, `--bl-font-mono` is for code/hex; no per-theme CSS. Status always with text. Tooltips: `setTip` or `el({ tip, tipPos })` puts `data-sode-tip` (and `data-sode-tip-pos`) on the control itself, and tooltip.js draws it. Never use the kit's `bl-tip-host` or `data-bl-tip`. Buttons are the kit's variants (docs/color-roles.md, Buttons). `bl-btn` is the default and `bl-btn--outline` is Cancel. `bl-btn--commit` applies unsaved changes and is every Take (the Presets dialog's Save is plain, since it is beside Take). `bl-btn--ok` completes a task. `bl-btn--danger` is an action that cannot be undone. There is no `sode-btn--` class (kitlook.test.mjs). Icon-only ghost buttons need `bl-btn--icon`; layout.js sets `data-bl-layout="phone"`.
  - Rules agents break most: a control shows device state, not the state that was asked for (`aria-busy="true"` until the device confirms). A button that can show `bl-btn--loading` has `bl-btn--async` and keeps its label. `bl-modal` goes inside `bl-modal-backdrop`, and a floating menu in `bl-menu-wrap`. Keyboard scripts for menus, tabs, dialogs and grids are Sode's (WAI-ARIA Authoring Practices).
  - Before a screen is done, look at it over HTTP: dark and light, Scale 130%, each Density (1, 2, 3) and reduced motion. No request to `web/vendor/belay-ui/` fails, and the computed font family starts with `AH`. Also look at a long name, a long list and an empty list, and use each control with the keyboard.
- Colors: one job each, and a healthy state shows no color (dark cockpit). Red is failure and the kit's `bl-btn--danger`. Amber is caution and every Take (`bl-btn--commit`). Green is routed (`--bl-confirm`, read by a `sode-` class) and the kit's `bl-btn--ok`. The two button jobs wait for the owner to confirm them (ADR 0014 addendum). The kit's `ok` status is grey. A level's color comes from the Level colors setting in all places: the level picks, the History slots and the Grid (ADR 0014). An Administrator can choose the Source, Destination, Preset and Take colors (Role colors, Settings > Look and feel). They take the place of the kit's tokens (the kit token exception above, ADR 0014 addendum 2026-12-20), so each color keeps its job. Read docs/color-roles.md and ADR 0013 before you add a color.
- **Buttons stay in place (strict owner rule, 2026-12-21).** A press never changes the shape or the place of a button or a field. The press that causes the change can be anywhere on the screen. The reason: a press on Save moved Take under the pointer, and the next press was a take.
  - Keep the room of a control that does not apply now, and disable the control. Do not remove it. `showSlot` (core.js) keeps the room of a row that comes and goes.
  - Give a button the width of its longest label ("Confirm remove", "Take 999"). Give a note or an error its room before it shows.
  - The main page has one exception, and it is vertical only (owner, 2026-12-22). What is under the boxes (`.sode__below`, the staged routes, the result) is as high as what it holds. It has no blank room and no scroll inside. So Presets and History can move up and down. They never move sideways, and no control in the boxes row moves (the boxes, Take, Clear, +, Last, Next, Show all, the level picks). Last and Next each have a fixed slot, all of one width, and one with nothing to fill is disabled in it.
  - The phone has one exception (owner, 2026-12-24). While a composer field has the focus, Presets, History and the header buttons hide, and the name with the Server and Router state stays. The row of Last and Next comes over the composer's bar, and the bar does not move (owner, 2026-12-29). The layout waits for the end of a press, and `guardPress` (mobiletyping.js) stops a second press in the same place when they come back.
  - Lists are the only exception: their rows can come, go and move. A button beside a list is not in the list.
  - A press can close a dialog or open the next step. Then no Take and no Delete is under the pointer.
  - A button that asks for a second press in the same place calls `guardNext()` (pressguard.js) when it arms. So does a Remove whose next row comes under the pointer. A second press then does nothing for 400 ms.
  - The `TestChromeButtonsStayInPlace*` checks hold the rule. Add a case for each new button that changes something on its screen (docs/agents/browser-checks.md, Buttons stay in place). A new exception needs the owner.
- **Hard rules: Sode never sends a false signal (owner, 2026-12-30).** An engineer acts on a look or a word before thinking. A break is a must-fix, and each rule gets a check in CI. Buttons panels: `web/panelrow.js`, `TestChromePanelNeverActsOutOfSight`, `TestChromePanelGuardSaysItsNextStep`, `TestChromePanelStateWords`. The words of the states: `web/statewords.js`. What still breaks a rule, with its reason: `web/test/falsesignals.mjs`. Only make that list shorter.
  1. A press changes only what the page names. When this Page does not show the destination that a source press changes, the row over the grid names it.
  2. Take says how many routes it sends when it sends more than one, or one that this Page does not name.
  3. A failure stays until a person acts on it. No clock and no other text takes it away.
  4. A guard always says its next step ("Press again", "Hold to take"), with any caption.
  5. Finished looks finished: five seconds after a good take, a cell looks as before, but for the mark of the current source. Only a failure reads as failure red, in both themes.
  6. No bare color on a button or a tile looks like a status. A numbered level swatch is not bare. The color pickers warn, and do not refuse.
  7. One state has one word, one icon and one color on each page. On a panel, yellow means Take or "waits for Take" only.
  8. Sode shows what it knows: Take is off, with the reason, when each destination is protected or its router is down. An item of a down router looks down in each place.
  9. A control that is off says why, in words.
  10. A panel that sends on one press says so in words.
- Big scroll bars: where a user must scroll, give a big scroll bar that always shows, drawn by web/bigscroll.js. Users work with trackpads, touch screens, trackballs or a pointer with no wheel, often under pressure. Native bars are not enough, since Firefox cannot size them and macOS hides them. The kit's `bl-scroll--lg` does not size Firefox bars either, since Firefox uses the bars of the OS. Do not load the kit's `js/bigscroll.js` or use its Scale `auto` yet (ADR 0014, the 0.2.5 update). Big is the default size; use little only for small secondary lists (a match list in a small box, the filter sets row). Add a new scroller to `SCROLLERS` (docs/agents/web-layout.md). The phone layout keeps native bars, but for the phone Buttons panel's sideways scroll (bigScroll's `phone` option).
- Comments: context only (why, invariants, quirks, keep-in-step links); never restate the code, no issue numbers (git history has them).
- Panel pages (`/panels`, `/panels/public`, `/panels/editor`, `/panels/<id>`) show status as an icon with optional text, an exception to the kit's "status always with text" (docs/panels-design.md). The one other exception is the Server and Router state in the phone header, which is icons only in each state (owner, 2026-12-29). Nothing else in Sode gets it. They share the `panel` page lock (`locks.panel`) and sit at different URL depths, so their HTML uses `<base href="../">`. A signed-out person can open only `/panels/public` (the public directory) and a Public panel while that lock is on.
- The hello reaches locked pages, so it carries each user's name and PIN length (`users`, 0 for no PIN) and nothing else: hello() blanks cfg.users. The Users editor asks usersList. Keep new user fields out of anything sent before the PIN is entered (TestUsernamesStayOutOfPublicMessages).
- Confirm dialog: churning random letter plus lockout (default 500ms, Enter optional).
- Version (#95): Version and Stage in internal/app/version.go, sent in hello as BuildLabel(), shown in Settings, noted in README's Version line. Every release bumps both and adds a CHANGELOG.md section (#147). A PR with a user-visible change adds a `changelog.d/<slug>.md` fragment and never bumps. TestVersionNoted fails on mismatch, or with SODE_RELEASE_TAG if the tag differs or the heading says unreleased. See RELEASING.md. Only promote.yml is allowed to push the latest image tag.

- Writing: all docs, UI text and comments follow docs/ste.md (based on ASD-STE100). GLOSSARY.md has priority over it. internal/app/ste_test.go checks it; `STE_REPORT=<file>` writes the hit list.
- Vocabulary: use GLOSSARY.md's terms in code comments, docs and UI text. TestRetiredWordsCoverGlossary and the scans in internal/app/vocabulary_test.go fail on any _Avoid_ term used in docs or UI strings unless its row names the pending ticket. docs/research/ is skipped, since it quotes outside sources. A new _Avoid_ term needs a row; a finished sweep clears its ticket. TestIdentifiersUseGlossaryWords applies the same rows to web identifiers and file names (strings, so wire types and `sode-*` keys, are out of scope). A kept name goes in identAllow with its reason. A route is the per-destination unit, so names for one say route, not take.
- v2 reads no v1 files (docs/agents/server.md, config load). config.yaml carries `format: 2`, and a v1 install moves to `/data/v1/` on start. The first v2 page load clears v1 `sode-*` keys. A page reloads when the hello's build label changes. There are no legacy read paths.
- Kept old names: persisted and sent names follow GLOSSARY.md. v2 renamed the v1 wire, config, env, simulator and `localStorage` names; docs/persisted-names.md lists old and new. Name kept names in backticks. A new rename of a persisted or sent name needs the issue owner's approval. TestAllowlistsMatchSomething fails on a vocabAllow or identAllow entry that exempts nothing, so drop an entry when its name goes.
  - `salvoGroup`, `fireMode` `native` and the `salvo*` request kinds are the router's own salvo and are correct.

## More notes (read the file when your task touches it)

- docs/agents/settings-saves.md: Settings and saves. Read before touching device defaults, Settings search, the one Save and its sources (Manage users, API), data-apart or the Settings form.
- docs/agents/server.md: Server architecture. Read before touching the SW-P-08 client, takes, check, undo, failures, late answers, HTTP routes, the WebSocket, config load or the simulator.
- docs/agents/web-layout.md: Web layout. Read before touching web modules and import rules, the two layouts, keyboard mode and key plumbing, Last and Next chips, socket freshness or source ends.
- docs/agents/history.md: History, ext and External follow. Read before touching History, undo, ext/found entries, External follow entries, filters and filter sets, stacked sets, Redo, quick search.
- docs/agents/users-locks.md: Users and locks (#151). Read before touching users, PINs, page locks, the policy table, sessions and tokens, lock screen, tab sign-in, the Lock.
- docs/agents/profiles.md: Profiles (#161), guests (#187), sharing (#169). Read before touching profiles, guests, the profile editor, export/import, Item links, server config export/import.
- docs/agents/comm-log.md: Communication Log (#72, /log). Read before touching /log page, Communication Log rows, event rows, uptime graph.
- docs/agents/router-verified.md: Verified against the real Ultrix (2026-10-22, 172.17.60.101:8910). Read before touching what was measured on the real Ultrix and the protocol quirks Sode depends on.
- docs/agents/browser-checks.md: Browser checks (headless Chrome against swp08sim, `go test ./internal/app -run TestChrome`). Read before adding or changing one.
- docs/agents/presets.md: Presets. Read before touching presets, the Presets strip and preset keys, the editor and popup, and Palette pins.
- docs/agents/salvos.md: Native fire mode (#154). Read before touching fireMode native, the router's own salvos and the simulator's native-mode options.
- docs/agents/panels.md: Panels storage, keys, the browser session key, seams, Push and live update, monitoring and gotchas. Read before touching panel files, panel API clients and keys, `web/sessionkey.js`, Push or the panel pages' tests. Read it also for a Grid panel (`web/gridpanel*.js`, `panelgrid.go`, the editor's Sources and Destinations tabs).
- docs/panels-design.md: Sode Panels (4x8 grid pages on `/panels`, driven over `/api/v1`). Read before touching panels (Buttons or Grid), the panel editor, panel storage or panel sign-in. ADR 0006 covers panel API clients.

## Agent skills

### Issue tracker

Issues live in GitHub Issues for sethdotfm/sode, through the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Default five-label vocabulary (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.
