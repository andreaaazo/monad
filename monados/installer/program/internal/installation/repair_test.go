// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/andreaaazo/monad/monados/installer/program/internal/layout"
)

const (
	bootRoots = "/nix/var/nix/gcroots/monad-boot"
	enterMenu = "nixos-enter --root "
	inSystem  = " -- /nix/var/nix/profiles/system/sw/bin/"
	oldOne    = "/nix/store/0a1b-nixos-system-trial-27.05.1"
	otherOne  = "/nix/store/9z8y-nixos-system-trial-27.05.1"
	thirdOne  = "/nix/store/5c6d-nixos-system-trial-27.05.1"
	triedOne  = "/nix/store/7e8f-nixos-system-trial-27.05.1"

	ofTheServer = "age1pq1trial\n"
	partOfTrial = "/nix/store/3c-etc/etc/monad/"

	reaches = ", a device of your folder: it reaches the sealed copies here, and nothing else\n"

	unrepaired = "No file of the server was changed. Once the cause is gone, run again:" +
		" installer repair trial"
	halfRepaired = `The repair of trial had begun. Its files are whole, and it starts with
the version from before or with the new one. Once the cause is gone, run again:
installer repair trial`
)

func TestRepairReadsTheLastVersionWhileItIsMounted(t *testing.T) {
	t.Parallel()

	server := mending(t, func(server *owned) {
		lacking()(t, server)
		nix := server.paths.Target + "/nix"
		server.fake.watch = func(run string) {
			if run != "umount "+nix {
				return
			}
			if hideErr := os.Rename(nix, nix+".unmounted"); hideErr != nil {
				t.Error(hideErr)
			}
		}
	})
	if server.failure != nil {
		t.Errorf("Repair() = %v", server.failure)
	}
}

func TestRepairKnowsADiskOfTheHostByEachOfItsNames(t *testing.T) {
	t.Parallel()

	const slow = "/dev/disk/by-id/ata-Slow_1"
	server := mending(t, func(server *owned) {
		server.replace(udevadm+"/dev/sda", slow, slow+"_longer "+slow)
	})
	if server.failure != nil {
		t.Errorf("Repair() = %v", server.failure)
	}
}

func TestRepairWritesANewVersionAndErasesNothing(t *testing.T) {
	t.Parallel()

	server := mending(t, func(*owned) {})
	if server.failure != nil {
		t.Fatal(server.failure)
	}
	const mountStart = "mount --mkdir --options umask=0077 /dev/disk/by-id/"
	target := server.paths.Target
	server.checkOrder(t, []string{
		"mdadm --assemble --run /dev/md/system /dev/mapper/part-sda2 " + quickPart,
		"cryptsetup open --key-file - /dev/md/system opened",
		"mount --mkdir --options subvol=@persist,nodiscard /dev/opened " + target + "/persist",
		"chroot " + target + " " + oldOne + "/sw/bin/bash -c " + keysScript + " bash " + oldOne,
		"chroot " + target + " " + otherOne + "/sw/bin/bash -c " + keysScript + " bash " + otherOne,
		"umount " + target + "/persist",
		"umount " + target + "/nix",
		"nix build --no-link --print-out-paths /system.drv^out",
		"mount --mkdir --options subvol=@root,nodiscard /dev/mapper/system " + target,
		mountStart + "ata-Slow_1-part1 " + target + "/boot/esp-0",
		mountStart + "nvme-Quick_2-part1 " + target + "/boot/esp-1",
		"loadkeys it",
		"mkpasswd --method=yescrypt --stdin",
		"nixos-install --root " + target + " --system /system --no-root-password --no-channel-copy",
		"sysctl --write vm.drop_caches=3",
		server.verifies("/boot/esp-0", "monados/a/parameters"),
		server.verifies("/boot/esp-1", "monados/a/parameters"),
		"ssh-keygen -l -f " + target + "/persist/keys/ssh_host_ed25519_key",
		"umount " + target + "/boot/esp-1",
		"umount " + target,
		"cryptsetup close opened",
		"mdadm --stop --quiet /dev/md/system",
	})
	server.attempt.checkClosed(t)
	server.checkSaid(t, []string{
		"\nThe files of trial are those of this ISO.", "\nThe recovery passphrase of this server",
		"None of them is erased: the files\nof the server stay as they are. The password of alice",
		"Keys that enter from now on:\n" + shownOf("K") + ", desk\n" + shownOf("N") + ", laptop\n" +
			shownOf("P") + ", phone\n" + shownOf("T") + ", tablet\n" + shownOf("W") + ", work\n" +
			"Keys that enter no more:\n  none\nType repair to go on;",
		"\nDone. trial starts with the new version. The log of this repair is kept at" +
			" /persist/installer.log.\n" + takeOut + "reboot\nIf you turned Secure Boot off for" +
			" this stick, turn it on again in the settings of the firmware.\nThen, from your own" +
			" computer: ssh alice@ADDRESS", identity + "\nIf the disks moved to another PC, its" +
			" firmware lacks their keys. Before the reboot, run:\ninstaller enroll trial",
	})
	if server.ranOne(enterMenu) {
		t.Errorf("no key leaves, and Repair() retired in %q", server.fake.ran)
	}
	if server.ranOne("/format") || server.ranOne("sfdisk") {
		t.Errorf("Repair() erased a disk in %q", server.fake.ran)
	}
}

