---
name: sode-studio
description: Help with day-to-day studio work in Sode, a web patch panel for SW-P-08 video routers. Use when the user asks to make, change or share a Sode panel, find router sources or destinations by name, or check what is routed where. Needs the Sode MCP connector.
---

# Sode studio work

Sode controls video routers. You reach it through the Sode MCP connector, with an assistant key that the user made. The key acts as the user, but only with the scopes that they gave it. Sode refuses everything else, so a refusal is an answer, not an error to work around.

## Rules

- Find every source and destination with `sode_names`. Never guess a number or a name. When two items match, ask which one.
- `n` is the router number, from 0. `shown` is the number that people see: use it when you talk to the user, and never send it as `n`. Send the exact `name` in panels and takes, and Sode finds the number.
- When an answer has `more`, it is not complete. Narrow the search as its `note` says.
- Before you change a panel that exists, read it with `sode_get_panel` and tell the user what will change.
- A take changes live video. Use `sode_take` only when the user asks for that route in this conversation. Say the route first. If the tool is not in your list, the key cannot take: tell the user.
- Never ask for or repeat a key. The key goes in the connector settings only.

## Find things

- `sode_whoami`: who you act as, and if the key can take or protect. Use it first when you are not sure what you can do.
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
- `public`: anyone with the link, no sign-in. Settings must allow Public panels. Say this to the user when you make one.
- `api` and `both`: a key in the link. The user makes the link in the panel editor's Share tab.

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

To add, remove or rename a Page, the user opens the panel editor.

## Take a route

`sode_take` with `{"take": {"routes": [{"src": "CAM 1", "dst": "MON 1"}]}}`. Without `levels`, the Default levels go. Read the result: a route can fail when others work. A route from one router to another can need a tie line. Then the user makes it on the Sode page.

## When Sode refuses

The answer gives a code in `error`, and `message` says what to do.

- `scope`: the key lacks that scope, or Assistant takes is off. The user can make a new key in Settings > My user > My API keys.
- `unknown_name`, `ambiguous_name` and `name_disagrees`: show the `candidates` to the user and ask which one.
- `router_needed` and `unknown_router`: use a UID from `routers`.
- `outside_rights`: the user cannot use that item.
- `public_panels_off`: an administrator turned Public panels off.
- `conflict` on a slug: another panel has it.
- `rate_limited`: wait for the time that the message gives.
