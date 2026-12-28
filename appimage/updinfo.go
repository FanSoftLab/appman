package appimage

import (
	"bufio"
	"context"
	"crypto/sha1" //nolint:gosec // G505: .zsync files contain only SHA-1
	"crypto/sha256"
	"debug/elf"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"runtime"
	"strings"
	"time"

	"appman/index"
	"appman/internal/helpers"
	"appman/internal/httpx"
	"appman/types"
)

const (
	zsyncTimeout = 30 * time.Second
	// maxZsyncHeader limits the text part of a .zsync file. The block
	// checksums after it are not read.
	maxZsyncHeader = 64 << 10
)

var errNoUpdateInfo = errors.New("the AppImage has no supported update information")

// readUpdateInfo returns the text of the .upd_info section, or "" when the
// AppImage has none.
func readUpdateInfo(file string) (string, error) {
	f, err := elf.Open(file)
	if err != nil {
		return "", fmt.Errorf("unable to open target %q: %w", file, err)
	}
	defer func() { _ = f.Close() }()

	section := f.Section(".upd_info")
	if section == nil {
		return "", nil
	}
	data, err := section.Data()
	if err != nil {
		return "", nil // unreadable update information means there is none to use
	}
	info, _, _ := strings.Cut(string(data), "\x00")
	return strings.TrimSpace(info), nil
}

// checkEmbeddedUpdate looks for a newer file with the update information inside
// the AppImage. A nil asset means that the installed file is current.
//
// The .zsync file gives only the address and the SHA-1 checksum. The download
// goes through Install like every other one: to a temporary file, with checks,
// and under a name that appman chooses.
func checkEmbeddedUpdate(ctx context.Context, file string) (*types.AppmanDlAsset, string, error) {
	info, err := readUpdateInfo(file)
	if err != nil {
		return nil, "", err
	}
	zsyncURL, version, err := findZsyncFile(ctx, info)
	if err != nil {
		return nil, "", err
	}
	target, sum, err := fetchZsyncHeader(ctx, zsyncURL)
	if err != nil {
		return nil, "", err
	}
	if verifyChecksum(file, sha1.New(), sum) == nil { //nolint:gosec // G401: .zsync files contain only SHA-1
		return nil, "", nil
	}
	return &types.AppmanDlAsset{Name: path.Base(target.Path), Download: target.String(), Size: "(unknown)", SHA1: sum}, version, nil
}

// findZsyncFile returns the URL of the .zsync file that update information
// names, and the version when it is known.
// See https://github.com/AppImage/AppImageSpec/blob/master/draft.md#update-information
func findZsyncFile(ctx context.Context, info string) (zsyncURL, version string, err error) {
	parts := strings.Split(info, "|")
	switch {
	case parts[0] == "zsync" && len(parts) == 2:
		return parts[1], "", nil
	case parts[0] == "gh-releases-zsync" && len(parts) == 5:
		tag := parts[3]
		if tag == "latest" {
			tag = ""
		}
		res, err := index.GitHubReleaseFile(ctx, parts[1]+"/"+parts[2], tag, parts[4])
		return res.Asset.Download, res.Version, err
	}
	return "", "", errNoUpdateInfo
}

// fetchZsyncHeader reads the download URL and the SHA-1 checksum from a .zsync file.
func fetchZsyncHeader(ctx context.Context, zsyncURL string) (target *url.URL, sum string, err error) {
	base, err := url.Parse(zsyncURL)
	if err != nil {
		return nil, "", fmt.Errorf("update information: %w", err)
	}
	// Without encryption the checksum and the file can both be replaced.
	if base.Scheme != "https" {
		return nil, "", fmt.Errorf("update information: %q is not an https address", zsyncURL)
	}

	ctx, cancel := context.WithTimeout(ctx, zsyncTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, zsyncURL, nil)
	if err != nil {
		return nil, "", fmt.Errorf("update information: %w", err)
	}
	resp, err := httpx.NewClient(zsyncTimeout).Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("update information: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("update information: HTTP %d", resp.StatusCode)
	}

	address := ""
	header := bufio.NewReader(io.LimitReader(resp.Body, maxZsyncHeader))
	for {
		line, err := header.ReadString('\n')
		if err != nil {
			return nil, "", errors.New("update information: the .zsync file is damaged")
		}
		if line = strings.TrimSpace(line); line == "" {
			break // binary block checksums follow
		}
		key, value, _ := strings.Cut(line, ":")
		switch strings.ToLower(key) {
		case "url":
			address = strings.TrimSpace(value)
		case "sha-1":
			sum = strings.TrimSpace(value)
		}
	}
	if raw, err := hex.DecodeString(sum); err != nil || len(raw) != sha1.Size {
		return nil, "", errors.New("update information: the .zsync file has no valid SHA-1 checksum")
	}
	target, err = base.Parse(address)
	if err != nil || address == "" {
		return nil, "", errors.New("update information: the .zsync file has no valid URL")
	}
	if target.Scheme != "https" {
		return nil, "", fmt.Errorf("update information: %q is not an https address", target)
	}
	return target, sum, nil
}

// verifyAsset compares a file with every checksum known for the asset.
func verifyAsset(file string, asset types.AppmanDlAsset) error {
	if asset.SHA256 != "" {
		if err := verifyChecksum(file, sha256.New(), asset.SHA256); err != nil {
			return err
		}
	}
	if asset.SHA1 != "" {
		return verifyChecksum(file, sha1.New(), asset.SHA1) //nolint:gosec // G401: .zsync files contain only SHA-1
	}
	return nil
}

func verifyChecksum(file string, h hash.Hash, want string) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, strings.TrimSpace(want)) {
		return fmt.Errorf("checksum mismatch: got %s, want %s", got, want)
	}
	return nil
}

// checkMachine rejects a program for a CPU that this computer cannot run.
func checkMachine(file string) error {
	f, err := elf.Open(file)
	if err != nil {
		return fmt.Errorf("not an ELF/AppImage: %w", err)
	}
	defer func() { _ = f.Close() }()

	name, known := map[elf.Machine]string{
		elf.EM_X86_64:  "x86_64",
		elf.EM_386:     "i386",
		elf.EM_AARCH64: "aarch64",
		elf.EM_ARM:     "armhf",
	}[f.Machine]
	if known && helpers.IsForeignArch(name) {
		return fmt.Errorf("the file is for %s, this computer is %s (use --no-filter to install it anyway)", name, runtime.GOARCH)
	}
	return nil
}
