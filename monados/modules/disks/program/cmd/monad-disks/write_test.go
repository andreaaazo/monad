// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:dogsled,goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"errors"
	"os"
	"slices"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

const (
	all       = "/run/monad-disks-look/.data"
	askUsed   = "read | mdadm --examine /dev/dm-4"
	atAll     = "mount --mkdir=0700 --types btrfs --options " + atOnce + "id=5 " + byLook + all
	atOnce    = "nosuid,nodev,noexec,noatime,subvol"
	byLook    = "/dev/mapper/look-fast "
	closeCopy = "umount /run/monad-disks-look/copy"
	compares  = "compare " + all + "/@fast " + all + "/look-fast"
	copyAll   = "btrfs subvolume snapshot " + all + "/@fast " + all + "/look-fast"
	cutKeep   = "ID 257 gen 12 cgen 10 top level 5 parent_uuid aaaa uuid bbbb path @fast\n" +
		"ID 256 gen 10 cgen 9 top level 5 parent_uuid -      uuid aaaa path look-fast\n"
	copyOf     = "ID 257 gen 12 cgen 10 top level 5 parent_uuid aaaa uuid bbbb path look-fast\n"
	dataOnly   = "ID 256 gen 10 cgen 9 top level 5 parent_uuid -      uuid aaaa path @fast\n"
	untyped    = "forget what was typed"
	dropAll    = "btrfs subvolume delete --recursive --commit-after " + all + "/look-fast"
	exchanges  = "exch " + all + "/look-fast " + all + "/@fast"
	forgetLook = "rm --force /" + keptLook
	freeAll    = "read | df --output=avail --block-size=1M " + all
	freesAll   = "btrfs subvolume sync " + all
	letAll     = "umount --lazy " + all
	listAll    = "read | btrfs subvolume list -g -c -u -q " + all
	noChange   = "in all 0 changed, 0 added, 0 removed, 0 not read; above, at most 100 of each"
	openWrite  = "cryptsetup open --disable-locks --key-file=/keys/fast /dev/md_fast look-fast"
	question   = "systemd-ask-password --echo=yes --timeout=0 Write keep to make the copy the " +
		"data, or drop to remove it:"
	stale = "the data in use changed after this copy was made, and a keep would lose that: copy " +
		"what you need out of it, then drop it"
	writing12 = `{"began":"2026-12-24T12:00:00Z","device":"/disk/b","disks":null,"used":5000,` +
		`"takes":12}`
	unreadAll = "rm --force /" + keptFast
	usedAll   = "read | df --output=used --block-size=1M " + all
	writeB    = "write-disk 256 /disk/b"
)

func TestLookToWriteOpensAShellWithACopy(t *testing.T) {
	t.Parallel()

	opens := strings.Replace(openLook, " open-disk ", " write-disk ", 1)
	joins(t, toWrite("look --write /disk/b"), 0, "", []string{stopRead, opens, resumes})

	waiting := waitsFor("look --write /disk/b")
	joins(t, waiting, 0, "", []string{stopRead, opens, copyWaits})
	waiting.asked = "look /disk/b"
	joins(t, waiting, 0, "", []string{stopRead, openLook, copyWaits})
	gone := waitsFor("look --write /disk/b")
	gone.gone = append(gone.gone, "disk/b")
	alone := strings.Replace(opens, "size=768M", "size=256M", 1)
	joins(t, gone, 0, "", []string{stopRead, alone, copyWaits})
}

func TestLookToWriteEndsWithWhatWaitsThen(t *testing.T) {
	t.Parallel()

	opens := strings.Replace(openLook, " open-disk ", " write-disk ", 1)
	left, answered := toWrite("look --write /disk/b"), waitsFor("look --write /disk/b")
	left.effects[opens] = map[string]string{keptLook: written12}
	joins(t, left, 0, "", []string{stopRead, opens, copyWaits})
	answered.effects[opens] = map[string]string{keptLook: erased}
	joins(t, answered, 0, "", []string{stopRead, opens, resumes})
}

