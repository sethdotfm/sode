# Overnight plan, 2026-12-20

Process: `~/.claude/skills/overnight/RUN.md`. This plan wins where they differ.

## Base and targets

- Base branch: `main` at or after bf59b82c (#987 merged: the style repair and the overnight work).
- This run is in a cloud session. The main checkout is the session's clone of `sethdotfm/sode`; give implementers its absolute path. The session starts on the plan branch, which holds only `.overnight/` and the skills in `.claude/skills/`: never merge it anywhere. Stream branches come off `origin/main`.
- Setup before phase 0: `mkdir -p .scratch/overnight ~/.claude/skills && cp .overnight/PLAN.md .overnight/LEDGER.md .scratch/overnight/ && cp -r .claude/skills/overnight .claude/skills/implement-spec .claude/skills/tdd .claude/skills/code-review ~/.claude/skills/`. Then `git fetch origin && git checkout --detach origin/main` in the main checkout. If a skill is not offered by the Skill tool, read its SKILL.md and follow it.
- No one is watching. Never ask the owner a question mid-run; a ticket that needs one is `skipped` with the question in its notes.
- Stream PRs: drafts into `main`. Phase 2: `integration/overnight` off `main`, one draft PR into `main`.
- `main` and tags stay untouched. Issues stay open. Auto-merge stays off.
- Deadline: start no new ticket after **07:00 America/Los_Angeles on 2026-12-21 (15:00 UTC)**. Then let running implementers finish, do phase 2 and write the report. At 07:00 set each unstarted row to `skipped` with notes "not started: deadline; question: run it next night?". Cite `brief <date>` on #994, #1005 and #1006 if they are skipped.

## Spec

`docs/specs/owner-pass-2026-12-20.md` on main joins these issues: order, shared rules, owner decisions. Each issue's brief is the contract for that issue.

## Guardrails (from AGENTS.md and owner rules)

- Simulator only. Never connect to a real router (the Ultrix at 172.17.60.101 is off limits). Use `go run ./cmd/swp08sim` and the test kit. 
- Headless Chrome: the browser checks need Chrome. If the cloud environment has none and it cannot be installed, skip local `TestChrome*` runs, rely on the stream PR's CI, and say so in REPORT.md.
- Tests per ticket: `go test -short ./...`, `go vet ./...`, `node --test 'web/test/*.test.mjs'`, plus only the `TestChrome*` checks the ticket adds or changes, by name (`go test ./internal/app -run '^TestChromeName$' -v`). Never run area-wide browser suites locally; CI runs them. Rerun a failing browser check alone before calling it a regression.
- A flaky browser check is a bug to fix (wait for the real state, as 48a46b42 did for TestChromeBigScroll), not to retry.
- Lint must be clean: `gofmt -l`, `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...`, Prettier 3.3.3 and `npx --yes eslint@10.14.0 web` (never `eslint .`).
- Sode CSS is layout only. A new look needs a `kitlook.test.mjs` ALLOW entry with exact counts and the owner decision named in its `why`. Read docs/color-roles.md, ADR 0013, 0014 and 0015 before any color or look change.
- Numbers use the kit's mono digits (`bl-num`); words, also on buttons, use the text font.
- Check each UI change at 1920, 1280 and 1000 px, Density 1 to 3, Scale 150 and phone 390, dark and light. The overflow checks in CI cover these; add a browser check for what can break again.
- Read the AGENTS.md "More notes" file for each area a ticket touches, and update the docs/agents file the change makes wrong in the same commit.
- Writing follows docs/ste.md and GLOSSARY.md (ste_test.go, vocabulary_test.go). Web modules stay under 1000 lines. No new dependencies.
- A user-visible change adds a `changelog.d/<slug>.md` fragment. Never bump Version or Stage.
- Commit and push each finished change to its branch. The harness writes commit trailers.
- Anything posted on GitHub (PR bodies, comments) starts with `[![DISCLOSURE: This was written by an LLM.](https://seth.fm/badges/written-by-ai.svg)](https://seth.fm/blog/ai-policy)`.
- No studio, facility or client names in docs, tests or examples. Public repo.
- No renames of persisted or sent names beyond what a ticket states. New persisted names (#1005, #1006) follow GLOSSARY.md.

## Streams

Six streams. At most 4 implementers at once, one per stream. Start streams 1 to 4 first; start 6 when one finishes; start 5 when stream 4 has merged #995.

| Stream | Branch | Issues, in order | Starts |
|---|---|---|---|
| 1 main | `overnight/main` | 997, 998, 1003, 1002 | now |
| 2 header | `overnight/header` | 1000, 1001 | now |
| 3 settings | `overnight/settings` | 992, 996, 993, 994 | now |
| 4 grid | `overnight/grid` | 999, 995 | now |
| 5 colors | `overnight/colors` | 1006, 1005 | after #995 merges in stream 4: branch from `overnight/grid` at that commit |
| 6 presets | `overnight/presets` | 990, 991 | when a slot frees |

Stream 5's draft PR says its first commits belong to the grid PR, and its code-review runs against the #995 merge commit.

## Per-issue notes

- #990, #991, #992, #993, #995, #996, #997, #998, #999, #1000, #1001, #1002, #1003: the issue body is the brief.
- #994, #1005, #1006: `## Agent Brief` comment, brief 2026-12-21.
- #998 after #997: both change level swatch sizes.
- #1002: the churning letter and the lockout stay (AGENTS.md, Confirm dialog). Only the white key cap goes.
- #1003: the Levels box Select All / Select None on the main page; fix its size for both word sets at every Scale and Density.
- #999: the refusal text comes from `acrossOffText` (web/paneltierules.js) on the main page Grid. Use the main page's Tie line picker path, as a typed route does.
- #995: only the Grid's source and destination names and role bars; crosspoints, grid lines and 72 px cells stay. Grid look spec: web/gridpanel.css.
- #1006: the owner confirmed both calls on 2026-12-20: (1) the Take color also colors an unsaved Save; (2) Sode sets `--bl-source`, `--bl-dest` and `--bl-commit` from these settings. Record (2) as an ADR 0014 addendum and an AGENTS.md exception, with exact-count ALLOW entries.
- #1005: a cell's own color wins over #1006's colors. Only display cell kinds (`SHOW_KINDS`).
- #993: after one Accept or Dismiss the next suggestion takes the same place; check with 64 suggestions (two simulators with 32 tie line names each way: SIM_NAMES_FILE, see cmd/swp08sim).
- #994: prefill only in the form (Settings > Routers and the setup wizard); a stored `protectDevice: 0` stays 0 until a save.
- #990, #991 are part of #989 phase 1 (decision record on #989). Build only these two; the rest of #989 is not in this run.

## Seam probes (phase 2)

Write a probe only where both sides landed. Name the skipped ones in REPORT.md.

1. Grid x colors: with a custom Source and Destination color, the rounded Grid names (#995) show the custom colors, and the kitlook ALLOW counts still match.
2. Main x colors: a History chip's role bar shows the custom Source color; level swatches (#997, #998) keep the level colors.
3. Confirm x colors: the Confirm dialog's button shows the custom Take color, and there is no key cap (#1002).
4. Settings x colors: the new color fields in Look and feel sit under the bigger section headings (#996), at Scale 150 and on the phone.
5. Presets x colors: a preset chip and a panel Preset cell show the Preset color; the organizer (#990) spacing holds.

## Phase 2 merge order

Into `integration/overnight` (off `main`): `overnight/presets`, `overnight/header`, `overnight/settings`, `overnight/main`, `overnight/grid`, `overnight/colors`. Full checks: lint, `go test ./... -timeout 10m` in the background, `node --test 'web/test/*.test.mjs'`. After each draft PR and the `integration/overnight` push, watch CI and fix red or flaky checks before the report.

## Phase 3

None.

## Deferred

- #606: the v2 release. The owner says it is not close (release gates not met).
