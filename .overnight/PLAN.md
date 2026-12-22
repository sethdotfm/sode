# Run plan, 2026-12-22: presets phase 2 (nine keys)

Process: `~/.claude/skills/overnight/RUN.md`. This plan wins where they differ.

## Base and targets

- Base branch: `integration/overnight` (draft PR #1015; presets phase 1 is merged into it as #1022). Never `main`.
- This run is in a cloud session. The main checkout is the session's clone; give implementers its absolute path. The session starts on the plan branch `overnight/plan-2026-12-22`, which holds only `.overnight/` and the skills in `.claude/skills/`: never merge it anywhere.
- Setup before phase 0: `mkdir -p .scratch/overnight ~/.claude/skills && cp .overnight/PLAN.md .overnight/LEDGER.md .scratch/overnight/ && cp -r .claude/skills/overnight .claude/skills/implement-spec .claude/skills/tdd .claude/skills/code-review ~/.claude/skills/`. Then `git fetch origin && git checkout --detach origin/integration/overnight`. If a skill is not offered by the Skill tool, read its SKILL.md and follow it.
- One stream, branch `presets/keys` off `origin/integration/overnight`, one draft PR into `integration/overnight`. The three tickets go on it in order, one implementer at a time. Never push to `integration/overnight` or `main`, never touch tags, leave auto-merge off, leave issues open.
- No one is watching. Never ask the owner a question mid-run; a ticket that needs one is `skipped` with the question in its notes. A decision the brief leaves open is yours: pick the option nearest the #989 decision record and list it under "Decisions for the owner" in REPORT.md.
- Deadline: start no new ticket after **05:30 America/Los_Angeles on 2026-12-22 (13:30 UTC)**. The draft PR and the report must be pushed by **07:00 America/Los_Angeles (15:00 UTC)**; cut scope, not checks, to make it.
- `gh issue` and `gh pr` may be blocked in the cloud session. If so, use the REST API through `gh api` or curl with the session's token, as the last run did; do not change check.py.

## Spec

The #989 decision record (comment on #989: "Decisions", "Design", "Phases") and the owner's phase 2 approvals (later comment on #989) are the design; each issue's `## Agent Brief` is the contract. Read docs/agents/presets.md and docs/agents/profiles.md before any change.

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
- No renames of persisted or sent names beyond what a ticket states. The owner approved the phase 2 changes on #989: remove `cfg.bookmarks`, `Profile.bookmarks`, `sode-bookmarks`, the `bookmarks` and `bookmarksResult` messages and `bookmarks.yaml`; add `presetKeys` (and `sode-preset-keys` for a Guest).

## Streams

| Stream | Branch | Issues, in order | Starts |
|---|---|---|---|
| 1 keys | `presets/keys` | 1023, 1024, 1025 | now |

Each is blocked by the one before: #1023 adds the key maps, #1024 makes the strip use them, #1025 removes Bookmarks once nothing reads them.

## Per-issue notes

- #1023, #1024, #1025: brief in the body (2026-12-21).
- #1026 is the owner's Windows keyboard check (`ready-for-human`): not this run's. Say in the report what it should check.
- Mind the 1000-line web module cap (`imports.test.mjs`): presets.js and the strip are near it. Split before crossing.
- Golden pins in `internal/app/testdata/pin` and `internal/config/testdata/pin` change with the hello and config shape; update them on purpose and say so in the commit.

## Seam probes (after #1025)

1. Save as preset (#750) gives a new preset the lowest free key, and its chip shows at once with its digit.
2. A signed-in user's own key beats Everyone's on the same digit; a Guest's This browser key does the same.
3. Deleting a preset on key 3 leaves keys 1, 2 and 4 to 9 where they were.
4. An export and import round trip keeps all three key maps; an old export with `bookmarks.yaml` still imports and drops it.
5. On a Mac (`navigator.platform` stubbed in the node test), Option+digit on an empty key is not prevented.

## Phase 2 merge order

One stream: no merges. On `presets/keys` after #1025, run the full checks: lint, `go test ./... -timeout 10m` in the background, `node --test 'web/test/*.test.mjs'`. Watch CI on the draft PR and fix red or flaky checks before the report.

## Phase 3

None.

## Deferred

- #750, #1017, #1018: built in #1022 (merged into `integration/overnight`); they close when #1015 merges.
- #990 to #1006 (16 issues): built by the first run in draft PR #1015, which the owner is reviewing.
- #606: the v2 release. The owner says it is not close (release gates not met).

## At the end

Copy `REPORT.md` and `LEDGER.md` into `.overnight/` on `overnight/plan-2026-12-22` and push it. Post the report as a comment on the `presets/keys` draft PR, first line the disclosure badge.
