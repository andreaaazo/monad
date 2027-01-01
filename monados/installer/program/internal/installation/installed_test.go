// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"context"
	"encoding/pem"
	"errors"
	"io/fs"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/installer/program/internal/firmware/firmwaretest"
	"github.com/andreaaazo/monad/monados/installer/program/internal/interview"
	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
	"github.com/andreaaazo/monad/monados/installer/program/internal/terminal"
)

type owned struct {
	*attempt

	allowed  string
	exchange string
}

func TestEnrollAddsOnlyTheKeysThatAreMissing(t *testing.T) {
	t.Parallel()

	enroll := "sbctl --config CONFIG enroll-keys --append --ignore-immutable --partial "
	for name, trial := range map[string]struct {
		change func(machine *owned)
		added  []string
	}{
		"none is there": {
			func(*owned) {}, []string{enroll + "db", enroll + "KEK --custom", enroll + "PK"},
		},
		"the last run stopped after the first": {
			func(machine *owned) { machine.variables[dbVariable] += machine.allowed },
			[]string{enroll + "KEK --custom", enroll + "PK"},
		},
		"only the PK was deleted": {
			func(machine *owned) {
				machine.variables[dbVariable] += machine.allowed
				machine.variables[kekVariable] += machine.exchange
			},
			[]string{enroll + "PK"},
		},
		"the way back left the key of Microsoft": {
			func(machine *owned) {
				machine.variables[kekVariable] += firmwaretest.List(
					firmwaretest.Custom,
					firmwaretest.Certificate(t, "Microsoft Corporation KEK 2K CA 2023"),
				)
			},
			[]string{enroll + "db", enroll + "KEK", enroll + "PK"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			machine := again(t, trial.change)
			if machine.failure != nil {
				t.Fatal(machine.failure)
			}
			want := slices.Concat(
				opens(machine.paths), []string{"sync --file-system " + machine.keys},
				trial.added, closes(machine.paths),
			)
			if ran := machine.ran(); !slices.Equal(ran, want) {
				t.Errorf("Enroll() ran %q, want %q", ran, want)
			}
			machine.checkConfig(t)
			machine.checkBackup(t, "1")
			machine.checkSaid(t, []string{
				"\nThe disk of trial now asks for its passphrase: Fast, 1.0 TB, NVMe SSD," +
					" /dev/disk/by-id/nvme-Fast_1_1.\n" +
					"This USB stick types as a \"layout of the stick\" keyboard: if a right" +
					" passphrase is refused, load the layout\nof yours, as \"loadkeys it\"" +
					" does, and start again.",
				"The firmware now holds the keys of this machine.",
			})
		})
	}
}

func TestEnrollStopsWhereTheInstallationAsks(t *testing.T) {
	t.Parallel()

	for name, trial := range map[string]struct {
		change func(machine *owned)
		steps  string
	}{
		"not in Setup Mode": {
			func(machine *owned) { machine.variables[setupVariable] = "\x00" },
			"  2. In the settings of the firmware, delete the Platform Key (PK) alone",
		},
		"not in Setup Mode, with one of the two keys": {
			func(machine *owned) {
				machine.variables[setupVariable] = "\x00"
				machine.variables[dbVariable] += machine.allowed
			},
			"  2. In the settings of the firmware, delete the Platform Key (PK) alone",
		},
		"not in Setup Mode, with the other one": {
			func(machine *owned) {
				machine.variables[setupVariable] = "\x00"
				machine.variables[kekVariable] += machine.exchange
			},
			"  2. In the settings of the firmware, delete the Platform Key (PK) alone",
		},
		"no key of the maker": {
			func(machine *owned) { machine.variables[dbVariable] = machine.allowed },
			"  1. In the settings of the firmware, restore the factory keys.\n",
		},
		"no key of the maker, beside both of ours": {
			func(machine *owned) {
				machine.variables[dbVariable] += machine.allowed
				machine.variables[kekVariable] += machine.exchange
				delete(machine.variables, dbxVariable)
			},
			"  1. In the settings of the firmware, restore the factory keys.\n",
		},
		"another monadOS": {
			func(machine *owned) { machine.variables[dbVariable] += entry(t, "Database Key") },
			"sudo nix run nixpkgs#sbctl -- reset --partial db" +
				" --cert-files /persist/keys/sbctl/keys/db/db.pem\n",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			machine := again(t, trial.change)
			machine.checkUntouched(t, errUnchanged)
			machine.checkSaid(t, []string{
				trial.steps,
				"\n  3. Start from this USB stick again, and run: installer enroll trial",
			})
		})
	}
}

