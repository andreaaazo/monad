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
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	quickPart    = "/dev/mapper/part-nvme0n1p2"
	examineQuick = "mdadm --examine " + quickPart
	examineSlow  = "mdadm --examine /dev/mapper/part-sda2"
	systemParts  = "sda2 nvme0n1p2"
	udevadm      = "udevadm info --query=property --property=DEVLINKS,ID_PATH,ID_SERIAL_SHORT" +
		" --name="
)

func TestEnrollLooksOnMemoryThenOpensTheServerThatWasWrittenLast(t *testing.T) {
	t.Parallel()

	machine := serving(t, func(machine *owned) {
		machine.replace(examineSlow, "110\nArray State : AA", "120\nArray State : A.")
		machine.finds(systemParts, "sda2")
	})
	if machine.failure != nil || !slices.ContainsFunc(machine.fake.ran, enrolls) {
		t.Fatalf("Enroll() = %v after %q", machine.failure, machine.fake.ran)
	}
	layer, rest := machine.paths.Log+".layers/look-sda2", machine.fake.ran
	mount, target := "mount --mkdir --options subvol=@", machine.paths.Target
	for _, run := range []string{
		"losetup --find --show " + layer, "blockdev --getsz /dev/sda2",
		"dmsetup create look-sda2 --table 0 800 snapshot /dev/sda2 /dev/loop7 N 8",
		"integritysetup open --allow-discards /dev/mapper/look-sda2 part-sda2",
		"mdadm --examine /dev/mapper/part-sda2",
		writeKeyRun + "if=/dev/mapper/part-sda2 of=" + machine.superblock("sda2") +
			" skip=1 iflag=direct",
		"/monad-arrays --newest " + machine.superblock("sda2") + " " +
			machine.superblock("nvme0n1p2"),
		"rm " + machine.superblock("sda2"),
		"integritysetup close part-sda2", "dmsetup remove look-sda2",
		"losetup --detach /dev/loop7", "rm " + layer,
		"integritysetup open --allow-discards /dev/sda2 part-sda2",
		"mdadm --assemble --run /dev/md/system /dev/mapper/part-sda2",
		"cryptsetup open /dev/md/system opened",
		mount + "nix,nodiscard /dev/opened " + target + "/nix",
		mount + "persist,nodiscard /dev/opened " + target + "/persist",
	} {
		position := slices.Index(rest, run)
		if position < 0 {
			t.Fatalf("%q is out of order in %q", run, machine.fake.ran)
		}
		rest = rest[position+1:]
	}
	machine.attempt.checkClosed(t)

	reads := regexp.MustCompile(`^(dmsetup create|blockdev --getsz|udevadm info) `)
	for _, run := range machine.fake.ran {
		if strings.Contains(run, "/dev/nvme") && !reads.MatchString(run) {
			t.Errorf("Enroll() ran %q on the older disk", run)
		}
	}
}

func TestEnrollTellsWhatItUsesAndAsksWhenAnotherMayHoldMore(t *testing.T) {
	t.Parallel()

	const (
		date = "     last written on 26 December 2026 at 21:47 UTC, by the clock of the server\n"
		slow = "\nThe disks of this machine.\nUSED, opened to read and write, with" +
			" nothing erased:\n  Slow, 1.0 TB, SSD or hard disk\n     serial number: 1\n" +
			"     holds now: a monadOS: vfat, locked files\n" + date
		quick = "  Quick, 1.0 TB, NVMe SSD\n     serial number: 2\n" +
			"     holds now: a monadOS: locked files, vfat\n"
		older = "     its copy of the system is older: the server went on without it\n"
		left  = "NOT TOUCHED:\n"
		stick = "  the USB stick of this ISO"
		paper = `
Have your paper at hand: the passphrase asked next is the recovery one of this server, 8 groups
of 8 small letters with a dash between them. Nothing shows while you type.`
		question = `
Another disk of this server is not here, or does not read. If the server ever started without
the one used here, what it wrote since is on the other alone. If the other may still work,
answer no, turn the machine off, connect it, and start again.
Go on without it?`
	)
	for name, trial := range map[string]struct {
		disk, before, after, told, newest, opened string
		asks                                      bool
	}{
		"both worked to the end": {
			told: slow + quick + date + left + stick, newest: systemParts, opened: " " + quickPart,
		},
		"one has no name of its own": {
			udevadm + "/dev/nvme0n1", "nvme-Quick_2", "wwn-2", slow, systemParts, " " + quickPart,
			false,
		},
		"the server went on without one": {
			examineSlow, "110\nArray State : AA", "120\nArray State : A.",
			slow + left + quick + date + older + stick, "sda2", "", false,
		},
		"an old one is here, and the last one is not": {
			examineQuick, "110", "9", slow + left + quick + date + older + stick, "sda2", "", true,
		},
		"one is not here": {"lsblk", "system-1", "other", slow + left, "none", "", true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			machine := serving(t, func(machine *owned) {
				machine.replace(cmp.Or(trial.disk, "none"), trial.before, trial.after)
				machine.finds(systemParts, trial.newest)
			})
			start := "mdadm --assemble --run /dev/md/system /dev/mapper/part-sda2" + trial.opened
			if machine.failure != nil || !slices.Contains(machine.fake.ran, start) {
				t.Errorf("Enroll() = %v after %q", machine.failure, machine.fake.ran)
			}
			machine.checkSaid(t, []string{trial.told, paper, " now asks for its passphrase.\n"})
			if slices.Contains(machine.human.said, question) != trial.asks {
				t.Errorf("Enroll() said %q", machine.human.said)
			}
		})
	}
}

