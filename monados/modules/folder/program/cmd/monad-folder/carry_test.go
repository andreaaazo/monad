// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx // Names and fixtures are the specification.
package main

import (
	"fmt"
	"io"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/meet"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	names   = "LISTEN_FDNAMES"
	opening = "age1pq1qqqq"
)

// TestADeviceAloneAsksForItsServer is the look of a PC that meets no other, then the round
// that finds nobody at the address.
func TestADeviceAloneAsksForItsServer(t *testing.T) {
	if !apart(t) {
		return
	}

	one, folder := trial.New(t), t.TempDir()
	content, err := (&device.Device{Address: "127.0.0.1", Identity: one.Key}).Content()
	if err != nil {
		t.Fatal(err)
	}
	one.Write("devices/r2d2.json", string(content))
	trial.Fill(t, folder, map[string]string{"meets": meets, "opens": opening})
	stand := trial.Stand(t, nix, "../../internal/trial/testdata/stand", "exit 1\n")
	t.Setenv("PATH", filepath.Dir(stand)+":"+os.Getenv("PATH"))

	given := write(t, &settings{
		Agent:  one.Agent,
		Carry:  meet.Door{Account: "nobody", Port: 1},
		Folder: one.Folder,
		Host:   "desk",
		Kept:   folder,
		Meets:  filepath.Join(folder, "meets"),
		Opens:  filepath.Join(folder, "opens"),
		Person: "alice",
		Run:    folder,
		State:  one.State,
	})
	asked := filepath.Join(folder, "carry.json")
	if err = run(t.Context(), []string{given, "look"}); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(asked); err != nil {
		t.Fatal(err)
	}
	if err = run(t.Context(), []string{given, "carry"}); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(asked); err == nil {
		t.Fatal("the request stays, and would start the round again")
	}
	found, err := os.ReadFile(filepath.Join(one.State, "carried.json"))
	if err != nil || !strings.Contains(string(found), `"r2d2":{"reached":"0001-`) {
		t.Fatalf("of the server it keeps %s: %v", found, err)
	}
}

// TestAStrangerHearsNothingOfAServerAtHome is an address of a network of the house: no packet goes
// to it from any other network, which would only see that somebody looks for it.
func TestAStrangerHearsNothingOfAServerAtHome(t *testing.T) {
	t.Parallel()

	networks := []netip.Prefix{
		netip.MustParsePrefix("192.168.1.0/24"), netip.MustParsePrefix("fd12:3456::/64"),
	}
	for address, want := range map[string]bool{
		"10.203.77.9": false, "192.168.2.10": false, "fd99::9": false,
		"192.168.1.10": true, "fd12:3456::9": true, "203.0.113.9": true, "2001:db8::9": true,
	} {
		if at := isNear(netip.MustParseAddr(address), networks); at != want {
			t.Errorf("of %s it says %t", address, at)
		}
	}
	if way(t.Context(), "10.203.77.9") {
		t.Error("it has a way to an address of no network here")
	}
}

// TestReadsTheKeyThatSystemdPassed is the program with a file already open, and without.
func TestReadsTheKeyThatSystemdPassed(t *testing.T) {
	t.Parallel()

	if os.Getenv(names) != "" {
		tells(t)

		return
	}
	folder := t.TempDir()
	trial.Fill(t, folder, map[string]string{"other": "not this", "key": "the key"})
	other, key := open(t, filepath.Join(folder, "other")), open(t, filepath.Join(folder, "key"))
	for passes, want := range map[string]string{"other:opens": "the key\n", "other:else": "\n"} {
		again := exec.CommandContext(t.Context(), os.Args[0], "-test.run="+t.Name())
		again.Env = append(os.Environ(), names+"="+passes)
		again.ExtraFiles = []*os.File{other, key}
		said, err := again.Output()
		if err != nil || !strings.HasPrefix(string(said), want) {
			t.Errorf("with %s it reads %q: %v", passes, said, err)
		}
	}
}

// TestKnowsWhetherThereIsAWay is an address of this machine, and one that no card has.
func TestKnowsWhetherThereIsAWay(t *testing.T) {
	t.Parallel()

	if !way(t.Context(), "127.0.0.1") || way(t.Context(), "fe80::1") {
		t.Error("it does not know the ways of this machine")
	}
}

func open(t *testing.T, name string) *os.File {
	t.Helper()

	file, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := file.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})

	return file
}

// tells is the program that systemd starts: it prints the key that it got, unless the next
// program would get it too.
func tells(t *testing.T) {
	t.Helper()

	content := []byte(nil)
	file := passed(opens)
	if file != nil {
		held := exec.CommandContext(
			t.Context(),
			"readlink",
			fmt.Sprintf("/proc/self/fd/%d", file.Fd()),
		)
		if said, err := held.Output(); err == nil {
			t.Fatalf("another program gets %s", said)
		}
		read, err := io.ReadAll(file)
		if err != nil {
			t.Fatal(err)
		}
		content = read
	}
	if _, err := os.Stdout.Write(append(content, '\n')); err != nil {
		t.Fatal(err)
	}
}