func TestEnrollReadsWhatTheISOWrites(t *testing.T) {
	t.Parallel()

	image, decodeErr := Decode([]byte(`{
		"arrays": "/monad-arrays",
		"keyMap": "us",
		"microsoftKek": "/kek.der",
		"installed": {
			"label": "system", "key": "/persist/keys/age.txt", "keys": "/persist/keys/sbctl",
			"name": "opened",
			"mounts": [{"device": "/dev/opened", "options": "subvol=@nix", "path": "/nix"}]
		}
	}`))
	if decodeErr != nil {
		t.Fatal(decodeErr)
	}
	want := &Image{
		Installed: &Installed{
			Key: "/persist/keys/age.txt", Keys: "/persist/keys/sbctl", Label: "system",
			Name:   "opened",
			Mounts: []Mount{{Device: "/dev/opened", Options: "subvol=@nix", Path: "/nix"}},
		},
		Arrays: "/monad-arrays", KeyMap: "us", MicrosoftKEK: "/kek.der",
	}
	if !reflect.DeepEqual(image, want) {
		t.Errorf("Decode() = %+v, want %+v", image, want)
	}
}

func TestPrepareReadsTheQuestionsThatTheISOWrites(t *testing.T) {
	t.Parallel()

	image, decodeErr := Decode([]byte(`{
		"choices": {"alice": [{"answers": {"timeZone": "UTC"}, "battery": true}]},
		"person": {"kind": "group", "fields": {"keyboards": {"kind": "table"}}},
		"redact": "{ report }: the filter",
		"schema": {"kind": "group", "fields": {"timeZone": {"kind": "text", "pattern": "UTC"}}}
	}`))
	if decodeErr != nil {
		t.Fatal(decodeErr)
	}
	want := &Image{
		Choices: interview.Choices{
			"alice": {{Answers: map[string]string{"timeZone": "UTC"}, Battery: true}},
		},
		Person: &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{
			"keyboards": {Kind: schema.Table},
		}},
		Redact: "{ report }: the filter",
		Schema: &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{
			"timeZone": {Kind: schema.Text, Pattern: "UTC"},
		}},
	}
	if !reflect.DeepEqual(image, want) {
		t.Errorf("Decode() = %+v, want %+v", image, want)
	}
}

func TestEnrollStopsOnAFirmwareThatSbctlCannotKeep(t *testing.T) {
	t.Parallel()

	machine := again(t, func(machine *owned) {
		machine.variables[kekVariable] += firmwaretest.Kind(strings.Repeat("k", 16), "a key")
	})
	machine.checkUntouched(t, errUnchanged)
	machine.checkSaid(t, []string{"monadOS starts with Secure Boot off only."})
}

func TestEnrollLeavesAFirmwareThatHoldsBothKeys(t *testing.T) {
	t.Parallel()

	for name, list := range map[string]string{
		"alone":                       "",
		"beside a list sbctl refuses": firmwaretest.Kind(strings.Repeat("k", 16), "a key"),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			machine := again(t, func(machine *owned) {
				machine.variables[setupVariable] = "\x00"
				machine.variables[dbVariable] += machine.allowed + list
				machine.variables[kekVariable] += machine.exchange
			})
			machine.checkUntouched(t, nil)
			machine.checkSaid(t, []string{"The firmware already holds the keys of this machine."})
		})
	}
}

func TestEnrollRefusesADiskOfAnotherHost(t *testing.T) {
	t.Parallel()

	for _, system := range []string{
		"other-27.05.1", "trial-2-27.05.1", "a-trial-27.05.1", "trial-27", "trial",
	} {
		t.Run(system, func(t *testing.T) {
			t.Parallel()

			machine := again(t, func(machine *owned) { machine.holds(t, system) })
			machine.checkUntouched(t, errOtherHost)
		})
	}
}

