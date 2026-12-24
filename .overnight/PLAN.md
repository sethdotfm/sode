# Overnight plan, 2026-12-24: six cloud agents and a combiner

Six agents work at the same time, each in its own cloud session, on one stream each. A seventh starts at 06:00 America/Los_Angeles (14:00 UTC) and combines them. This branch holds only `.overnight/`. Never merge it.

## Rules for every agent

**Base.** Start from `origin/integration/prs-2026-12-24` (PR 1043: PRs 1038, 1040, 1041 and 1042 together). If that is already merged, start from `origin/main`. PRs target `main`. When PR 1043 lands, merge `origin/main` into your branch.

**Limits**
- Never merge or push to `main` or to another stream's branch. No tags, no Version or Stage bump, no auto-merge, no closed or relabelled issues, no changes to repo settings. PRs are drafts. The owner decides on merges.
- Simulator only (`cmd/swp08sim`). Never connect to a real router; 172.17.60.101 is off limits.
- The repo is public. No facility, studio, client or person names in code, docs, screenshots or examples: use invented names. No keys or PINs in anything pushed.
- **An exploitable security problem never goes into a commit, PR, issue, comment or pushed report.** Put it only in your session's final message, under "Private findings", with file, line and how to reproduce it. In public text say only "private findings: N".
- No one is watching. Do not stop for a question. Take the option nearest to past owner decisions (AGENTS.md, `docs/adr/`), and list it under "Decisions" in your report. Skip what only the owner can decide, and give the question.

**Work**
- Read AGENTS.md first and the docs it names for the area you touch. It applies in full: layout-only CSS, the kit wins, buttons stay in place, STE writing, GLOSSARY.md words, 1000-line web modules, no new dependencies, `changelog.d/` fragments, no renames of persisted or sent names.
- Before each push: `go test -short ./...`, `go vet ./...`, staticcheck, `node --test 'web/test/*.test.mjs'`, gofmt, Prettier and ESLint as AGENTS.md gives them. Run only the `TestChrome*` checks you added or changed, by name. CI runs the rest.
- A flaky check is a bug to fix, not to retry.
- UI work is done only after you look at screenshots of each state: dark and light, Scale 130, Density 1 to 3, phone 390.
- Commit and push after each finished step, and open the draft PR early. The plan limits are shared by all seven agents, so a limit can stop you at any time. Use at most 3 subagents at once (the review stream: 4).
- GitHub text starts with `[![DISCLOSURE: This was written by an LLM.](https://seth.fm/badges/written-by-ai.svg)](https://seth.fm/blog/ai-policy)`.
- If `gh issue` or `gh pr` is blocked, use the REST API through `gh api` or curl with the session's own token.

**Time.** Start nothing new after 05:00 America/Los_Angeles (13:00 UTC). Everything is pushed by 05:45 (13:45 UTC).

**Report.** At the end put your report in the draft PR body (or, for the review stream, in its report file): what was built, evidence, red checks quoted, decisions, questions for the owner, what is not verified. End your session with the same report as your final message.

## Streams

| Stream | Branch | Issue | Owns |
|---|---|---|---|
| stress | `overnight/stress` | #885 | a new driver, `docs/research/stress-2026-12-24.md` |
| audit | `overnight/audit` | #886 | log and History rows, `docs/research/audit-gaps-2026-12-24.md` |
| manual | `overnight/manual` | #889 | `web/manual/`, the Pages workflow, help links |
| panels | `overnight/panels` | #906 | `web/panel*.js`, `web/gridpanel*.js`, panel pages |
| review | `overnight/review` | - | `docs/research/code-review-2026-12-24.md` only |
| tests | `overnight/tests` | #917, #919 | duplicate browser checks |

Stay in your own area. A bug in another stream's area goes in your report.

### stress
Scripted clients against swp08sim: WebSocket users, API clients and panel API clients, with a mix of takes, reads and Settings saves, on at least two routers with a tie line. Choose the counts, start from a busy facility (for example 30 people and 20 agents) and raise them until something gives. Record the limit you find.
Pass:
- The simulator's final routes match the last accepted take on each destination.
- History and the Communication Log hold each take once, with the right user.
- No Protect or Rights breach.
- No data race (`-race`, on a shorter run).
- Memory and goroutines return to the start level after the clients leave.
Report median, p95 and worst latency. Include a router that drops and comes back during load, and slow clients. A quick mode takes about a minute; a longer soak runs in the background. Keep both out of `-short`. Fix clear bugs, each with a test that failed first. List the rest.

### audit
1. Inventory. For each action that changes something (takes, Undo, Protects, presets, panels, keys, users, sign-in and failed sign-in, Settings, import and export, assistant actions), say if the logs give who, what, when, from where and why, with file and line. Rank the gaps by what an operator needs after an incident.
2. Build the clear gaps: a missing fact that an existing row or an existing log can carry. Start with this one: the "Settings saved through the API" row in `/log` has no AI badge when an assistant caused it. Each fix has a test.
3. Do not build retention, tamper evidence, new export formats or new pages. Give the owner a recommendation for each.

