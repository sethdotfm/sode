# Sode for AI assistants (MCP)

An AI app, such as Claude, can connect to Sode and work as you. MCP (Model Context Protocol) is the link between them. You make an assistant key, and the AI app uses it.

## What it can do

| Always, with a default key | Only with permission | Never |
|---|---|---|
| Find sources and destinations by name | Take routes, 50 at most in one request | Take a route that needs a tie line |
| Say what feeds a destination and where a source goes | | Take a preset, or undo a take |
| Read router status, presets and History | | Set or free Protects |
| Make panels, and change panels that you can change | | Delete panels, or add and remove Pages |
| Give you the link to a panel | | Change settings, users or keys |

**It never gets more than you have.** It has your Rights, and it cannot see what is hidden from you.

**"Never" means that Sode gives the assistant no tool for it.** The key itself also works on the [REST API](api.md), within its scopes. There it can delete your panels, for example. So keep it as safe as a password.

**To let it take routes**, do both of these:

1. An Administrator turns on Settings > Access > API > **Assistant takes**. It is off by default.
2. You tick **Takes, Undo, Redo and Retry** when you make the key. A key that you have already made cannot change.

**A panel can take, also when the assistant cannot.** An assistant can make a Public panel. Anyone with the link can then take on that panel, with no sign-in. To prevent this, an Administrator turns off Settings > Access > Panels > **Public panels allowed**.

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

For better results in Claude, also add the skill in [assistant/sode-studio](../assistant/sode-studio/SKILL.md).

## Good to know

- **Names must be clear.** When two items have the same name, the assistant asks you which one.
- **You can see what it did.** Its History entries and its API rows in the Communication Log have an **AI** badge.
- **To stop it**, press **Revoke** beside the key in My API keys. A change of your PIN also stops the key.

## If it does not work

| Problem | What to do |
|---|---|
| It cannot connect | Make sure that the key is an assistant key, is not revoked, and is newer than your last PIN change. |
| It says that it cannot take | Do both steps in "To let it take routes". |
| A panel link starts with `localhost` | Give the assistant the address that phones use to reach Sode. |
| It cannot make a Public panel | Ask an Administrator about **Public panels allowed**. |

For the tools and their arguments, see [MCP in docs/api.md](api.md#mcp).
