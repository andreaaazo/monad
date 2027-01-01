// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names and fixtures are the executable specification.
package main

import "testing"

func TestEachDiskOfTheQuestionsSaysWhatItHolds(t *testing.T) {
	t.Parallel()

	disks := facts().Disks
	for position, want := range []string{`ext4 "PHOTOS"`, "nothing recognized", "locked files"} {
		if told := disks[position].Holding("it"); told != "it\n     holds now: "+want {
			t.Errorf("the disk %d says %q, want %q", position, told, want)
		}
	}
}
