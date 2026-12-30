// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package browser

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTrialWhen(t *testing.T) {
	write := func(content string) string {
		path := filepath.Join(t.TempDir(), "page.html")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return "file://" + path
	}
	for _, wait := range []time.Duration{5, 15, 30, 60, 100, 200, 400} {
		for range 6 {
			given, cancel := context.WithCancel(t.Context())
			opened, err := Start(given, t.TempDir(), nil)
			if err != nil {
				t.Fatal(err)
			}
			if err = opened.Open(write("<p>a</p>"), 0); err != nil {
				t.Fatal(err)
			}
			began := time.Now()
			time.AfterFunc(wait*time.Millisecond, cancel)
			endless := opened.Open(write("<script>for (;;);</script>"), 0)
			took := time.Since(began)
			t.Logf("%3d ms, %5.1f | %v | %v | %v", wait, float64(took.Microseconds())/1000, endless, opened.Evaluate("0", nil), opened.Close())
			cancel()
		}
	}
}
