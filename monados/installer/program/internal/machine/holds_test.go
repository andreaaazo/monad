// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package machine

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestReadTellsWhatADiskHolds(t *testing.T) {
	t.Parallel()

	for held, want := range map[string][]string{
		"": nil,
		`"fstype": "ext4", "label": null, "uuid": "1"`: {"ext4"},
		`"children": [{"fstype": "ntfs", "label": "Win\"dows\n"}, {"fstype": null},
			{"fstype": "vfat", "label": "EFI"}]`: {`ntfs "Win\"dows\n"`, `vfat "EFI"`},
		`"children": [{"fstype": "crypto_LUKS"}, {"fstype": "crypto_LUKS",
			"children": [{"fstype": "btrfs"}]}]`: {"locked files", "btrfs"},
	} {
		if found := holding(t, "", held)[0].Holds; !slices.Equal(found, want) {
			t.Errorf("of %s, Read() found %q, want %q", held, found, want)
		}
	}
}

func TestReadFindsThePartsOfAServer(t *testing.T) {
	t.Parallel()

	for label, want := range map[string]Part{
		"system-1": {Role: "system", Index: 1}, "system-12": {Role: "system", Index: 12},
		"data-0": {Role: "data"}, "partner-2": {Role: "partner", Index: 2},
		"my-system-1": {}, "system-old": {}, "disk-main-system": {}, "system-12345": {},
	} {
		found := holding(t, "", `"children": [{"name": "sda1", "partlabel": "other"},
			{"name": "sda2", "fstype": "vfat", "partlabel": "`+label+`"}]`)[0].Parts
		parts := []Part{{Device: "/dev/sda2", Format: "vfat", Role: want.Role, Index: want.Index}}
		if want.Role != "" && !slices.Equal(found, parts) || want.Role == "" && len(found) > 0 {
			t.Errorf("with %q, Read() found %+v, want %+v", label, found, parts)
		}
	}
}

func TestReadKnowsTheDisksThatHoldPartsOfTheSameData(t *testing.T) {
	t.Parallel()

	const volumes = `{"report": [{"pv": [{"pv_uuid": "V1", "vg_uuid": "G1"},
		{"pv_uuid": "V2", "vg_uuid": "G1"}]}]}`
	for held, want := range map[string]struct {
		one, other string
		sets       [2][]string
	}{
		"btrfs": {
			one:  `"fstype": "btrfs", "uuid": "B1"`,
			sets: [2][]string{{"btrfs B1"}, nil},
		},
		"ZFS and md, below a partition": {
			one: `"children": [{"fstype": "zfs_member", "uuid": "7"},
				{"fstype": "linux_raid_member", "uuid": "M1"}]`,
			other: `"children": [{"fstype": "linux_raid_member", "uuid": "M1"}]`,
			sets: [2][]string{
				{"zfs_member 7", "linux_raid_member M1"}, {"linux_raid_member M1"},
			},
		},
		"the RAID of a firmware, with no number": {
			one:   `"fstype": "isw_raid_member"`,
			other: `"fstype": "isw_raid_member", "uuid": null`,
			sets:  [2][]string{{"isw_raid_member "}, {"isw_raid_member "}},
		},
		"bcachefs": {
			one:   `"fstype": "bcachefs", "uuid": "C1"`,
			other: `"children": [{"fstype": "bcachefs", "uuid": "C2"}]`,
			sets:  [2][]string{{"bcachefs C1"}, {"bcachefs C2"}},
		},
		"bcache and Stratis, whose number is of the disk alone": {
			one:   `"fstype": "bcache", "uuid": "K1", "children": [{"path": "/dev/bcache0"}]`,
			other: `"fstype": "stratis", "uuid": "S1"`,
			sets:  [2][]string{{"bcache "}, {"stratis "}},
		},
		"a set on two others": {
			one: `"fstype": "linux_raid_member", "uuid": "M1", "children": [
				{"fstype": "btrfs", "uuid": "B1"}]`,
			other: `"fstype": "linux_raid_member", "uuid": "M2", "children": [
				{"fstype": "btrfs", "uuid": "B1"}]`,
			sets: [2][]string{
				{"linux_raid_member M1", "btrfs B1"}, {"linux_raid_member M2", "btrfs B1"},
			},
		},
		"LVM": {
			one:   `"fstype": "LVM2_member", "uuid": "V1"`,
			other: `"children": [{"name": "sdb1", "fstype": "LVM2_member", "uuid": "V2"}]`,
			sets:  [2][]string{{"LVM2_member G1"}, {"LVM2_member G1"}},
		},
		"copies of one file system": {
			one: `"fstype": "ext4", "uuid": "E1"`, other: `"fstype": "ext4", "uuid": "E1"`,
		},
	} {
		disks := holding(t, volumes, want.one, want.other)
		for position, sets := range want.sets {
			if found := setsIn(disks[position].Details); !slices.Equal(found, sets) {
				t.Errorf("of %s, disk %d has %q, want %q", held, position, found, sets)
			}
		}
	}
}