func TestRepairReadsEachVersionOnceAndKeepsWhatItWrites(t *testing.T) {
	t.Parallel()

	server := mending(t, func(server *owned) {
		write(t, server.paths.Target+"/persist/passwords/alice.new", "cut short")
	})
	reads := strings.Count(strings.Join(server.fake.ran, "\n"), "\nchroot ")
	if server.failure != nil || reads != 4 {
		t.Errorf("Repair() = %v, and reads %d versions, not each once", server.failure, reads)
	}
	target := server.paths.Target
	password := target + "/persist/passwords/alice"
	if _, statErr := os.Stat(password + ".new"); !errors.Is(statErr, fs.ErrNotExist) ||
		read(t, password) != aHash(43) {
		t.Errorf("the password is %q, and beside it %v", read(t, password), statErr)
	}
	if read(t, target+"/persist/installer.log") != "the log" {
		t.Error("the log is not on the disks")
	}
}

func TestRepairWritesOnTheSecondDiskWhenTheFirstIsAway(t *testing.T) {
	t.Parallel()

	server := mending(t, func(server *owned) {
		server.replace("lsblk", `"sda", "type": "disk"`, `"sda", "type": "rom"`)
	})
	if server.failure != nil {
		t.Fatal(server.failure)
	}
	server.checkOrder(t, []string{
		"mount --mkdir --options umask=0077 /dev/disk/by-id/nvme-Quick_2-part1 " +
			server.paths.Target + "/boot/esp-1",
		server.verifies("/boot/esp-1", "monados/a/parameters"),
	})
	if strings.Contains(strings.Join(server.fake.ran, "\n"), "ata-Slow_1") {
		t.Errorf("Repair() used the disk that is away in %q", server.fake.ran)
	}
}

func TestRepairLetsNoVersionStartThatLetsALostKeyIn(t *testing.T) {
	t.Parallel()

	for name, trial := range losses() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			server := mending(t, trial.change)
			if server.failure != nil {
				t.Fatal(server.failure)
			}
			server.checkSaid(t, []string{trial.said})
			last := server.verifies(
				fmt.Sprintf("/boot/esp-%d", trial.starts-1),
				"monados/a/parameters",
			)
			enters := enterMenu + server.paths.Target + inSystem
			server.checkOrder(t, []string{
				last, enters + "monad-boot retire",
				enters + "nix-env --profile /nix/var/nix/profiles/system --delete-generations old",
			})
			if server.ranOne(
				server.verifies("/boot/esp-1", "monados/boot.cfg"),
			) != (trial.starts == 2) {
				t.Errorf("Repair() read the wrong starts back in %q", server.fake.ran)
			}
		})
	}
}

func TestRepairCountsADeviceOfTheFolderAsNoLostKey(t *testing.T) {
	t.Parallel()

	for name, trial := range devices() {
		server := losing(t, func(server *owned) {
			server.holdsKeys(oldOne, trial.held)
			server.decide(t, func(decided *plan) { decided.Signers = trial.signers })
			server.unplug()
		})
		if server.failure != nil {
			t.Fatal(server.failure)
		}
		server.checkSaid(t, trial.said)
		if server.ranOne(enterMenu) != trial.retires ||
			server.ranOne(writeKeyRun+"of=") != trial.retires {
			t.Errorf("%s, and Repair() ran %q", name, server.fake.ran)
		}
	}
}

