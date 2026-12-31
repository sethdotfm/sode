[![DISCLOSURE: This was written by an LLM.](https://seth.fm/badges/written-by-ai.svg)](https://seth.fm/blog/ai-policy)

# Sode

[![CI](https://github.com/sethdotfm/sode/actions/workflows/ci.yml/badge.svg)](https://github.com/sethdotfm/sode/actions/workflows/ci.yml) [![rc](https://github.com/sethdotfm/sode/actions/workflows/rc.yml/badge.svg)](https://github.com/sethdotfm/sode/actions/workflows/rc.yml) [![Release](https://img.shields.io/github/v/release/sethdotfm/sode?include_prereleases)](https://github.com/sethdotfm/sode/releases) [![Go version](https://img.shields.io/github/go-mod/go-version/sethdotfm/sode)](go.mod) [![License](https://img.shields.io/github/license/sethdotfm/sode)](LICENSE)

**Version:** Beta 2.0.0

Sode is a web page for patching video routers that speak SW-P-08, built and tested on a Ross Ultrix. You type a source, a destination and levels, press Enter, and confirm with one key, from any browser on the network. It runs as one small container beside your router, and it needs no internet connection.

[![The Sode main page: the Source, Destination and Levels boxes, the Presets strip and History](web/manual/img/main.webp)](https://sethdotfm.github.io/sode/manual/take.html)

## What it does

- **Keyboard first.** Take, undo, presets and search each have a key. Phones get a layout of their own.
- **One or more routers.** With tie lines, Sode makes a route from one router to another.
- **History for everyone.** It shows each take, and also routes made on router panels. Undo restores what the router had before.
- **Presets** fire many routes in one Confirm. **Filter sets** limit what History shows.
- **Panels** are pages of buttons, or a crosspoint grid, for a touch screen or a wall.
- **Protects.** Sode refuses a take to a protected destination before it sends anything, and it can set Protects itself.
- **Users, PINs and Rights** are there when you want them. An Access preset sets them for an open or a locked room.
- **An API and MCP** let other apps and AI assistants read the router and, if you allow it, make takes.
- **A Communication Log** has every message to the router, and `/api/health` serves monitors such as Uptime Kuma.

## Quickstart

Save this as `compose.yaml`:

```yaml
services:
  sode:
    image: ghcr.io/sethdotfm/sode:2.0.0-rc.2
    restart: unless-stopped
    ports: ["8080:8080"]
    volumes: ["sode-data:/data"]
    environment:
      SODE_ROUTER: 10.0.0.50:8910   # your router's SW-P-08 host:port
      SODE_SETUP_CODE: ${SODE_SETUP_CODE:?Set SODE_SETUP_CODE}
      # SODE_ALLOWED_HOSTS: sode.example.com # optional: answer only these host names

volumes:
  sode-data:
```

Any browser on the network can open the setup wizard until setup is complete, so the wizard asks for a setup code first. Pick a code of your own. Make a file with the name `.env` beside `compose.yaml`, and type your code after the `=`:

```sh
SODE_SETUP_CODE=
```

With no code, Docker Compose stops and says "Set SODE_SETUP_CODE". Keep the file, since each `docker compose` command reads it.

```sh
docker compose up -d     # then open http://localhost:8080
```

The setup wizard opens in the browser. After the code, it asks for your user, the router and an Access preset. `SODE_*` variables such as `SODE_ROUTER` fill its fields.

`2.0.0-rc.2` is a release candidate, and it is the first published image with the setup wizard. `latest` is still Beta 1.4, which has no wizard.

All data is in the `sode-data` volume. You change settings in Sode, and a save applies immediately.

Sode serves plain HTTP. For HTTPS, put your own proxy in front (see [Behind a proxy](docs/reference.md#behind-a-proxy)). With HTTPS, a page that a device opened before also opens while Sode is down, and it connects when Sode comes back. Browsers do not allow that over plain HTTP on a LAN address.

## Try it without a router

A simulator comes with the source. It has 200 sources, 120 destinations and 17 levels. With Docker:

```sh
git clone https://github.com/sethdotfm/sode.git
cd sode
docker compose --env-file sim.env --profile sim up --build    # then open http://localhost:8080
```

`sim.env` sets the setup code `test`, which the wizard asks for.

With Go, in two terminals:

```sh
go run ./cmd/swp08sim                                # the simulator, on :8910
SODE_ROUTER=127.0.0.1:8910 go run ./cmd/sode         # Sode, on :8080
```

The Go commands have no setup wizard and keep changes in memory only.

## Documentation

Each Sode has the manual at `/manual/`, for example `http://localhost:8080/manual/`. It needs no internet connection. The links below go to [the same manual on the web](https://sethdotfm.github.io/sode/manual/). In a checkout, open `web/manual/index.html`.

| You want to | Read |
|---|---|
| Set up Sode | [First setup](https://sethdotfm.github.io/sode/manual/setup.html) |
| Take a route | [Take a route](https://sethdotfm.github.io/sode/manual/take.html), [Levels](https://sethdotfm.github.io/sode/manual/levels.html), [Keyboard](https://sethdotfm.github.io/sode/manual/keyboard.html) |
| Undo a take | [History and Undo](https://sethdotfm.github.io/sode/manual/history.html) |
| Save routes to fire again | [Presets](https://sethdotfm.github.io/sode/manual/presets.html) |
| Make a page of buttons or a grid | [Buttons panels](https://sethdotfm.github.io/sode/manual/buttons-panels.html), [Grid panels](https://sethdotfm.github.io/sode/manual/grid-panels.html) |
| Add people, PINs and limits | [Users and locks](https://sethdotfm.github.io/sode/manual/users.html) |
| Add a second router | [Routers and tie lines](https://sethdotfm.github.io/sode/manual/routers.html) |
| Find what is wrong | [Troubleshooting](https://sethdotfm.github.io/sode/manual/troubleshooting.html) |
| Look up a variable, a config key, a file or a key | [docs/reference.md](docs/reference.md) |
| Write an app that uses Sode | [docs/api.md](docs/api.md) |
| Connect an AI assistant | [docs/mcp.md](docs/mcp.md) |
| See what changed | [CHANGELOG.md](CHANGELOG.md) |

If no Administrator knows their PIN, see [No Administrator](docs/reference.md#no-administrator).

## Status and security

Sode is a beta. Read the AI disclosure below, and try Sode on a non-critical router first.

Sode is for a trusted network. Do not put it on the internet. [SECURITY.md](SECURITY.md) tells you what the locks guard, and how to report a problem in private.

## Development

```sh
go test -short ./...                                 # fast group; AGENTS.md "Test groups" lists the rest
go test ./...                                        # everything, Chrome checks included
node --test 'web/test/*.test.mjs'                    # browser-side tests
```

The web UI is embedded, so restart after frontend edits. The simulator reads `SIM_*` variables to act as a faulty router ([Simulator](docs/reference.md#simulator)). [AGENTS.md](AGENTS.md) has the rules of the code.

## Releasing

You cut releases by tag and promote them without a rebuild. Bump `Version` in `internal/app/version.go`, the `**Version:**` line above and the `## Beta <version>` heading in CHANGELOG.md, which `TestVersionNoted` checks. A PR with a user-visible change adds a fragment to `changelog.d/` instead of editing CHANGELOG.md. RELEASING.md has the rest.

## AI disclosure

Sode is written with AI assistance. Claude (Anthropic), through Claude Code, produces much of the code, tests and documentation. It works from issues and direction that the maintainer writes. The maintainer reviews it and tests it against a real router. Commits made this way carry a `Co-Authored-By: Claude` trailer. Treat Sode like any software that has not been audited. Read it, and try it on a non-critical router first.

## License

Public domain ([Unlicense](LICENSE)). The vendored Belay Lab UI kit is public domain too; its fonts and Lucide icons keep their own licenses in `web/vendor/belay-ui/fonts/` and `web/vendor/belay-ui/icons/`.
