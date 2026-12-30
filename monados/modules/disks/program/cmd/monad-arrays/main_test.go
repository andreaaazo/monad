// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	asked = "MONAD_ARRAYS_ASKED"
	both  = 1 << 16
)

func TestSaysWhichLegsStartTogether(t *testing.T) {
	t.Parallel()

	dir := t.TempDir() + "/"
	for name, content := range map[string][]byte{
		"one": superblock(0, 1, both), "other": superblock(1, 1, both),
		"marked": superblock(0, 9, both), "marred": superblock(1, 9, both),
		"left": superblock(0, 1, 0xffff0000), "right": superblock(1, 1, 0x0001ffff),
		"torn": superblock(1, 9, 0x0001ffff), "blank": make([]byte, 4096),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for words, test := range map[string]struct {
		want string
		code int
	}{
		"/one /other --":          {"one\nother\n", 0},
		"/other -- /one":          {"other\none\n", 0},
		"/one --":                 {"one\n", 0},
		"/marked /marred --":      {"marked\nmarred\n", 0},
		"/left -- /right":         {"left\n", 0},
		"/one /other":             {"usage: ", 1},
		"-- /one /other":          {"no answer: ", 65},
		"/one -- /blank":          {"blank: it says no history", 1},
		"/one -- /absent":         {"absent: it does not read", 1},
		"--newest /one /other":    {"one\nother\n", 0},
		"--newest /one /right":    {"right\n", 0},
		"--newest /left /right":   {"no answer: it stays out: it may hold writes", 65},
		"--newest /one /torn":     {"no answer: it stays out: no disk in use is a whole", 65},
		"--newest /one /blank":    {"blank: it says no history: it stays out: its superblock", 1},
		"--newest /one /absent":   {"absent: it does not read", 1},
		"--newest /one -- /other": {"--: it does not read", 1},
		"--newest":                {"usage: ", 1},
	} {
		var out strings.Builder
		code, err := 0, run(strings.Fields(strings.ReplaceAll(words, "/", dir)), &out)
		got := out.String()
		if err != nil {
			got, code = got+err.Error(), exitCode(err)
		}
		if got = strings.ReplaceAll(got, dir, ""); !strings.HasPrefix(got, test.want) ||
			code != test.code {
			t.Errorf("%s: %q, %d, want %q, %d", words, got, code, test.want, test.code)
		}
	}
}

func TestTheExitTellsADoubtFromAFault(t *testing.T) {
	t.Parallel()

	if words := os.Getenv(asked); words != "" {
		os.Args = append(os.Args[:1], strings.Fields(words)...)
		main()

		return
	}

	left, right := t.TempDir()+"/left", t.TempDir()+"/right"
	for name, content := range map[string][]byte{
		left: superblock(0, 1, 0xffff0000), right: superblock(1, 1, 0x0001ffff),
	} {
		if err := os.WriteFile(name, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for words, want := range map[string]int{
		newest + " " + left: 0, newest + " " + left + " " + right: exitDoubt, left: exitFailure,
	} {
		//nolint:gosec // It is this test again, with the words of its own table.
		again := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")
		again.Env = append(os.Environ(), asked+"="+words)
		said, err := again.CombinedOutput()
		if code := again.ProcessState.ExitCode(); code != want {
			t.Errorf("%s: exit %d, want %d: %v, after %q", words, code, want, err, said)
		}
	}
}

func superblock(number, features, places uint32) []byte {
	content := make([]byte, 4096)
	sum := uint64(0)
	for at, value := range map[int]uint32{
		0: 0xa92b4efc, 4: 1, 8: features, 72: 1, 92: 2, 160: number, 200: 5, 220: 2, 256: places,
	} {
		binary.LittleEndian.PutUint32(content[at:], value)
		sum += uint64(value)
	}
	binary.LittleEndian.PutUint32(content[216:], uint32(sum)+uint32(sum>>32))

	return content
}
