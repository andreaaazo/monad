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
	"io/fs"
	"maps"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"testing/synctest"
	"time"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const (
	halfCopied = "one of the disks stopped: the copy is not whole"

	lostCopy   = "fast: the disk to copy from stopped before the copy was whole"
	unreadPart = "fast: a part of a disk does not read or write: the disk may be broken\n"

	leftLost = `trial is not installed: only the disk that stopped held all of it.
Turn the machine off. Check the cable of that disk, or put another disk in its place. Then start
from the USB stick of this ISO again, and run: installer install trial
It begins again from the first question, and what the disks held is lost.`

	leftHalf = `the log is kept on the disk
trial is installed and starts, but one of its disks was left out.
` + reached + takeOut + `poweroff
Check the cable of that disk, then start the server: it takes the disk back, and goes on with
the copy, by itself. If the disk stops again, replace it. Until the copy is whole, if another
disk dies, all may be lost.`

	copying = `
The server is installed. It is still copying one disk to the other: leave it on until this
says that the copy is whole. Until then, if one of the two disks dies, all may be lost.
To stop waiting, press Ctrl+C: once it starts, the server goes on with the copy by itself.
`

	stopped = `
You stopped waiting. Once it starts, the server goes on with the copy by itself, then lets
every disk start it. Until then, if one of the two disks dies, all may be lost.`
)

//nolint:funlen // Each state of a copy is one case.
func TestInstallWaitsUntilTheCopyIsWhole(t *testing.T) {
	t.Parallel()

	const whole, none = "0 idle none", "<nil>"
	for name, test := range map[string]struct {
		told   string
		states [][2]string
		said   []string
	}{
		"no list of the parts that do not read": {
			states: [][2]string{{whole, whole + ", unknown"}},
			told:   "fast: read sys/block/md1/md/dev-dm-9/bad_blocks: invalid argument",
		},
		"nothing to copy": {states: [][2]string{{whole, whole}}, told: none},
		"two copies": {
			states: [][2]string{
				{"1 recover 25 / 100", "1 recover delayed"},
				{"1 recover 25 / 100", "1 recover none"},
				{"1 recover 999 / 1000", "1 recover 1 / 1000"},
				{whole, "1 recover 500 / 1000"},
				{whole, whole},
			},
			said: []string{
				copying + "system 25%, fast waiting", "system 99%, fast 0%", "fast 50%",
				"The copy is whole.",
			},
			told: none,
		},
		"a copy that stops": {
			states: [][2]string{{whole, "1 recover 1 / 2"}, {whole, "1 idle none"}},
			said:   []string{copying + "fast 50%"},
			told:   "fast: " + halfCopied,
		},
		"a disk that stops, in one set before the other": {
			states: [][2]string{
				{whole, "1 recover 1 / 2"},
				{"1 idle none, faulty", "1 recover 1 / 2"},
				{"1 idle none, faulty", "1 idle none, faulty; 128 8"},
			},
			said: []string{copying + "fast 50%"},
			told: "system: " + halfCopied + "\nfast: " + halfCopied,
		},
		"the disk to copy from stops": {
			states: [][2]string{{whole, "1 recover 1 / 2"}, {whole, "1 idle none, broken; 128 8"}},
			said:   []string{copying + "fast 50%"},
			told:   lostCopy,
		},
		"the disk to copy from stops, with one still copying": {
			states: [][2]string{{"1 recover 1 / 2", "1 idle none, broken"}},
			told:   lostCopy,
		},
		"a block that does not read": {
			states: [][2]string{
				{whole, "1 recover 1 / 2; 128 8"}, {whole, whole + "; 128 8"},
			},
			said: []string{copying + "fast 50%"},
			told: "fast: a part of a disk does not read or write: the disk may be broken",
		},
		"no answer": {
			states: [][2]string{{whole, ""}},
			told:   "fast: readlink dev/md/fast: file does not exist",
		},
		"half an answer": {
			states: [][2]string{{"0 idle", whole}},
			told:   "system: open sys/block/md0/md/sync_completed: file does not exist",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				said, told := waits(t.Context(), t, test.states)
				if told != test.told || !slices.Equal(said, test.said) {
					t.Errorf("waitForCopies() = %s, and says %q, want %q", told, said, test)
				}
			})
		})
	}
}

