// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,gosec,maintidx // Names and fixtures are the specification.
package main

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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

	specAt      = "boot.json"
	firstStart  = "dev/disk/by-id/a-part1"
	secondStart = "dev/disk/by-id/b-part1"
	bootedPath  = "run/booted-system"
	currentPath = "run/current-system"
	writes      = "MONAD_TEST_WRITES"

	unguarded = "monad-boot: nothing was written: the guard of the start does not run, so " +
		"nothing would take the server back from " + tried + ". Restart the server: it starts " +
		"the last version written, with a guard. Then update it again.\n"
	untested = "monad-boot: nothing was written: " + other + " runs, not " + tried + ", so " +
		"nobody has tried it. Try it, by nh os test in place of nh os switch or by sudo " +
		tried + "/bin/switch-to-configuration test, then type the same command again, over a " +
		"new connection from another machine.\n"
	nobody = "monad-boot: nothing was written: no sudo of a connection opened from another " +
		"machine since " + tried + " runs asks for this, so nothing says that you can still " +
		"repair the server. From there, type the same command again over a new connection: nh " +
		"os switch --target-host opens one, and in a shell on the server log out and " +
		"in first. A root shell or a tmux opened before, a service that nobody waits for, " +
		"the server itself and a tunnel that ends on it do not count: with no other machine, " +
		"nh os boot --install-bootloader writes with no check. Otherwise the server goes back " +
		"alone.\n"

	left = tried + " did not stay after its restart, and " + started + " runs again. For what " +
		"the guard saw, type:\n  sudo journalctl --identifier=monad-guard\n"
	undone = " runs, but in minutes the server goes back by itself to the version before. For it " +
		"to stay, over a new connection from another machine, type:\n  nh os switch\n"

	reboots = ". When the server can restart, type:\n  sudo systemctl reboot\n"

	absent = started + " runs, but no disk that is here holds it, so a restart starts another " +
		"version. Put a new disk in the place of the dead one, as monad-disks --help says, or, " +
		"to write it again on the disks that are here, type:\n  sudo monad-boot confirm " +
		started + "\n"
	half = started + " runs, but its last write did not end, so a restart may start another " +
		"version. To end it, type:\n  sudo monad-boot confirm " + started + "\n"
	behind = started + " runs, but it is not the last version written: the next restart starts " +
		tried + ", if a disk took it. When " + tried + " works, restart the server once it can, " +
		"by sudo systemctl reboot. When it does not, sudo monad-boot confirm " + started +
		" keeps this one.\n"

	client = "192.0.2.1"
	own    = "192.0.2.77"
	disks  = "kept"
	paused = "waits"
	blind  = "read what the guard saw: read "

	forGood = " for good"
	over    = " on trial over "
	line    = "proc/cmdline"
	guards  = "guard"
	path    = "PATH"
	asks    = "loginctl"

	differs   = "%s: %v, %v"
	help      = "--help"
	noJSON    = "echo no"
	stay      = "stays"
	shows     = "status"
	removes   = "retire"
	idle      = "nothing is left to type"
	rootsAt   = "nix/var/nix/gcroots/monad-boot/"
	triedLink = rootsAt + "1-trial"
	newestAt  = rootsAt + "newest-"
	slotAt    = rootsAt + "1-b"
	unlike    = "%s: %v, %d: %s"
	fails     = "exit 1"
	person    = `{"data":[{"ProcessID":{"data":71},"UnixUserID":{"data":1000}}]}`
	proc      = "proc"
	unrun     = "read which version runs: readlink "
	unwaited  = "read which version waits for a restart: read "
	wroteSaid = "%s: %v, %d, it wrote %q, and said %q"
	refs      = `echo ":1.42"`
	unset     = "4294967295"
	unit      = "0::/system.slice/nixos-rebuild-switch-to-configuration.service\n"
	who       = `{"type":"a{sv}","data":[{"ProcessID":{"type":"u","data":71},` +
		`"UnixUserID":{"type":"u","data":0},"UnixGroupIDs":{"type":"au","data":[0,1]}}]}`
)

