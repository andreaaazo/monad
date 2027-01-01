// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx,paralleltest,wrapcheck // Nix is found by PATH, which is of the process.
package data_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/data"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const programs = "PATH"

// TestReadsWhatTheLockHolds is the true Nix on a folder that names no other place.
func TestReadsWhatTheLockHolds(t *testing.T) {
	unread, err := reads(t, `outputs = _: { lib.secrets.plan.a.owner.file = "b"; };`)
	if err != nil || unread["a"] == nil || unread["a"].Owner.File != "b" {
		t.Fatalf("it says %v: %v", unread, err)
	}
}

// TestReadsNoPlaceThatTheLockLacks is the same on one that names another place.
func TestReadsNoPlaceThatTheLockLacks(t *testing.T) {
	unread, err := reads(t, `inputs.seen = { url = "path:`+t.TempDir()+`"; flake = false; };
  outputs = { seen, ... }: { lib.secrets.plan.a.owner.file = "${seen}"; };`)
	if err == nil || !strings.Contains(err.Error(), "requires lock file changes") {
		t.Fatalf("it says %v: %v", unread, err)
	}
}

// TestReadsAFileAsAMachineDoes is the true Nix on data of each form that a machine takes: with
// what it imports, longer than a word of a command may be, and beside a flake.nix that says
// nothing.
func TestReadsAFileAsAMachineDoes(t *testing.T) {
	long := strings.Repeat("a", 300_000)
	said, err := says(t, map[string]string{
		"flake.nix":             "this is no Nix",
		"people/alice/keys.nix": `{ lap = "ssh A"; }`,
		"people/alice/person.nix": `{
			pure = !(builtins ? currentTime);
			sshKeys = import ./keys.nix;
		}`,
		"people/bob/person.nix": `{ name = "` + long + `"; }`,
		"hosts/bed/host.nix":    `{ role.server.disks = _: 1; user = "alice"; }`,
		"hosts/bed/more.nix":    "neither is this",
	})
	if err != nil || len(said.Unread) > 0 {
		t.Fatalf("it does not read: %v, %v", said, err)
	}
	alice, bob, bed := said.People["alice"], said.People["bob"], said.Hosts["bed"]
	if alice.Whole["pure"] != any(true) || alice.Keys["lap"] != "ssh A" {
		t.Errorf("alice says %+v", alice)
	}
	if bob.Whole["name"] != long || len(bed.Role) != 1 || bed.Role["server"] == nil ||
		bed.User != "alice" {
		t.Errorf("bob says %.200v, and bed %+v", bob, bed)
	}
	if len(said.People)+len(said.Hosts) != 3 {
		t.Errorf("it reads %d and %d files", len(said.People), len(said.Hosts))
	}
}

// TestSaysWhichFileDoesNotRead is one that looks out of the folder, one that builds, and one
// that is no Nix: the others read all the same.
func TestSaysWhichFileDoesNotRead(t *testing.T) {
	said, err := says(t, map[string]string{
		"people/alice/person.nix": `{ sshKeys.lap = "ssh A"; }`,
		"people/away/person.nix":  `import /etc/hostname`,
		"people/built/person.nix": `{
			a = import (derivation { name = "a"; system = "a"; builder = "a"; });
		}`,
		"people/torn/person.nix": `{`,
		"people/list/person.nix": `[ ]`,
		"people/odd/person.nix":  `{ sshKeys.a = 5; }`,
		"hosts/asks/host.nix":    `{ lib, ... }: { user = "alice"; }`,
		"hosts/odd/host.nix":     `{ role.server = { }; user = 5; }`,
	})
	if err != nil || said.People["alice"] == nil || said.People["alice"].Keys["lap"] != "ssh A" {
		t.Fatalf("alice says %v: %v", said, err)
	}
	for name, why := range map[string]string{
		"away": "forbidden in pure evaluation mode", "built": "", "torn": "syntax error",
		"list": "it is no set of data", "odd": "cannot unmarshal number",
	} {
		failed := said.Unread["people/"+name+"/person.nix"]
		if failed == nil || !strings.Contains(failed.Error(), why) {
			t.Errorf("%s: %v", name, failed)
		}
	}
	for _, name := range []string{"asks", "odd"} {
		if said.Unread["hosts/"+name+"/host.nix"] == nil || said.Hosts[name] != nil {
			t.Errorf("the machine %s reads: %+v", name, said.Hosts[name])
		}
	}
}

// TestWaitsForNoFileThatNeverEnds is the true Nix on persons that it would read for hours,
// before and after an honest one: who reads the others has them all the same.
func TestWaitsForNoFileThatNeverEnds(t *testing.T) {
	t.Parallel()

	folder, nix := t.TempDir(), &data.Nix{
		Home: t.TempDir(), Name: trial.Nix(t), Wait: 16 * time.Second,
	}
	files := map[string]string{"people/alice/person.nix": `{ sshKeys.lap = "ssh A"; }`}
	for _, name := range []string{"aa", "ab", "ac", "ad", "zz"} {
		files["people/"+name+"/person.nix"] = `let
			all = builtins.genList (x: x) 10000;
			sum = n: if n == 0 then 0 else builtins.foldl' (a: _: a + sum (n - 1)) 0 all;
		in { a = sum 6; }`
	}
	trial.Fill(t, folder, files)
	said, err := nix.Read(t.Context(), folder)
	if err != nil || said.People["alice"] == nil || len(said.Unread) != len(files)-1 ||
		!errors.Is(said.Unread["people/zz/person.nix"], data.ErrSlow) {
		t.Fatalf("it says %+v: %v", said, err)
	}
}

// TestWritesWhatItReads is a person with more to say than a word of a command holds.
func TestWritesWhatItReads(t *testing.T) {
	t.Setenv(programs, filepath.Dir(trial.Nix(t))+":"+os.Getenv(programs))

	folder := t.TempDir()
	lib := filepath.Join(folder, "lib.nix")
	err := os.WriteFile(lib, []byte("{ generators.toPretty = _: builtins.toJSON; }"), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("a", 300_000)
	written, err := (&data.Nix{Home: folder, Lib: lib}).Write(
		t.Context(),
		map[string]string{"a": long},
	)
	if err != nil || string(written) != `{"a":"`+long+`"}`+"\n" {
		t.Fatalf("it writes %.200s: %v", written, err)
	}
}

func says(t *testing.T, files map[string]string) (*data.Said, error) {
	t.Helper()
	t.Setenv(programs, filepath.Dir(trial.Nix(t))+":"+os.Getenv(programs))

	folder := t.TempDir()
	trial.Fill(t, folder, files)

	return (&data.Nix{Home: t.TempDir()}).Read(t.Context(), folder)
}

func reads(t *testing.T, flake string) (map[string]*data.Change, error) {
	t.Helper()
	t.Setenv(programs, filepath.Dir(trial.Nix(t))+":"+os.Getenv(programs))

	folder := t.TempDir()
	err := os.WriteFile(filepath.Join(folder, "flake.nix"), []byte("{ "+flake+" }"), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	return (&data.Nix{Home: t.TempDir()}).Unread(t.Context(), folder)
}
