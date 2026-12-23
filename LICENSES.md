# Third-party licenses

This document lists open-source libraries used by **Appman**, with links, license types, and a short description of how each is used.

Appman itself is licensed under the **MIT License** — see [`LICENSE`](./LICENSE).  
Upstream project: [Zap](https://github.com/srevinsaju/zap) (also MIT).

Full license texts are in [`THIRD_PARTY_LICENSES.txt`](./THIRD_PARTY_LICENSES.txt). `make licenses` updates that file.

---

## Direct dependencies

| Library | Link | License | Description |
|---------|------|---------|-------------|
| **survey/v2** | [github.com/AlecAivazis/survey/v2](https://github.com/AlecAivazis/survey/v2) | MIT | Interactive CLI prompts (confirm, select, input) used during install, config wizard, and catalog prompts. |
| **xdg** | [github.com/adrg/xdg](https://github.com/adrg/xdg) | MIT | XDG Base Directory paths (`~/.config`, `~/.local/share`, etc.) for config and data layout. |
| **bitset** | [github.com/bits-and-blooms/bitset](https://github.com/bits-and-blooms/bitset) | BSD-3-Clause | Compact bit sets used by the search engine candidate filtering. |
| **jsonparser** | [github.com/buger/jsonparser](https://github.com/buger/jsonparser) | MIT | Fast JSON field extraction when parsing catalog / index payloads. |
| **color** | [github.com/fatih/color](https://github.com/fatih/color) | MIT | Colored terminal output for status, errors, and UI accents. |
| **mimetype** | [github.com/gabriel-vasile/mimetype](https://github.com/gabriel-vasile/mimetype) | MIT | Detect file MIME types (e.g. when handling local AppImage files). |
| **beeep** | [github.com/gen2brain/beeep](https://github.com/gen2brain/beeep) | BSD-2-Clause | Desktop notifications for the update daemon (`appmand`). |
| **go-github/v31** | [github.com/google/go-github](https://github.com/google/go-github) | BSD-3-Clause | Official GitHub API client for listing releases and assets. |
| **progressbar/v3** | [github.com/schollz/progressbar](https://github.com/schollz/progressbar) | MIT | Download progress bars during AppImage fetch. |
| **appimage-update** | [github.com/srevinsaju/appimage-update](https://github.com/srevinsaju/appimage-update) | MIT | AppImage delta / zsync-style updates when `.upd_info` is present. |
| **cli/v2** | [github.com/urfave/cli/v2](https://github.com/urfave/cli) | MIT | Command-line framework (commands, flags, help templates). |
| **msgpack/v5** | [github.com/vmihailenco/msgpack](https://github.com/vmihailenco/msgpack) | BSD-2-Clause | MessagePack encoding for the local search index cache. |
| **testify** | [github.com/stretchr/testify](https://github.com/stretchr/testify) | MIT | Test assertions, mocks, and suite support (test-only). |
| **goleak** | [go.uber.org/goleak](https://github.com/uber-go/goleak) | MIT | Goroutine leak detection for test suites (test-only). |
| **x/term** | [golang.org/x/term](https://pkg.go.dev/golang.org/x/term) | BSD-3-Clause | Terminal size, raw mode, and TTY helpers for interactive search UI. |
| **x/text** | [golang.org/x/text](https://pkg.go.dev/golang.org/x/text) | BSD-3-Clause | Unicode / text utilities (e.g. case folding, UTF-8 handling in search). |
| **x/sync** | [golang.org/x/sync](https://pkg.go.dev/golang.org/x/sync) | BSD-3-Clause | singleflight for deduplicating concurrent GitHub API requests. |
| **ini.v1** | [gopkg.in/ini.v1](https://github.com/go-ini/ini) | Apache-2.0 | INI parsing still used for **desktop entry** (`.desktop`) files, not main config. |

> **Note:** Main appman configuration is **JSON** (`~/.config/appman/config.json`). The `ini` package remains for FreeDesktop `.desktop` files.

---

## Indirect / transitive dependencies

| Library | Link | License | Description |
|---------|------|---------|-------------|
| **libzsync-go** | [github.com/AppImageCrafters/libzsync-go](https://github.com/AppImageCrafters/libzsync-go) | MIT | Zsync protocol implementation used via appimage-update. |
| **etree** | [github.com/beevik/etree](https://github.com/beevik/etree) | BSD-2-Clause | XML tree parsing (AppImage metadata / related tooling). |
| **go-md2man/v2** | [github.com/cpuguy83/go-md2man](https://github.com/cpuguy83/go-md2man) | MIT | Markdown → man page helper used by urfave/cli. |
| **fnmatch** | [github.com/danwakefield/fnmatch](https://github.com/danwakefield/fnmatch) | BSD-2-Clause | Filename pattern matching. |
| **rbuf** | [github.com/glycerine/rbuf](https://github.com/glycerine/rbuf) | MIT | Ring buffer used in zsync / update path. |
| **dbus/v5** | [github.com/godbus/dbus](https://github.com/godbus/dbus) | BSD-2-Clause | D-Bus client for Linux desktop notifications. |
| **go-querystring** | [github.com/google/go-querystring](https://github.com/google/go-querystring) | BSD-3-Clause | URL query encoding for go-github. |
| **go-shellquote** | [github.com/kballard/go-shellquote](https://github.com/kballard/go-shellquote) | MIT | Shell-safe string quoting (survey helpers). |
| **go-colorable** | [github.com/mattn/go-colorable](https://github.com/mattn/go-colorable) | MIT | Color output wrapper used by color and survey. |
| **go-isatty** | [github.com/mattn/go-isatty](https://github.com/mattn/go-isatty) | MIT | Detect whether stdout is a TTY. |
| **go-runewidth** | [github.com/mattn/go-runewidth](https://github.com/mattn/go-runewidth) | MIT | Rune display width for progress bars and TUI alignment. |
| **ansi** | [github.com/mgutz/ansi](https://github.com/mgutz/ansi) | MIT | ANSI color sequences. |
| **colorstring** | [github.com/mitchellh/colorstring](https://github.com/mitchellh/colorstring) | MIT | Colorized string helpers for progressbar. |
| **uniseg** | [github.com/rivo/uniseg](https://github.com/rivo/uniseg) | MIT | Unicode segmentation (width / grapheme clusters). |
| **blackfriday/v2** | [github.com/russross/blackfriday](https://github.com/russross/blackfriday) | BSD-2-Clause | Markdown parser used by go-md2man. |
| **tagparser/v2** | [github.com/vmihailenco/tagparser](https://github.com/vmihailenco/tagparser) | BSD-2-Clause | Struct tag parsing for msgpack. |
| **smetrics** | [github.com/xrash/smetrics](https://github.com/xrash/smetrics) | MIT | String metrics / distance helpers (cli completion related). |
| **x/crypto** | [golang.org/x/crypto](https://pkg.go.dev/golang.org/x/crypto) | BSD-3-Clause | Crypto helpers pulled by the Go module graph. |
| **x/crypto/openpgp** | [golang.org/x/crypto/openpgp](https://pkg.go.dev/golang.org/x/crypto/openpgp) | BSD-3-Clause | Deprecated OpenPGP package, imported by go-github. |
| **x/net** | [golang.org/x/net](https://pkg.go.dev/golang.org/x/net) | BSD-3-Clause | Network extensions used transitively. |
| **x/sys** | [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) | BSD-3-Clause | Low-level OS syscalls (terminal, files). |

---

## Third-party data

| Component | Origin | License | Notes |
|-----------|--------|---------|-------|
| **AppImage catalog data** | [appimage.github.io](https://appimage.github.io) / mirror | Community catalog | Runtime data, not linked as a library; respect upstream catalog terms when mirroring. |

---

## License compatibility (summary)

| License | Count (approx.) | Compatibility with Appman MIT |
|---------|-----------------|-------------------------------|
| MIT | Majority | Fully compatible |
| BSD-2-Clause / BSD-3-Clause | Several | Fully compatible |
| Apache-2.0 (`ini`) | 1 | Compatible (attribution) |

When you ship a binary, include `LICENSE` and `THIRD_PARTY_LICENSES.txt`. `build.sh` and `make release` copy both to `dist/`.

---

## How licenses were determined

- Source: the license file inside each module, at the version in `go.mod`.
- `scripts/licenses.sh` fails when a linked module has no license file. Do not add such a dependency.

*Last reviewed: 2026-12-23*
