// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	bothParts = slowPart + quickPart
	slowPart  = "system /dev/mapper/part-sda2 "
	recovery  = "cbdefghi-jklnrtuv-cbdefghi-jklnrtuv-cbdefghi-jklnrtuv-cbdefghi-jklnrtuv"
	readings  = "\nThe disks of this machine.\nUSED, to read only, with nothing written on them:\n"
	slowDisk  = "  Slow, 1.0 TB, SSD or hard disk\n     serial number: 1\n" +
		"     holds now: a monadOS: vfat, locked files\n"
	quickDisk = "  Quick, 1.0 TB, NVMe SSD\n     serial number: 2\n" +
		"     holds now: a monadOS: locked files, vfat\n"
)

type exitError int

func TestOpenClearsThePassphraseOfWhoStopsTyping(t *testing.T) {
	t.Parallel()

	server := attempted(t)
	server.human.stop = &fault{turn: 2}
	server.open(t.Context())
	if !strings.Contains(server.human.stop.at, "recovery passphrase") ||
		!slices.Contains(server.human.said, clearScreen) {
		t.Errorf("stopped at %q, Open() leaves the passphrase shown: %q",
			server.human.stop.at, server.human.said)
	}
}

func (exitError) Error() string { return "exit status" }

func (code exitError) ExitCode() int { return int(code) }

func TestOpenShowsAServerAndWritesNothingOnIt(t *testing.T) {
	t.Parallel()

	server := opening(t, func(*attempt) {})
	target := server.paths.Target
	mount := "mount --mkdir --options ro,nosuid,nodev,noexec,degraded,subvol=/ "
	server.checkOrder(t, []string{
		"blockdev --setro /dev/disk/by-id/ata-Slow_1",
		"blockdev --setro /dev/disk/by-id/nvme-Quick_2",
		"dmsetup create look-sda2 --table 0 800 snapshot /dev/sda2 /dev/loop7 N 8",
		"integritysetup open --allow-discards /dev/mapper/look-sda2 part-sda2",
		"dmsetup create look-sda3 --table 0 800 snapshot /dev/sda3 /dev/loop7 N 8",
		"mdadm --assemble --run --readonly /dev/md/system /dev/mapper/part-sda2 " + quickPart,
		"bash -c mdadm --action=frozen /dev/md/system && echo 1000000000 >/sys/class/block/" +
			`"$(basename "$(realpath /dev/md/system)")"/md/max_read_errors` +
			" && mdadm --readwrite /dev/md/system",
		"mdadm --assemble --run --readonly /dev/md/fast /dev/mapper/part-nvme0n1p3",
		"cryptsetup open --key-file - /dev/md/system system",
		"cryptsetup open --key-file - /dev/md/fast fast",
		"cryptsetup open --key-file - /dev/mapper/look-sda3 part-sda3", "btrfs device scan",
		mount + "/dev/mapper/system " + target + "/system",
		mount + "/dev/mapper/fast " + target + "/fast",
		mount + "/dev/mapper/part-sda3 " + target + "/large", "bash --login",
		"umount " + target + "/system", "cryptsetup close system",
		"mdadm --stop --quiet /dev/md/fast",
		"dmsetup remove look-sda2", "blockdev --setrw /dev/disk/by-id/ata-Slow_1",
	})
	server.checkClosed(t)
	reads := regexp.MustCompile(`^(dmsetup create|blockdev --(getsz|setro|setrw)|udevadm info) `)
	for _, run := range server.fake.ran {
		if regexp.MustCompile(`/dev/(sd|nvme|disk)`).MatchString(run) &&
			!reads.MatchString(run) || strings.Contains(run, "cbdefghi") {
			t.Errorf("Open() ran %q on a disk itself, or logs the passphrase", run)
		}
	}
	server.checkSaid(t, []string{
		readings + slowDisk, "NOT TOUCHED:\n  the USB stick of this ISO",
		"\nThe recovery passphrase of this server, from your paper: 8 groups of 8 letters. What" +
			" you type\nshows on the screen until it is right.\nAnswer: ",
		"\nOpen, to read only. Until you type exit, this machine refuses to write on the disks of" +
			" the\nserver, so nothing you do here changes them:\n  " + target +
			"/system: the system. The files of the people are in @home, those of the services" +
			" in @persist\n  " + target + "/fast\n  " + target + "/large\nWhat is not there may",
		"\nThis USB stick types as a \"layout of the stick\" keyboard: load the layout of yours",
		" If one prints an error,\ndo not go on to the next: the files would be copied to no disk",
	})
}

