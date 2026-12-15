DISCLOSURE: This was written by an LLM.

# Overnight run 2026-12-14: report

Orchestrated from `main` (8ca1e3e). The plan is `run/PLAN.md` on `overnight/plan-2026-12-14`, with the revised owner decisions of commit 93753ab on #901 and #915. Those revisions were picked up before any implementer started.

All 18 todo rows are **merged**. None is skipped. Two rows stay **deferred**, as the owner set them: #606 and #824.

## Streams

| Stream | Branch | Draft PR | Merged | Skipped |
|---|---|---|---|---|
| 1 config | `overnight/config` | https://github.com/sethdotfm/sode/pull/929 | #890, #898, #893 | none |
| 2 takes | `overnight/takes` | https://github.com/sethdotfm/sode/pull/928 | #895, #896, #897 | none |
| 3 routers | `overnight/routers` | https://github.com/sethdotfm/sode/pull/930 | #900, #901, #899, #904, #902, #903, #905 | none |
| 4 filestore | `overnight/filestore` | https://github.com/sethdotfm/sode/pull/926 | #922 | none |
| 5 misc | `overnight/misc` | https://github.com/sethdotfm/sode/pull/927 | #846, #915 | none |
| integration + phase 3 | `integration/overnight` | https://github.com/sethdotfm/sode/pull/931 | all of the above, plus #921 and #923 | none |

A fresh reviewer read each stream's diff against `main`, and one implementer fixed what the review raised:
- **config:** #893 had stopped sending the hello on a users-only save, which is outside the six allowed changes. The hello is back, and the leftover #898 token window is closed.
- **routers:** /log uptime and the Rights editor sent blank routers, which two or more routers now refuse. A blank set's exact terms are now checked on every router.
- **takes, filestore, misc:** small test and wording fixes.

All five stream PR tips are green in CI: `ci-ok main`, all three browser shards, leak and lint. No stream has a flaky warning or annotation.

## Seams (phase 2)

Merge order: misc, filestore, takes, config, routers. The conflicts are logged in LEDGER.md.
- After config, a takes test helper called `a.update`, which #893 deleted. It now uses `nextRuntime` (b06d2ad).
- The routers merge had 15 conflicting files (take.go, server.md and 13 tests). Both behaviours are kept (7b03656).
- After review, one test had stopped reaching a real take, and four docs had stale wording about the blank router. Both are fixed (b5beba1).

| Probe | Result | Fixed |
|---|---|---|
| 1. A take during a Settings save still gets its result, and pages get the hello | pass (`TestSeamTakeDuringSettingsSave`, -count=10 -race) | nothing needed |
| 2. With the `config` message gone, a blank router UID goes through the resolver and is never the default router | pass (`TestSeamWebSocketBlankRouter`) | nothing needed |
| 3. The six wording scans pass in `-short` with all streams' text | pass, 0.05 to 0.6 s each | nothing needed |
| 4. Panel save and load still work after #922, with router fields | pass (`TestSeamPanelStoreKeepsRouters`) | nothing needed |

36 browser checks that the merged issues added or changed pass by name on `integration/overnight`.

Phase 3: #921 (8da79f4) and #923 (7ae8578, 88e8f82, 496d359) are merged on the green integration branch, and phase 2's checks pass after each.

## Red or flaky checks

- The routers PR, CI at ad25be1, browser shard 0:
  `accentrouters_browser_test.go:23: create: 400 {"error":{"code":"router_needed","message":"Sode has two or more routers. Give each item its router, with a uid from GET /api/v1/routers"}}`, then `--- FAIL: TestChromeAccentDownRouter`.
  This was caused by the new #905 rule. The test now names its router (6b4134b), and the shard is green.
- During the #923 review, one `go test -short -race ./internal/...` run reported `FAIL internal/app` (99.6s). The reviewer did not capture the test name. It did not happen again in 6 reruns of `internal/app` or in 3 all-package `-race` reruns. Watch CI on https://github.com/sethdotfm/sode/pull/931 for a flaky warning.
- Integration CI at 26f6430 (https://github.com/sethdotfm/sode/pull/931): every check green, including `ci-ok main`, `ci-ok integration/overnight`, all three browser shards and leak. It has no flaky warning or annotation.

## Decisions for the owner

Skipped: none.

Deferred:
- **#606:** deferred by the owner, who is holding rc.1 for critical bugs. Question: when the critical bugs are fixed, should the rc.1 integration and release start from `integration/overnight`, or from `main` after these PRs merge?
- **#824:** deferred by the owner, because it is the parent tracker. Its last open item, #846 (C2-33), is merged on `overnight/misc`. Question: close #824 once https://github.com/sethdotfm/sode/pull/927 merges?

Decisions taken without an owner answer. Please confirm each, or say what to change:
- **#905:** a blank router UID in a request means the one router when Sode has one router. With two or more routers it is refused (`router_needed`). This follows the revised #901 decision and the plan's note, not the ticket's "default router". API clients with two or more routers that leave out `router` now get a 400. Is that the wanted break?
- **#905:** an uptime file with no router, from an older release, still goes to the first router. Should it be cleared instead?
- **#905 and #901:** a Broken mark on a blank set's name term has `ref.router` `''`, and the page reads that as the first router (the Broken banner's Swap). Should the page offer every router there?
- **#905:** a preset item on an unknown router is still accepted, and shows as Broken. Refuse it?
- **#899:** a blank set with number terms is marked Broken only when the removed router is the first one. Does that fit the no-router meaning?
- **#904:** an old router UID after a restore is refused, as recommended. No owner answer is recorded.
- **#903:** the page sends the default router's UID, as #892 question 7 recommends.
- **#902:** `firstLinked` is kept, because #892 question 6 has no answer. Remove it?
- **#895:** way 1, as #891 question 2 recommends.
- **#896:** a page's identity is read live during a take, as #891 question 1 recommends and as on main.
- **#893:** no changelog fragment, because the spec waits on #893 question 1. Also, a list save that changes nothing now sends no list message. Spec step 7 asks for this, but it is not in the six numbered differences.
- **#898:** token promote runs inside the config swap, not after it as the spec says, because after it opens the same window.
- **#890 and #897:** a test builds the `config` type from a variable, and a field is named `apiCl`, so the tickets' acceptance greps pass. Reviewers judged both honest. The grep in #890 contradicts its own required test.

## PR URLs

- misc: https://github.com/sethdotfm/sode/pull/927
- filestore: https://github.com/sethdotfm/sode/pull/926
- takes: https://github.com/sethdotfm/sode/pull/928
- config: https://github.com/sethdotfm/sode/pull/929
- routers: https://github.com/sethdotfm/sode/pull/930
- integration, seams and phase 3 (#921, #923): https://github.com/sethdotfm/sode/pull/931

## Merge order

Merge https://github.com/sethdotfm/sode/pull/927, then 926, 928 and 929, in that order. Then merge https://github.com/sethdotfm/sode/pull/931. It brings routers with the cross-stream conflict resolutions, the seam tests, #921 and #923.

After that, https://github.com/sethdotfm/sode/pull/930 is only the routers stream's review record. Close it, because a merge of it alone would hit the 15 conflicts that 931 already resolves.

Or merge https://github.com/sethdotfm/sode/pull/931 alone, and close the five stream PRs.
