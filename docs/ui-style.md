# Appman UI style guide

Use this document when adding or changing any user-facing output (CLI tables, TUI, prompts, status lines).

## Goals

1. **Scannable** — user finds name / status / action in under a second  
2. **Consistent** — same symbols, colours, and layout across commands  
3. **Calm** — no noise; errors only when something failed  
4. **Recoverable** — cancel always returns to a safe place (e.g. search list)

## Palette (always via `tui` package)

| Role | Function | Typical use |
|------|----------|-------------|
| Accent / headers | `tui.Blue` | `◆` titles, rules `─`, labels (`Query`, `source`) |
| Primary entity | `tui.Yellow` | App names, commands, user-typed values |
| Success / version | `tui.Green` | `✓`, versions, “enabled”, counts |
| Error | `tui.Red` | `✗`, “disabled”, failure text |
| Neutral body | default | Descriptions, origins, plain values |

Do **not** invent new colours or print raw ANSI.

## Symbols

| Symbol | Meaning |
|--------|---------|
| `◆` | Section / screen title |
| `→` | Current item or “continue” |
| `✓` | Success / installed / up to date |
| `✗` | Failure |
| `ℹ` | Hint / secondary info |
| `!` | Warning (non-fatal) |
| `·` | Separator inside a line of hints |
| `─` | Horizontal rule under titles |

## Layout patterns

### Screen header

```text
◆  <Title>  ·  <optional meta in green>
────────────────────────────────────────
```

### Compact table (default lists)

```text
  NAME           VERSION      SOURCE
────────────────────────────────────────
  bruno          v4.2.1       usebruno/bruno
```

- One **row per item** by default  
- Columns aligned with `tui.PadRight` / `tui.Truncate` (width = **terminal cells**, CJK-aware)  
- Optional details: blank line + indented block, or a separate `-v` mode  

### Verbose / card list (`-v`)

```text
  bruno  v4.2.1  usebruno/bruno
  Short one-line description…
  tag · tag · tag
```

- Blank line between cards  
- No multi-line paragraphs in lists  

### Status on the right (upgrade-style)

```text
  →  bruno                 v4.2.1           ✓  up to date
  →  photocraft            v0.6.0
  Downloading photocraft
  [i]: 100% […]
  →  photocraft            v0.6.0 → v0.7.0   ✓  updated
```

- Fast results: **one line**, status padded to the right  
- Long work: progress **below**, then a result line with status on the right  

### Footer / hints

```text
ℹ  Details: appman … -v   ·   Refresh: appman …
```

Commands in the hint are `tui.Yellow`.

### Interactive search TUI

- Left: list (name + optional `✓` if installed + category)  
- Right: preview panel (same width logic, wrap with `splitPreviewLines` / `tui.Truncate`)  
- Keys: **Enter** = install, **Esc** = quit, **↑/↓** = move  
- After install **or cancel**: always return to search (clear + re-render).  
  If the user cancelled, show a short notice and **Press Enter to return to search…**

## Width & wrapping

- Measure with `tui.VisibleWidth` (ANSI stripped, CJK = 2 cells)  
- Truncate with `tui.Truncate(s, maxCells)`  
- Never pad by `len([]rune)` or `len(string)` for layout  
- Preview/list columns must not exceed their allocated width — prevents terminal line wrap (“розрив рядків”)

## Errors & cancels

| Situation | Behaviour |
|-----------|-----------|
| Success | `✓` + short message |
| Soft cancel (No / Esc / Ctrl+C in prompt) | No red error; optional `ℹ Install cancelled`; return to previous UI |
| Real failure | `✗` + clear reason; do not dump stack traces |
| Logging | `logging` package only — never print debug lines to the user |

Map survey interrupt / abort to `exceptions.ErrInterrupt` / `ErrUserAborted` via `helpers.AskOne`.

## Prompts

- Prefer existing survey helpers (`helpers.AskOne`, `InteractiveSurvey`)  
- Confirmations: short question, default safe (usually No)  
- After leaving a full-screen TUI (raw mode), **restore** terminal, run prompts, then **MakeRaw** again if returning to TUI  

## Checklist for a new screen

1. Title with `◆` and blue rule  
2. Colours only from the table above  
3. Default view scannable in one glance; details behind `-v` or a side panel  
4. Width via `tui.VisibleWidth` / `PadRight` / `Truncate`  
5. Cancel path returns to a stable UI  
6. Footer with the next useful command(s)  
7. No logger output on stdout/stderr for normal flows  

## File map

| Area | Code |
|------|------|
| Colours, width | `tui/tui.go` |
| Tables | `tui/table.go` |
| Progress download | `tui/utils.go`, `tui/progressbar.go` |
| Search TUI | `search/search.go` |
| Lists / catalog CLI | `cli.go` |
| Upgrade rows | `appimage/utils.go` → `Upgrade` |
