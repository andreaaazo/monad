// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx,wrapcheck // Names and fixtures are the specification.
package installation

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
)

const (
	hostNix = "monados/hosts/trial/host.nix"
	report  = `{"hardware": {"cpu": [{"model": 1, "model_name": "New"}],
		"disk": [{"model": "Fast"}], "system": {"model": "PC"}}}`
)

var (
	errProgram = errors.New("the program failed")
	errTyped   = errors.New("nothing should be asked")
)

type person struct {
	word string
	said []string
}

func (*person) Choose(context.Context, string, []string) (int, error) { return 0, errTyped }

func (*person) ChooseSome(context.Context, string, []string, int) ([]int, error) {
	return nil, errTyped
}

func (*person) Confirm(context.Context, string) (bool, error) { return false, errTyped }

func (human *person) Say(message string) error {
	human.said = append(human.said, message)

	return nil
}

func (*person) Secret(context.Context, string) (string, error) { return "secret", nil }

func (human *person) Text(
	_ context.Context, question string, check func(answer string) error,
) (string, error) {
	human.said = append(human.said, question)

	return human.word, check(human.word)
}

type programs struct {
	answers map[string]string
	failing string
	ran     []string
}

func (fake *programs) Read(
	_ context.Context, input, name string, arguments ...string,
) ([]byte, error) {
	run := strings.Join(append([]string{name}, arguments...), " ")
	if failure := fake.record(run); failure != nil {
		return nil, failure
	}

	switch {
	case name == "nixfmt":
		return []byte(input), nil
	case strings.Contains(run, "--arg-from-stdin report"):
		return []byte(input), nil
	case strings.Contains(run, "--raw"):
		return []byte("{ written = true; }\n"), nil
	}
	for prefix, answer := range fake.answers {
		if strings.HasPrefix(run, prefix) {
			return []byte(answer), nil
		}
	}

	return nil, errProgram
}

func (fake *programs) Run(_ context.Context, name string, arguments ...string) error {
	return fake.record(strings.Join(append([]string{name}, arguments...), " "))
}

func (fake *programs) Talk(ctx context.Context, name string, arguments ...string) error {
	return fake.Run(ctx, name, arguments...)
}

func (fake *programs) record(run string) error {
	fake.ran = append(fake.ran, run)
	if fake.failing != "" && strings.HasPrefix(run, fake.failing) {
		return errProgram
	}

	return nil
}

func TestInstallErasesTheDisksOnlyAfterEverythingIsBuilt(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	installErr := installer(fake, human, paths).Install(t.Context(), "trial")
	if installErr != nil {
		t.Fatal(installErr)
	}

	order := []string{
		"nix eval", "nix build --no-link --print-out-paths /system.drv^out",
		"nix build --no-link --print-out-paths /format.drv^out",
		"nix path-info --closure-size --json --json-format 2 /system",
		"nix store verify --recursive --no-trust /system /format", "loadkeys /keymap",
		"mkpasswd", "/format", "nixos-install --root " + paths.Target + " --system /system", "git",
	}
	before := -1
	for _, name := range order {
		position := slices.IndexFunc(fake.ran, func(run string) bool {
			return strings.HasPrefix(run, name)
		})
		if position <= before {
			t.Fatalf("%q is out of order in %q", name, fake.ran)
		}
		before = position
	}
}

func TestInstallTouchesNoDiskWhenSomethingIsWrong(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]func(fake *programs, human *person){
		"the person says no":   func(_ *programs, human *person) { human.word = "y" },
		"the host is wrong":    func(fake *programs, _ *person) { fake.failing = "nix eval" },
		"the build fails":      func(fake *programs, _ *person) { fake.failing = "nix build" },
		"the stick is damaged": func(fake *programs, _ *person) { fake.failing = "nix store" },
		"the disk is too small": func(fake *programs, _ *person) {
			fake.answers["nix eval"] = strings.Replace(
				fake.answers["nix eval"], "1048575", "1048576", 1,
			)
		},
		"the system has no size": func(fake *programs, _ *person) {
			fake.answers["nix path-info"] = `{"info": {}}`
		},
		"the layout is not there": func(fake *programs, _ *person) { fake.failing = "loadkeys" },
		"the password has no hash": func(fake *programs, _ *person) {
			fake.failing = "mkpasswd"
		},
		"the disk is not there": func(fake *programs, _ *person) {
			fake.answers["nix eval"] = strings.ReplaceAll(
				fake.answers["nix eval"], "nvme-eui.1", "nvme-gone",
			)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fake, human, paths := trial(t)
			change(fake, human)
			if installer(fake, human, paths).Install(t.Context(), "trial") == nil {
				t.Fatal("Install() did not fail")
			}
			if slices.Contains(fake.ran, "/format") {
				t.Fatal("Install() erased the disks")
			}
		})
	}
}