func TestEnrollOpensNoServerItCannotTell(t *testing.T) {
	t.Parallel()

	for name, trial := range map[string]struct{ disk, before, after, told, want string }{
		"beside a workstation": {
			"lsblk", `[`, `[{"name": "sdb", "type": "disk", "size": 9999999999,
				"children": [{"name": "sdb1", "partlabel": "disk-main-system"}]},`,
			"a monadOS: \n     it is of a workstation\n",
			"the disk of a workstation is here beside one of a server: turn the machine off, and" +
				" unplug the one you do not mean",
		},
		"beside another server": {
			examineQuick, "ID : a", "ID : b", "     it is of a second server\n",
			"the disks of two servers are here: turn the machine off, and unplug those of one",
		},
		"with no whole copy": {
			examineSlow, "Array State", "State", noneReason,
			"no disk here holds a whole copy of the system of the server",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			machine := serving(t, func(machine *owned) {
				machine.fake.answers[udevadm+"/dev/sdb"] = "DEVLINKS=/dev/disk/by-id/ata-Mine\n"
				machine.replace(trial.disk, trial.before, trial.after)
				if name == "with no whole copy" {
					machine.replace(examineQuick, "Active device 1", "spare")
				}
			})
			if !strings.Contains(fmt.Sprint(machine.failure), trial.want) {
				t.Errorf("Enroll() = %v, want %v", machine.failure, trial.want)
			}
			machine.checkSaid(
				t,
				[]string{"nothing erased:\n  none\n", "serial number: 2", trial.told},
			)
			machine.checkUnopened(t)
		})
	}
}

func TestADiskOfTheCloudBesideAServerIsToldAndLeftAlone(t *testing.T) {
	t.Parallel()

	for name, command := range map[string]func(t *testing.T, change func(machine *owned)) *owned{
		"Enroll": serving, "Repair": mending,
	} {
		machine := command(t, func(machine *owned) {
			machine.fake.answers[udevadm+"/dev/sdb"] = "DEVLINKS=/dev/disk/by-id/ata-Mine\n"
			machine.replace("lsblk", `[`, `[{"name": "sdb", "type": "disk", "size": 9999999999,
				"children": [{"name": "sdb2", "partlabel": "monad-part2",
				"fstype": "crypto_LUKS"}]},`)
		})
		if machine.failure != nil ||
			!machine.says("holds now: a monadOS: locked files\n  the USB stick") {
			t.Errorf("%s() = %v, and says %q", name, machine.failure, machine.human.said)
		}
	}
}

func TestEnrollCallsNoDiskOlderWhenItIsInDoubt(t *testing.T) {
	t.Parallel()

	machine := serving(t, func(machine *owned) {
		machine.replace(examineQuick, "110\nArray State : AA", "120\nArray State : .A")
		machine.fake.refusing, machine.fake.failure = "--newest", exitError(65)
	})
	const (
		date = "     last written on 26 December 2026 at 21:47 UTC, by the clock of the server\n"
		want = "the disks of this server do not tell which of them holds all the newest files:" +
			" each may hold some that another lacks. To see what one holds, turn the machine off," +
			" unplug the others, start again, and run installer open, which writes nothing on it." +
			" To go on, leave unplugged the ones to keep as they are\n"
	)
	if !strings.HasPrefix(fmt.Sprint(machine.failure), "open the disk: "+want) {
		t.Errorf("Enroll() = %v, want %v", machine.failure, want)
	}
	machine.checkSaid(t, []string{
		"nothing erased:\n  none\nNOT TOUCHED:\n" + slowDisk + date + "     its copy of the" +
			" system was last written together with another disk\n" + quickDisk + date +
			"     its copy of the system was last written alone, with no other disk\n  the USB",
	})
	machine.checkUnopened(t)
}

