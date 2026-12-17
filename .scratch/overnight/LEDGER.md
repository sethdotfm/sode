# Overnight ledger 2026-12-16

| # | stream | status | branch | notes |
|---|---|---|---|---|
| #948 | 1 kit | merged | overnight/kit | a6662de (fast-forward); all five ALLOW entries moved to #949 (A2, A4, A7, A8) and #950 (A3), since the test fails an entry that exempts nothing |
| #949 | 1 kit | merged | overnight/kit | 68f8bce (fast-forward); ALLOW A2, A4, A7, A8; staticcheck could not run (cannot read the Go 1.27 standard library); TestChrome checks not run listed in REPORT.md |
| #950 | 1 kit | merged | overnight/kit | df77020 (fast-forward); ALLOW A3; 17 default colors all black ink, lowest 4.75:1; Grid panel 2500x750 median step 49.5 ms vs 50.2 ms before |
| #606 | - | merged | main | released as 2.0.0 by PR #608; stale, owner to close |
| #824 | - | merged | main | umbrella, mostly built; 4K root rule overtaken by #936 and the kit |
| #846 | - | merged | main | C2-29 to C2-33 on main (d51646dd, 64aeb2d8, d08fe5a3); stale, owner to close |
| #890 | - | merged | integration/belay-ui | f0614f2, 4ac8f61; lands via PR #943 |
| #893 | - | merged | integration/belay-ui | fd6da32, 05069a4; no changelog fragment yet; lands via PR #943 |
| #895 | - | merged | integration/belay-ui | de44511; lands via PR #943 |
| #896 | - | merged | integration/belay-ui | 9474eb0; lands via PR #943 |
| #897 | - | merged | integration/belay-ui | b9215fb; lands via PR #943 |
| #898 | - | merged | integration/belay-ui | 38e726d; lands via PR #943 |
| #899 | - | merged | integration/belay-ui | 263a298; blank set marked only when the first router goes, check against #901; lands via PR #943 |
| #900 | - | merged | integration/belay-ui | d99688a; lands via PR #943 |
| #901 | - | merged | integration/belay-ui | 7645c8f, decision in comment 2 (blank means no router); lands via PR #943 |
| #902 | - | merged | integration/belay-ui | e1053ca; lands via PR #943 |
| #903 | - | merged | integration/belay-ui | acca35b; #892 question 7 decision not recorded; lands via PR #943 |
| #904 | - | merged | integration/belay-ui | 3c7031f; decision not recorded; lands via PR #943 |
| #905 | - | merged | integration/belay-ui | 280b412..d56f002; API change: blank router UID gets 400 router_needed with two or more routers; lands via PR #943 |
| #915 | - | merged | integration/belay-ui | 53d91c02; lands via PR #943 |
| #921 | - | merged | integration/belay-ui | 8da79f49; lands via PR #943 |
| #922 | - | merged | integration/belay-ui | 287f4bab; lands via PR #943 |
| #923 | - | merged | integration/belay-ui | 88e8f827; lands via PR #943 |
| #933 | - | merged | integration/belay-ui | ADR 0014; lands via PR #943 |
| #934 | - | merged | integration/belay-ui | kit vendored, pb- to bl-; lands via PR #943 |
| #935 | - | merged | integration/belay-ui | built as Sode tooltips (data-sode-tip), not the brief's bl-tip-host, which AGENTS.md now bans; owner to close as superseded |
| #936 | - | merged | integration/belay-ui | prefs drive blPrefs; lands via PR #943 |
| #937 | - | merged | integration/belay-ui | lands via PR #943 |
| #938 | - | merged | integration/belay-ui | panel pages on the kit; lands via PR #943 |

## Stream and seam log

- overnight/kit: review fixes 8388091 merged (fast-forward); draft PR https://github.com/sethdotfm/sode/pull/951
- integration/overnight: created off integration/kit-look; overnight/kit merged by fast-forward, no conflicts
- integration/overnight: seam checks d7e650a and review fixes 770374b merged (fast-forward), all checks green; draft PR https://github.com/sethdotfm/sode/pull/952
- REPORT.md written
- 2026-12-17: owner approved the No Administrator phone hide, levels above 17 going round the audio colors, and the Bookmarks row