func TestEnrollStopsOnAMachineItCannotRead(t *testing.T) {
	t.Parallel()

	for name, trial := range map[string]struct {
		change func(machine *owned)
		want   error
	}{
		"no Secure Boot": {
			func(machine *owned) { clear(machine.variables) }, errNoSecureBoot,
		},
		"no system": {
			func(machine *owned) { machine.remove(t, "/nix") }, fs.ErrNotExist,
		},
		"no generation": {
			func(machine *owned) {
				machine.remove(t, "/nix/var/nix/profiles/system-7-link")
			}, fs.ErrNotExist,
		},
		"no key": {
			func(machine *owned) { machine.remove(t, "/persist/keys/sbctl/keys/KEK/KEK.pem") },
			fs.ErrNotExist,
		},
		"a key that is none": {
			func(machine *owned) { write(t, machine.keys+"/keys/db/db.pem", "none") }, errNotPEM,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			machine := again(t, trial.change)
			machine.checkUntouched(t, trial.want)
		})
	}
}

func TestEnrollClosesWhatItOpened(t *testing.T) {
	t.Parallel()

	for name, trial := range map[string]struct {
		change func(machine *owned)
		opened int
	}{
		"the passphrase is wrong": {
			func(machine *owned) { machine.fake.failing = "cryptsetup open" }, 0,
		},
		"the first part is not mounted": {
			func(machine *owned) { machine.fake.refusing = "subvol=@nix" }, 1,
		},
		"the second part is not mounted": {
			func(machine *owned) { machine.fake.refusing = "subvol=@persist" }, 2,
		},
		"a key is not added": {
			func(machine *owned) { machine.fake.refusing = "--partial KEK" }, 3,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			machine := again(t, trial.change)
			if !errors.Is(machine.failure, errProgram) || errors.Is(machine.failure, ErrLogKept) {
				t.Errorf("Enroll() = %v, want %v alone", machine.failure, errProgram)
			}
			machine.checkSaid(t, []string{"This USB stick types as a \"layout of the stick\""})
			all := closes(machine.paths)
			machine.checkClosed(t, all[len(all)-trial.opened:])
		})
	}
}

func TestEnrollClosesTheDiskWhenItIsInterrupted(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	machine := owner(t, func(machine *owned) {
		machine.fake.format = func() error {
			cancel()

			return nil
		}
	})
	machine.failure = installer(machine.fake, machine.human, machine.paths).Enroll(ctx, "trial")
	if !errors.Is(machine.failure, context.Canceled) {
		t.Errorf("Enroll() = %v, want %v", machine.failure, context.Canceled)
	}
	machine.checkClosed(t, []string{"cryptsetup close opened"})
}

func TestCtrlCReachesNothingThatCloses(t *testing.T) {
	t.Parallel()

	closes := regexp.MustCompile(`^(\S+ --setrw|losetup --detach|dmsetup remove|\S+ close` +
		`|mdadm --stop|umount|rm|gpgconf) `)
	closings := func(runs []string) []string {
		return slices.DeleteFunc(slices.Clone(runs), func(run string) bool {
			return !closes.MatchString(run)
		})
	}
	for name, tried := range map[string]*attempt{
		"Enroll":  again(t, func(*owned) {}).attempt,
		"Install": install(t, answers(true)),
		"Open":    opening(t, func(*attempt) {}),
		"Repair":  mending(t, func(*owned) {}).attempt,
		"Unlock": onOwn(
			t, (*Installation).Unlock, func(server *owned) { server.leftOpen(t) },
		).attempt,
	} {
		ran, uncut := closings(tried.fake.ran), closings(tried.fake.uncut)
		if len(ran) == 0 || !slices.Equal(ran, uncut) {
			t.Errorf("%s() closes with %q, and Ctrl+C spares %q", name, ran, uncut)
		}
	}
}

