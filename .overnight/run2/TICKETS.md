# Run 2 tickets (drafts, published after the owner approves)

Parent: the run 2 spec. Published with no `ready-for-agent` label. The gate adds it. A skipped ticket frees the ones that wait for it.

**PR 1, `integration/run2-kit`, into `main`**
- **R1. Kit inventory, big scroll bars and Scale Auto.** Blocked by: none. Part A. The rule about kit issues changes here.
- **R2. Pictures and measures of each page and state.** Blocked by: R1.
- **R3. Kit audit and kit issues.** Blocked by: R2. Part B. The cheats become findings for the area tickets.
- **R4. The frozen rubric and the jobs.** Blocked by: none.

**PR 2, `integration/run2-design`, on top of PR 1**
- **R5. Review round 1.** Blocked by: R2, R3, R4. Part C. Result: judged findings by cause and by area, on the plan branch.
- **R6. Shared causes and words.** Blocked by: R5. The faults on more than one page, and one word for one thing.
- **R7. Panel editor, live panels, Grid panels.** Blocked by: R6. One builder at a time, one commit group for each.
- **R8. Home, Confirm, then phone.** Blocked by: R6.
- **R9. History, Log and status.** Blocked by: R8.
- **R10. Settings and setup, then Lock, users and sharing.** Blocked by: R6.
- **R11. Docs pages.** Blocked by: R6.
  - For R7 to R11: each must is fixed, with a check where a check can see it. Each should and nit is fixed or has a reason. Pictures before and after. No button moves.
- **R12. Later review rounds.** Blocked by: R7 to R11. New reviewers each time. One builder for each area between rounds.

**PR 3, `integration/run2-cleanup`, on top of PR 2**
- **R13. Cleanup of the web code.** Blocked by: R12. Part E for `web/`.
- **R14. Cleanup of the Go code.** Blocked by: R12. In parallel with R13.
- **R15. Cleanup of the tests.** Blocked by: R13, R14. The findings of sethdotfm/sode#907 and its open sub-issues are input.
- **R16. Docs and agent notes agree with the product.** Blocked by: R15. New docs pictures, each statement checked, AGENTS.md and `docs/agents/` shortened. The text of each docs page is edited for its group in AUDIENCE.md, which is what is left of sethdotfm/sode#889.
- **R17. Last look.** Blocked by: R16. One round over all areas, `code-review` of each PR, CI, report and gallery.
