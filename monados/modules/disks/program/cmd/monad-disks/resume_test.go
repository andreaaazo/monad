// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"fmt"
	"maps"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"
)

const (
	besideBoth   = besideFast + `,"md_system":["` + identity1 + `"]`
	besideFast   = `"md_fast":["35353535353535353535353535353535"]`
	identity1    = "31313131313131313131313131313131"
	identity2    = "32323232323232323232323232323232"
	askNew       = "read | mdadm --examine /dev/dm-9"
	cutA         = `{"new":"/disk/e","old":"/disk/a","start":"e1"}`
	cutC         = `{"new":"/disk/e","old":"/disk/c","start":"e1"}`
	drawnA       = `{"drawn":"e1","new":"/disk/e","old":"/disk/a","start":""}`
	drawnC       = `{"drawn":"e1","new":"/disk/e","old":"/disk/c","start":""}`
	failedA      = `{"failed":"2026-12-24T12:00:00Z","new":"/disk/e","old":"/disk/a","start":"e1"}`
	forgetsCut   = "rm --force /" + keptCut
	identityE    = "sys/class/block/sde1/uevent"
	keptCut      = results + "replace.json"
	saysFailed   = `{"version":1,"failed":`
	openFast     = "open e3 integrity-fast-0"
	openLarge    = "open e3 large-2"
	openSystem   = "open e2 integrity-system-0"
	noneGoesOn   = "a replace was cut, and no start goes on with it: "
	forgetIt     = ". Once nobody needs it, sudo rm /" + keptCut + " forgets it"
	notNow       = "no disk can be replaced now:\n  "
	stoppedShort = "stopped before its end: the next start goes on with it"
	waitsAlone   = "it waits, and tries again by itself: "
	head8        = "read | dd if=/dev/dm-8 bs=131072 count=1 iflag=direct status=none"
	head9        = "read | dd if=/dev/dm-9 bs=131072 count=1 iflag=direct status=none"
	halfDone     = "the replace that gives /disk/e its place stopped before the disk was " +
		"formatted, and no start goes on with it: sudo monad-disks replace /disk/a /disk/e does, " +
		"unless a set used it since"
	eachStart = "the replace that gives /disk/e its place has not ended: each start goes on " +
		"with it by itself, and sudo journalctl --unit=monad-disks-replace.service says how it " +
		"goes. If none runs, sudo monad-disks replace /disk/a /disk/e goes on with it now"
	noStart = "the replace that gives /disk/e its place stopped on a failure, and no start goes " +
		"on with it: sudo journalctl --unit=monad-disks-replace.service says why, and then sudo " +
		"monad-disks replace /disk/a /disk/e goes on with it"
)

func TestReplaceWritesItselfDownBeforeASetTakesTheDisk(t *testing.T) {
	t.Parallel()

	for record, test := range writesDown() {
		want := slices.Concat(test.want[:1], writes(record, "/"+keptCut), test.want[1:])
		code, text, seen := attempt(t, &test.trial)
		at := slices.Index(seen, want[0])
		if code != 0 || at < 0 || !slices.Equal(seen[at:at+len(want)], want) ||
			!slices.Equal(seen[len(seen)-3:], []string{reload, mountE, forgetsCut}) {
			t.Errorf("run() = %d, %q after %q, want it to write %q", code, text, seen, want)
		}
		for _, line := range want[1:4] {
			stopped := test.trial
			stopped.fails = line
			code, _, seen = attempt(t, &stopped)
			if code != 70 || slices.Contains(seen, want[4]) || slices.Contains(seen, forgetsCut) {
				t.Errorf("run() = %d after %q, want no set to take the disk", code, seen)
			}
		}
	}
}

func TestReplaceWritesItselfDownBeforeTheTable(t *testing.T) {
	t.Parallel()

	for record, test := range writesDown() {
		first := map[string]string{cutA: drawnA, cutC: drawnC}[record]
		want := slices.Concat(
			writes(first, "/"+keptCut), []string{nameE, stopE, drawn, settled, "make e"},
		)
		_, _, seen := attempt(t, &test.trial)
		if at := slices.Index(seen, want[0]); at < 0 || !slices.Equal(seen[at:][:len(want)], want) {
			t.Errorf("run() did %q, want %q", seen, want)
		}
		test.trial.times = 1
		for _, line := range want[:len(want)-1] {
			test.trial.fails = line
			code, _, tried := attempt(t, &test.trial)
			if code != 70 || slices.Contains(tried, "make e") {
				t.Errorf("run() = %d after %q, want no format after %q", code, tried, line)
			}
		}
	}
}

func TestReplaceStaysWrittenDownUntilItEnds(t *testing.T) {
	t.Parallel()

	for _, test := range writesDown() {
		test.trial.fails = mountE
		if _, _, seen := attempt(t, &test.trial); slices.Contains(seen, forgetsCut) {
			t.Errorf("run() ran %q, want the record of what did not end", seen)
		}
	}
}

func TestReplaceNamesItsDiskByItself(t *testing.T) {
	t.Parallel()

	for record, test := range writesDown() {
		test.trial.effects[drawn][identityE] = "PARTN=1"
		code, text, seen := attempt(t, &test.trial)
		if want := writes(record, "/"+keptCut)[0]; code != 0 || !slices.Contains(seen, want) {
			t.Errorf("run() = %d, %q after %q, want %q with no name", code, text, seen, want)
		}
	}
	held := resumable(volume(entered(nil)), "")
	code, text, seen := attempt(t, held)
	if code != 70 || !strings.Contains(text, "the kernel does not name the start partition") {
		t.Errorf("run() = %d, %q after %q, want the name of its disk", code, text, seen)
	}
}

func TestReplaceStopsWithoutItsRecord(t *testing.T) {
	t.Parallel()

	for _, test := range writesDown() {
		test.trial.effects[drawn][keptCut] = folder
		code, text, seen := attempt(t, &test.trial)
		if code != 70 || !strings.Contains(text, "is a directory") ||
			slices.Contains(seen, test.want[1]) {
			t.Errorf("run() = %d, %q after %q, want its record first", code, text, seen)
		}
		test.trial.changed[random] = folder
		code, text, seen = attempt(t, &test.trial)
		if code != 70 || !strings.Contains(text, "draw the name of the start partition") ||
			slices.Contains(seen, drawn) {
			t.Errorf("run() = %d, %q after %q, want a name before the table", code, text, seen)
		}
	}
}

func TestReplaceTypedAgainGoesOnWithTheDiskItHadFormatted(t *testing.T) {
	t.Parallel()

	for record, writesAgain := range map[string][]string{
		cutA: nil, failedA: writes(cutA, "/"+keptCut),
		strings.Replace(cutA, "/disk/a", "/disk/b", 1): writes(cutA, "/"+keptCut),
	} {
		test := restarted(record)
		test.asked = ""
		code, text, seen := attempt(t, test)
		begins, ends := goesOnWithMirror()
		if want := slices.Concat(begins, writesAgain, ends); code != 0 ||
			text != "/disk/e"+renewed || !slices.Equal(seen, want) {
			t.Errorf("run() = %d, %q after %q, want %q", code, text, seen, want)
		}
	}
	known := restarted(besides(failedA, `"md_system":["u0"]`))
	known.asked = ""
	want := writes(besides(cutA, `"md_system":["u0"]`), "/"+keptCut)[0]
	if _, _, seen := attempt(t, known); !slices.Contains(seen, want) {
		t.Errorf("run() did %q, want %q", seen, want)
	}
	for _, record := range []string{strings.Replace(cutA, "e1", "e0", 1), erased} {
		test := restarted(record)
		test.asked, test.prints[signatures] = "", "LVM2_member"
		if code, text, _ := attempt(t, test); code != 65 || !strings.Contains(text, "not blank") {
			t.Errorf("run() = %d, %q, want a disk formatted since to be judged anew", code, text)
		}
	}
}

func TestReplaceCutInTheFormatFormatsTheDiskAgain(t *testing.T) {
	t.Parallel()

	for name, test := range cutInTheFormat() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			code, text, seen := attempt(t, &test.trial)
			if code != 0 || text != "/disk/e"+renewed ||
				!slices.Equal(seen[:min(len(seen), len(test.want))], test.want) {
				t.Errorf("run() = %d, %q after %q, want %q", code, text, seen, test.want)
			}
			for place := range test.want {
				failsIn(t, test, place)
			}
		})
	}
}

func TestReplaceCutInTheFormatLeavesADiskInUse(t *testing.T) {
	t.Parallel()

	for told, change := range map[string]func(test *trial){
		"/disk/e is in use":              func(test *trial) { test.busy = errStep },
		"/boot/esp-4 is mounted from it": func(test *trial) { test.effects[stopE] = nil },
	} {
		used := halted(restarted(drawnA))
		change(used)
		code, text, seen := attempt(t, used)
		if code != 65 || !strings.Contains(text, told) || slices.Contains(seen, drawnAgain) {
			t.Errorf("run() = %d, %q after %q, want %q", code, text, seen, told)
		}
	}
}

