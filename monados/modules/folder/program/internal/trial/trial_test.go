// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each test is one story.
package trial_test

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const alone = "MONAD_TRIAL_ALONE"

// TestAKilledTestLeavesNoAgent is a test that ends by a signal that it cannot hear: its
// agent answers while it runs, and no more once it is gone.
func TestAKilledTestLeavesNoAgent(t *testing.T) {
	if os.Getenv(alone) != "" {
		trial.New(t)
		select {}
	}
	t.Parallel()

	folder := t.TempDir()
	//nolint:gosec // It is this test again, on its own.
	killed := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")
	killed.Env = append(os.Environ(), alone+"=yes", "TMPDIR="+folder)
	if err := killed.Start(); err != nil {
		t.Fatal(err)
	}
	expect(t, folder, 1)
	if err := killed.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := killed.Wait(); err == nil {
		t.Fatal("the test ended by itself")
	}
	expect(t, folder, 0)
}

func answers(t *testing.T, folder string) int {
	t.Helper()

	agents, err := filepath.Glob(filepath.Join(folder, "monad*", "agent"))
	if err != nil {
		t.Fatal(err)
	}
	heard := 0
	for _, agent := range agents {
		one, dialErr := (&net.Dialer{}).DialContext(t.Context(), "unix", agent)
		if dialErr == nil {
			heard++
			err = one.Close()
		}
		if err != nil {
			t.Fatal(err)
		}
	}

	return heard
}

// expect waits until as many agents as wanted answer under a folder.
func expect(t *testing.T, folder string, wanted int) {
	t.Helper()

	const tries, pause = 500, 10 * time.Millisecond

	heard := 0
	for range tries {
		if heard = answers(t, folder); heard == wanted {
			return
		}
		time.Sleep(pause)
	}
	t.Fatalf("after five seconds %d agents answer, not %d", heard, wanted)
}
