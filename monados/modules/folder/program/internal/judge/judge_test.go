// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx // Names and fixtures are the specification.
package judge_test

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/judge"
)

// TestAsksNixForEachMachine is each word that Nix gets, as a literal.
func TestAsksNixForEachMachine(t *testing.T) {
	t.Parallel()

	nix, said := stand(t, `case "$*" in *attrNames*) echo '["bed","desk"]' ;; `+
		`*.bed.*) echo /nix/store/1-bed ;; *) echo /nix/store/2-desk ;; esac`)
	made, err := nix.Makes(t.Context(), "/some/copy")
	want := map[string]string{"bed": "/nix/store/1-bed", "desk": "/nix/store/2-desk"}
	if err != nil || !maps.Equal(made, want) {
		t.Fatalf("the machines are %v, not %v: %v", made, want, err)
	}
	const always = "--extra-experimental-features nix-command flakes eval --read-only " +
		"--no-write-lock-file --no-eval-cache "
	system := ".config.system.build.toplevel.outPath\n"
	words := always + "--json path:/some/copy#nixosConfigurations --apply builtins.attrNames\n" +
		always + "--raw path:/some/copy#nixosConfigurations.bed" + system +
		always + "--raw path:/some/copy#nixosConfigurations.desk" + system
	if typed := said(); typed != words {
		t.Fatalf("Nix was asked\n%s\nnot\n%s", typed, words)
	}
}

// TestTellsAFaultFromTheNetwork is why there is no verdict, or a bad one.
func TestTellsAFaultFromTheNetwork(t *testing.T) {
	t.Parallel()

	for script, want := range map[string]struct {
		kind error
		text string
	}{
		`echo "error: a trace
       error: attribute 'x' missing" >&2; exit 1`: {
			judge.ErrMachine, "the folder does not evaluate: error: attribute 'x' missing",
		},
		`case "$*" in *attrNames*) echo '["bed"]' ;; *) echo "error: no disk" >&2; exit 1; esac`: {
			judge.ErrMachine, "bed does not evaluate: error: no disk",
		},
		`echo "error: unable to download 'https://x': Could not resolve host: x (6)" >&2; exit 1`: {
			judge.ErrFetch, "the folder cannot be judged without a network",
		},
	} {
		nix, _ := stand(t, script)
		_, err := nix.Makes(t.Context(), "/x")
		if !errors.Is(err, want.kind) || err.Error() != want.text {
			t.Errorf("%s: %v", script, err)
		}
	}
	missing := &judge.Judge{Nix: filepath.Join(t.TempDir(), "nix")}
	if _, err := missing.Makes(t.Context(), "/x"); err == nil || errors.Is(err, judge.ErrMachine) {
		t.Errorf("without Nix: %v", err)
	}
}

// TestKeepsTheSystemOfTheProfile is the end of the links of a switch.
func TestKeepsTheSystemOfTheProfile(t *testing.T) {
	t.Parallel()

	folder := t.TempDir()
	system := filepath.Join(folder, "1-system")
	profile := filepath.Join(folder, "system")
	err := errors.Join(os.Mkdir(system, 0o700), os.Symlink("1-system", profile+"-7-link"),
		os.Symlink("system-7-link", profile))
	if err != nil {
		t.Fatal(err)
	}
	end, err := filepath.EvalSymlinks(system)
	if err != nil {
		t.Fatal(err)
	}
	if kept, keptErr := (&judge.Judge{Kept: profile}).Keeps(); keptErr != nil || kept != end {
		t.Fatalf("it keeps %s, not %s: %v", kept, end, keptErr)
	}
	if _, err = (&judge.Judge{Kept: folder + "/none"}).Keeps(); err == nil {
		t.Fatal("a machine that keeps no system says nothing")
	}
}

// stand is a judge whose Nix is a script, and the words that it got.
func stand(t *testing.T, script string) (nix *judge.Judge, said func() string) {
	t.Helper()

	folder := t.TempDir()
	file, log := filepath.Join(folder, "nix"), filepath.Join(folder, "log")
	script = "#!/bin/sh\necho \"$*\" >>" + log + "\n" + script + "\n"
	if err := os.WriteFile(file, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}

	return &judge.Judge{Home: folder, Nix: file}, func() string {
		said, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}

		return strings.TrimLeft(string(said), "\n")
	}
}
