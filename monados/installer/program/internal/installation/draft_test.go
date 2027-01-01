// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package installation

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const (
	hostDraft = ".monad-folder-hosts-trial-host.nix"
	olderOne  = "the older one"
	room      = 32
)

type writing struct {
	run  func(ctx context.Context) error
	file string
}

func TestAFileOfTheFolderWithNoRoomLeavesTheOlderOne(t *testing.T) {
	t.Parallel()

	if os.Getenv("MONAD_TEST_NO_ROOM") == "" {
		//nolint:gosec // It is this test again, in a process with no room.
		alone := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")
		alone.Env = append(os.Environ(), "MONAD_TEST_NO_ROOM=yes")
		if printed, runErr := alone.CombinedOutput(); runErr != nil {
			t.Errorf("%v: %s", runErr, printed)
		}

		return
	}

	todo := ofFolder(t)
	writings := eachWriting(todo)
	for _, one := range writings {
		write(t, filepath.Join(todo.paths.Working, one.file), olderOne)
	}
	limitErr := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: room, Max: room})
	if limitErr != nil {
		t.Fatal(limitErr)
	}
	for position, one := range writings {
		writeErr := one.run(t.Context())
		told := one.file + " was not written, and what was there stays: write "
		kept := read(t, filepath.Join(todo.paths.Working, one.file))
		if !errors.Is(writeErr, syscall.EFBIG) || !strings.Contains(writeErr.Error(), told) ||
			kept != olderOne {
			t.Errorf("write %d says %v, and leaves %q in %s", position, writeErr, kept, one.file)
		}
	}
	checkNoDraft(t, todo.paths.Working)
}

func TestAFileOfTheFolderKeepsItsModeAndTakesOverWhatACutLeft(t *testing.T) {
	t.Parallel()

	todo := ofFolder(t)
	host := filepath.Join(todo.paths.Working, hostNix)
	write(t, host, olderOne)
	write(t, filepath.Join(todo.paths.Working, hostDraft), "cut short, and longer than it")
	plain := filepath.Join(t.TempDir(), "plain")
	//nolint:gosec // No umask gives the first mode, and any may change the second.
	modeErr := errors.Join(os.Chmod(host, 0o666), os.WriteFile(plain, nil, 0o644))
	saveErr := errors.Join(
		modeErr, todo.save(hostNix, []byte("new")), todo.save("new.json", []byte("new")),
	)
	if saveErr != nil || read(t, host) != "new" || modeOf(t, host) != 0o666 ||
		modeOf(t, filepath.Join(todo.paths.Working, "new.json")) != modeOf(t, plain) {
		t.Errorf("save() = %v, and leaves %q, %o", saveErr, read(t, host), modeOf(t, host))
	}
	checkNoDraft(t, todo.paths.Working)
}

func TestAFileThatCannotBeReplacedStaysWithNothingBesideIt(t *testing.T) {
	t.Parallel()

	todo := ofFolder(t)
	outside := todo.paths.Working + ".outside"
	write(t, outside, olderOne)
	write(t, filepath.Join(todo.paths.Working, hostNix, "inside"), olderOne)
	linkErr := os.Symlink(outside, filepath.Join(todo.paths.Working, "link.nix"))
	if linkErr != nil {
		t.Fatal(linkErr)
	}
	for name, told := range map[string]string{
		hostNix: "file exists", "link.nix": "path escapes from parent",
	} {
		saveErr := fmt.Sprint(todo.save(name, []byte("new")))
		if !strings.HasPrefix(saveErr, name+" was not written, and what was there stays: ") ||
			!strings.HasSuffix(saveErr, told) {
			t.Errorf("save(%q) = %s, want %q", name, saveErr, told)
		}
	}
	linked := read(t, filepath.Join(todo.paths.Working, "link.nix"))
	if linked != olderOne || read(t, outside) != olderOne {
		t.Errorf("the link leads to %q, and outside is %q", linked, read(t, outside))
	}

	taken := filepath.Join(todo.paths.Working, hostNix)
	takenErr := fmt.Sprint(replace(taken, []byte("new"), publicFile))
	if !strings.HasPrefix(takenErr, taken+" was not written, and what was there stays: ") {
		t.Errorf("replace() = %s, and does not name %s", takenErr, taken)
	}

	half := &draft{
		beside: hostDraft, folder: todo.repository, name: "new.json", mode: publicFile,
		like: &syscall.Stat_t{Uid: 1, Gid: 1},
	}
	if giveErr := half.write([]byte("new")); !strings.HasPrefix(fmt.Sprint(giveErr), "chown ") {
		t.Errorf("write() = %v, and keeps no owner", giveErr)
	}
	checkNoDraft(t, todo.paths.Working)
}

func checkNoDraft(t *testing.T, folder string) {
	t.Helper()

	files := filesIn(t, folder)
	if slices.ContainsFunc(files, func(name string) bool {
		return strings.Contains(name, ".monad-folder-")
	}) {
		t.Errorf("a file that is not whole is left in %q", files)
	}
}

func eachWriting(todo *job) []writing {
	return []writing{
		{file: hostNix, run: todo.completeHost},
		{file: aliceNix, run: todo.completePerson},
		{file: "hosts/trial/facter.json", run: todo.writeReport},
		{file: hostKey, run: todo.takeKeys},
		{file: hostKey, run: todo.writeKey},
		{file: "devices/trial.json", run: todo.writeCarrier},
		{file: "people/alice/mail.sops.json", run: func(context.Context) error {
			return todo.copyFrom("carried", "people/alice/mail.sops.json")
		}},
	}
}

func ofFolder(t *testing.T) *job {
	t.Helper()

	fake, human, paths := trial(t)
	long := strings.Repeat("long", room)
	human.word = "Alice Rossi"
	fake.answers["age-keygen -y"], fake.answers["cat"] = long, longKey(len(long))
	fake.answers["ssh-keygen -l"] = identity
	fake.answers["ssh-keygen -y"] = "ssh-ed25519 AAAA"
	fake.answers[readNix+olderOne] = `{}`
	write(t, filepath.Join(paths.Target, "carried"), long)
	write(t, filepath.Join(paths.Working, flakeFile), "the flake")
	started := installer(fake, human, paths)
	started.image.Person = workstations(fake, human, paths).image.Person

	return &job{
		Installation: started, address: serverAddress, facts: &machine.Facts{}, host: "trial",
		plan: &plan{Key: "/keys/age.txt"}, repository: openRoot(t, paths.Working), user: "alice",
	}
}
