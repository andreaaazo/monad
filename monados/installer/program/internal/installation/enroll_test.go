// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/andreaaazo/monad/monados/installer/program/internal/firmware/firmwaretest"
)

const (
	dbVariable    = "db-d719b2cb-3d3a-4596-a3bc-dad00e67656f"
	dbxVariable   = "dbx-d719b2cb-3d3a-4596-a3bc-dad00e67656f"
	kekVariable   = "KEK-8be4df61-93ca-11d2-aa0d-00e098032b8c"
	setupVariable = "SetupMode-8be4df61-93ca-11d2-aa0d-00e098032b8c"
	microsoft     = "the key of Microsoft"
)

type attempt struct {
	failure   error
	fake      *programs
	human     *person
	variables firmwaretest.Variables
	paths     Paths
	keys      string
	wrong     int
}

func TestInstallAddsItsKeysToThoseOfTheFirmware(t *testing.T) {
	t.Parallel()

	for name, trial := range map[string]struct {
		change func(tried *attempt)
		option string
		copied string
	}{
		"without Microsoft's key of 2023": {func(*attempt) {}, " --custom", microsoft},
		"with Microsoft's key of 2023": {
			func(tried *attempt) {
				tried.variables[kekVariable] += entry(t, "Microsoft Corporation KEK 2K CA 2023")
			}, "", "",
		},
		"with the one that another monadOS left": {
			func(tried *attempt) {
				tried.variables[kekVariable] += firmwaretest.List(
					firmwaretest.Custom,
					firmwaretest.Certificate(t, "Microsoft Corporation KEK 2K CA 2023"),
				)
			}, "", "",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tried := install(t, trial.change)
			if tried.failure != nil {
				t.Fatal(tried.failure)
			}
			tried.checkBackup(t, "1")
			tried.checkEnrolled(t, trial.option)
			if copied := tried.copied(t); copied != trial.copied {
				t.Errorf("the folder of sbctl holds %q, want %q", copied, trial.copied)
			}
		})
	}
}

func TestInstallLeavesTheFirmwareAloneWhenItHasNoUse(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]func(tried *attempt){
		"no Secure Boot": func(tried *attempt) { clear(tried.variables) },
		"a host without the boot slice": func(tried *attempt) {
			withoutBoot(t, tried.fake)
			tried.variables[setupVariable] = "\x00"
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tried := install(t, change)
			tried.checkNotEnrolled(t)
			if said := strings.Join(tried.human.said, "\n"); strings.Contains(said, "irmware") {
				t.Errorf("Install() spoke of the firmware: %q", said)
			}
		})
	}
}

func TestInstallLeavesSecureBootOffOnlyOnAYes(t *testing.T) {
	t.Parallel()

	for name, trial := range map[string]struct {
		change func(tried *attempt)
		steps  string
	}{
		"not in Setup Mode": {
			func(tried *attempt) { tried.variables[setupVariable] = "\x00" },
			"  1. If Windows is on this PC, keep its BitLocker recovery key at hand.\n" +
				"  2. In the settings of the firmware, delete the Platform Key (PK) alone",
		},
		"not in Setup Mode, with another monadOS": {
			func(tried *attempt) {
				tried.variables[setupVariable] = "\x00"
				tried.variables[dbVariable] += entry(t, "Database Key")
			},
			"sudo sbctl reset --partial db",
		},
		"no key of the maker": {
			func(tried *attempt) { delete(tried.variables, dbxVariable) },
			"  1. In the settings of the firmware, restore the factory keys.\n",
		},
	} {
		again := "\n  3. Start from this USB stick again, and run: installer install trial\n"
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			steps := []string{trial.steps, withoutQuestion, again}
			refused := install(t, trial.change, answers(false))
			refused.checkSaid(t, steps)
			refused.checkStopped(t)

			accepted := install(t, trial.change, answers(true))
			accepted.checkSaid(t, steps)
			accepted.checkNotEnrolled(t)
		})
	}
}