func TestReplaceCutInTheFormatLeavesWhatWasPutOnTheDiskSince(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		first, third, holds string
	}{
		{"vfat", "DM_integrity", ""},
		{"", "crypto_LUKS", ""},
		{"vfat", "ext4", "ext4"},
		{"vfat", "vfat", "vfat"},
		{"ext4", "DM_integrity", "ext4"},
		{"DM_integrity", "", "DM_integrity"},
	} {
		for _, cut := range cutInTheFormat() {
			cut.trial.prints[head9] = strings.Repeat("\x00", 128<<10)
			cut.trial.prints[signed1] = strings.Repeat(test.first+"\n", 2)
			cut.trial.prints[signed3] = strings.Repeat(test.third+"\n", 2)
			code, text, seen := attempt(t, &cut.trial)
			told := "/disk/e is not blank, it holds " + test.holds + ": if nothing on it counts, " +
				"run sudo wipefs --all /disk/e-part1 /disk/e-part2 /disk/e-part3 /disk/e, then " +
				"try again"
			if formats := slices.Contains(seen, drawnAgain); formats != (test.holds == "") ||
				!formats && (code != 65 || !strings.Contains(text, told)) {
				t.Errorf("run() = %d, %q after %q with %q", code, text, seen, test)
			}
		}
	}
}

func TestReplaceCutInTheFormatLeavesADiskThatASetMayHaveUsedSince(t *testing.T) {
	t.Parallel()

	for name, test := range usedSince() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			cut := halted(restarted(drawnA))
			test.change(cut)
			closes := strings.Replace("sudo dmsetup remove --retry "+test.open+" && ",
				"sudo dmsetup remove --retry  && ", "", 1)
			partitions := "/disk/e-part1 /disk/e-part2 /disk/e-part3 "
			if cut.changed["sys/class/block/sde/sde4/partition"] != "" {
				partitions += "/disk/e-part4 "
			}
			code, text, seen := attempt(t, cut)
			want := "monad-disks: /disk/e may hold files that no other disk has: /disk/e-part" +
				test.told + ". First do what monad-disks status says of it, then restart. Only " +
				"if status still names this replace, and nothing on the disk counts, run " +
				closes + "sudo umount /boot/esp-4 && sudo wipefs --all " + partitions +
				"/disk/e, then try again\n"
			if code != 65 || text != want || !slices.Equal(seen, test.want) {
				t.Errorf("run() = %d, %q after %q, want %q after %q", code, text, seen, want,
					test.want)
			}
		})
	}
}

func TestReplaceCutInTheFormatLeavesABtrfsThatTookTheDiskSince(t *testing.T) {
	t.Parallel()

	for _, magic := range []struct {
		at      int
		refuses bool
	}{{64<<10 + 63, false}, {64<<10 + 64, true}} {
		cut := halted(cutVolume(drawnC))
		noise := cut.prints[head9]
		cut.prints[head9] = noise[:magic.at] + "_BHRfS_M" + noise[magic.at+8:]
		code, text, seen := attempt(t, cut)
		refused := code == 65 && !slices.Contains(seen, drawnAgain) &&
			strings.Contains(text, "/disk/e-part3: a set wrote on it since")
		if refused != magic.refuses || !refused && code != 0 {
			t.Errorf("run() = %d, %q after %q with a btrfs at %d", code, text, seen, magic.at)
		}
	}
}

func TestReplaceCutInTheFormatLeavesAnArrayOnADiskOfABtrfs(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		signed, kinds, head, part string
	}{
		"in the part of the btrfs, beside an old signature": {
			signed3, "DM_integrity\ncrypto_LUKS\n", head9, "3",
		},
		"in the part of the btrfs, with no signature": {signed3, "", head9, "3"},
		"in its own part, under a signature of LUKS":  {signed2, "crypto_LUKS\n", head8, "2"},
	} {
		cut := halted(cutVolume(drawnC))
		cut.prints[test.signed] = test.kinds
		cut.prints[test.head] = leg(mark) + strings.Repeat("\x00", 128<<10-len(leg(mark)))
		code, text, seen := attempt(t, cut)
		if code != 65 || slices.Contains(seen, drawnAgain) ||
			!strings.Contains(text, "/disk/e-part"+test.part+": a set wrote on it since") {
			t.Errorf("run() with one %s = %d, %q after %q", name, code, text, seen)
		}
	}
}

func TestReplaceCutInTheFormatOpensNoPartThatHoldsAnotherKind(t *testing.T) {
	t.Parallel()

	cut := halted(restarted(drawnA))
	cut.changed["sys/class/block/dm-9/dm/name"], cut.prints[signed3] = "", "ext4\n"
	code, text, seen := attempt(t, cut)
	if code != 65 || slices.Contains(seen, openFast) ||
		!strings.Contains(text, "/disk/e is not blank, it holds ext4: ") {
		t.Errorf("run() = %d, %q after %q, want what the disk holds", code, text, seen)
	}
}

func TestReplaceCutInTheFormatStopsWhenThePartsAreNotKnown(t *testing.T) {
	t.Parallel()

	cut := halted(restarted(drawnA))
	cut.changed["sys/class/block/sde/sde3/partition"] = folder
	code, text, seen := attempt(t, cut)
	if code != 70 || slices.Contains(seen, nameE) || !strings.HasPrefix(text, "monad-disks: read "+
		"the kernel: read sys/class/block/sde/sde3/partition: is a directory\n") {
		t.Errorf("run() = %d, %q after %q, want no step on the disk", code, text, seen)
	}
}

func TestReplaceCutInTheFormatWaitsForNoDiskThatIsMute(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		mute := halted(restarted(drawnA))
		mute.hangs = head8
		began := time.Now()
		code, text, seen := attempt(t, mute)
		if took := time.Since(began); code != 65 || took != 15*time.Second ||
			!strings.Contains(text, "/disk/e-part2: it does not read: it gave no answer in 15s") {
			t.Errorf("run() = %d, %q after %q in %v", code, text, seen, took)
		}
	})
}

func TestReplaceCutInTheFormatGoesOnWithWhatTheFormatDidNotReach(t *testing.T) {
	t.Parallel()

	const name = "sys/class/block/dm-9/dm/name"
	for state, test := range map[string]struct {
		change func(cut *trial)
		opens  bool
	}{
		"not reached":         {func(cut *trial) { cut.prints[signed3] = "" }, false},
		"closed by a restart": {func(*trial) {}, true},
	} {
		cut := halted(restarted(drawnA))
		cut.changed[name] = ""
		cut.effects[openFast] = map[string]string{name: "integrity-fast-0"}
		test.change(cut)
		if code, text, seen := attempt(t, cut); code != 0 ||
			slices.Contains(seen, openFast) != test.opens || !slices.Contains(seen, drawnAgain) {
			t.Errorf("run() = %d, %q after %q with a part %s", code, text, seen, state)
		}
	}
}

func TestReplaceTypedAgainAfterAWipeClosesEachLegOnce(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		trial  *trial
		closes []string
	}{
		{restarted(strings.Replace(drawnA, "e1", "e0", 1)), []string{shutFast, shutRoot}},
		{cutVolume(strings.Replace(drawnC, "e1", "e0", 1)), []string{shutRest, shutLarge}},
	} {
		wiped := halted(test.trial)
		wiped.changed["proc/self/mountinfo"] = wiped.effects[stopE]["proc/self/mountinfo"]
		_, text, seen := attempt(t, wiped)
		closed := slices.DeleteFunc(slices.Clone(seen), func(line string) bool {
			return !strings.HasPrefix(line, "dmsetup ")
		})
		if !slices.Equal(closed, test.closes) || !slices.Contains(seen, signatures) ||
			!slices.Contains(seen, drawn) {
			t.Errorf("run() = %q after %q, want %q once, and a table", text, seen, test.closes)
		}
	}
}

func TestAStartGoesOnWithACutReplace(t *testing.T) {
	t.Parallel()

	for name, test := range cuts() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				code, text, seen := attempt(t, &test.trial)
				if code != 0 || text != "" || !slices.Equal(seen, test.want) {
					t.Errorf("run() = %d, %q after %q, want %q", code, text, seen, test.want)
				}
				for place := range test.want {
					cutsAt(t, test, place)
					failsAt(t, test, place)
				}
			})
		})
	}
}

