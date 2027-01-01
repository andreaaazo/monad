// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/installer/program/internal/firmware"
	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
	"github.com/andreaaazo/monad/monados/installer/program/internal/terminal"
)

const (
	leftUntouched = "\nIn this run no disk was touched." +
		" Once the cause is gone, run again: installer install trial"
	leftErased = `
The erase of the disks had started: what they held may be lost.
trial is not installed. Once the cause is gone, run again: installer install trial
It finds the files of this host in WORKING, until this machine turns off.
Only the passphrase and the recovery keys of the last run open its disks.`
	leftWhole = `
trial is installed, and starts from its disks.
Remove the USB stick and run: reboot

After the first login your folder is /persist/monad, with the files of trial. Whenever you want
the newest release, run: nh os switch --update
If another PC or disk has your folder too, bring what this one lacks, as your other
hosts and your secrets, and from then on change this folder alone:
  cp --recursive --update=none <the other folder>/. /persist/monad`
)

const typedTwice = "same\n" + "same\n" + ownPassphrase + "\n" + ownPassphrase + "\n"

type fault struct {
	at    string
	after []string
	turn  int
}

func (stop *fault) next(met string) error {
	if stop == nil {
		return nil
	}

	stop.turn--
	if stop.turn == 0 {
		stop.at = met

		return errProgram
	}
	if stop.at != "" {
		stop.after = append(stop.after, met)
	}

	return nil
}

// onwards is what ran after the error, less the stop of the agent that gpg leaves behind.
func (stop *fault) onwards() []string {
	if !strings.HasPrefix(stop.at, gnupgProgram+" ") {
		return stop.after
	}
	if len(stop.after) == 0 || !strings.HasSuffix(stop.after[0], " --kill gpg-agent") {
		return append([]string{"with gpg-agent, which still runs"}, stop.after...)
	}

	return stop.after[1:]
}

func TestInstallGoesNoFurtherThanAnError(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]func(tried *attempt){
		"with Secure Boot on":  func(*attempt) {},
		"with Secure Boot off": func(tried *attempt) { tried.variables[setupVariable] = "\x00" },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			eachStop(t, func(stop *fault) error {
				tried := install(t, change, answers(true), func(tried *attempt) {
					tried.fake.stop, tried.human.stop = stop, stop
				})
				tried.checkLeft(t, stop)

				return tried.failure
			})
		})
	}
}

func TestPrepareGoesNoFurtherThanAnError(t *testing.T) {
	t.Parallel()

	told := "\nIn this run no disk was touched." +
		" Once the cause is gone, run again: installer prepare trial"
	eachStop(t, func(stop *fault) error {
		fake, human, paths := trial(t)
		fake.stop, human.stop, fake.unknown = stop, stop, `"owner"`
		failure := errors.Join(installer(fake, human, paths).Prepare(t.Context(), "trial"))
		if len(stop.after) != 0 {
			t.Errorf("after %q failed, Prepare() went on with %q", stop.at, stop.after)
		}
		if stop.at != "" && !strings.HasSuffix(fmt.Sprint(failure), told) {
			t.Errorf("%q failed, and Prepare() = %q, want %q", stop.at, failure, told)
		}

		return failure
	})
}

func TestEnrollOnlyClosesTheDiskAfterAnError(t *testing.T) {
	t.Parallel()

	eachStop(t, func(stop *fault) error {
		machine := again(t, func(machine *owned) {
			machine.fake.stop, machine.human.stop = stop, stop
		})
		closing := closes(machine.paths)
		if slices.ContainsFunc(stop.after, func(run string) bool {
			return !slices.Contains(closing, run)
		}) {
			t.Errorf("after %q failed, Enroll() went on with %q", stop.at, stop.after)
		}

		told := ": the program failed\nNo disk was erased." +
			" Once the cause is gone, run again: installer enroll trial"
		if slices.Contains(closing, stop.at) {
			told = "the disk is still open: restart this machine before anything else:" +
				" the program failed"
		}
		if stop.at != "" && !strings.HasSuffix(fmt.Sprint(machine.failure), told) {
			t.Errorf("%q failed, and Enroll() = %q, want %q", stop.at, machine.failure, told)
		}

		return machine.failure
	})
}

