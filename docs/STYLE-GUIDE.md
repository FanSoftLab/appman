# Style Guide (ASD-STE100 Adapted)

## Purpose
Project-specific rules for clear, consistent technical language. Based on ASD-STE100 principles, adapted for software documentation, CLI help, error messages, and code comments.

## Scope
Applies to:
- User documentation (docs/, README.md)
- CLI command descriptions and help text (main.go)
- Error messages and UI strings (cli.go, exceptions/errors.go)
- Code comments for exported APIs
- Example tests

Does NOT apply to:
- Internal code logic
- Variable/function names (follow Go conventions)
- Wire formats, JSON schemas, config keys (compatibility)

---

## Sentence Structure

### Length Limits
| Type | Max Words | Example |
|------|-----------|---------|
| Procedural (instructions) | 20 | "Run `appman install firefox` to install Firefox." |
| Descriptive (concepts, reference) | 25 | "The official catalog contains thousands of applications from the community index." |
| Error messages | 15 | "Cannot install firefox: no release found for your architecture." |

### One Main Idea Per Sentence
- Split compound sentences
- Use lists for multiple conditions/actions

**Before:** "Appman downloads the AppImage, extracts the icon, creates a desktop entry, and makes a symlink so you can run the app by name."

**After:** "Appman downloads the AppImage. It extracts the icon. It creates a desktop entry. It makes a symlink in ~/.local/bin."

### Paragraphs
- Maximum 6 sentences per paragraph
- One topic per paragraph

---

## Voice and Mood

### Procedures: Imperative Mood
Start with the verb. Address the user directly.

| Avoid | Use |
|-------|-----|
| "You should run..." | "Run..." |
| "The user must execute..." | "Execute..." |
| "It is recommended to..." | "Use..." |
| "To install, you can run..." | "Run..." |

### Descriptions: Active Voice
Prefer active. Use passive only when actor is unknown/irrelevant.

| Avoid | Use |
|-------|-----|
| "The AppImage is downloaded by appman" | "Appman downloads the AppImage" |
| "Updates are checked by the daemon" | "The daemon checks for updates" |
| "The file will be created" | "Appman creates the file" |

### Error Messages: State What Failed
| Avoid | Use |
|-------|-----|
| "An error occurred" | "Cannot download AppImage: network timeout" |
| "Failed to install" | "Cannot install firefox: permission denied on ~/.local/bin" |

---

## Terminology

### One Concept, One Term
Enforce terms from `TERMINOLOGY.md`. Never vary for variety.

| Concept | Use Only | Never Use |
|---------|----------|-----------|
| Package manager | appman | app-manager, AppMan |
| Application bundle | AppImage | appimage, app-image |
| Installed unit | application | app, package |
| Metadata source | catalog | index, registry, repo |
| Replace with newer | update | upgrade (single), refresh |
| Replace all | upgrade | update all, bulk update |
| Delete completely | remove | uninstall, delete, purge |
| Unique identifier | executable name | app name, binary name, command |

### Forbidden Words (Vague/Unverifiable)
| Word | Replace With |
|------|--------------|
| appropriate | specific value or "correct" |
| as needed | "when [condition]" |
| some time | specific duration or "after [event]" |
| proper | "correct" or specific requirement |
| sufficient | specific threshold |
| reasonable | measurable criterion |
| robust | "handles [specific condition]" |
| seamless | "without [specific interruption]" |
| intuitive | "follows [pattern/convention]" |
| easy/simple | "requires [N] steps" or omit |

### Noun Clusters
Maximum 3 words. Prefer prepositional phrases.

| Avoid | Use |
|-------|-----|
| AppImage catalog index file | index file for the AppImage catalog |
| GitHub release asset download URL | download URL for the GitHub release asset |
| configuration file path resolution | resolution of the configuration file path |

---

## Procedures (Task Topics)

### Structure
```
## Task Title

**Goal:** One sentence — what the user achieves.

**Prerequisites:**
- Item 1
- Item 2

**Procedure:**
1. First action. Expected result.
2. Second action. Expected result.
3. ...

**Verification:**
- How to confirm success.

**Troubleshooting:**
- Common failure: symptom → cause → fix.
```

### Step Format
- One main action per step
- Include interface element, command, parameter, or file
- Show expected result when helpful
- Use conditional branches explicitly: "If X, do Y. Otherwise, do Z."

### Example
```
## Install an AppImage from the Catalog

**Goal:** Install Firefox from the official catalog with desktop integration.

**Prerequisites:**
- appman installed and on PATH
- FUSE library installed (libfuse2 or libfuse3)
- Internet access

**Procedure:**
1. Run `appman install firefox`.
   Appman prompts for version selection.
2. Select a version from the list.
   Appman downloads the AppImage and shows progress.
3. When prompted, choose whether to integrate.
   Appman creates the symlink, desktop entry, and icon.

**Verification:**
- Run `firefox --version` and confirm output matches selected version.
- Run `appman list` and confirm firefox appears.

**Troubleshooting:**
- If download fails: check network, try `appman install firefox --select-first --silent`.
- If integration fails: run `appman install --from ~/.local/share/appman/v2/firefox/firefox.AppImage firefox`.
```