func TestLookToWriteRefusesDataThatAServiceMayUse(t *testing.T) {
	t.Parallel()

	for want, change := range map[string]func(test *trial){
		"the fast data are in use at /persist/fast: copy a file straight there, from the shell " +
			"of sudo monad-disks look. A copy that waits has its answer once they are closed: " +
			"sudo umount /persist/fast, then try again": func(test *trial) {
			test.changed["proc/self/mountinfo"] = mounted("/", "/persist/large", "/persist/fast")
		},
		"the fast data are unlocked, so a service may open them: sudo systemctl stop " +
			"systemd-cryptsetup@fast.service, or sudo cryptsetup close fast when a person opened " +
			"them. Then try again": func(test *trial) {
			test.changed["sys/class/block/dm-29/dm/name"] = "fast"
		},
		"no data of this server stay closed while a disk is out: copy a file straight to its " +
			"place, from the shell of sudo monad-disks look": func(test *trial) {
			test.layout = strings.Replace(test.layout, `"key": "/keys/fast",`, "", 1)
		},
	} {
		for _, asked := range []string{"look --write /disk/b", writeB} {
			test := waitsFor(asked)
			change(test)
			joins(t, test, 65, "monad-disks: "+want+"\n", nil)
		}
	}
	for _, asked := range []string{"look --write /disk/b", writeB, "look --write /disk/a"} {
		stopped := toWrite(asked)
		stopped.gone = append(stopped.gone, "sys/block/md_fast/")
		joins(t, stopped, 65, "monad-disks: md_fast does not run: monad-disks status says what it "+
			"misses\n", nil)
	}
	for _, asked := range []string{"look --write /disk/a", "write-disk 256 /disk/a"} {
		joins(t, toWrite(asked), 65, "monad-disks: /disk/a has nothing old to show:\n  "+
			"integrity-fast-0 is in md_fast\n  integrity-system-0 is in md_system\n", nil)
	}
	joins(t, toWrite("write-disk x /disk/b"), 70,
		"monad-disks: strconv.Atoi: parsing \"x\": invalid syntax\n", nil)
}

func TestLookToWriteNeedsRootAndADisk(t *testing.T) {
	t.Parallel()

	for asked, want := range map[string]string{
		"look --write": "look", "look --write /b": "look", "write-disk 1 /b": "write-disk",
		"replace --write /b": "replace", "look /disk/a /b": "", "look --write /b /c": "",
		"write-disk /disk/b": "",
	} {
		code, text := 77, "monad-disks: "+want+" needs root: run it through sudo\n"
		if want == "" {
			code, text = 64, usage
		}
		answers(t, asked, nil, code, text)
	}
}

func TestWriteDiskChangesTheDataOnlyByAKeep(t *testing.T) {
	t.Parallel()

	differ := []string{
		`changed: "db/1"`,
		`added: "\x1b[2J"`,
		"in all 1 changed, 1 added, 0 removed, 0 not read; " +
			"above, at most 100 of each",
		untyped,
		question,
	}
	for answer, more := range map[string][]string{
		"keep\n":  {exchanges, dropAll, freesAll, forgetLook, "kept: the copy is the data now"},
		" drop\n": {dropAll, freesAll, forgetLook, "dropped: the data are as they were"},
		"kepp\n":  nil, "keep nothing\n": nil, "do not keep\n": nil, "KEEP\n": nil,
		"drops\n": nil, "\n": nil,
	} {
		test := toWrite(writeB)
		test.prints[question] = answer
		stopsAt(t, test, "", intoCopy(), differ, more, []string{letAll})
	}

	same := toWrite(writeB)
	same.prints[compares] = ""
	stopsAt(t, same, "", intoCopy(), []string{noChange, dropAll, freesAll, forgetLook, letAll})

	many := toWrite(writeB)
	many.prints[compares] = strings.Repeat("added y\nremoved x\n", 101)
	_, text, seen := attempt(t, many)
	if times(seen, `removed: "x"`) != 100 || times(seen, `added: "y"`) != 100 ||
		!slices.Contains(seen, strings.Replace(noChange, "0 added, 0", "101 added, 101", 1)) {
		t.Errorf("run() = %q, %q, want 100 names of each kind, and how many", text, seen)
	}
}