func TestAStartWaitsForWhatRefusesTheReplace(t *testing.T) {
	t.Parallel()

	shut, updated := withThird(restarted(cutA)), withThird(restarted(cutA))
	shut.changed["sys/class/block/dm-10/dm/name"] = ""
	updated.changed[leftWord] = isLeft
	maps.Copy(updated.changed, notOpen())
	alone := cutVolume(cutC)
	alone.gone = append(alone.gone, "disk/b", "sys/class/block/sdb")
	alone.layout = strings.Replace(alone.layout, `{"name": "large-2"`, `{"name": "large-3",
		"disk": "/disk/d", "partition": "/disk/d-part3"}, {"name": "large-2"`, 1)
	alone.changed["sys/class/block/dm-20/dm/name"] = "large-3"
	alone.changed["sys/class/block/dm-20/slaves/sdd3"] = ""
	alone.changed["disk/d-part3"] = "->../dev/sdd3"
	half, asks, rests := restarted(cutA), atRest(cutA), atRest(cutA)
	half.changed["dev/dm-8"] = leg(mark)
	asks.layout, asks.changed[keptLook] = lookable(asks.layout), written12
	for want, test := range map[string]*trial{
		"no disk can enter now: " + holder + " runs. Wait for its end, then type this command " +
			"again": {holder: holder},
		"find whether an update runs: a step failed": {unheld: errStep},
		"/disk/a is still in this server: replace takes the place of a disk that is dead and " +
			"taken out": {gone: []string{fast}},
		notNow + "md_system" + strings.TrimSuffix(beingRead, "\n") + "system": {
			changed: map[string]string{system + "sync_action": "check"},
		},
		notNow + "/disk/c: the disk is missing":            thirdMissing(cutA),
		notNow + "/disk/b: the disk is missing":            alone,
		notNow + "/disk/c: integrity-fast-2 is not open":   shut,
		notNow + onceUpdated():                             updated,
		notNow + strings.TrimSuffix(leftOutSystem(), "\n"): half,
		"read the kernel: read " + system + "sync_action: is a directory": {
			changed: map[string]string{system + "sync_action": folder},
		},
		"read the kernel: read " + keptCut + ": is a directory": {
			changed: map[string]string{keptCut: folder},
		},
		strings.TrimSuffix(fmt.Sprintf(goesOn, "The disks left did not have the changes when look "+
			"--write ended: unless one was copied whole since, they are only on a disk that its "+
			"array would not start from"), "\n"): asks,
		copyWaits: besideACopy(), notNow + "md_fast does not run": rests,
	} {
		waiting := restarted(cutA)
		if test.layout != "" {
			waiting = test
		}
		maps.Copy(waiting.changed, test.changed)
		waiting.holder, waiting.unheld = test.holder, test.unheld
		if test.gone != nil && test.layout == "" {
			waiting.gone = test.gone
		}
		waitsAMinute(t, waiting, want)
	}
}

func TestAStartWaitsForTheEndOfAnUpdateBeforeItTakesTheTurn(t *testing.T) {
	t.Parallel()

	for exit, want := range map[string]string{
		"65": "no disk can enter now: " + onTrial,
		"70": "find whether the version that runs stays: exit status 70",
	} {
		//nolint:gosec // The exit is one of these two.
		left := exec.CommandContext(t.Context(), "sh", "-c", "exit "+exit).Run()
		waiting := restarted(cutA)
		waiting.heard, waiting.fails, waiting.how = true, asksTrial, left
		waiting.holder = holder
		waitsAMinute(t, waiting, want)
		synctest.Test(t, func(t *testing.T) {
			waiting.leaves = 10*time.Minute + 30*time.Second
			_, text, seen := attempt(t, waiting)
			if asked := times(seen, asksTrial); asked != 11 {
				t.Errorf("run() = %q, and asks %d times in ten minutes, want each", text, asked)
			}
		})
	}
}

func TestAStartGoesOnOnceNothingRefusesTheReplace(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		waiting := restarted(cutA)
		waiting.changed[system+"sync_action"] = "resync"
		waiting.late, waiting.later = 90*time.Second, map[string]string{
			system + "sync_action": "idle",
		}
		began := time.Now()
		code, text, seen := attempt(t, waiting)
		begins, ends := goesOnWithMirror()
		want := slices.Concat(
			[]string{waitsAlone + notNow + "md_system is at work: resync"}, begins, ends,
		)
		if took := time.Since(began); code != 0 || !slices.Equal(seen, want) ||
			took != 2*time.Minute {
			t.Errorf("run() = %d, %q after %q in %v, want %q", code, text, seen, took, want)
		}
	})
}

func TestAReplaceThatWaitsLeavesTheDisksAtRest(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		for why, test := range map[string]*trial{
			notNow + "/disk/c: the disk is missing": thirdMissing(cutA), copyWaits: besideACopy(),
		} {
			test.heard, test.leaves = true, 24*time.Hour
			_, text, seen := attempt(t, test)
			if want := []string{waitsAlone + why, stoppedShort}; !slices.Equal(seen, want) {
				t.Errorf("run() = %q after %q in a day, want %q", text, seen, want)
			}
		}

		unread := restarted(cutA)
		unread.fails, unread.leaves = readFast, 24*time.Hour
		_, text, seen := attempt(t, unread)
		if tries := times(seen, readFast); tries < 24 || tries > 30 {
			t.Errorf("run() = %q, and reads a disk that does not read %d times a day", text, tries)
		}
	})
}

func TestAReplaceThatWaitsTriesSoonOnceTheKernelRefusedIt(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		work := filepath.Join(t.TempDir(), "sync_action")
		place(t, work, "idle")
		time.AfterFunc(64*time.Minute, func() { place(t, work, "resync") })
		time.AfterFunc(69*time.Minute+30*time.Second, func() { place(t, work, "idle") })
		unread := restarted(cutA)
		unread.changed[system+"sync_action"] = "->" + work
		unread.fails, unread.leaves = readFast, 71*time.Minute+30*time.Second
		_, text, seen := attempt(t, unread)
		if tries := times(seen, readFast); tries != 9 {
			t.Errorf("run() = %q after %d reads, want seven in an hour, and two once md rests",
				text, tries)
		}
	})
}

func TestAReplaceThatWaitsAsksTheKernelEachMinute(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		back := restarted(cutA)
		back.effects[asksTrial] = map[string]string{"disk/a": "->../dev/sda"}
		back.later, back.late = map[string]string{"disk/a": erased}, 90*time.Second
		back.heard, back.leaves = true, 150*time.Second
		_, text, seen := attempt(t, back)
		if tries := times(seen, asksTrial); tries != 4 {
			t.Errorf("run() = %q after %q, not a minute after the disk went out", text, seen)
		}
	})
}

func TestAStartGoesOnOnceTheMissingDiskIsDeclaredNoMore(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		waiting := thirdMissing(cutA)
		waiting.late, waiting.later = 90*time.Second, map[string]string{
			layout: restarted(cutA).layout,
		}
		began := time.Now()
		code, text, seen := attempt(t, waiting)
		if took := time.Since(began); code != 0 || took != 2*time.Minute {
			t.Errorf("run() = %d, %q after %q in %v, want its end in two minutes", code, text, seen,
				took)
		}
	})
}

func TestAReplaceThatWaitsOpensTheNewDiskOnce(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		shut := func() *trial {
			test := thirdMissing(cutA)
			for place, leg := range map[string][2]string{
				"8": {openSystem, "integrity-system-0"}, "9": {openFast, "integrity-fast-0"},
			} {
				name := "sys/class/block/dm-" + place + "/dm/name"
				test.changed[name] = ""
				test.effects[leg[0]] = map[string]string{name: leg[1]}
			}

			return test
		}
		updated := shut()
		updated.gone, updated.changed[leftWord] = restarted(cutA).gone, isLeft
		maps.Copy(updated.changed, notOpen())
		for why, test := range map[string]*trial{
			"/disk/c: the disk is missing": shut(), onceUpdated(): updated,
		} {
			joins(t, test, 0, "", []string{
				openFast, openSystem, readFast, readSystem, waitsAlone + notNow + why, stoppedShort,
			})
		}

		broken := shut()
		broken.fails = openFast
		if code, text, seen := attempt(t, broken); code != 70 ||
			!strings.Contains(strings.Join(seen, ""), saysFailed) {
			t.Errorf("run() = %d, %q after %q, want the failure in the record", code, text, seen)
		}
	})
}

func TestAStartTakesInTheNewDiskThatAStopLeftWithNoPlace(t *testing.T) {
	t.Parallel()

	_, ends := goesOnWithMirror()
	want := slices.Concat([]string{
		readFast, readSystem,
		raw + "9" + block, raw + "5" + block, bits + "9",
		raw + "8" + block, raw + "1" + block, bits + "8",
	}, slices.DeleteFunc(ends, func(line string) bool { return strings.Contains(line, keptCut) }),
		[]string{forgetsCut})
	for _, asked := range []string{resumeName, ""} {
		left := unplaced()
		left.asked = asked
		if code, text, seen := attempt(t, left); code != 0 || !slices.Equal(seen, want) {
			t.Errorf("run() = %d, %q after %q, want %q", code, text, seen, want)
		}
	}
}

func TestReturnWritesDownWhoIsBesideTheNewDiskItAdds(t *testing.T) {
	t.Parallel()

	back := unplaced()
	back.asked, back.prints[backs+"8"], back.prints[backs+"9"] = returnName, superblock, superblock
	back.prints[raw+"1"+block] = ofLeg(1, "2", idle, 1, idle, idle)
	back.prints[raw+"8"+block] = ofLeg(3, "8", idle, 1, idle, idle)
	want := append(writes(besides(cutA, strings.Replace(besideBoth, identity1, identity2, 1)),
		"/"+keptCut), unchecked("md_system")...)
	_, text, seen := attempt(t, back)
	at := slices.Index(seen, want[0])
	if at < 0 || !slices.Equal(seen[at:at+len(want)+1], append(want, addSystem)) {
		t.Errorf("run() = %q after %q, want %q before the add", text, seen, want)
	}
}

