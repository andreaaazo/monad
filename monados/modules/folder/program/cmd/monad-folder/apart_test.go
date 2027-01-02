// SPDX-FileCopyrightText: 2027 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx // It is this program again.
package main

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

const isApart = "MONAD_FOLDER_APART"

// apart runs a test that sets what is of its whole process, as PATH, in a process of its own, beside
// the others. It says whether this is that process: the other one only waits for its end.
func apart(t *testing.T) bool {
	t.Helper()

	if os.Getenv(isApart) == t.Name() {
		return true
	}
	t.Parallel()

	parts := strings.Split(t.Name(), "/")
	for place, part := range parts {
		parts[place] = "^" + regexp.QuoteMeta(part) + "$"
	}
	again := exec.CommandContext(t.Context(), os.Args[0], "-test.v",
		"-test.run="+strings.Join(parts, "/"))
	again.Env = append(os.Environ(), isApart+"="+t.Name())
	said, err := again.CombinedOutput()
	if err != nil || !strings.Contains(string(said), "--- PASS: "+t.Name()+" (") {
		t.Errorf("in its own process: %v\n%s", err, said)
	}

	return false
}
