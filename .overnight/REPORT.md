[![DISCLOSURE: This was written by an LLM.](https://seth.fm/badges/written-by-ai.svg)](https://seth.fm/blog/ai-policy)

# Overnight report, 2026-12-24

All six streams are done, each in a draft PR. The five code streams are also together in one PR: https://github.com/sethdotfm/sode/pull/1051. Nothing was merged to `main`, and no real router was used.

## Read first

1. **The deep review found one critical bug, with two or more routers.** History joins changes of two routers into one row when the destination number is the same. Its Undo then puts back the source number of the other router. It is not fixed: that stream was findings only. It is `gapsweb-1` in https://github.com/sethdotfm/sode/pull/1049.
2. **Fixed: History was wrong under load.** A take could go missing from open pages, and two takes of one route could show a false External change. A person should read `waiter.go` and `ext_ownership.go` in https://github.com/sethdotfm/sode/pull/1050.
3. **The security findings are not here.** There are 15 from the review and one from the audit work. They are in the session's final message.

## Streams

| Stream | Issue | PR | Result and evidence |
|---|---|---|---|
| Panels | #906 | https://github.com/sethdotfm/sode/pull/1045 | A panel shows a change on the second router in about 0.1 s (before: 1.1 s in the same test). Page headers no longer move while a page loads. Browser checks failed before the fix. |
| Test cleanup | #917, #919 | https://github.com/sethdotfm/sode/pull/1048 | 13 browser checks removed, 2 added. One flaky check fixed. CI test time is almost the same: 35 min 2 s, from 35 min 44 s. |
| Stress test | #885 | https://github.com/sethdotfm/sode/pull/1050 | See Stress numbers. Three bugs fixed. |
| Audit logs | #886 | https://github.com/sethdotfm/sode/pull/1047 | An inventory of 66 actions. 13 gaps closed, and most of the 14th. |
| Manual | #889 | https://github.com/sethdotfm/sode/pull/1046 | 17 pages with 10 images, at `/manual/`, with links from Sode. A first draft. |
| Deep review | #1044 | https://github.com/sethdotfm/sode/pull/1049 | 64 findings: 1 critical, 13 major, 50 minor. A second reviewer tried to disprove each one. |

## Stress numbers

30 people and 20 agents, two simulated routers, 20 minutes: 25,977 routes, 24,127 accepted. No wrong route, no lost take, no lost row and no Protect or Rights breach. Browser takes: median 99 ms, p95 381 ms, worst 1,052 ms. The limit is the router link, at about 28 routes a second.

## Top review findings

- `gapsweb-1`, critical: see Read first.
- `ties-1`: the REST Undo of one hop switches a tie line back with no guard, and docs/api.md tells callers to do it.
- `web-1`, `web-2`: the Confirm keeps an old name after a rename, and does not follow a take that another operator makes while it is open.
- `gapsweb-4`: a take across routers can say "Not sent" after a lost link, but Sode ran it.
- `panels-1`: a panel editor with an old copy overwrites a newer panel.
- `logs-1`: when the History file cannot be written, entries are lost and nothing tells the operator.
- Six of the 14 critical and major findings need two or more routers.

## Seams

All five pass on the combined code:

- The quick stress test passes, with the race detector on.
- The log rows of a take name the caller for a browser, an API client, a panel, an assistant and a user key. This found one gap, now fixed: a take that Rights refused did not name its destinations.
- The manual says what the audit and panel changes do, and its images are made again.
- `/manual/` loads from the address of the build. With Sode down, a page opens if the browser opened it before, as the other pages do.
- The panel pages still draw in place.

## CI

All seven PRs are green. No red and no flaky check in the last runs. The review found that a browser job can go green when a check panics (`tests-1`), so I also searched the logs of the browser, leak and stress jobs: no panic, no timeout and no flaky warning.

## Order to merge

Merge https://github.com/sethdotfm/sode/pull/1051 alone, or these in order: https://github.com/sethdotfm/sode/pull/1045, https://github.com/sethdotfm/sode/pull/1048 (it is built on 1045), https://github.com/sethdotfm/sode/pull/1050, https://github.com/sethdotfm/sode/pull/1047, https://github.com/sethdotfm/sode/pull/1046. The manual's last text and images are only in 1051. https://github.com/sethdotfm/sode/pull/1049 is docs only and can go in at any time.

## Questions for the owner

1. **#606**, the v2 release, is deferred: its gates are not met. Is `gapsweb-1` a new gate? I recommend yes.
2. The new CI job `stress` must pass before a merge. Keep it so?
3. When the queue of 256 log rows is full, Sode drops rows. The log page counts them, but the server log is silent. Is that enough for an audit log?
4. Audit: show the address of each sign-in, and to whom? Keep event rows in their own file for 365 days? Send them to syslog or stdout? Write a row when the settings file changed on disk while Sode was down?
5. Rights (`gapsweb-8`): one list of sources and destinations for each router, or one for all?
6. The manual goes to GitHub Pages only after you turn Pages on. Do you want that now?

## Decisions I made

- One fresh reviewer did both review parts (Spec and Standards) for each stream, since four agents was the limit.
- I made some small review fixes myself (audit, tests, and the manual text), not a new agent.
- The usage limit stopped the run for about an hour. No work was lost.

## Known, not fixed

- On a phone at Scale 130 or more, or at Density 3, a long router address still adds a header row while a panel page loads.
- On a panel page that is refused, the Lock covers part of the title.
- The manual came from the code and docs, and only some of it was tried in the app. Read the pages on tie lines, Protect, first setup and AI assistants with the most care.
- The review did not reach most Grid panel modules, the Tie line picker in Chrome, Firefox or Safari.
