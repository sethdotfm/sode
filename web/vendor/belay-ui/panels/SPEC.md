DISCLOSURE: This was written by an LLM.

# Control panel spec (draft)

This draft gives one set of rules for control panels. It covers Stream Decks and web touch panels. It gives direction, not rules, for panels with fixed buttons. It uses the rules in `GUIDE.md` and the results of one real Stream Deck installation.

`tiles.html` shows each state. Serve the repository over HTTP to open it.

A rule marked **Decided** is approved. A rule marked **Proposed** is a default: use it, and report a problem with it in `KIT-FEEDBACK.md`. If an issue comment and this file disagree, obey this file.

## One type, one behaviour

Consistency and simplicity come before all other rules. An operator who knows one key knows each key of that type, on each page and each panel. **Decided**

The type of a key tells what a press does. The state of a key changes its look, not its press. Do not add an exception for one key, one device or one installation. If a key must do something different, give it a different type. **Proposed**

| Type | Example | Press |
| --- | --- | --- |
| Command | PATIO with the badge TURN OFF | Two presses. Does the action in its badge. |
| Scene | NIGHT with the badge RECALL | Two presses. Recalls the scene. |
| Level step | VOLUME with the badge UP | One press. Moves the level one step. |
| Page | PATIO AUDIO with the badge VIEW or EXIT | One press. Opens or leaves the page. |
| Value | PLAN with the badge ON, VOLUME with a level bar and the badge -12 dB | Nothing, in each state |
| Status | STATUS OK | One press. Acknowledges the problem on the key. With no problem, it does nothing. |

Three conditions stop a press. They are the same for each type that they apply to:

- **Unavailable.** The key sends nothing and shows the reason for 2 seconds.
- **Sending.** The key does nothing until the confirmation or the time limit.
- **Changed text.** For 0.4 seconds after the text of a key changes, a press on it does nothing. This stops a double press, and a press that was meant for the old text.

## Tiles

- Commands, scenes, level steps, page keys and STATUS have a `--bl-surface-control` fill and a `--bl-latch` rim. They keep the rim in each state. The active scene has its white frame in that place. **Proposed**
- Values are white text on black. They never have a rim. Thus a rim means that the key accepts a press. **Proposed**
- A value always shows its current value in the badge, also when it is normal: ON, OFF or -12 dB. The word tells the state. The colour tells if the state is normal. A name alone, for example PLAN, does not tell the operator if the plan is on. **Decided**
- A value that has a level shows the level in the badge. When it is off, it shows OFF. **Proposed**
- A key that needs two presses has a shield in the top right corner, in each state. It is the same mark as on a guarded button in the web kit. Keep its space along the top of each tile, so that it does not touch the name. A key with a rim and no shield acts on one press. **Proposed**
- The badge is a strip along the bottom of each key. When there is no badge, for example on STATUS OK, the strip is black and empty. Thus the name does not move and does not look off centre. **Decided**
- The badge shows the action or the main state of the key, and nothing else: one action, one state word or one value. Do not put a detail in it, for example a time, a count or the name of a unit. **Decided**
- On a command, a scene or a level step, the name says what the key controls and the badge says what a press does: PATIO with TURN OFF, SPOTIFY with TO HALL, OFF with TO HALL, VOLUME with UP. The action is white on black. A state, for example ACTIVE or SENDING, replaces it. **Decided**
- The action must be true. A scene that sends a source to an area does not start the source, so do not use PLAY or STOP for it. Say where the sound goes: TO HALL. **Decided**
- Scenes that send to the same area have the same badge, the scene that turns the sound off too: OFF TO HALL, MIX TO HALL, SPOTIFY TO HALL. **Decided**
- The name area is a tile with four rounded corners, on top of the strip. The colour of the strip shows below its lower corners. On a key with a rim, the rim goes around the two parts. **Decided**
- On a value in its normal state, the tile and the strip are both black. Show only the lower edge of the tile, as a thin curved line in `--bl-edge-light`. A full outline looks like a rim. **Decided**
- Put a level bar at the top, where a hand does not cover it. Draw the full track behind the level, so that the operator sees how far it can go. **Decided**
- A page key shows the name of its page, for example PATIO AUDIO, with VIEW in the badge. The key that leaves the page is in the same position and has the same name, with the exit icon (`log-out`) behind it at 20% opacity and EXIT in the badge. Do not use the name of the other page, for example HOME: it looks like a label, not an action. **Decided**
- When a page has an operation that needs attention, the key that opens it shows that word in place of VIEW. See "Attention". **Decided**
- A page key never shows a problem. STATUS is the only key that acknowledges an alarm, so an operator who wants to stop an alarm always presses the same key. **Decided**
- Put STATUS in the same position on each page. It shows the problems of all units. **Proposed**
- Use one style at each size. Corners, text and badges are a fixed part of the tile height. Rims are 1 px. **Decided**
- Make sure that each tile is clear at 72 px on a screen with no high resolution. **Decided**
- Use one text size for names and one for badges. A name has two lines or fewer, because each key needs space for a badge. If a word does not fit, select a shorter word.

