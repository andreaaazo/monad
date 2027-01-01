// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package layout

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

func TestWaysGiveTheLayoutOfEachShape(t *testing.T) {
	t.Parallel()

	for _, shape := range shapes(t) {
		disks := chosen(t, shape[2:]...)
		plan := Ways(disks)[0]
		if told, want := shape[0]+write(plan, disks), strings.Join(shape, " | "); told != want {
			t.Errorf("Ways() gives\n%s, want\n%s", told, want)
		}
		if plan.Alone != (len(disks) == 1) {
			t.Errorf("%s: Ways() says alone %t", shape[0], plan.Alone)
		}
	}
}

func TestWaysKeepTwoCopiesOnAnyNumberOfDisksOfOneKind(t *testing.T) {
	t.Parallel()

	for _, kind := range []string{"nvme", "ssd", "hdd"} {
		for count := 2; count <= 12; count++ {
			disks := chosen(t, slices.Repeat([]string{kind + " 1000204886016"}, count)...)
			if plan := Ways(disks)[0]; plan.FastStack != "btrfs" || plan.count("fast") != count {
				t.Errorf("Ways() of %d %s = %+v, want them all fast on btrfs", count, kind, plan)
			}
		}
	}
}

func TestWaysAskOnlyForMoreThanATenthOfTheRoom(t *testing.T) {
	t.Parallel()

	const terabyte = "1000204886016"
	for written, want := range map[string]string{
		"nvme " + terabyte + ",ssd 960197124096,hdd 8001563222016":      "disk-0 disk-2",
		"nvme " + terabyte + ",ssd " + terabyte + ",hdd 1103150203392":  "disk-1",
		"nvme " + terabyte + ",ssd " + terabyte + ",hdd 1103151251968":  "disk-1 disk-2",
		"nvme " + terabyte + ",ssd 2000398934016,hdd 4000787030016":     "disk-1 disk-2",
		"nvme " + terabyte + ",hdd 8001563222016":                       "disk-1",
		"nvme 2000398934016,ssd 500107862016":                           "disk-0",
		"nvme " + terabyte + ",nvme " + terabyte + ",hdd 8001563222016": "",
	} {
		var partners []string
		for _, way := range Ways(chosen(t, strings.Split(written, ",")...)) {
			if way.Partner != nil {
				partners = append(partners, path.Base(*way.Partner))
			}
		}
		if found := strings.Join(partners, " "); found != want {
			t.Errorf("%s: Ways() copies on %q, want %q", written, found, want)
		}
	}
}

func TestEachWayKeepsTwoCopiesOfEverything(t *testing.T) {
	t.Parallel()

	for _, shape := range shapes(t) {
		for _, way := range Ways(chosen(t, shape[2:]...)) {
			if !way.Alone && (copies(way) < pair || way.count(large) == 1) {
				t.Errorf("%s: a way keeps one copy: %+v", shape[0], way)
			}
		}
	}
}

func TestALoneDiskWritesThatItHasNoPartner(t *testing.T) {
	t.Parallel()

	written, encodeErr := json.Marshal(Ways(chosen(t, "ssd 1000204886016"))[0])
	if want := `{"partner":null,"partnerSize":null,`; !strings.HasPrefix(string(written), want) {
		t.Errorf("Ways() is written %s (%v), want %s first", written, encodeErr, want)
	}
}

func TestWaysDrawTheNameOfTheStick(t *testing.T) {
	t.Parallel()

	disks := chosen(t, "nvme 1000204886016")
	first, second := Ways(disks)[0].Stick, Ways(disks)[0].Stick
	name := regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
	if !name.MatchString(first) || first == second {
		t.Errorf("the sticks are %q and %q, want two names", first, second)
	}
}

func copies(way *Layout) int {
	if way.Partner != nil {
		return way.count(fast) + 1
	}

	return way.count(fast)
}

func chosen(t *testing.T, written ...string) []machine.Disk {
	t.Helper()

	disks := make([]machine.Disk, 0, len(written))
	for position, line := range written {
		disk := machine.Disk{
			Links: []string{fmt.Sprintf("%s/disk-%d", machine.Links, position)}, Model: "Model",
		}
		if _, scanErr := fmt.Sscan(line, &disk.Type, &disk.Size); scanErr != nil {
			t.Fatal(scanErr)
		}
		disks = append(disks, disk)
	}

	return disks
}

func shapes(t *testing.T) [][]string {
	t.Helper()

	written, readErr := os.ReadFile("testdata/shapes.txt")
	if readErr != nil {
		t.Fatal(readErr)
	}
	var found [][]string
	for line := range strings.Lines(string(written)) {
		found = append(found, strings.Split(strings.TrimSpace(line), " | "))
	}

	return found
}

func write(plan *Layout, disks []machine.Disk) string {
	told := make([]string, 0, len(disks))
	for position, held := range plan.Disks {
		size, room := disks[position].Size, plan.rooms[position]
		cut := fmt.Sprintf(" | %s %d %s %d", held.Type, size, held.Set, room)
		if plan.Partner != nil && held.Device == *plan.Partner {
			cut += fmt.Sprintf(" %d", *plan.PartnerSize)
		}
		told = append(told, cut)
	}

	return fmt.Sprintf(" | %s %d", plan.FastStack, plan.SystemSize) + strings.Join(told, "")
}