func TestInstallStopsOnTheKeysOfAnotherMonadOS(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]func(tried *attempt){
		"in the KEK": func(tried *attempt) {
			tried.variables[kekVariable] += entry(t, "Key Exchange Key")
		},
		"with no key of the maker": func(tried *attempt) {
			tried.variables[kekVariable] += entry(t, "Key Exchange Key")
			delete(tried.variables, dbxVariable)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tried := install(t, change, answers(true))
			tried.checkStopped(t)
			tried.checkSaid(t, []string{
				"\n  1. If that monadOS still starts, run there:\n" +
					"       sudo sbctl reset --partial db" +
					" --cert-files /persist/keys/sbctl/keys/db/db.pem\n",
				"sudo sbctl reset --partial KEK" +
					" --cert-files /persist/keys/sbctl/keys/KEK/KEK.pem\n",
				"\n     Then, in the settings of the firmware," +
					" delete the Platform Key (PK) alone.\n",
				"\n  2. Only if it no longer starts, restore the factory keys in those settings," +
					" then delete\n     the PK alone. The factory keys drop each key and each" +
					" revoked program that an update\n     added since, and Windows may need one" +
					" of those keys.\n",
			})
			if slices.Contains(tried.human.said, withoutQuestion) {
				t.Error("Install() asked, where only the steps help")
			}
		})
	}
}

func TestInstallStopsBeforeTheEraseWithoutTheKeyOfMicrosoft(t *testing.T) {
	t.Parallel()

	tried := install(t, func(tried *attempt) {
		if removeErr := os.Remove(tried.paths.Working + ".der"); removeErr != nil {
			t.Error(removeErr)
		}
	})
	if !errors.Is(tried.failure, fs.ErrNotExist) || slices.Contains(tried.fake.ran, "/format") {
		t.Errorf("Install() = %v, after %q", tried.failure, tried.fake.ran)
	}
}

func TestInstallStopsBeforeTheEraseOnKeysItCannotRead(t *testing.T) {
	t.Parallel()

	tried := install(t, func(tried *attempt) { tried.variables[dbVariable] = "cut" })
	told := "check the keys of the firmware: read db: "
	if failure := fmt.Sprint(tried.failure); !strings.HasPrefix(failure, told) {
		t.Errorf("Install() = %q, want %q", failure, told)
	}
	if slices.Contains(tried.fake.ran, "/format") {
		t.Errorf("Install() erased the disk: %q", tried.fake.ran)
	}
}

func TestInstallAsksOnAFirmwareThatSbctlCannotKeep(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]func(tried *attempt){
		"alone": func(*attempt) {},
		"with another monadOS": func(tried *attempt) {
			tried.variables[kekVariable] += entry(t, "Key Exchange Key")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			foreign := func(tried *attempt) {
				tried.variables[dbVariable] += firmwaretest.Kind(strings.Repeat("k", 16), "a key")
			}
			told := []string{
				"The firmware of this PC holds a kind of key that monadOS cannot keep beside its" +
					" own, so it\ntakes none: monadOS starts with Secure Boot off only.",
				withoutQuestion,
			}
			refused := install(t, change, foreign, answers(false))
			refused.checkSaid(t, told)
			refused.checkStopped(t)

			accepted := install(t, change, foreign, answers(true))
			accepted.checkSaid(t, told)
			accepted.checkNotEnrolled(t)
		})
	}
}

func TestInstallKeepsTheLogWhenAKeyIsNotEnrolled(t *testing.T) {
	t.Parallel()

	tried := prepared(t, []func(tried *attempt){func(tried *attempt) {
		tried.fake.refusing = " enroll-keys "
	}})
	journal, openErr := os.OpenFile(tried.paths.Log, os.O_APPEND|os.O_WRONLY, 0)
	if openErr != nil {
		t.Fatal(openErr)
	}
	started := installer(tried.fake, tried.human, tried.paths)
	started.log = slog.New(slog.NewTextHandler(journal, nil))
	failure := errors.Join(started.Install(t.Context(), "trial"), journal.Close())
	if !errors.Is(failure, errProgram) {
		t.Errorf("Install() = %v, want %v", failure, errProgram)
	}
	told := "trial is installed, and starts with Secure Boot off: the program failed"
	if kept := read(t, tried.paths.Target+"/persist/installer.log"); !strings.Contains(kept, told) {
		t.Errorf("%q is not in the log %q", told, kept)
	}
	tried.checkSaid(t, []string{"Done. Remove the USB stick and run: reboot"})
}

