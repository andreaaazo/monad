// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package browser

import (
	"context"
	"testing"
	"time"
)

func TestTrialCommands(t *testing.T) {
	for name, command := range map[string]func(*Browser) error{
		"Evaluate": func(opened *Browser) error { return opened.Evaluate("new Promise(() => {})", nil) },
		"Print":    func(opened *Browser) error { return opened.Print() },
		"Capture":  func(opened *Browser) error { _, err := opened.Capture(); return err },
	} {
		for _, wait := range []time.Duration{0, time.Millisecond, 5 * time.Millisecond} {
			limited, cancel := context.WithTimeout(t.Context(), 1500*time.Millisecond)
			opened, err := Start(limited, t.TempDir(), nil)
			if err != nil {
				t.Fatal(err)
			}
			if err = opened.Open("about:blank", 0); err != nil {
				t.Fatal(err)
			}
			opened.tab = context.WithoutCancel(opened.tab)
			passed, _ := limited.Deadline()
			time.Sleep(time.Until(passed) - wait)
			for err = nil; err == nil; {
				err = command(opened)
			}
			t.Logf("%-8s %v before the limit: %v", name, wait, err)
			_ = opened.Close()
			cancel()
		}
	}
}
