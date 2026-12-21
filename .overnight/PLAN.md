# Run plan, 2026-12-21: presets phase 1

Process: `~/.claude/skills/overnight/RUN.md`. This plan wins where they differ.

## Base and targets

- Base branch: `integration/overnight` (draft PR #1015, the first run's six streams). Never `main`.
- This run is in a cloud session. The main checkout is the session's clone; give implementers its absolute path. The session starts on the plan branch `overnight/plan-2026-12-21`, which holds only `.overnight/` and the skills in `.claude/skills/`: never merge it anywhere.
- Setup before phase 0: `mkdir -p .scratch/overnight ~/.claude/skills && cp .overnight/PLAN.md .overnight/LEDGER.md .scratch/overnight/ && cp -r .claude/skills/overnight .claude/skills/implement-spec .claude/skills/tdd .claude/skills/code-review ~/.claude/skills/`. Then `git fetch origin && git checkout --detach origin/integration/overnight`. If a skill is not offered by the Skill tool, read its SKILL.md and follow it.
- Stream branches `presets/<stream>` come off `origin/integration/overnight`; their draft PRs go into `integration/overnight`. Phase 2's branch is `integration/presets-p1` (not `integration/overnight`, which is the base), with one draft PR into `integration/overnight`. Never push to `integration/overnight` or `main`, never touch tags, leave auto-merge off, leave issues open.
- No one is watching. Never ask the owner a question mid-run; a ticket that needs one is `skipped` with the question in its notes.
- Deadline: start no new ticket after **17:30 America/Los_Angeles on 2026-12-21 (01:30 UTC 2026-12-22)**. The draft PRs and the report must be pushed by **19:00 America/Los_Angeles (03:00 UTC)**; cut scope, not checks, to make it.
- Headless Chrome: the browser checks need Chrome. If the environment has none and it cannot be installed, skip local `TestChrome*` runs, rely on CI, and say so in REPORT.md.

## Spec

The #989 decision record (comment on #989, "Decisions", "Design", "Phases") is the design; each issue's `## Agent Brief` is the contract. `docs/specs/owner-pass-2026-12-20.md` stream F gives phase 1's order. Read docs/agents/presets.md before any preset change.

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

| Stream | Branch | Issues, in order | Starts |
|---|---|---|---|
| 1 preview | `presets/preview` | 1017, 750 | now |
| 2 save-for | `presets/save-for` | 1018 | now |

#750 is blocked by #1017: it reuses the preview table. #750 and #1018 both touch `web/presets.js`; stream 2 is small, so merge it first in phase 2.

## Per-issue notes

- #1017, #1018: brief in the body (2026-12-21).
- #750: `## Agent Brief` comment, brief 2026-12-21. It wins over the older proposal in the body and the old spec link.
- Open forks in #989 "Still open" stay open: no Ctrl+S, no keys or strip, no Share. Rows already in place are grey and still sent.

## Seam probes (phase 2)

1. Save as preset x Save for: a signed-in user's Save as preset starts on Me; a Guest's on This browser.
2. Save as preset x preview: the Save dialog's table matches the take Confirm's table for the same boxes.
3. Preview x first run: the table's level swatches follow #997 and #998 (swatch size, centred bold number) and the Confirm has no key cap (#1002).

## Phase 2 merge order

Into `integration/presets-p1` (off `integration/overnight`): `presets/save-for`, `presets/preview`. Full checks: lint, `go test ./... -timeout 10m` in the background, `node --test 'web/test/*.test.mjs'`. Watch CI on the draft PRs and fix red or flaky checks before the report.

## Phase 3

None.

## Deferred

- #990 to #1006 (16 issues): built by the first run in draft PR #1015, which the owner is reviewing. They close when it merges.
- #606: the v2 release. The owner says it is not close (release gates not met).

## At the end

Copy `REPORT.md` and `LEDGER.md` into `.overnight/` on `overnight/plan-2026-12-21` and push it. Post the report as a comment on the `integration/presets-p1` draft PR, first line the disclosure badge.