func TestRepairRetiresTheVersionsOfTheBootThatItDoesNotFind(t *testing.T) {
	t.Parallel()

	remakes := func(links map[string]string) func(roots string) error {
		return func(roots string) error {
			failure := errors.Join(os.RemoveAll(roots), os.Mkdir(roots, privateFolder))
			for name, version := range links {
				failure = errors.Join(failure, os.Symlink(version, roots+"/"+name))
			}

			return failure
		}
	}
	for name, hides := range map[string]func(roots string) error{
		"at another path": func(roots string) error {
			return os.Rename(roots, roots+"-moved")
		},
		"never written":              os.RemoveAll,
		"empty":                      remakes(nil),
		"cut before those of a disk": remakes(map[string]string{"newest-3": oldOne}),
		"cut while the second disk was out": remakes(
			map[string]string{"newest-3": oldOne, "0-a": oldOne, "0-b": oldOne},
		),
	} {
		server := mending(t, func(server *owned) {
			server.holdsKeys(oldOne, linesOf("", "K")+linesOf("restrict ", "D", "K"))
			server.fake.answers["chroot "+server.paths.Target+" "+otherOne] = keyOf("L") + "\n"
			server.decide(t, func(decided *plan) { decided.Signers = []string{keyOf("D")} })
			if hideErr := hides(server.paths.Target + bootRoots); hideErr != nil {
				t.Fatal(hideErr)
			}
		})
		told := shownOf("D") + reaches + "Keys that enter no more:\n" + unreadText
		if server.failure != nil || !server.says(told+"The versions from") ||
			!server.ranOne(enterMenu+server.paths.Target+inSystem+"monad-boot retire") {
			t.Errorf("%s: Repair() = %v, says %q, after %q",
				name, server.failure, server.human.said, server.fake.ran)
		}
	}
}

func TestTheKeysOfAVersionAreReadByItsShell(t *testing.T) {
	t.Parallel()

	version := t.TempDir()
	folder := version + "/etc/ssh/authorized_keys.d/"
	for name, content := range map[string]string{
		"alice": keyOf("A") + "\n" + keyOf("B") + "\n\n", "alice.gid": "+0\n",
		"alice.mode": "0444\n", "alice.uid": "+0\n", "bob": keyOf("C") + "\n",
	} {
		write(t, folder+name, content)
	}
	reads := func() (string, error) {
		//nolint:gosec // The test writes the folder that the shell reads.
		printed, readErr := exec.CommandContext(
			t.Context(), bash, "-c", keysScript, bash, version,
		).Output()

		return string(printed), readErr
	}
	want := keyOf("A") + "\n" + keyOf("B") + "\n" + keyOf("C") + "\n"
	if found, readErr := reads(); readErr != nil || found != want {
		t.Errorf("the shell reads %q, %v, want %q", found, readErr, want)
	}
	chmod(t, folder+"alice", 0)
	if found, readErr := reads(); readErr == nil {
		t.Errorf("the shell reads %q, and cannot read alice", found)
	}
	drop(t, folder)
	if found, readErr := reads(); readErr == nil {
		t.Errorf("the shell reads %q, and there is no folder", found)
	}
}

func TestRepairStopsBeforeItWrites(t *testing.T) {
	t.Parallel()

	for told, change := range map[string]func(t *testing.T, server *owned){
		"open the system: opened: the program failed": func(_ *testing.T, server *owned) {
			server.fake.failing = "cryptsetup open"
		},
		"the data of this host are invented": func(_ *testing.T, server *owned) {
			server.fake.answers["nix-instantiate"] = `{"placeholder": true}`
		},
		"the disk here is of another host: it holds": func(t *testing.T, server *owned) {
			t.Helper()
			server.holds(t, "pair-27.05.1")
		},
		"neither this ISO nor the disks have the files of this host: build the one of this" +
			" host, iso-NAME, in the folder that has them": lacking(
			partOfTrial + "hosts/trial/host.nix",
		),
		"in the folder that has them\nstat people: no such file or directory": lacking(
			partOfTrial + "people",
		),
		"this host is not a server": func(t *testing.T, server *owned) {
			t.Helper()
			server.decide(t, func(decided *plan) { decided.Server = nil })
		},
		"agree: Slow, 1.0 TB, SSD or hard disk, /dev/disk/by-id/ata-Slow_1, is disk 1 of": func(
			t *testing.T, server *owned,
		) {
			t.Helper()
			server.decide(t, func(decided *plan) { slices.Reverse(decided.Server.Layout.Disks) })
		},
		"do not agree: Quick, 1.0 TB, NVMe SSD, /dev/disk/by-id/nvme-Quick_2, is disk 2 of": func(
			t *testing.T, server *owned,
		) {
			t.Helper()
			server.decide(t, func(decided *plan) {
				decided.Server.Layout.Disks = decided.Server.Layout.Disks[:1]
			})
		},
		"ssh-keygen does not read each key": func(_ *testing.T, server *owned) {
			server.fake.answers["chroot"] = "not a key\n"
		},
		"ask before the repair: stopped": func(_ *testing.T, server *owned) {
			server.human.types = answering(recovery, "it", "yes")
		},
	} {
		server := mending(t, func(server *owned) { change(t, server) })
		if failure := fmt.Sprint(server.failure); !strings.Contains(failure, told) ||
			!strings.HasSuffix(failure, unrepaired) {
			t.Errorf("Repair() = %q, want %q", failure, told)
		}
		if server.fake.failing == "" {
			server.attempt.checkClosed(t)
		}
		if server.ranOne("nixos-install") || server.hasPassword() {
			t.Errorf("%q, and Repair() went on: %q", told, server.fake.ran)
		}
	}
}