func TestReturnWritesDownNobodyBesideAnotherDisk(t *testing.T) {
	t.Parallel()

	const enters = "mdadm /dev/md_fast --add-spare /dev/dm-10"
	back := withThird(unplaced())
	back.asked, back.prints[backs+"8"], back.prints[backs+"9"] = returnName, superblock, superblock
	back.prints[backs+"10"] = superblock
	back.prints[bits+"8"], back.prints[bits+"9"] = "", ""
	back.prints[raw+"5"+block] = ofLeg(0, "7", 0, idle, idle, idle)
	back.prints[raw+"10"+block] = ofLeg(1, "c", 0, 1, idle, idle)
	synctest.Test(t, func(t *testing.T) {
		_, text, seen := attempt(t, back)
		if !slices.Contains(seen, enters) || strings.Contains(strings.Join(seen, ""), keptCut) {
			t.Errorf("run() = %q after %q, want %q alone", text, seen, enters)
		}
	})
}

func TestAStartLeavesOutANewDiskThatMayHoldWrites(t *testing.T) {
	t.Parallel()

	leftOutFast := strings.NewReplacer("system-0", "fast-0", "md_system", "md_fast").Replace(
		strings.TrimSuffix(leftOutSystem(), "\n"),
	)
	fast9, fast5 := raw+"9"+block, raw+"5"+block
	for name, change := range map[string]func(test *trial){
		"is beside one that it did not meet": func(test *trial) {
			test.changed[keptCut] = besides(cutA, strings.Replace(besideBoth, "35", "30", 1))
		},
		"entered beside nobody known": func(test *trial) {
			test.changed[keptCut] = besides(cutA, `"md_system":["`+identity1+`"]`)
		},
		"is beside nobody": func(test *trial) { test.changed[fast+"dev-dm-5/state"] = "spare" },
		"had a place, by its superblock": func(test *trial) {
			test.prints[fast9] = ofLeg(3, "9", 1, idle, idle, 0)
			test.prints[fast5] = ofLeg(0, "5", 1, idle, idle, 0)
		},
		"had a place, by its bitmap": func(test *trial) {
			test.prints[bits+"9"] = strings.Replace(untouched, fullBits, copiedBits, 1)
		},
		"has a bitmap that does not read": func(test *trial) { test.fails = bits + "9" },
		"does not read":                   func(test *trial) { test.prints[fast9] = "" },
		"lists no disk of its array": func(test *trial) {
			test.prints[fast9] = ofLeg(3, "9", idle, idle, idle, idle)
		},
		"is beside one of another array": func(test *trial) {
			test.prints[fast5] = written("another", 2, idle, idle, 1, idle)
		},
		"is beside one that does not read": func(test *trial) { test.prints[fast5] = "" },
		"is beside one that it does not list": func(test *trial) {
			besideThird(test, "").prints[raw+"10"+block] = ofLeg(0, "5", 0, idle, 1, idle)
		},
		"is beside another with blocks that it lacks": func(test *trial) {
			besideThird(test, "8 16")
		},
		"is beside another that does not read": func(test *trial) {
			besideThird(test, "").prints[raw+"10"+block] = "none"
		},
		"is beside one with blocks that it lacks": func(test *trial) {
			test.changed[fast+"dev-dm-5/bad_blocks"] = "8 16"
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			left := unplaced()
			change(left)
			waitsAMinute(t, left, notNow+leftOutFast)
		})
	}
}

func TestAStartLeavesOutADiskThatNoReplaceGaveAPlace(t *testing.T) {
	t.Parallel()

	spare := cutVolume(cutC)
	spare.changed["dev/dm-8"], spare.prints = leg(mark), unplaced().prints
	spare.changed[keptCut] = besides(cutC, `"md_system":["`+identity1+`"]`)
	spare.prints[raw+"0"+block] = spare.prints[raw+"1"+block]
	waitsAMinute(t, spare, notNow+strings.Replace(
		strings.TrimSuffix(leftOutSystem(), "\n"), "system-0", "system-2", 1,
	))
	ofNobody := unplaced()
	ofNobody.changed[keptCut] = strings.Replace(
		ofNobody.changed[keptCut], "/disk/a", "/dev/disk/by-id/none", 1,
	)
	ofNobody.changed["proc/self/mountinfo"] = whole()
	waitsAMinute(t, ofNobody, notNow+strings.NewReplacer(
		"system-0", "fast-0", "md_system", "md_fast",
	).Replace(leftOutSystem())+"  "+
		strings.TrimSuffix(leftOutSystem(), "\n"))
}

func TestReplaceTypedAgainTakesInOnlyTheDiskOfItsRecord(t *testing.T) {
	t.Parallel()

	for _, record := range []string{
		erased, strings.Replace(cutA, "e1", "e0", 1),
		cutA,
	} {
		typed := unplaced()
		typed.asked, typed.changed[keptCut] = "", record
		if code, text, seen := attempt(t, typed); code != 65 ||
			!strings.HasSuffix(text, "\n  "+leftOutSystem()) || slices.Contains(seen, addFast) {
			t.Errorf("run() = %d, %q after %q, want the disk left out", code, text, seen)
		}
	}
}

func TestAStartGivesADiskItsPlaceOnlyWithItsDataInUse(t *testing.T) {
	t.Parallel()

	ofNobody := strings.Replace(cutA, "/disk/a", "/dev/disk/by-id/none", 1)
	waitsAMinute(t, restarted(ofNobody), notNow+"not mounted at /persist/fast")

	synctest.Test(t, func(t *testing.T) {
		back := resumable(spared(), ofNobody)
		maps.Copy(back.changed, opened(map[string]string{
			"sys/class/block/dm-0/dm/name": "",
			"sys/class/block/dm-4/dm/name": "",
			"sys/class/block/dm-8/dm/name": "integrity-system-0",
			"sys/class/block/dm-9/dm/name": "integrity-fast-0",
			newFast + "state":              "in_sync",
			newFast + "slot":               "0",
			fast + "degraded":              "0",
			newSystem + "state":            "spare",
			newSystem + "slot":             "none",
		}))
		code, text, seen := attempt(t, back)
		want := slices.Concat(
			[]string{raw + "1" + block, raw + "2" + block},
			writes(besides(ofNobody, `"md_system":["`+identity1+`","`+identity2+`"]`), "/"+keptCut),
			unchecked("md_system"), []string{
				strings.Replace(takeRest, "dm-2", "dm-8", 1), addSystem, swapSpare, takeRest,
				enterRest, markRest, reload, mountE, forgetsCut,
			},
		)
		if code != 0 || text != "" || !slices.Equal(seen, want) {
			t.Errorf("run() = %d, %q after %q, want %q", code, text, seen, want)
		}
	})
}

func TestADiskBackAsASpareAsksForThePlaceThatOneTook(t *testing.T) {
	t.Parallel()

	const (
		claim = `{"new":"/disk/b","old":"/dev/disk/by-id/none","start":"b1"}`
		says  = "integrity-system-1 is a spare of md_system, as a spare took its place: " +
			"monad-disks-replace.service gives it back"
		starts = "systemctl start --no-block monad-disks-replace.service"
	)
	asks := append(writes(claim, "/"+keptCut), says, starts)
	copying := map[string]string{
		system + "degraded": "1", system + "sync_action": "recover",
		system + "dev-dm-2/state": "spare",
	}
	for name, test := range map[string]struct {
		change func(test *trial)
		want   []string
		code   int
	}{
		"once the spare is whole": {func(*trial) {}, asks, 0},
		"while md copies the spare": {func(test *trial) {
			maps.Copy(test.changed, copying)
		}, asks, 0},
		"in a place of its own": {func(test *trial) {
			test.effects[enterOld][system+"dev-dm-1/slot"] = "1"
		}, nil, 0},
		"that no declared spare took": {func(test *trial) {
			test.changed[system+"dev-dm-2/slot"] = "none"
		}, nil, 0},
		"while a replace that was cut waits": {func(test *trial) {
			test.changed[keptCut] = cutC
		}, nil, 0},
		"after it failed": {func(test *trial) { test.changed[keptCut] = failedA }, nil, 0},
		"on a server that writes none down": {func(test *trial) {
			test.layout = strings.Replace(test.layout, `"resume"`, `"none"`, 1)
		}, nil, 0},
		"on a system that takes no writes": {func(test *trial) {
			test.fails = asks[0]
		}, asks[:1], 70},
		"and the start of the unit fails": {func(test *trial) { test.fails = starts }, asks, 70},
		"with no name of its own": {func(test *trial) {
			test.changed["sys/class/block/sdb1/uevent"] = "PARTN=1"
		}, nil, 70},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			back := returnsAsASpare()
			test.change(back)
			synctest.Test(t, func(t *testing.T) {
				code, text, seen := attempt(t, back)
				asked := slices.DeleteFunc(slices.Clone(seen), func(line string) bool {
					return !strings.Contains(line, keptCut) && line != says && line != starts
				})
				if code != test.code || !slices.Contains(seen, enterOld) ||
					!slices.Equal(asked, test.want) {
					t.Errorf("run() = %d, %q asks by %q, want %q", code, text, asked, test.want)
				}
			})
		})
	}
}