var (
	awaits  = regexp.MustCompile(`^monad-boot: [^\n]* type:\n {2}[^\n]+\n$`)
	errFull = errors.New("no disk took it")
)

func TestTheDisksTakeOnlyAVersionThatTheServerMayKeep(t *testing.T) {
	t.Parallel()

	const trial = over + started

	for name, test := range map[string]struct {
		runs, kept, asked, seen, wrote, said string
		opened                               time.Duration
		code                                 int
	}{
		"the one that started, over another": {
			tried, "", started, "", started + forGood, "", -1, 0,
		},
		"one a disk took before, over another": {
			other, tried, tried, "", tried + forGood, "", -1, 0,
		},
		"one entered since it runs":        {tried, "", tried, tried, tried + trial, "", 1, 0},
		"one entered before it ran":        {tried, "", tried, tried, "", nobody, -1, 65},
		"one whose switch goes on":         {tried, "", tried, started, "", nobody, 1, 65},
		"one entered, once the guard died": {tried, other, tried, "", "", unguarded, 1, 65},
		"one that nobody tried":            {other, "", tried, tried, "", untested, 1, 65},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			host, since := serves(t, test.runs, test.kept, test.seen)
			host.sessions = sees(session{}, session{client, since + test.opened})

			wrote := recording(&host)

			said, code := run([]string{word, test.asked}, host)
			if *wrote != test.wrote || said != test.said || code != test.code {
				t.Errorf("it wrote %q, and said %d: %q", *wrote, code, said)
			}
		})
	}
}

