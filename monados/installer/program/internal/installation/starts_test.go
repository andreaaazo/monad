// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"testing/synctest"
	"time"
)

const leftOneStart = `
trial is installed and starts, but not from each of its disks yet. Once it is on, with the copy
whole, it lets every disk start it.
` + reached + takeOut + `reboot`

func TestInstallReadsEachStartBackFromTheDisk(t *testing.T) {
	t.Parallel()

	tried := install(t, func(tried *attempt) {
		tried.fake.answers["nix eval"] = strings.Replace(
			tried.fake.answers["nix eval"], `["/boot"]`, `["/boot","/other"]`, 1,
		)
		writeStart(t, tried.paths.Target+"/other")
	})
	if tried.failure != nil {
		t.Fatal(tried.failure)
	}

	want := tried.readsBack("/boot", "/other")
	system := slices.IndexFunc(tried.fake.ran, func(run string) bool {
		return strings.HasPrefix(run, "nixos-install ")
	})
	ran := tried.fake.ran[system+1:]
	enrolling := slices.Index(ran, "sync --file-system "+tried.keys)
	if enrolling < 0 || !slices.Equal(ran[:enrolling], want) {
		t.Errorf("after the system, Install() ran %q, want %q", ran, want)
	}
}

func TestInstallAsksNoMenuOfAMachineThatHasNone(t *testing.T) {
	t.Parallel()

	tried := install(t, func(tried *attempt) {
		tried.fake.answers["nix eval"] = strings.Replace(
			tried.fake.answers["nix eval"], `"menu":true`, `"menu":false`, 1,
		)
		remove(t, tried.paths.Target+"/boot/grub/grub.cfg")
		remove(t, tried.paths.Target+"/boot/grub/grub.cfg.sig")
	})
	if tried.failure != nil {
		t.Fatal(tried.failure)
	}
	if slices.Contains(tried.fake.ran, tried.verifies("/boot", "grub/grub.cfg")) {
		t.Errorf("Install() ran %q, which asks for a menu", tried.fake.ran)
	}
}

func TestInstallIsNotDoneWhenAStartReadsWrong(t *testing.T) {
	t.Parallel()

	for told, change := range map[string]func(tried *attempt, start string){
		"GRUB is not the one that was signed, in EFI/BOOT/BOOTX64.EFI": func(
			_ *attempt, start string,
		) {
			write(t, start+"/EFI/BOOT/BOOTX64.EFI", "unsigned")
		},
		"GRUB is not the one that was signed, in EFI/monados/grubx64.efi": func(
			_ *attempt, start string,
		) {
			write(t, start+"/EFI/monados/grubx64.efi", "")
		},
		"read GRUB: open ": func(_ *attempt, start string) {
			remove(t, start+"/EFI/monados/grubx64.efi")
		},
		"read the hash of GRUB: open ": func(_ *attempt, start string) {
			remove(t, start+"/EFI/monados/inputs")
		},
		"verify monados/a/kernel: the program failed": func(tried *attempt, start string) {
			tried.fake.refusing = start + "/monados/a/kernel.sig"
		},
		"verify kernels/linux: stat ": func(_ *attempt, start string) {
			remove(t, start+"/kernels/linux.sig")
		},
		"verify monados/a/initrd: stat ": func(_ *attempt, start string) {
			remove(t, start+"/monados/a/initrd.sig")
		},
		"verify grub/grub.cfg: stat ": func(_ *attempt, start string) {
			remove(t, start+"/grub/grub.cfg")
			remove(t, start+"/grub/grub.cfg.sig")
		},
		"list it: walk: open ": func(_ *attempt, start string) {
			chmod(t, start+"/grub", 0)
			t.Cleanup(func() { chmod(t, start+"/grub", privateFolder) })
		},
	} {
		tried := install(t, func(tried *attempt) { change(tried, tried.paths.Target+"/boot") })
		failure := fmt.Sprint(tried.failure)
		told = "read the start back: the disk does not give back what was written on it," +
			" in /boot: " + told
		if !strings.HasPrefix(failure, told) ||
			!strings.HasSuffix(failure, tried.erased()) {
			t.Errorf("Install() = %q, want %q and %q", failure, told, tried.erased())
		}
	}
}