## States

A state has the same look and the same word on each type of key.

| State | Look | Badge | |
| --- | --- | --- | --- |
| Normal command, scene or level step | Fill and rim. The badge has no fill. | The action: TURN OFF, TO HALL, UP | Decided |
| Normal value | White text on black. The badge has no fill. | The value: ON, OFF, -12 dB | Decided |
| Active scene | White frame. White means active and nothing else. | ACTIVE | Decided |
| Sending | Grey badge | SENDING | Proposed |
| Armed | Yellow fill. The text is the action with a question mark, for example PATIO ON? or NIGHT? | AGAIN | Decided |
| Override | Blue fill. The value is not the normal one. | The value: ON, OFF, -3 dB | Decided |
| Attention | The normal key. Only the badge is green, and it pulses. | The word for what is in progress: ROLLING, LIVE | Decided |
| No reply | Red fill. A value keeps its last reading: a level keeps its bar, and other values add the reading to the name, for example PATIO IS OFF. | NO REPLY | Fill decided, one word for each type proposed |
| No data | Black, with a magenta badge and no level bar | NO DATA | Decided |
| Stale scene | Magenta fill, white text | STALE | Decided |
| Unavailable | Dim text and rim | The action, also dim. Without it, VOLUME UP and VOLUME DOWN look the same. After a press, the reason in `--bl-latch`: the word that STATUS shows for the cause, or MAX or MIN. | Decided |

On a coloured fill, the badge is black with text in the colour of the fill. On magenta, the badge text is white, because magenta on black is hard to read. **Proposed**

Panels use magenta (`#b02f90`) for STALE and NO DATA, not the purple of the web kit. An operator who cannot see red sees that purple and the override blue as the same colour. **Decided**

Tiles have no icons, except the exit icon on a page key **(Decided)** and the shield on a key that needs two presses **(Proposed)**. The words and the badge carry the state. **Decided**

If more than one state applies, show the first one in this list: unavailable, armed, sending, no reply, no data, stale, override, attention, active. **Proposed**

## Behaviour

**Two presses.** Each command and each scene arms on the first press and acts on the second, also when the action looks safe. **Proposed** The second press must come after 0.4 seconds and within 3 seconds, the same as `js/guard.js`. A press on a different key disarms the first key. **Decided** That press then does what its own type does. An earlier press on the armed key does nothing, and the key stays armed. A change of page disarms the key. **Proposed** The web kit keeps its white outline for an armed control. Panels use the yellow fill.

**Values only show. Proposed.** A press on a value never changes the device. To remove an override, use its command key, for example PATIO with TURN ON. Give each override a command key that removes it, on the same page as the value.

**Commands. Proposed.** A command key has one action and keeps it. PATIO with TURN ON and PATIO with TURN OFF are two keys. The key sends its state each time, also when the device is in that state. It never sends a toggle, because a second controller or the plan can change the device first.

The badge of a command that sets a state is TURN ON or TURN OFF. The verb tells it apart from a value, which shows only ON or OFF. **Decided**

Some commands have no reading that shows the result, for example a restart. For these, the confirmation is that the device accepts the command. If the device does not accept it in the time limit, show NO REPLY on the command key. **Decided**

**Level steps. Proposed.** Send each press. A level step does not show SENDING. While a request waits for its confirmation, add each step to the last requested level. At all other times, add it to the last reading, so that one press never moves the level more than one step. At its limit, the level step in that direction is unavailable, with the reason MAX or MIN.

**No confirmation. Decided.** SENDING changes to NO REPLY after 2 seconds. A project can set a longer limit for a slow device. NO REPLY clears when a reading shows the requested value, or when the operator acknowledges it. A reading with a different value does not clear it.

These rules complete it. **Proposed**

- NO REPLY shows on the key that would show the result: the scene key for a scene, the value key for a command or a level step, or the command key if there is no value. It also shows on STATUS. Acknowledge it there. This clears it on the two keys.
- A new command or recall for the same thing also clears it. The panel waits for one scene at a time.
- Compare the reading with the last request. Permit a tolerance, because a device can round a value.

**Offline unit. Decided.** A unit is OFFLINE after 5 seconds with no answer. A project can set a longer time. STATUS shows the cause at full strength. Each value from that unit changes to the quiet NO DATA look. Each command to that unit becomes unavailable.

