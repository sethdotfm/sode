# Sode for AI assistants (MCP)

An AI app, such as Claude, can connect to Sode and work as you. MCP (Model Context Protocol) is the link between them. You make an assistant key, and the AI app uses it.

## What it can do

| Always, with a default key | Only with permission, and it must ask you first | Never |
|---|---|---|
| Find sources and destinations by name | Take routes, 50 at most in one request | Set or free Protects |
| Say what feeds a destination and where a source goes | Take a route through tie lines, after it tells you all that will change downstream | Delete a panel, or its artwork, templates, Checkpoint sets, icons and keys |
| Read router status, presets and History | Take a preset | Change settings, users or keys |
| Make panels, and change panels that you can change | Undo a take | |
| Add, rename and remove the Pages of a panel | | |
| Give you the link to a panel | | |

**It never gets more than you have.** It has your Rights, and it cannot see what is hidden from you.

**"Never" is a rule in Sode, not only for the assistant.** The key cannot do these things on the [REST API](api.md) either. But there the key can do more than the tools, such as push a layout to other panels. With permission to take, it can also make a key for a panel, and that key can take. So keep it as safe as a password.

## How permission works

A take from the assistant needs all of these:

1. **Your Rights.** You can take that source to that destination. For tie lines, you also have the Use tie lines right.
2. **The key.** You ticked **Takes, Undo, Redo and Retry** when you made it. A key that you have already made cannot change.
3. **The switch.** An Administrator turned on Settings > Access > API > **Assistant takes**. It is off by default, and it applies to all assistant keys.

**This permission stands.** When all three are on, Sode does not ask you again for each take. To stop it, turn off the switch or revoke the key.

**The assistant must ask you first.** Sode tells it to say what will change, and then to wait for your yes. "Take CAM 1 to MON 1" is not yet that yes. If you tell the assistant that it need not ask, it can go on.

**Sode cannot check that it asked.** This is an instruction to the assistant, not a lock. Many AI apps can ask you before each tool call. Keep that on for `sode_take`, `sode_take_preset` and `sode_undo`.

**Tie lines have one more check.** It applies to a take, a preset and an Undo that change a tie line, also when the route is on one router. Sode first gives the assistant every destination that will change, and sends nothing. It goes only when the assistant sends that answer back, and only if nothing changed in between. When Sode cannot see all that will change, it says so. One case gets no warning: a destination that feeds only an Other route.

**A Public panel needs the same permission.** An assistant that cannot take makes only panels that people sign in to. You can then make the panel Public in the panel editor. With permission to take, the assistant can make a new Public panel itself. Anyone with the link can then take on that panel, with no sign-in. To prevent this, an Administrator turns off Settings > Access > Panels > **Public panels allowed**.

**The assistant cannot open a panel to more people.** On a panel that exists, it can keep or narrow who can open it. You make the panel Public, share it with more people, or widen its allowed networks in Sode. You also list it in the public directory and turn off Kiosk mode there.

## Install

### 1. Make a key

1. Open Settings > My user > **My API keys**.
2. Type a key name and your PIN, and tick **Assistant key**.
3. Press **Make key**. Sode shows the key one time.

### 2. Connect the AI app

**Claude Code on macOS or Linux.** Copy the command that Sode shows below the key, and paste it in a terminal. It waits for the key and shows nothing. Paste the key and press Enter. The command looks like this:

```
read -rs SODE_KEY && claude mcp add --transport http sode "https://<Sode address>/api/v1/mcp" --header "Authorization: Bearer $SODE_KEY"; unset SODE_KEY
```

**Windows, or a different AI app.** Put these in its connector settings:

- Type: HTTP
- Address: `https://<Sode address>/api/v1/mcp`
- Header: `Authorization: Bearer <key>`

The AI app must be able to reach Sode on your network, and it must let you set a header.

**Never put the key in a chat.**

### 3. Try it

Ask: "What can you do in Sode?" Then try:

- "What feeds MON 1?"
- "Where does CAM 3 go?"
- "Make a panel with CAM 1 to 4 above and MON 1 to 4 below."
- "On the director panel, swap CAM 1 and CAM 2."
- "Add a Page with the name Audio to the director panel."
- With permission: "Take CAM 1 to MON 1", then "Undo that."

For better results in Claude, also add the skill in [assistant/sode-studio](../assistant/sode-studio/SKILL.md).

## Good to know

- **Names must be clear.** When two items have the same name, the assistant asks you which one.
- **You can see what it did.** Its History entries and its API rows in the Communication Log have an **AI** badge.
- **To stop it**, press **Revoke** beside the key in My API keys. A change of your PIN also stops the key.

## If it does not work

| Problem | What to do |
|---|---|
| It cannot connect | Make sure that the key is an assistant key, is not revoked, and is newer than your last PIN change. |
| It says that it cannot take | Do all three steps in "How permission works". |
| A panel link starts with `localhost` | Give the assistant the address that phones use to reach Sode. |
| It cannot make a Public panel | For a panel that exists, make it Public in the panel editor. For a new one, do all three steps in "How permission works". If that does not work, ask an Administrator about **Public panels allowed**. |

For the tools and their arguments, see [MCP in docs/api.md](api.md#mcp).
