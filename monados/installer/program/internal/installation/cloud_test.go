// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
)

const (
	serverAddress = "192.0.2.2"
	serverPlace   = "/dev/disk/by-path/pci-0000:00:05.0"
	cloudHost     = `{"role": {"cloud": {"disk": "` + serverPlace + `"}}, "user": "alice"}`
	touchedNone   = "This run touched no disk of the server: what an earlier one left there is" +
		"\nas it was. Once the cause is gone, run again:\n"
	runAgain = touchedNone + "  cloud prepare trial " + serverAddress
)

func TestPrepareCloudRefusesTheRoleUntilItIsInstalled(t *testing.T) {
	t.Parallel()

	fake, human, paths := onPC(t)
	started := clouds(fake, human, paths)
	roles := started.image.Schema.Fields["role"]
	delete(roles.Fields, cloudRole)
	for name, asked := range map[string]*schema.Field{
		"not yet": started.image.Schema, "no role": {}, "a role of nothing": {
			Fields: map[string]*schema.Field{"role": nil},
		}, "no questions": nil,
	} {
		started.image.Schema = asked
		prepareErr := started.PrepareCloud(t.Context(), "trial", serverAddress)
		if !errors.Is(prepareErr, errNoCloud) || fake.ran != nil || human.said != nil {
			t.Errorf("%s: PrepareCloud() = %v, after %q", name, prepareErr, fake.ran)
		}
	}
	if _, statErr := os.Stat(filepath.Join(paths.Working, hostsFolder)); statErr == nil {
		t.Errorf("PrepareCloud() wrote in %s", hostsFolder)
	}
}

func TestPrepareCloudWritesTheFilesOfTheServerAndBuildsItsSystem(t *testing.T) {
	t.Parallel()

	fake, human, paths := onPC(t)
	prepareErr := clouds(fake, human, paths).PrepareCloud(t.Context(), "trial", serverAddress)
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}

	order := []string{
		"lsblk",
		"udevadm",
		"nixos-facter",
		readNix + "report: report",
		"nix-instantiate",
		"nixfmt",
		"nix eval --json --no-update-lock-file path:" + paths.Working +
			"#nixosConfigurations.trial.config",
		"nix build --no-link --print-out-paths /system.drv^out",
		"nix build --no-link --print-out-paths /format.drv^out",
	}
	if len(fake.ran) != len(order)+1 {
		t.Fatalf("PrepareCloud() ran %q", fake.ran)
	}
	ran := slices.DeleteFunc(slices.Clone(fake.ran), func(run string) bool {
		return strings.HasPrefix(run, readNix+"the person")
	})
	for position, want := range order {
		if !strings.HasPrefix(ran[position], want) {
			t.Errorf("step %d ran %q, want %q", position, ran[position], want)
		}
	}
	if !strings.Contains(ran[4], `--argstr host `+strings.ReplaceAll(cloudHost, " ", "")) {
		t.Errorf("the host file is written from %q", ran[4])
	}
	written := read(t, filepath.Join(paths.Working, hostsFolder, "trial", "facter.json"))
	if strings.Contains(written, serial) || !strings.Contains(written, "New") {
		t.Errorf("the report is %s", written)
	}
	if last := human.said[len(human.said)-1]; last != "trial is ready in hosts/trial,"+
		" and its system is built on this PC.\nNo disk of the server was touched." {
		t.Errorf("PrepareCloud() ends with %q", last)
	}
}

func TestPrepareCloudNeverAsksTheRole(t *testing.T) {
	t.Parallel()

	fake, human, paths := onPC(t)
	human.chooses = func(question string, _ []string) int {
		if strings.HasPrefix(question, "\nrole\n") {
			t.Errorf("PrepareCloud() asks %q", question)
		}

		return 0
	}
	prepareErr := clouds(fake, human, paths).PrepareCloud(t.Context(), "trial", serverAddress)
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}
}