func TestRepairTakesTheFilesThatTheISOLacksFromTheLastVersion(t *testing.T) {
	t.Parallel()

	server := mending(t, func(server *owned) {
		write(t, carried(server.paths)+"/people/alice/person.nix", "from the ISO")
		lacking()(t, server)
	})
	if server.failure != nil {
		t.Fatal(server.failure)
	}
	want := map[string]string{
		"hosts/trial/facter.json": "from the last version",
		"hosts/trial/host.nix":    "from the last version",
		"hosts/trial/key.pub":     ofTheServer,
		"people/alice/person.nix": "from the ISO",
		"people/alice/wifi.sops":  "from the last version",
	}
	got := make(map[string]string)
	for name := range want {
		got[name] = read(t, server.paths.Working+"/"+name)
	}
	names := append(
		under("hosts/trial/", filesIn(t, server.paths.Working+"/hosts/trial")),
		under("people/alice/", filesIn(t, server.paths.Working+"/people/alice"))...,
	)
	if !maps.Equal(got, want) || !slices.Equal(names, slices.Sorted(maps.Keys(want))) {
		t.Errorf("Repair() works on %q, of %q, want %q", got, names, want)
	}
	server.checkSaid(
		t, []string{"\nThis ISO has no files of trial: those of its last version are used."},
	)
}

func TestRepairNamesTheKeyThatTheServerHolds(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]func(t *testing.T, server *owned){
		"the ISO has another":      keyOfTheISO,
		"the ISO lacks it":         func(*testing.T, *owned) {},
		"the ISO lacks the host":   lacking(),
		"no version reads":         lackingHere(oldOne),
		"an install forgot it":     forgetting,
		"the folder does not read": unreadable,
		"a repair was stopped":     repairedBefore,
	} {
		server := mending(t, func(server *owned) { change(t, server) })
		if server.failure != nil {
			t.Fatalf("%s, and Repair() = %v", name, server.failure)
		}
		persist := server.paths.Target + "/persist"
		server.checkOrder(t, []string{
			"mount --mkdir --options subvol=@persist,nodiscard /dev/opened " + persist,
			"age-keygen -y " + persist + "/keys/age.txt", "umount " + persist,
		})
		server.checkKey(t, name, ofTheServer)
	}
}

func TestRepairNamesNoKeyWhenTheServerHoldsNoneThatReads(t *testing.T) {
	t.Parallel()

	const other = "AGE-SECRET-KEY-PQ-1TRIAL"
	for name, printed := range map[string]string{
		"it is missing":        "",
		"it prints nothing":    "\n",
		"it is of two keys":    ofTheServer + ofTheServer,
		"it is of other kind":  "age1trial\n",
		"it has a capital":     "age1pq1triaL\n",
		"a word stands beside": "age1pq1trial desk\n",
		"its end is missing":   "age1pq1trial",
		"it is another half":   other + "\n",
	} {
		server := mending(t, func(server *owned) {
			server.fake.answers["age-keygen -y"] = printed
			if printed != "" {
				keyOfTheISO(t, server)

				return
			}
			lacking()(t, server)
			server.fake.failing, server.fake.failure = "age-keygen -y", exitError(1)
		})
		if server.failure != nil || server.says(other) {
			t.Errorf("%s, and Repair() = %v, said %q", name, server.failure, server.human.said)
		}
		server.checkKey(t, name, "")
	}
}