func TestEnrollUsesNoDiskWhenNoneSaysWhichIsTheNewest(t *testing.T) {
	t.Parallel()

	const want = "open the disk: which disks hold the newest files is not known, so none is" +
		" used. To go on with one alone, turn the machine off, unplug the others, and start" +
		" again\n"
	for name, trial := range map[string]struct {
		change func(machine *owned)
		cause  string
	}{
		"the program is not there": {
			func(machine *owned) { machine.fake.refusing = "--newest" }, "the program failed",
		},
		"the program fails": {func(machine *owned) {
			machine.fake.refusing, machine.fake.failure = "--newest", exitError(1)
		}, "exit status"},
		"a superblock does not read": {
			func(machine *owned) { machine.fake.refusing = "of=" }, "the program failed",
		},
		"the program names no disk": {
			func(machine *owned) { machine.finds(systemParts, "") },
			"/monad-arrays: it names no whole copy, or a disk that it was not asked about",
		},
		"the program names a disk of its own": {
			func(machine *owned) { machine.finds(systemParts, "sda2 sdz2") },
			"/monad-arrays: it names no whole copy, or a disk that it was not asked about",
		},
	} {
		machine := serving(t, trial.change)
		if !strings.HasPrefix(fmt.Sprint(machine.failure), want+trial.cause) {
			t.Errorf("when %s, Enroll() = %v", name, machine.failure)
		}
		if machine.says("older") {
			t.Errorf("when %s, Enroll() said %q", name, machine.human.said)
		}
		machine.checkSaid(t, []string{
			"nothing erased:\n  none\n", "the system was last written together with another disk\n",
		})
		machine.checkUnopened(t)
	}
}

func TestEnrollShowsTheProgramTheDisksWithNoWholeCopyToo(t *testing.T) {
	t.Parallel()

	const alone = "mdadm --assemble --run /dev/md/system /dev/mapper/part-sda2"
	for _, role := range []string{
		"spare", "Active device 1\nRecovery Offset : 8 sectors", "Replacement device 1",
	} {
		for newest, want := range map[string]error{
			"sda2": nil, systemParts: nil, "nvme0n1p2": errStrange, "": errApart,
		} {
			machine := serving(t, func(machine *owned) {
				machine.replace(examineQuick, "Active device 1", role)
				machine.answersOrDoubts(newest)
			})
			isAlone := slices.Contains(machine.fake.ran, alone)
			if !errors.Is(machine.failure, want) || isAlone != (want == nil) {
				t.Errorf("%q, %q: Enroll() = %v", role, newest, machine.failure)
			}
		}
	}
}

func TestEnrollJudgesEachOfThreeCopies(t *testing.T) {
	t.Parallel()

	machine := serving(t, func(machine *owned) {
		machine.plugThird("Active device 2")
		machine.finds("sdc2 "+systemParts, "nvme0n1p2")
	})
	told := strings.Join(machine.human.said, "")
	if strings.Count(told, "its copy of the system is older") != 2 || !slices.Contains(
		machine.fake.ran, "mdadm --assemble --run /dev/md/system "+quickPart,
	) {
		t.Errorf("Enroll() = %v, and says %q", machine.failure, told)
	}
}

func TestEnrollAsksNothingOfTheSpareOfAnotherServer(t *testing.T) {
	t.Parallel()

	machine := serving(t, func(machine *owned) {
		machine.replace(examineQuick, "Active device 1", "spare")
		machine.replace(examineQuick, "Array UUID : a", "Array UUID : b")
	})
	if machine.failure != nil || machine.ranOne("/monad-arrays") {
		t.Errorf("Enroll() = %v after %q", machine.failure, machine.fake.ran)
	}
}

func TestEnrollOpensALoneCopyThoughNoProgramJudgesIt(t *testing.T) {
	t.Parallel()

	machine := serving(t, func(machine *owned) {
		machine.replace("lsblk", "system-1", "other")
		machine.fake.refusing = "--newest"
	})
	if machine.failure != nil ||
		!machine.ranOne("mdadm --assemble --run /dev/md/system /dev/mapper/part-sda2") {
		t.Errorf("Enroll() = %v after %q", machine.failure, machine.fake.ran)
	}
}