func TestInstallLeavesThePasswordAndTheRepository(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	installErr := installer(fake, human, paths).Install(t.Context(), "trial")
	if installErr != nil {
		t.Fatal(installErr)
	}

	password := paths.Target + "/persist/passwords/alice"
	if content := read(t, password); content != "$y$hash\n" {
		t.Errorf("the password is %q", content)
	}
	if mode := modeOf(t, password); mode != 0o400 {
		t.Errorf("the password has mode %v", mode)
	}
	if mode := modeOf(t, filepath.Dir(password)); mode != 0o700 {
		t.Errorf("the folder of the password has mode %v", mode)
	}

	kept := paths.Target + "/persist/installer.log"
	if content := read(t, kept); content != "the log" {
		t.Errorf("the log is %q", content)
	}
	if mode := modeOf(t, kept); mode != 0o600 {
		t.Errorf("the log has mode %v", mode)
	}
	told := "The log of this installation is kept at /persist/installer.log."
	if said := strings.Join(human.said, "\n"); !strings.Contains(said, told) {
		t.Errorf("%q is not in %q", told, said)
	}

	copied := paths.Target + "/persist/monad/" + hostNix
	if read(t, copied) != read(t, filepath.Join(paths.Working, hostNix)) {
		t.Error("the repository of the machine does not have the host file")
	}
	if !slices.Contains(
		fake.ran, "git -C "+paths.Target+"/persist/monad"+
			" config set monad.revision 1234",
	) {
		t.Errorf("the repository does not know its commit: %q", fake.ran)
	}
}

func TestInstallCreatesNoFolderForTheLog(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	fake.answers["nix eval"] = strings.Replace(
		fake.answers["nix eval"], "/persist/installer.log", "/persist/gone/installer.log", 1,
	)
	installErr := installer(fake, human, paths).Install(t.Context(), "trial")
	if !errors.Is(installErr, fs.ErrNotExist) ||
		!strings.HasPrefix(installErr.Error(), "keep the log: ") {
		t.Fatalf("Install() did not stop at the log: %v", installErr)
	}
	if _, statErr := os.Stat(paths.Target + "/persist/gone"); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("the folder of the log was created: %v", statErr)
	}
}

func TestPrepareWritesTheFilesAndStops(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	prepareErr := installer(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}

	host := read(t, filepath.Join(paths.Working, hostNix))
	if host != header("")+"{ written = true; }\n" {
		t.Errorf("the host file is %q", host)
	}
	for _, run := range fake.ran {
		if strings.HasPrefix(run, "nix build") || run == "/format" {
			t.Errorf("Prepare() ran %q", run)
		}
	}
}

func TestPrepareKeepsAHostThatIsRight(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	kept := "# kept\n\n{ stateVersion = \"26.11\"; }\n"
	write(t, filepath.Join(paths.Working, hostNix), kept)
	write(t, paths.Working+"/monados/hosts/trial/facter.json",
		`{"hardware": {"cpu": [{"model": 1, "model_name": "Slow"}], "disk": [{"model": "Old"}]}}`)
	write(t, filepath.Join(paths.Working, redactFile), "report: report")
	fake.answers["nix-instantiate"] = `{"stateVersion": "26.11"}`

	prepareErr := installer(fake, human, paths).Prepare(t.Context(), "trial")
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}
	if host := read(t, filepath.Join(paths.Working, hostNix)); host != kept {
		t.Errorf("the host file is now %q", host)
	}
	said := strings.Join(human.said, "\n")
	for _, change := range []string{"- cpu: Slow", "- disk: Old", "+ cpu: New", "+ disk: Fast"} {
		if !strings.Contains(said, change) {
			t.Errorf("%q is not in %q", change, said)
		}
	}
}