type unopened struct {
	refusing, answer, before, after, newest, used, told string
}

func TestOpenTellsWhatIsLeftOut(t *testing.T) {
	t.Parallel()

	for name, trial := range leftOuts() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			server := opening(t, func(server *attempt) {
				server.fake.answers[udevadm+"/dev/sdb"] = "DEVLINKS=/dev/disk/by-id/ata-Mine\n"
				server.fake.refusing = trial.refusing
				server.replace(cmp.Or(trial.answer, "lsblk"), trial.before, trial.after)
				server.finds(systemParts, cmp.Or(trial.newest, systemParts))
			})
			server.checkOrder(t, []string{
				"mdadm --assemble --run --readonly /dev/md/" + strings.TrimSpace(trial.used),
				"bash --login",
			})
			server.checkSaid(t, []string{trial.told})
			hasLarge := server.ranOne("cryptsetup open --key-file - /dev/mapper/look-sda3")
			if hasLarge == (trial.after == "DM_integrity") ||
				server.ranOne("blockdev --setro /dev/disk/by-id/ata-Mine") ||
				strings.Contains(strings.Join(server.human.said, ""), "/large\n  ") {
				t.Errorf("Open() ran %q and said %q", server.fake.ran, server.human.said)
			}
		})
	}
}

func TestOpenStopsWhenNothingCanBeShown(t *testing.T) {
	t.Parallel()

	for run, want := range map[string]string{
		"lsblk":             "look at the disks: look for the disks: ",
		"losetup --find":    "look at the disks: the program failed",
		"dmsetup create":    "open the disks: no disk here holds a whole copy of the system",
		"cryptsetup open":   "show what they hold: nothing of this server opens",
		"btrfs device scan": "show what they hold: the program failed",
		"mount":             "show what they hold: nothing of this server opens",
	} {
		server := attempted(t)
		server.fake.failing = run
		server.open(t.Context())
		told := fmt.Sprint(server.failure)
		isAsked := strings.HasPrefix(want, "show")
		if !strings.HasPrefix(told, want) || slices.Contains(server.human.said, clearScreen) !=
			isAsked || server.ranOne("bash --login") || !strings.Contains(
			told,
			"Nothing was written on the disks of the server. Once the cause is gone, run again:"+
				" installer open",
		) {
			t.Errorf("when %q fails, Open() = %v after %q", run, server.failure, server.fake.ran)
		}
	}
}

func TestOpenOpensNoneOfTwoThatAreNotOne(t *testing.T) {
	t.Parallel()

	for want, change := range map[error]func(server *attempt){
		errApart: func(server *attempt) {
			server.fake.refusing, server.fake.failure = "--newest", exitError(65)
		},
		errTwoServers: func(server *attempt) { server.replace(examineQuick, "ID : a", "ID : b") },
	} {
		server := attempted(t)
		change(server)
		server.open(t.Context())
		server.checkSaid(t, []string{readings + "  none\nNOT TOUCHED:\n" + slowDisk, quickDisk})
		if !errors.Is(server.failure, want) || server.ranOne("mdadm --assemble") {
			t.Errorf("Open() = %v after %q", server.failure, server.fake.ran)
		}
		server.checkClosed(t)
	}
}

func TestOpenOpensNothingWhenTheFastDataAreInDoubt(t *testing.T) {
	t.Parallel()

	server := attempted(t)
	server.replace("lsblk", "crypto_LUKS", "DM_integrity")
	server.fake.refusing = "--newest " + server.superblock("sda3")
	server.fake.failure = exitError(65)
	server.open(t.Context())
	server.checkSaid(t, []string{
		"     its copy of the fast data was last written alone, with no other disk\n",
	})
	if !errors.Is(server.failure, errApart) || server.ranOne("mdadm --assemble") {
		t.Errorf("Open() = %v after %q", server.failure, server.fake.ran)
	}
	server.checkClosed(t)
}