func TestRepairStopsWhenNothingSaysWhetherTheKeyReads(t *testing.T) {
	t.Parallel()

	for name, failure := range map[string]error{
		"age-keygen does not start": errProgram, "age-keygen is killed": exitError(-1),
	} {
		server := mending(t, func(server *owned) {
			keyOfTheISO(t, server)
			server.fake.failing, server.fake.failure = "age-keygen -y", failure
		})
		if !errors.Is(server.failure, failure) ||
			!strings.HasSuffix(fmt.Sprint(server.failure), unrepaired) || server.hasPassword() {
			t.Errorf("%s, and Repair() = %v", name, server.failure)
		}
		server.checkKey(t, name, "from the ISO")
	}
}

func TestRepairReadsBackTheSlotOfTheVersionItWrote(t *testing.T) {
	t.Parallel()

	second := mending(t, func(server *owned) {
		for _, start := range []string{"/boot/esp-0", "/boot/esp-1"} {
			slot := server.paths.Target + start + "/monados/"
			for _, name := range []string{"grub.cfg", "initrd", "kernel", "parameters"} {
				write(t, slot+"b/"+name, "toplevel=/system\n")
				write(t, slot+"b/"+name+".sig", "signed")
			}
			write(t, slot+"a/parameters", "toplevel=/older\n")
		}
	})
	if second.failure != nil {
		t.Fatal(second.failure)
	}
	for _, name := range []string{"grub.cfg", "initrd", "kernel", "parameters"} {
		if !second.ranOne(second.verifies("/boot/esp-1", "monados/b/"+name)) {
			t.Errorf("Repair() does not read %s back in %q", name, second.fake.ran)
		}
	}
}

func TestRepairReadsBackTheVersionItWrote(t *testing.T) {
	t.Parallel()

	unread := mending(t, func(server *owned) {
		chmod(t, server.paths.Target+"/boot/esp-0/monados/a/parameters", 0)
	})
	if !errors.Is(unread.failure, fs.ErrPermission) {
		t.Errorf("Repair() = %v, want %v", unread.failure, fs.ErrPermission)
	}

	neither := mending(t, func(server *owned) {
		server.lets(oldOne, "L")
		write(t, server.paths.Target+"/boot/esp-1/monados/a/parameters", "toplevel=/systems\n")
	})
	told := "in /boot/esp-1: no version there is the one just written /system\n" + halfRepaired
	if !strings.HasSuffix(fmt.Sprint(neither.failure), told) || neither.ranOne(enterMenu) {
		t.Errorf("Repair() = %q after %q", neither.failure, neither.fake.ran)
	}
}

func TestAPasswordWithNoRoomLeavesTheOlderOne(t *testing.T) {
	t.Parallel()

	target := os.Getenv("MONAD_TEST_TARGET")
	todo := &job{
		Installation: &Installation{paths: Paths{Target: target}},
		plan:         &plan{Password: "/password"}, password: []byte(aHash(43)),
	}
	if target != "" {
		full := &syscall.Rlimit{Cur: 1, Max: 1}
		if limitErr := syscall.Setrlimit(syscall.RLIMIT_FSIZE, full); limitErr != nil {
			t.Fatal(limitErr)
		}
		if !errors.Is(todo.writePassword(t.Context()), syscall.EFBIG) {
			t.Error("writePassword() found room")
		}

		return
	}

	target = t.TempDir()
	write(t, target+"/password", "the older one")
	//nolint:gosec // It is this test again, in a process with no room.
	alone := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")
	alone.Env = append(os.Environ(), "MONAD_TEST_TARGET="+target)
	if printed, runErr := alone.Output(); runErr != nil ||
		read(t, target+"/password") != "the older one" {
		t.Errorf("%v, the password is %q: %s", runErr, read(t, target+"/password"), printed)
	}
}

func TestRepairIsNotDoneWhenAProgramFailsAfterTheYes(t *testing.T) {
	t.Parallel()

	for _, failing := range []string{"nixos-install", "nixos-enter", "ssh-keygen -l -f /"} {
		server := mending(t, func(server *owned) {
			server.lets(oldOne, "L")
			server.fake.failing, server.fake.failure = failing, syscall.ENOSPC
		})
		failure := fmt.Sprint(server.failure)
		if !errors.Is(server.failure, syscall.ENOSPC) || server.says("\nDone.") ||
			strings.Contains(failure, noMemory) || !strings.HasSuffix(failure, halfRepaired) {
			t.Errorf("when %s fails, Repair() = %q", failing, failure)
		}
	}
}

