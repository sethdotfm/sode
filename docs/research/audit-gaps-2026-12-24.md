DISCLOSURE: This was written by an LLM.

# Audit gaps: who, what, when, from where and why

Research for sethdotfm/sode#886. Source: this repo at commit 8adce0e5. Each file and line is from that commit. Go files with no folder are in `internal/app`. The last section says what changed after it.

## The logs

| Log | File | Holds | Who can read it |
|---|---|---|---|
| History | `SODE_HISTORY` | One entry for each route, Protect and External | Every page, signed in or not (policy.go:104) |
| Communication Log | `SODE_COMMLOG`, 64 MB by default, oldest rows go first | Router messages and event rows (sent.go) | Standard user and up. A Guest too, while the log lock is off. API clients with the `log` scope |
| Settings saves | `SODE_SETTINGS_SAVES`, 365 days and 5 MB | One row for each write to shared settings, with old and new values | The same. Values of Hidden sections go only to an Administrator (`forReader`, savesrecord.go:304) |
| Process log | stderr | Text lines for the person who runs the server | The person who runs the server |

A new fact in a row reaches each of those readers. So this study puts no address beside a user name, no scopes and no Rights in a note.

## How the five facts are kept

- **Who**: the user name, else the address (`client.who`, users.go:75). An API caller is the user or client with the key name (apiaudit.go:86). A step-in names both users (stepin.go:42, take.go:246).
- **When**: every row has the server's time. Nothing below misses it.
- **Where**: a browser row has the address only while nobody is signed in. After a sign-in the name takes its place, and no row joins the two (users.go:427). A panel page names its panel and instance. This is one gap for all WebSocket actions, so the table does not repeat it.
- **Why**: rows say how an action came (Undo, Retry, a preset, an Approval, a panel, `via` text). No row has a reason that a person typed.

The address itself is right only when `trustedProxies` names the proxy (http.go:173). Without it, each browser behind the proxy has the address of the proxy.

## Inventory

"Yes" means that the logs give the fact. "Where" is only in the notes, as said above.

