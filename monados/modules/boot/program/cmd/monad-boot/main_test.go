// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,gosec,maintidx // Names and fixtures are the specification.
package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/boot/program/internal/running"
)

const (
	started = "/nix/store/a-started"
	tried   = "/nix/store/b-tried"
	other   = "/nix/store/c-other"
	state   = "run/monad-boot"
	word    = "confirm"

	bootedPath  = "run/booted-system"
	currentPath = "run/current-system"
	writes      = "MONAD_TEST_WRITES"

	unguarded = "monad-boot: nothing was written: the guard of the start does not run, so " +
		"nothing would take the server back from " + tried + ". Restart the server: it starts " +
		"the last version written, with a guard. Then update it again.\n"
	untested = "monad-boot: nothing was written: " + other + " runs, not " + tried + ", so " +
		"nobody has tried it. Try it, by nh os test for the same commit or by sudo " + tried +
		"/bin/switch-to-configuration test, then type the same command again, over a new " +
		"connection from another machine.\n"
	nobody = "monad-boot: nothing was written: nobody entered from another machine since " +
		tried + " runs, so nothing says that you still can. From there, type the same command " +
		"again over a new connection: nh os switch --target-host opens one, and in a shell on " +
		"the server log out and in first, never in a root shell already open. The server " +
		"itself, and a tunnel that ends on it, do not count: with no other machine, nh os boot " +
		"--install-bootloader writes with no check. Otherwise the server goes back alone.\n"

	client = "192.0.2.1"
	own    = "192.0.2.77"
	disks  = "kept"
	guards = "guard"
	path   = "PATH"
	asks   = "loginctl"
)

var errFull = errors.New("no disk took it")

func TestTheDisksTakeOnlyAVersionThatTheServerMayKeep(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		runs, kept, asked, seen, wrote, said string
		opened                               time.Duration
		code                                 int
	}{
		"the one that started, over another":   {tried, "", started, "", started, "", -1, 0},
		"one a disk took before, over another": {other, tried, tried, "", tried, "", -1, 0},
		"one entered since it runs":            {tried, "", tried, tried, tried, "", 1, 0},
		"one entered before it ran":            {tried, "", tried, tried, "", nobody, -1, 65},
		"one whose switch goes on":             {tried, "", tried, started, "", nobody, 1, 65},
		"one entered, once the guard died":     {tried, other, tried, "", "", unguarded, 1, 65},
		"one that nobody tried":                {other, "", tried, tried, "", untested, 1, 65},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			host, since := serves(t, test.runs, test.kept, test.seen)
			host.sessions = sees(session{}, session{client, since + test.opened})

			wrote := ""
			host.write = func(version string) error {
				wrote = version

				return nil
			}

			said, code := run([]string{word, test.asked}, host)
			if wrote != test.wrote || said != test.said || code != test.code {
				t.Errorf("it wrote %q, and said %d: %q", wrote, code, said)
			}
		})
	}
}

func TestOnlyAnotherMachineProvesThatOneStillEnters(t *testing.T) {
	t.Parallel()

	addresses := []net.Addr{
		&net.IPNet{IP: net.ParseIP(own), Mask: net.CIDRMask(24, 32)},
		&net.IPNet{IP: net.ParseIP("fe80::7"), Mask: net.CIDRMask(64, 128)},
	}

	for one, want := range map[session]bool{
		{client, 8}:             true,
		{"192.0.2.7", 8}:        true,
		{"2001:db8::1", 8}:      true,
		{client, 7}:             false,
		{"", 8}:                 false,
		{"client", 8}:           false,
		{"127.0.0.1", 8}:        false,
		{"::ffff:127.0.0.1", 8}: false,
		{"::1", 8}:              false,
		{own, 8}:                false,
		{"::ffff:" + own, 8}:    false,
		{"fe80::7%eth0", 8}:     false,
	} {
		if one.proves(7, addresses) != want {
			t.Errorf("%v proves it: %t", one, !want)
		}
	}

	host, since := serves(t, tried, "", tried)
	host.sessions = sees(session{own, since + 1})
	host.addresses = func() ([]net.Addr, error) { return addresses, nil }

	said, code := run([]string{word, tried}, host)
	if said != nobody || code != 65 {
		t.Errorf("entered from the server itself: %d, %s", code, said)
	}
}

func TestWhatCannotBeReadWritesNothing(t *testing.T) {
	t.Parallel()

	for said, breaks := range map[string]func(host *server) error{
		"read which version started: readlink ": loses(bootedPath),
		"read which version runs: readlink ":    loses(currentPath),
		"read which versions the disks took: ":  folds(disks),
		"read what the guard saw: read ":        folds(guards),
		"read what the guard saw: EOF": func(host *server) error {
			return os.Truncate(filepath.Join(host.root, state, guards), 0)
		},
		"read the addresses of the server: no disk ": func(host *server) error {
			host.addresses = func() ([]net.Addr, error) { return nil, errFull }

			return nil
		},
		"ask logind who is in: no disk ": func(host *server) error {
			host.sessions = func() ([]session, error) { return nil, errFull }

			return nil
		},
	} {
		host, since := serves(t, tried, "", tried)
		host.sessions = sees(session{client, since + 1})
		host.write = func(version string) error {
			t.Errorf("%s: it wrote %s", said, version)

			return nil
		}

		err := breaks(&host)

		got, code := run([]string{word, tried}, host)
		if err != nil || code != exitSoftware || !strings.HasPrefix(got, prefix+said) {
			t.Errorf("%s: %v, %d: %s", said, err, code, got)
		}
	}
}

