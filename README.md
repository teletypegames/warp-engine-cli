# warp-engine-cli

`warp-engine`, the command line of a [WarpEngine](https://wiki.teletypegames.org/engines/warp-engine)
server (WarpEngine 6, Admin API v2). It drives the whole Admin API from a terminal or a script: the catalog
(softwares with their named tags, releases, files, images, links, announced forks), its vocabulary, CI repositories, the
artifact store, runtimes, downloads, feeds, sync with other engines, application
tokens and the providers of WarpEngine Local. Every list pages or reads
everything, every command prints a table or, with `-o json`, JSON.

It also releases what the CI cannot build — `warp-engine release upload` and
`release publish` send the macOS packages of a game with an application token
(`WARP_SERVER`, `WARP_TOKEN`), which the `mac-release` target of the WarpEngine
templates runs — and checks a project's Makefile against the templates' shared
contract (`warp-engine check makefile`). `warp-engine server` shows what an
engine says about itself and its public feeds, from the catalog descriptor of
WECP api 8 or 9.

## Install

macOS and Linux:

```sh
curl -fsSL https://git.teletypegames.org/engines/warp-engine-cli/raw/branch/master/install.sh | sh
```

Windows (PowerShell):

```powershell
irm https://git.teletypegames.org/engines/warp-engine-cli/raw/branch/master/install.ps1 | iex
```

The installer downloads the latest release binary for your system, checks it
against `SHA256SUMS` and puts it in `~/.local/bin` (Windows:
`%LOCALAPPDATA%\Programs\warp-engine`, added to your PATH). `VERSION=v1.0.0`
picks a release, `INSTALL_DIR=…` another directory. With Go installed:
`go install git.teletypegames.org/engines/warp-engine-cli/cmd/warp-engine@latest`.

Then sign in — to a server, or without a URL to WarpEngine Local on this machine:

```sh
warp-engine login https://games.example.org
warp-engine software list
```

**Documentation:** <https://wiki.teletypegames.org/godoc/warp-engine-cli/latest/cmd/warp-engine/>
— the manual (every command, profiles, output, exit codes) and the package
reference, built from the package comments on every release tag.

## License

MIT — see [`LICENSE.md`](LICENSE.md). Copyright © 2026 Teletype Games.
