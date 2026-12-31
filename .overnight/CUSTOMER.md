# Customer review of 2026-12-25, point by point

A Fable agent acted as an engineer who thinks of buying Sode. Verdict: not for live shows yet. Checked against main at a6c84f82 on 2026-12-30.

| Point | Now | Where it goes |
|---|---|---|
| The Quickstart pulls `:latest`, which is Beta 1.4 and has no setup wizard | open | run 1, T20 |
| A signed-out take has no name in History | open by design of Standard access | run 1, T18, owner choice 9 |
| A signed-out browser reads and downloads the Communication Log | open by design of Standard access | owner choice 10 |
| A stalled router leaves a take half made, and the banner does not say which levels changed | not checked again | run 1, T19 |
| An idle router that froze showed as connected for about 14 s | open: the probe waits 10 s | deferred, needs the real router, with #884 |
| An open Confirm does not say that the route changed while it was open. It does draw again with a new letter and lockout | open | run 1, T18 |
| The refusal for a protected destination can be off screen | not checked again | run 1, T19 |
| Setup is open to the network until someone completes it | documented, code is optional | run 1, T20 |
| PIN 1111 for the only Administrator gives no warning | open | run 1, T20 |
| "1 route, 1 changes" in Confirm | not found by a text search | run 1, T19 |
| The composer keeps the staged route after sign-out | not checked again | run 1, T19 |
| No failover and no scheduled backup | open | deferred, new features for the owner |
| Beta label, license, stress test on the real router | open | owner, #606 and #884 |
| PIN waits do not work, typed PINs show on the screen | refuted by a second test | none |

Not tested then: Presets, Panels, takes on a phone, a real backup and restore, Secured access, two named users at once. Run 2's Customer reviewer does these.