---

## Reference Topics

### Command Reference
| Element | Format |
|---------|--------|
| Command | `appman <command> [flags] [args]` |
| Flags table | Flag | Alias | Description |
| Examples | Code blocks with `$` prompt |
| Each flag | Purpose, values, default |

### Configuration Reference
| Element | Format |
|---------|--------|
| Setting name | Exact key from code |
| Default | Value or "none" |
| Values | List or pattern |
| Description | One sentence |

---

## Error Messages

### Template
```
Cannot <action> <object>: <specific reason>.
<Actionable next step if user can act>.
```

### Examples
| Situation | Message |
|-----------|---------|
| Network timeout | "Cannot fetch catalog: connection timeout. Check network and try again." |
| Missing flag | "Cannot install: --github requires --from owner/repo. Run `appman install --help`." |
| Not installed | "Cannot update firefox: not installed. Run `appman install firefox` first." |
| Permission denied | "Cannot create symlink: permission denied on ~/.local/bin. Run with sudo or check PATH." |
| No releases | "Cannot install firefox: no releases found for your architecture. Try `--no-filter`." |

### Sentinel Errors (exceptions/errors.go)
- Use exact error text from code
- Keep under 15 words
- No punctuation at end (Go convention)

---

## UI Strings (cli.go, tui/)

### Patterns
| Type | Pattern | Example |
|------|---------|---------|
| Section header | `◆  Title` | `◆  Installed AppImages` |
| Success | `✓  message` | `✓  Installed firefox v120.0` |
| Error | `✗  message` | `✗  Cannot install: network error` |
| Warning | `!  message` | `!  Desktop integration skipped` |
| Info | `ℹ  message` | `ℹ  Run 'appman update firefox' to update` |
| Prompt | `?  question [y/N]` | `?  Integrate firefox? [y/N]` |

### Progress/Status Lines
- Right-align status
- One line per item during fast operations
- Progress bar below for long operations

---

## Code Comments (Exported APIs)

### Godoc Format
```go
// PackageName provides brief purpose.
//
// Detailed explanation if needed.
//
// Example:
//
//	code example
```

### Function Comments
```go
// FunctionName does X, returning Y.
//
// Parameters:
//   - param: description
//
// Returns:
//   - result: description
//   - error: when X fails
//
// Side effects:
//   - writes to file
//   - calls network
```

### Rules
- Do not restate code
- Explain why, not what
- Document non-obvious: invariants, side effects, workarounds, constraints
- Keep synchronized with implementation

---

## Formatting Conventions

### Commands and Code
- Inline: backticks `` `appman install` ``
- Blocks: fenced with language ```bash
- Prompts: `$ ` for user, `# ` for root

### File Paths
- Absolute: `/home/user/.config/appman/config.json`
- With tilde: `~/.config/appman/config.json`
- In code: backticks

### Placeholders
- Angle brackets: `<appname>`, `<owner>/<repo>`
- Describe in text: "Replace `<appname>` with the application name."

### Keys and Values
- Config keys: `mirror`, `localstore` (monospace)
- Enum values: `yes`, `no`, `ask` (monospace)
- Environment variables: `APPMAN_CONFIG_DIR` (monospace, uppercase)

---

## Numbers and Units

- Spell out one to nine; digits for 10+
- Always space between number and unit: `2 GB`, `30 s`, `5 m`
- Use SI units: KB, MB, GB (not Kb, Mb, Gb)
- Time: `5 s`, `30 m`, `2 h`, `1 d`

---

## Cross-References

### Internal
- Link to topic file: `[Install AppImages](install-appimages.md)`
- Link to section: `[Prerequisites](#prerequisites)`
- Link to command: [`appman install`](../reference/commands.md#install)

### External
- Use descriptive text: `[AppImage specification](https://docs.appimage.org/)`
- Not: `[click here]`, `[link]`

---

## Validation Checklist

Before committing documentation changes:

- [ ] All sentences ≤20 words (procedural) or ≤25 words (descriptive)
- [ ] All paragraphs ≤6 sentences
- [ ] No forbidden words used
- [ ] Terminology matches TERMINOLOGY.md
- [ ] Procedures have prerequisites, numbered steps, verification
- [ ] Error messages follow template
- [ ] UI strings use standard symbols/colors
- [ ] Code examples tested and current
- [ ] Cross-references resolve
- [ ] No passive voice in procedures
- [ ] No noun clusters >3 words

---

## Tooling

### Recommended Linter
Add `vale` with custom styles:
```yaml
# .vale.ini
StylesPath = .vale
MinAlertLevel = warning

[formats]
md = markdown
go = go

[*]
BasedOnStyles = write-good, joblint
```

### Custom Rules (to implement)
- Sentence length check
- Forbidden word check
- Terminology enforcement (TERMINOLOGY.md)
- Passive voice detection in procedures

---

## Change Process

1. Propose terminology change in TERMINOLOGY.md (PR)
2. Update STYLE-GUIDE.md if new rule needed
3. Apply to all affected files in same PR
4. Run validation checklist
5. Update style guide version in header

---

## Version
1.0 — Initial version aligned with ASD-STE100 Issue 9 principles