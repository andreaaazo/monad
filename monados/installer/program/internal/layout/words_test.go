// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package layout

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

const (
	lonelyWords = `Disk 1: Model, 1.0 TB, SSD, disk-0
  the system and the fast data

Room for the fast data, such as services: 927 GB

If this disk dies, everything on it is lost: keep a copy of the data elsewhere.

The format takes about 40 minutes.`

	threeWords = `Disk 1: Model, 1.0 TB, NVMe SSD, disk-0
  the system and the fast data
Disk 2: Model, 4.0 TB, hard disk, disk-1
  a copy of the system and of the fast data, and archives
Disk 3: Model, 4.0 TB, hard disk, disk-2
  a spare for the system, and archives

Room for the fast data, such as services: 927 GB
They are read at the speed of the NVMe SSD, and saved at that of the hard disk.
Room for the archives, such as photos and films: 3.0 TB
Not used: 927 GB of disk 3, as no other disk has the room for its copy

If one disk dies, any of them, nothing is lost and the server goes on. After a restart
the data of that disk stay closed until you replace it.
A spare takes its place for the system by itself, in some minutes.
If a second one dies before you replace it, these are lost:
  the fast data, if they are disks 1 and 2
  the archives, if they are disks 2 and 3
Two copies are no backup: a mistake, a theft or a fire takes both. Keep one elsewhere.

The format takes about 3 hours. Then the server fills the copy by itself,
for about 3 hours: until it ends, a disk that dies can take data with it.`

	fastChoice = `: the fast data are saved at the speed of the SSD
     Room for the fast data, such as services: 887 GB
     Room for the archives, such as photos and films: 40 GB
     Not used: 7.8 TB`

	roomyChoice = `: the fast data are saved at the speed of the hard disk
     Room for the fast data, such as services: 927 GB
     Room for the archives, such as photos and films: 887 GB
     Not used: 6.1 TB`
)

func TestChoicesSayWhatEachWayGives(t *testing.T) {
	t.Parallel()

	told := Choices(Ways(chosen(t, "nvme 1000204886016", "ssd 960197124096", "hdd 8001563222016")))
	want := []string{"Fast" + fastChoice, "More room, recommended" + roomyChoice}
	if !slices.Equal(told, want) {
		t.Errorf("Choices() = %q, want %q", told, want)
	}

	const nearHalf = 1927191478784
	for size, want := range map[int]string{
		nearHalf: "Fast, recommended", 1927192527360: "More room, recommended",
	} {
		choices := beside(t, size)
		if !slices.ContainsFunc(choices, func(choice string) bool {
			return strings.HasPrefix(choice, want+": ")
		}) || strings.Count(strings.Join(choices, ""), "recommended") != 1 {
			t.Errorf("beside %d bytes, Choices() = %q, want %s", size, choices, want)
		}
	}
	if first := beside(t, nearHalf)[0]; !strings.Contains(first, archivesRoom+"none\n") {
		t.Errorf("Choices() = %q, want it to say that no archives fit", first)
	}
}

func TestWordsSayWhatIsKeptAndWhatIsLost(t *testing.T) {
	t.Parallel()

	for want, written := range map[string][]string{
		lonelyWords: {"ssd 1000204886016"},
		threeWords:  {"nvme 1000204886016", "hdd 4000787030016", "hdd 4000787030016"},
	} {
		disks := chosen(t, written...)
		if told := Ways(disks)[0].Words(disks); told != want {
			t.Errorf("Words() =\n%s\nwant\n%s", told, want)
		}
	}
}

func TestWordsCountTheRoomAndTheDeathsOfOtherSets(t *testing.T) {
	t.Parallel()

	for written, want := range map[string][]string{
		"ssd 1000204886016,nvme 1000204886016": {
			"927 GB\nThey are read at the speed of the NVMe SSD," +
				" and saved at that of the SSD.\n\nIf",
			"until you replace it.\nIf a second",
			"lost:\n  the system and the fast data, if they are disks 1 and 2\nTwo",
		},
		"nvme 1000204886016,ssd 960197124096,hdd 8001563222016": {
			"at that of the SSD.\nGiven up: 40 GB of fast data, so that no save waits for a",
		},
		"nvme 1000204886016,ssd 1000137777152,hdd 4000787030016": {
			"at that of the SSD.\nGiven up: 67 MB of fast data, so that no save waits for a",
		},
		"nvme 1000204886016,ssd 1000138825728,hdd 4000787030016": {
			"at that of the SSD.\nNot used",
		},
		"nvme 1000204886016,ssd 1000204886016,hdd 4000787030016": {
			"disk-1\n  a copy of the system and of the fast data\nDisk 3",
			"SSD.\nNot used: 3.9 TB of disk 3, as it waits for another disk\n",
		},
		"nvme 1000204886016,ssd 1001211518976,hdd 4000787030016,hdd 4000787030016": {
			"Not used: 1 GB of disk 2, as it is too little beside the archives\n",
		},
		"nvme 1000204886016,nvme 2000398934016,hdd 4000787030016,hdd 8001563222016," +
			"hdd 16000900661248": {
			"disk-2\n  a spare for the system, and archives\n",
			"services: 927 GB\n" + archivesRoom + "11.8 TB\nNot used: 1.0 TB of disk 2, as",
			"until you replace it.\nA spare takes",
			"lost:\n  the fast data, if they are disks 1 and 2\n" +
				"  the archives, if they are two of disks 3, 4 and 5\nTwo",
		},
		"ssd 1000204886016,ssd 1000204886016,ssd 1000204886016": {
			"services: 1.3 TB\n\nIf",
			"until you replace it.\nIf a second",
			"lost:\n  the fast data, if they are two of disks 1, 2 and 3\nTwo",
		},
	} {
		disks := chosen(t, strings.Split(written, ",")...)
		told := Ways(disks)[0].Words(disks)
		for _, part := range want {
			if !strings.Contains(told, part) {
				t.Errorf("%s: Words() does not say %q:\n%s", written, part, told)
			}
		}
	}
}

func beside(t *testing.T, size int) []string {
	t.Helper()

	return Choices(Ways(chosen(
		t, "nvme 1000204886016", "ssd 1000204886016", fmt.Sprint("hdd ", size),
	)))
}
