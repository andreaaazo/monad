// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package machine

import (
	"context"
	"errors"
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"
)

const listing = `{"blockdevices": [
	{"name": "nvme0n1", "type": "disk", "tran": "nvme", "rota": false, "size": 1099511627776,
	 "model": "Fast ", "mountpoints": [null]},
	{"name": "sda", "type": "disk", "tran": "sata", "rota": true, "size": 2199023255552,
	 "model": "Slow", "mountpoints": [null]},
	{"name": "sdb", "type": "disk", "tran": "usb", "rota": false, "size": 8589934592,
	 "model": "Stick", "mountpoints": [null],
	 "children": [{"name": "sdb1", "type": "part", "mountpoints": ["/iso"]}]},
	{"name": "sdc", "type": "disk", "tran": "usb", "rota": false, "size": 0,
	 "model": "Reader", "mountpoints": [null]},
	{"name": "sr0", "type": "rom", "tran": "sata", "rota": true, "size": 1024,
	 "model": "DVD", "mountpoints": [null]},
	{"name": "zram0", "type": "disk", "tran": null, "rota": false, "size": 1024,
	 "model": null, "mountpoints": ["[SWAP]"]}
]}`

var errProgram = errors.New("lsblk is not there")

type programs struct {
	failure error
}

func (listed programs) Read(
	_ context.Context, _, _ string, _ ...string,
) ([]byte, error) {
	return []byte(listing), listed.failure
}

func TestReadListsOnlyTheDisksToInstallOn(t *testing.T) {
	t.Parallel()

	facts, readErr := Read(t.Context(), programs{}, files(nil))
	if readErr != nil {
		t.Fatal(readErr)
	}

	found := make([]string, 0, len(facts.Disks))
	for _, disk := range facts.Disks {
		found = append(found, disk.String()+" "+disk.Link())
	}
	want := []string{
		"Fast, 1024 GiB, nvme /dev/disk/by-id/nvme-eui.1",
		"Slow, 2048 GiB, hdd /dev/disk/by-id/ata-Slow_SERIAL",
	}
	if !slices.Equal(found, want) {
		t.Fatalf("Read() found %q, want %q", found, want)
	}
}

func TestLinkTellsTheSerialNumberOnlyWhenThereIsNothingElse(t *testing.T) {
	t.Parallel()

	facts, readErr := Read(t.Context(), programs{}, files(nil))
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !facts.Disks[0].Public() || facts.Disks[1].Public() {
		t.Fatalf("Public() = %t, %t; want true, false",
			facts.Disks[0].Public(), facts.Disks[1].Public())
	}
	disk, found := facts.Find("/dev/disk/by-id/nvme-Fast_SERIAL")
	if !found || disk.Model != "Fast" {
		t.Fatal("Find() does not know the other names of a disk")
	}
	if _, hidden := facts.Find("/dev/disk/by-id/nvme-nvme.00"); hidden {
		t.Fatal("Find() knows a name that hides the serial number")
	}
}

func TestReadFindsTheBatteryOfTheMachine(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		supplies map[string]string
		want     bool
	}{
		"desktop":          {supplies: nil, want: false},
		"laptop":           {supplies: map[string]string{"BAT0/type": "Battery\n"}, want: true},
		"only the charger": {supplies: map[string]string{"AC/type": "Mains\n"}, want: false},
		"mouse on a desktop": {
			supplies: map[string]string{"hid/type": "Battery\n", "hid/scope": "Device\n"},
			want:     false,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			facts, readErr := Read(t.Context(), programs{}, files(test.supplies))
			if readErr != nil {
				t.Fatal(readErr)
			}
			if facts.Battery != test.want {
				t.Fatalf("Read() found a battery: %t, want %t", facts.Battery, test.want)
			}
		})
	}
}

func TestReadFailsWithoutTheListOfTheDisks(t *testing.T) {
	t.Parallel()

	if _, readErr := Read(t.Context(), programs{failure: errProgram}, files(nil)); !errors.Is(
		readErr, errProgram,
	) {
		t.Fatalf("Read() = %v, want %v", readErr, errProgram)
	}
}

func files(supplies map[string]string) fs.FS {
	system := make(fstest.MapFS)
	for name, target := range map[string]string{
		"ata-Slow_SERIAL":       "sda",
		"nvme-Fast_SERIAL":      "nvme0n1",
		"nvme-eui.1":            "nvme0n1",
		"nvme-eui.1-part1":      "nvme0n1p1",
		"nvme-nvme.00":          "nvme0n1",
		"usb-Reader":            "sdc",
		"usb-Stick":             "sdb",
		"ata-DVD":               "sr0",
		"dm-name-unlocked-disk": "dm-0",
	} {
		system["dev/disk/by-id/"+name] = &fstest.MapFile{
			Data: []byte("../../" + target),
			Mode: fs.ModeSymlink,
		}
	}
	for name, content := range supplies {
		system["sys/class/power_supply/"+name] = &fstest.MapFile{Data: []byte(content)}
	}

	return system
}
