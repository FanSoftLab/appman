package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
)

// scriptEnv is a temporary HOME with stand-ins for the programs that reach
// outside it: curl, systemctl and sudo.
type scriptEnv struct {
	t                    *testing.T
	home, stubs, release string
}

func newScriptEnv(t *testing.T) scriptEnv {
	t.Helper()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not installed")
	}
	root := t.TempDir()
	e := scriptEnv{t: t, home: filepath.Join(root, "home"), stubs: filepath.Join(root, "stubs"), release: filepath.Join(root, "release")}
	// curl [flags] URL [-o FILE]: takes the file from the release directory.
	e.write(filepath.Join(e.stubs, "curl"), `#!/bin/bash
out=/dev/stdout
while [[ $# -gt 0 ]]; do
	case "$1" in
		-o) out="$2"; shift ;;
		http*) url="$1" ;;
	esac
	shift
done
[[ -f "$RELEASE/${url##*/}" ]] || exit 22
cat "$RELEASE/${url##*/}" >"$out"
`)
	e.write(filepath.Join(e.stubs, "systemctl"), "#!/bin/bash\necho \"$*\" >>\"$HOME/systemctl.log\"\n")
	e.write(filepath.Join(e.stubs, "sudo"), "#!/bin/bash\necho \"sudo $*\" >&2\nexit 1\n")
	return e
}

func (e scriptEnv) write(path, content string) {
	e.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		e.t.Fatal(err)
	}
}

// run pipes a script to bash, as "curl | bash" does. Without a terminal the
// questions of the script get no answer.
func (e scriptEnv) run(script string, args ...string) (string, error) {
	e.t.Helper()
	in, err := os.Open(script)
	if err != nil {
		e.t.Fatal(err)
	}
	defer func() { _ = in.Close() }()
	if err := os.MkdirAll(e.home, 0o755); err != nil {
		e.t.Fatal(err)
	}
	cmd := exec.CommandContext(e.t.Context(), "bash", append([]string{"-s", "--"}, args...)...)
	cmd.Stdin = in
	cmd.Dir = e.home
	cmd.Env = []string{"HOME=" + e.home, "TMPDIR=" + e.t.TempDir(), "RELEASE=" + e.release, "PATH=" + e.stubs + ":/usr/bin:/bin"}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (e scriptEnv) wantFiles(want map[string]bool) {
	e.t.Helper()
	for name, exists := range want {
		_, err := os.Lstat(filepath.Join(e.home, name))
		if exists != !errors.Is(err, fs.ErrNotExist) {
			e.t.Errorf("%s: exists = %v, want %v", name, !exists, exists)
		}
	}
}

func TestInstallScript(t *testing.T) {
	const binary = "#!/bin/bash\necho appman test build\n"
	asset := "appman-linux-" + runtime.GOARCH
	good := fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte(binary)), asset)

	for name, c := range map[string]struct {
		binary, sums string
		wantErr      string
	}{
		"correct checksum":  {binary: binary, sums: "00  LICENSE\n" + good},
		"changed binary":    {binary: binary + "evil", sums: good, wantErr: "Checksum mismatch"},
		"no checksum entry": {binary: binary, sums: "00  LICENSE\n", wantErr: "No checksum"},
		"no checksums file": {binary: binary, wantErr: "No checksum"},
		"no binary":         {sums: good, wantErr: "No release binary"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newScriptEnv(t)
			// A failed run must keep the version that is already installed.
			target := filepath.Join(e.home, ".local/bin/appman")
			e.write(target, "old")
			if c.binary != "" {
				e.write(filepath.Join(e.release, asset), c.binary)
			}
			if c.sums != "" {
				e.write(filepath.Join(e.release, "checksums.txt"), c.sums)
			}

			out, err := e.run("install.sh")
			want := binary
			if c.wantErr != "" {
				want = "old"
				if err == nil || !strings.Contains(out, c.wantErr) {
					t.Errorf("error = %v, want %q in:\n%s", err, c.wantErr, out)
				}
			} else if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			if got, _ := os.ReadFile(target); string(got) != want {
				t.Errorf("installed file = %q, want %q", got, want)
			}
		})
	}
}