func TestInstallSaysWhyItTouchedNoDisk(t *testing.T) {
	t.Parallel()

	for told, change := range map[string]func(tried *attempt){
		`ask before erasing: stopped. To choose other disks, remove this file:
  WORKING/hosts/trial/host.nix`: func(tried *attempt) { tried.human.word = "y" },
		`check the room on the disk: the main disk is too small: Fast, 1.0 TB, NVMe SSD.
This host needs 1100 GB for its system, /boot and the swap file, which takes twice
the RAM with hibernation. To choose other disks, remove this file:
  WORKING/hosts/trial/host.nix`: func(tried *attempt) {
			tried.fake.answers["nix eval"] = strings.Replace(
				tried.fake.answers["nix eval"], "1048575", "1048576", 1,
			)
		},
		noDisk + "/dev/disk/by-id/nvme-gone": func(tried *attempt) {
			tried.fake.answers["nix eval"] = strings.ReplaceAll(
				tried.fake.answers["nix eval"], "nvme-Fast_1", "nvme-gone",
			)
		},
	} {
		tried := install(t, change)
		want := strings.Replace(told, "WORKING", tried.paths.Working, 1) + leftUntouched
		if failure := fmt.Sprint(tried.failure); failure != want {
			t.Errorf("Install() = %q, want %q", failure, want)
		}
	}
}

func TestInstallCallsTheStickDamagedOnlyWhenAFileOfItIs(t *testing.T) {
	t.Parallel()

	const damaged = "is damaged: write the ISO again, on another stick"
	for said, told := range map[string]string{
		"path '/nix/store/a' was modified! expected hash":   damaged,
		"error: reading '/nix/store/a': Input/output error": damaged,
		"error: opening '/nix/store/a': Too many open files": "could not be checked:" +
			" if it keeps failing, write the ISO on another stick",
	} {
		tried := install(t, func(tried *attempt) {
			tried.fake.failing, tried.fake.failure = "nix store", stateError(said)
		})
		want := "check the USB stick: the USB stick " + told + ": " + said + leftUntouched
		if got := fmt.Sprint(tried.failure); got != want {
			t.Errorf("Install() = %q, want %q", got, want)
		}
	}
}

func TestInstallErasesTheDisksOnlyAfterTheWholeWord(t *testing.T) {
	t.Parallel()

	for _, answer := range []string{"", "y", "yes", "Erase", "eras", "erased"} {
		tried := install(t, func(tried *attempt) { tried.human.word = answer })
		if !errors.Is(tried.failure, errStopped) || slices.Contains(tried.fake.ran, "/format") {
			t.Errorf("after %q, Install() = %v", answer, tried.failure)
		}
	}
}

func TestAWorkstationSaysWhatEachDiskHoldsBeforeTheErase(t *testing.T) {
	t.Parallel()

	const fast = "  Fast, 1.0 TB, NVMe SSD\n     /dev/disk/by-id/nvme-Fast_1\n" +
		"     serial number: 1\n     holds now: "
	for held, trial := range map[string]struct {
		change func(tried *attempt)
		beside string
	}{
		`ext4 "PHOTOS"`:      {change: holds(`"fstype": "ext4", "label": "PHOTOS"`)},
		"locked files":       {change: holds(behindLUKS)},
		"nothing recognized": {change: holds(`"fstype": null`)},
		`btrfs "FAMILY"`: {
			change: func(tried *attempt) {
				holds(ofTheSet)(tried)
				beside(t, ofTheSet, "")(tried)
				chooseBoth(tried)
			},
			beside: "  Twin, 2.0 TB, SSD or hard disk\n     " + twinLink +
				"\n     serial number: SDY\n     holds now: btrfs \"FAMILY\"\n",
		},
		"partitions of an unknown kind": {
			change: hasTwoDisks,
			beside: "  Large, 2.1 TB, SSD, SATA port 2 of controller 00:17.0\n" +
				"     /dev/disk/by-id/scsi-2\n     holds now: a monadOS: \n",
		},
	} {
		tried := install(t, trial.change)
		asked := "\nEverything on these disks will be lost:\n" + fast + held + "\n" + trial.beside +
			"Type erase to go on, anything else to stop: "
		if tried.failure != nil || tried.lastQuestion() != asked {
			t.Errorf(
				"of %s, Install() = %v, and asks %q", held, tried.failure, tried.lastQuestion(),
			)
		}
	}
}