func TestEnrollStopsWhenAProgramOfTheISOFails(t *testing.T) {
	t.Parallel()

	for _, run := range []string{
		"losetup --find", "dmsetup remove", "mdadm --assemble",
		"integritysetup open --allow-discards /dev/sda", "cryptsetup open",
	} {
		machine := serving(t, func(machine *owned) { machine.fake.failing = run })
		if !errors.Is(machine.failure, errProgram) || machine.ranOne("mount ") {
			t.Errorf("when %q fails, Enroll() = %v", run, machine.failure)
		}
	}
}

func TestNothingIsAskedOrOpenedWhileAnotherHoldsTheDisks(t *testing.T) {
	t.Parallel()

	const (
		restart = "the disks are still open. An installation leaves them so, and so does\n" +
			"another command while it runs: let that one end. Otherwise run reboot, and start" +
			" from this USB\nstick again. The files of a host that are in %s alone are lost then.\n"
		held   = `"children": [{"name": "dm-0"}], "partlabel": `
		server = `"system-0"`
	)
	for name, trial := range map[string]struct {
		command       func(t *testing.T, change func(machine *owned)) *owned
		before, after string
	}{
		"enroll":                  {serving, server, server},
		"repair":                  {mending, server, server},
		"open":                    {shown, server, server},
		"enroll of a workstation": {again, `"system"`, `"disk-main-system"`},
	} {
		machine := trial.command(t, func(machine *owned) {
			machine.replace("lsblk", `"partlabel": `+trial.before, held+trial.after)
		})
		told := fmt.Sprint(machine.failure)
		if !strings.Contains(told, fmt.Sprintf(restart, machine.paths.Working)) ||
			!strings.Contains(told, "run again: installer ") {
			t.Errorf("%s: %v", name, machine.failure)
		}
		opens := regexp.MustCompile(`^(losetup|blockdev|dmsetup|integritysetup|cryptsetup|mdadm) `)
		if len(machine.human.said) > 0 || slices.ContainsFunc(machine.fake.ran, opens.MatchString) {
			t.Errorf("%s said %q and ran %q", name, machine.human.said, machine.fake.ran)
		}
	}
}

func TestEnrollTellsASpareFromADiskThatHoldsNoWholeCopy(t *testing.T) {
	t.Parallel()

	for role, told := range map[string]string{
		"spare":                "its part of the system is a spare, with no copy on it yet\n",
		"Replacement device 1": "no whole copy of the system reads on it\n",
	} {
		machine := serving(t, func(machine *owned) {
			machine.replace(examineQuick, "Active device 1", role)
		})
		machine.checkSaid(t, []string{"a monadOS: locked files, vfat\n     " + told})
	}
}

func TestEnrollGoesOnWithoutADiskThatDoesNotRead(t *testing.T) {
	t.Parallel()

	for _, run := range []string{
		"--getsz /dev/nvme0n1p2", "create look-nvme0n1p2",
		"--allow-discards /dev/mapper/look-nvme0n1p2", examineQuick,
	} {
		machine := serving(t, func(machine *owned) { machine.fake.refusing = run })
		machine.checkSaid(t, []string{noneReason, lackingQuestion, paperText})
	}
}

func TestEnrollOpensNothingUnreadOrWithoutAYes(t *testing.T) {
	t.Parallel()

	unread := serving(t, func(machine *owned) { machine.human.stop = &fault{turn: 1} })
	refused := serving(t, func(machine *owned) {
		machine.replace("lsblk", "system-1", "other")
		*machine.human.agrees = false
	})
	if !errors.Is(unread.failure, errProgram) || !errors.Is(refused.failure, errUnchanged) {
		t.Errorf("Enroll() = %v, and without a yes %v", unread.failure, refused.failure)
	}
	unread.checkUnopened(t)
	refused.checkUnopened(t)
}

func TestEnrollClosesTheServerAtEachFault(t *testing.T) {
	t.Parallel()

	for turn := range serving(t, func(*owned) {}).fake.ran {
		serving(t, func(machine *owned) {
			machine.fake.stop = &fault{turn: turn + 1}
		}).attempt.checkClosed(t)
	}
}