func TestRepairClosesTheServerAtEachFault(t *testing.T) {
	t.Parallel()

	stopped := 0
	for turn := 1; turn == 1 || stopped == turn-1; turn++ {
		stop := &fault{turn: turn}
		server := mending(t, func(server *owned) {
			server.lets(oldOne, "L")
			server.fake.stop, server.human.stop = stop, stop
		})
		server.attempt.checkClosed(t)
		if stop.at != "" {
			stopped++
		}
		failure := fmt.Sprint(server.failure)
		if strings.Contains(failure, "run again: installer repair") &&
			strings.Contains(failure, halfRepaired) != server.hasPassword() {
			t.Errorf("%q failed, and Repair() = %q", stop.at, failure)
		}
	}
	if stopped < 40 {
		t.Errorf("Repair() has only %d steps", stopped)
	}
}

func TestCtrlCInARepairLeavesNothingOpen(t *testing.T) {
	t.Parallel()

	for _, cutAt := range []string{"cryptsetup open", "nix build", "nixos-install"} {
		ctx, cut := context.WithCancel(t.Context())
		server := mendingUntil(ctx, t, func(server *owned) {
			server.fake.watch = func(run string) {
				if strings.HasPrefix(run, cutAt) {
					cut()
				}
			}
		})
		if !errors.Is(server.failure, context.Canceled) || !server.ranOne(cutAt) {
			t.Errorf("cut at %s, Repair() = %v", cutAt, server.failure)
		}
		server.attempt.checkClosed(t)
	}
}

func keyOf(letter string) string { return "ssh-ed25519 " + strings.Repeat(letter, 43) }

func linesOf(options string, letters ...string) string {
	lines := make([]string, 0, len(letters))
	for _, letter := range letters {
		lines = append(lines, options+keyOf(letter)+"\n")
	}

	return strings.Join(lines, "")
}

func shownOf(letter string) string { return "  SHA256:" + strings.Repeat(letter, 43) }

func (machine *owned) hasPassword() bool {
	_, statErr := os.Stat(machine.paths.Target + "/persist/passwords/alice")

	return statErr == nil
}

func (machine *owned) lets(version string, letters ...string) {
	machine.holdsKeys(version, linesOf("", letters...))
}

func (machine *owned) holdsKeys(version, keys string) {
	delete(machine.fake.answers, "chroot")
	for _, each := range []string{oldOne, otherOne, thirdOne, triedOne} {
		machine.fake.answers["chroot "+machine.paths.Target+" "+each] = keyOf("K") + "\n"
	}
	machine.fake.answers["chroot "+machine.paths.Target+" "+version] = keys
}

func (machine *owned) decide(t *testing.T, change func(decided *plan)) {
	t.Helper()

	var decided plan
	if err := json.Unmarshal([]byte(machine.fake.answers["nix eval"]), &decided); err != nil {
		t.Fatal(err)
	}
	change(&decided)
	//nolint:gosec // It is the name of a file, and not a password.
	encoded, encodeErr := json.Marshal(decided)
	if encodeErr != nil {
		t.Fatal(encodeErr)
	}
	machine.fake.answers["nix eval"] = string(encoded)
}

func drop(t *testing.T, folder string) {
	t.Helper()

	if removeErr := os.RemoveAll(folder); removeErr != nil {
		t.Fatal(removeErr)
	}
}

func answering(passphrase, keyboard, word string) func(question string) string {
	return func(question string) string {
		switch {
		case strings.Contains(question, "Type repair"):
			return word
		case strings.Contains(question, "recovery passphrase"):
			return passphrase
		case strings.Contains(question, "keyboard you type on"):
			return keyboard
		default:
			return question
		}
	}
}

type serverPlan = server

type loss struct {
	change func(server *owned)
	said   string
	starts int
}

func losses() map[string]loss {
	const menu = "The versions from before still let them in, so they leave the disks in use now," +
		"\nand a spare one at the next start: the menu cannot go back to them.\n"

	return map[string]loss{
		"with each disk": {
			func(server *owned) { server.lets(oldOne, "K", "L") },
			shownOf("L") + "\n" + menu + "Type repair", 2,
		},
		"with one disk out": {
			func(server *owned) {
				server.lets(otherOne, "L")
				server.unplug()
			}, shownOf("L") + "\n" + menu + "OUT:\n  disk 2: nvme-Quick_2, not here\n" +
				awaySaid + "Type repair", 1,
		},
		"when a version does not read": {
			func(server *owned) {
				server.fake.failing = "chroot " + server.paths.Target + " " + oldOne
			},
			"no more:\n" + unreadText + menu + "Type repair", 2,
		},
		"when that version is in the first slot of a disk": {
			func(server *owned) { server.lets(otherOne, "L") }, shownOf("L") + "\n" + menu, 2,
		},
		"when that version is in the second slot of a disk": {
			func(server *owned) { server.lets(thirdOne, "L") }, shownOf("L") + "\n" + menu, 2,
		},
		"when that version is on trial on a disk": {
			func(server *owned) { server.lets(triedOne, "L") }, shownOf("L") + "\n" + menu, 2,
		},
		"when another version does not read": {
			func(server *owned) {
				server.lets(thirdOne, "L")
				server.fake.failing = "chroot " + server.paths.Target + " " + oldOne
			}, "no more:\n" + shownOf("L") + "\n" + unreadText + menu, 2,
		},
	}
}

