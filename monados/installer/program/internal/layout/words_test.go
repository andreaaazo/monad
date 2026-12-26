// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package layout

import (
	"strings"
	"testing"
)

const (
	lonelyWords = `Disk 1: Model, 931 GiB, ssd, disk-0
  the system and the fast data

Room for the fast data, such as services: 863 GiB

If this disk dies, everything on it is lost: keep a copy of the data elsewhere.`

	threeWords = `Disk 1: Model, 931 GiB, nvme, disk-0
  the system and the fast data
Disk 2: Model, 3726 GiB, hdd, disk-1
  a copy of the system and of the fast data, and archives
Disk 3: Model, 3726 GiB, hdd, disk-2
  a spare for the system, and archives

Room for the fast data, such as services: 863 GiB
Its reads come from the nvme; each write waits for the hdd too.
Room for the archives: 2794 GiB
Not used: 863 GiB of disk 3, as no other disk has the room for its copy

If one disk dies, any of them, nothing is lost and the server goes on. After a restart
the data of that disk stay closed until you replace it.
A spare takes its place for the system by itself, in some minutes.
If a second one dies before you replace it, these are lost:
  the fast data, if they are disks 1 and 2
  the archives, if they are disks 2 and 3
Two copies are no backup: a mistake, a theft or a fire takes both. Keep one elsewhere.`
)

func TestWordsSayWhatIsKeptAndWhatIsLost(t *testing.T) {
	t.Parallel()

	for want, written := range map[string][]string{
		lonelyWords: {"ssd 1000204886016"},
		threeWords:  {"nvme 1000204886016", "hdd 4000787030016", "hdd 4000787030016"},
	} {
		disks := chosen(t, written...)
		if told := For(disks).Words(disks); told != want {
			t.Errorf("Words() =\n%s\nwant\n%s", told, want)
		}
	}
}

func TestWordsCountTheRoomAndTheDeathsOfOtherSets(t *testing.T) {
	t.Parallel()

	for written, want := range map[string][]string{
		"ssd 1000204886016,nvme 1000204886016": {
			"863 GiB\nIts reads come from the nvme; each write waits for the ssd too.\n\nIf",
			"until you replace it.\nIf a second",
			"lost:\n  the system and the fast data, if they are disks 1 and 2\nTwo",
		},
		"nvme 1000204886016,ssd 960197124096,hdd 8001563222016": {
			"waits for the ssd too.\nGiven up: 37 GiB of fast data, so that no write waits for a",
		},
		"nvme 1000204886016,ssd 1000137777152,hdd 4000787030016": {
			"waits for the ssd too.\nGiven up: 64 MiB of fast data, so that no write waits for a",
		},
		"nvme 1000204886016,ssd 1000138825728,hdd 4000787030016": {
			"waits for the ssd too.\nNot used",
		},
		"nvme 1000204886016,ssd 1000204886016,hdd 4000787030016": {
			"disk-1\n  a copy of the system and of the fast data\nDisk 3",
			"ssd too.\nNot used: 3658 GiB of disk 3, as it waits for another disk\n",
		},
		"nvme 1000204886016,ssd 1001211518976,hdd 4000787030016,hdd 4000787030016": {
			"Not used: 1 GiB of disk 2, as it is too little beside the archives\n",
		},
		"nvme 1000204886016,nvme 2000398934016,hdd 4000787030016,hdd 8001563222016," +
			"hdd 16000900661248": {
			"disk-2\n  a spare for the system, and archives\n",
			"services: 863 GiB\nRoom for the archives: 11042 GiB\nNot used: 931 GiB of disk 2, as",
			"until you replace it.\nA spare takes",
			"lost:\n  the fast data, if they are disks 1 and 2\n" +
				"  the archives, if they are two of disks 3, 4 and 5\nTwo",
		},
		"ssd 1000204886016,ssd 1000204886016,ssd 1000204886016": {
			"services: 1295 GiB\n\nIf",
			"until you replace it.\nIf a second",
			"lost:\n  the fast data, if they are two of disks 1, 2 and 3\nTwo",
		},
	} {
		disks := chosen(t, strings.Split(written, ",")...)
		told := For(disks).Words(disks)
		for _, part := range want {
			if !strings.Contains(told, part) {
				t.Errorf("%s: Words() does not say %q:\n%s", written, part, told)
			}
		}
	}
}