| # | Action | Row and code | Who | What | Why | What is missing |
|---|---|---|---|---|---|---|
| 1 | Take from a page | History take.go:241, `take` http.go:385, router rows take.go:220 | Yes | Yes | Yes | Nothing |
| 2 | Take of a preset | History `preset` take.go:241, `take` apitake.go:510 | Yes | Yes | Yes | Nothing |
| 3 | Take across routers | `take` tiepage.go:26, History `ties` take.go:244 | Yes | Yes | Yes | Nothing |
| 4 | Take by an API client or panel page | `take` apitake.go:528, History `actor` take.go:248 | Yes | Yes | Yes | Nothing |
| 4a | Router salvo fire of a take (`fireMode` `native`) | `lock`, `release` and result rows, app/fire.go | Yes | Yes | Yes | Nothing |
| 5 | Take by an assistant | The same rows | Partly | Yes | Yes | The router message rows have no AI badge (sent.go:149) |
| 6 | Undo, Redo, Retry, Put back | History `undo` and `retry`, apitake.go:30, tieputback.go:24 | Yes | Yes | Yes | Nothing |
| 7 | Take refused by Rights | `take` refused, rights.go `rightsPass` | Yes | Yes | Yes | Nothing |
| 8 | Take refused by a lock or a Role | policy.go:291 | Yes | No | Yes | Which routes, or how many |
| 9 | Protect, Free Protect | History protect.go:244, router rows with the approver protect.go:519, `protect` apiprotect.go:92 | Yes | Yes | Yes | Nothing |
| 10 | Free Sode's Protects | `protectClearAll` protectserve.go:276 | Yes | Yes | Yes | Nothing |
| 11 | External route, Protect or Router lock | History ext_burst.go:86, protext.go:100 | Not known | Yes | Partly | The router does not say who. A Protect names the device |
| 12 | Clear History | `clearHistory` policy.go:127 | Yes | No | Yes | The row says `ok` before the clear, also when the clear fails (historypage.go:34). It does not say how many entries went |
| 13 | Shared presets saved | `presets` policy.go:180 | Yes | No | No | Only the count of the list: not what was added, changed or removed |
| 14 | Everyone's filter sets saved | `filterSets` policy.go:167 | Yes | No | No | The same |
| 15 | Tie lines saved | `tieLines` policy.go:174 | Yes | No | No | The same |
| 16 | Own profile, presets and filter sets saved | `profileSave` profile.go:145 | Yes | Partly | No | Which parts. The count only |
| 17 | Another user's profile saved | `profileSave` profile.go:145 | Yes | Partly | No | The same |
| 18 | Copy this browser to My user | `browserCopy` browsercopy.go:67 | Yes | Yes | Yes | Nothing |
| 19 | Swap in my items | `swapMine` swap.go:484 | Yes | Partly | No | From what to what |
| 20 | Send, accept, decline or withdraw a copy | `inbox…` inboxsend.go:105 | Yes | Yes | Yes | Nothing |
| 21 | Panel made, copied or deleted | apipanels.go:307, 447, 499 | Yes | Yes | Yes | Nothing |
| 22 | Panel saved | `panelUpdate` apipanels.go:346 | Yes | No | No | What changed: the name, the sign-in (a Public panel too), the sharing or the layout |
| 23 | Panel's own API client changed | Settings saves `api` panelclient.go:206 | Partly | Yes | Yes | No AI badge when an assistant did it (savesrecord.go:286). No `via` text |
| 24 | Panel networks saved | `panelNetworks` panelnet.go:116 | Partly | Yes | Yes | The same: the Settings saves row of the same save |
| 25 | Panel key or setup link made, replaced, revoked or used | panelkey.go:233, 247, 274, panelsetup.go:113 | Yes | Yes | Yes | Nothing |
| 26 | Panel artwork added or deleted | None: panelart.go:178, 255 | No | No | No | The whole row |
| 27 | Push, Restore, Checkpoint sets | apipush.go:124 to 396 | Yes | Partly | Yes | Push names the targets by id only |
| 28 | Panel templates | paneltemplates.go:332, 345 | Yes | Yes | Yes | Nothing |
| 29 | Icon library | iconlibapi.go:74 to 167, iconlibdrop.go:175 | Yes | Yes | Yes | Nothing |
| 30 | Default artwork | artdefaultsapi.go:252, 268 | Yes | Partly | No | Which artwork |
| 31 | Instance assigned, renamed or reloaded | panelassign.go:300, panelrename.go:155, panelreload.go:110 | Yes | Yes | Yes | Nothing. These rows have the address |
| 32 | Instance hidden | None: panelmonup.go:136 | No | No | No | The whole row. It changes one user's own view, in memory |
| 33 | API key made | `keyCreate` keyserve.go:117 | Yes | Partly | Yes | That it is an assistant key, and when it expires |
| 34 | API key revoked, ended or expired | keyserve.go:168, 270, 282 | Yes | Yes | Yes | Nothing |
| 35 | My API client saved | `myClientSave` ownclients.go:220 | Yes | No | No | Which client, and what changed. The note is empty |
| 36 | My API client deleted | `myClientDelete` ownclients.go:226 | Yes | Yes | Yes | Nothing |
| 37 | Unknown or ended API key used | `authFailed`, `endedKeyUsed` apiauth.go:300, 341 | Address | Yes | Yes | Nothing. One row for each address and minute |
| 38 | Panel key used from a network that is not allowed | None: apiauth.go:126 | No | No | No | The whole row |
| 39 | API call refused for a scope | `refused` apiv1.go:267, mcp.go:215 | Yes | Yes | Yes | Nothing |
| 40 | Sign in | `userSignIn` users.go:427 | Yes | Yes | Yes | The address (see Recommendations) |
| 41 | Failed sign in | `userSignIn` refused users.go:425 | Address | No | Yes | Which user it was for |
| 42 | Step in, failed Step in, Step out | stepin.go:40, 42, 60 | Yes | Yes | Yes | Nothing |
| 43 | Sign out | `userSignOut` policy.go:65 | Yes | Yes | Yes | Nothing |
| 44 | Sign out everywhere | `userSignOutAll` policy.go:207 | Yes | No | Yes | Whose sessions ended |
| 45 | Lock by the user | `userLock` policy.go:58 | Yes | Yes | Yes | Nothing |
| 46 | Lock by auto-lock | None: idle.go:101 | No | No | No | The whole row, so the log shows a sign-in as open until the next one |
| 47 | Own PIN set or removed | `userSetPin` ownpin.go:19 | Yes | No | Yes | A removed PIN looks the same as a changed PIN |
| 48 | PIN recheck | `pinRecheck` recheck.go:87 | Yes | Yes | Yes | Nothing |
| 49 | Approval in person | approval.go, `approvedNote` | Yes | Yes | Yes | A refused one does not say for which approver |
| 50 | Request approval | `approvalRequest` approvalrequest.go:234, 295 | Yes | Yes | Yes | A wrong PIN on the card writes no row (approvalrequest.go:406) |
| 51 | Settings saved | Settings saves `save` onesave.go:335 | Yes | Yes | Yes | Nothing |
| 52 | Settings fields refused | `settingsSave` onesave.go:160 | Yes | No | No | Which fields, and why. The note is only "2 of 3 fields saved" |
| 53 | User added, changed or removed | Settings saves `save` onesave.go:335 | Yes | Partly | Yes | The new owner of the panels of a removed user (onesave.go:339) |
| 54 | Setup finished | `setup` setup.go:335 | Yes | Yes | Yes | Nothing |
| 55 | Backup restored in the setup wizard | `import` setuprestore.go:180 | No | Partly | No | By is the word "Administrator", not the browser. The row does not say that it was a restore |
| 56 | Import | `import` importapply.go:297 | Partly | Partly | Yes | With no users, By is "Administrator", not the address (importapply.go:43). An item that could not be written is not counted, and the row says `ok` |
| 57 | Import into My user | `import` ownexport.go:311 | Yes | No | Yes | The row looks the same as an import for everyone |
| 58 | Export and Back up everything | None: exportroute.go:110 | No | No | No | The whole row, also when the file has PIN hashes |
| 59 | Export from My user | None: ownexport.go:95 | No | No | No | The whole row |
| 60 | Communication Log downloaded | `download` logdownload.go:268 | Yes | Yes | Yes | Nothing |
| 61 | Log read through the API | `read` apiv1.go:278 | Yes | Yes | Yes | Nothing |
| 62 | Names read again | `rereadNames` policy.go:122 | Yes | Yes | Yes | Nothing |
| 63 | Panel alarm cleared or stopped | `panelAlarm` panelnotify.go:204 | Yes | Yes | Yes | Nothing |
| 64 | Sode started or stopped | `start` app.go:283, `stop` sent.go:123 | Sode | Partly | Partly | Which build ran |
| 65 | Settings file changed on disk, `-make-administrator`, `-reset-https` | Process log only (cmd/sode/main.go) | No | No | No | No row in a log that `/log` shows |