func TestReadKnowsTheDisksThatWindowsJoins(t *testing.T) {
	t.Parallel()

	const (
		dynamic  = "dynamic disk of Windows"
		ofSpaces = "Storage Spaces of Windows"
		partOf   = `"children": [{"path": "/dev/sda1", "type": "part", `
	)
	for held, want := range map[string]struct {
		holds string
		sets  []string
	}{
		partOf + `"pttype": "dos", "parttype": "0x42", "label": "D", "uuid": "1"}]`: {
			holds: dynamic + ` "D"`, sets: []string{dynamic + " "},
		},
		partOf + `"pttype": "dos", "parttype": "0x42"}]`: {
			holds: dynamic, sets: []string{dynamic + " "},
		},
		partOf + `"pttype": "gpt", "parttype": "5808c8aa-7e8f-42e0-85d2-e1e90434cfb3"},
			{"type": "part", "pttype": "gpt", "parttype": "e3c9e316-0b5c-4db8-817d-f92df00215ae"},
			{"type": "part", "pttype": "gpt", "parttype": "af9b60a0-1431-4f62-bc68-3311714a69ad"}
			]`: {holds: dynamic, sets: []string{dynamic + " ", dynamic + " "}},
		partOf + `"pttype": "gpt", "parttype": "e75caf8f-f680-4cee-afa3-b001e56efc2d"}]`: {
			holds: ofSpaces, sets: []string{ofSpaces + " "},
		},
		partOf + `"pttype": "dos", "parttype": "0x7", "fstype": "ntfs"}]`: {holds: "ntfs"},
		partOf + `"pttype": "gpt", "parttype": null, "fstype": "ntfs"}]`:  {holds: "ntfs"},
		`"pttype": "dos", "fstype": "ext4"`:                               {holds: "ext4"},
		`"fstype": "VMFS_volume_member", "uuid": "F1"`: {
			holds: "VMFS_volume_member", sets: []string{"VMFS_volume_member F1"},
		},
	} {
		disk := holding(t, "", held)[0]
		if !slices.Equal(disk.Holds, []string{want.holds}) ||
			!slices.Equal(setsIn(disk.Details), want.sets) {
			t.Errorf(
				"of %s, Read() found %q in %q, want %+v",
				held,
				disk.Holds,
				setsIn(disk.Details),
				want,
			)
		}
	}
}

func TestReadAsksTheTableForATypeThatLinuxDoesNotGive(t *testing.T) {
	t.Parallel()

	const (
		btrfs = `"children": [{"type": "part", "pttype": "dos", "fstype": "btrfs", "uuid": "B1"}]`
		ntfs  = `"children": [{"type": "part", "pttype": "dos", "fstype": "ntfs"}]`
		both  = `"children": [{"type": "part", "pttype": "dos"},
			{"type": "part", "pttype": "dos"}]`
		typed = `"children": [{"type": "part", "pttype": "dos", "parttype": "0x7"},
			{"type": "part", "pttype": "dos"}]`
	)
	for _, test := range []struct {
		held, types string
		want        []string
	}{
		{held: ntfs, types: "0x42\n", want: []string{"dynamic disk of Windows "}},
		{held: ntfs, types: "0x7\n0x42\n", want: []string{"dynamic disk of Windows "}},
		{held: typed, types: "0x7\n0x42\n", want: []string{"dynamic disk of Windows "}},
		{held: both, types: "0x42\n", want: []string{
			"dynamic disk of Windows ", "dynamic disk of Windows ",
		}},
		{held: ntfs, types: "0x7\n0x420\n"},
		{held: btrfs, types: "0x83\n", want: []string{"btrfs B1"}},
	} {
		machine := listed(test.held)
		machine.types = test.types
		facts, readErr := Read(t.Context(), machine, files(nil), isoLabel)
		if readErr != nil || !slices.Equal(setsIn(facts.Disks[0].Details), test.want) {
			t.Errorf("of %s with %q, Read() = %+v, %v", test.held, test.types, facts, readErr)
		}
	}
}