func TestInstallSaysBothWhenTheLogIsNotKeptEither(t *testing.T) {
	t.Parallel()

	tried := install(t, func(tried *attempt) {
		tried.fake.refusing = " enroll-keys "
		if removeErr := os.Remove(tried.paths.Log); removeErr != nil {
			t.Error(removeErr)
		}
	})
	if !errors.Is(tried.failure, fs.ErrNotExist) || !errors.Is(tried.failure, errProgram) {
		t.Errorf("Install() = %v, want the log and the key", tried.failure)
	}
	if errors.Is(tried.failure, ErrLogKept) {
		t.Errorf("Install() = %v, and no log is on the disk", tried.failure)
	}
}

func TestInstallSaysThatTheSystemIsThereWhenAKeyIsNotEnrolled(t *testing.T) {
	t.Parallel()

	for refusing, enrolled := range map[string]bool{
		"sync ": false, "--partial db": true, "--partial KEK": true, "--partial PK": true,
	} {
		t.Run(refusing, func(t *testing.T) {
			t.Parallel()

			tried := install(t, func(tried *attempt) { tried.fake.refusing = refusing })
			told := "enroll the keys of the boot: trial is installed, and starts with Secure Boot" +
				" off: the program failed\nTo add its keys, start from this USB stick again, and" +
				" run: installer enroll trial\nthe log is kept on the disk"
			if failure := fmt.Sprint(tried.failure); failure != told {
				t.Errorf("Install() = %q, want %q", failure, told)
			}
			if slices.ContainsFunc(tried.fake.ran, enrolls) != enrolled {
				t.Errorf("Install() ran %q", tried.fake.ran)
			}
			tried.checkBackup(t, "1")
			if read(t, tried.paths.Target+"/persist/monad/"+hostKey) == "" {
				t.Error("the repository was not copied first")
			}
		})
	}
}

func (tried *attempt) addOldDisk(links string) {
	tried.fake.answers["lsblk"] = strings.TrimSuffix(tried.fake.answers["lsblk"], "]}") + `,
		{"name": "sda", "type": "disk", "tran": "virtio", "size": 2199023255552,
			"model": "Large", "children": [
				{"name": "sda1", "type": "part", "partn": 1, "partlabel": "disk-main-ESP"},
				{"name": "sda2", "type": "part", "partn": 2, "partlabel": "Windows"},
				{"name": "sda3", "type": "part", "partn": 3, "partlabel": "disk-main-system"}
			]}]}`
	tried.fake.answers["udevadm info --query=property --property=DEVLINKS,ID_PATH,ID_SERIAL_SHORT"+
		" --name=/dev/sda"] = links
}

func (tried *attempt) checkBackup(t *testing.T, number string) {
	t.Helper()

	for name, variable := range map[string]string{
		"KEK": kekVariable, "db": dbVariable, "dbx": dbxVariable,
	} {
		kept := tried.keys + "/backup/" + number + "/" + name + ".esl"
		if content := read(t, kept); content != tried.variables[variable] {
			t.Errorf("%s is %q, want %q", kept, content, tried.variables[variable])
		}
		if mode := modeOf(t, kept); mode != 0o400 {
			t.Errorf("%s has the mode %o, want 400", kept, mode)
		}
	}
	for _, folder := range []string{"/backup", "/backup/" + number} {
		if mode := modeOf(t, tried.keys+folder); mode != 0o700 {
			t.Errorf("%s has the mode %o, want 700", folder, mode)
		}
	}
}

func (tried *attempt) checkEnrolled(t *testing.T, option string) {
	t.Helper()

	enroll := "sbctl --config CONFIG enroll-keys --append --ignore-immutable --partial "
	want := []string{
		"sync --file-system " + tried.keys, enroll + "db", enroll + "KEK" + option, enroll + "PK",
	}
	ran := tried.ran()
	if last := ran[len(ran)-len(want):]; !slices.Equal(last, want) {
		t.Errorf("Install() ended with %q, want %q", last, want)
	}
	if configs := slices.Compact(tried.fake.configs); len(configs) != 1 {
		t.Errorf("sbctl made and enrolled the keys of %q", configs)
	}
}

