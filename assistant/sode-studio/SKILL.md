---
name: sode-studio
description: Help with day-to-day studio work in Sode, a web patch panel for SW-P-08 video routers. Use when the user asks to make, change or share a Sode panel, find router sources or destinations by name, check what is routed where, or take a route or a preset. Needs the Sode MCP connector.
---

# Sode studio work

Sode controls video routers. You reach it through the Sode MCP connector, with an assistant key that the user made. The key acts as the user, but only with the scopes that they gave it. Sode refuses everything else, so a refusal is an answer, not an error to work around.

## Rules

- Find every source and destination with `sode_names`. Never guess a number or a name. When two items match, ask which one.
- `n` is the router number, from 0. `shown` is the number that people see: use it when you talk to the user, and never send it as `n`. Send the exact `name` in panels and takes, and Sode finds the number.
- When an answer has `more`, it is not complete. Narrow the search as its `note` says.
- Before you change a panel that exists, read it with `sode_get_panel` and tell the user what will change.
- `sode_take`, `sode_take_preset` and `sode_undo` change live video. Ask first, each time: read "Take, preset and Undo" below. If a tool is not in your list, the key cannot do it: tell the user.
- You can never set or free Protects, delete a panel or change settings. A person does that in Sode. Do not look for a way around it.
- Never ask for or repeat a key. The key goes in the connector settings only.

## Find things

- `sode_whoami`: who you act as, and if the key can take. Use it first when you are not sure what you can do.
- `sode_routers` and `sode_status`: the routers and their links.
- `sode_names`: send words from the name in `find`, such as `MON A00`. It searches every router. `kind` can be `source` or `destination`.
- `sode_tally`: send `dst` to see what feeds a destination, or `src` to see where a source goes. When you name a level to the user, use its `label`. When you send a level to a tool, use its `level`.
- `sode_history`: who changed what, newest first. To see older entries, send `before`.
- `sode_presets`: the presets that the user can see.
- `sode_list_panels`: the panels that the user can use.

## Make a panel

A Buttons panel is a grid of cells. Rows (`r`) and columns (`c`) start at 1. A cell is a Source, Destination or Preset, and a Source or Destination has the exact `name` from `sode_names`. When the name is on two routers, send `router` too (the UID from `sode_routers`).

On the panel page, a press on a Destination cell views it. Then a press on a Source cell routes that source to it. With `settings.mode` `instant` the press routes at once with no confirm. With `take` the user presses a Take cell.

`acts` sets who can open the panel:

- `session`: people sign in.
- `public`: anyone with the link, no sign-in. Settings must allow Public panels. Say this to the user when you make one. It needs the `take` scope in use, because anyone with the link can take.
- `api` and `both`: a key in the link. The user makes the link in the panel editor's Share tab. They need the `take` scope in use too.

You choose `acts` when you make the panel. After that you can only keep or narrow who can open it. A person makes a panel Public, shares it with more people, lists it in the public directory, turns off Kiosk mode or widens its allowed networks.

Without that scope, make the panel with `session`. Then tell the user that a person can make it Public in the panel editor.

A slug is a short name for the link, lower case letters, digits and hyphens, for example `director`. It must be unique.

Example. The user asks: "Make a 4x2 panel with the four cameras on top and the four DSMs on the bottom, no confirmation, public, slug director."

1. `sode_names` with `find` `CAM` and `kind` `source`, then with `find` `DSM` and `kind` `destination`.
2. `sode_create_panel` with this `panel`:

```json
{"name": "Director", "slug": "director", "acts": "public", "rows": 2, "cols": 4,
 "settings": {"mode": "instant"},
 "pages": [{"name": "Main", "cells": [
   {"r": 1, "c": 1, "kind": "source", "name": "CAM 1"},
   {"r": 2, "c": 1, "kind": "destination", "name": "DSM 1"}
 ]}]}
```

   Put all eight cells in, one for each item.
3. `sode_panel_link` with `panel` `director`. If the link starts with `http://localhost` or `127.0.0.1`, ask the user for the address that phones use and send it as `base`.
4. Give the user the link, and say that anyone with it can route those four destinations with one press.

## Change a panel

Read it with `sode_get_panel`. Then send only what changes with `sode_update_panel`. The rest of the panel stays as it is.