Each scene and level step of that unit becomes unavailable too, and ACTIVE goes away. Disarm its keys and stop each wait for a confirmation. OFFLINE is the cause, so do not also show NO REPLY for that unit. **Proposed**

**Start. Proposed.** Until the first reading from a unit, treat it as offline. If there is no problem to show, STATUS shows NO DATA, and a press does nothing. A unit that does not answer in 10 seconds is OFFLINE. A project can set a longer time. Each problem is new after a start.

**Stale scene. Decided.** After a lost link, the device sometimes cannot say which scene is active. The scene that was active then shows STALE. Other scenes stay normal. A confirmed recall changes the scene to ACTIVE and removes STALE. A confirmed recall of a different scene also removes STALE. **Proposed**

## Attention

Attention is not a problem. It tells the operator that something important is in progress, for example a recorder that records. **Decided**

- Only the badge is green. The rest of the key keeps its normal look. The badge pulses: it exchanges green with dark text and black with green text. The word stays on. **Decided**
- The pulse is slower than the pulse of a problem. Only a red problem makes the full key pulse. Many operators with weak green vision see this green and the red as the same colour, so the shape and the speed of the pulse must tell them apart. **Decided**
- Always show the word. On other equipment, red often means "record" and green often means "preview". **Decided**
- Show it only while a reading from the device confirms it, not after a press. **Decided**
- It ends when the operation ends. The operator cannot acknowledge it. **Decided**
- Show it on the value key of the operation, for example RECORD with ROLLING, and on the page key on HOME that opens its page. On that page key, the word replaces VIEW. A press still opens the page. **Decided**
- If more than one operation on a page needs attention, the page key shows the word of the newest one. **Proposed**
- A problem always comes before attention. **Decided**
- A normal stop is not a problem, from this panel or from a different place. The green goes away and the key shows its normal value. Only a known failure is a problem, for example when the unit reports a fault or goes offline. STATUS then shows it as usual, with FAULT or OFFLINE. **Decided**
- Use it only for an operation that the operator must not forget. The active scene stays white. If many keys are green, the operator stops looking at them. **Decided**

## The STATUS tile

- With no problem, it shows STATUS OK. Do not show it before each unit answers.
- With a problem, the name is the unit and the badge is the problem. **Decided**
- OFFLINE, FAULT and NO REPLY are red. STANDBY and MUTED are yellow. **Decided** (NO REPLY on STATUS is **Proposed**)
- Problems that are not acknowledged come first. Then red comes before yellow. Then the newest comes first. An old problem must not hide a new one. **Proposed**
- Do not rotate problems that are not acknowledged. The text must not change while the operator reaches for the key. **Decided**
- When all the problems are acknowledged, rotate the most severe ones, two seconds each. **Decided**
- Show the number of all other problems as +1 or +2. **Proposed**
- Until the operator acknowledges it, a red problem pulses: the key and the badge exchange red and black. The words stay on, and part of the key is always red. **Decided** A yellow problem has a steady yellow fill. **Proposed**
- One press acknowledges one problem, the one on the key. **Proposed** That problem then shows as coloured text on black until it is gone. **Decided**
- If a problem ends before the operator acknowledges it, it keeps its look and the badge changes to CLEARED. A press removes it. Without this, a short fault at night leaves no sign. **Proposed**
- NO REPLY is different in one way: a press or a late confirmation removes it, because nothing stays wrong with the unit. **Proposed**
- A problem that goes away and comes back is new. The same problem on the same unit counts one time. If it comes back while the key shows CLEARED, the badge shows the problem again. **Proposed**

## Words

| Word | Meaning |
| --- | --- |
| ACTIVE | The device confirmed this scene. |
| STALE | This scene was active before the link dropped. The device cannot confirm it now. |
| NO DATA | The panel has no reading for this value. On STATUS, a unit has not answered since the start. |
| NO REPLY | One command, scene or level step had no confirmation in the time limit. |
| OFFLINE | A unit does not answer. |
| FAULT | A unit answers and reports a failure. |
| CLEARED | This unit had a problem. It ended before the operator acknowledged it. |
| ROLLING | The recorder confirms that it records. RECORDING is too long for a small key. |
| LIVE | The device confirms that a stream or a microphone is live. |
| ON, OFF | In a badge, the state of a value. A command shows TURN ON or TURN OFF. |
| TO HALL | The action of a scene that sends a source to an area. Use the name of your area. |
| RECALL | The action of a scene that sets many things, for example NIGHT. |
| SENDING | The panel sent a command and waits for the confirmation. |
| AGAIN | The key is armed. A second press does the action. |
| MAX, MIN | The level is at its limit. |
| STANDBY, MUTED | A unit operates, but it gives no output. |
| PLAN | The scheduled actions that change scenes. When PLAN is OFF, they do not run until a person turns it on. Do not use EVENT for it: an event is something that happened, for example a log entry. **Decided** |

