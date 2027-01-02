DISCLOSURE: This was written by an LLM.

# What Sode promises, and what holds each promise

This page is for a person who must decide if Sode is safe to use. Each promise names the automatic checks that hold it. CI runs them on each change, and a change that breaks one cannot merge. `TestSafetyPageNamesRealTests` fails when this page names a check that does not exist.

The checks use a simulated router. What was measured on a real Ross Ultrix is in `docs/agents/router-verified.md`.

## Sode sends only what the screen named

| Promise | Checks |
| --- | --- |
| A protected destination is refused before the first byte. This is also so when the Protect comes while the take waits. | `TestTakeProtected`, `TestProtectBeforeTheFirstByteRefusesTheRoute`, `TestNativeProtectedWhileItWaits` |
| One held level refuses its whole route. | `TestPartHeldRefusesTheWholeRoute` |
| A take outside a person's Rights is refused whole, before Sode sends anything. | `TestRightsRefuseWholeTake`, `TestAPIWRefusedWholeBeforeSending` |
| A route goes to its own router, or to none. | `TestTakeUsesItsRouter`, `TestTakeOnUnknownRouterRefused`, `TestRemovedRouterNeverFallsToFirst` |
| A take with two sources for one destination level sends nothing. | `TestTakeRefusesTwoSourcesForOneDestination` |
| A change of the router settings in the middle of a take stops its later sends. | `TestRouterChangeCutsTake`, `TestRouterChangeDuringCheck` |
| A message that waits when the link drops is never sent later. | `TestOnTxDropped`, `TestSendRefusedUntilHeard` |
| A request that an API client sends again with the same key does not send two times. | `TestAPIWIdempotencyKey`, `TestAPIWIdempotentRepeatWaitsForFirst` |

## Sode says only what the router said

| Promise | Checks |
| --- | --- |
| A route is confirmed only when the router says that the route is made. A receipt for the message is not enough. | `TestConfirmedByIsDecidedOnce`, `TestTakeNoConfirmation` |
| A level that the router did not change gives a failed entry. It names the level and what is there. | `TestTakeSilentSwitch`, `TestTakeOtherSource`, `TestTakeIgnoredLevel` |
| A link that drops ends the take as failed at once. | `TestLinkDropEndsATake` |
| A late answer changes only the levels that had no answer, and only for 15 seconds. | `TestTakeLateOnlyUnanswered`, `TestTakeLateTooLate` |
| An undo is "Undone" only when the router confirmed it. Home and the panels use one rule. | `TestPanelUndoRefusedLeavesTheTake`, `TestRightsUndoTagOutsideItsEntryChecksSource` |

## Sode writes down what happened

| Promise | Checks |
| --- | --- |
| A kill of the process loses no change that Sode confirmed. | `TestKillLosesNothingConfirmed` |
| A disk that fails does not stop a take. History keeps its entries, tries again, and says so on the screen. | `TestTakesGoOnWithAFailingHistoryFile`, `TestHistoryFailedWritesKeepTheirEntries`, `TestChromeHistoryNotSavedBanner` |
| Log rows about people and settings wait while the disk fails, and Sode writes them later. A lost row is counted in the log. | `TestStartTellsOfLostLogRows` |
| A clock that jumps removes no sign-in, command or Settings saves row. | `TestSentLogEventRowsOutliveAClockJump`, `TestSaveLogOutlivesAClockJump` |
| Damaged log lines are named when Sode starts. | `TestStartRowNamesDamagedLogLines` |
| A damaged file is kept beside the good one and named in the log. | `TestDamagedStoreFileIsSetAside`, `TestSentLogDamagedFile` |
| A refused take and a failed sign-in say who tried and what. | `TestRefusedTakeRowNamesTheDestinations`, `TestFailedSignInRowNamesTheUserTried` |
| To clear History leaves a row with the count. | `TestClearHistoryRowCountsTheEntries` |
| No PIN and no key is in a log. | `TestSettingsSaveRowHasOldAndNewAndHidesSecrets`, `TestRedactKeysKnowsEachShape` |
| A stop of Sode waits for the takes that are out and writes their entries. | `TestShutdownWaitsForTakeInFlight`, `TestShutdownWritesStopAndOff` |

## Sode lets in only who may

| Promise | Checks |
| --- | --- |
| Each message from a page has a rule for who can send it. A message with no rule fails the build. | `TestPolicyCoversEveryMessage`, `TestPolicyMatrix` |
| The API and the assistants have the same limits as the pages. | `TestRightsAPICaller`, `TestMCPToolCannotTakeWithoutTheScope` |
| The Guest Rights limit a person who is not signed in. | `TestRightsGuestApplyToSignedOutBrowser` |
| A public panel reaches only what is on that panel. | `TestAPublicKeyReachesOnlyItsPanel` |
| Wrong PINs make the next try wait, also when many come at one time. | `TestParallelWrongPins`, `TestUserPinBackoffCapped` |
| A cut settings file stops the start. Settings that lost their users do not open setup to the first browser. | `TestCutConfigIsRefused`, `TestLostUsersShutSetup` |
| An ended key or a Lock holds also when the disk is full. | `TestEndsStayWhenTheDiskIsFull`, `TestLockStaysWhenTheDiskIsFull` |

## Under load

`TestStress` runs 30 people and 20 agents on two simulated routers, and cuts each router link. Then it compares what each caller was told with the routers, History and the Communication Log. CI runs it on each change. The long run is in `docs/research/stress-2026-12-24.md`.

## What Sode cannot promise

- Sode knows only what the router tells it. A change that another system makes while the link is down shows when the link is back.
- A change that another system makes while Sode is stopped is not in History.
- A Protect that is still on its way from the router cannot stop a take.
- A router that does not confirm in time gives a failed entry, also when the route was made. A later answer corrects it for 15 seconds.
- When no acknowledge comes in one second, Sode sends the same message again, as SW-P-08 tells it to. It is possible that this goes over a change from another panel in those seconds.
- Undo puts the old source back, also when another person changed the destination after the take.
- A power cut in the middle of a take can leave no History entry for it. A power cut can also lose the last seconds of the logs.
- The logs are plain files. A person with access to the server can change them, and Sode cannot tell.
- PINs slow down a person who guesses. A long PIN is safer than a short one. On an open network, put Sode behind a proxy with TLS.
- A fault in Sode's code can stop the server. The routes on the router stay as they are, and Docker starts Sode again when its restart policy says so.