func TestEnrollStopsWhenItIsInterruptedInTheLook(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	machine := owner(t, func(machine *owned) {
		hold(machine.attempt)
		machine.fake.watch = func(run string) {
			if strings.HasPrefix(run, "dmsetup create") {
				cancel()
			}
		}
	})
	failure := installer(machine.fake, machine.human, machine.paths).Enroll(ctx, "trial")
	if !errors.Is(failure, context.Canceled) || errors.Is(failure, errNoWhole) {
		t.Errorf("Enroll() = %v after %q", failure, machine.fake.ran)
	}
	machine.attempt.checkClosed(t)
	layer, statErr := os.Stat(machine.paths.Log + ".layers/look-sda2")
	if statErr != nil || layer.Size() != 256<<20 {
		t.Errorf("the layer in memory is %+v, %v", layer, statErr)
	}
}

func (tried *attempt) superblock(part string) string {
	return tried.paths.Log + ".layers/part-" + part + ".md"
}

func (tried *attempt) finds(asked, newest string) {
	files := func(parts string) (named []string) {
		for part := range strings.FieldsSeq(parts) {
			named = append(named, tried.superblock(part))
		}

		return named
	}
	run := "/monad-arrays --newest " + strings.Join(files(asked), " ")
	tried.fake.answers[run] = strings.Join(files(newest), "\n") + "\n"
}

func (tried *attempt) answersOrDoubts(newest string) {
	tried.finds(systemParts, newest)
	if newest == "" {
		tried.fake.refusing, tried.fake.failure = "--newest", exitError(65)
	}
}

func (tried *attempt) checkUnopened(t *testing.T) {
	t.Helper()

	if tried.ranOne("integritysetup open --allow-discards /dev/sd") {
		t.Errorf("Enroll() opened a disk in %q", tried.fake.ran)
	}
}

func (tried *attempt) checkClosed(t *testing.T) {
	t.Helper()

	opens := regexp.MustCompile(
		`^(\S+ --setro|losetup --find|dmsetup create|\S+ open|mdadm --assemble|mount) `,
	)
	closes := regexp.MustCompile(
		`^(\S+ --setrw|losetup --detach|dmsetup remove|\S+ close|mdadm --stop|umount) `,
	)
	left := 0
	for _, run := range tried.fake.ran {
		switch {
		case closes.MatchString(run):
			left--
		case strings.Contains(run, "--test-passphrase"):
		case opens.MatchString(run) && (tried.fake.stop == nil || run != tried.fake.stop.at):
			left++
		default:
		}
	}
	if left != 0 {
		t.Errorf("%d are still open after %q", left, tried.fake.ran)
	}
}

func hold(server *attempt) {
	maps.Copy(server.fake.answers, map[string]string{
		"lsblk": `{"blockdevices": [
			{"name": "sda", "type": "disk", "size": 1000204886016, "model": "Slow", "children": [
				{"name": "sda1", "partlabel": "esp-0", "fstype": "vfat"},
				{"name": "sda2", "partlabel": "system-0", "fstype": "DM_integrity"},
				{"name": "sda3", "partlabel": "data-0", "fstype": "crypto_LUKS"}]},
			{"name": "nvme0n1", "type": "disk", "tran": "nvme", "size": 1000204886016,
				"model": "Quick", "children": [
				{"name": "nvme0n1p2", "partlabel": "system-1", "fstype": "DM_integrity"},
				{"name": "nvme0n1p3", "partlabel": "data-1", "fstype": "DM_integrity"},
				{"name": "nvme0n1p1", "partlabel": "esp-1", "fstype": "vfat"}]}]}`,
		udevadm + "/dev/sda":     "DEVLINKS=/dev/disk/by-id/ata-Slow_1\nID_SERIAL_SHORT=1\n",
		udevadm + "/dev/nvme0n1": "DEVLINKS=/dev/disk/by-id/nvme-Quick_2\nID_SERIAL_SHORT=2\n",
		"losetup":                "/dev/loop7\n", "blockdev": "800\n", "dmsetup": "",
		"integritysetup": "", "mdadm --assemble": "", "cryptsetup open": "",
	})
	server.finds(systemParts, systemParts)
	agrees := true
	server.human.agrees = &agrees
	for place, run := range []string{examineSlow, examineQuick} {
		server.fake.answers[run] = fmt.Sprintf(
			"Array UUID : a\nUpdate Time : Sat Dec 26 21:47:24 2026\nEvents : 110\n"+
				"Array State : AA ('A' == active)\nDevice Role : Active device %d\n", place,
		)
	}
}

func shown(t *testing.T, change func(machine *owned)) *owned {
	t.Helper()

	machine := &owned{attempt: attempted(t)}
	change(machine)
	machine.open(t.Context())

	return machine
}

func serving(t *testing.T, change func(machine *owned)) *owned {
	t.Helper()

	return again(t, func(machine *owned) {
		hold(machine.attempt)
		change(machine)
	})
}