func TestReadGoesOnWhenTheTableOfADiskDoesNotRead(t *testing.T) {
	t.Parallel()

	const windows = "dynamic disk of Windows"
	for held, want := range map[string]struct {
		holds string
		sets  []string
	}{
		"":                                  {holds: windows, sets: []string{windows + " "}},
		`, "fstype": "ntfs"`:                {holds: windows, sets: []string{windows + " "}},
		`, "fstype": "btrfs", "uuid": "B1"`: {holds: "btrfs", sets: []string{"btrfs B1"}},
		`, "fstype": "crypto_LUKS"`:         {holds: "locked files"},
		`, "fstype": "DM_integrity"`:        {holds: "locked files"},
	} {
		machine := listed(`"children": [{"type": "part", "pttype": "dos"` + held + `}]`)
		machine.types, machine.failing = "0x42\n", "partx"
		facts, readErr := Read(t.Context(), machine, files(nil), isoLabel)
		if readErr != nil || !slices.Equal(facts.Disks[0].Holds, []string{want.holds}) ||
			!slices.Equal(setsIn(facts.Disks[0].Details), want.sets) {
			t.Errorf("of %q, Read() = %+v, %v, want %+v", held, facts, readErr, want)
		}
	}
}

func TestReadKnowsTheGroupOfACopyAndOfTheVolumeOfAMachine(t *testing.T) {
	t.Parallel()

	const volumes = `{"report": [{"pv": [
		{"pv_uuid": "V1", "vg_uuid": "G1"}, {"pv_uuid": "V9", "vg_uuid": "G9"}]}]}`
	disks := holding(
		t, volumes, `"fstype": "LVM2_member", "uuid": "V1", "children": [{"name": "fedora-guest",
			"path": "/dev/mapper/fedora-guest", "fstype": "LVM2_member", "uuid": "V9"}]`,
		`"fstype": "LVM2_member", "uuid": "V1"`,
	)
	for position, want := range [][]string{
		{"LVM2_member G1", "LVM2_member G9"}, {"LVM2_member G1"},
	} {
		if found := setsIn(disks[position].Details); !slices.Equal(found, want) {
			t.Errorf("disk %d is of %q, want %q", position, found, want)
		}
	}
}

func TestTwoDisksShareTheDeviceThatLinuxBuiltOnBoth(t *testing.T) {
	t.Parallel()

	const (
		other  = `"children": [{"path": "/dev/sdb1"}]`
		shared = `"children": [{"path": "/dev/md0", "children": [{"path": "/dev/mapper/a"}]}]`
		below  = `"children": [{"path": "/dev/sdb1", "children": [{"path": "/dev/mapper/a"}]}]`
	)
	for _, test := range []struct {
		held [2]string
		want bool
	}{
		{held: [2]string{shared, shared}, want: true},
		{held: [2]string{shared, below}, want: true},
		{held: [2]string{shared, other}},
		{held: [2]string{"", ""}},
	} {
		for _, kinds := range [][2]string{
			{"", ""}, {`"fstype": "btrfs", "uuid": "B1", `, `"fstype": "btrfs", "uuid": "B2", `},
		} {
			disks := holding(
				t, "", strings.TrimSuffix(kinds[0]+test.held[0], ", "),
				strings.TrimSuffix(kinds[1]+test.held[1], ", "),
			)
			if disks[0].Shares(disks[1].Details) != test.want ||
				disks[1].Shares(disks[0].Details) != test.want {
				t.Errorf("of %q and %q, they share: %t", kinds, test.held, !test.want)
			}
		}
	}
}

