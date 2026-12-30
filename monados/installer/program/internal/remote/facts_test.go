// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names and fixtures are the executable specification.
package remote

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"testing/fstest"
)

func TestTheMachineIsReadAsItIs(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	copyErr := os.CopyFS(root, fstest.MapFS{
		"proc/mounts": {
			Data: []byte("/dev/loop1 /snap/a a\n/dev/vda1 / ext4 rw\ntmpfs /run a\n"),
		},
		"proc/uptime": {Data: []byte("93784.10 1.00\n")},
	})
	if copyErr != nil {
		t.Fatal(copyErr)
	}
	shell := exec.CommandContext(t.Context(), "sh")
	shell.Stdin = strings.NewReader(strings.ReplaceAll(readFacts, "/proc/", root+"/proc/"))
	printed, runErr := shell.Output()
	want := strings.TrimPrefix(good, "name=web-1")
	if !strings.HasSuffix(string(printed), want) || runErr != nil {
		t.Errorf("it reads %q, %v, want %q", printed, runErr, want)
	}
	if told := parseFacts("").told(address); !strings.HasSuffix(told, "\n  name     ") {
		t.Errorf("a machine that says nothing is told as %q", told)
	}
}
