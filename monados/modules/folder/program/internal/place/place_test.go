// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,gocognit,gosec,maintidx // Names and fixtures are the specification.
package place_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

const mode = 0o640

// TestAFileIsWholeOrNotThere is the file, its mode, and no draft beside it.
func TestAFileIsWholeOrNotThere(t *testing.T) {
	t.Parallel()

	folder := t.TempDir()
	file := filepath.Join(folder, "file")
	for _, content := range []string{"one", "two"} {
		if err := place.Write(file, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
		written, err := os.ReadFile(file)
		if err != nil || string(written) != content {
			t.Fatalf("it holds %q: %v", written, err)
		}
	}
	if state, err := os.Stat(file); err != nil || state.Mode().Perm() != mode {
		t.Fatalf("its mode is %v: %v", state.Mode(), err)
	}

	taken := filepath.Join(folder, "taken")
	err := os.MkdirAll(filepath.Join(taken, "inside"), 0o700)
	if err != nil {
		t.Fatal(err)
	}
	if err = place.Write(taken, nil, mode); err == nil {
		t.Fatal("a folder gave way to a file")
	}
	left, err := filepath.Glob(filepath.Join(folder, place.Draft+"*"))
	if err != nil || len(left) > 0 {
		t.Fatalf("a draft is left: %v %v", left, err)
	}
}

// TestOneProgramAtATime is a second one, which waits for the first.
func TestOneProgramAtATime(t *testing.T) {
	t.Parallel()

	file := filepath.Join(t.TempDir(), "held")
	release, err := place.Hold(file)
	if err != nil {
		t.Fatal(err)
	}

	second := make(chan error)
	go func() {
		again, holdErr := place.Hold(file)
		if holdErr != nil {
			second <- holdErr

			return
		}
		second <- again()
	}()
	select {
	case early := <-second:
		t.Fatalf("two hold it at once: %v", early)
	case <-time.After(100 * time.Millisecond):
	}
	if err = release(); err != nil {
		t.Fatal(err)
	}
	if err = <-second; err != nil {
		t.Fatal(err)
	}
}
