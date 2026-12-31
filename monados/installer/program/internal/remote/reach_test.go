// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx,wrapcheck // Test names and fixtures are the executable specification.
package remote

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const (
	clean  = "sh -c 'rm -rf /dev/shm/monados'"
	empty  = "sh -c 'umask 077 && rm -rf /dev/shm/monados && mkdir /dev/shm/monados'"
	enter  = "sh -c 'true'"
	leave  = "sh -c 'cd /dev/shm/monados && PATH=$PWD:$PATH bash -e ./kexec-boot 2>&1; true'"
	made   = "TUFERQ=="
	named  = "web-1"
	owner  = "256 SHA256:x laptop (ED25519)\n"
	packed = "ARCHIVE "
	person = "alice"
	strays = "web-2"
	told   = "%s: Reach() = %v, after %q"
)

var (
	errAway = errors.New("ssh failed: connection timed out")
	errKey  = errors.New("ssh failed: exit status 255\nHost key verification failed: another")
)

// site is a lab whose machine takes the system in memory.
type site struct {
	*lab

	fails  map[string]error
	sent   map[string]string
	handed string
	tree   string
	again  []string
	memory []error
	lasted time.Duration
	leaves time.Duration
	slow   time.Duration
}

func TestReachStartsTheSystemInMemory(t *testing.T) {
	t.Parallel()

	trial := newSite(t)
	if reachErr := trial.reach(t); reachErr != nil {
		t.Fatal(reachErr)
	}

	root := "root@" + address + " "
	want := []string{
		"nix path:.#lib.inMemory.alice",
		"ssh-keygen keys",
		"ssh-keyscan -T 10 -t ed25519 " + address,
		root + "sh -c 'id -u'",
		root + "sh -c 'exec sh -s'",
		"ssh-keygen ssh.identity.cred",
		"cpio .extra .extra/system_credentials .extra/system_credentials/ssh.identity.cred " +
			".extra/system_credentials/network.network.50-provider.cred ",
		root + empty,
		root + leave,
		root + enter,
		root + enter,
		root + "sh -c 'id -u'",
		root + "sh -c 'exec sh -s'",
	}
	if !slices.Equal(trial.calls, want) {
		t.Errorf("the PC runs\n%s", strings.Join(trial.calls, "\n"))
	}
	for name, before := range files() {
		file := inRAM + "/" + name
		if trial.sent["sh -c 'cat >"+file+" && chmod 700 "+file+"'"] != before+name {
			t.Errorf("%s is not sent whole: %q", name, trial.sent)
		}
	}
	command := "\n  ssh -F none -o StrictHostKeyChecking=yes -o UserKnownHostsFile=" +
		filepath.Join(trial.folder, address, memoryFile) + " root@" + address + "\n"
	if !strings.Contains(trial.said[len(trial.said)-1], command) ||
		!strings.Contains(strings.Join(trial.said, ""), "\n"+owner) {
		t.Errorf("it says %q", trial.said)
	}
	_, statErr := os.Stat(filepath.Join(trial.folder, address, extra))
	if !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("the key of the system in memory stays on the PC: %v", statErr)
	}
}

func TestReachAsksForTheNameOfWhatStops(t *testing.T) {
	t.Parallel()

	for name, answer := range map[string]string{
		named: named, "localhost.localdomain": address, "(none)": address, "": address,
	} {
		trial := newSite(t)
		trial.facts = strings.Replace(good, named, name, 1)
		trial.answers = []string{whole, "", strays, answer}
		asked := "type its name"
		if answer == address {
			asked = "type its address"
		}
		reachErr := trial.reach(t)
		if reachErr != nil || len(trial.answers) != 0 ||
			!strings.Contains(strings.Join(trial.said, "\n"), asked) {
			t.Errorf(told, name, reachErr, trial.said)
		}
	}
}

