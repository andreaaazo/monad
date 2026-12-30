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
		"6b1f0a2c:0d5c3f43:6d1b2a77:9e0c4d18", ".A", 57, 1,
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
		if read, readErr := Read(told); !errors.Is(readErr, ErrNotWhole) {
			t.Errorf("%s: Read() = %+v, %v", name, read, readErr)
		}
	}
	for _, field := range []string{"Update Time : Sat", "Events : 57", "Active device 1"} {
		told := strings.Replace(printed, field, field[:len(field)-1]+"x", 1)
		if read, readErr := Read(told); readErr == nil || errors.Is(readErr, ErrNotWhole) {
			t.Errorf("%s: Read() = %+v, %v", field, read, readErr)
		}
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

func TestNewestIsSureOnlyWhenNoOtherWorkedAlone(t *testing.T) {
	t.Parallel()

	for name, trial := range map[string]struct {
		found  string
		opened string
		isSure bool
	}{
		"both to the end":                    {"0 AA 9, 1 AA 9", "0 1", true},
		"cut between their two writes":       {"0 AA 9, 1 AA 10", "0 1", true},
		"a mirror being replaced":            {"0 AR 9, 1 AA 9", "0 1", true},
		"one alone here":                     {"1 .A 9", "0", true},
		"one died, and the other went on":    {"0 AA 9, 1 .A 40", "1", true},
		"two writes behind":                  {"0 AA 9, 1 AA 11", "1", true},
		"the same, by one write":             {"0 AA 9, 1 .A 10", "1", true},
		"the first went on":                  {"0 A. 40, 1 AA 9", "0", true},
		"each worked alone":                  {"0 A. 40, 1 .A 38", "0", false},
		"the older one worked alone":         {"0 AA 40, 1 .A 38", "0", false},
		"replaced long ago":                  {"0 AA 90, 1 AA 90, 1 AA 7", "0 1", true},
		"replaced, but it worked alone":      {"0 AA 90, 1 AA 90, 1 .A 7", "0 1", false},
		"a clone of the same disk":           {"0 AA 9, 0 AA 9", "0", false},
		"a place that the other cannot know": {"0 A 10, 1 AA 9", "0", true},
		"a copy of another mirror":           {"0 AA 9, 1 AA 9 b", "0", false},
	} {
		found := copies(t, trial.found)
		newest, isSure := Newest(found)
		var opened []string
		for position, held := range found {
			if held == newest || held.With(newest) {
				opened = append(opened, string(rune('0'+position)))
			}
		}
		if got := strings.Join(opened, " "); got != trial.opened || isSure != trial.isSure {
			t.Errorf("%s: it opens %q, sure %t; want %q, %t",
				name, got, isSure, trial.opened, trial.isSure)
		}
	}
}

func copies(t *testing.T, told string) []*Copy {
	t.Helper()

	var found []*Copy
	for one := range strings.SplitSeq(told, ", ") {
		fields := strings.Fields(one)
		read, readErr := Read(strings.NewReplacer(
			"UUID : 6b", "UUID : "+strings.Join(fields[3:], ""),
			"Active device 1", "Active device "+fields[0], ".A (", fields[1]+" (",
			"Events : 57", "Events : "+fields[2],
		).Replace(printed))
		if readErr != nil {
			t.Fatal(readErr)
		}
		found = append(found, read)
	}

	return found
}