func TestWriteDiskAsksOfEachKindOfChange(t *testing.T) {
	t.Parallel()

	for how, sum := range map[string]string{
		"changed": "0 changed", "added": "0 added", "removed": "0 removed",
	} {
		test := toWrite(writeB)
		test.prints[compares] = how + " a\n"
		stopsAt(t, test, "", intoCopy(), []string{
			how + `: "a"`, strings.Replace(noChange, sum, "1"+sum[1:], 1), untyped, question,
			letAll,
		})
	}
	unread := toWrite(writeB)
	unread.prints[compares] = "not-read a\n"
	stopsAt(t, unread, "", intoCopy(), []string{
		`not read: "a"`, strings.Replace(noChange, "0 not", "1 not", 1), untyped, question, letAll,
	})
}

func TestWriteDiskTakesNoAnswerFromATerminalThatCloses(t *testing.T) {
	t.Parallel()

	for _, answer := range []string{"keep\n", "drop\n"} {
		test := toWrite(writeB)
		test.prints[question], test.cut = answer, question
		_, _, seen := attempt(t, test)
		if !slices.Equal(seen[len(seen)-2:], []string{question, letAll}) {
			t.Errorf("run() does %q, want the copy left as it is", seen)
		}
	}
}

func TestWriteDiskEndsAnAnswerWhoseTerminalCloses(t *testing.T) {
	t.Parallel()

	ends := []string{dropAll, freesAll, forgetLook}
	for answer, more := range map[string][]string{
		"keep\n": append([]string{exchanges}, ends...), "drop\n": ends,
	} {
		for _, line := range more {
			test := toWrite(writeB)
			test.prints[question], test.cut = answer, line
			_, _, seen := attempt(t, test)
			place := slices.Index(seen, question)
			if place < 0 || !slices.Equal(seen[place+1:][:len(more)], more) ||
				seen[len(seen)-1] != letAll {
				t.Errorf("run() does %q, want the answer done past %q", seen, line)
			}
		}
	}
}

func TestEmptyForgetsWhatWasTypedBefore(t *testing.T) {
	t.Parallel()

	const unlocks, peer = 0x40045431, 0x5441
	person, openErr := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if openErr != nil {
		t.Fatal(openErr)
	}
	open := int32(0)
	//nolint:gosec // The kernel reads one number, for the length of the call.
	_, _, unlockErr := syscall.Syscall(
		syscall.SYS_IOCTL, person.Fd(), unlocks, uintptr(unsafe.Pointer(&open)),
	)
	number, _, peerErr := syscall.Syscall(
		syscall.SYS_IOCTL, person.Fd(), peer, uintptr(os.O_RDWR|syscall.O_NOCTTY),
	)
	if unlockErr != 0 || peerErr != 0 {
		t.Fatal(unlockErr, peerErr)
	}
	terminal := os.NewFile(number, "terminal")
	_, typeErr := person.WriteString("exit\nkeep\n")
	first := reads(t, terminal)
	emptyErr := sets.Empty(terminal)
	_, answerErr := person.WriteString("drop\n")
	second := reads(t, terminal)
	failure := errors.Join(typeErr, emptyErr, answerErr, terminal.Close(), person.Close())
	if failure != nil || first != "exit\n" || second != "drop\n" {
		t.Errorf("the terminal gives %q, then %q, %v, want only the last answer", first, second,
			failure)
	}
	if sets.Empty(terminal) == nil {
		t.Error("Empty() = nil on no terminal, want it said")
	}
}

func TestWriteDiskNeverKeepsPastAFailure(t *testing.T) {
	t.Parallel()

	steps := append(
		intoCopy(), untyped, question, exchanges, dropAll, freesAll, forgetLook, "kept",
	)
	for place, line := range steps[:len(steps)-1] {
		if line == shell || strings.HasPrefix(line, "copy holds ") {
			continue
		}
		test := toWrite(writeB)
		test.prints[question], test.fails = "keep\n", line
		test.breaks = "hand | " + strings.Replace(openWrite, " --key-file=/keys/fast", "", 1)
		_, text, seen := attempt(t, test)
		goesOn := slices.ContainsFunc(steps[place+1:], func(next string) bool {
			return times(seen, next) > times(steps[:place+1], next)
		})
		done := place > slices.Index(steps, exchanges)
		if !strings.Contains(text, "a step failed") || goesOn ||
			strings.Contains(text, "the copy took the place of the data") != done {
			t.Errorf("run() = %q, %q, want it to stop at %q", text, seen, line)
		}
	}
}