func TestAStartLeavesAReplaceThatItCannotGoOnWith(t *testing.T) {
	t.Parallel()

	since := noneGoesOn + "/disk/e was formatted since" + forgetIt
	synctest.Test(t, func(t *testing.T) {
		for name, test := range map[string]struct {
			record, want string
			gone         []string
		}{
			"none": {record: erased},
			"gone": {
				cutA, noneGoesOn + "/disk/e is missing" + forgetIt,
				[]string{"disk/e", "sys/class/block/sde"},
			},
			"not declared": {strings.Replace(cutA, "/disk/e", "/disk/x", 1), noneGoesOn +
				"/disk/x is not a disk of this server: declare it, and deploy" + forgetIt, nil},
			"formatted since": {strings.Replace(cutA, "e1", "e0", 1), since, nil},
			"of no name":      {`{"new":"/disk/e","old":"/disk/a"}`, since, []string{identityE}},
			"torn": {
				"{", noneGoesOn + "what was written down of it does not read" + forgetIt, nil,
			},
			"failed":                          {failedA, noStart, nil},
			"cut in the format":               {drawnA, halfDone, nil},
			"cut in the format, and drawn on": {strings.Replace(drawnA, "e1", "e0", 1), since, nil},
		} {
			left := thirdMissing(test.record)
			left.gone = append(left.gone, test.gone...)
			code, text, seen := attempt(t, left)
			if code != 0 || text != "" || strings.Join(seen, "\n") != test.want {
				t.Errorf(
					"run() with one %s = %d, %q after %q, want %q",
					name,
					code,
					text,
					seen,
					test.want,
				)
			}
			left.asked = "status"
			if _, text, _ = attempt(t, left); !strings.Contains(text, test.want) ||
				strings.Contains(text, "its replace, as") !=
					slices.Contains([]string{noStart, halfDone}, test.want) {
				t.Errorf("status with one %s says %q, want %q", name, text, test.want)
			}
		}
	})
}

func TestAStartThatFailsWithNoRoomLeavesNoMount(t *testing.T) {
	t.Parallel()

	const says = "monad-disks: no space left on device: the btrfs has no room for the copy: sudo " +
		"monad-disks replace /disk/c /disk/e mounts it, and says how to make room\n"
	failed := writes(strings.Replace(failedA, "/disk/a", "/disk/c", 1), "/"+keptCut)
	full := cutVolume(cutC)
	full.fails, full.how = copyLarge, syscall.ENOSPC
	code, text, seen := attempt(t, full)
	if want := append([]string{copyLarge, leave}, failed...); code != 70 || text != says ||
		!slices.Equal(seen[len(seen)-len(want):], want) {
		t.Errorf("run() = %d, %q after %q, want %q", code, text, seen, want)
	}
	full.fails = mirrored
	code, text, seen = attempt(t, full)
	if want := append([]string{leave, reload, mountE}, failed...); code != 70 ||
		!strings.Contains(
			text,
			oneCopy,
		) || slices.Contains(seen, startLarge) || !slices.Equal(seen[len(seen)-len(want):], want) {
		t.Errorf("run() = %d, %q after %q, want one copy to be a failure", code, text, seen)
	}
}

func TestAStartThatFailsKeepsWhoWasBesideTheDisk(t *testing.T) {
	t.Parallel()

	failed := restarted(cutA)
	failed.fails = addSystem
	code, _, seen := attempt(t, failed)
	want := writes(besides(failedA, besideBoth), "/"+keptCut)
	if code != 70 || !slices.Equal(seen[len(seen)-len(want):], want) {
		t.Errorf("run() did %q, want %q at the end", seen, want)
	}

	gone := restarted(cutA)
	gone.fails, gone.effects[unchecked("md_fast")[0]] = addFast, map[string]string{"disk/e": erased}
	code, _, seen = attempt(t, gone)
	if code != 70 || strings.Contains(strings.Join(seen, ""), saysFailed) {
		t.Errorf("run() did %q, want no word on a disk that went away", seen)
	}
}

func TestAStartWaitsForADiskThatMayHoldNewerFiles(t *testing.T) {
	t.Parallel()

	mirror, btrfs := withThird(restarted(cutA)), cutVolume(cutC)
	mirror.changed[silentDisks], btrfs.changed[silentDisks] = "/disk/c out", "/disk/b out"
	waitsAMinute(t, mirror, notNow+"/disk/c gave no answer at the last start")
	waitsAMinute(t, btrfs, notNow+"/disk/b gave no answer at the last start")
}

func TestReplaceTypedAgainStartsWhatTheStartLeftStopped(t *testing.T) {
	t.Parallel()

	stopped := atRest(cutA)
	stopped.asked = ""
	begins, ends := goesOnWithMirror()
	code, text, seen := attempt(t, stopped)
	if want := slices.Concat(begins, wakesFast(), ends); code != 0 || !slices.Equal(seen, want) {
		t.Errorf("run() = %d, %q after %q, want %q", code, text, seen, want)
	}

	waiting := atRest(cutA)
	waiting.asked, waiting.changed[keptLook] = "", written12
	waiting.layout = withRead(lookable(waiting.layout))
	if code, text, seen = attempt(t, waiting); code == 0 || slices.Contains(seen, runFast) {
		t.Errorf("run() = %d, %q after %q, want no array started", code, text, seen)
	}
}

func TestReplaceTakesADiskForABlankOneBesideAnotherRecord(t *testing.T) {
	t.Parallel()

	other := resumable(mirror(nil), "")
	maps.Copy(other.changed, map[string]string{
		keptCut: `{"new":"/disk/b","old":"/disk/x","start":"b1"}`, "disk/b-part1": "->../dev/sdb1",
		"sys/class/block/sdb1/uevent": "PARTUUID=b1",
	})
	if code, text, seen := attempt(t, other); code != 0 || !slices.Contains(seen, "make e") {
		t.Errorf("run() = %d, %q after %q, want the disk formatted", code, text, seen)
	}
}

func TestStatusNamesAReplaceThatDidNotEnd(t *testing.T) {
	t.Parallel()

	const enters = ": it enters with its replace, as system says\n"
	reduced := "  md_fast misses 1 of its 2 disks\n  /disk/e: integrity-fast-0 is not in its " +
		"array" + enters
	stopped := "  md_fast does not run, and starts once the replace that system names is typed\n"
	for record, line := range map[string]string{cutA: eachStart, failedA: noStart} {
		for fault, cut := range map[string]*trial{
			reduced: restarted(record), stopped: atRest(record),
		} {
			cut.asked = "status"
			cut.changed["proc/self/mountinfo"] += starts
			code, text, _ := attempt(t, cut)
			want := "fast: not whole\n  not mounted at /persist/fast\n" + fault +
				"large: whole\nsystem: not whole\n  " + line + "\n  md_system misses 1 of its 2 " +
				"disks\n  /disk/e: integrity-system-0 is not in its array" + enters
			if code != 1 || text != want {
				t.Errorf("status = %d, %q, want %q", code, text, want)
			}
		}
	}
}

func TestReturnLeavesTheNewDiskToItsReplace(t *testing.T) {
	t.Parallel()

	const blank = "integrity-system-0 is new to md_system: it enters with its replace, as system " +
		"says"
	for name, test := range map[string]struct {
		change func(test *trial)
		code   int
	}{
		"new":             {func(*trial) {}, 0},
		"in its format":   {func(test *trial) { test.changed[keptCut] = drawnA }, 0},
		"of no replace":   {func(test *trial) { test.changed[keptCut] = erased }, 70},
		"that broke":      {func(test *trial) { test.changed["dev/dm-8"] = leg(mark) }, 70},
		"that reads ill":  {func(test *trial) { test.changed["dev/dm-8"] = folder }, 70},
		"that is mute":    {func(test *trial) { test.hangs, test.fails = backs+"8", "" }, 70},
		"formatted since": {func(test *trial) { test.changed[identityE] = "PARTUUID=e0" }, 70},
	} {
		synctest.Test(t, func(t *testing.T) {
			returned := restarted(cutA)
			returned.asked, returned.fails = returnName, backs+"8\n"+backs+"9"
			test.change(returned)
			code, text, seen := attempt(t, returned)
			if code != test.code || slices.Contains(seen, blank) != (code == 0) {
				t.Errorf("run() with one %s = %d, %q after %q", name, code, text, seen)
			}
		})
	}
}