func TestReachSendsNothingWhenItStops(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		change func(trial *site)
		want   error
	}{
		"the machine is another": {func(trial *site) { trial.offered = made }, errStranger},
		"it is too small": {func(trial *site) {
			trial.facts = strings.Replace(good, memory, little, 1)
		}, errLittle},
		"another machine is meant": {
			func(trial *site) { trial.answers[1] = strays }, context.Canceled,
		},
		"its address is typed": {
			func(trial *site) { trial.answers[1] = address }, context.Canceled,
		},
	} {
		trial := newSite(t)
		test.change(trial)
		reachErr := trial.reach(t)
		if !errors.Is(reachErr, test.want) || len(trial.sent) != 0 ||
			strings.Contains(strings.Join(trial.calls, ""), inRAM) {
			t.Errorf(told, name, reachErr, trial.calls)
		}
	}
	trial := newSite(t)
	for who, target := range map[string]string{"../luke": address, "luke": "example.org"} {
		reachErr := New(trial, trial, trial.folder).Reach(t.Context(), who, target)
		if reachErr == nil || len(trial.calls) != 0 {
			t.Errorf(told, who, reachErr, trial.calls)
		}
	}
}

func TestReachCleansALinuxThatStays(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		change func(trial *site)
		want   error
	}{
		"kexec refuses":      {func(trial *site) { trial.fails[leave] = nil }, errStayed},
		"it was not reached": {func(trial *site) { trial.memory = []error{errKey} }, errStayed},
		"the sending breaks": {func(trial *site) { trial.fails[empty] = errLost }, errLost},
		"the person stops": {
			func(trial *site) { trial.leaves, trial.slow = time.Second, time.Minute },
			context.DeadlineExceeded,
		},
	} {
		for _, dirty := range []error{nil, errAway} {
			trial := newSite(t)
			test.change(trial)
			trial.fails[clean] = dirty
			reachErr := trial.reach(t)
			if !errors.Is(reachErr, test.want) || errors.Is(reachErr, errDirty) != (dirty != nil) ||
				!strings.HasSuffix(trial.calls[len(trial.calls)-1], clean) {
				t.Errorf(told, name, reachErr, trial.calls)
			}
		}
	}
}

func TestReachTellsWhyTheSystemInMemoryIsNotThere(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		change func(trial *site)
		want   error
		wait   time.Duration
	}{
		"another one answers": {func(trial *site) {
			trial.memory, trial.fails[enter] = []error{errKey}, errKey
		}, errSilent, 3 * time.Minute},
		"it never answers": {
			func(trial *site) { trial.memory = trial.memory[:1] }, errSilent, 3 * time.Minute,
		},
		"it refuses the key": {
			func(trial *site) { trial.memory[1] = errDeny }, errRefused, 2 * time.Second,
		},
		"the person leaves": {func(trial *site) {
			trial.memory, trial.leaves = trial.memory[:1], time.Minute
		}, errLeft, time.Minute},
	} {
		trial := newSite(t)
		test.change(trial)
		reachErr := trial.reach(t)
		if !errors.Is(reachErr, test.want) || trial.lasted != test.wait {
			t.Errorf(told, name, reachErr, trial.lasted)
		}
	}
}

// files are what the PC sends, each with what goes before it.
func files() map[string]string {
	return map[string]string{"bzImage": "", initrdFile: packed, "kexec": "", "kexec-boot": ""}
}

// newSite makes a site with what an earlier run that was killed left on the PC.
func newSite(t *testing.T) *site {
	t.Helper()

	trial := &site{
		lab: newLab(t), fails: map[string]error{leave: errLost},
		leaves: time.Hour, memory: []error{errAway, nil}, sent: make(map[string]string),
		again: []string{good}, tree: t.TempDir(),
	}
	trial.answers = append(trial.answers, named)
	left := filepath.Join(trial.folder, address, credential)
	failure := errors.Join(
		os.MkdirAll(filepath.Dir(left), folderMode), os.WriteFile(left, nil, knownMode),
	)
	for name := range files() {
		failure = errors.Join(
			failure, os.WriteFile(filepath.Join(trial.tree, name), []byte(name), knownMode),
		)
	}
	if failure != nil {
		t.Fatal(failure)
	}

	return trial
}

