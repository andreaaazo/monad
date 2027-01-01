// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package remote

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

// How ssh enters the system in memory, and no other machine.
const strictly = "-F none -o BatchMode=yes -o ConnectTimeout=5 -o ServerAliveInterval=5" +
	" -o GlobalKnownHostsFile=/dev/null -o HostKeyAlgorithms=ssh-ed25519" +
	" -o StrictHostKeyChecking=yes -o UserKnownHostsFile=private/" + address + "/memory"

// pc keeps what a PC runs, and fails as it is told.
type pc struct {
	Local

	fails  error
	prints string
	ran    []string
	given  []string
}

func TestInsideReadsTheHardwareOfTheServerAndRunsTheRestOnThePC(t *testing.T) {
	t.Parallel()

	there := "ssh " + strictly + " root@" + address + " sh -c 'exec "
	for run, want := range map[string]string{
		"cat /a":               there + "cat /a'",
		"ssh-keygen -l":        there + "ssh-keygen -l'",
		"lsblk --json":         there + "lsblk --json'",
		"nixos-facter":         there + "nixos-facter'",
		"pvs --options a,b":    there + "pvs --options a,b'",
		"udevadm info --name=": there + "udevadm info --name='",
		"partx --show":         there + "partx --show'",
		"nix-instantiate -":    "nix-instantiate -",
		"nix eval .#a": "nix --extra-experimental-features nix-command flakes" +
			" eval .#a",
	} {
		here := &pc{}
		inside, insideErr := NewInside(here, "private", "/tools", address)
		if insideErr != nil {
			t.Fatal(insideErr)
		}
		words := strings.Fields(run)
		printed, readErr := inside.Read(t.Context(), `"input"`, words[0], words[1:]...)
		if readErr != nil || string(printed) != `"input"` ||
			!slices.Equal(here.ran, []string{want}) {
			t.Errorf("Read(%s) = %q, %v, after %q, want %q", run, printed, readErr, here.ran, want)
		}
	}
}

func TestTheServerWritesOnTheTerminalOfThePCAsTextAlone(t *testing.T) {
	t.Parallel()

	const hostile = `{"a\u001b[2J":["\u001b]52;c;eA==\u0007Fast\n  2) other","\u202e®"],` +
		`"size":12345678901234567890}`
	const text = `{"a?[2J":["?]52;c;eA==?Fast   2) other","?®"],"size":12345678901234567890}`
	inside, insideErr := NewInside(&pc{}, "private", "/tools", address)
	if insideErr != nil {
		t.Fatal(insideErr)
	}
	for _, program := range []string{"lsblk", "nixos-facter", "pvs"} {
		printed, readErr := inside.Read(t.Context(), hostile, program)
		if readErr != nil || string(printed) != strings.ReplaceAll(text, "?", "\ufffd") {
			t.Errorf("%s: Read() = %q, %v", program, printed, readErr)
		}
		if _, readErr = inside.Read(t.Context(), "not JSON", program); readErr == nil {
			t.Errorf("%s: Read() takes what is not JSON", program)
		}
	}
}

func TestTheWordsOfTheServerThatAreNoJSONKeepTheirLinesAlone(t *testing.T) {
	t.Parallel()

	inside := within(t, &pc{}, address)
	for _, program := range []string{"cat", keygen, linksProgram, typesProgram} {
		links, linksErr := inside.Read(t.Context(), "DEVLINKS=/dev/\x1b[2J\nID_PATH=a\r\n", program)
		if linksErr != nil || string(links) != "DEVLINKS=/dev/\ufffd[2J\nID_PATH=a\ufffd\n" {
			t.Errorf("%s: Read() = %q, %v", program, links, linksErr)
		}
	}
}

func TestInsideSaysWhereAProgramFailed(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		fails error
		run   string
		told  string
	}{
		"no system in memory": {errKey, "lsblk", errOutside.Error() + "\n" + errKey.Error()},
		"it fails there":      {errSudo, "lsblk", errSudo.Error()},
		"it fails here":       {errSudo, nixProgram, "on this PC: " + errSudo.Error()},
	} {
		inside, insideErr := NewInside(&pc{fails: test.fails}, "private", "/tools", address)
		if insideErr != nil {
			t.Fatal(insideErr)
		}
		_, readErr := inside.Read(t.Context(), "", test.run)
		if !errors.Is(readErr, test.fails) || readErr.Error() != test.told {
			t.Errorf("%s: Read() = %v, want %s", name, readErr, test.told)
		}
	}
}

func TestInsideTakesTheAddressOfTheServerAlone(t *testing.T) {
	t.Parallel()

	for _, target := range []string{"web-1", "admin@" + address, ""} {
		_, insideErr := NewInside(&pc{}, "private", "/tools", target)
		if !errors.Is(insideErr, errRootAlone) {
			t.Errorf("NewInside(%q) = %v, want %v", target, insideErr, errRootAlone)
		}
	}
}

func (here *pc) Read(
	_ context.Context, input, name string, arguments ...string,
) ([]byte, error) {
	here.ran = append(here.ran, strings.Join(append([]string{name}, arguments...), " "))
	here.given = append(here.given, input)
	if here.prints != "" && strings.HasSuffix(here.ran[len(here.ran)-1], "'id -u'") {
		return []byte("0\n"), here.fails
	}

	return []byte(cmp.Or(here.prints, input)), here.fails
}

func (here *pc) Talk(_ context.Context, name string, arguments ...string) error {
	here.ran = append(here.ran, strings.Join(append([]string{name}, arguments...), " "))

	return here.fails
}
