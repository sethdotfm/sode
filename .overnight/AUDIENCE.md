# Who each screen is for (owner, 2026-12-30)

"A lot of information per tile. Good for an engineer, not old Sally. Design the parts of the UI for the groups that need them."

| Group | Screens | Shows | Does not show |
|---|---|---|---|
| **Producer.** Knows the show and not the router. Sally is here | live Buttons panels, Multiview, sign-in, the public panels list | one job on each screen, one sentence that says what to do, two lines of text on a button and one state word | numbers, levels, routers, IDs, icons or colors with no words, unless the panel builder adds them |
| **Operator.** Patches in a live show, fast, often with the keyboard | Home, Confirm, History, Grid panels, the phone | names and numbers, levels, what is on now, what will change, undo | setup, protocol data |
| **Builder.** Makes panels for others | panel editor, Presets, panels list | how the result will look to the producer, then the choices | protocol data |
| **Engineer.** Keeps it running | Settings, setup, Communication Log, status, API | all of it, in groups, with exact values | nothing is hidden, but the usual choice comes first |

- Each screen has one main group. A design is judged by that group's jobs.
- Detail for a different group is one step away and not on the first view. Never remove a safeguard or a failure to make a screen simple.
- A label comes before a color. Color can repeat what the words say.
- The panel builder can add detail that Sode has today, such as Show ID and artwork. The default is the simple one.

## Color that names something (owner, 2026-12-30)

- A bare color on a button or a tile never looks like a status of the kit: warn, error, info, override or no data. An engineer reads purple as "no data" and goes to look for the fault.
- Context decides. A numbered level swatch among its set explains itself, so the level colors stay as they are.
- Group with words and position first.