func (trial *site) Read(
	ctx context.Context, input, name string, arguments ...string,
) ([]byte, error) {
	final := arguments[len(arguments)-1]
	if name != secureShell && name != scanner {
		what := strings.ReplaceAll(cmp.Or(input, filepath.Base(final)), "\n", " ")
		trial.calls = append(trial.calls, name+" "+what)

		return trial.make(name, final, arguments)
	}
	if slices.Contains(
		arguments, "UserKnownHostsFile="+filepath.Join(trial.folder, address, memoryFile),
	) {
		return trial.enter(ctx, input, arguments)
	}
	printed, readErr := trial.lab.Read(ctx, input, name, arguments...)

	return printed, errors.Join(readErr, trial.fails[final], ctx.Err())
}

func (trial *site) Send(
	ctx context.Context, input io.Reader, name string, arguments ...string,
) error {
	content, readErr := io.ReadAll(input)
	trial.sent[arguments[len(arguments)-1]] = string(content)
	_, enterErr := trial.lab.Read(ctx, "", name, arguments...)
	trial.calls = trial.calls[:len(trial.calls)-1]
	time.Sleep(trial.slow)

	return errors.Join(readErr, enterErr, ctx.Err())
}

// enter is what ssh says of the system in memory: each try takes an answer, and the last stays, as
// does what it says of itself.
func (trial *site) enter(ctx context.Context, input string, arguments []string) ([]byte, error) {
	trial.calls = append(trial.calls, strings.Join(arguments[len(arguments)-2:], " "))
	known, readErr := os.ReadFile(filepath.Join(trial.folder, address, memoryFile))
	if string(known) != address+" "+keyKind+" "+made+"\n" {
		return nil, fmt.Errorf("%w: %w", errThem, readErr)
	}
	if input == readFacts {
		found := trial.again[0]
		trial.again = trial.again[min(1, len(trial.again)-1):]

		return []byte(found), ctx.Err()
	}
	answer := trial.memory[0]
	if len(trial.memory) > 1 {
		trial.memory = trial.memory[1:]
	}

	return []byte("0\n"), errors.Join(ctx.Err(), answer)
}

// make is what the programs of the PC make, on the files that the true ones need.
func (trial *site) make(name, final string, arguments []string) ([]byte, error) {
	switch {
	case name == "nix" && arguments[1] == "nix-command flakes":
		return []byte(trial.tree + "\n"), nil
	case arguments[0] == "-l":
		return []byte(owner), nil
	case name == keygen:
		if _, noneErr := os.Stat(final); noneErr == nil {
			return nil, errThem
		}

		return nil, errors.Join(
			os.WriteFile(final, nil, knownMode),
			os.WriteFile(final+".pub", []byte(keyKind+" "+made+"\n"), knownMode),
		)
	case slices.Contains(arguments, "--format=newc"):
		folder := strings.TrimPrefix(final, "--directory=")
		_, statErr := os.Stat(filepath.Join(folder, credential))
		//nolint:gosec // The folder is of the test.
		carried, readErr := os.ReadFile(filepath.Join(folder, networkCredential))
		trial.handed = string(carried)

		return []byte(packed), errors.Join(statErr, readErr)
	default:
		return nil, errThem
	}
}

func (trial *site) reach(t *testing.T) (failure error) {
	t.Helper()

	synctest.Test(t, func(t *testing.T) {
		ctx, stop := context.WithTimeout(t.Context(), trial.leaves)
		defer stop()
		started := time.Now()
		failure = New(trial, trial, trial.folder).Reach(ctx, person, address)
		trial.lasted = time.Since(started)
	})

	return failure
}