func TestWriteDiskLeavesACopyThatItCannotKeep(t *testing.T) {
	t.Parallel()

	steps := intoCopy()
	full, left, broken, busy := toWrite(writeB), toWrite(writeB), toWrite(writeB), toWrite(writeB)
	full.prints[question], full.fails, full.how = "keep\n", exchanges, syscall.ENOSPC
	full.prints[compares] = "changed a\n"
	stopsAt(t, full, "monad-disks: not kept, as the fast data have no room, and they are as "+
		"before: remove from the copy some of what you added there, then keep it\n", steps,
		[]string{
			`changed: "a"`,
			strings.Replace(noChange, "0", "1", 1),
			untyped,
			question,
			exchanges,
			letAll,
		})
	left.fails, left.cut = shell, shell
	stopsAt(t, left, ended, steps[:len(steps)-2], []string{letAll})
	broken.fails = shell
	stopsAt(t, broken, "monad-disks: a step failed\n", steps[:slices.Index(steps, shell)+1])
	busy.fails = closeCopy
	stopsAt(t, busy, "monad-disks: something still has the copy open, so nothing was asked\na "+
		"step failed\n", steps[:slices.Index(steps, closeCopy)+1])
}

func TestWriteDiskAsksNothingOfACopyItCannotTell(t *testing.T) {
	t.Parallel()

	for line, want := range map[string]string{
		usedAll: `strconv.Atoi: parsing "other": invalid syntax`,
		listAll: "btrfs does not say what holds the data in use\ninput does not match format",
	} {
		test := toWrite(writeB)
		test.prints[line+later] = "other\n"
		_, text, seen := attempt(t, test)
		if text != "monad-disks: "+want+"\n" || times(seen, line) != 2 ||
			!slices.Contains([]string{line, letAll}, seen[len(seen)-1]) ||
			slices.Contains(seen, question) {
			t.Errorf("run() = %q, %q, want no question after %q", text, seen, line)
		}
	}
}

func TestWriteDiskSaysWhatItShowsOfTheOldDisk(t *testing.T) {
	t.Parallel()

	const shown, away = "read only in /run/monad-disks-look: ", "not here: /disk/b"
	for want, gone := range map[string]bool{
		shown + "old/fast and old/system, with their subvolumes at the top": false, away: true,
	} {
		test := waitsFor(writeB)
		if gone {
			test.gone = append(test.gone, "disk/b")
		}
		_, _, seen := attempt(t, test)
		said := strings.Join(seen[:slices.Index(seen, unreadAll)], "\n")
		if !strings.Contains(said, want) || strings.Contains(said, shown) == gone ||
			strings.Contains(said, "<nil>") {
			t.Errorf("run() says %q, want only %q before the copy opens", said, want)
		}
	}
}