- `set` changes the name, slug, `acts`, `rows`, `cols`, `share` and `settings`.
- `cells` changes squares. Give `page` (1 when left out), `r` and `c`, and what the square must hold. A square with only `r` and `c` becomes empty.

Example. The user asks to swap the first two cameras:

```json
{"panel": "director", "cells": [
  {"r": 1, "c": 1, "kind": "source", "name": "CAM 2"},
  {"r": 1, "c": 2, "kind": "source", "name": "CAM 1"}
]}
```

`pages` adds, renames and removes Pages:

```json
{"panel": "director", "pages": {
  "add": [{"name": "Audio"}],
  "rename": [{"page": 1, "name": "Main"}],
  "remove": [{"page": 2, "name": "Old"}]
}, "cells": [{"page": 4, "r": 1, "c": 1, "kind": "goToPage", "toPage": 1}]}
```

- Every Page number in one call is the number from before the call. In this example the panel had 3 Pages, so the added Page is 4. The answer has the new numbers in `pageList`.
- Before you remove a Page, read it, tell the user which cells go with it, and wait for a yes. `remove` needs the name that the Page has now.
- A Go to Page cell of a removed Page does nothing. The answer lists these cells in `goToPageWithNoPage`: offer to change them.

## Take, preset and Undo

Before each of these calls:

1. Read what is there now with `sode_tally`. When it has `feedsTieLines`, everything downstream changes too: read "Tie lines" below. For a preset, read its routes with `sode_presets`. For an Undo, read the entry with `sode_history`.
2. Tell the user exactly what will change: the source, the destination, the levels and what is on the destination now.
3. Wait for the yes. A request to take is not yet that yes. If the user told you that you need not ask, go on.

Sode cannot check that you asked. The user trusts you to do it.

- `sode_take` with `{"take": {"routes": [{"src": "CAM 1", "dst": "MON 1"}]}}`. Without `levels`, the Default levels go.
- `sode_take_preset` with the exact `name`.
- `sode_undo` with `entry`, the id from `sode_history` or from the answer of a take. The destination gets back what it had before that entry.

Read the result: a route can fail when others work. Do not send it again unless the user asks.

### Tie lines

A route from one router to another goes through tie lines. A route on one router can also feed a tie line, when `sode_tally` shows `feedsTieLines` for its destination. Both can change other destinations downstream, so both need two calls.

1. Call `sode_take` with the routes only. Nothing goes. The answer has the `paths` of each route.
2. Tell the user, for each path, every destination in `affected` with what it has now and what it will get. Also tell all of `unknown`. Never say that nothing else changes when `unknown` has something.
3. When the paths have `tie_lines`, let the user choose one, also when there is only one. Wait for the yes.
4. Send all the routes again. Add `seen` of the chosen path to each route in the answer, and its `tie_lines` when it has them. Copy them exactly.

For a preset or an Undo that changes a tie line, the first call gives the same effects and one `seen`. After the yes, call again with `seen` and the same `name` or `entry`.

When Sode answers `tie_line_changed`, something changed in between. Explain the new effects and ask again. Never send the new `seen` without a new yes, unless the user told you that you need not ask.

When the summary says that no destination uses the tie line now, tell the user that too. The take still needs the yes and the second call.

## When Sode refuses

The answer gives a code in `error`, and `message` says what to do.

- `scope`: the key lacks that scope, or Assistant takes is off. For a panel, use `acts` `session`. The user can make a new key in Settings > My user > My API keys.
- `unknown_name`, `ambiguous_name` and `name_disagrees`: show the `candidates` to the user and ask which one.
- `router_needed` and `unknown_router`: use a UID from `routers`.
- `outside_rights`: the user cannot use that item.
- `public_panels_off`: an administrator turned Public panels off.
- `conflict` on a slug: another panel has it.
- `tie_confirm_needed` and `tie_line_changed`: read "Tie lines" above.
- `no_path` and `tie_lines_off`: the route cannot go. The message says why. Tell the user.
- `too_many_effects`: send fewer routes, so that the user can read all that will change.
- `nothing_to_do`: the entry has nothing to undo.
- `rate_limited`: wait for the time that the message gives.