## Gaps, ranked

The rank is what an operator needs after an incident. First come facts about access and data that left Sode. Then come changes that everyone sees.

1. An export writes no row (58, 59). A backup can hold every user's PIN hash.
2. A failed sign-in, a refused Approval and a wrong PIN on an approval card do not say whom they were for, or write no row (41, 49, 50).
3. The AI badge is missing from the Settings saves rows and the router messages of an assistant (5, 23, 24).
4. A key made for an assistant looks like any other key (33). A saved API client has no name in its row (35).
5. Sign out everywhere does not say whose sessions ended (44). A removed PIN looks like a changed one (47).
6. Clear History says `ok` before it ran and does not say how many entries went (12).
7. Imports: the restore and an import with no users name nobody, My user looks like everyone, and failed items do not show (55, 56, 57).
8. Shared presets, filter sets and tie lines: only a count (13, 14, 15).
9. A saved panel does not say what changed, also when it became Public (22).
10. A panel key used from a network that is not allowed (38).
11. Refused settings fields (52) and refused takes (8).
12. An auto-lock (46).
13. The build that started (64).
14. Smaller facts: 16, 17, 19, 26, 27, 30, 32, 53.

## Recommendations for the owner

Each one needs an owner decision. The last section says which ones are built.

- **From where.** Add the address to the `userSignIn` row. One row then joins the user name and the address, and the later rows of that browser can stay as they are. Two things to decide first. Each reader of `/log` can see it, a Guest too while the log lock is off, so it is best to show it only to an Administrator, as `forReader` does for Hidden sections. And it is wrong behind a proxy that `trustedProxies` does not name, so show the note "address of the proxy" in that case.
- **Retention.** The Communication Log is capped by size, and router messages (link checks, name reads) push out the sign-in and key rows. Keep the event rows in their own file, as the Settings saves are, for 365 days. The Settings saves keep their limits.
- **Tamper evidence.** Rows are plain JSON lines, and a person with the data folder can edit them. A SHA-256 chain (each row holds the hash of the row before) shows an edit in the middle. It does not stop a person who writes the whole file again. A copy off the server does more, so do that first.
- **Export.** Send the event rows to syslog or to stdout as JSON, so that the site's own log server keeps the copy. `Download full log` stays as the export by hand.
- **Changes on disk (65).** At start, compare a hash of `config.yaml` with the hash from the last save, and write a `start` row note when they differ.

## What changed after the inventory

Built in issue #886. Each fact is in an existing log. The tests are in `internal/app/audit_test.go`, `internal/app/audit_linux_test.go` and `web/test/logfile.test.mjs`.

