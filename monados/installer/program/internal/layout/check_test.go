// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package layout

import (
	"slices"
	"strings"
	"testing"
)

const mebi = 1 << 20

func TestCheckTakesEveryLayoutOnItsOwnDisks(t *testing.T) {
	t.Parallel()

	for _, shape := range shapes(t) {
		written := make([]string, 0, len(shape))
		for _, cut := range shape[2:] {
			words := strings.Fields(cut)
			written = append(written, words[0]+" "+words[1])
		}
		disks := chosen(t, written...)
		for _, way := range Ways(disks) {
			if fault := way.Check(disks); fault != "" {
				t.Errorf("%s: Check() = %s", shape[0], fault)
			}
		}
	}
}

func TestCheckRefusesADiskWithoutTheRoom(t *testing.T) {
	t.Parallel()

	const start = 1 + 4<<10 + 24<<10
	for name, trial := range map[string]struct {
		rooms []uint64
		plan  Layout
		short int
	}{
		"a lone disk keeps 1 GiB of data, and 64 MiB free": {
			plan:  Layout{FastStack: mdStack, Alone: true, Disks: []Disk{{Set: fast}}},
			rooms: []uint64{1<<10 + 64},
		},
		"a disk of two fast ones keeps 1 GiB": {
			plan:  Layout{FastStack: btrfsStack, Disks: []Disk{{Set: fast}, {Set: fast}}},
			rooms: []uint64{1 << 10, 1 << 10}, short: 1,
		},
		"a disk of the archives keeps 1 GiB beside the copy": {
			plan:  paired(fast, large),
			rooms: []uint64{2000 + 64, 2000 + 1<<10}, short: 1,
		},
		"a disk that waits keeps 1 MiB beside the copy": {
			plan:  paired(fast, none),
			rooms: []uint64{2000 + 64, 2000 + 1}, short: 1,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			trial.plan.SystemSize = 24 << 10
			disks := chosen(t, slices.Repeat([]string{"ssd 0"}, len(trial.rooms))...)
			for position, room := range trial.rooms {
				trial.plan.Disks[position].Device = disks[position].Link()
				disks[position].Size = (start + room + 1) * mebi
			}
			if fault := trial.plan.Check(disks); fault != "" {
				t.Errorf("Check() = %q, want nothing", fault)
			}

			disks[trial.short].Size -= mebi
			want := disks[trial.short].String() +
				" has no room for its part of the host file: 1 MB are missing."
			if fault := trial.plan.Check(disks); fault != want {
				t.Errorf("Check() = %q, want %q", fault, want)
			}
		})
	}
}

func TestCheckRefusesACopySmallerThanTheData(t *testing.T) {
	t.Parallel()

	disks := chosen(t, "nvme 1000204886016", "hdd 4000787030016")
	plan := Ways(disks)[0]
	*plan.PartnerSize++
	if fault := plan.Check(disks); fault != "" {
		t.Errorf("Check() = %q, want nothing", fault)
	}

	*plan.PartnerSize -= 2
	want := "The copy of the fast data of " + disks[0].String() +
		" is too small in the host file, by 1 MB."
	if fault := plan.Check(disks); fault != want {
		t.Errorf("Check() = %q, want %q", fault, want)
	}
}

func TestTheFormatTakesTheTimeOfWhatItWrites(t *testing.T) {
	t.Parallel()

	for written, want := range map[string]string{
		"nvme 1000204886016":                                  "20 minutes.",
		"ssd 1000204886016":                                   "40 minutes.",
		"ssd 40000000000":                                     "10 minutes.",
		"nvme 1000204886016,nvme 1000204886016":               "10 minutes.",
		"hdd 4000787030016,hdd 4000787030016":                 "20 minutes.",
		"hdd 4000787030016,hdd 4000787030016,hdd 40000000000": "10 minutes.",
		"ssd 1000204886016,hdd 1000204886016":                 "3 hours." + filled("3 hours"),
		"ssd 500107862016,hdd 500107862016":                   "80 minutes." + filled("70 minutes"),
		"nvme 1000204886016,ssd 1000204886016":                "60 minutes." + filled("90 minutes"),
		"nvme 500107862016,ssd 500107862016,hdd 40000000000":  "30 minutes." + filled("50 minutes"),
	} {
		disks := chosen(t, strings.Split(written, ",")...)
		told := "\n\nThe format takes about " + want
		if words := Ways(disks)[0].Words(disks); !strings.HasSuffix(words, told) {
			t.Errorf(
				"%s: Words() ends with %q, want %q",
				written,
				words[len(words)-len(told):],
				told,
			)
		}
	}
}

func filled(time string) string {
	return " Then the server fills the copy by itself,\nfor about " + time +
		": until it ends, a disk that dies can take data with it."
}

func paired(first, second string) Layout {
	size, partner := uint64(2000), "/dev/disk/by-id/disk-1"

	return Layout{
		FastStack: mdStack, Partner: &partner, PartnerSize: &size,
		Disks: []Disk{{Set: first}, {Set: second}},
	}
}