func TestATrialIsWrittenForGoodOnceSomeoneEntersIt(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		runs, kept, asked, wrote, said string
		opened                         time.Duration
	}{
		"it":                         {tried, "", tried, tried + forGood, "", 1},
		"it, with nobody entered":    {tried, "", tried, "", nobody, -1},
		"the one before it":          {tried, "", started, started + forGood, "", -1},
		"a third one tested":         {other, "", other, other + over + started, "", 1},
		"a third one, once it stays": {other, tried, other, other + over + tried, "", 1},
	} {
		host, since := serves(t, test.runs, test.kept, test.runs)
		host.sessions = sees(session{client, since + test.opened})
		wrote := recording(&host)

		restarted(t, host)

		said, code := run([]string{word, test.asked}, host)
		if *wrote != test.wrote || said != test.said || (code == 0) != (said == "") {
			t.Errorf("%s: it wrote %q, and said %d: %q", name, *wrote, code, said)
		}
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

func TestAVersionStaysOnceADiskTookIt(t *testing.T) {
	t.Parallel()

	const unwritten = "/nix/store/d-unwritten"

	for runs, want := range map[string]string{
		started: "", tried: "", other: "",
		unwritten: prefix + unwritten + undone,
	} {
		host, _ := serves(t, runs, tried+"\n"+other, runs)
		records(t, host, runs)

		said, code := run([]string{stay}, host)
		if said != want || (code == 65) != (want != "") {
			t.Errorf("%s: %d, %s", runs, code, said)
		}
	}

	for said, breaks := range unread() {
		host, _ := serves(t, tried, tried, "")
		err := breaks(&host)

		got, code := run([]string{stay}, host)
		if err != nil || code != exitSoftware || !strings.HasPrefix(got, prefix+said) {
			t.Errorf(unlike, said, err, code, got)
		}
	}
}

func TestATrialSaysWhatToTypeNext(t *testing.T) {
	t.Parallel()

	const lone = tried + " runs, but the next restart starts another version, and until then " +
		"nothing writes this one: its guard died. Update again after it. When the server can " +
		"restart, type:\n  sudo systemctl reboot\n"

	for _, test := range map[string]struct {
		runs, kept, waits, next, seen string
		trial                         bool
		code                          int
	}{
		"before its switch": {tried, "", "", tried + undone, tried, false, 65},
		"before its restart": {
			tried, started, tried, tried + " runs, and starts once at the next restart, on " +
				"trial: after that the version before it starts. When the server can restart, " +
				"type:\n  sudo systemctl reboot\n", "", false, 65,
		},
		"after its restart": {
			tried, "", "", tried + " runs on trial, but in minutes the server goes back by " +
				"itself to the version before it. For it to stay, over a new connection from " +
				"another machine, type:\n  sudo monad-boot confirm " + tried + "\n",
			tried, true, 65,
		},
		"after its restart, with no guard": {tried, "", "", lone, "", true, 65},
		"before its switch, with no guard": {tried, "", "", lone, "", false, 65},
		"once it is confirmed":             {tried, tried, "", "", "", true, 0},
		"back from it": {
			started, "", "", left, "", false, 0,
		},
		"the version before it, before the restart": {
			started, "", tried, started + " runs, but the next restart starts " + tried +
				", once, on trial. Only for " + started + " to stay instead, sudo " +
				"monad-boot confirm " + started + reboots, "", false, 65,
		},
	} {
		host, _ := serves(t, test.runs, test.kept, test.seen)
		if test.trial {
			restarted(t, host)
		}

		records(t, host, cmp.Or(test.kept, started))
		err := errors.Join(links(host, triedLink, tried),
			os.WriteFile(filepath.Join(host.root, state, paused), []byte(test.waits), 0o600))
		if err != nil {
			t.Fatal(err)
		}

		if test.next != "" {
			test.next = prefix + test.next

			if said, _ := run([]string{stay}, host); !awaits.MatchString(said) {
				t.Errorf("the line before the command does not end with type: %s", said)
			}
		}

		settles := cmp.Or(test.next, prefix+test.runs+" stays: nothing is left to type.\n")
		replies(t, host, test.code, test.next, stay)
		replies(t, host, 0, settles, shows)
		replies(t, host, 0, settles, shows, test.runs)
	}
}

func TestAnOlderVersionThatStartedNamesTheLastOneWritten(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		written map[string]string
		want    string
		code    int
	}{
		{map[string]string{newestAt + "12": tried, newestAt + "9": started}, prefix + behind, 0},
		{map[string]string{newestAt + "12": tried, triedLink: other}, prefix + behind, 0},
		{map[string]string{newestAt + "12": tried, slotAt: tried}, prefix + behind, 65},
		{map[string]string{
			newestAt + "12": started, newestAt + "9": tried, slotAt: started,
		}, prefix + half, 0},
		{map[string]string{
			newestAt + "12": started, newestAt + "9": tried, slotAt: tried,
		}, prefix + half, 65},
		{map[string]string{newestAt + "12": started}, prefix + absent, 0},
		{map[string]string{newestAt + "12": started, slotAt: started}, "", 0},
	} {
		host, _ := serves(t, started, "", started)

		for link, version := range test.written {
			err := links(host, link, version)
			if err != nil {
				t.Fatal(err)
			}
		}

		replies(t, host, test.code, test.want, stay)
		replies(t, host, 0, cmp.Or(test.want, prefix+started+" stays: nothing is left to type.\n"),
			shows)
	}
}

func TestAVersionWrittenThatDoesNotReadSaysSo(t *testing.T) {
	t.Parallel()

	host, _ := serves(t, started, "", started)
	err := links(host, newestAt+"x", tried)

	said, code := run([]string{stay}, host)
	if err != nil || code != exitSoftware ||
		!strings.HasPrefix(said, prefix+"read which version newest-x names: ") {
		t.Errorf(unlike, newestAt, err, code, said)
	}
}

