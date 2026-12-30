// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package mirror

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

const uuid = "6b1f0a2c:0d5c3f43:6d1b2a77:9e0c4d18"

const printed = `/dev/mapper/part-sda2:
     Array UUID : 6b1f0a2c:0d5c3f43:6d1b2a77:9e0c4d18
           Name : any:system
    Update Time : Sat Dec  6 21:47:24 2026
         Events : 57
   Device Role : Active device 1
   Array State : .A ('A' == active, '.' == missing, 'R' == replacing)
`

func TestReadTellsWhatACopyKnew(t *testing.T) {
	t.Parallel()

	read, readErr := Read(printed)
	want := &Copy{
		time.Date(2026, time.December, 6, 21, 47, 24, 0, time.UTC),
		uuid, ".A",
	}
	if readErr != nil || !reflect.DeepEqual(read, want) {
		t.Errorf("Read() = %+v, %v, want %+v", read, readErr, want)
	}
}

func TestReadRefusesWhatIsNoWholeCopy(t *testing.T) {
	t.Parallel()

	for name, told := range map[string]string{
		"nothing":               "",
		"a spare":               strings.Replace(printed, "Active device 1", "spare", 1),
		"a copy cut halfway":    printed + "Recovery Offset : 2048 sectors\n",
		"no word of the others": strings.Replace(printed, "Array State", "State", 1),
	} {
		read, readErr := Read(told)
		isKnown := told != ""
		if !errors.Is(readErr, ErrNotWhole) || isKnown != (read.Mirror == uuid) {
			t.Errorf("%s: Read() = %+v, %v", name, read, readErr)
		}
	}
	undated := strings.Replace(printed, "Time : Sat", "Time : Sax", 1)
	if read, readErr := Read(undated); readErr == nil || errors.Is(readErr, ErrNotWhole) {
		t.Errorf("Read() = %+v, %v", read, readErr)
	}
}

func TestReadTellsASpareFromACopyThatIsNotWhole(t *testing.T) {
	t.Parallel()

	for role, isSpare := range map[string]bool{
		"spare": true, "Journal": false, "Replacement device 1": false,
		"Active device 1\nRecovery Offset : 2048 sectors": false,
	} {
		_, readErr := Read(strings.Replace(printed, "Active device 1", role, 1))
		if errors.Is(readErr, ErrSpare) != isSpare {
			t.Errorf("%s: Read() = %v", role, readErr)
		}
	}
}

func TestACopyTellsHowManyDisksWorkedWithIt(t *testing.T) {
	t.Parallel()

	for state, want := range map[string]struct {
		disks   int
		isAlone bool
	}{
		".A": {1, true}, "A": {1, true}, "AA": {2, false}, "AR": {2, false}, "A.A": {2, false},
	} {
		read, readErr := Read(strings.Replace(printed, ".A (", state+" (", 1))
		if readErr != nil {
			t.Fatal(readErr)
		}
		if read.IsAlone() != want.isAlone || read.Lacks(want.disks) || !read.Lacks(want.disks-1) {
			t.Errorf("%s: %+v, want %d disks", state, read, want.disks)
		}
	}
}