func TestInstallOfAServerLeavesOutOnlyTheStartOfADiskThatStopped(t *testing.T) {
	t.Parallel()

	const (
		half    = "wait for the copy of the disks: "
		partner = "ata-SDA"
		first   = "nvme-Fast_1_1"
		whole   = "0 idle none"
	)
	for name, test := range map[string]struct {
		fast  string
		third string
		told  string
		gone  []string
		blank []string
	}{
		"its disk stopped": {
			fast: "1 idle none, faulty", blank: []string{"/other"}, told: half,
		},
		"its disk is unplugged": {
			fast: whole, gone: []string{partner}, blank: []string{"/other"}, told: half,
		},
		"its disk answers":       {fast: whole, blank: []string{"/other"}},
		"the other disk stopped": {fast: whole, gone: []string{first}, blank: []string{"/other"}},
		"two disks of three are unplugged": {
			fast: whole, gone: []string{first, partner}, blank: []string{"/boot", "/other"},
			third: "/third", told: half,
		},
		"no disk has a start": {
			fast: whole, gone: []string{first, partner}, blank: []string{"/boot", "/other"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tried := serveStarts(t, test.third, test.fast, test.blank, test.gone)
			told, left := cmp.Or(test.told, "read the start back: "), leftHalf
			if test.told == "" {
				left = tried.erasedServer()
			}
			if failure := fmt.Sprint(tried.failure); !strings.HasPrefix(failure, told) ||
				!strings.HasSuffix(failure, left) {
				t.Errorf("Install() = %q, want %q and %q", failure, told, left)
			}
		})
	}
}

//nolint:funlen // Each state of a disk that md still fills is one case.
func TestInstallLetsADiskStartTheServerOnceItHoldsTheSystem(t *testing.T) {
	t.Parallel()

	const (
		copied = "1 recover 1 / 2"
		each   = "let each disk start the server: "
		late   = "wait for the copy of the disks: "
		reads  = "read the start back: "
		text   = "The copy is whole."
		whole  = "0 idle none"
	)
	for name, test := range map[string]filled{
		"the copy ends in the wait": {
			system: []string{copied, whole}, writes: 2, runs: 2, said: text,
		},
		"a disk in reserve is filled too": {
			system: []string{copied + ", write_mostly,spare", whole},
			writes: 2, runs: 2, said: text,
		},
		"the copy ends after the program looked": {
			system: []string{copied, whole}, isSlow: true, writes: 2, runs: 2,
		},
		"the copy ends before the program looked": {
			system: []string{copied, whole}, isSlow: true, writes: 1, runs: 1,
		},
		"the owner stops waiting": {
			system: []string{copied}, isStopped: true, runs: 1, said: stopped,
		},
		"the second time, the start is not there": {
			system: []string{copied, whole}, runs: 2, told: each, left: leftOneStart,
		},
		"the second time, the program fails": {
			system: []string{copied, whole}, fails: 2, runs: 2,
			told: each + "the program failed", left: leftOneStart,
		},
		"the disk copied to dies in the second write": {
			system: []string{copied, whole}, dies: "ata-SDA_longer", runs: 2,
			told: each + halfCopied, left: stoppedWide + leftHalf,
		},
		"the disk copied from dies once the start is on the other": {
			system: []string{copied, whole}, dies: "nvme-Fast_1_1", writes: 2, runs: 2,
			told: each + halfCopied, left: stoppedFast + leftHalf,
		},
		"the disk copied from dies, and the other has no start": {
			system: []string{copied, whole}, dies: "nvme-Fast_1_1", fails: 2, runs: 2,
			told: each + "the program failed\n", left: stoppedFast + leftLost,
		},
		"its start is there, and lacks GRUB": {
			system: []string{copied, whole}, writes: 1, runs: 1, told: reads,
			lost: "/other/EFI/monados/grubx64.efi",
		},
		"the disk to copy from has no start": {
			system: []string{copied, whole}, writes: 1, runs: 1, told: reads,
			lost: "/boot/EFI/monados/inputs",
		},
		"the second time, the disk copied from has no start": {
			system: []string{copied, whole}, writes: 2, runs: 2, told: each,
			lost: "/boot/EFI/monados/inputs", left: leftOneStart,
		},
		"the owner stops the second reading": {
			system: []string{copied, whole}, isCut: true, writes: 2, runs: 2, told: each,
			left: leftServerWhole,
		},
		"the disk copied from dies, and the owner stops the reading of the other": {
			system: []string{copied, whole}, dies: "nvme-Fast_1_1", isCut: true, writes: 2,
			runs: 2, told: each, left: stoppedFast + leftHalf,
		},
		"the disk copied from dies, and the program fails once the other has its start": {
			system: []string{copied, whole}, dies: "nvme-Fast_1_1", fails: 2, writes: 2, runs: 2,
			told: each + "the program failed\n", left: stoppedFast + leftHalf,
		},
		"the disk copied from dies before the owner stops waiting": {
			system: []string{copied, "1 idle none, broken"}, isStopped: true, runs: 1,
			refusing: "/readable /dev/md0", told: late, left: leftLost,
		},
		"the second time, no disk has a start": {
			system: []string{copied, whole}, runs: 2, told: each,
			lost: "/boot/EFI/monados/inputs",
		},
		"the disk copied to dies, and the other has no start any more": {
			system: []string{copied, whole}, dies: "ata-SDA_longer", runs: 2, told: each,
			lost: "/boot/EFI/monados/inputs", left: stoppedWide + leftLost,
		},
		"the memory cannot forget the disks at the second reading": {
			system: []string{copied, whole}, refusing: "sysctl ", writes: 2, runs: 2, told: each,
			left: leftOneStart,
		},
		"the stick of the ISO is unplugged before the second reading": {
			system: []string{copied, whole}, isUnplugged: true, refusing: "gpgv ", writes: 2,
			runs: 2, told: each, left: leftOneStart,
		},
		"the stick of the ISO is unplugged, and the memory runs out": {
			system: []string{copied, whole}, fails: 2, isUnplugged: true, refusing: "gpgv ",
			runs: 2, told: each + "the program failed\n",
			left: leftOut + "The memory of this machine ran out.\nthe log is kept on the disk" +
				leftOneStart,
		},
		"it holds the system, and has no start": {system: []string{whole}, runs: 1, told: reads},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				tried := test.install(t)
				left := cmp.Or(test.left, tried.erasedServer())
				told := fmt.Sprint(tried.failure)
				isTold := strings.HasPrefix(told, test.told) && strings.HasSuffix(told, left)
				if test.ran != test.runs || !tried.says(test.said) ||
					isTold != (test.told != "") || (tried.failure == nil) != (test.told == "") ||
					tried.says("\nDone.") != (test.told == "") {
					t.Errorf(
						"Install() = %q, and says %q, want %+v",
						told, tried.human.said, test,
					)
				}
			})
		})
	}
}