Do not use ON or OFF as the badge of a scene. "OFF" above "ON" has no clear meaning. A scene shows ACTIVE.

## Profile: Stream Deck

- The name is 22% of the key height. A word of about 7 letters fits.
- The badge text is 19% of the key height, and the badge strip is 26%, so that NO REPLY fits. **Proposed**
- The corners are 14% of the key height, which is 10 px on a 72 px key. With 8 px, the corners ran off the edge of a real key. **Decided**
- There is no hover, focus or tooltip. Everything that the operator needs must be on the key.
- Give sizes as a part of the key height, not in pixels, because key sizes are different on each model.
- Larger decks get more keys, not more text on each key.
- On a deck with dials, a turn changes a level at once. A turn is a level step. A press on the dial follows the rule of its type. **Proposed**
- Use the dark token values. Companion cannot read `light-dark()`, so copy the flat values below. The kit will give them in a file later.

| Use | Token | Value |
| --- | --- | --- |
| Key background | `--bl-edge-hard` | `#000000` |
| Text on black, white frame and badge, level | `--bl-text` | `#ffffff` |
| Text on a coloured fill (not magenta) | `--bl-text-on-latch` | `#17191c` |
| Command and scene fill | `--bl-surface-control` | `#24272c` |
| Command and scene rim, SENDING badge | `--bl-latch` | `#a9b0ba` |
| Level track, unavailable text | `--bl-edge` | `#6b727c` |
| Unavailable rim, lower edge of a black value | `--bl-edge-light` | `#454b54` |
| Armed | `--bl-commit-fill` | `#facc15` |
| Warn | `--bl-status-warn` | `#facc15` |
| Red | `--bl-status-error` | `#ff7b7f` |
| Override | `--bl-status-override` | `#7ea2ff` |
| Attention | `--bl-confirm` | `#5ccf8f` |
| STALE and NO DATA | None yet | `#b02f90` |

The pulse of a problem changes each 0.8 seconds, and the pulse of attention each 1.6 seconds. If the controller has a slower clock, use 1 second and 2 seconds. **Proposed**

## Profile: web touch panel

- Use the same tiles, looks and words. Make each tile at least 44 px high.
- You can add one line of detail below a name of one line, for example "Lost 14:02". A Stream Deck key has no room for it.
- Each tile is a real button with a name and a state for screen readers. A value is not a button.
- For the two presses, use `js/guard.js`. In the CSS of your panel, give `[data-guard-armed]` the yellow fill in place of the white outline. **Decided**
- The keys are dark in the two themes, the same as on a deck. **Proposed**

## Direction: panels with fixed buttons

These panels have printed labels and lamps, and no text that changes.

- Keep the meaning of each colour. Do not use colour alone: use on, off and flash as the second cue.
- A lamp that is off must not be the only sign of a failure.
- Put the words for each state on a screen near the panel.
- Give the panel a lamp test, because a lamp can fail. A key panel with a screen in each key does not have one. **Decided**

## Open items

1. A device can answer and not do the command. NO REPLY is not exact for that. Find a word for it.
2. In one half of the pulse, the key is black with a red badge. An acknowledged key is black with a black badge. Test on a real deck that the operator can tell them apart from a chair.
3. An armed key and a STANDBY or MUTED unit are both yellow. Only the words separate them.
4. To an operator who cannot see red, OFFLINE looks duller than the yellow keys. The pulse changes brightness, not only colour. Test if that is sufficient. The tile sheet simulates seven types of colour blindness.
5. With no colour vision, the red and blue fills look the same. Only the words separate them.
6. The web kit still uses purple for "no data". Decide if it changes to magenta too, and add a token for magenta.
7. This spec names no reading distance. Measure from how far the operator reads the keys, and test the badge text there.
8. A link that drops and returns many times makes the key loud each time. It can need a hold time.
9. SENDING, NO REPLY and an acknowledgement are in one controller. An operator at a second panel does not see them.
10. On a coloured fill, the grey rim is hard to see. An armed scene and a blue value then look like the same type. Test if the position and the name are sufficient.
11. A command that must be quick, for example one that stops a live microphone, needs two presses, at least 0.4 seconds apart. Test if that is quick enough.
12. The shield is 22% of the key height, about 16 px on a 72 px key. Test on a real deck that the operator can see it from a chair.
13. The 5 seconds for OFFLINE is a first value. Test it on a real installation.
14. If the controller stops, a deck can keep its last picture, STATUS OK included. Test it. The panel can need a sign that it is alive.
15. `js/guard.js` also shows its own message and a time bar on an armed key. Test them together with the yellow fill and the AGAIN badge.