func TestUninstallScript(t *testing.T) {
	// The script also looks in these system directories.
	for _, p := range []string{"/usr/local/bin/appman", "/usr/bin/appman"} {
		if _, err := os.Lstat(p); err == nil {
			t.Skipf("%s exists: the script would remove it", p)
		}
	}

	setup := func(t *testing.T) scriptEnv {
		e := newScriptEnv(t)
		home := func(name string) string { return filepath.Join(e.home, name) }
		for _, name := range []string{
			".local/bin/appman", ".config/systemd/user/appmand.service", "outside.txt",
			"Downloads/My & App.AppImage", "Downloads/icons/app.png", "Downloads/desktop/app.desktop",
			"Downloads/.appman-1.AppImage", "Downloads/catalogs/personal/catalog.json",
			"Downloads/photo.jpg", "Downloads/Other.AppImage", "Downloads/icons/mine.png", "Downloads/index/notes.json",
		} {
			e.write(home(name), "x")
		}
		e.write(home(".config/appman/config.json"), `{"local_store": "~/Downloads"}`)
		// The same form as json.Marshal writes: compact, with "&" escaped.
		e.write(home("Downloads/index/app.json"), fmt.Sprintf(
			`{"filepath":"%[1]s/My \u0026 App.AppImage","executable":"app","icon_path":"%[1]s/icons/app.png","icon_path_hicolor":"%[2]s","desktop_file":"%[1]s/desktop/app.desktop"}`,
			home("Downloads"), home(".local/share/icons/app.png")))
		e.write(home("Downloads/index/evil.json"), fmt.Sprintf(
			`{"filepath":"%[1]s/../outside.txt","executable":"tool","icon_path_hicolor":"%[1]s/../outside.txt"}`, home("Downloads")))
		e.write(home(".local/share/applications/app.desktop"), "[Desktop Entry]\nX-Appman-Id=app\n")
		e.write(home(".local/share/applications/tool.desktop"), "[Desktop Entry]\nName=Tool\n")
		e.write(home(".local/share/icons/keep"), "")
		for link, target := range map[string]string{
			".local/bin/app":             "Downloads/My & App.AppImage",
			".local/share/icons/app.png": "Downloads/icons/app.png",
			".local/bin/tool":            "outside.txt",
		} {
			if err := os.Symlink(home(target), home(link)); err != nil {
				t.Fatal(err)
			}
		}
		return e
	}
	foreign := map[string]bool{
		"outside.txt": true, "Downloads/photo.jpg": true, "Downloads/Other.AppImage": true,
		"Downloads/icons/mine.png": true, "Downloads/index/notes.json": true,
		".local/bin/tool": true, ".local/share/applications/tool.desktop": true,
	}

	for name, c := range map[string]struct {
		args                 []string
		unit, config, stored bool // what must stay
	}{
		"no answer keeps the data": {unit: true, config: true, stored: true},
		"yes alone keeps the data": {args: []string{"-y"}, config: true, stored: true},
		"purge config":             {args: []string{"-y", "--purge-config"}, stored: true},
		"purge data":               {args: []string{"-y", "--purge-data"}, config: true},
		"purge all":                {args: []string{"-y", "--purge-all"}},
	} {
		t.Run(name, func(t *testing.T) {
			// python3 reads local_store from the config.
			if _, err := exec.LookPath("python3"); err != nil {
				t.Skip("python3 is not installed")
			}
			e := setup(t)
			out, err := e.run("uninstall.sh", c.args...)
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			e.wantFiles(foreign)
			e.wantFiles(map[string]bool{
				".local/bin/appman":                        false,
				".config/systemd/user/appmand.service":     c.unit,
				".config/appman/config.json":               c.config,
				"Downloads/My & App.AppImage":              c.stored,
				"Downloads/icons/app.png":                  c.stored,
				".local/bin/app":                           c.stored,
				".local/share/icons/app.png":               c.stored,
				".local/share/applications/app.desktop":    c.stored,
				"Downloads/desktop":                        c.stored,
				"Downloads/index/app.json":                 c.stored,
				"Downloads/.appman-1.AppImage":             c.stored,
				"Downloads/catalogs/personal/catalog.json": c.stored,
			})
			if strings.Contains(out, "sudo") {
				t.Errorf("the script called sudo:\n%s", out)
			}
		})
	}
}