func TestInstallSaysThatEveryDiskStartsTheServerOnceItDoes(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		test := filled{system: []string{"1 recover 1 / 2", "0 idle none"}, writes: 2}
		last := test
		last.mute = len(test.install(t).human.said)
		told := fmt.Sprint(last.install(t).failure)
		if !strings.HasPrefix(told, "say what comes next: ") ||
			!strings.HasSuffix(told, leftServerWhole) {
			t.Errorf("Install() = %q, want %q", told, leftServerWhole)
		}
	})
}

func TestInstallStopsWhenItCannotReadWhichDisksTheCopyFills(t *testing.T) {
	t.Parallel()

	tried := serve(t, func(tried *attempt) { delete(tried.system(t), "dev/md/system") })
	told := "see which disks the copy still fills: readlink dev/md/system: "
	failure := fmt.Sprint(tried.failure)
	if !strings.HasPrefix(failure, told) || !strings.HasSuffix(failure, tried.erasedServer()) {
		t.Errorf("Install() = %q, want %q", failure, told)
	}
}

func unsigned(name string, arguments []string) error {
	if name != "gpgv" {
		return nil
	}
	_, statErr := os.Stat(arguments[len(arguments)-2])

	return errors.Join(statErr)
}

func (tried *attempt) readsBack(starts ...string) []string {
	names := startNames()
	ran := make([]string, 0, 1+len(starts)*len(names))
	ran = append(ran, "sysctl --write vm.drop_caches=3")
	for _, start := range starts {
		for _, name := range names {
			ran = append(ran, tried.verifies(start, name))
		}
	}

	return ran
}

func (tried *attempt) verifies(start, name string) string {
	file := tried.paths.Target + start + "/" + name

	return "gpgv --keyring " + tried.keys + "/grub.pub " + file + ".sig " + file
}

func chmod(t *testing.T, name string, mode os.FileMode) {
	t.Helper()

	if modeErr := os.Chmod(name, mode); modeErr != nil {
		t.Error(modeErr)
	}
}

func remove(t *testing.T, name string) {
	t.Helper()

	if removeErr := os.Remove(name); removeErr != nil {
		t.Error(removeErr)
	}
}