func TestInstallErasesNoTwinOfADiskThatIsUnplugged(t *testing.T) {
	t.Parallel()

	for typed, told := range map[string]string{
		"\n":                             "Number: type one of the numbers",
		"1\n" + typedTwice + "no\n":      "Everything on these disks will be lost",
		"\n2\n1\n" + typedTwice + "no\n": "Everything on these disks will be lost",
	} {
		fake, _, paths := trial(t)
		write(t, filepath.Join(carried(paths), hostNix), "the host")
		fake.answers[readNix+"the host"] = `{"role": {"workstation": {"disks": {"main":
			{"device": "/dev/disk/by-id/nvme-Fast_GONE"}}}}, "stateVersion": "27.05"}`

		var shown strings.Builder
		started := installer(fake, nil, paths)
		started.image.Schema.Fields["role"] = withADisk()
		started.person = terminal.New(
			strings.NewReader(typed), &shown, func(context.Context, bool) error { return nil },
		)
		failure := fmt.Sprint(started.Install(t.Context(), "trial"))
		if slices.Contains(fake.ran, "/format") || !strings.HasSuffix(failure, leftUntouched) {
			t.Errorf("after %q, Install() = %q, and ran %q", typed, failure, fake.ran)
		}

		unseen := slices.DeleteFunc(
			[]string{
				told,
				"nvme-Fast_GONE for itself alone",
				"1) Fast, 1.0 TB, NVMe SSD, nvme-Fast_1",
			},
			func(want string) bool { return strings.Contains(shown.String(), want) },
		)
		if len(unseen) > 0 {
			t.Errorf("after %q, Install() shows %q, without %q", typed, shown.String(), unseen)
		}
	}
}

func TestInstallReadsTheDisksAgainBeforeItAsks(t *testing.T) {
	t.Parallel()

	plugIn := func(tried *attempt) {
		tried.fake.watch = func(run string) {
			if strings.HasPrefix(run, "nix store verify") {
				tried.fake.watch = nil
				tried.addOldDisk("DEVLINKS=/dev/disk/by-id/nvme-Fast_1")
			}
		}
	}
	want := "find the disks again: no disk of this machine has, for itself alone, the name" +
		" /dev/disk/by-id/nvme-Fast_1" + leftUntouched
	for role, tried := range map[string]*attempt{
		"server": serve(t, plugIn), "workstation": install(t, plugIn),
	} {
		if failure := fmt.Sprint(tried.failure); failure != want ||
			strings.Contains(strings.Join(tried.human.said, ""), "Type erase") {
			t.Errorf("twin, %s: Install() = %q, after %q", role, failure, tried.human.said)
		}
	}
}

func TestInstallHashesThePasswordThatWasTyped(t *testing.T) {
	t.Parallel()

	tried := install(t)
	if tried.failure != nil || tried.fake.hashed != "secret" {
		t.Errorf("Install() = %v, and hashed %q", tried.failure, tried.fake.hashed)
	}
}

