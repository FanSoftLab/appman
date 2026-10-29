# Installation

## Automated Installation (Recommended)

### User Install
Installs to `~/.local/bin` (ensure it is on your `PATH`).

```bash
curl -fsSL https://raw.githubusercontent.com/nikolya/appman/main/install.sh | bash
```

### System-Wide Install
Installs to `/usr/local/bin` (requires write access).

```bash
curl -fsSL https://raw.githubusercontent.com/nikolya/appman/main/install.sh | sudo bash -s -- --prefix /usr/local
```

### Options
Pass options after `-s --`:

```bash
# Install specific binary from URL or path
curl -fsSL https://raw.githubusercontent.com/nikolya/appman/main/install.sh | bash -s -- --from https://github.com/nikolya/appman/releases/download/continuous/appman-amd64

# Non-interactive (no prompts)
curl -fsSL https://raw.githubusercontent.com/nikolya/appman/main/install.sh | bash -s -- -y
```

> **Security:** Always review scripts before piping to a shell. Download first:
> ```bash
> curl -fsSL -o /tmp/appman-install.sh https://raw.githubusercontent.com/nikolya/appman/main/install.sh
> less /tmp/appman-install.sh
> bash /tmp/appman-install.sh
> ```

## Manual Installation

### System-Wide (requires sudo)
```bash
sudo wget https://github.com/nikolya/appman/releases/download/continuous/appman-amd64 -O /usr/local/bin/appman
sudo chmod +x /usr/local/bin/appman
appman --help
```

### Local (requires `~/.local/bin` on PATH)
```bash
mkdir -p ~/.local/bin
wget https://github.com/nikolya/appman/releases/download/continuous/appman-amd64 -O ~/.local/bin/appman
chmod +x ~/.local/bin/appman
appman --help
```

> **Note:** Replace `amd64` with your architecture. Supported: `amd64`, `arm64`, `386`, `arm`. See [releases](https://github.com/nikolya/appman/releases/tag/v2-continuous).

## From Source

### Prerequisites
- Go 1.22+
- GCC (for CGO dependencies)

### Build
```bash
git clone https://github.com/nikolya/appman.git
cd appman
go build -o appman .
./appman --help
```

### Install Locally
```bash
make install
```

## Uninstall

### Remove Binary Only
```bash
curl -fsSL https://raw.githubusercontent.com/nikolya/appman/main/uninstall.sh | bash
```

### Also Remove Configuration
```bash
curl -fsSL https://raw.githubusercontent.com/nikolya/appman/main/uninstall.sh | bash -s -- -y --purge-config
```

### Full Purge (config + AppImage data)
```bash
curl -fsSL https://raw.githubusercontent.com/nikolya/appman/main/uninstall.sh | bash -s -- -y --purge-all
```

## Verify Installation
```bash
appman --version
# Output: appman Build:vX.Y.Z 2026-XX-XXTHH:MM:SSZ
```

## Next Steps
- [Quick Start](quick-start.md) — Configure and install your first AppImage
- [Configuration](configuration.md) — Customize settings