func serveStarts(t *testing.T, third, fast string, blank, gone []string) *attempt {
	t.Helper()

	return serve(t, func(tried *attempt) {
		starts := `["/boot","/other"`
		writeStart(t, tried.paths.Target+"/other")
		if third != "" {
			starts += `,"` + third + `"`
			writeStart(t, tried.paths.Target+third)
		}
		tried.replace("nix eval", `["/boot"]`, starts+"]")
		tried.addArrays(t, "0 idle none", fast)
		for _, start := range blank {
			remove(t, tried.paths.Target+start+"/EFI/monados/inputs")
		}
		for _, link := range gone {
			delete(tried.system(t), "dev/disk/by-id/"+link)
		}
	})
}

type filled struct {
	dies, said, told string
	left, lost       string
	refusing         string
	system, able     []string
	fails, mute, ran int
	runs, writes     int
	isCut, isSlow    bool
	isStopped        bool
	isUnplugged      bool
}

func (test *filled) install(t *testing.T) *attempt {
	t.Helper()

	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	if test.isStopped {
		time.AfterFunc(copyPause-time.Second, stop)
	}
	states := make([][2]string, 0, len(test.system))
	for _, state := range test.system {
		states = append(states, [2]string{state, "0 idle none"})
	}

	tried := prepared(t, []func(tried *attempt){func(tried *attempt) {
		tried.becomeServer(t)
		tried.replace("nix eval", `["/boot"]`, `["/boot","/other"]`)
		tried.replace(
			udevadm+"/dev/sda", "/dev/disk/by-id/ata-SDA",
			"/dev/disk/by-id/ata-SDA_longer /dev/disk/by-id/ata-SDA",
		)
		plugIn(tried.system(t), "ata-SDA_longer")
		tried.startByBIOS(t, test.able...)
		tried.fake.watch = func(run string) {
			if strings.HasPrefix(run, "nixos-install ") {
				test.writeStarts(t, tried, run)
			}
			if test.isCutAt(run) {
				stop()
			}
		}
	}})
	tried.human.stop = &fault{turn: test.mute}
	since := time.Now().Add(-2 * time.Second)
	tried.paths.System = copies{since: since, others: tried.system(t), states: states}
	tried.failure = installer(tried.fake, tried.human, tried.paths).Install(ctx, "trial")
	log := read(t, tried.paths.Log)
	if test.ran > 1 && read(t, tried.paths.Target+"/persist/installer.log") != log {
		t.Errorf("the log on the disk is not the last one, %q", log)
	}

	return tried
}

func (test *filled) isCutAt(run string) bool {
	return test.isCut && test.ran > 1 && strings.HasPrefix(run, "gpgv ")
}

func (test *filled) writeStarts(t *testing.T, tried *attempt, run string) {
	t.Helper()

	test.ran++
	write(t, tried.paths.Log, run+strconv.Itoa(test.ran))
	if test.ran == test.fails {
		tried.fake.failing = run
	}
	if files, isCopied := tried.paths.System.(copies); isCopied && test.ran > 1 {
		delete(files.others, "dev/disk/by-id/"+test.dies)
		if test.isUnplugged {
			unplugMedium(files.others)
			files.others["proc/vmstat"] = &fstest.MapFile{Data: []byte("oom_kill 9\n")}
		}
	}
	if test.ran == test.runs {
		tried.fake.refusing = test.refusing
	}
	if test.ran == test.writes {
		writeStart(t, tried.paths.Target+"/other")
	}
	if test.lost != "" && test.ran == test.runs {
		remove(t, tried.paths.Target+test.lost)
	}
	if test.isSlow {
		time.Sleep(copyPause)
	}
}

func startNames() []string {
	return []string{
		"monados/boot.cfg", "monados/a/grub.cfg", "monados/a/initrd", "monados/a/kernel",
		"monados/a/parameters", "grub/grub.cfg", "kernels/linux",
	}
}

func writeStart(t *testing.T, folder string) {
	t.Helper()

	for _, name := range startNames() {
		write(t, filepath.Join(folder, name), name+"\ntoplevel=/system\n")
		write(t, filepath.Join(folder, name+".sig"), "signed")
	}
	for _, name := range []string{"EFI/BOOT/BOOTX64.EFI", "EFI/monados/grubx64.efi"} {
		write(t, filepath.Join(folder, name), "GRUB")
	}
	unsigned, signed := sha256.Sum256([]byte("unsigned")), sha256.Sum256([]byte("GRUB"))
	write(t, folder+"/EFI/monados/inputs",
		hex.EncodeToString(unsigned[:])+"\nkeys\n"+hex.EncodeToString(signed[:]))
}