func TestInstallTouchesNoDiskWithoutAWholeHash(t *testing.T) {
	t.Parallel()

	for name, printed := range map[string]string{
		"nothing":                 "",
		"an empty line":           "\n",
		"a failure of crypt":      "*0\n",
		"a hash cut by a letter":  aHash(42),
		"a hash with one more":    aHash(44),
		"a hash with no end":      strings.TrimSuffix(aHash(43), "\n"),
		"a hash after a line":     "\n" + aHash(43),
		"two hashes":              aHash(43) + aHash(43),
		"a letter no hash has":    strings.Replace(aHash(43), "h", "!", 1),
		"another kind of hash":    strings.Replace(aHash(43), "$y$", "$6$", 1),
		"a salt one letter long":  strings.Replace(aHash(43), "s", strings.Repeat("s", 66), 1),
		"no setting of the hash":  strings.Replace(aHash(43), "j9T", "", 1),
		"a hash without its salt": strings.Replace(aHash(43), strings.Repeat("s", 22)+"$", "", 1),
	} {
		tried := install(t, func(tried *attempt) { tried.fake.answers["mkpasswd"] = printed })
		told := "ask for the password: " + errNoHash.Error() + leftUntouched
		if fmt.Sprint(tried.failure) != told {
			t.Errorf("after %s, Install() = %q, want %q", name, tried.failure, told)
		}
		if slices.Contains(tried.fake.ran, "/format") {
			t.Errorf("after %s, Install() erased the disks", name)
		}
	}
}

func TestInstallTakesEachHashThatOpensALogin(t *testing.T) {
	t.Parallel()

	for name, salt := range map[string]string{
		"the longest salt": strings.Repeat("s", 86),
		"no salt":          "",
		"every letter":     "./AZaz09",
	} {
		printed := strings.Replace(aHash(43), strings.Repeat("s", 22), salt, 1)
		printed = strings.Replace(printed, strings.Repeat("h", 8), "./AZaz09", 1)
		tried := install(t, func(tried *attempt) { tried.fake.answers["mkpasswd"] = printed })
		if tried.failure != nil {
			t.Errorf("with %s, Install() = %v", name, tried.failure)
		}
	}
}

func TestInstallStopsWhenItCannotCopyTheWholeFolder(t *testing.T) {
	t.Parallel()

	tried := install(t, func(tried *attempt) {
		file := filepath.Join(carried(tried.paths), flakeFile)
		if modeErr := os.Chmod(file, 0); modeErr != nil {
			t.Error(modeErr)
		}
	})
	if !errors.Is(tried.failure, fs.ErrPermission) ||
		!strings.HasSuffix(tried.failure.Error(), leftUntouched) {
		t.Errorf("Install() = %q, want %q", tried.failure, leftUntouched)
	}
	_, statErr := os.Stat(tried.paths.Working)
	if !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("a part of the folder stands for the whole: %v", statErr)
	}
}

func TestInstallCopiesTheFolderAgainAfterACut(t *testing.T) {
	t.Parallel()

	tried := install(t, func(tried *attempt) {
		write(t, tried.paths.Working+".partial/"+flakeFile, "cut")
	})
	if tried.failure != nil {
		t.Fatal(tried.failure)
	}
	if copied := read(t, tried.paths.Working+"/"+flakeFile); copied != "the flake" {
		t.Errorf("the folder holds %q, from the copy that was cut", copied)
	}
}

func TestInstallWritesNoStartWithoutTheWholeFolder(t *testing.T) {
	t.Parallel()

	for told, change := range map[string]func(tried *attempt){
		"copy the folder: open ": func(tried *attempt) {
			write(t, tried.paths.Target+machineFolder+flakeFile, "a file")
		},
		"copy the folder: give it to alice: ": func(tried *attempt) {
			person := fmt.Sprintf(`"user":%d`, os.Getuid())
			tried.fake.answers["nix eval"] = strings.Replace(
				tried.fake.answers["nix eval"], person, `"user":0`, 1,
			)
		},
	} {
		tried := install(t, change)
		failure, left := fmt.Sprint(tried.failure), tried.erased()
		if !strings.HasPrefix(failure, told) || !strings.HasSuffix(failure, left) {
			t.Errorf("Install() = %q, want %q and %q", failure, told, left)
		}
		if slices.ContainsFunc(tried.fake.ran, func(run string) bool {
			return strings.HasPrefix(run, "nixos-install ")
		}) {
			t.Errorf("without the whole repository, Install() ran %q", tried.fake.ran)
		}
	}
}

