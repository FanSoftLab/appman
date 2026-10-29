# Audience and Task Analysis

## Primary Audience

### Linux Desktop Users
- **Knowledge level**: Comfortable with terminal, basic Linux commands
- **Goals**: Install, update, manage AppImage applications
- **Tasks**: Install apps, update apps, search catalog, backup/restore
- **Pain points**: Dependency hell, manual AppImage management, no auto-updates

### Developers / CI/CD Engineers
- **Knowledge level**: Advanced terminal, scripting, automation
- **Goals**: Reproducible environments, CI/CD integration, version pinning
- **Tasks**: Scripted installs, export/import manifests, specific versions
- **Pain points**: Flaky installs, no version locking, manual catalog management

### System Administrators
- **Knowledge level**: Expert Linux, systemd, package management
- **Goals**: Deploy appman, manage fleets, configure defaults
- **Tasks**: System-wide install, daemon deployment, custom catalogs
- **Pain points**: No system package, configuration distribution, updates

## Secondary Audience

### Contributors
- **Knowledge level**: Go, CLI development, AppImage ecosystem
- **Goals**: Fix bugs, add features, improve docs
- **Tasks**: Build, test, debug, submit PRs

### AppImage Publishers
- **Knowledge level**: AppImage creation, GitHub Releases, catalog submission
- **Goals**: Get apps into appman catalog, understand metadata requirements
- **Tasks**: Submit to catalog, test install, verify updates

## User Tasks (Prioritized)

### Tier 1: Core Daily Tasks
| Task | Frequency | Risk if Wrong | Audience |
|------|-----------|---------------|----------|
| Install AppImage from catalog | High | Low (reversible) | All |
| Install AppImage from GitHub | High | Low | All |
| Update single app | High | Medium (data loss if broken) | All |
| Update all apps (upgrade) | Medium | Medium | All |
| Search catalog interactively | High | Low | Desktop users |
| List installed apps | High | Low | All |

### Tier 2: Configuration & Management
| Task | Frequency | Risk if Wrong | Audience |
|------|-----------|---------------|----------|
| Initial configuration | Once | Low | All |
| Change config values | Low | Medium | All |
| Enable/disable catalogs | Low | Low | Desktop users |
| Manage personal catalog | Medium | Low | Desktop users |
| Add remote catalog | Low | Low | Power users |
| Set up daemon | Once | Medium | Admins, power users |

### Tier 3: Advanced / Recovery
| Task | Frequency | Risk if Wrong | Audience |
|------|-----------|---------------|----------|
| Export installed apps | Low | Low | Developers, admins |
| Import apps (restore/migrate) | Low | High (can break env) | Developers, admins |
| Repair broken metadata | Low | Medium | All |
| Troubleshoot failed install/update | Rare | High | All |
| Build from source | Rare | Low | Contributors |
| Cross-compile for other arch | Rare | Low | Developers |

### Tier 4: Administrative
| Task | Frequency | Risk if Wrong | Audience |
|------|-----------|---------------|----------|
| System-wide installation | Once | High (needs sudo) | Admins |
| Uninstall appman | Rare | Medium | All |
| Custom catalog mirror | Rare | Low | Admins, orgs |

## Information Needs by Task

### Install AppImage
- Prerequisites: FUSE, xdg-utils, systemd (for daemon)
- Source options: catalog, GitHub, URL, local file
- Version selection: latest, specific, pinned
- Integration options: yes, no, ask
- What gets created: AppImage, symlink, desktop entry, icon
- Verification: run app, check version
- Recovery: remove and retry, repair metadata

### Update AppImage
- Prerequisites: app installed, network access
- Strategies: zsync (AppImageUpdate), GitHub, catalog
- Flags: force, pre-release, no-au, force-remove
- Safety: old binary kept until new verified
- Verification: version changed, app runs
- Recovery: reinstall from catalog/GitHub

### Search Catalog
- Modes: interactive (TUI), non-interactive (query)
- Filters: category, installed status
- Actions: install from results, view details
- Navigation: Enter=install, Esc=quit, arrows=move

### Export/Import
- Export: all apps, JSON manifest, stdout or file
- Import modes: pinned versions (default), latest (--latest)
- Behavior: skip existing unless --reinstall
- Verification: count installed/skipped/failed

### Daemon
- Install: systemd user service + timer
- Run manually: foreground sync once
- Logs: journalctl
- Status: systemctl --user status

## Documentation Delivery Format

| Audience | Preferred Format | Access Method |
|----------|------------------|---------------|
| Desktop users | Web (GitHub Pages), CLI --help | Browser, terminal |
| Developers | Markdown (repo), CLI --help | Editor, terminal |
| Admins | Markdown, man pages (future) | Editor, terminal |
| Contributors | Markdown (repo), code comments | Editor, IDE |

## Assumptions

1. Users have basic terminal literacy (cd, ls, PATH concept)
2. Users understand what an AppImage is (or can follow link)
3. Linux with glibc, FUSE, systemd (standard desktop distros)
4. Internet access for catalog/GitHub (offline not supported)
5. No Windows/macOS support (Linux only)

## Out of Scope

- AppImage creation/publishing
- Kernel/module troubleshooting
- Desktop environment specific issues (beyond xdg-utils)
- GUI frontend (CLI only)