// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,gosec,maintidx // Names and fixtures are the specification.
package turn_test

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"syscall"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/turn"
)

const (
	changes  = "/run/monad-disks/turn"
	place    = "MONAD_TEST_ROOT"
	switches = "/run/nixos/switch-to-configuration.lock"
	unnamed  = "a process that /proc/locks does not name"
)

func TestTheSecondStopsAndNamesTheFirst(t *testing.T) {
	t.Parallel()

	for held, test := range map[string][3]string{
		changes: {
			"/bin/monad-disks\x00join\x00/disk/b\x00",
			"process 812 (monad-disks join /disk/b)",
			"process 812 (monad-disks join /disk/b)",
		},
		switches: {
			"/bin/switch-to-configuration\x00\x1btest\x00",
			"process 812 (switch-to-configuration  test)", "",
		},
	} {
		root := t.TempDir()
		lists(t, root, holds(t, root+held))
		writes(t, root+"/proc/812/cmdline", test[0])
		expects(t, takes, root, test[1], nil)
		expects(t, turn.Disks, root, test[2], nil)
	}
}

func TestAProgramBehindItsWrapperKeepsItsName(t *testing.T) {
	t.Parallel()

	for _, test := range [][2]string{
		{"/b/.monad-disks-wrapped\x00keep\x00/disk/b\x00", "monad-disks keep /disk/b"},
		{"/bin/.hidden\x00", ".hidden"},
		{"/bin/gift-wrapped\x00-wrapped\x00", "gift-wrapped -wrapped"},
	} {
		root := t.TempDir()
		lists(t, root, holds(t, root+changes))
		writes(t, root+"/proc/812/cmdline", test[0])
		expects(t, turn.Disks, root, "process 812 ("+test[1]+")", nil)
	}
}

func TestTheFirstMayHaveNoName(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	held := holds(t, root+changes)
	expects(t, turn.Disks, root, "a process with no name (open "+root+
		"/proc/locks: no such file or directory)", nil)
	lists(t, root, [2]string{held[1], held[1]})
	expects(t, turn.Disks, root, unnamed, nil)
	lists(t, root, held)
	expects(t, turn.Disks, root, "process 812", nil)
}

func TestAnotherAccountHoldsNothing(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	linkErr := errors.Join(os.MkdirAll(root+filepath.Dir(switches), 0o700),
		os.Symlink("/dev/null", root+switches), os.Symlink("/proc", root+"/proc"))
	owned, openErr := os.Open(root + switches)
	if failure := errors.Join(linkErr, openErr); failure != nil {
		t.Fatal(failure)
	}
	if failure := syscall.Flock(int(owned.Fd()), syscall.LOCK_EX); failure != nil {
		t.Fatal(failure)
	}
	expects(t, takes, root, "", nil)
	if failure := owned.Close(); failure != nil {
		t.Error(failure)
	}
}

func TestADeadProgramHoldsNothing(t *testing.T) {
	t.Parallel()

	if root := os.Getenv(place); root != "" {
		expects(t, takes, root, "", nil)

		_, readErr := io.Copy(os.Stdout, os.Stdin)
		startErr := exec.CommandContext(context.WithoutCancel(t.Context()), "sleep", "2").Start()
		if failure := errors.Join(readErr, startErr); failure != nil {
			t.Fatal(failure)
		}

		return
	}

	root := t.TempDir()
	first := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")
	first.Env = append(os.Environ(), place+"="+root)
	typed, typeErr := first.StdinPipe()
	said, sayErr := first.StdoutPipe()
	if failure := errors.Join(typeErr, sayErr, first.Start()); failure != nil {
		t.Fatal(failure)
	}
	_, typeErr = io.WriteString(typed, "alive\n")
	alive, sayErr := bufio.NewReader(said).ReadString('\n')
	if alive != "alive\n" || typeErr != nil || sayErr != nil {
		t.Fatalf("the first says %q, %v, %v", alive, typeErr, sayErr)
	}

	writes(t, root+"/proc/locks", "")
	expects(t, turn.Disks, root, unnamed, nil)
	expects(t, takes, root, unnamed, nil)
	if failure := errors.Join(typed.Close(), first.Wait()); failure != nil {
		t.Fatal(failure)
	}
	expects(t, turn.Disks, root, "", nil)
	expects(t, takes, root, "", nil)
}

func TestOnlyRootOpensTheTurn(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	expects(t, takes, root, "", nil)
	held, statErr := os.Stat(root + changes)
	if statErr != nil || held.Mode() != 0o600 {
		t.Errorf("the turn is %v, %v", held, statErr)
	}
}