func (tried *attempt) checkNotEnrolled(t *testing.T) {
	t.Helper()

	if tried.failure != nil {
		t.Fatal(tried.failure)
	}
	if slices.ContainsFunc(tried.fake.ran, enrolls) {
		t.Errorf("Install() enrolled the keys: %q", tried.fake.ran)
	}
	if _, statErr := os.Stat(tried.keys + "/backup"); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("Install() kept the keys of a firmware it did not change: %v", statErr)
	}
}

func (tried *attempt) checkSaid(t *testing.T, texts []string) {
	t.Helper()

	said := strings.Join(tried.human.said, "\n")
	for _, text := range texts {
		if !strings.Contains(said, text) {
			t.Errorf("%q is not in %q", text, said)
		}
	}
}

func (tried *attempt) checkStopped(t *testing.T) {
	t.Helper()

	if !errors.Is(tried.failure, errStopped) {
		t.Errorf("Install() = %v, want %v", tried.failure, errStopped)
	}
	if slices.ContainsFunc(tried.fake.ran, func(run string) bool {
		return strings.HasPrefix(run, "nix build") || run == "/format"
	}) {
		t.Errorf("Install() went on: %q", tried.fake.ran)
	}
}

func (tried *attempt) copied(t *testing.T) string {
	t.Helper()

	file := tried.keys + "/keys/custom/KEK/microsoft-2023.der"
	if _, statErr := os.Stat(file); errors.Is(statErr, fs.ErrNotExist) {
		return ""
	}
	if mode := modeOf(t, file); mode != 0o400 {
		t.Errorf("%s has the mode %o, want 400", file, mode)
	}

	return read(t, file)
}

func (tried *attempt) ran() []string {
	config := regexp.MustCompile(`--config \S+`)
	ran := make([]string, 0, len(tried.fake.ran))
	for _, run := range tried.fake.ran {
		ran = append(ran, config.ReplaceAllString(run, "--config CONFIG"))
	}

	return ran
}

func answers(agrees bool) func(tried *attempt) {
	return func(tried *attempt) { tried.human.agrees = &agrees }
}

func enrolls(run string) bool {
	return strings.Contains(run, " enroll-keys ")
}

func entry(t *testing.T, name string) string {
	t.Helper()

	return firmwaretest.List(firmwaretest.Maker, firmwaretest.Certificate(t, name))
}

func install(t *testing.T, changes ...func(tried *attempt)) *attempt {
	t.Helper()

	tried := prepared(t, changes)
	tried.failure = installer(tried.fake, tried.human, tried.paths).Install(t.Context(), "trial")

	return tried
}

func prepared(t *testing.T, changes []func(tried *attempt)) *attempt {
	t.Helper()

	fake, human, paths := trial(t)
	system, isMap := paths.System.(fstest.MapFS)
	if !isMap {
		t.Fatal("the system of the trial is not a map")
	}
	write(t, paths.Working+".der", microsoft)

	tried := &attempt{
		fake: fake, human: human, keys: paths.Target + "/persist/keys/sbctl", paths: paths,
		variables: firmwaretest.Shipped(t),
	}
	for _, change := range changes {
		change(tried)
	}
	tried.variables.Write(system)

	return tried
}

func withoutBoot(t *testing.T, fake *programs) {
	t.Helper()

	var decided plan
	if decodeErr := json.Unmarshal([]byte(fake.answers["nix eval"]), &decided); decodeErr != nil {
		t.Error(decodeErr)
	}
	decided.Keys, decided.Menu, decided.Starts = nil, false, nil
	//nolint:gosec // It is the name of a file, and not a password.
	encoded, encodeErr := json.Marshal(decided)
	if encodeErr != nil {
		t.Error(encodeErr)
	}
	fake.answers["nix eval"] = string(encoded)
}