func TestNoVersionRetiresWhileAnUpdateIsOpen(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		runs, waits, gone, newest, want string
		trial                           bool
	}{
		"an older one running":    {runs: started, newest: tried, want: behind},
		"on no disk that is here": {runs: started, newest: started, want: absent},
		"only tested":             {runs: tried, want: tried + undone},
		"its restart to come": {
			runs: tried, waits: tried, want: tried + " runs, and starts once at the next restart",
		},
		"its restart to come, the one before it back": {
			runs: started, waits: tried,
			want: started + " runs, but the next restart starts " + tried + ", once, on trial. ",
		},
		"its second yes to come": {
			runs: tried, trial: true, want: tried + " runs on trial, but in minutes the server ",
		},
		"gone after its restart": {
			runs: started, gone: tried, want: tried + " did not stay after its restart, so the " +
				"last version written is from before it. Update again first, to one that stays. " +
				"Only to give " + tried + " up, and keep " + started + " alone, sudo monad-boot " +
				"confirm " + started + ", then this command again.\n",
		},
	} {
		host, _ := serves(t, test.runs, "", test.runs)
		if test.trial {
			restarted(t, host)
		}

		err := os.WriteFile(filepath.Join(host.root, state, paused), []byte(test.waits), 0o600)
		if test.gone != "" {
			err = errors.Join(err, links(host, triedLink, test.gone))
		}

		if test.newest != "" {
			err = errors.Join(err, links(host, newestAt+"12", test.newest))
		}

		wrote := recording(&host)

		said, code := run([]string{removes}, host)
		if err != nil || code != exitRefused || *wrote != "" ||
			!strings.HasPrefix(said, prefix+"nothing was retired: "+test.want) {
			t.Errorf(wroteSaid, name, err, code, *wrote, said)
		}
	}
}

func TestVersionsRetireOnceNoUpdateIsOpen(t *testing.T) {
	t.Parallel()

	for name, prepares := range map[string]func(t *testing.T, host *server) error{
		"the last one written": func(_ *testing.T, host *server) error {
			return errors.Join(links(*host, newestAt+"12", started),
				links(*host, slotAt, started))
		},
		"the last one confirmed twice": func(t *testing.T, host *server) error {
			t.Helper()
			restarted(t, *host)
			records(t, *host, tried)

			return errors.Join(os.Remove(filepath.Join(host.root, currentPath)),
				os.Symlink(tried, filepath.Join(host.root, currentPath)),
				os.WriteFile(filepath.Join(host.root, state, disks), []byte(tried), 0o600))
		},
		"no start, as where the installer writes": func(_ *testing.T, host *server) error {
			return errors.Join(loses(bootedPath)(host), folds(paused)(host))
		},
	} {
		host, _ := serves(t, started, "", started)
		err := prepares(t, &host)
		wrote := recording(&host)

		said, code := run([]string{removes}, host)
		if err != nil || said != "" || code != 0 || *wrote != "--retire"+forGood {
			t.Errorf(wroteSaid, name, err, code, *wrote, said)
		}
	}
}

func TestNoVersionIsSaidToRetireBeforeItsWriteEnds(t *testing.T) {
	t.Parallel()

	host, _ := serves(t, started, "", started)
	told := &strings.Builder{}
	host.talk = told
	host.write = func(...string) error { return errFull }

	replies(t, host, exitSoftware, prefix+"no disk took it.\n", removes)

	if told.String() != "" {
		t.Errorf("before a write that fails it said %q", told)
	}
}

func TestNoVersionRetiresOnAFactThatDoesNotRead(t *testing.T) {
	t.Parallel()

	for said, breaks := range map[string]func(host *server) error{
		unrun:    loses(currentPath),
		unwaited: folds(paused),
		blind:    folds(guards),
	} {
		host, _ := serves(t, tried, "", tried)
		err := breaks(&host)
		wrote := recording(&host)

		got, code := run([]string{removes}, host)
		if err != nil || code != exitSoftware || *wrote != "" ||
			!strings.HasPrefix(got, prefix+said) {
			t.Errorf(wroteSaid, said, err, code, *wrote, got)
		}
	}
}

func TestAVersionBroughtBackCountsAsTheOneThatStarted(t *testing.T) {
	t.Parallel()

	for runs, want := range map[string]struct {
		said, wrote string
		code        int
	}{
		started: {prefix + left, started + forGood, 0},
		tried:   {prefix + tried + undone, tried + over + started, 65},
	} {
		host, since := serves(t, runs, "", tried)
		host.sessions = sees(session{client, since + 1})
		wrote := recording(&host)

		restarted(t, host)

		err := errors.Join(links(host, triedLink, tried), running.Return(host.root, started))
		if err != nil {
			t.Fatal(err)
		}

		replies(t, host, want.code, want.said, stay)
		replies(t, host, 0, "", word, runs)

		if *wrote != want.wrote {
			t.Errorf("%s: it wrote %q", runs, *wrote)
		}
	}
}