func TestPrepareCloudGoesOnFromTheHostFileOfAStoppedRun(t *testing.T) {
	t.Parallel()

	fake, human, paths := onPC(t)
	human.picks = nil
	write(t, filepath.Join(paths.Working, hostNix), "the host")
	fake.answers[readNix+"the host"] = cloudHost
	prepareErr := clouds(fake, human, paths).PrepareCloud(t.Context(), "trial", serverAddress)
	if prepareErr != nil {
		t.Fatal(prepareErr)
	}
	if host := read(t, filepath.Join(paths.Working, hostNix)); host != "the host" {
		t.Errorf("the host file is now %q", host)
	}
}

func TestPrepareCloudStopsAtAHostItCannotPrepare(t *testing.T) {
	t.Parallel()

	for host, want := range map[string]refusal{
		`{"role": {"workstation": {}}, "user": "alice"}`: {
			cause: errNoRole, said: hostNix + ` has the role "workstation"`,
		},
		`{"stateVersion": "27.05"}`: {cause: errNoRole, said: hostNix + ` has the role ""`},
		`{"placeholder": true, "role": {"cloud": {}}}`: {
			cause: errPlaceholder, said: hostNix + " says placeholder.",
		},
		`{"role": {"cloud": {}}, "user": "luke"}`: {
			cause: errPlaceholder, said: "people/luke/person.nix says placeholder",
		},
		"broken": {cause: errProgram, said: hostNix},
	} {
		fake, human, paths := onPC(t)
		write(t, filepath.Join(paths.Working, hostNix), "the host")
		write(t, filepath.Join(paths.Working, peopleFolder, "luke", personFile), "invented")
		fake.answers[readNix+"invented"] = `{"placeholder": true}`
		if host != "broken" {
			fake.answers[readNix+"the host"] = host
		}
		prepareErr := clouds(fake, human, paths).PrepareCloud(t.Context(), "trial", serverAddress)
		checkRefusal(t, prepareErr, want)
		if human.said != nil || slices.ContainsFunc(fake.ran, func(run string) bool {
			return !strings.HasPrefix(run, readNix)
		}) {
			t.Errorf("of %s, PrepareCloud() went on: %q", host, fake.ran)
		}
	}
}

func TestPrepareCloudSaysWhatToRunAgain(t *testing.T) {
	t.Parallel()

	for program, step := range map[string]string{
		"lsblk":        lookStep,
		"nixos-facter": "write the hardware report",
		"nixfmt":       "complete the host file",
		"nix eval":     evaluateStep,
		"nix build":    buildStep,
	} {
		fake, human, paths := onPC(t)
		fake.failing = program
		prepareErr := clouds(fake, human, paths).PrepareCloud(t.Context(), "trial", serverAddress)
		if !errors.Is(prepareErr, errProgram) || !strings.HasPrefix(prepareErr.Error(), step) ||
			!strings.HasSuffix(prepareErr.Error(), runAgain) {
			t.Errorf("without %s, PrepareCloud() = %v", program, prepareErr)
		}
	}
}

func TestPrepareCloudTakesAGoodNameInAFolder(t *testing.T) {
	t.Parallel()

	fake, human, paths := onPC(t)
	started := clouds(fake, human, paths)
	if nameErr := started.PrepareCloud(t.Context(), "../trial", serverAddress); !errors.Is(
		nameErr, ErrHostName,
	) {
		t.Errorf("PrepareCloud() = %v, want %v", nameErr, ErrHostName)
	}
	started.paths.Working += ".none"
	openErr := started.PrepareCloud(t.Context(), "trial", serverAddress)
	if !errors.Is(openErr, os.ErrNotExist) || fake.ran != nil {
		t.Errorf("PrepareCloud() = %v after %q", openErr, fake.ran)
	}
}