### manual
An MVP of the Sode manual. The owner wants it tight, in the style of a wiki, with the Belay Lab UI look.
- **Front page.** It shows the application: a few good screenshots, what Sode is, its principles and how it works. It is not a demo site.
- **Pages.** Short, one job each, linked to each other: first setup, take a route, keyboard, levels, presets, Protect, History and Undo, Buttons panels and Grid panels, users and locks, several routers and tie lines, Settings, logs and status, AI assistants and the API, troubleshooting, glossary. Cut a page before you pad it. One home for each fact: link to docs/reference.md or docs/api.md content rather than copying long tables.
- **Layout.** A page list on the left, the page, and "on this page" links where a page is long. On a phone the list folds. A small search over the pages. Dark and light follow the viewer.
- **Offline.** Plain HTML and CSS with relative links, no build step and no request to another host: fonts, icons and images are local. It must work in three places: from Sode (`/manual/`, go:embed, no internet), from GitHub Pages under `/sode/`, and opened from a folder on disk with `file://` (so no module scripts and no fetch for search). A test fails on an absolute or outside URL that loads something, and on a broken internal link.
- **Kit.** Use `web/vendor/belay-ui/` as it is (llms.txt, GUIDE.md). The kit and layout CSS rules in AGENTS.md hold here too.
- **In Sode.** `/manual/` needs no sign-in and shows nothing about the installation. Add few links into it: one Palette row, one entry in an existing menu, and links from the Settings sections to the matching page. No link may move a button.
- **Screenshots.** Real ones, taken from Sode on the simulator with invented names, by a script in the repo that can make them again. Dark and light where it matters. Keep the total image size small, since it ships in the binary, and state it in the PR.
- **GitHub Pages.** A workflow that publishes the manual with the kit files it needs, on a push to `main`, with pinned actions as in the other workflows and the least permissions. Do not turn Pages on: that is a repo setting, and the lead does it after the merge.
- **Accuracy.** Check each statement against the running app or the code. Say on the front page and in the foot of each page, as text, that an LLM wrote this draft. The owner edits the text later, so keep the prose plain and easy to edit.

### panels
1. #906: tally frames for every router. The issue has the acceptance criteria. Check a Grid of 2500 x 750 for speed.
2. The left-over load jumps from PR 1041: a Grid panel's header moves into the grid's bar during the load, and the `/panels` header grows on a phone during the load. Extend `TestChromePagesDrawInPlace` to hold both.
3. The seam of PRs 1040 and 1041: `/panels/public` (`web/panelpublic.html`) does not load `early.js` and is perhaps not in `TestChromePagesDrawInPlace`. Give it the same treatment, also when signed out.
Do not change the order or the parallelism of panel reads: that needs the owner.

### review
A deep review of the whole codebase, not of a diff. **Findings only: change no code.** The owner reads them in the morning and chooses the next night's work.
- Split it by area and give each area a reviewer: `internal/swp08` and the take path; tie lines and `internal/tieplan`; users, PINs, locks, Rights, sessions; the REST API, API keys and MCP; stores, config, import and export; panels, server and web; web core, main page, keyboard and Confirm; History, logs, uptime; the test suite and CI; and the overall architecture.
- Look for wrong routes, lost or doubled takes, Protect or Rights bypass, races and deadlocks, leaks, data loss on a crash or a full disk, error paths with no message to the operator, accessibility, slow paths, dead code, and docs that do not match the code.
- A second reviewer tries to disprove each finding. Keep one only with a concrete failure: these inputs or this state give this wrong result, at this file and line. Prove the serious ones with a test or a script in your container, and quote the output. Do not push failing tests.
- `docs/research/code-review-2026-12-24.md`: ranked by harm (critical, major, minor), each with file and line, the failure, the evidence, the smallest fix, the size (S, M, L) and what it touches. Then group the findings into proposed streams for the next night, with disjoint files. State which areas had no findings and which you did not reach.
- Known, do not spend time on it: an assistant key without the take scope can make a panel key that can take.

### tests
#917: check its list against the code first, since Bookmarks are gone. Start with the lost-link, keep-brand and tie-picker groups, then move pure logic checks to Node. Never drop an assertion that no other check makes: for each removed check, name what replaced it. Leave panel page checks alone, since the panels stream works there. Measure the runner time before and after. #919: say if its two checks flaked in CI since 2026-12-14, and fix them if they did.

## Combiner (06:00)

1. Fetch. Read each stream's PR and the review report. A stream with no PR gets a line in the report, not a repair.
2. Branch `integration/overnight-2026-12-24` off `origin/main`. Merge the finished streams in this order: tests, stress, audit, panels, manual. Leave out the review branch: its report gets its own draft PR. Keep both behaviours in a conflict. Leave out a stream that is red and say why.
3. Run the checks from the rules. Probe the seams: the stress driver still passes in quick mode on the combined code; the manual describes what panels and audit changed; `/manual/` works with the versioned files and the service worker.
4. One draft PR into `main`. Read its CI and fix what the combination broke.
5. `.overnight/REPORT.md` on `overnight/plan-2026-12-24`, one page: each stream with its PR, result and evidence; the top review findings; every owner question; decisions made; the merge order. Private findings only as a count, with the name of the stream's session. Post it as a comment on the combined PR.