func TestTheStatusIsThatOfTheVersionNamed(t *testing.T) {
	t.Parallel()

	host, _ := serves(t, started, "", started)
	replies(t, host, 0, prefix+tried+undone, shows, tried)
	replies(t, host, 0, prefix+started+" stays: nothing is left to type.\n", shows, started)
}

func TestATrialThatDoesNotReadSaysSo(t *testing.T) {
	t.Parallel()

	for file, want := range map[string]string{
		paused: unwaited,
		guards: blind,
	} {
		host, _ := serves(t, tried, "", "")
		err := folds(file)(&host)

		for _, words := range [][]string{{stay}, {shows}} {
			said, code := run(words, host)
			if err != nil || code != exitSoftware || !strings.HasPrefix(said, prefix+want) {
				t.Errorf(unlike, file, err, code, said)
			}
		}
	}
}

func TestAVersionTriedThatDoesNotReadSaysSo(t *testing.T) {
	t.Parallel()

	host, _ := serves(t, started, "", "")
	link := filepath.Join(host.root, triedLink)
	err := os.MkdirAll(link, 0o700)

	said, code := run([]string{stay}, host)
	if err != nil || code != exitSoftware ||
		!strings.HasPrefix(said, prefix+"read which version 1-trial names: readlink ") {
		t.Errorf(unlike, link, err, code, said)
	}
}

func TestTheVersionThatStartedNeedsNoRecord(t *testing.T) {
	t.Parallel()

	for runs, want := range map[string]int{started: 0, tried: exitSoftware} {
		host, _ := serves(t, runs, "", "")
		host.write = func(...string) error { return nil }
		err := folds(disks)(&host)

		for _, words := range [][]string{{stay}, {word, runs}} {
			said, code := run(words, host)
			if err != nil || code != want {
				t.Errorf(unlike, words, err, code, said)
			}
		}
	}
}

func TestAGuardThatHasNotLookedYetWritesNothingAndSaysWhatComesNext(t *testing.T) {
	t.Parallel()

	const early = prefix + "nothing was written: the guard of the start has not looked yet: it " +
		"does within a second, or once the update that runs has ended. Then type the same " +
		"command again, over a new connection from another machine.\n"

	host, since := serves(t, tried, "", tried)
	host.sessions = sees(session{client, since + 1})
	wrote := recording(&host)

	err := os.Truncate(filepath.Join(host.root, state, guards), 0)
	if err != nil {
		t.Fatal(err)
	}

	replies(t, host, exitRefused, early, word, tried)
	replies(t, host, exitRefused, prefix+tried+undone, stay)
	replies(t, host, 0, prefix+tried+undone, shows)
	replies(t, host, 0, command+"\n", asksWord)

	if *wrote != "" {
		t.Errorf("before the guard looked it wrote %s", *wrote)
	}
}

func TestWhatCannotBeReadWritesNothing(t *testing.T) {
	t.Parallel()

	facts := unread()
	maps.Copy(facts, map[string]func(host *server) error{
		blind: folds(guards),
		"read what the guard saw: expected integer": func(host *server) error {
			return os.WriteFile(filepath.Join(host.root, state, guards), []byte("x"), 0o600)
		},
		"read the addresses of the server: no disk ": func(host *server) error {
			host.addresses = func() ([]net.Addr, error) { return nil, errFull }

			return nil
		},
		"find whose sudo asks: no disk ": func(host *server) error {
			host.sessions = func() ([]session, error) { return nil, errFull }

			return nil
		},
	})

	for said, breaks := range facts {
		host, since := serves(t, tried, "", tried)
		host.sessions = sees(session{client, since + 1})
		host.write = func(words ...string) error {
			t.Errorf("%s: it wrote %s", said, words)

			return nil
		}

		err := breaks(&host)

		got, code := run([]string{word, tried}, host)
		if err != nil || code != exitSoftware || !strings.HasPrefix(got, prefix+said) {
			t.Errorf(unlike, said, err, code, got)
		}
	}
}