func TestEnrollSaysThatTheDiskIsStillOpen(t *testing.T) {
	t.Parallel()

	machine := again(t, func(machine *owned) { machine.fake.failing = "umount" })
	if !errors.Is(machine.failure, errProgram) {
		t.Errorf("Enroll() = %v, want %v", machine.failure, errProgram)
	}
	machine.checkClosed(t, closes(machine.paths))
}

func TestEnrollKeepsTheOlderBackups(t *testing.T) {
	t.Parallel()

	machine := again(t, func(machine *owned) {
		write(t, machine.keys+"/backup/1/db.esl", "the first")
		write(t, machine.keys+"/keys/custom/KEK/microsoft-2023.der", "an older one")
	})
	if machine.failure != nil {
		t.Fatal(machine.failure)
	}
	if content := read(t, machine.keys+"/backup/1/db.esl"); content != "the first" {
		t.Errorf("the first backup is now %q", content)
	}
	machine.checkBackup(t, "2")
	if copied := machine.copied(t); copied != microsoft {
		t.Errorf("the folder of sbctl holds %q, want %q", copied, microsoft)
	}
}

func TestEnrollStopsWhenItCannotKeepABackup(t *testing.T) {
	t.Parallel()

	machine := again(t, func(machine *owned) {
		if folderErr := os.Mkdir(machine.keys+"/backup", 0o500); folderErr != nil {
			t.Error(folderErr)
		}
	})
	if !errors.Is(machine.failure, fs.ErrPermission) {
		t.Errorf("Enroll() = %v, want %v", machine.failure, fs.ErrPermission)
	}
	if slices.ContainsFunc(machine.fake.ran, enrolls) {
		t.Errorf("Enroll() added a key with no backup: %q", machine.fake.ran)
	}
}

func (machine *owned) checkClosed(t *testing.T, want []string) {
	t.Helper()

	var closed []string
	for _, run := range machine.ran() {
		if strings.HasPrefix(run, "umount ") || strings.HasPrefix(run, "cryptsetup close ") {
			closed = append(closed, run)
		}
	}
	if !slices.Equal(closed, want) {
		t.Errorf("Enroll() closed %q, want %q", closed, want)
	}
}

func (machine *owned) checkConfig(t *testing.T) {
	t.Helper()

	settings := "keydir: " + machine.keys + "/keys\nguid: " + machine.keys +
		"/GUID\nfiles_db: " + machine.keys + "/files.json\nbundles_db: " + machine.keys +
		"/bundles.json\n"
	if configs := slices.Compact(machine.fake.configs); !slices.Equal(configs, []string{settings}) {
		t.Errorf("sbctl read %q, want %q", configs, settings)
	}
}

func (machine *owned) checkUntouched(t *testing.T, want error) {
	t.Helper()

	if !errors.Is(machine.failure, want) {
		t.Errorf("Enroll() = %v, want %v", machine.failure, want)
	}
	opened := slices.Concat(opens(machine.paths), closes(machine.paths))
	if ran := machine.ran(); !slices.Equal(ran, opened) {
		t.Errorf("Enroll() ran %q, want %q", ran, opened)
	}
	if _, statErr := os.Stat(machine.keys + "/backup"); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("Enroll() kept the keys of a firmware it did not change: %v", statErr)
	}
}

func (machine *owned) holds(t *testing.T, system string) {
	t.Helper()

	machine.remove(t, "/nix")
	profiles := machine.paths.Target + "/nix/var/nix/profiles"
	if folderErr := os.MkdirAll(profiles, privateFolder); folderErr != nil {
		t.Fatal(folderErr)
	}
	for link, target := range map[string]string{
		"system": "system-7-link", "system-7-link": "/nix/store/0a1b-nixos-system-" + system,
	} {
		if linkErr := os.Symlink(target, profiles+"/"+link); linkErr != nil {
			t.Fatal(linkErr)
		}
	}
}

func (machine *owned) remove(t *testing.T, name string) {
	t.Helper()

	if removeErr := os.RemoveAll(machine.paths.Target + name); removeErr != nil {
		t.Fatal(removeErr)
	}
}

