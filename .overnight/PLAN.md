# Run plan, 2026-12-24: v2 gates and a deep review

Process: `.claude/skills/overnight/RUN.md`. This plan wins where they differ. The owner approved this shape on 2026-12-23.

## Setting

- One cloud session is the orchestrator. The main checkout is the session's clone; give implementers its absolute path. This plan branch (`overnight/plan-2026-12-24`) holds only `.overnight/` and skills: never merge it.
- Setup before phase 0, from the clone's root:
  1. `git fetch origin && git checkout origin/overnight/plan-2026-12-24`
  2. `mkdir -p .scratch/overnight/issues ~/.claude/skills && cp .overnight/PLAN.md .overnight/LEDGER.md .scratch/overnight/ && cp -r .claude/skills/* ~/.claude/skills/`
  3. `git checkout --detach <base>`
  If the Skill tool does not offer a skill, read its SKILL.md and follow it.
- **Base:** `origin/main` once PR 1043 (`integration/prs-2026-12-24`: PRs 1038, 1040, 1041, 1042) is merged. If it is not merged yet, start from `origin/integration/prs-2026-12-24`, which is the same code, and merge `origin/main` into each stream later. Do not merge PR 1043 yourself.
- Stream PRs and the combined PR are drafts into `main`. Do not merge or push to `main`. No tags, no Version or Stage bump, no auto-merge, no closed or relabelled issues, no repo settings.
- No one is watching. Never stop for a question. Take the option nearest to past owner decisions (AGENTS.md, `docs/adr/`) and list it in the report. An item that only the owner can decide is `skipped`, with the question.
- If `gh issue` or `gh pr` is blocked, use the REST API through `gh api` or curl with the session's token. For check.py, put a `gh` wrapper earlier on PATH that sends its two calls to REST. Do not change check.py.
- **Deadline:** start no new item after 05:00 America/Los_Angeles on 2026-12-24 (13:00 UTC). Start phase 2 by 05:30 (13:30 UTC). Everything is pushed by 07:00 (15:00 UTC). Cut scope, not checks.
- The plan limits can stop the run. Push after each finished step, and keep the ledger exact so that a new session can continue.

## Guardrails

- Simulator only (`cmd/swp08sim`). Never connect to a real router; 172.17.60.101 is off limits.
- The repo is public. Invented names only: no facility, studio, client or person names in code, docs or screenshots. No keys or PINs in anything pushed.
- **An exploitable security problem never goes into a commit, PR, issue, comment or pushed report.** Publicly give only a count. The details go in the orchestrator's final message, under "Private findings".
- AGENTS.md applies in full, with the docs it names for each area: layout-only CSS, the kit wins, buttons stay in place, STE writing, GLOSSARY.md words, 1000-line web modules, no new dependencies, `changelog.d/` fragments, no renames of persisted or sent names.
- Checks per item: `go test -short ./...`, `go vet ./...`, staticcheck, `node --test 'web/test/*.test.mjs'`, gofmt, Prettier and ESLint as AGENTS.md gives them, plus only the `TestChrome*` checks that the item adds or changes, by name. Never run area-wide browser suites locally; the PRs into `main` run them in CI.
- A flaky check is a bug to fix, not to retry.
- UI work is done only after a look at screenshots of each state: dark and light, Scale 130, Density 1 to 3, phone 390.
- GitHub text starts with `[![DISCLOSURE: This was written by an LLM.](https://seth.fm/badges/written-by-ai.svg)](https://seth.fm/blog/ai-policy)`.

## Streams

| Stream | Branch | Issues | Starts | Owns |
|---|---|---|---|---|
| 1 manual | `overnight/manual` | #889 | now | `web/manual/`, the Pages workflow, help links |
| 2 panels | `overnight/panels` | #906 | now | `web/panel*.js`, `web/gridpanel*.js`, panel pages |
| 3 stress | `overnight/stress` | #885 | now | the driver, `docs/research/stress-2026-12-24.md` |
| 4 audit | `overnight/audit` | #886 | now | log and History rows, `docs/research/audit-gaps-2026-12-24.md` |
| 5 tests | `overnight/tests` | #917 | after #906 is merged into its stream | duplicate browser checks |
| 6 review | `overnight/review` | #1044 | when a slot is free | `docs/research/code-review-2026-12-24.md` only |

At most 4 subagents at once over all streams, reviewers included. A bug found in another stream's area goes in the report, not in the diff.

## Per-issue notes

- Each brief is the issue's `## Agent Brief` (a comment of 2026-12-24; #1044 has it in the body).
- #889: the title says "Human-written". The owner changed that for this draft; the brief wins. Turning Pages on waits for the merge.
- #906: "Also build" in the brief adds the leftovers of PR 1041 and the public page.
- #885: a stress bug whose fix is in panels or log code goes to that stream's branch after its implementer is done, or in the report.
- #917: branch `overnight/tests` off the base, then merge `overnight/panels` in, since both touch panel checks. #919 goes with it. It has no ledger row, as it has no label.
- #1044: findings only. Review the base, not tonight's changes. Use fable for reviewers.
- Known, not tonight: an assistant key without the take scope can make a panel key that can take. The owner looks at it with the review findings.

## Seam probes (phase 2)

1. The stress driver passes in quick mode on the combined code.
2. The manual says what tonight's panels and audit changes do now, and its screenshots show the combined code.
3. `/manual/` works with the versioned files (`/_b/<build>/`) and the service worker, and opens while Sode is down only if other pages do.
4. The audit's new row facts show for a take that a stress client makes through each door: WebSocket, API client, panel API client, assistant.
5. The pages in `TestChromePagesDrawInPlace` still hold still after the help links went in.

## Phase 2 merge order

`integration/overnight-2026-12-24` off the base: panels, tests, stress, audit, manual. The review branch stays out: it has its own draft PR. Full checks: the list under Guardrails, the seam probes, then CI on the combined draft PR. Leave out a stream that stays red, and say why.

## Phase 3

None.

## Deferred

- #606: the v2 release. The owner's gates are not met.

## At the end

Write REPORT.md as RUN.md says, one page if possible: each stream with its PR and evidence, stress numbers, the top review findings, decisions made, questions for the owner, merge order. Copy REPORT.md and LEDGER.md into `.overnight/` on `overnight/plan-2026-12-24` and push it. Post the report as a comment on the combined PR. The session's final message has the same report plus "Private findings".