func TestTheWordsAnotherVersionTypes(t *testing.T) {
	t.Parallel()

	flat := strings.Join(strings.Fields(usage), " ")
	if !strings.Contains(flat, "of a connection from another machine, opened since it runs") {
		t.Errorf("the help says %s", usage)
	}

	host, _ := serves(t, started, "", "")
	host.write = func(words ...string) error { return fmt.Errorf("%v: %w", words, errFull) }

	for words, want := range map[string]struct {
		text string
		code int
	}{
		"confirm /nix/store/a-started":      {prefix + "[" + started + "]: no disk took it.\n", 70},
		help:                                {usage, 0},
		"":                                  {usage, 64},
		"confirm":                           {usage, 64},
		"confirm /nix/store/a-started more": {usage, 64},
		"write /nix/store/a-started":        {usage, 64},
		"stays /nix/store/a-started":        {usage, 64},
		"status /nix/store/a-started more":  {usage, 64},
		"before /nix/store/a-started":       {usage, 64},
		"without":                           {usage, 64},
		"retire":                            {prefix + "[--retire]: no disk took it.\n", 70},
		"retire /nix/store/a-started":       {usage, 64},
	} {
		text, code := run(strings.Fields(words), host)
		if text != want.text || code != want.code {
			t.Errorf("%q: %d, %s", words, code, text)
		}
	}
}

func TestTheServerReadsItself(t *testing.T) {
	t.Parallel()

	found, err := here().addresses()
	if err != nil || !strings.Contains(fmt.Sprint(found), "127.0.0.1/8") {
		t.Errorf("found %v, %v", found, err)
	}

	_, err = here().sessions()
	if errors.Is(err, os.ErrNotExist) || here().root != "/" || here().talk != os.Stderr {
		t.Errorf("it reads %q, and talks to %v: %v", here().root, here().talk, err)
	}
}

//nolint:paralleltest // It sets PATH.
func TestTheSudoThatAsksIsFound(t *testing.T) {
	entered := []session{{client, 7 * time.Microsecond}}

	sleep, lookErr := exec.LookPath("sleep")
	if lookErr != nil {
		t.Fatal(lookErr)
	}

	for name, test := range map[string]struct {
		login, refs, who string
		want             []session
	}{
		"its own shell":                 {"4", fails, fails, entered},
		"a shell whose login is over":   {"9", fails, fails, nil},
		"a service, and nobody waits":   {unset, "echo", fails, nil},
		"a service that a sudo waits":   {unset, refs, answers(who), entered},
		"a service that a person waits": {unset, refs, answers(who, ":0}", ":1000}"), nil},
		"a server that answers slowly":  {unset, sleep + " 2\n" + refs, answers(who), entered},
		"a service that three wait for": {
			unset, `echo ":1.41 :1.42 :1.43"`, answers(who), entered,
		},
		"a service with no user told": {unset, refs, answers(who, "UnixUserID", "User"), nil},
	} {
		got, err := asking(tells(t, test.login, test.refs, test.who))
		if !slices.Equal(got, test.want) || err != nil {
			t.Errorf(differs, name, got, err)
		}
	}
}