func TestReturnForgetsAReplaceWhoseDiskASetUsedSince(t *testing.T) {
	t.Parallel()

	const goes = "/disk/e was used since the replace that was formatting it was written down " +
		"here: no replace formats it again"
	for name, test := range map[string]struct {
		change func(test *trial)
		want   []string
		code   int
	}{
		"in every array": {func(*trial) {}, []string{goes, forgetsCut}, 0},
		"as a spare": {func(test *trial) {
			test.prints[backs+"8"], test.prints[backs+"9"] = superblock, superblock
		}, []string{goes, forgetsCut}, 0},
		"in an array that does not run": {func(test *trial) {
			test.prints[backs+"8"], test.fails = "", backs+"8"
		}, []string{goes, forgetsCut}, 70},
		"with a part that no set took yet": {func(test *trial) {
			maps.Copy(test.changed, restarted(drawnA).changed)
			test.gone = slices.DeleteFunc(test.gone, func(name string) bool { return name == fast })
			test.fails, test.changed["dev/dm-9"] = backs+"9", leg("none")
		}, []string{goes, forgetsCut}, 70},
		"and says so when it cannot": {func(test *trial) {
			test.fails = forgetsCut
		}, []string{goes, forgetsCut}, 70},
		"not one that is in its format": {func(test *trial) {
			test.fails, test.changed["dev/dm-8"] = backs+"8\n"+backs+"9", leg("none")
		}, nil, 0},
		"not one that has its format": {func(test *trial) {
			test.changed[keptCut] = cutA
		}, nil, 0},
		"not one of a newer version": {func(test *trial) {
			test.changed[keptCut] = ofNewer(drawnA)
		}, nil, 0},
		"not one formatted since": {func(test *trial) {
			test.changed[identityE] = "PARTUUID=e0"
		}, nil, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			left := leftBehind()
			test.change(left)
			code, text, seen := attempt(t, left)
			said := slices.DeleteFunc(slices.Clone(seen), func(line string) bool {
				return line != goes && !strings.Contains(line, keptCut)
			})
			judged := slices.ContainsFunc(seen, func(line string) bool {
				return strings.HasPrefix(line, "integrity-system-0 ")
			})
			enters := strings.Contains(strings.Join(seen, "\n"), "it enters with its replace")
			if code != test.code || !slices.Equal(said, test.want) || !judged ||
				enters && test.want != nil {
				t.Errorf("run() = %d, %q after %q, want %d, %q", code, text, seen, test.code,
					test.want)
			}
		})
	}
}

func TestReturnKeepsAReplaceWhoseDiskNoSetUsedSince(t *testing.T) {
	t.Parallel()

	beside, ofBtrfs := withThird(restarted(drawnA)), cutVolume(drawnC)
	beside.prints[backs+"10"] = superblock
	for asks, test := range map[string]*trial{backs + "10": beside, backs + "8": ofBtrfs} {
		test.asked, test.fails = returnName, backs+"8\n"+backs+"9"
		code, text, seen := attempt(t, test)
		if !slices.Contains(seen, asks) || slices.Contains(seen, forgetsCut) {
			t.Errorf("run() = %d, %q after %q, want the record to stay", code, text, seen)
		}
	}
}

func TestReturnNamesBothARecordThatStaysAndADiskThatDoes(t *testing.T) {
	t.Parallel()

	left := leftBehind()
	left.fails = forgetsCut + "\n" + backs + "8"
	code, text, seen := attempt(t, left)
	if code != 70 ||
		text != "monad-disks: a step failed\na disk stays out for a failure, which is "+
			"named above\n" {
		t.Errorf("run() = %d, %q after %q, want both failures", code, text, seen)
	}
}

func TestStatusNamesNoReplaceOfADiskThatASetUsedSince(t *testing.T) {
	t.Parallel()

	left := leftBehind()
	left.asked, left.changed[keptCut] = "status", erased
	left.changed[asideDisks] = "integrity-system-0" + strings.TrimSuffix(wroteOn, "\n")
	left.changed["run/monad-disks-start"] = "menu"
	left.changed["proc/self/mountinfo"] += starts
	code, text, _ := attempt(t, left)
	want := "fast: not whole\n  not mounted at /persist/fast\n  md_fast does not run" + allBack +
		settles + "\nlarge: not whole\n  /disk/c: the disk is missing\nsystem: not whole\n" +
		"  this start runs from the disk chosen in the menu: its files may not be the newest\n" +
		"  it is not noted on each of its start partitions, so the next start may run from it " +
		"again: sudo journalctl --boot --unit='monad-boot-align-*' says why\n" +
		"  what is written now stays on this disk: copy what you need to another machine before " +
		"you restart" + kept + "  leave /disk/e" + together +
		"  in use: /disk/b; when it was last written is not known; taken by hand, in the menu\n" +
		"  set aside: /disk/e," + wroteOn + "  md_system misses 1 of its 2 disks\n" +
		"  /disk/c: the disk is missing\n"
	if code != 1 || text != want {
		t.Errorf("status = %d, %q, want %q", code, text, want)
	}
}

// usedSince gives each state of a disk that stops its format, with what is open on it then.
//
//nolint:funlen // A table of states.
func usedSince() map[string]struct {
	change     func(cut *trial)
	told, open string
	want       []string
} {
	const (
		used    = "a set wrote on it since its format was cut"
		both    = "integrity-fast-0 integrity-system-0"
		alone   = "integrity-system-0"
		signed4 = "wipefs --noheadings --output TYPE /disk/e-part4"
		named   = "sys/class/block/dm-9/dm/name"
	)
	zeros := strings.Repeat("\x00", 128<<10)
	holds := func(at int, words string) string { return zeros[:at] + words + zeros[at+len(words):] }
	before := []string{readable, readable2, signed2, head8, readable3, signed3, head9}
	opens := slices.Insert(slices.Clone(before), 6, openFast)

	return map[string]struct {
		change     func(cut *trial)
		told, open string
		want       []string
	}{
		"every array": {func(cut *trial) {
			cut.prints[head8], cut.prints[head9] = holds(4096, mark), holds(4096, mark)
		}, "2: " + used, both, before[:4]},
		"the system alone": {func(cut *trial) {
			cut.prints[head8] = holds(4096, mark)
		}, "2: " + used, both, before[:4]},
		"the fast data alone": {func(cut *trial) {
			cut.prints[head9] = holds(4096, mark)
		}, "3: " + used, both, before},
		"an array, whose superblock mdadm then erased": {func(cut *trial) {
			cut.prints[head8] = holds(8192, "bitm")
		}, "2: " + used, both, before[:4]},
		"an array, beside an old signature of LUKS": {func(cut *trial) {
			cut.prints[signed2] = "DM_integrity\ncrypto_LUKS\n"
			cut.prints[head8] = holds(4096, mark)
		}, "2: " + used, both, before[:4]},
		"an array, under a signature of LUKS alone": {func(cut *trial) {
			cut.prints[signed3], cut.prints[head9] = "crypto_LUKS\n", holds(4096, mark)
		}, "3: " + used, both, before},
		"an array, in its last block read": {func(cut *trial) {
			cut.prints[head8] = holds(len(zeros)-1, "x")
		}, "2: " + used, both, before[:4]},
		"a part that does not read": {func(cut *trial) {
			cut.fails = head8
		}, "2: it does not read: a step failed", both, before[:4]},
		"a part that reads short": {func(cut *trial) {
			cut.prints[head8] = zeros[1:]
		}, "2: it does not read: unexpected EOF", both, before[:4]},
		"a part that is closed, and whose signature does not read": {func(cut *trial) {
			cut.changed[named], cut.prints[signed3], cut.fails = "", "", readable3
		}, "3: it does not read: a step failed", alone, before[:5]},
		"a part that cannot be searched": {func(cut *trial) {
			cut.fails = signed2
		}, "2: a step failed", both, before[:3]},
		"a part that opens, and was used": {func(cut *trial) {
			cut.changed[named] = ""
			cut.effects[openFast] = map[string]string{named: "integrity-fast-0"}
			cut.prints[head9] = holds(4096, mark)
		}, "3: " + used, both, opens},
		"a part that does not open": {func(cut *trial) {
			cut.changed[named], cut.fails = "", openFast
		}, "3: it does not open: a step failed", alone, opens[:7]},
		"the first part, with none open": {func(cut *trial) {
			cut.changed[named], cut.changed["sys/class/block/dm-8/dm/name"] = "", ""
			cut.fails = openSystem
		}, "2: it does not open: a step failed", "", append(before[:3:3], openSystem)},
		"a part beside what the kernel does not say": {
			func(cut *trial) {
				cut.effects[signed2] = map[string]string{"sys/class/block/dm-12/dm/name": folder}
			}, "2: read the kernel: read sys/class/block/dm-12/dm/name: is a directory", both,
			before[:4],
		},
		"a part that opens as no device": {func(cut *trial) {
			cut.changed[named] = ""
		}, "3: it does not read: integrity-fast-0" + moved, alone, opens[:7]},
		"a part that no set declares": {func(cut *trial) {
			cut.changed["sys/class/block/sde/sde4/partition"] = "4"
			cut.prints[signed4] = "crypto_LUKS\n"
		}, "4: it does not open: no set of this server declares it", both, append(
			slices.Clone(before), "monad-disk-readable /disk/e-part4", signed4,
		)},
		"a part that its format still holds": {func(cut *trial) {
			cut.changed[named], cut.prints[head9] = "temporary-cryptsetup-7", holds(4096, mark)
		}, "3: " + used, alone + " temporary-cryptsetup-7", before},
		"a part with no signature, still open": {func(cut *trial) {
			cut.prints[signed3], cut.prints[head9] = "", holds(4096, mark)
		}, "3: " + used, both, before},
	}
}