func TestEnrollAsksWhichOfTwoDisksOfMonadOS(t *testing.T) {
	t.Parallel()

	for typed, want := range map[string][]string{
		"":    {"", "2) Large, 2.1 TB, SSD, /dev/sda"},
		"1\n": {"cryptsetup open /dev/nvme0n1p1 opened", "passphrase: Fast, 1.0 TB"},
		"2\n": {"cryptsetup open /dev/sda3 opened", "passphrase: Large, 2.1 TB"},
	} {
		machine := owner(t, func(machine *owned) {
			machine.addOldDisk("")
			machine.fake.answers["lsblk"] = strings.ReplaceAll(
				machine.fake.answers["lsblk"], "disk-main-system", "system",
			)
		})
		var shown strings.Builder
		started := installer(machine.fake, nil, machine.paths)
		started.person = terminal.New(strings.NewReader(typed), &shown, nil)
		failure := started.Enroll(t.Context(), "trial")
		opened := slices.DeleteFunc(slices.Clone(machine.fake.ran), func(run string) bool {
			return !strings.HasPrefix(run, "cryptsetup open")
		})
		if strings.Join(opened, "") != want[0] || !strings.Contains(shown.String(), want[1]) {
			t.Errorf("after %q, Enroll() = %v, opened %q, said %q", typed, failure, opened, &shown)
		}
	}
}

func TestEnrollStopsWithNoDiskOfMonadOS(t *testing.T) {
	t.Parallel()

	machine := again(t, func(machine *owned) {
		machine.fake.answers["lsblk"] = strings.Replace(
			machine.fake.answers["lsblk"], `"partlabel": "system"`, `"partlabel": "Windows"`, 1,
		)
	})
	if !errors.Is(machine.failure, errNoSystem) {
		t.Errorf("Enroll() = %v, want %v", machine.failure, errNoSystem)
	}
}

func again(t *testing.T, change func(machine *owned)) *owned {
	t.Helper()

	machine := owner(t, change)
	machine.failure = installer(
		machine.fake, machine.human, machine.paths,
	).Enroll(t.Context(), "trial")

	return machine
}

func closes(paths Paths) []string {
	return []string{
		"umount " + paths.Target + "/persist", "umount " + paths.Target + "/nix",
		"cryptsetup close opened",
	}
}

func opens(paths Paths) []string {
	mount := "mount --mkdir --options subvol=@"

	return []string{
		"lsblk --json --bytes --tree --output NAME,PATH,TYPE,TRAN,SIZE,LOG-SEC,VENDOR,MODEL," +
			"MOUNTPOINTS,PTTYPE,PARTTYPE,PARTLABEL,FSTYPE,LABEL,UUID",
		"udevadm info --query=property --property=DEVLINKS,ID_PATH,ID_SERIAL_SHORT" +
			" --name=/dev/nvme0n1",
		"cryptsetup open /dev/nvme0n1p1 opened",
		mount + "nix /dev/opened " + paths.Target + "/nix",
		mount + "persist /dev/opened " + paths.Target + "/persist",
	}
}

func owner(t *testing.T, change func(machine *owned)) *owned {
	t.Helper()

	machine := &owned{}
	machine.attempt = prepared(t, []func(tried *attempt){func(tried *attempt) {
		machine.attempt = tried
		machine.holds(t, "trial-27.05.1")
		tried.fake.answers["lsblk"] = strings.Replace(
			tried.fake.answers["lsblk"], "disk-main-ESP", "system", 1,
		)
		for name, list := range map[string]*string{
			"db/db": &machine.allowed, "KEK/KEK": &machine.exchange,
		} {
			common := map[string]string{"db/db": "Database Key", "KEK/KEK": "Key Exchange Key"}
			certificate := firmwaretest.Certificate(t, common[name])
			*list = firmwaretest.List(firmwaretest.Maker, certificate)
			write(t, tried.keys+"/keys/"+name+".pem", string(pem.EncodeToMemory(
				&pem.Block{Type: "CERTIFICATE", Bytes: []byte(certificate)},
			)))
		}
		change(machine)
	}})

	return machine
}
