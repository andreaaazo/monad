// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx,paralleltest,wrapcheck // Nix is found by PATH, which is of the process.
package data_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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