// cuts gives a server for each place where a stop can have cut its replace.
func cuts() map[string]*gift {
	begins, ends := goesOnWithMirror()
	inFast, _ := besideIn(cutA)
	both := slices.Concat(begins, ends)
	shut, taken, ending := restarted(cutA), restarted(cutA), restarted(cutA)
	maps.Copy(shut.changed, map[string]string{
		"sys/class/block/dm-8/dm/name": "", "sys/class/block/dm-9/dm/name": "",
	})
	shut.effects[openFast] = map[string]string{"sys/class/block/dm-9/dm/name": "integrity-fast-0"}
	shut.effects[openSystem] = map[string]string{
		"sys/class/block/dm-8/dm/name": "integrity-system-0",
	}
	maps.Copy(taken.changed, map[string]string{
		newSystem + "state": "in_sync", newSystem + "slot": "0", system + "degraded": "0",
	})
	maps.Copy(ending.changed, taken.changed)
	maps.Copy(ending.changed, map[string]string{
		newFast + "state": "in_sync", newFast + "slot": "0", fast + "degraded": "0",
		fast + "sync_action": "idle", "proc/self/mountinfo": whole(),
	})
	ending.gone = []string{"disk/a", "sys/class/block/sda"}
	shutLeg := cutVolume(cutC)
	shutLeg.changed["sys/class/block/dm-9/dm/name"] = ""
	shutLeg.effects[openLarge] = map[string]string{"sys/class/block/dm-9/dm/name": "large-2"}
	copies := []string{
		readSystem, reach, addSystem, stopScrub, dropDate, saveDate, syncDate, emptied, listed,
		advanced, copyLarge, emptied, mirrored, leave, reread, startLarge, bootAgain, reload,
		mountE, forgetsCut,
	}

	return map[string]*gift{
		"in no set":               {both, *restarted(cutA)},
		"in no set, and not open": {append([]string{openFast, openSystem}, both...), *shut},
		"in the system alone": {slices.Concat(
			begins[:1], begins[2:], inFast, unchecked("md_fast"), []string{
				addFast, startFast, bootAgain, reload, mountE, forgetsCut,
			},
		), *taken},
		"in each set, before its end": {[]string{reload, mountE, forgetsCut}, *ending},
		"of a btrfs":                  {copies, *cutVolume(cutC)},
		"of a btrfs, and not open":    {append([]string{openLarge}, copies...), *shutLeg},
	}
}

// cutsAt stops the server at one of the lines: nothing says that the replace failed.
func cutsAt(t *testing.T, test *gift, place int) {
	t.Helper()

	stopped := test.trial
	stopped.cut = test.want[place]
	place = slices.Index(test.want, stopped.cut)
	code, text, seen := attempt(t, &stopped)
	if code != 0 || text != "" || !slices.Equal(seen[:place+1], test.want[:place+1]) ||
		strings.Contains(strings.Join(seen, ""), saysFailed) {
		t.Errorf("run() = %d, %q after %q, cut at %q", code, text, seen, stopped.cut)
	}
	opensLast(t, test.want, seen)
}

// failsAt makes one of the lines fail, which is written down, unless each copy is whole and only
// its
// mount stays. A disk that does not read is tried again.
func failsAt(t *testing.T, test *gift, place int) {
	t.Helper()

	stopped := test.trial
	stopped.fails, stopped.leaves = test.want[place], 30*time.Second
	waits := strings.HasPrefix(stopped.fails, "monad-disk-readable")
	place, ended := slices.Index(test.want, stopped.fails), stopped.fails == leave
	code, text, seen := attempt(t, &stopped)
	if code != map[bool]int{true: 0, false: 70}[waits] ||
		!slices.Equal(seen[:place+1], test.want[:place+1]) ||
		strings.Contains(strings.Join(seen, ""), saysFailed) == (waits || ended) {
		t.Errorf("run() = %d, %q after %q, failed at %q", code, text, seen, stopped.fails)
	}
	opensLast(t, test.want, seen)
}

// opensLast wants each copy of a whole run before the start of a unit of the data.
func opensLast(t *testing.T, whole, seen []string) {
	t.Helper()

	opens := slices.IndexFunc(seen, func(line string) bool {
		return strings.HasPrefix(line, "systemctl start /persist")
	})
	for _, line := range []string{addFast, addSystem, copyLarge, mirrored} {
		if opens >= 0 && slices.Contains(whole, line) && !slices.Contains(seen[:opens], line) {
			t.Errorf("run() starts the data before %q: %q", line, seen)
		}
	}
}

// writesDown gives each replace of a disk that is whole at its end, with the last step of the
// format
// and the first after it.
func writesDown() map[string]*gift {
	return map[string]*gift{
		cutA: {[]string{"make e", raw + "5" + block}, *resumable(mirror(nil), "")},
		cutC: {[]string{addKey, addSystem}, *resumable(volume(nil), "")},
	}
}

func cutVolume(record string) *trial {
	test := resumable(unmounted(), record)
	maps.Copy(test.changed, entered(map[string]string{"sys/class/block/dm-7/dm/name": ""}))
	delete(test.changed, newSystem+"state")
	delete(test.changed, newSystem+"slot")
	test.changed["dev/dm-8"] = leg("none")

	return test
}

// goesOnWithMirror gives what goes on with the disk of two arrays, one of them stopped: what comes
// before the record is written again, and after.
func goesOnWithMirror() (begins, ends []string) {
	inFast, inBoth := besideIn(cutA)

	return []string{readFast, readSystem}, slices.Concat(
		inFast, unchecked("md_fast"), []string{addFast}, inBoth, unchecked("md_system"),
		[]string{addSystem, startFast, bootAgain, reload, mountE, forgetsCut},
	)
}

// wakesFast gives what starts the fast data that a start left stopped, once a person types it.
func wakesFast() []string {
	return []string{askNew, askFast, strings.Replace(goesBack, "%s", "", 1), runFast}
}

// ofLeg gives the superblock of a leg, whose identity is its device.
func ofLeg(number uint32, device string, places ...uint16) string {
	return side{
		places: places, counter: 41, moment: 40, number: number, identity: device[0],
	}.bytes()
}

func cutInTheFormat() map[string]*gift {
	const lets = stopE + " unlock-large-2.service"
	detached := halted(cutVolume(drawnC))
	detached.layout = strings.Replace(detached.layout, `"large-2", "disk": "/disk/e"`,
		`"large-2", "unlock": "unlock-large-2.service", "disk": "/disk/e"`, 1)
	detached.effects[lets] = maps.Clone(detached.effects[stopE])
	maps.Copy(detached.effects[lets], detached.effects[shutLarge])

	return map[string]*gift{
		"of two arrays": {slices.Concat(
			[]string{
				readable,
				readable2,
				signed2,
				head8,
				readable3,
				signed3,
				head9,
				nameE,
				stopE,
				shutFast,
				shutRoot,
				readable,
				signed1,
				signed2,
				signed3,
				againFast,
				againSystem,
			},
			writes(drawnA, "/"+keptCut), []string{nameE, stopE, drawnAgain, settled, "make e"},
			writes(cutA, "/"+keptCut),
		), *halted(restarted(drawnA))},
		"of a btrfs": {slices.Concat(
			[]string{
				readable,
				readable2,
				signed2,
				head8,
				readable3,
				signed3,
				head9,
				nameE,
				lets,
				shutRest,
				readable,
				signed1,
				signed2,
				signed3,
				againSystem,
				askKey,
				keyOpens,
				reach,
				againFast,
			},
			writes(drawnC, "/"+keptCut),
			[]string{nameE, lets, drawnAgain, settled, "make e", addKey},
			writes(cutC, "/"+keptCut),
		), *detached},
	}
}

// failsIn fails one step of a replace, and wants nothing after it but the end of a mount.
func failsIn(t *testing.T, test *gift, place int) {
	t.Helper()

	if slices.Index(test.want, test.want[place]) != place {
		return
	}
	stopped := test.trial
	stopped.fails = test.want[place]
	code, _, seen := attempt(t, &stopped)
	after := append(slices.Clone(test.want[:place+1]), leave)
	if code == 0 || !slices.Equal(seen, after) && !slices.Equal(seen, after[:place+1]) {
		t.Errorf("run() = %d after %q, want %q", code, seen, after)
	}
}