func TestLockedFilesWithALabelAreLocked(t *testing.T) {
	t.Parallel()

	disks := holding(
		t, "", `"fstype": "crypto_LUKS", "label": "MINE"`, `"fstype": "crypto_LUKS"`,
	)
	if !disks[0].MayShare(disks[1].Details) || !disks[0].Locks() {
		t.Errorf("Read() finds no locked files in %q", disks[0].Holds)
	}
}

func TestReadTakesAVolumeOfNoGroupForASetOnlyInUse(t *testing.T) {
	t.Parallel()

	const volumes = `{"report": [{"pv": [
		{"pv_uuid": "V1", "vg_uuid": ""},
		{"pv_uuid": "V2", "vg_uuid": "", "vg_name": "[unknown]",
			"pv_in_use": "used"}]}]}`
	disks := holding(
		t, volumes, `"path": "/dev/sda", "fstype": "LVM2_member", "uuid": "V1"`,
		`"path": "/dev/sdb", "fstype": "LVM2_member", "uuid": "V2"`,
	)
	want := []Member{{
		Device: "/dev/sdb", Format: "LVM2_member", Part: "V2", Set: "LVM2_member ",
	}}
	if len(disks[0].Members) != 0 || !slices.Equal(disks[0].Holds, []string{"LVM2_member"}) ||
		!slices.Equal(disks[1].Members, want) {
		t.Errorf("Read() finds %+v and %+v, want no set and %+v", disks[0], disks[1], want)
	}
}

func TestReadFailsOnAVolumeWhoseGroupItCannotTell(t *testing.T) {
	t.Parallel()

	for told, change := range map[string]func(machine *programs){
		errNoGroup.Error() + " sda1": func(machine *programs) {
			machine.volumes = `{"report": [{"pv": [{"pv_uuid": "V2"}]}]}`
		},
		"ask pvs":                func(machine *programs) { machine.failing = "pvs" },
		"read the answer of pvs": func(machine *programs) { machine.volumes = `{"report": [` },
		errNoGroup.Error():       func(machine *programs) { machine.volumes = `{"report": []}` },
	} {
		machine := listed(`"children": [{"name": "sda1", "fstype": "LVM2_member", "uuid": "V1"}]`)
		change(&machine)
		_, readErr := Read(t.Context(), machine, files(nil), isoLabel)
		if !strings.Contains(fmt.Sprint(readErr), told) {
			t.Errorf("Read() = %v, want %q", readErr, told)
		}
	}

	machine := listed(`"fstype": "ext4"`)
	machine.failing = "pvs"
	if _, readErr := Read(t.Context(), machine, files(nil), isoLabel); readErr != nil {
		t.Errorf("Read() asks for the groups of LVM where there is none: %v", readErr)
	}
}

func TestReadNeverOffersTheMediumItStartedFrom(t *testing.T) {
	t.Parallel()

	for held, want := range map[string]int{
		`"label": "` + isoLabel + `"`:                                    0,
		`"children": [{"label": "` + isoLabel + `"}]`:                    0,
		`"mountpoints": ["/iso"]`:                                        0,
		`"label": "` + isoLabel + `-2"`:                                  1,
		`"label": "", "mountpoints": ["/isolated"], "fstype": "vfat"`:    1,
		`"tran": "usb", "children": [{"label": null, "fstype": "ntfs"}]`: 1,
	} {
		if found := holding(t, "", held); len(found) != want {
			t.Errorf("of %s, Read() found %+v, want %d disks", held, found, want)
		}
	}
}

