package appimage

import (
	"bytes"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"debug/elf"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"appman/catalog"
	"appman/exceptions"
	"appman/internal/httpx"
	"appman/types"
)

// nativeMachine is the ELF machine of the computer that runs the tests.
func nativeMachine() elf.Machine {
	if runtime.GOARCH == "arm64" {
		return elf.EM_AARCH64
	}
	return elf.EM_X86_64
}

// tinyELF returns an ELF file with a .upd_info section. fill makes two files differ.
func tinyELF(t *testing.T, machine elf.Machine, info, fill string) []byte {
	t.Helper()
	names := "\x00.upd_info\x00.shstrtab\x00"
	data := info + "\x00\x00"
	const headerSize = 64
	h := elf.Header64{
		Type: uint16(elf.ET_EXEC), Machine: uint16(machine), Version: 1,
		Shoff: uint64(headerSize + len(data) + len(names)), Ehsize: headerSize, Shentsize: 64, Shnum: 3, Shstrndx: 2,
	}
	copy(h.Ident[:], "\x7fELF\x02\x01\x01")
	var b bytes.Buffer
	write := func(v any) {
		if err := binary.Write(&b, binary.LittleEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	write(h)
	b.WriteString(data + names)
	write(elf.Section64{})
	write(elf.Section64{Name: 1, Type: uint32(elf.SHT_PROGBITS), Off: headerSize, Size: uint64(len(data))})
	write(elf.Section64{Name: 11, Type: uint32(elf.SHT_STRTAB), Off: uint64(headerSize + len(data)), Size: uint64(len(names))})
	b.WriteString(strings.Repeat(fill, 2048))
	return b.Bytes()
}

func writeFile(t *testing.T, name string, data []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// serveHTTPS sends every https request of the application to handler.
func serveHTTPS(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	server := httptest.NewServer(handler)
	transport, ok := httpx.Transport().(*http.Transport)
	if !ok {
		t.Fatal("unexpected transport type")
	}
	transport.DialTLSContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}
	t.Cleanup(func() {
		transport.DialTLSContext = nil
		transport.CloseIdleConnections()
		server.Close()
	})
}

func TestEmbeddedUpdate(t *testing.T) {
	const info = "zsync|https://example.test/dl/My.AppImage.zsync"
	oldFile := tinyELF(t, nativeMachine(), info, "1")
	newFile := tinyELF(t, nativeMachine(), info, "2")
	sum := sha1.Sum(newFile)

	for name, c := range map[string]struct {
		url     string
		body    []byte
		current bool
		wantErr string
	}{
		"replaces the file":             {url: "My.AppImage", body: newFile},
		"up to date":                    {url: "My.AppImage", body: newFile, current: true},
		"cut download":                  {url: "My.AppImage", body: newFile[:len(newFile)/2], wantErr: "checksum mismatch"},
		"replaced file":                 {url: "My.AppImage", body: tinyELF(t, nativeMachine(), info, "evil"), wantErr: "checksum mismatch"},
		"refuses an unencrypted source": {url: "http://example.test/My.AppImage", body: newFile, wantErr: "not an https address"},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := newStore(t)
			serveHTTPS(t, func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, ".zsync") {
					// The file name must not leave the store.
					_, _ = fmt.Fprintf(w, "zsync: 0.6.2\nFilename: ../../evil\nURL: %s\nSHA-1: %x\n\n\x01\x02", c.url, sum)
					return
				}
				_, _ = w.Write(c.body)
			})
			installed := oldFile
			if c.current {
				installed = newFile
			}
			app := mustInstall(t, cfg, "myapp", writeFile(t, "My.AppImage", installed))

			_, err := update(context.Background(), types.Options{Executable: "myapp", Silent: true}, cfg)
			want := newFile
			switch {
			case c.current:
				if !errors.Is(err, exceptions.ErrUpToDate) {
					t.Errorf("error = %v", err)
				}
			case c.wantErr != "":
				want = oldFile
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Errorf("error = %v, want %q", err, c.wantErr)
				}
			case err != nil:
				t.Fatal(err)
			}
			if got, _ := os.ReadFile(app.Filepath); !bytes.Equal(got, want) {
				t.Error("wrong file content after the update")
			}
			if got := storeFiles(t, cfg); !slices.Equal(got, []string{"My.AppImage"}) {
				t.Errorf("store = %v", got)
			}
			if _, err := os.Stat(filepath.Join(filepath.Dir(cfg.LocalStore), "evil")); err == nil {
				t.Error("the update wrote outside the store")
			}
		})
	}
}

