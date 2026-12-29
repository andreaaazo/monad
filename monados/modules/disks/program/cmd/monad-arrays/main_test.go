// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaysWhichLegsStartTogether(t *testing.T) {
	t.Parallel()

	dir := t.TempDir() + "/"
	for name, content := range map[string][]byte{
		"one": superblock(0, 1), "other": superblock(1, 1), "blank": make([]byte, 4096),
		"marked": superblock(0, 9), "marred": superblock(1, 9),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for words, want := range map[string]string{
		"/one /other --":     "one\nother\n",
		"/other -- /one":     "other\none\n",
		"/one --":            "one\n",
		"/marked /marred --": "marked\nmarred\n",
		"/one /other":        "usage: ",
		"-- /one /other":     "no answer: ",
		"/one -- /blank":     "blank: it says no history",
		"/one -- /absent":    "absent: it does not read",
	} {
		var out strings.Builder
		err := run(strings.Fields(strings.ReplaceAll(words, "/", dir)), &out)
		got := out.String()
		if err != nil {
			got += err.Error()
		}
		if got = strings.ReplaceAll(got, dir, ""); !strings.HasPrefix(got, want) || want == "" {
			t.Errorf("%s: %q, want %q", words, got, want)
		}
	}
}

func superblock(number, features uint32) []byte {
	content := make([]byte, 4096)
	sum := uint32(0)
	for at, value := range map[int]uint32{
		0: 0xa92b4efc, 4: 1, 8: features, 72: 1, 92: 2, 160: number, 200: 5, 220: 2, 256: 1 << 16,
	} {
		binary.LittleEndian.PutUint32(content[at:], value)
		sum += value
	}
	binary.LittleEndian.PutUint32(content[216:], sum)

	return content
}