func TestWriteDiskGoesOnWithACopyThatWaits(t *testing.T) {
	t.Parallel()

	opens, steps := []string{unreadAll, openWrite, atAll, listAll}, intoCopy()
	shows := steps[slices.Index(steps, freeAll):]
	asks := []string{
		`added: "a"`, strings.Replace(noChange, "0 added", "1 added", 1), untyped, question,
		letAll,
	}
	for said, begins := range map[string][]string{
		dataOnly + copyOf: slices.Concat(
			opens, []string{"this goes on with the changes of 2026-12-24"},
			writes(writing12, "/"+keptLook),
		),
		cutKeep: slices.Concat(
			opens, []string{"the keep that was cut ends now", dropAll, freesAll, forgetLook},
			steps[len(opens):slices.Index(steps, freeAll)],
		),
	} {
		waiting := waitsFor(writeB)
		waiting.gone = append(waiting.gone, "disk/b")
		waiting.prints[listAll], waiting.prints[listAll+later] = said, dataOnly+copyOf
		waiting.prints[usedAll], waiting.prints[compares] = "Used\n5000\n", "added a\n"
		if said != cutKeep {
			waiting.prints[usedAll] = "Used\n5012\n"
		}
		stopsAt(t, waiting, "", begins, shows, asks)
	}

	unsized := func(record string) []string {
		return writes(
			strings.Replace(record, "5000,\"takes\":12", "-1,\"takes\":0", 1), "/"+keptLook,
		)
	}
	for _, record := range []string{erased, "", `{"began":"2026-12-24T12:00:00Z","takes":"`, "{}"} {
		unknown := toWrite(writeB)
		unknown.changed[keptLook] = record
		unknown.prints[listAll], unknown.prints[compares] = dataOnly+copyOf, "added a\n"
		place := slices.Index(steps, usedAll)
		stopsAt(t, unknown, "", steps[:place+1], []string{
			"this goes on with a copy whose record is gone or does not read",
		}, unsized(writing12), steps[slices.Index(steps, freeAll):len(steps)-5], unsized(written12),
			steps[len(steps)-2:], asks)
	}
}

// TestWriteDiskThatDoesNotOpenACopySaysTheWayOut wants no copy before the one of a cut keep is
// gone, none whose record was not written, and in each case what an old disk that comes back loses.
func TestWriteDiskThatDoesNotOpenACopySaysTheWayOut(t *testing.T) {
	t.Parallel()

	const (
		giveUp = "a step failed. The disks can come back without an answer, and without a " +
			"restart: what look-fast holds stays in the data, and monad-disks --help says what " +
			"that is. But each old disk that comes back is written over, and while the data do " +
			"not open it may be the only one with what they held: copy out what you need first, " +
			"with sudo monad-disks look /disk/b. Then: sudo rm /" + keptLook + ", and sudo " +
			"systemctl restart monad-disks-return.service\n"
		unended = "the copy took the place of the data, and the next look --write ends the keep\n"
	)
	noteFails := writes(writing12, "/"+keptLook)[0]
	for line, said := range map[string]string{
		atAll: "", dropAll: unended, freesAll: unended, forgetLook: unended, noteFails: "",
	} {
		stuck := waitsFor("write-disk 256 /disk/c")
		if stuck.fails = line; said != "" {
			stuck.prints[listAll] = cutKeep
		}
		_, text, seen := attempt(t, stuck)
		if seen[len(seen)-1] != line || text != "monad-disks: "+said+giveUp {
			t.Errorf("run() = %q, %q, want no copy after %q", text, seen, line)
		}
	}
}

// TestWriteDiskNotesTheDisksThatHoldAllOfTheCopy wants no disk in the record while the copy may
// change, and at its end only the ones that hold all of it after the sync: neither one that dropped
// out meanwhile nor one that md could not write whole, unless it is the only one.
func TestWriteDiskNotesTheDisksThatHoldAllOfTheCopy(t *testing.T) {
	t.Parallel()

	const both = `["integrity-fast-0","integrity-fast-1"]`
	first, second, synced := fast+"dev-dm-4/", fast+"dev-dm-5/", "sync --file-system "+all
	for state, held := range map[string]string{
		"": both, second + "state": oneDisk, second + "bad_blocks": oneDisk,
		second + "state " + first + "bad_blocks": oneDisk,
	} {
		test := waitsFor(writeB)
		test.gone = slices.DeleteFunc(test.gone, func(name string) bool { return name == second })
		test.changed[keptLook] = strings.Replace(written12, oneDisk, both, 1)
		test.effects[synced] = make(map[string]string)
		for file := range strings.FieldsSeq(state) {
			test.effects[synced][file] = "faulty"
		}
		test.prints[usedAll] = "Used\n5012\n"
		_, _, seen := attempt(t, test)
		var notes []string
		for _, line := range seen {
			if record, noted := strings.CutSuffix(line, " | tee /"+keptLook+".new"); noted {
				notes = append(notes, record)
			}
		}
		if !slices.Equal(notes, []string{
			versioned(writing12), versioned(strings.Replace(written12, oneDisk, held, 1)),
		}) {
			t.Errorf("run() with a fault in %q notes %q, want %s at its end", state, notes, held)
		}
	}
}