func TestHeaderGivesALicenseToANewFile(t *testing.T) {
	t.Parallel()

	lines := strings.Split(header(""), "\n")
	if len(lines) != 5 || lines[1] != "#" || lines[3] != "" {
		t.Fatalf("header() = %q", lines)
	}
	for _, position := range []int{0, 2} {
		if !strings.HasPrefix(lines[position], "# SPDX-") {
			t.Errorf("header() = %q", lines)
		}
	}
}

func TestInstallRefusesANameThatCannotBe(t *testing.T) {
	t.Parallel()

	for _, name := range []string{
		"", "-trial", "Trial", "../trial", "a b", strings.Repeat("a", 64),
	} {
		fake, human, paths := trial(t)
		refusal := installer(fake, human, paths).Install(t.Context(), name)
		if !errors.Is(refusal, ErrHostName) || len(fake.ran) != 0 {
			t.Errorf("Install(%q) = %v, want %v", name, refusal, ErrHostName)
		}
	}
}

func installer(fake *programs, human *person, paths Paths) *Installation {
	return New(&Image{
		Origin:     "https://example.org/monad.git",
		Release:    "27.05",
		Repository: paths.Working + ".iso",
		Revision:   "1234",
		Schema: &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{
			"stateVersion": {Kind: schema.Text},
		}},
	}, paths, human, fake, slog.New(slog.DiscardHandler))
}

func modeOf(t *testing.T, name string) fs.FileMode {
	t.Helper()

	found, statErr := os.Stat(name)
	if statErr != nil {
		t.Fatal(statErr)
	}

	return found.Mode().Perm()
}

func read(t *testing.T, name string) string {
	t.Helper()

	content, readErr := fs.ReadFile(os.DirFS(filepath.Dir(name)), filepath.Base(name))
	if readErr != nil {
		t.Fatal(readErr)
	}

	return string(content)
}

func trial(t *testing.T) (*programs, *person, Paths) {
	t.Helper()

	folder := t.TempDir()
	paths := Paths{
		System: fstest.MapFS{"dev/disk/by-id/nvme-eui.1": &fstest.MapFile{
			Data: []byte("../../nvme0n1"), Mode: fs.ModeSymlink,
		}},
		Log:     filepath.Join(folder, "installer.log"),
		Target:  filepath.Join(folder, "mnt"),
		Working: filepath.Join(folder, "monad"),
	}
	write(t, filepath.Join(paths.Working+".iso", redactFile), "report: report")
	write(t, paths.Log, "the log")

	//nolint:gosec // It is the name of a file, and not a password.
	decided, encodeErr := json.Marshal(plan{
		Disks:      []string{"/dev/disk/by-id/nvme-eui.1"},
		Format:     "/format.drv",
		Group:      os.Getgid(),
		KeyMap:     "/keymap",
		Log:        "/persist/installer.log",
		MainDisk:   "/dev/disk/by-id/nvme-eui.1",
		Name:       "alice",
		Password:   "/persist/passwords/alice",
		Repository: "/persist/monad",
		Reserved:   1048575,
		System:     "/system.drv",
		User:       os.Getuid(),
	})
	if encodeErr != nil {
		t.Fatal(encodeErr)
	}

	return &programs{answers: map[string]string{
		"lsblk": `{"blockdevices": [{"name": "nvme0n1", "type": "disk", "tran": "nvme",
			"size": 1099511627776, "model": "Fast", "mountpoints": [null]}]}`,
		"mkpasswd": "$y$hash\n",
		"nix build --no-link --print-out-paths /format.drv^out": "/format\n",
		"nix build --no-link --print-out-paths /system.drv^out": "/system\n",
		"nix eval":      string(decided),
		"nix path-info": `{"info": {"system": {"closureSize": 1048576}}}`,
		"nixos-facter":  report,
		"nix store":     "",
	}}, &person{word: eraseWord}, paths
}

func write(t *testing.T, name, content string) {
	t.Helper()

	if folderErr := os.MkdirAll(filepath.Dir(name), privateFolder); folderErr != nil {
		t.Fatal(folderErr)
	}
	if writeErr := os.WriteFile(name, []byte(content), 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}
}
