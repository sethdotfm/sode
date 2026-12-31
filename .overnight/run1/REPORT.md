# Report, run 1 (in progress)

## The owner must confirm
- **T10:** the PIN field needs five more looks in the Lock's `ALLOW` entry (40 to 45): no border, transparent background and text, text size, and opacity 0 on a filled field. The owner asked for a transparent field over the dots, but did not see these entries. ADR 0014, addendum 2026-12-31.

- **T12:** the owner asked for narrower level picks. With 17 levels they are already at 24 px, the least for a touch, so the Levels group got wider. Home goes to two rows, and to one column, at windows 3.5 to 4 rem wider than before. At Density 3 a 1280 px window now has two rows. Two layout checks follow this.

## The owner must test
- **T10:** VoiceOver, a real phone and a real password manager.

- **T22, #1026:** all five Windows steps passed in Chrome, Edge and Firefox on a hosted Windows machine ([run](https://github.com/sethdotfm/sode/actions/runs/52885164379), [proof that it can fail](https://github.com/sethdotfm/sode/actions/runs/52884356854)). Left: the Mac step (Option+digit on an empty key types its character). The keys come from SendInput and not from a physical keyboard. #1026 and #989 stay open until the owner says that this is enough. Nobody looked at the screenshots, since this session cannot reach the artifact host.

## Choices
- **T6:** the kit's docs, `templates/` and `panels/` are in the repo and are not embedded. The manual sets Scale 100, since the kit's default is now Auto.
- **T10:** the PIN field opens no phone keyboard (`inputmode="none"`). A PIN that is too long is refused and not cut. A browser that saved a PIN can fill it on the Lock, and that signs in.

- **T11:** the hidden Router salvo row in setup leaves blank room, so nothing moves.
- **T11, #919:** both flaky checks had no failure and no rerun in the last 20 CI runs (about 4 hours of 2026-12-30), nor in all 54 runs found since 2026-12-25. Nothing was changed for them.
- **T25:** the row over the cells uses router names and not captions. A failure ends at the next press on a cell that opens no Page. A press on a cell that is off shows its reason for 4 s. The Instant line gives way to the Instance name form.
- **T18:** with no users in Sode, History shows no Guest, since nobody can sign in. The Confirm's "it was" is the source when the Confirm opened. Undo's Confirm says "by Guest, in another browser or tab".
- **T22:** the check is in `.github/winkeys` and `windows-keys.yml`. It is not a required check. It runs by hand or when its own files change.
- T20 and T23 moved to the access stream, which was free. They share no files with the trust stream.

## Left
- **T22:** comments in `web/presetkeys.js` and `web/presetstriprules.js` say that Firefox switches tabs on Alt+digit. On Windows it does not. Linux was not tested, so the comments stay.
- **T18:** a change of what the tie line itself carries does not show while the tie page is open. The server checks it at the take, as before.
- **T6:** the pictures in the manual show the old yellow.
- **T10:** at 568 x 320 the keys of the Lock overlap the dots. It was so before.
- #606 is deferred: the release is the owner's step. #889 is deferred: brief 2026-12-24 is built, and the owner edits the words.