func TestOpenAsksThePassphraseUntilItIsRight(t *testing.T) {
	t.Parallel()

	typed := []string{
		"", strings.Replace(recovery, "c", "a", 1), recovery[1:], recovery + "c",
		strings.Replace(recovery, "c", "d", 1),
		" " + strings.ToUpper(strings.ReplaceAll(recovery, "-", " ")) + " ",
	}
	asked := 0
	server := opening(t, func(server *attempt) {
		server.fake.refusing = "look-sda3 part-sda3"
		server.human.types = func(string) string {
			asked++

			return typed[asked-1]
		}
	})
	server.checkSaid(t, []string{
		"\nit has 8 groups of 8 letters, and never one of a m o p q s w x y z\n",
		"\nit opens nothing here: compare it with your paper, and type it again\n",
	})
	tried := slices.DeleteFunc(slices.Clone(server.fake.ran), func(run string) bool {
		return !strings.HasPrefix(run, "cryptsetup open")
	})
	if asked != len(typed) || len(tried) != 6 ||
		strings.Contains(strings.Join(server.human.said, ""), "system: exit") {
		t.Errorf("Open() asked %d times, and tried %q, want two on each of three", asked, tried)
	}
}

func TestOpenShowsTheRestWhenAPartStaysShut(t *testing.T) {
	t.Parallel()

	for refusing, name := range map[string]string{
		"--readonly /dev/md/system": "system", "- /dev/md/system system": "system",
		"--readonly /dev/md/fast": "fast", "--readwrite /dev/md/fast": "fast",
		"- /dev/md/fast fast": "fast", "subvol=/ /dev/mapper/fast": "fast",
		"label /dev/mapper/fast": "fast",
	} {
		server := opening(t, func(server *attempt) {
			server.fake.failure, server.fake.refusing = exitError(wrongKey), refusing
		})
		server.checkOrder(t, []string{"bash --login"})
		server.checkSaid(t, []string{
			"\nNOT OPEN, so not all is here:\n" + name + ": exit status\n",
			server.paths.Target + "/large\n",
		})
		if strings.Contains(strings.Join(server.human.said, ""), server.paths.Target+"/"+name) {
			t.Errorf("without %s, Open() said %q", refusing, server.human.said)
		}
	}
}

func TestOpenClosesTheServerAtEachFault(t *testing.T) {
	t.Parallel()

	whole := opening(t, func(*attempt) {})
	for turn := range len(whole.fake.ran) + len(whole.human.said) {
		server, stop := attempted(t), &fault{turn: turn + 1}
		server.fake.stop, server.human.stop = stop, stop
		server.open(t.Context())
		if server.failure == nil && strings.Contains(stop.at, "\n") {
			t.Errorf("with a dead screen, Open() = nil after %q", server.human.said)
		}
		server.checkClosed(t)
	}
}

func TestOpenClosesTheServerWhenItIsInterrupted(t *testing.T) {
	t.Parallel()

	const shell = "bash --login"
	for _, moment := range []string{"dmsetup create look-sda3", "cryptsetup open", shell} {
		ctx, cancel := context.WithCancel(t.Context())
		server := attempted(t)
		server.fake.watch = func(run string) {
			if strings.HasPrefix(run, moment) {
				cancel()
			}
		}
		server.fake.format = func() error { return exitError(1) }
		server.open(ctx)
		if server.failure == nil || server.ranOne(shell) != (moment == shell) {
			t.Errorf("at %q, Open() = %v after %q", moment, server.failure, server.fake.ran)
		}
		server.checkClosed(t)
	}
}