type carrying struct {
	signers []string
	held    string
	said    []string
	retires bool
}

func devices() map[string]carrying {
	const (
		leaving = "Keys that enter no more:\n"
		menu    = "\nThe versions from before still let them in"
	)
	device := []string{keyOf("D")}

	return map[string]carrying{
		"nothing changed": {
			device, linesOf("", "K") + linesOf("restrict ", "D", "K"),
			[]string{shownOf("D") + reaches + leaving + noneText + "Type repair"},
			false,
		},
		"a device is out of the folder": {
			nil, linesOf("", "K") + linesOf("restrict ", "D", "K"),
			[]string{"\n" + leaving + shownOf("D") + menu},
			true,
		},
		"a key is lost, and a device stays": {
			device, linesOf("", "K", "L") + linesOf("restrict ", "D", "K", "L"),
			[]string{shownOf("D") + reaches + leaving + shownOf("L") + menu},
			true,
		},
		"a device has a key of the person": {
			[]string{keyOf("K")},
			linesOf("", "K") + linesOf("restrict ", "K"),
			[]string{
				shownOf("K") + ", desk\n",
				shownOf("K") + reaches + leaving + noneText + "Type repair",
			},
			false,
		},
		"a device has no more the key of the person": {
			device, linesOf("", "D", "K") + linesOf("restrict ", "D", "K"),
			[]string{shownOf("D") + reaches + leaving + shownOf("D") + menu},
			true,
		},
	}
}

func linkVersions(t *testing.T, roots string) {
	t.Helper()

	linkErr := errors.Join(
		os.MkdirAll(roots, privateFolder), os.Symlink(otherOne, roots+"/0-a"),
		os.Symlink(thirdOne, roots+"/1-b"), os.Symlink(triedOne, roots+"/1-trial"),
		os.Symlink(otherOne, roots+"/newest-2"),
	)
	if linkErr != nil {
		t.Fatal(linkErr)
	}
}

func (machine *owned) checkKey(t *testing.T, name, want string) {
	t.Helper()

	got := ""
	if slices.Contains(filesIn(t, machine.paths.Working+"/hosts/trial"), keyFile) {
		got = read(t, machine.paths.Working+"/"+hostKey)
	}
	isTold := slices.Contains(machine.human.said, `
The key that opens the secrets of trial, /persist/keys/age.txt on its disks, is missing or
damaged: the new version opens none. The first update that gives it one stops, and says how to make
the key again.`)
	if got != want || isTold != (want == "") {
		t.Errorf("%s: Repair() has the key %q, want %q, and said %q", name, got, want,
			machine.human.said)
	}
}

func keyOfTheISO(t *testing.T, server *owned) {
	t.Helper()

	write(t, carried(server.paths)+"/"+hostKey, "from the ISO")
}

func lackingHere(place string) func(t *testing.T, server *owned) {
	return func(t *testing.T, server *owned) {
		t.Helper()
		drop(t, server.paths.Target+place)
	}
}

// forgetting is an installation that stops at its first question, before the erase.
func forgetting(t *testing.T, server *owned) {
	t.Helper()

	keyOfTheISO(t, server)
	human := &person{word: "no"}
	stopped := installer(server.fake, human, server.paths).Install(t.Context(), "trial")
	_, statErr := os.Stat(server.paths.Working + "/" + hostKey)
	if stopped == nil || !errors.Is(statErr, fs.ErrNotExist) || server.ranOne("/format") {
		t.Fatalf("Install() = %v, and the key of the ISO: %v", stopped, statErr)
	}
	server.fake.ran = nil
}

func lacking(places ...string) func(t *testing.T, server *owned) {
	return func(t *testing.T, server *owned) {
		t.Helper()
		drop(t, carried(server.paths)+"/hosts/trial")
		for _, place := range places {
			drop(t, server.paths.Target+place)
		}
	}
}

