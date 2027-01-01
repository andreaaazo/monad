// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package machine

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

const (
	askBtrfsOf = "btrfs inspect-internal dump-super /dev/"
	askRAIDOf  = "mdadm --examine /dev/"
	askLVMOf   = "pvs --config devices/scan_lvs=1 --reportformat json" +
		" --options pv_uuid,pv_count,pv_missing,pv_device_id --select vg_uuid="
)

type sets map[string]string

func (said sets) Read(
	_ context.Context, _, name string, arguments ...string,
) ([]byte, error) {
	told, isKnown := said[name+" "+strings.Join(arguments, " ")]
	if !isKnown {
		return nil, errProgram
	}

	if !keepsWords(arguments) {
		return nil, errProgram
	}

	return []byte(told), nil
}

func TestMissingCountsEachPartOnce(t *testing.T) {
	t.Parallel()

	said := sets{
		askBtrfsOf + "one": superOf("P1", 3), askBtrfsOf + "two": superOf("P2", 3),
		askBtrfsOf + "copy":  superOf("P1", 3),
		askRAIDOf + "first":  examined("Active device 0"),
		askRAIDOf + "second": examined("Active device 1"),
		askRAIDOf + "twin":   examined("Active device 0"),
		askRAIDOf + "spare":  examined("spare"),
		askRAIDOf + "next":   examined("Replacement device 0"),
		askRAIDOf + "log":    examined("Journal"),
		askRAIDOf + "old":    oldest("    0      active sync"),
		askRAIDOf + "older":  oldest("    1      active sync   /dev/sdb"),
		askRAIDOf + "copied": oldest("    0      active sync"),
		askRAIDOf + "idle":   oldest("    2      spare"),
		askRAIDOf + "failed": oldest("    1      faulty"),
		askLVMOf + "S": `{"report": [{"pv": [
			{"pv_uuid":"left", "pv_count":"2", "pv_missing":""},
			{"pv_uuid":"right", "pv_count":"2", "pv_missing":""}]}]}`,
	}
	for parts, test := range map[string]struct {
		format string
		want   []Lack
	}{
		"one":              {partOfBtrfs, lack("btrfs", 3, 2)},
		"one two":          {partOfBtrfs, lack("btrfs", 3, 1)},
		"one copy":         {partOfBtrfs, lack("btrfs", 3, 2)},
		"first second":     {partOfRAID, nil},
		"first spare":      {partOfRAID, lack("RAID", 2, 1)},
		"first next":       {partOfRAID, lack("RAID", 2, 1)},
		"first twin":       {partOfRAID, lack("RAID", 2, 1)},
		"first log":        {partOfRAID, lack("RAID", 2, 1)},
		"log":              {partOfRAID, lack("RAID", 2, 2)},
		"spare":            {partOfRAID, nil},
		"spare next":       {partOfRAID, nil},
		"old older":        {partOfRAID, nil},
		"old copied":       {partOfRAID, lack("RAID", 2, 1)},
		"old idle":         {partOfRAID, lack("RAID", 2, 1)},
		"old failed":       {partOfRAID, lack("RAID", 2, 1)},
		"idle":             {partOfRAID, nil},
		"left":             {volumeOfLVM, lack("LVM", 2, 1)},
		"left right":       {volumeOfLVM, nil},
		"copied-left":      {volumeOfLVM, lack("LVM", 2, 1)},
		"left copied-left": {volumeOfLVM, lack("LVM", 2, 1)},
		"tank":             {partOfPool, lack("ZFS", 0, 0)},
		"board":            {"isw_raid_member", lack("RAID", 0, 0)},
	} {
		var disks []Disk
		for part := range strings.FieldsSeq(parts) {
			member := partNamed(part, test.format)
			disks = append(disks, Disk{Details: &Details{Members: []Member{member, member}}})
		}
		found, missErr := Missing(t.Context(), said, disks)
		if missErr != nil || !reflect.DeepEqual(found, test.want) {
			t.Errorf("of %q, Missing() = %+v, %v, want %+v", parts, found, missErr, test.want)
		}
	}
}

func TestMissingTellsOneSetFromAnother(t *testing.T) {
	t.Parallel()

	said := sets{
		askBtrfsOf + "sda1": superOf("P1", 2), askBtrfsOf + "sda2": superOf("P2", 3),
		askBtrfsOf + "sda4": superOf("P4", 1),
	}
	disk := Disk{Details: &Details{Members: []Member{
		{Device: "/dev/sda1", Format: partOfBtrfs, Set: "btrfs B1", Title: "ONE"},
		{Device: "/dev/sda4", Format: partOfBtrfs, Set: "btrfs B4"},
		{Device: "/dev/sda2", Format: partOfBtrfs, Set: "btrfs B2"},
		{Device: "/dev/sda3", Format: volumeOfLVM, Set: volumeOfLVM + " "},
	}}}
	want := []Lack{
		{Name: `btrfs "ONE"`, Parts: 2, Missing: 1},
		{Name: "btrfs", Parts: 3, Missing: 2},
		{Name: "LVM"},
	}
	if found, missErr := Missing(t.Context(), said, []Disk{disk}); missErr != nil ||
		!reflect.DeepEqual(found, want) {
		t.Errorf("Missing() = %+v, %v, want %+v", found, missErr, want)
	}
}

func TestMissingFailsOnASetThatCannotBeRead(t *testing.T) {
	t.Parallel()

	for format, ask := range map[string]string{
		partOfBtrfs: askBtrfsOf + "sda", partOfRAID: askRAIDOf + "sda", volumeOfLVM: askLVMOf + "S",
	} {
		disks := []Disk{{Details: &Details{Members: []Member{
			{Device: "/dev/sda", Format: format, Part: "V1", Set: format + " S"},
		}}}}
		for _, said := range []sets{
			{},
			{ask: ""},
			{ask: `{"report": []}`},
			{ask: `{"report": [{"pv": [{"pv_uuid": "V2", "pv_count": "2"}]}]}`},
			{ask: `{"report": [{"pv": [{"pv_uuid": "V1"}]}]}`},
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

// partNamed is a part of the set S. A whole copy of one has its number.
func partNamed(name, format string) Member {
	return Member{
		Device: "/dev/" + name, Format: format, Part: strings.TrimPrefix(name, "copied-"),
		Set: format + " S", Title: "T",
	}
}

func lack(kind string, parts, missing int) []Lack {
	return []Lack{{Name: kind + ` "T"`, Parts: parts, Missing: missing}}
}

func superOf(part string, parts int) string {
	return fmt.Sprintf(
		"superblock: bytenr=65536, device=/dev/sda\nlabel\t\t\tT\nnum_devices\t\t%d\n"+
			"dev_item.uuid\t\t%s\n", parts, part,
	)
}

func examined(role string) string {
	return "/dev/sda:\n        Version : 1.2\n   Raid Devices : 2\n\n" +
		"   Device Role : " + role + "\n"
}

func oldest(role string) string {
	return "/dev/sda:\n        Version : 0.90.00\n   Raid Devices : 2\n\n" +
		"      Number   Major   Minor   RaidDevice State\nthis     0       8       16    " + role +
		"\n\n   0     0       8       16        0      active sync\n"
}