func leftOuts() map[string]unopened {
	return map[string]unopened{
		"nothing": {used: bothParts, told: "NOT TOUCHED:\n  the USB"},
		"an older copy": {
			answer: examineSlow,
			before: "110\nArray State : AA",
			after:  "120\nArray State : A.",
			newest: "sda2",
			used:   slowPart,
			told:   "     its copy of the system is older: the server went on",
		},
		"an older copy, beside large data": {
			answer: examineQuick, before: "110\nArray State : AA", after: "120\nArray State : .A",
			newest: "nvme0n1p2", used: "system " + quickPart, told: "/fast\n",
		},
		"older data": {
			answer: "lsblk", before: "crypto_LUKS", after: "DM_integrity", used: bothParts,
			told: "     its copy of the fast data is older: the server went on without it\n",
		},
		"data that do not read": {
			refusing: "--examine /dev/mapper/part-nvme0n1p3", used: bothParts,
			told: "     its part of the data holds nothing that reads whole\n",
		},
		"a part never used": {
			answer:   "lsblk",
			before:   `"data-1", "fstype": "DM_integrity"`,
			after:    `"data-1"`,
			refusing: "--examine /dev/mapper/part-nvme0n1p3",
			used:     bothParts,
			told:     "by the clock of the server\nNOT TOUCHED:\n",
		},
		"the system, of which no copy reads": {
			refusing: examineQuick, answer: examineSlow, before: "Array State", after: "State",
			used: "fast /dev/mapper/part-nvme0n1p3", told: "no whole copy of the system reads",
		},
		"a disk that does not answer": {
			refusing: "--setro /dev/disk/by-id/nvme-Quick_2", used: slowPart,
			told: "NOT TOUCHED:\n" + quickDisk + "     it does not answer\n",
		},
		"a workstation": {
			answer: "lsblk", before: `[`, after: `[{"name": "sdb", "type": "disk",
				"size": 9999999999, "children": [
				{"name": "sdb1", "partlabel": "disk-main-system"}]},`,
			used: bothParts, told: "NOT TOUCHED:\n  disk without a model, 9 GB",
		},
		"the second disk of one set": {
			answer: "btrfs filesystem label /dev/mapper/fast", before: "fast", after: "large",
			used: bothParts, told: "/large\nWhat is not there",
		},
	}
}

func (tried *attempt) checkOrder(t *testing.T, order []string) {
	t.Helper()

	rest := tried.fake.ran
	for _, run := range order {
		position := slices.Index(rest, run)
		if position < 0 {
			t.Fatalf("%q is out of order in %q", run, tried.fake.ran)
		}
		rest = rest[position+1:]
	}
}

func (tried *attempt) open(ctx context.Context) {
	tried.failure = installer(tried.fake, tried.human, tried.paths).Open(ctx)
}

func attempted(t *testing.T) *attempt {
	t.Helper()

	server := &attempt{}
	server.fake, server.human, server.paths = trial(t)
	hold(server)
	server.human.word = recovery
	server.fake.answers["mdadm --examine /dev/mapper/part-nvme0n1p3"] = "Array UUID : b\n" +
		"Update Time : Sat Dec 26 21:47:24 2026\nEvents : 9\nArray State : A ('A')\n" +
		"Device Role : Active device 0\n"
	server.fake.answers["mdadm --examine /dev/mapper/part-sda3"] = strings.Replace(
		server.fake.answers["mdadm --examine /dev/mapper/part-nvme0n1p3"], "9\n", "3\n", 1,
	)
	server.finds("sda3 nvme0n1p3", "nvme0n1p3")
	server.fake.answers["btrfs device"], server.fake.answers["bash -c"] = "", ""
	server.fake.answers["btrfs filesystem label /dev/mapper/fast"] = "fast\n"
	server.fake.answers["btrfs filesystem label /dev/mapper/part-sda3"] = "large\n"

	return server
}

func unlock(run, input string) error {
	paper := recovery
	if run == opensDisk {
		paper = strings.ReplaceAll(recovery, "-", "")
	}
	if strings.Contains(run, " --key-file - ") && input != paper {
		return errors.Join(exitError(wrongKey))
	}

	return nil
}

// opening opens a server to the end: the last command of the person failing changes nothing.
func opening(t *testing.T, change func(server *attempt)) *attempt {
	t.Helper()

	server := attempted(t)
	server.fake.format = func() error { return exitError(1) }
	change(server)
	server.open(t.Context())
	if server.failure != nil && !errors.Is(server.failure, errProgram) {
		t.Fatal(server.failure)
	}

	return server
}