func TestInstallSaysWhatToDoWhenTheCopyOfAServerStops(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		gone   string
		system string
		fast   string
		told   string
		kept   bool
	}{
		"no disk says why": {
			fast: "1 idle none", kept: true, told: "fast: " + halfCopied + "\n" + leftHalf,
		},
		"the disk of the copy stops": {
			fast: "1 idle none, faulty", kept: true,
			told: "fast: " + halfCopied + "\n" + stoppedWide + leftHalf,
		},
		"a disk out of the copy is unplugged": {
			gone: "ata-SDA", fast: "0 idle none", kept: true,
			told: halfCopied + "\n" + stoppedWide + leftHalf,
		},
		"the disk to copy from stops": {
			fast: "1 idle none, broken",
			told: lostCopy + "\n" + stoppedFast + leftLost,
		},
		"a disk stops in one set, and the one to copy from in the other": {
			system: "1 idle none, faulty", fast: "1 idle none, broken",
			told: lostCopy + "\nsystem: " + halfCopied + "\n" +
				stoppedFast + stoppedWide + leftLost,
		},
		"a disk stops, and a part of the other set does not read": {
			system: "1 idle none, faulty", fast: "0 idle none; 128 8", kept: true,
			told: unreadPart + "system: " + halfCopied + "\n" + stoppedWide + leftHalf,
		},
		"a part does not read": {
			fast: "0 idle none; 128 8", kept: true,
			told: unreadPart + `the log is kept on the disk
trial is installed, but a part of what it holds has no second copy.
Check the cables of its disks, then run again: installer install trial
It begins again, and erases the disks. If this happens again, one of them is broken: replace it.`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tried := serve(t, func(tried *attempt) {
				tried.addArrays(t, cmp.Or(test.system, "0 idle none"), test.fast)
				delete(tried.system(t), "dev/disk/by-id/"+test.gone)
			})
			told := "wait for the copy of the disks: " + test.told
			if fmt.Sprint(tried.failure) != told ||
				errors.Is(tried.failure, ErrLogKept) != test.kept {
				t.Errorf("Install() = %q, want %q", tried.failure, told)
			}
		})
	}
}

func TestInstallJudgesTheCopiesOfAServerAfterEveryFailure(t *testing.T) {
	t.Parallel()

	half := strings.TrimPrefix(leftHalf, "the log is kept on the disk\n")
	for fast, left := range map[string]string{
		"1 idle none, broken": stoppedFast + leftLost,
		"1 idle none, faulty": stoppedWide + half,
		"0 idle none, broken": stoppedFast + stoppedWide + leftLost,
	} {
		tried := serve(t, func(tried *attempt) {
			tried.addArrays(t, "0 idle none", fast)
			remove(t, tried.paths.Log)
		})
		told := "keep the log: open " + tried.paths.Log + ": no such file or directory\n" + left
		if fmt.Sprint(tried.failure) != told {
			t.Errorf("Install() = %q with %s, want %q", tried.failure, fast, told)
		}
	}
}

func TestInstallKeepsTheWorstItReadOfTheCopies(t *testing.T) {
	t.Parallel()

	tried := serve(t, func(tried *attempt) {
		tried.addArrays(t, "0 idle none", "0 idle none")
		tried.fake.once = errProgram
	})
	told := "wait for the copy of the disks: " + lostCopy + "\n" + leftLost
	if fmt.Sprint(tried.failure) != told {
		t.Errorf("Install() = %q, want %q", tried.failure, told)
	}
}

func TestInstallJudgesTheCopiesOfAServerWithoutTheStickOfTheISO(t *testing.T) {
	t.Parallel()

	const wait = "wait for the copy of the disks: "
	lost := wait + lostCopy + "\n" + stoppedFast + noMedium + leftLost
	for states, told := range map[[2]string]string{
		{"0 idle none", "1 idle none"}:                     lost,
		{"0 idle none", "1 idle none, write_mostly,spare"}: lost,
		{"1 recover 1 / 2", "1 idle none"}:                 lost,
		{"0 idle none", "1 idle none, faulty"}: wait + "fast: " + halfCopied + "\n" +
			stoppedWide + leftOut + leftHalf,
		{"0 idle none", "0 idle none, write_mostly,spare"}: "<nil>",
	} {
		tried := serve(t, func(tried *attempt) {
			tried.addArrays(t, states[0], states[1])
			tried.replace("nix eval", `["/boot"]`, `["/boot","/other"]`)
			writeStart(t, tried.paths.Target+"/other")
			tried.fake.refusing = "/readable /dev/md"
			files := tried.system(t)
			maps.Copy(files, filesOf(map[string]string{
				"sys/block/md9/md/sync_action":    "recover\n",
				"sys/block/md9/md/dev-dm-8/state": "in_sync\n",
				"sys/block/md9/md/dev-dm-9/state": "spare\n",
				"sys/block/dm-8/dm/name":          "integrity-any-1\n",
			}))
			unplugMedium(files)
		})
		if fmt.Sprint(tried.failure) != told {
			t.Errorf("Install() = %q with %q, want %q", tried.failure, states, told)
		}
	}
}

