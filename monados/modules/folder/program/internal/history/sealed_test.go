// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Names and fixtures are the specification.
package history_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const mebi = 1 << 20

// TestAPackTakesLittleRoom is a small file that opens to 300 MiB, which Git may not take, and
// the words that bound it.
func TestAPackTakesLittleRoom(t *testing.T) {
	device := trial.New(t)
	kept := device.History(t, "desk", "git")
	zeros, pack := filepath.Join(device.State, "zeros"), filepath.Join(device.State, "pack")
	if err := os.WriteFile(zeros, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(zeros, 300*mebi); err != nil {
		t.Fatal(err)
	}
	device.Git("update-ref", "refs/monad/packed", device.Git("hash-object", "-w", zeros))
	device.Git("bundle", "create", "--quiet", pack, "refs/monad/packed")

	room := history.Room{Memory: 128 * mebi, Time: 3 * time.Second}
	_, err := kept.Unpack(t.Context(), "lap", device.Key, pack, room)
	if err == nil || !strings.Contains(err.Error(), "Out of memory") {
		t.Errorf("a large file ends with %v", err)
	}

	stand := trial.Stand(t, "prlimit", "../trial/testdata/stand", "echo \"$*\" >&2\nexit 1\n")
	t.Setenv("PATH", filepath.Dir(stand)+":"+os.Getenv("PATH"))
	_, err = device.History(t, "desk", "git").Unpack(t.Context(), "lap", device.Key, pack, room)
	if err == nil || !strings.Contains(err.Error(),
		"--as=134217728 --cpu=3 -- git -c core.autocrlf=false ") {
		t.Errorf("Git is bound by %v", err)
	}
}

// TestEachGitPacksInOneThread is what seals the folder for a server, where each processor of a
// large PC
// would take memory of its own.
func TestEachGitPacksInOneThread(t *testing.T) {
	device := trial.New(t)
	kept := device.History(t, "desk", "git")
	stand := trial.Stand(t, "git", "../trial/testdata/stand", "echo \"$*\" >&2\nexit 1\n")
	t.Setenv("PATH", filepath.Dir(stand)+":"+os.Getenv("PATH"))
	err := kept.Pack(t.Context(), "a change", filepath.Join(device.State, "pack"))
	if err == nil || !strings.Contains(err.Error(),
		" -c pack.threads=1 -c pack.windowMemory=1g ") {
		t.Errorf("Git packs by %v", err)
	}
}

// TestAPackHoldsNoLargeObject is one that a known device signs, small as it is sealed: what it
// opens to would fill the memory at each look, so nothing of it enters the history.
func TestAPackHoldsNoLargeObject(t *testing.T) {
	t.Parallel()

	device := trial.New(t)
	lap, pack := device.History(t, "lap", "git"), filepath.Join(device.State, "pack")
	device.Write("zeros", strings.Repeat("0", mebi))
	device.Git("add", "zeros")
	change := device.Git("commit-tree", "-m", "zeros", device.Git("write-tree"))
	if err := lap.Pack(t.Context(), change, pack); err != nil {
		t.Fatal(err)
	}

	desk := trial.New(t)
	kept := desk.History(t, "desk", "git")
	room := history.Room{Largest: mebi - 1, Memory: 256 * mebi, Time: time.Minute}
	if _, err := kept.Unpack(t.Context(), "lap", device.Key, pack, room); !errors.Is(
		err, history.ErrLarge,
	) {
		t.Errorf("past its limit an object ends with %v", err)
	}
	if has, err := kept.Has(t.Context(), change); err != nil || has {
		t.Errorf("the history has it: %v, %v", has, err)
	}
	room.Largest = mebi
	if _, err := kept.Unpack(t.Context(), "lap", device.Key, pack, room); err != nil {
		t.Errorf("within its limit it ends with %v", err)
	}
}
