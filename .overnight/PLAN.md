# Run plan, 2026-12-24, second run: fix the deep review findings

Process: `.claude/skills/overnight/RUN.md`. This plan wins where they differ. The owner asked for this run on 2026-12-24 and left the choices to the planner.

## Setting

- One cloud session is the orchestrator. The main checkout is the session's clone; give implementers its absolute path. This plan branch (`overnight/plan-2026-12-24b`) holds `.overnight/` and skills: never merge it.
- Setup before phase 0, from the clone's root:
  1. `git fetch origin && git checkout origin/overnight/plan-2026-12-24b`
  2. `mkdir -p .scratch/overnight/issues ~/.claude/skills && cp .overnight/PLAN.md .overnight/LEDGER.md .scratch/overnight/ && cp -r .claude/skills/* ~/.claude/skills/`
  3. Write the private item list from the start prompt to `.scratch/overnight/private.md`. Check with `git check-ignore` that git ignores it.
  4. `git checkout --detach <base>`
  If the Skill tool does not offer a skill, read its SKILL.md and follow it.
- **Base:** `origin/main` if PR 1051 is merged. If not, `origin/integration/overnight-2026-12-24`, the branch of PR 1051. If 1051 merges during the run, merge `origin/main` into the combined branch before its last CI run. Do not merge PR 1051 or any other PR yourself.
- **Findings:** `git show origin/overnight/review:docs/research/code-review-2026-12-24.md`. They were made on c2b23bf4, before PR 1051, so check each one on the base first.
- PRs are drafts into `main`. Do not merge or push to `main`. No tags, no Version or Stage bump, no auto-merge, no closed or relabelled issues, no repo settings.
- No one is watching. Never stop for a question. Take the option nearest to past owner decisions (AGENTS.md, `docs/adr/`) and list it in the report. An item that only the owner can decide is left out, with the question.
- If `gh issue` or `gh pr` is blocked, use the REST API through `gh api` or curl with the session's token. For check.py, put a `gh` wrapper earlier on PATH that sends its two calls to REST. Do not change check.py.
- There is no clock deadline. The usage limit can stop the run: push after each finished step, and keep the ledger exact so that a new session can continue. Copy the ledger to `.overnight/LEDGER.md` on the plan branch and push it at each stream's end.

## Guardrails

- Simulator only (`cmd/swp08sim`). Never connect to a real router; 172.17.60.101 is off limits.
- The repo is public. Invented names only: no facility, studio, client or person names. No keys or PINs in anything pushed.
- **#1052 is private work in a public repo.** Its item list, the way each item could be used, and new security problems never go into a commit message, PR, issue, comment, changelog, test name, code comment or pushed report. Write what Sode does now ("A panel key reads its own panel only"). Give reviewers the list by file path. Push the branch only when its fixes and tests are complete, and keep the PR text short. Details go in the final message, under "Private findings".
- AGENTS.md applies in full, with the docs it names for each area: layout-only CSS, the kit wins, buttons stay in place, STE writing, GLOSSARY.md words, 1000-line web modules, no new dependencies, `changelog.d/` fragments, no renames of persisted or sent names.
- Checks per item: `go test -short ./...`, `go vet ./...`, staticcheck, `node --test 'web/test/*.test.mjs'`, gofmt, Prettier and ESLint as AGENTS.md gives them, plus only the `TestChrome*` checks that the item adds or changes, by name. Never run area-wide browser suites locally; the PRs into `main` run them in CI.
- A flaky check is a bug to fix, not to retry.
- UI work is done only after a look at screenshots of each state: dark and light, Scale 130, Density 1 to 3, phone 390.
- GitHub text starts with `[![DISCLOSURE: This was written by an LLM.](https://seth.fm/badges/written-by-ai.svg)](https://seth.fm/blog/ai-policy)`.

## Streams

| Stream | Branch | Issue | Starts | Owns |
|---|---|---|---|---|
| 1 hardening | `fixes/hardening` | #1052 | now | users, PINs, keys, own import, panel access on the server, `claude.yml` |
| 2 two routers | `fixes/two-routers` | #1053 | now | History, presets, filter sets and /log in the browser |
| 3 main page | `fixes/main-page` | #1054 | after #1053 | Confirm, desktop, phone, keyboard |
| 4 panels | `fixes/panels` | #1055 | now | panel pages and editor, `apipanels.go` update |
| 5 takes | `fixes/takes` | #1056 | now | takes, tie lines, Protect |
| 6 stores | `fixes/stores` | #1057 | after #1052 and #1053 | stores, logstore, import and export |
| 7 ci | `fixes/ci` | #1058 | when a slot is free | workflows, simulator, dead code, docs |
| 8 rights | `fixes/rights` | #1059 | after #1052 | Rights storage, check and editor |

At most 4 subagents at once over all streams, reviewers included. A stream that starts after another one branches from the base and merges that stream's branch in first. One implementer can take a stream in parts; commit each finding on its own. Order inside a stream: critical, major, minor. When capacity is short, drop minor findings, never tests or reviews, and list what was dropped.

## Notes

- #1052 with #1055: both touch `apipanels.go`. #1052 owns who can read or make what; #1055 owns the `rev` conflict only.
- #1059: the private list has one item for this stream too (marked). Do both parts in one change.
- #1058: a change to `claude.yml` belongs to #1052.
- Fix the cause. When one cause makes several findings, one fix with a test for each is right.

## Seam probes (phase 2)

1. The stress driver passes in quick mode on the combined code, with the race detector.
2. Two routers with the same numbers: take, stack in History, Undo, save as a preset, fire, copy to My user, and a user limited on one router only. Each step stays on its router.
3. A panel page and a kiosk with a Public panel still open, get their key, follow the tally and take after the hardening changes.
4. A backup, an own export and an own import made on the base still load.
5. The `TestChromeButtonsStayInPlace*` cases that the streams added pass together.

## Phase 2 merge order

`integration/fixes-2026-12-24` off the base: hardening, takes, two routers, main page, panels, stores, rights, ci. Full checks: the list under Guardrails, the seam probes, then CI on the combined draft PR into `main`. Leave out a stream that stays red, and say why.

## Phase 3

None.

## Deferred

- #606: the v2 release. The owner's gates are not met.

## At the end

Write REPORT.md as RUN.md says, one page if possible: each stream with its PR and evidence, each finding as fixed, not real or left, decisions made, questions for the owner, merge order. For #1052 the public report gives only counts. Copy REPORT.md and LEDGER.md into `.overnight/` on `overnight/plan-2026-12-24b` and push it. Post the report as a comment on the combined PR. The session's final message has the same report plus "Private findings", with the state of each private item.