func TestWriteDiskRefusesWhatACopyWouldLose(t *testing.T) {
	t.Parallel()

	const nested = "ID 258 gen 9 cgen 9 top level 256 parent_uuid - uuid c path @fast/a\x1b b\n"
	for said, want := range map[string]string{
		dataOnly + nested: "a copy leaves out each subvolume inside the data, so nothing was " +
			`written: ["@fast/a\x1b b"]`,
		dataOnly + strings.Replace(copyOf, "aaaa", "dddd", 1): "a subvolume look-fast stands " +
			"beside the data, and look did not make it of them, so nothing was written",
		copyOf:    "btrfs does not say what holds the data in use",
		"other\n": "btrfs does not say what holds the data in use\ninput does not match format",
	} {
		test := toWrite(writeB)
		test.prints[listAll] = said
		stopsAt(t, test, "monad-disks: "+want+"\n", []string{unreadAll, openWrite, atAll, listAll})
	}
	for answer, ends := range map[string][]string{
		"keep\n": {letAll},
		"drop\n": {dropAll, freesAll, forgetLook, "dropped: the data are as they were", letAll},
	} {
		test := toWrite(writeB)
		test.prints[listAll+later] = strings.Replace(dataOnly, "gen 10", "gen 11", 1) + copyOf
		test.prints[question] = answer
		_, _, seen := attempt(t, test)
		place := slices.Index(seen, stale)
		if place < 0 ||
			!slices.Equal(seen[place:], append([]string{stale, untyped, question}, ends...)) {
			t.Errorf("run() does %q, want no keep over data that changed", seen)
		}
	}
}

func intoCopy() []string {
	return slices.Concat(
		[]string{unreadAll, openWrite, atAll, listAll, usedAll},
		writes(strings.Replace(writing12, "12}", "0}", 1), "/"+keptLook),
		[]string{
			copyAll, freeAll, "copy holds the fast data, for you to write in: 700 MiB are free, " +
				"and what you remove there frees nothing before your answer. The data themselves " +
				"do not change, and no service has them open. exit lists what changed, and asks: " +
				"only keep makes the copy the data",
			"umount " + all, "mount --mkdir=0700 --types btrfs --options " + atOnce +
				"=look-fast " + byLook + "/run/monad-disks-look/copy", shell, closeCopy, atAll,
			"sync --file-system " + all, usedAll,
		},
		writes(written12, "/"+keptLook), []string{listAll, compares},
	)
}

func reads(t *testing.T, terminal *os.File) string {
	t.Helper()

	line := make([]byte, 64)
	size, readErr := terminal.Read(line)
	if readErr != nil {
		t.Error(readErr)
	}

	return string(line[:size])
}

// stopsAt says what a run does from the opening of the data in use to its end.
func stopsAt(t *testing.T, test *trial, text string, lines ...[]string) {
	t.Helper()

	code, said, seen := attempt(t, test)
	seen = seen[max(0, slices.Index(seen, unreadAll)):]
	if want := slices.Concat(lines...); (code == 0) != (text == "") || said != text ||
		!slices.Equal(seen, want) {
		t.Errorf("run() = %d, %q, %q, want %q, %q", code, said, seen, text, want)
	}
}

func toWrite(asked string) *trial {
	test := toLook(asked)
	test.layout = withLook(test.layout)
	test.prints[listAll], test.prints[listAll+later] = dataOnly, dataOnly+copyOf
	test.prints[usedAll], test.prints[usedAll+later] = "Used\n5000\n", "Used\n5012\n"
	test.prints[freeAll] = "Avail\n  700\n"
	test.prints[compares] = "changed db/1\nadded \x1b[2J\n"
	test.effects[forgetLook] = map[string]string{keptLook: erased}

	return test
}

func waitsFor(asked string) *trial {
	test := toWrite(asked)
	test.changed[keptLook] = written12
	test.prints[listAll] = dataOnly + copyOf

	return test
}