func TestCloudWritesNothingInAFolderThatIsNotOfAnOwner(t *testing.T) {
	t.Parallel()

	for action, act := range map[string]func(started *Installation, server Server) error{
		installAction: func(started *Installation, server Server) error {
			return started.InstallCloud(t.Context(), "trial", serverAddress, server)
		},
		MendAction: func(started *Installation, server Server) error {
			return started.MendCloud(t.Context(), "trial", serverAddress, server)
		},
		prepareAction: func(started *Installation, _ Server) error {
			return started.PrepareCloud(t.Context(), "trial", serverAddress)
		},
	} {
		for name, test := range notOwned() {
			fake, human, paths := onPC(t)
			test.change(t, paths.Working)
			failure := act(clouds(fake, human, paths), &there{fake: fake})
			if !errors.Is(failure, test.want) || fake.ran != nil || human.said != nil {
				t.Errorf("%s, %s = %v, after %q", name, action, failure, fake.ran)
			}
			if _, statErr := os.Stat(filepath.Join(paths.Working, hostsFolder)); statErr == nil {
				t.Errorf("%s, %s wrote in %s", name, action, hostsFolder)
			}
		}
	}
}

func TestCheckFolderTakesTheFolderOfAnOwnerAlone(t *testing.T) {
	t.Parallel()

	owned := t.TempDir()
	write(t, filepath.Join(owned, flakeFile), "the flake")
	if folderErr := CheckFolder(owned); folderErr != nil {
		t.Error(folderErr)
	}
	for name, test := range notOwned() {
		folder := t.TempDir()
		write(t, filepath.Join(folder, flakeFile), "the flake")
		test.change(t, folder)
		if folderErr := CheckFolder(folder); !errors.Is(folderErr, test.want) {
			t.Errorf("%s: CheckFolder() = %v, want %v", name, folderErr, test.want)
		}
	}
}

type unowned struct {
	change func(t *testing.T, folder string)
	want   error
}

// notOwned gives the folders where no real host may be written.
func notOwned() map[string]unowned {
	return map[string]unowned{
		"no flake": {
			change: func(t *testing.T, folder string) {
				t.Helper()
				remove(t, filepath.Join(folder, flakeFile))
			},
			want: errNoFlake,
		},
		"no folder": {
			change: func(t *testing.T, folder string) {
				t.Helper()
				if removeErr := os.RemoveAll(folder); removeErr != nil {
					t.Fatal(removeErr)
				}
			},
			want: os.ErrNotExist,
		},
		"the code": {
			change: func(t *testing.T, folder string) {
				t.Helper()
				write(t, filepath.Join(folder, "contracts", "host", "redact.nix"), "the filter")
			},
			want: errCode,
		},
		"unread": {
			change: func(t *testing.T, folder string) {
				t.Helper()
				write(t, filepath.Join(folder, "contracts"), "a file")
			},
			want: syscall.ENOTDIR,
		},
	}
}

func clouds(fake *programs, human *person, paths Paths) *Installation {
	started := installer(fake, human, paths)
	started.image.Code = ""
	started.image.Schema = &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{
		"role": {Kind: schema.Variant, NotYet: []string{"server"}, Fields: map[string]*schema.Field{
			"cloud": {Kind: schema.Group, Fields: map[string]*schema.Field{
				"disk": {Kind: schema.Text, Pattern: "/dev/disk/by-path/pci-[0-9a-f:.]+"},
			}},
			"workstation": {Kind: schema.Group},
		}},
		"user": {Kind: schema.Text},
	}}

	return started
}

// onPC is a PC with the folder of its owner, and a server whose first disk its owner picks.
func onPC(t *testing.T) (*programs, *person, Paths) {
	t.Helper()

	fake, human, paths := trial(t)
	paths.System, paths.Target = nil, ""
	write(t, filepath.Join(paths.Working, flakeFile), "the flake")
	write(t, filepath.Join(paths.Working, aliceNix), "the person")
	fake.answers[readNix+"the person"] = `{"sshKeys": {"laptop": "ssh-ed25519 AAAA"}}`
	for run := range fake.answers {
		if strings.HasPrefix(run, "udevadm") {
			fake.answers[run] = "DEVLINKS=" + serverPlace + "\n"
		}
	}
	first := 0
	human.picks = &first

	return fake, human, paths
}