func TestATurnThatIsLetGoIsFreeInTheSameProgram(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writes(t, root+"/proc/locks", "")
	for range 2 {
		letGo, holder, takeErr := turn.Take(root)
		if holder != "" || takeErr != nil {
			t.Fatalf("%q, %v, want the turn", holder, takeErr)
		}
		expects(t, turn.Disks, root, unnamed, nil)
		expects(t, takes, root, unnamed, nil)
		if failure := letGo(); failure != nil {
			t.Fatal(failure)
		}
		expects(t, turn.Disks, root, "", nil)
	}
}

func TestAnUpdateIsLookedForOnceTheTurnIsTaken(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	held := holds(t, root+changes)
	holds(t, root+switches)
	lists(t, root, held)
	expects(t, takes, root, "process 812", nil)
}

func TestATurnThatIsLetGoIsFreeWhileACommandStillHoldsItsFile(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	letGo, holder, takeErr := turn.Take(root)
	if holder != "" || takeErr != nil {
		t.Fatalf("%q, %v, want the turn", holder, takeErr)
	}
	holdsStill(t, root+changes)
	if failure := letGo(); failure != nil {
		t.Fatal(failure)
	}
	expects(t, turn.Disks, root, "", nil)
}

func TestATurnThatDoesNotOpenIsAnError(t *testing.T) {
	t.Parallel()

	for _, blocked := range []string{filepath.Dir(changes), filepath.Dir(switches)} {
		root := t.TempDir()
		writes(t, root+blocked, "")
		expects(t, takes, root, "", syscall.ENOTDIR)
	}
	root := t.TempDir()
	writes(t, root+changes+"/full", "")
	expects(t, takes, root, "", syscall.EISDIR)
	root = t.TempDir()
	writes(t, root+filepath.Dir(changes), "")
	expects(t, turn.Disks, root, "", syscall.ENOTDIR)
}

func expects(
	t *testing.T, asked func(string) (string, error), root, want string, failure error,
) {
	t.Helper()

	if holder, found := asked(root); holder != want || !errors.Is(found, failure) {
		t.Errorf("%q, %v, want %q, %v", holder, found, want, failure)
	}
}

func holds(t *testing.T, name string) [2]string {
	t.Helper()

	writes(t, name, "")
	held, openErr := os.Open(name)
	if openErr != nil {
		t.Fatal(openErr)
	}
	t.Cleanup(func() {
		if failure := held.Close(); failure != nil {
			t.Error(failure)
		}
	})
	status := syscall.Stat_t{}
	lockErr := syscall.Flock(int(held.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if failure := errors.Join(lockErr, syscall.Fstat(int(held.Fd()), &status)); failure != nil {
		t.Fatal(failure)
	}

	return [2]string{
		fmt.Sprintf("%02x:%02x", status.Dev>>8&0xfff, status.Dev&0xff|status.Dev>>12&0xfff00),
		strconv.FormatUint(status.Ino, 10),
	}
}

// holdsStill keeps a file of this program open as a command about to start does.
func holdsStill(t *testing.T, name string) {
	t.Helper()

	links, listErr := filepath.Glob("/proc/self/fd/*")
	place := slices.IndexFunc(links, func(link string) bool {
		target, readErr := os.Readlink(link)

		return readErr == nil && target == name
	})
	if listErr != nil || place < 0 {
		t.Fatalf("no open %s, %v", name, listErr)
	}
	number, countErr := strconv.Atoi(filepath.Base(links[place]))
	still, copyErr := syscall.Dup(number)
	if failure := errors.Join(countErr, copyErr); failure != nil {
		t.Fatal(failure)
	}
	t.Cleanup(func() {
		if failure := syscall.Close(still); failure != nil {
			t.Error(failure)
		}
	})
}

func lists(t *testing.T, root string, held [2]string) {
	t.Helper()

	writes(t, root+"/proc/locks", "1: FLOCK  ADVISORY  WRITE 7 fe:fe:"+held[1]+" 0 EOF\n"+
		"1: -> FLOCK  ADVISORY  WRITE 8 "+held[0]+":"+held[1]+" 0 EOF\n"+
		"2: FLOCK  ADVISORY  WRITE 812 "+held[0]+":"+held[1]+" 0 EOF\n")
}

func takes(root string) (holder string, failure error) {
	_, holder, failure = turn.Take(root)

	return holder, failure //nolint:wrapcheck // The test looks at the error of the kernel.
}

func writes(t *testing.T, name, text string) {
	t.Helper()

	failure := errors.Join(os.MkdirAll(filepath.Dir(name), 0o700),
		os.WriteFile(name, []byte(text), 0o600))
	if failure != nil {
		t.Fatal(failure)
	}
}