// unreadable is the folder of the person, which a repair has no need to open.
func unreadable(t *testing.T, server *owned) {
	t.Helper()

	folder := server.paths.Target + machineFolder
	chmod(t, folder, 0)
	t.Cleanup(func() { chmod(t, folder, privateFolder) })
}

// repairedBefore is a repair stopped before this one, in the same start of the ISO, when the
// server had another key.
func repairedBefore(t *testing.T, server *owned) {
	t.Helper()

	server.fake.answers["age-keygen -y"] = "age1pq1before\n"
	human := &person{types: answering(recovery, "it", "no")}
	before := installer(server.fake, human, server.paths).Repair(t.Context(), "trial")
	if before == nil || read(t, server.paths.Working+"/"+hostKey) != "age1pq1before\n" {
		t.Fatalf("Repair() = %v, and the key is another", before)
	}
	server.fake.answers["age-keygen -y"], server.fake.ran = ofTheServer, nil
}

func under(folder string, names []string) []string {
	for place, name := range names {
		names[place] = folder + name
	}

	return names
}

func linkPart(t *testing.T, target string) {
	t.Helper()

	linkErr := errors.Join(
		os.MkdirAll(target+oldOne, privateFolder),
		os.Symlink("/nix/store/3c-etc/etc", target+oldOne+"/etc"),
	)
	for _, name := range []string{
		"hosts/trial/facter.json", "hosts/trial/host.nix", "hosts/trial/key.pub",
		"people/alice/person.nix", "people/alice/wifi.sops",
	} {
		stored := "/nix/store/3c-" + filepath.Base(name)
		write(t, target+"/persist/monad/"+name, "from the installation")
		write(t, target+stored, "from the last version")
		write(t, target+partOfTrial+name+".mode", "0444")
		linkErr = errors.Join(linkErr, os.Symlink(stored, target+partOfTrial+name))
	}
	if linkErr != nil {
		t.Fatal(linkErr)
	}
}

func mending(t *testing.T, change func(server *owned)) *owned {
	t.Helper()

	return mendingUntil(t.Context(), t, change)
}

func mendingUntil(ctx context.Context, t *testing.T, change func(server *owned)) *owned {
	t.Helper()

	server := owner(t, func(server *owned) {
		hold(server.attempt)
		target := server.paths.Target
		linkVersions(t, target+bootRoots)
		for _, start := range []string{"/boot/esp-0", "/boot/esp-1"} {
			writeStart(t, target+start)
			write(t, target+start+"/monados/turn", "turn=1798568420")
			write(t, target+start+"/monados/b/kernel", "cut short")
		}
		write(t, carried(server.paths)+"/hosts/trial/host.nix", "from the ISO")
		linkPart(t, target)
		server.fake.answers["chroot"] = keyOf("K") + "\n"
		server.fake.answers["loadkeys"], server.fake.answers[writeKeyRun] = "", ""
		server.fake.answers["nix-instantiate"] = `{"role": {"server": {}}}`
		server.fake.answers["blkid"] = "/dev/sdd1\n"
		server.fake.answers["ssh-keygen -l"] = "256 " + identity + " no comment (ED25519)\n"
		partner := "/dev/disk/by-id/nvme-Quick_2"
		server.decide(t, func(decided *plan) {
			decided.Starts, decided.Menu = []string{"/boot/esp-0", "/boot/esp-1"}, false
			decided.Enter = map[string]string{
				"laptop": keyOf("N"), "desk": keyOf("K"), "work": keyOf("W"),
				"phone": keyOf("P"), "tablet": keyOf("T"),
			}
			decided.Mounts = []Mount{
				{Device: "/dev/mapper/system", Options: "subvol=@root", Path: "/"},
				{
					Device:  "/dev/disk/by-id/ata-Slow_1-part1",
					Options: "umask=0077",
					Path:    "/boot/esp-0",
				},
				{
					Device:  "/dev/disk/by-id/nvme-Quick_2-part1",
					Options: "umask=0077",
					Path:    "/boot/esp-1",
				},
			}
			decided.Server = &serverPlan{
				Layout: &layout.Layout{
					Partner: &layout.Partner{Device: partner},
					Disks: []layout.Disk{
						{Device: "/dev/disk/by-id/ata-Slow_1", Set: "fast"},
						{Device: partner, Set: "none"},
					},
				},
			}
		})
		server.human.types = answering(recovery, "it", "repair")
		server.fake.key = "the lost key"
		server.fake.slots = slots{"0": server.fake.key, "1": recovery}
		change(server)
	})
	server.failure = installer(
		server.fake, server.human, server.paths,
	).Repair(ctx, "trial")

	return server
}