func TestInstallChecksMachine(t *testing.T) {
	cfg := newStore(t)
	foreign := writeFile(t, "My.AppImage", tinyELF(t, elf.EM_AARCH64, "", "1"))
	if runtime.GOARCH == "arm64" {
		foreign = writeFile(t, "My.AppImage", tinyELF(t, elf.EM_X86_64, "", "1"))
	}
	if err := Install(context.Background(), opts("myapp", foreign), cfg); err == nil {
		t.Error("a program for another CPU was installed")
	}
	o := opts("myapp", foreign)
	o.DoNotFilter = true
	if err := Install(context.Background(), o, cfg); err != nil {
		t.Errorf("--no-filter: %v", err)
	}
}

func TestSkipIntegrateDoesNotRunAppImage(t *testing.T) {
	cfg := newStore(t)
	mark := filepath.Join(t.TempDir(), "mark")
	t.Setenv("FAKE_APPIMAGE_MARK", mark)
	mustInstall(t, cfg, "myapp", fakeAppImage(t, t.TempDir(), "My.AppImage"))
	if _, err := os.Stat(mark); err == nil {
		t.Error("the AppImage was started")
	}
}

func TestDesktopActionsUseInstalledApp(t *testing.T) {
	cfg := newStore(t)
	cfg.Integrate = "yes"
	o := opts("myapp", fakeAppImage(t, t.TempDir(), "My.AppImage"))
	o.SkipIntegrate = false
	if err := Install(context.Background(), o, cfg); err != nil {
		t.Fatal(err)
	}
	entry, err := os.ReadFile(menuEntryPath("myapp"))
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(binDirPath(), "myapp")
	for _, line := range []string{"Exec=" + bin + " %U\n", "Exec=" + bin + " --new-window\n"} {
		if !strings.Contains(string(entry), line) {
			t.Errorf("no line %q in:\n%s", line, entry)
		}
	}
	if strings.Contains(string(entry), "DBusActivatable") {
		t.Error("DBusActivatable was kept")
	}
}