// halted gives the same server, stopped in the format of its disk: each leg is open, as the format
// leaves it, and its start partition is mounted.
func halted(test *trial) *trial {
	test.asked = ""
	test.changed["sys/class/block/sde1/dev"] = "8:4"
	for _, number := range []string{"1", "2", "3"} {
		test.changed["sys/class/block/sde/sde"+number+"/partition"] = number
	}
	zeros := strings.Repeat("\x00", 128<<10)
	maps.Copy(test.prints, map[string]string{
		signed2: "DM_integrity\n", signed3: "DM_integrity\n", head8: zeros, head9: zeros,
	})
	if strings.Contains(test.layout, `"large-2", "disk": "/disk/e"`) {
		test.prints[signed3], test.prints[head9] = "crypto_LUKS\n", strings.Repeat("\x5a", 128<<10)
	}
	test.changed["proc/self/mountinfo"] = whole()
	test.effects[stopE] = map[string]string{
		"proc/self/mountinfo": strings.Split(whole(), "34 21 ")[0],
	}
	test.effects[mountE] = map[string]string{"proc/self/mountinfo": whole()}
	for line, device := range map[string]string{
		shutFast: "dm-9", shutRoot: "dm-8", shutLarge: "dm-9", shutRest: "dm-8",
	} {
		test.effects[line] = map[string]string{"sys/class/block/" + device + "/dm/name": ""}
	}

	return test
}

// leftBehind gives a server that started from a disk which went out during the format of a replace:
// the new disk has the files written since, and the one that went on with it is missing.
func leftBehind() *trial {
	test := atRest(drawnA)
	test.asked = returnName
	test.gone = append(test.gone, "disk/c", "sys/class/block/sdc")
	test.changed["dev/dm-8"], test.changed["dev/dm-9"] = leg(mark), leg(mark)
	for _, device := range []string{"8", "9"} {
		test.prints[backs+device] = strings.Replace(superblock, "spare", active, 1)
		test.prints[raw+device+block] = ofLeg(3, device, idle, idle, idle, 0)
	}

	return test
}

func leftOutSystem() string {
	return strings.Replace(leftOut, "integrity-system-4", "integrity-system-0", 1)
}

// restarted gives a server that a power cut stopped once the replace of /disk/a had formatted its
// disk, and before a set took it.
func restarted(record string) *trial {
	test := resumable(closed("1024000"), record)
	maps.Copy(test.changed, opened(map[string]string{
		"sys/class/block/dm-8/dm/name": "integrity-system-0",
		"sys/class/block/dm-9/dm/name": "integrity-fast-0",
	}))
	maps.Copy(test.changed, test.effects[runFast])
	test.gone = []string{"disk/a", "sys/class/block/sda", system + "dev-dm-0/", fast + "dev-dm-4/"}
	delete(test.changed, system+"dev-dm-0/state")
	delete(test.changed, fast+"dev-dm-4/state")

	return test
}

// thirdMissing gives the same server with a third disk of its fast data declared, and not there.
func thirdMissing(record string) *trial {
	test := withThird(restarted(record))
	test.gone = append(test.gone, "disk/c", "sys/class/block/sdc")

	return test
}

// notOpen closes the third disk of the fast data, which is there.
func notOpen() map[string]string {
	return map[string]string{
		"sys/class/block/dm-10/dm/name": "", "sys/class/block/sdc/sdc4/partition": "4",
	}
}

func onceUpdated() string {
	return "/disk/c: integrity-fast-2 is not open: " + keeps + typed + anyOther +
		strings.Replace(mayHang, "/disk/d", "/disk/c", 1)
}

// atRest gives the same server, whose start left the fast data stopped.
func atRest(record string) *trial {
	test := restarted(record)
	test.gone = append(test.gone, fast)
	maps.DeleteFunc(
		test.changed,
		func(name, _ string) bool { return strings.HasPrefix(name, fast) },
	)

	return test
}

// besideACopy gives a server whose data are in use, where a copy of look --write waits for its
// answer.
func besideACopy() *trial {
	test := resumable(mirror(nil), cutA)
	maps.Copy(test.changed, atRest(cutA).changed)
	test.changed[keptLook], test.changed["proc/self/mountinfo"] = written12, whole()
	test.layout = lookable(test.layout)

	return test
}

// besideIn gives what writes down who is in the fast data, then in the system too, as a disk
// enters.
func besideIn(record string) (inFast, inBoth []string) {
	return append([]string{raw + "5" + block}, writes(besides(record, besideFast), "/"+keptCut)...),
		append([]string{raw + "1" + block}, writes(besides(record, besideBoth), "/"+keptCut)...)
}

// besideThird gives the fast data one more disk in use, with these blocks that it could not write.
func besideThird(test *trial, blocks string) *trial {
	maps.Copy(withThird(test).changed, map[string]string{
		fast + "dev-dm-10/state": "in_sync", fast + "dev-dm-10/slot": "0",
		fast + "dev-dm-10/bad_blocks": blocks,
	})
	test.prints[raw+"10"+block] = ofLeg(2, "5", idle, idle, 1, idle)

	return test
}

func besides(record, names string) string {
	return strings.Replace(record, `"new"`, `"beside":{`+names+`},"new"`, 1)
}

// resumable gives a server that writes down each replace, with one that did not end when it has a
// record.
func resumable(test *trial, record string) *trial {
	opens := `"integrity-fast-0": "` + openFast + `", "integrity-system-0": "` + openSystem + `"`
	if strings.Contains(test.layout, `"large-2", "disk": "/disk/e"`) {
		opens = `"integrity-system-2": "open e2 integrity-system-2", "large-2": "` + openLarge + `"`
	}
	test.layout = strings.NewReplacer(
		`"mounts"`, `"resume": {"unit": "monad-disks-replace.service",
			"result": "/`+keptCut+`"}, "mounts"`,
		`"format": ["make e"]`, `"format": ["make e"], "open": {`+opens+`}`,
	).Replace(test.layout)
	test.effects[mountE] = nil
	test.effects[forgetsCut] = map[string]string{keptCut: erased}
	named := map[string]string{
		"disk/e-part1": "->../dev/sde1", identityE: "PARTN=1\nPARTUUID=e1",
	}
	if record == "" && test.asked == "" {
		test.effects[drawn] = named
	} else {
		maps.Copy(test.changed, named)
	}
	if record != "" {
		test.asked, test.changed[keptCut], test.leaves = resumeName, record, 20*time.Minute
	}
	if test.prints == nil {
		test.prints = make(map[string]string)
	}
	for _, device := range []string{"1", "2", "5"} {
		if test.prints[raw+device+block] == "" {
			test.prints[raw+device+block] = ofLeg(2, device, idle, idle, 1, idle)
		}
	}

	return test
}

// returnsAsASpare gives a server whose /disk/b is back, and whose first spare has its place.
func returnsAsASpare() *trial {
	test := resumable(away(), erased)
	wasIn(test)
	test.asked = returnName
	test.layout = strings.Replace(test.layout, `{"device": "/disk/b"`, `{"device": "/disk/b",
		"partitions": {"esp": "/disk/b-part1"}`, 1)
	maps.Copy(test.changed, map[string]string{
		system + "degraded": "0", system + "dev-dm-2/state": "in_sync,write_mostly",
		system + "dev-dm-2/slot": "1", "sys/class/block/sdb1/uevent": "PARTN=1\nPARTUUID=b1",
	})
	test.effects[enterOld] = map[string]string{
		system + "dev-dm-1/state": "spare", system + "dev-dm-1/slot": "none",
	}

	return test
}

// unplaced gives a server that a power cut stopped once each array had taken the new disk, and
// before
// it had a place: beside the number 2 alone, which proves nothing.
func unplaced() *trial {
	test := restarted(besides(cutA, besideBoth))
	test.changed["dev/dm-8"], test.changed["dev/dm-9"] = leg(mark), leg(mark)
	test.prints[bits+"8"], test.prints[bits+"9"] = untouched, untouched
	for device, number := range map[string]uint32{"1": 2, "5": 2, "8": 3, "9": 3} {
		test.prints[raw+device+block] = ofLeg(number, device, idle, idle, 1, idle)
	}

	return test
}

// waitsAMinute says that a refusal ends nothing: it is said once, and tried again each minute.
func waitsAMinute(t *testing.T, test *trial, want string) {
	t.Helper()

	synctest.Test(t, func(t *testing.T) {
		test.leaves = 150 * time.Second
		code, text, seen := attempt(t, test)
		said := slices.DeleteFunc(slices.Clone(seen), func(line string) bool {
			return strings.HasPrefix(line, "read | ") ||
				strings.HasPrefix(line, "monad-disk-readable")
		})
		if code != 0 || text != "" ||
			!slices.Equal(
				said,
				[]string{
					waitsAlone + want,
					stoppedShort,
				},
			) {
			t.Errorf("run() = %d, %q after %q, want it to wait: %q", code, text, seen, want)
		}
	})
}