func TestReadSaysWhyItOffersNoOtherUSBDisk(t *testing.T) {
	t.Parallel()

	const (
		beside   = `, {"name": "sdb", "type": "disk", "size": 8000000000`
		big      = `"tran": "usb", "size": 8000000000`
		label    = `, "label": "` + isoLabel + `"`
		small    = `"size": 1073741823`
		tooSmall = "it is too small: use one of 2 GB or more"
	)
	for listed, want := range map[string]string{
		big + `}` + beside + `, "mountpoints": ["/iso"]}`: "the stick of this ISO has the same" +
			" name: use one of another brand or model",
		big + `}` + beside + label + `}`: "the stick of this ISO has the same name: use one of" +
			" another brand or model",
		big + `}` + beside + `}`: "another disk here has the same name: unplug that one, or use" +
			" one of another brand or model",
		`"tran": "usb", ` + small + `}`:  tooSmall,
		`"tran": "usb", "size": 0}`:      "",
		`"tran": "sata", ` + small + `}`: "",
	} {
		twin := properties("", "usb-Twin-0:0")
		facts := look(t, programs{
			links:   map[string]string{"sda": twin, "sdb": twin},
			listing: `{"blockdevices": [{"name": "sda", "type": "disk", ` + listed + `]}`,
		})
		var why []string
		for _, disk := range slices.Concat(facts.Small, facts.Unnamed) {
			if len(facts.Small) > 0 || disk.USB {
				why = append(why, disk.Why)
			}
		}
		if strings.Join(why, "") != want || len(facts.Disks) != 0 {
			t.Errorf("of %s, Read() says %q, want %q", listed, why, want)
		}
	}
}

func TestReadOffersAnotherStickWithTheLabelOfTheISO(t *testing.T) {
	t.Parallel()

	facts := look(t, programs{
		links: map[string]string{
			"sda": properties("A1", "usb-Old_A1"), "sdb": properties("B2", "usb-New_B2"),
		},
		listing: `{"blockdevices": [
			{"name": "sda", "type": "disk", "size": 8000000000, "label": "` + isoLabel + `"},
			{"name": "sdb", "type": "disk", "size": 8000000000, "label": "` + isoLabel + `",
			 "children": [{"mountpoints": ["/iso"]}]}]}`,
	})
	if found := bases(facts.Disks); !slices.Equal(found, []string{"usb-Old_A1"}) {
		t.Errorf("beside the stick it started from, Read() offers %q", found)
	}
}

func TestReadKnowsAStickAndTheNumberOfADisk(t *testing.T) {
	t.Parallel()

	disks := holding(t, "", `"tran": "usb"`, `"tran": "sata"`)
	if !disks[0].USB || disks[1].USB {
		t.Errorf("Read() takes one for the other: %+v", disks)
	}
	if disks[0].Number != "SDA" || disks[1].Number != "SDB" {
		t.Errorf("Read() found the numbers %q and %q", disks[0].Number, disks[1].Number)
	}

	unnumbered := look(t, programs{
		links:   map[string]string{"sda": properties("", "usb-Key-0:0")},
		listing: `{"blockdevices": [{"name": "sda", "type": "disk", "size": 1073741824}]}`,
	}).Disks[0]
	if unnumbered.Number != "" {
		t.Errorf("Read() gives the number %q to a disk without one", unnumbered.Number)
	}
}

func setsIn(details *Details) []string {
	sets := make([]string, 0, len(details.Members))
	for _, member := range details.Members {
		sets = append(sets, member.Set)
	}

	return sets
}

func holding(t *testing.T, volumes string, held ...string) []Disk {
	t.Helper()

	machine := listed(held...)
	machine.volumes = volumes
	facts, readErr := Read(t.Context(), machine, files(nil), isoLabel)
	if readErr != nil {
		t.Fatal(readErr)
	}

	return facts.Disks
}

func listed(held ...string) programs {
	links := make(map[string]string, len(held))
	devices := make([]string, 0, len(held))
	for position, content := range held {
		name := "sd" + string(rune('a'+position))
		links[name] = properties(strings.ToUpper(name), "ata-"+name)
		if content != "" {
			content = ", " + content
		}
		devices = append(devices,
			`{"name": "`+name+`", "type": "disk", "size": 1073741824`+content+`}`)
	}

	return programs{
		links: links, listing: `{"blockdevices": [` + strings.Join(devices, ", ") + `]}`,
	}
}