func TestInstallStopsWhenItCannotWriteWhatTheSystemNeeds(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]func(tried *attempt){
		"no folder of the passwords": func(tried *attempt) {
			write(t, tried.paths.Target+"/persist/passwords", "a file")
		},
		"no password": func(tried *attempt) {
			write(t, tried.paths.Target+"/persist/passwords/alice/file", "in a folder")
		},
		"no folder of the keys": func(tried *attempt) {
			write(t, tried.paths.Target+"/persist/keys", "a file")
		},
		"no key of the machine": func(tried *attempt) { tried.fake.keyless = true },
		"no public key": func(tried *attempt) {
			tried.fake.format = func() error {
				return os.Mkdir(tried.paths.Working+"/"+hostKey, privateFolder)
			}
		},
		"no folder of the keys of the boot": func(tried *attempt) {
			write(t, tried.keys+"/gnupg", "a file")
		},
		"no list of the mounts": func(tried *attempt) {
			delete(tried.system(t), "proc/self/mountinfo")
		},
	} {
		tried := install(t, change)
		left := tried.erased()
		if !strings.HasSuffix(fmt.Sprint(tried.failure), left) {
			t.Errorf("with %s, Install() = %v, want %q", name, tried.failure, left)
		}
	}
}

func TestEnrollStopsOnAFirmwareItCannotRead(t *testing.T) {
	t.Parallel()

	machine := again(t, func(machine *owned) { machine.variables[dbVariable] = "cut" })
	told := "check the keys of the firmware: read db: "
	if !strings.HasPrefix(fmt.Sprint(machine.failure), told) {
		t.Errorf("Enroll() = %v, want %q", machine.failure, told)
	}
	machine.checkUntouched(t, machine.failure)
}

func TestEnrollSaysToRestartWhenItStopsWithTheDiskOpen(t *testing.T) {
	t.Parallel()

	machine := again(t, func(machine *owned) {
		machine.fake.failing, machine.fake.refusing = "cryptsetup close", "--partial db"
	})
	told := "enroll the keys of the boot: trial is installed, and starts with Secure Boot off:" +
		" the program failed\nNo disk was erased. Once the cause is gone, run again: installer" +
		" enroll trial\nthe disk is still open: restart this machine before anything else:" +
		" the program failed"
	if failure := fmt.Sprint(machine.failure); failure != told {
		t.Errorf("Enroll() = %q, want %q", failure, told)
	}
}

func TestInstallEnrollsNoKeyWhereAFileStands(t *testing.T) {
	t.Parallel()

	for _, folder := range []string{"backup", "keys/custom", "keys/custom/KEK"} {
		tried := install(t, func(tried *attempt) { write(t, tried.keys+"/"+folder, "a file") })
		if !errors.Is(tried.failure, ErrLogKept) || slices.ContainsFunc(tried.fake.ran, enrolls) {
			t.Errorf("with a file at %s, Install() = %v", folder, tried.failure)
		}
	}
}

func TestInstallEnrollsNoKeyWithoutTheOneOfMicrosoft(t *testing.T) {
	t.Parallel()

	tried := install(t, func(tried *attempt) {
		if folderErr := os.MkdirAll(tried.keys+"/keys/custom", privateFolder); folderErr != nil {
			t.Error(folderErr)
		}
		if folderErr := os.Mkdir(tried.keys+"/keys/custom/KEK", 0o500); folderErr != nil {
			t.Error(folderErr)
		}
	})
	if !errors.Is(tried.failure, fs.ErrPermission) ||
		slices.ContainsFunc(tried.fake.ran, enrolls) {
		t.Errorf("Install() = %v, after %q", tried.failure, tried.fake.ran)
	}
}