//nolint:paralleltest // It sets PATH.
func TestASudoThatCannotBeFoundIsAnError(t *testing.T) {
	for said, test := range map[string][3]string{
		"systemctl show --property=Refs --value -- nixos-rebuild-switch-to-configuration" +
			".service: exit status 1": {unset, fails, fails},
		"busctl --json=short call org.freedesktop.DBus /org/freedesktop/DBus org.freedesktop." +
			"DBus GetConnectionCredentials s :1.42: exit status 1": {unset, refs, fails},
		"who is :1.42: the bus does not say\ninvalid": {unset, refs, answers("no")},
		"who is :1.42: the bus does not say":          {unset, refs, answers("{}")},
		"when a session opened: ":                     {"5", fails, fails},
		"loginctl show-session --property=RemoteHost --property=TimestampMonotonic -- 6: " +
			"exit status 1": {"6", fails, fails},
		"open ": {unset, refs, answers(who, "71", "72")},
	} {
		got, err := asking(tells(t, test[0], test[1], test[2]))
		if err == nil || !strings.HasPrefix(err.Error(), said) {
			t.Errorf(differs, said, got, err)
		}
	}

	folder := tells(t, unset, refs, fails)
	for _, file := range []string{"cgroup", "sessionid"} {
		err := os.Remove(filepath.Join(folder, "self", file))
		_, failure := asking(folder)

		if err != nil || !errors.Is(failure, os.ErrNotExist) {
			t.Errorf(differs, file, err, failure)
		}
	}
}

//nolint:paralleltest // It sets PATH.
func TestALogindThatDoesNotAnswerIsAnError(t *testing.T) {
	for answer, said := range map[string]string{
		fails:  "loginctl list-sessions --json=short: exit status 1",
		noJSON: "the sessions: ",
	} {
		folder := tells(t, "4", fails, fails)
		err := os.WriteFile(filepath.Join(folder, "..", asks), []byte("#!/bin/sh\n"+answer), 0o700)
		_, failure := asking(folder)

		if err != nil || failure == nil || !strings.HasPrefix(failure.Error(), said) {
			t.Errorf(differs, said, err, failure)
		}
	}
}

func TestTheProgramExitsAsItSays(t *testing.T) {
	t.Parallel()

	if words := os.Getenv(writes); words != "" {
		os.Args = append(os.Args[:1], strings.Fields(words)...)

		main()
		t.Fatal("it did not exit")
	}

	for words, want := range map[string]int{help: 0, "stays more": exitUsage} {
		program := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")
		program.Env = append(os.Environ(), writes+"="+words)

		said, err := program.Output()
		if program.ProcessState.ExitCode() != want || (string(said) == usage) != (want == 0) {
			t.Errorf(unlike, words, err, want, said)
		}
	}
}

func TestTheMirrorTakesTheVersion(t *testing.T) {
	if words := os.Getenv(writes); words != "" {
		t.Fatal(here().write(strings.Fields(words)...))
	}

	folder := t.TempDir()
	t.Setenv(path, folder)

	err := os.WriteFile(filepath.Join(folder, "monad-boot-mirror"),
		[]byte("#!/bin/sh\necho \"$# $*\"\nexit 7\n"), 0o700)
	if err != nil {
		t.Fatal(err)
	}

	for words, want := range map[string]string{
		tried: "1 " + tried + "\n", "--trial " + tried + " " + started: "3 --trial " + tried +
			" " + started + "\n",
	} {
		t.Setenv(writes, words)

		program := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")

		said, runErr := program.Output()
		if string(said) != want || program.ProcessState.ExitCode() != 7 {
			t.Errorf("the mirror said %q, %v", said, runErr)
		}
	}
}

func recording(host *server) *string {
	wrote := ""
	host.write = func(words ...string) error {
		wrote = words[0] + forGood
		if words[0] == "--trial" {
			wrote = words[1] + over + words[2]
		}

		return nil
	}

	return &wrote
}

func restarted(t *testing.T, host server) {
	t.Helper()

	booted := filepath.Join(host.root, bootedPath)

	err := errors.Join(os.Remove(booted), os.Symlink(tried, booted), os.WriteFile(
		filepath.Join(host.root, line), []byte("quiet monad.base="+started+"\n"), 0o600,
	))
	if err != nil {
		t.Fatal(err)
	}
}

func folds(file string) func(host *server) error {
	return func(host *server) error {
		name := filepath.Join(host.root, state, file)

		return errors.Join(os.RemoveAll(name), os.MkdirAll(name, 0o700))
	}
}

func loses(link string) func(host *server) error {
	return func(host *server) error { return os.Remove(filepath.Join(host.root, link)) }
}

func sees(found ...session) func() ([]session, error) {
	return func() ([]session, error) { return found, nil }
}