func TestActionExec(t *testing.T) {
	for in, want := range map[string]string{
		"app":                          "/b/app",
		"app --new %U":                 "/b/app --new %U",
		`"/opt/my app/run" --new`:      "/b/app --new",
		"env A=1 B=2 app --new":        "env A=1 B=2 /b/app --new",
		"/usr/bin/env LANG=C app -x y": "env LANG=C /b/app -x y",
	} {
		if got := actionExec("/b/app", in); got != want {
			t.Errorf("actionExec(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestInstallFromCatalogEntry(t *testing.T) {
	src := tinyELF(t, nativeMachine(), "", "1")
	good := sha256.Sum256(src)
	for sum, wantOK := range map[string]bool{hex.EncodeToString(good[:]): true, strings.Repeat("0", 64): false} {
		cfg := newStore(t)
		raw, err := json.Marshal(catalog.Document{Name: "team", Apps: []catalog.Entry{{
			ID: "foobar", Name: "Foo Bar", Executable: "foobar",
			Source: catalog.Source{Type: "url", URL: "file://" + writeFile(t, "My.AppImage", src), SHA256: sum},
		}}})
		if err != nil {
			t.Fatal(err)
		}
		m, err := catalog.NewManager(cfg.LocalStore)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := catalog.AddRemote(m.Paths, writeFile(t, "catalog.json", raw), "team", true); err != nil {
			t.Fatal(err)
		}
		err = Install(context.Background(), opts("Foo Bar", ""), cfg)
		if (err == nil) != wantOK {
			t.Errorf("checksum %s: %v", sum, err)
		}
		if apps, _ := List(cfg); wantOK && (len(apps) != 1 || apps[0].Executable != "foobar") {
			t.Errorf("installed as %+v", apps)
		}
	}
}

func TestReinstallKeepsAppOnFailure(t *testing.T) {
	cfg := newStore(t)
	app := mustInstall(t, cfg, "myapp", writeFile(t, "My-1.AppImage", tinyELF(t, nativeMachine(), "", "1")))
	if _, err := Reinstall(context.Background(), opts("myapp", "/missing/My-2.AppImage"), cfg, app); err == nil {
		t.Fatal("expected an error")
	}
	if got := storeFiles(t, cfg); !slices.Equal(got, []string{"My-1.AppImage"}) {
		t.Errorf("store after failure = %v", got)
	}
	updated, err := Reinstall(context.Background(), opts("myapp", writeFile(t, "My-2.AppImage", tinyELF(t, nativeMachine(), "", "2"))), cfg, app)
	if err != nil {
		t.Fatal(err)
	}
	if got := storeFiles(t, cfg); !slices.Equal(got, []string{filepath.Base(updated.Filepath)}) {
		t.Errorf("store = %v", got)
	}
}

func TestOfficialCatalogPrefersGitHub(t *testing.T) {
	cfg := newStore(t)
	body := tinyELF(t, nativeMachine(), "", "1")
	serveHTTPS(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/index.min.json"):
			_, _ = w.Write([]byte(`[{"name":"App","links":[{"type":"Download","url":"https://github.com/o/app/releases"}]}]`))
		case strings.HasSuffix(r.URL.Path, "/repos/o/app/releases/latest"):
			_, _ = fmt.Fprintf(w, `{"tag_name":"v3","assets":[{"name":"App.AppImage","digest":"sha256:%x",
				"browser_download_url":"https://github.com/o/app/App.AppImage"}]}`, sha256.Sum256(body))
		case strings.HasSuffix(r.URL.Path, "/App.AppImage"):
			_, _ = w.Write(body)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	cfg.MirrorRoot = "https://catalog.test"
	cfg.Mirror = "https://catalog.test/%s/core.json"
	if err := Install(context.Background(), opts("App", ""), cfg); err != nil {
		t.Fatal(err)
	}
	apps, _ := List(cfg)
	if len(apps) != 1 || apps[0].Version != "v3" || apps[0].Source.Meta.Slug != "o/app" {
		t.Errorf("apps = %+v", apps)
	}
}

func TestEmbeddedUpdateFromGitHub(t *testing.T) {
	for name, c := range map[string]struct {
		tag, pattern, wantPath, wantErr string
	}{
		"fixed tag":      {tag: "continuous", pattern: "My-*x86_64.AppImage.zsync", wantPath: "/repos/o/r/releases/tags/continuous"},
		"latest release": {tag: "latest", pattern: "My-*x86_64.AppImage.zsync", wantPath: "/repos/o/r/releases/latest"},
		"no such file":   {tag: "latest", pattern: "Other-*.zsync", wantPath: "/repos/o/r/releases/latest", wantErr: "has no file"},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := newStore(t)
			info := "gh-releases-zsync|o|r|" + c.tag + "|" + c.pattern
			oldFile, newFile := tinyELF(t, nativeMachine(), info, "1"), tinyELF(t, nativeMachine(), info, "2")
			const base = "https://github.com/o/r/releases/download/v2/"
			serveHTTPS(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case c.wantPath:
					_, _ = fmt.Fprintf(w, `{"tag_name":"v2","assets":[
						{"name":"My-2-x86_64.AppImage","browser_download_url":"%[1]sMy-2-x86_64.AppImage"},
						{"name":"My-2-x86_64.AppImage.zsync","browser_download_url":"%[1]sMy-2-x86_64.AppImage.zsync"}]}`, base)
				case "/o/r/releases/download/v2/My-2-x86_64.AppImage.zsync":
					_, _ = fmt.Fprintf(w, "zsync: 0.6.2\nURL: My-2-x86_64.AppImage\nSHA-1: %x\n\n", sha1.Sum(newFile))
				case "/o/r/releases/download/v2/My-2-x86_64.AppImage":
					_, _ = w.Write(newFile)
				default:
					t.Errorf("unexpected request %s", r.URL)
					w.WriteHeader(http.StatusNotFound)
				}
			})
			// The real file is for x86_64 by name only: tinyELF uses the CPU of the test.
			mustInstall(t, cfg, "myapp", writeFile(t, "My-1.AppImage", oldFile))
			o := types.Options{Executable: "myapp", Silent: true}

			updated, err := update(context.Background(), o, cfg)
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Errorf("error = %v, want %q", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got, _ := os.ReadFile(updated.Filepath); !bytes.Equal(got, newFile) || updated.Version != "v2" {
				t.Errorf("updated = %+v", updated)
			}
			// The next run compares checksums and finds nothing new.
			if _, err := update(context.Background(), o, cfg); !errors.Is(err, exceptions.ErrUpToDate) {
				t.Errorf("second update: %v", err)
			}
		})
	}
}

func TestZsyncHeaderDamaged(t *testing.T) {
	sum := strings.Repeat("a", 40)
	for name, body := range map[string]string{
		"no end of header": "URL: a\nSHA-1: " + sum + "\n",
		"no checksum":      "URL: a\n\n",
		"short checksum":   "URL: a\nSHA-1: abcd\n\n",
		"no address":       "SHA-1: " + sum + "\n\n",
		"endless header":   strings.Repeat("x: y\n", maxZsyncHeader),
	} {
		t.Run(name, func(t *testing.T) {
			serveHTTPS(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) })
			if _, _, err := fetchZsyncHeader(context.Background(), "https://example.test/a.zsync"); err == nil {
				t.Error("expected an error")
			}
		})
	}
}