| Gap | Now | Test |
|---|---|---|
| 1 | `export` rows, also for a refusal | `TestExportWritesARow`, `TestOwnExportWritesARow`, `TestExportWithNoUsersNamesTheAddress` |
| 2 | The user tried, the approver tried, an `approvalAnswer` row. A typed name that no user has is not written, since it can be a PIN | `TestFailedSignInRowNamesTheUserTried`, `TestRefusedApprovalRowNamesTheApproverTried`, `TestWrongPinOnAnApprovalCardWritesARow` |
| 3 | The badge on both kinds of row | `TestSettingsSavesRowMarksAnAssistant`, `TestRouterMessageRowsMarkAnAssistant` |
| 4 | Assistant key and expiry; client name and the parts that changed | `TestKeyRowSaysAssistantAndExpiry`, `TestMyClientSaveRowNamesTheClientAndWhatChanged` |
| 5 | The user; `set a PIN` or `remove the PIN` | `TestSignOutAllRowNamesTheUser`, `TestPinRowTellsARemoveFromAChange` |
| 6 | The outcome and the count. A failed clear keeps the entries and tells the page | `TestClearHistoryRowCountsTheEntries`, `TestClearHistoryRowTellsAFailure` |
| 7 | The address, the place and the count of items not written | `TestRestoreRowSaysWhereItCameFrom`, `TestImportWithNoUsersNamesTheAddress`, `TestOwnImportRowSaysMyUser`, `TestImportRowCountsWhatWasNotWritten` |
| 8 | The names added, changed and removed | `TestListRowsNameWhatChanged` |
| 9 | The parts that changed | `TestPanelUpdateRowNamesWhatChanged` |
| 10 | `networkRefused` rows, one for each address and client in a minute | `TestKeyOutsideItsNetworksWritesARow` |
| 11 | The fields and reasons; the destinations | `TestSettingsSaveRowNamesTheRefusedFields`, `TestUnsavedNoteTakesAnyKey`, `TestRefusedTakeRowNamesTheDestinations`, `TestRightsRefusalRowNamesTheDestinations`, `TestTieRightsRefusalRowNamesTheDestinations` |
| 12 | A `userLock` row with `auto-lock` | `TestAutoLockWritesARow` |
| 13 | The build label on the `start` row | `TestStartRowNamesTheBuild` |
| 14 | 16, 17, 26 and 27. A Push that stops part of the way has a row too | `TestProfileSaveRowNamesTheParts`, `TestPushAndArtworkRows` |

Not built:

- 19 (what a swap put where), 30 (which Default artwork) and 53 (the new owner of a removed user's panels). Each is a small fact that the state after it still shows.
- 32 (a hidden instance) changes one user's own view only.
- 46 for an idle session with no page open: nobody is there to lock out, and the sweep works on tokens, not on users.
- 65 waits for the owner (Recommendations).

### The owner's decisions

The owner decided on "From where" and "Retention" on 2026-12-24. The tests are in `internal/app/auditlog_test.go` and `internal/logstore/eventfile_test.go`.

| Decision | Now | Test |
|---|---|---|
| From where (40, 41) | A `userSignIn` row, ok or refused, has the address of the browser. Only an Administrator gets it, on `/log`, in its live rows and in the downloads. An API key never does. Behind a proxy that `trustedProxies` does not name, the row says that the address is that of a proxy | `TestSignInAddressIsForAnAdministrator`, `TestManyRefusedSignInsRowHasTheAddress`, `TestProxyAddr` |
| Retention | Event rows are in `sent.events.jsonl` for 365 days and at most 64 MB. Over that, connects, API reads and link changes go first, then refused rows, then the oldest of the others | `TestSentLogEventRowsOutliveRouterMessages`, `TestSentLogReadsEventRowsOfAnOldInstall`, `TestSentLogEventRowsStayAYear`, `TestSentLogEventCapDropsFloodsFirst`, `TestSentLogEventCapDropsRefusedRowsNext`, `TestSentLogFullEventFileThatCannotBeWritten`, `TestSentLogDamagedEventFile` |
| Dropped rows | The server log has a line with the count, at most one a minute | `TestFullQueueSaysSoAndStopsNoTake` |

Not decided, so not built: tamper evidence, an export to syslog or stdout, and a row for changes on disk (65).

The rule for the address of a sign-in holds for each row that names a browser: connects, actions with nobody signed in, step-ins, and the notes of panel pages. A reader who is not an Administrator gets "a browser" in its place, in old rows too. Otherwise the time of a connect row gives the address of the sign-in beside it. The tests are in `internal/app/browseraddr_test.go`.