func TestTheWordsAnotherVersionTypes(t *testing.T) {
	t.Parallel()

	if !strings.Contains(usage, "over a connection from another machine, opened since it runs") {
		t.Errorf("the help says %s", usage)
	}

	host, _ := serves(t, started, "", "")
	host.write = func(string) error { return errFull }

	for words, want := range map[string]struct {
		text string
		code int
	}{
		"confirm /nix/store/a-started":      {"monad-boot: no disk took it.\n", 70},
		"--help":                            {usage, 0},
		"":                                  {usage, 64},
		"confirm":                           {usage, 64},
		"confirm /nix/store/a-started more": {usage, 64},
		"write /nix/store/a-started":        {usage, 64},
	} {
		text, code := run(strings.Fields(words), host)
		if text != want.text || code != want.code {
			t.Errorf("%q: %d, %s", words, code, text)
		}
	}
}

func TestTheServerKnowsItsAddresses(t *testing.T) {
	t.Parallel()

	found, err := here().addresses()
	if err != nil || !strings.Contains(fmt.Sprint(found), "127.0.0.1/8") {
		t.Errorf("found %v, %v", found, err)
	}
}

func TestLogindSaysWhoIsIn(t *testing.T) {
	folder := t.TempDir()
	t.Setenv(path, folder)

	for answer, want := range map[string][]session{
		"echo RemoteHost=192.0.2.1; echo TimestampMonotonic=7": {
			{client, 7 * time.Microsecond}, {client, 7 * time.Microsecond},
		},
		"[ $5 = c2 ] || exit 1; echo TimestampMonotonic=7; echo RemoteHost=": {
			{"", 7 * time.Microsecond},
		},
		"echo RemoteHost=192.0.2.1": nil,
	} {
		text := `#!/bin/sh
case "$*" in
  "list-sessions --json=short") echo '[{"session":"4","uid":1000},{"session":"c2"}]' ;;
  "show-session --property=RemoteHost --property=TimestampMonotonic -- "*) ` + answer + ` ;;
  *) exit 1 ;;
esac
`

		err := os.WriteFile(filepath.Join(folder, asks), []byte(text), 0o700)
		if err != nil {
			t.Fatal(err)
		}

		got, err := sessions()
		if !slices.Equal(got, want) || (err == nil) != (want != nil) {
			t.Errorf("%s: %v, %v", answer, got, err)
		}
	}

	for text, want := range map[string]string{
		"#!/bin/sh\nexit 1":  "loginctl list-sessions --json=short: exit status 1",
		"#!/bin/sh\necho no": "the sessions: ",
	} {
		err := os.WriteFile(filepath.Join(folder, asks), []byte(text), 0o700)

		_, failure := sessions()
		if err != nil || failure == nil || !strings.HasPrefix(failure.Error(), want) {
			t.Errorf("%s says %v, %v", text, err, failure)
		}
	}
}

func TestTheMirrorTakesTheVersion(t *testing.T) {
	if os.Getenv(writes) != "" {
		t.Fatal(write(tried))
	}

	folder := t.TempDir()
	t.Setenv(path, folder)
	t.Setenv(writes, "1")

	err := os.WriteFile(filepath.Join(folder, "monad-boot-mirror"),
		[]byte("#!/bin/sh\necho \"$# $*\"\nexit 7\n"), 0o700)
	if err != nil {
		t.Fatal(err)
	}

	program := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")

	said, err := program.Output()
	if string(said) != "1 "+tried+"\n" || program.ProcessState.ExitCode() != 7 {
		t.Errorf("the mirror said %q, %v", said, err)
	}
}

func folds(file string) func(host *server) error {
	return func(host *server) error {
		name := filepath.Join(host.root, state, file)

		return errors.Join(os.RemoveAll(name), os.Mkdir(name, 0o700))
	}
}

func loses(link string) func(host *server) error {
	return func(host *server) error { return os.Remove(filepath.Join(host.root, link)) }
}

func sees(found ...session) func() ([]session, error) {
	return func() ([]session, error) { return found, nil }
}

func serves(t *testing.T, runs, kept, seen string) (server, time.Duration) {
	t.Helper()

	host := server{root: t.TempDir(), addresses: func() ([]net.Addr, error) { return nil, nil }}

	err := errors.Join(os.MkdirAll(filepath.Join(host.root, state), 0o700),
		os.Symlink(started, filepath.Join(host.root, bootedPath)),
		os.Symlink(runs, filepath.Join(host.root, currentPath)),
		os.WriteFile(filepath.Join(host.root, state, disks), []byte(kept+"\n"), 0o600))
	if err != nil {
		t.Fatal(err)
	}

	if seen == "" {
		return host, 0
	}

	guard, err := running.Hold(host.root)

	err = errors.Join(err, guard.See(started), guard.See(seen))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { runtime.KeepAlive(guard) })

	_, since, err := running.Watched(host.root)
	if err != nil {
		t.Fatal(err)
	}

	return host, since
}
