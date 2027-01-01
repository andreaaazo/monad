// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package machine

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
)

const (
	askBtrfsOf = "btrfs inspect-internal dump-super /dev/"
	askRAIDOf  = "mdadm --examine /dev/"
	askLVMOf   = "pvs --reportformat json --options pv_uuid,vg_name,pv_count /dev/"
)

type sets map[string]string

func (said sets) Read(
	_ context.Context, _, name string, arguments ...string,
) ([]byte, error) {
	told, isKnown := said[name+" "+strings.Join(arguments, " ")]
	if !isKnown {
		return nil, errProgram
	}

	return []byte(told), nil
}

func TestMissingCountsEachPartOnce(t *testing.T) {
	t.Parallel()

	said := sets{
		askBtrfsOf + "one":   superOf("FAMILY", "P1", 3),
		askBtrfsOf + "two":   superOf("FAMILY", "P2", 3),
		askBtrfsOf + "copy":  superOf("FAMILY", "P1", 3),
		askBtrfsOf + "plain": superOf("", "P9", 2),
		askRAIDOf + "first":  examined("Active device 0"),
		askRAIDOf + "second": examined("Active device 1"),
		askRAIDOf + "spare":  examined("spare"),
		askRAIDOf + "next":   examined("Replacement device 0"),
		askRAIDOf + "twin":   examined("Active device 0"),
		askRAIDOf + "log":    examined("Journal"),
		askRAIDOf + "old":    "        Version : 0.90.00\n   Raid Devices : 2\n",
		askLVMOf + "left":    grouped("V1"),
		askLVMOf + "right":   grouped("V2"),
	}
	for parts, test := range map[string]struct {
		format string
		want   []Lack
	}{
		"one":          {partOfBtrfs, []Lack{{`btrfs "FAMILY"`, 3, 2}}},
		"one two":      {partOfBtrfs, []Lack{{`btrfs "FAMILY"`, 3, 1}}},
		"one copy":     {partOfBtrfs, []Lack{{`btrfs "FAMILY"`, 3, 2}}},
		"plain":        {partOfBtrfs, []Lack{{"btrfs", 2, 1}}},
		"first second": {partOfRAID, nil},
		"first spare":  {partOfRAID, []Lack{{`RAID "nas:store"`, 2, 1}}},
		"first next":   {partOfRAID, []Lack{{`RAID "nas:store"`, 2, 1}}},
		"first twin":   {partOfRAID, []Lack{{`RAID "nas:store"`, 2, 1}}},
		"first log":    {partOfRAID, []Lack{{`RAID "nas:store"`, 2, 1}}},
		"spare":        {partOfRAID, []Lack{{`RAID "nas:store"`, 2, 2}}},
		"old":          {partOfRAID, []Lack{{"RAID", 2, 1}}},
		"left":         {volumeOfLVM, []Lack{{`LVM "things"`, 2, 1}}},
		"left right":   {volumeOfLVM, nil},
		"tank":         {"zfs_member", nil},
		"board":        {"isw_raid_member", nil},
	} {
		var disks []Disk
		for part := range strings.FieldsSeq(parts) {
			member := Member{Device: "/dev/" + part, Format: test.format, Set: "S"}
			disks = append(disks, Disk{Details: &Details{Members: []Member{member, member}}})
		}
		found, missErr := Missing(t.Context(), said, disks)
		if missErr != nil || !slices.Equal(found, test.want) {
			t.Errorf("of %q, Missing() = %+v, %v, want %+v", parts, found, missErr, test.want)
		}
	}
}

func TestMissingTellsOneSetFromAnother(t *testing.T) {
	t.Parallel()

	said := sets{
		askBtrfsOf + "sda1": superOf("ONE", "P1", 2), askBtrfsOf + "sda2": superOf("TWO", "P2", 3),
	}
	disk := Disk{Details: &Details{Members: []Member{
		{Device: "/dev/sda1", Format: partOfBtrfs, Set: "btrfs B1"},
		{Device: "/dev/sda2", Format: partOfBtrfs, Set: "btrfs B2"},
	}}}
	want := []Lack{{`btrfs "ONE"`, 2, 1}, {`btrfs "TWO"`, 3, 2}}
	if found, missErr := Missing(t.Context(), said, []Disk{disk}); missErr != nil ||
		!slices.Equal(found, want) {
		t.Errorf("Missing() = %+v, %v, want %+v", found, missErr, want)
	}
}

func TestMissingFailsOnASetThatDoesNotSayItsParts(t *testing.T) {
	t.Parallel()

	for format, ask := range map[string]string{
		partOfBtrfs: askBtrfsOf + "sda", partOfRAID: askRAIDOf + "sda",
		volumeOfLVM: askLVMOf + "sda",
	} {
		disks := []Disk{{Details: &Details{Members: []Member{{"/dev/sda", format, "S"}}}}}
		for _, said := range []sets{
			{},
			{ask: ""},
			{ask: `{"report": []}`},
			{ask: `{"report": [{"pv": [{"pv_uuid": "V1", "vg_name": "things"}]}]}`},
			{ask: "num_devices\t\tmany\n   Raid Devices : many\n"},
		} {
			found, missErr := Missing(t.Context(), said, disks)
			if !strings.HasPrefix(fmt.Sprint(missErr), "ask /dev/sda of its set: ") ||
				found != nil {
				t.Errorf("of %s that says %q, Missing() = %v, %v", format, said, found, missErr)
			}
		}
	}
}

func superOf(label, part string, parts int) string {
	return fmt.Sprintf(
		"superblock: bytenr=65536, device=/dev/sda\nlabel\t\t\t%s\nnum_devices\t\t%d\n"+
			"dev_item.uuid\t\t%s\n", label, parts, part,
	)
}

func examined(role string) string {
	return "/dev/sda:\n        Version : 1.2\n           Name : nas:store  (local to host nas)\n" +
		"   Raid Devices : 2\n\n   Device Role : " + role + "\n"
}

func grouped(part string) string {
	return `{"report": [{"pv": [{"pv_uuid":"` + part + `", "vg_name":"things", "pv_count":"2"}]}]}`
}