func TestNoKeyIsEnrolledWhenAListIsNotKept(t *testing.T) {
	t.Parallel()

	fake, human, paths := trial(t)
	keys := "/keys"
	todo := &job{
		Installation: installer(fake, human, paths),
		firmware:     &firmware.Keys{Lists: map[string][]byte{"missing/db": nil}},
		plan:         &plan{Keys: &keys},
	}
	if keepErr := todo.addKeys(t.Context()); !errors.Is(keepErr, fs.ErrNotExist) ||
		len(fake.ran) != 0 {
		t.Errorf("addKeys() = %v, after %q", keepErr, fake.ran)
	}
}

func (tried *attempt) checkLeft(t *testing.T, stop *fault) {
	t.Helper()

	left, rest := tried.left(stop.at), ""
	if stop.at == enrolledText || strings.HasPrefix(stop.at, "sync ") || enrolls(stop.at) {
		left, rest = "\nthe log is kept on the disk", tried.human.said[len(tried.human.said)-1]
	}
	if after := strings.Join(stop.onwards(), "\n"); after != rest {
		t.Errorf("after %q failed, Install() went on with %q", stop.at, after)
	}
	if stop.at != "" && !strings.HasSuffix(fmt.Sprint(tried.failure), left) {
		t.Errorf("%q failed, and Install() = %q, want %q", stop.at, tried.failure, left)
	}
	_, statErr := os.Stat(tried.paths.Target + "/persist/installer.log")
	if kept := statErr == nil; stop.at != "" && errors.Is(tried.failure, ErrLogKept) != kept {
		t.Errorf("%q failed, the log is kept: %t, and Install() = %q", stop.at, kept, tried.failure)
	}
}

func hasTwoDisks(tried *attempt) {
	tried.addOldDisk("DEVLINKS=/dev/disk/by-id/scsi-2\nID_PATH=pci-0000:00:17.0-ata-2.0")
	tried.replace(
		"nix eval", `["/dev/disk/by-id/nvme-Fast_1"`,
		`["/dev/disk/by-id/nvme-Fast_1","/dev/disk/by-id/scsi-2"`,
	)
}

func (tried *attempt) left(stopped string) string {
	done := func(program string) bool {
		return slices.ContainsFunc(tried.fake.ran, func(run string) bool {
			return run != stopped && strings.HasPrefix(run, program)
		})
	}

	switch {
	case !slices.ContainsFunc(tried.fake.ran, func(run string) bool {
		return run == "/format" || run == formatServer
	}):
		return leftUntouched
	case !done(tried.verifies("/boot", "kernels/linux")):
		return tried.erased()
	default:
		return leftWhole
	}
}

func (tried *attempt) erased() string {
	return strings.ReplaceAll(leftErased, "WORKING", tried.paths.Working)
}

const mostSteps = 200

func eachStop(t *testing.T, try func(stop *fault) error) {
	t.Helper()

	for turn := 1; turn <= mostSteps; turn++ {
		stop := &fault{turn: turn}
		failure := try(stop)
		if stop.at == "" {
			if failure != nil || turn == 1 {
				t.Errorf("after %d stops, the whole run gives %v", turn-1, failure)
			}

			return
		}
		if !errors.Is(failure, errProgram) {
			t.Errorf("%q failed, and the run gives %v", stop.at, failure)
		}
	}
	t.Errorf("the run has more than %d steps", mostSteps)
}

func withADisk() *schema.Field {
	field := &schema.Field{Kind: schema.Text}
	for _, name := range []string{"device", "main", "disks"} {
		field = &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{name: field}}
	}

	return &schema.Field{
		Kind: schema.Variant, Fields: map[string]*schema.Field{"workstation": field},
	}
}
