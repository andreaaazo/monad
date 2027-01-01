// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package remote

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/installer/program/internal/installation"
)

const (
	enoughFacts = "architecture=x86_64\nmemory=2015000\ndisk=83886080\nfirmware=uefi\n" +
		"sealed=0\nclosed=0\nlockdown=[none]\naddresses=[{\"address\":\"" + mac +
		"\",\"addr_info\":[" + leased + "]}]\nroutes=[]\nroutes6=[]\n"
	copying = " nix --extra-experimental-features nix-command flakes copy --no-check-sigs" +
		" --substitute-on-destination --to ssh-ng://root@"
)

var (
	errAsked  = errors.New("ssh failed: exit status 1")
	errBroken = errors.New("ssh failed: exit status 3")
	errKept   = errors.New("ssh failed: exit status 4")
	errGone   = errors.New("ssh failed: exit status 255")
	errPanic  = errors.New("ssh failed: exit status 2")
	errThere  = errors.New("ssh failed: exit status 255\nno route")
)

func TestTheInstallationGoesToTheSystemInMemoryAlone(t *testing.T) {
	t.Parallel()

	enters := "ssh " + strictly + " root@" + address + " sh -c '"
	copies := "env NIX_SSHOPTS=" + strictly + copying + address + "?compress=true"
	for want, act := range map[string]func(inside *Inside) error{
		enters + "umask 077 && mkdir -p /run/monados-cloud" +
			" && cat >/run/monados-cloud/order.json'\n" +
			copies + " /format /tools": func(inside *Inside) error {
			return inside.Give(t.Context(), []byte("the order"), "/format")
		},
		copies + "&remote-program=/tools/bin/cloud-server%20store" +
			"&remote-store=local%3Froot%3D/mnt /system": func(inside *Inside) error {
			return inside.Fill(t.Context(), "/system")
		},
		"ssh -t " + strings.TrimPrefix(enters, "ssh ") +
			"exec /tools/bin/cloud-server begin'": func(inside *Inside) error {
			return inside.Follow(t.Context(), "begin")
		},
	} {
		here := &pc{}
		actErr := act(within(t, here, address))
		if ran := strings.Join(here.ran, "\n"); actErr != nil || ran != want {
			t.Errorf("it ends with %v, after\n%s\nwant\n%s", actErr, ran, want)
		}
		if here.given != nil && !slices.Equal(here.given, []string{"the order"}) {
			t.Errorf("the server gets %q", here.given)
		}
		here = &pc{fails: errThere}
		if actErr = act(within(t, here, address)); !errors.Is(actErr, errThere) ||
			len(here.ran) != 1 {
			t.Errorf("it ends with %v, after %q", actErr, here.ran)
		}
	}
}

func TestTheSystemGoesToAnAddressOfIPv6(t *testing.T) {
	t.Parallel()

	here := &pc{}
	copyErr := within(t, here, "2001:db8::7").Fill(t.Context(), "/system")
	if copyErr != nil || !strings.Contains(here.ran[0], " ssh-ng://root@[2001:db8::7]?compress") {
		t.Errorf("Fill() = %v, after %q", copyErr, here.ran)
	}
}

func TestFollowSaysWhetherTheEraseBegan(t *testing.T) {
	t.Parallel()

	for fails, want := range map[error][2]bool{
		nil: {}, errAsked: {}, errBroken: {true, false}, errKept: {},
		errGone: {false, true}, errPanic: {false, true},
	} {
		followErr := within(t, &pc{fails: fails}, address).Follow(t.Context(), "begin")
		if errors.Is(followErr, installation.ErrBegun) != want[0] ||
			errors.Is(followErr, installation.ErrLost) != want[1] ||
			errors.Is(followErr, installation.ErrHeld) != errors.Is(fails, errKept) ||
			!errors.Is(followErr, fails) {
			t.Errorf("of %v, Follow() = %v", fails, followErr)
		}
	}
	if !strings.HasSuffix(toldHeld, " 4") || installation.ExitHeld != 4 {
		t.Errorf(
			"the server ends with %d, and the PC waits for %q",
			installation.ExitHeld,
			toldHeld,
		)
	}
	if !strings.HasSuffix(toldErased, " 3") || installation.ExitBegun != 3 {
		t.Errorf(
			"the server ends with %d, and the PC waits for %q",
			installation.ExitBegun,
			toldErased,
		)
	}
}

func TestCheckRefusesAServerThatIsTooSmall(t *testing.T) {
	t.Parallel()

	for facts, want := range map[string]error{
		enoughFacts: nil,
		strings.Replace(enoughFacts, "83886080", "70000000", 1): errLittle,
		strings.Replace(enoughFacts, "2015000", "1000000", 1):   errLittle,
		"": errProcessor,
	} {
		here := &pc{prints: facts}
		if checkErr := within(t, here, address).Check(t.Context()); !errors.Is(checkErr, want) {
			t.Errorf("of %q, Check() = %v, want %v", facts, checkErr, want)
		}
	}
	checkErr := within(t, &pc{fails: errThere}, address).Check(t.Context())
	if !errors.Is(checkErr, errOutside) {
		t.Errorf("of no system in memory, Check() = %v", checkErr)
	}
}

func TestLeaveRestartsTheServerAndForgetsIt(t *testing.T) {
	t.Parallel()

	for fails, isLeft := range map[error]bool{nil: true, errThere: false, errAsked: false} {
		here := &pc{fails: fails}
		inside := within(t, here, address)
		folder := filepath.Join(t.TempDir(), address)
		inside.memory.known = filepath.Join(folder, memoryFile)
		if makeErr := os.MkdirAll(inside.memory.known, 0o700); makeErr != nil {
			t.Fatal(makeErr)
		}
		leaveErr := inside.Leave(t.Context())
		_, statErr := os.Stat(folder)
		if (leaveErr == nil) != isLeft || errors.Is(statErr, os.ErrNotExist) != isLeft ||
			!strings.HasSuffix(here.ran[0], " sh -c 'systemd-run --quiet --on-active=2"+
				" --timer-property=AccuracySec=1s systemctl reboot'") {
			t.Errorf("of %v, Leave() = %v, and the folder: %v", fails, leaveErr, statErr)
		}
	}
}

func within(t *testing.T, here *pc, target string) *Inside {
	t.Helper()

	inside, insideErr := NewInside(here, "private", "/tools", target)
	if insideErr != nil {
		t.Fatal(insideErr)
	}

	return inside
}
