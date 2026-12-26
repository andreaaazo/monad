// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package layout

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

func TestForGivesTheLayoutOfEachShape(t *testing.T) {
	t.Parallel()

	written, readErr := os.ReadFile("testdata/shapes.txt")
	if readErr != nil {
		t.Fatal(readErr)
	}
	for line := range strings.Lines(string(written)) {
		shape := strings.Split(strings.TrimSpace(line), " | ")
		disks := chosen(t, shape[2:]...)
		plan := For(disks)
		if told := shape[0] + write(plan, disks); told != strings.TrimSpace(line) {
			t.Errorf("For() gives\n%s, want\n%s", told, line)
		}
		if plan.Alone != (len(disks) == 1) {
			t.Errorf("%s: For() says alone %t", shape[0], plan.Alone)
		}
	}
}

func TestForKeepsTwoCopiesOnAnyNumberOfDisksOfOneKind(t *testing.T) {
	t.Parallel()

	for _, kind := range []string{"nvme", "ssd", "hdd"} {
		for count := 2; count <= 12; count++ {
			disks := chosen(t, slices.Repeat([]string{kind + " 1000204886016"}, count)...)
			if plan := For(disks); plan.FastStack != "btrfs" || plan.count("fast") != count {
				t.Errorf("For() of %d %s = %+v, want them all fast on btrfs", count, kind, plan)
			}
		}
	}
}

func TestALoneDiskWritesThatItHasNoPartner(t *testing.T) {
	t.Parallel()

	written, encodeErr := json.Marshal(For(chosen(t, "ssd 1000204886016")))
	if want := `{"partner":null,"partnerSize":null,`; !strings.HasPrefix(string(written), want) {
		t.Errorf("For() is written %s (%v), want %s first", written, encodeErr, want)
	}
}

func TestForDrawsTheNameOfTheStick(t *testing.T) {
	t.Parallel()

	disks := chosen(t, "nvme 1000204886016")
	first, second := For(disks).Stick, For(disks).Stick
	name := regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
	if !name.MatchString(first) || first == second {
		t.Errorf("the sticks are %q and %q, want two names", first, second)
	}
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
