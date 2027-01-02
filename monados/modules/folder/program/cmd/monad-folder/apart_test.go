// SPDX-FileCopyrightText: 2027 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx // It is this program again, and the ends are its specification.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

const (
	isApart  = "MONAD_FOLDER_APART"
	howEnded = "MONAD_FOLDER_ENDED"
)

var errApart = errors.New("it did not pass in a process of its own")

// TestOnlyAPassApartIsGreen is each end of a test in a process of its own, and one that is not
// there.
//
//nolint:paralleltest,tparallel // The one that starts another is that process.
func TestOnlyAPassApartIsGreen(t *testing.T) {
	switch os.Getenv(howEnded) {
	case "fails":
		t.Fatal("as it is told")
	case "skips":
		t.Skip("as it is told")
	case "starts another":
		t.Run("another", func(t *testing.T) { apart(t) })
	case "passes":
	default:
		t.Parallel()
		for ended, isGreen := range map[string]bool{
			"fails": false, "passes": true, "skips": false, "starts another": false,
		} {
			err := passes(t.Context(), t.Name(), howEnded+"="+ended)
			if (err == nil) != isGreen {
				t.Errorf("one that %s: %v", ended, err)
			}
		}
		if err := passes(t.Context(), t.Name()+"Gone"); err == nil {
			t.Error("one that is not there is green")
		}
	}
}

// apart runs a test that sets what is of its whole process, as PATH, in a process of its own,
// beside the others. It says whether this is that process: the other one only waits for its end.
func apart(t *testing.T) bool {
	t.Helper()

	switch name := os.Getenv(isApart); name {
	case t.Name():
		return true
	case "":
		t.Parallel()
		if err := passes(t.Context(), t.Name()); err != nil {
			t.Error(err)
		}
	default:
		t.Fatalf("the process of %s would start another", name)
	}

	return false
}

// passes runs one test in a process of its own, and is why it did not pass there.
func passes(ctx context.Context, name string, environment ...string) error {
	parts := strings.Split(name, "/")
	for place, part := range parts {
		parts[place] = "^" + regexp.QuoteMeta(part) + "$"
	}
	again := exec.CommandContext(ctx, os.Args[0], "-test.v",
		"-test.run="+strings.Join(parts, "/"),
		"-test.timeout="+flag.Lookup("test.timeout").Value.String())
	again.Env = append(append(os.Environ(), isApart+"="+name), environment...)
	said, err := again.CombinedOutput()
	if err == nil && !strings.Contains(string(said), "--- PASS: "+name+" (") {
		err = errApart
	}
	if err != nil {
		return fmt.Errorf("%s: %w\n%s", name, err, said)
	}

	return nil
}