func unread() map[string]func(host *server) error {
	return map[string]func(host *server) error{
		"read which version started: readlink ": loses(bootedPath),
		unrun:                                   loses(currentPath),
		"read which versions the disks took: ":  folds(disks),
		"read whether this start is a trial: ":  loses(line),
		"read which version started: read ":     folds("returned"),
	}
}

func answers(text string, changes ...string) string {
	return "echo '" + strings.NewReplacer(changes...).Replace(text) + "'"
}

func tells(t *testing.T, login, refs, who string) string {
	t.Helper()

	folder := t.TempDir()
	t.Setenv(path, folder)

	for file, text := range map[string]string{
		asks: `#!/bin/sh
if [ "$*" = "list-sessions --json=short" ]; then
  echo '[{"session":"4","uid":1000},{"session":"5"},{"session":"6"}]'
  exit
fi
[ "$*" = "show-session --property=RemoteHost --property=TimestampMonotonic -- $5" ] || exit 1
case "$5" in
  4) echo RemoteHost=192.0.2.1; echo TimestampMonotonic=7 ;;
  5) echo RemoteHost=192.0.2.1 ;;
  *) exit 1 ;;
esac`,
		"systemctl": `#!/bin/sh
[ "$*" = "show --property=Refs --value -- nixos-rebuild-switch-to-configuration.service" ] || exit 2
` + refs,
		"busctl": `#!/bin/sh
bus=org.freedesktop.DBus
call="--json=short call $bus /org/freedesktop/DBus $bus GetConnectionCredentials s"
case "$*" in
  "$call :1.41" | "$call :1.43") ` + answers(person) + `; exit ;;
  "$call :1.42") ;;
  *) exit 2 ;;
esac
` + who,
		"proc/self/cgroup":    unit,
		"proc/self/sessionid": login,
		"proc/71/sessionid":   "4",
	} {
		file = filepath.Join(folder, file)

		err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o700),
			os.WriteFile(file, []byte(text), 0o700))
		if err != nil {
			t.Fatal(err)
		}
	}

	return filepath.Join(folder, proc)
}

func serves(t *testing.T, runs, kept, seen string) (server, time.Duration) {
	t.Helper()

	host := server{
		root: t.TempDir(), addresses: func() ([]net.Addr, error) { return nil, nil },
		faults: fail(), talk: io.Discard,
		lacks: func(string, []string) ([]string, error) { return nil, nil },
	}

	err := errors.Join(os.MkdirAll(filepath.Join(host.root, state), 0o700),
		os.MkdirAll(filepath.Join(host.root, filepath.Dir(firstStart)), 0o700),
		starting(host, started), starting(host, tried), starting(host, other),
		os.WriteFile(filepath.Join(host.root, firstStart), nil, 0o600),
		os.WriteFile(filepath.Join(host.root, secondStart), nil, 0o600),
		os.MkdirAll(filepath.Join(host.root, proc), 0o700),
		os.WriteFile(filepath.Join(host.root, line), []byte("quiet monad.minutes=10\n"), 0o600),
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

func starting(host server, version string) error {
	folder := filepath.Join(host.root, version)

	return errors.Join(os.MkdirAll(folder, 0o700), os.WriteFile(filepath.Join(folder, specAt),
		[]byte(`{"org.monados.boot.v1":{"disks":[{"device":"/`+firstStart+`"},{"device":"/`+
			secondStart+`"}]}}`), 0o600))
}

func links(host server, name, version string) error {
	link := filepath.Join(host.root, name)

	return errors.Join(os.MkdirAll(filepath.Dir(link), 0o700), os.Symlink(version, link))
}

func records(t *testing.T, host server, version string) {
	t.Helper()

	err := errors.Join(links(host, newestAt+"12", version), links(host, slotAt, version))
	if err != nil {
		t.Fatal(err)
	}
}

func replies(t *testing.T, host server, exits int, want string, words ...string) {
	t.Helper()

	said, code := run(words, host)
	if said != want || code != exits {
		t.Errorf(unlike, words, nil, code, said)
	}
}