func TestInstallStopsToWaitWhenTheOwnerDoes(t *testing.T) {
	t.Parallel()

	ctx, stop := context.WithCancel(t.Context())
	stop()
	want := []string{copying + "system waiting", stopped}
	said, told := waits(ctx, t, [][2]string{{"1 recover none", "0 idle none"}})
	if told != "<nil>" || !slices.Equal(said, want) {
		t.Errorf("waitForCopies() = %s, and says %q, want %q", told, said, want)
	}
}

func unplugMedium(files fstest.MapFS) {
	mounted := "30 1 8:16 / /iso ro - iso9660 any ro\n" + string(files[mountTable].Data)
	files[mountTable] = &fstest.MapFile{Data: []byte(mounted)}
}

func waits(ctx context.Context, t *testing.T, states [][2]string) (said []string, told string) {
	t.Helper()

	fake, human, paths := trial(t)
	fake.answers["/readable"] = ""
	fake.refusing = unreadArray(states)
	paths.System = copies{since: time.Now(), states: states}
	todo := &job{
		Installation: installer(fake, human, paths), facts: &machine.Facts{},
		plan: &plan{Readable: "/readable", Server: &server{
			Arrays: []string{"/dev/md/system", "/dev/md/fast"},
		}},
	}
	told = fmt.Sprint(todo.waitForCopies(ctx))

	return human.said, told
}

func unreadArray(states [][2]string) string {
	if strings.Contains(fmt.Sprint(states), "broken") {
		return "/readable /dev/md1"
	}

	return ""
}

type copies struct {
	since  time.Time
	others fstest.MapFS
	states [][2]string
}

//nolint:wrapcheck // The trial hands on what the files say.
func (now copies) Lstat(name string) (fs.FileInfo, error) { return now.files().Lstat(name) }

//nolint:wrapcheck // The trial hands on what the files say.
func (now copies) Open(name string) (fs.File, error) { return now.files().Open(name) }

//nolint:wrapcheck // The trial hands on what the files say.
func (now copies) ReadLink(name string) (string, error) { return now.files().ReadLink(name) }

func (now copies) files() fstest.MapFS {
	files := make(fstest.MapFS)
	maps.Copy(files, now.others)
	turn := min(int(time.Since(now.since)/(5*time.Second)), len(now.states)-1)
	for position, told := range now.states[turn] {
		if told != "" {
			maps.Copy(files, arrayFiles(position, told))
		}
	}

	return files
}

func arrayFiles(position int, told string) fstest.MapFS {
	state, unread, _ := strings.Cut(told, "; ")
	state, health, _ := strings.Cut(state, ", ")
	device := fmt.Sprintf("md%d", position)
	folder := "sys/block/" + device + "/md/"
	contents := make(map[string]string)
	second := "spare\n"
	switch {
	case health == "faulty":
		second = "faulty,write_error\n"
	case strings.HasSuffix(health, "spare"):
		second = health + "\n"
	case strings.HasPrefix(state, "0"):
		second = "in_sync\n"
	default:
	}
	if health == "unknown" {
		contents[folder+"dev-dm-9/bad_blocks/any"] = ""
	}
	for member, kept := range []string{"in_sync,write_mostly\n", second} {
		name := fmt.Sprintf("dm-%d", 2*position+member)
		contents[folder+"dev-"+name+"/state"] = kept
		contents[folder+"dev-"+name+"/bad_blocks"] = []string{"", unread}[member]
		contents["sys/block/"+name+"/dm/name"] = fmt.Sprintf("integrity-any-%d\n", member)
	}
	names := []string{"degraded", "sync_action", "sync_completed"}
	for place, field := range strings.SplitN(state, " ", len(names)) {
		contents[folder+names[place]] = field + "\n"
	}

	files := filesOf(contents)
	files["dev/md/"+[]string{"system", "fast"}[position]] = &fstest.MapFile{
		Data: []byte("../" + device), Mode: fs.ModeSymlink,
	}

	return files
}
