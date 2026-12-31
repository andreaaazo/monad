// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package machine

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

const uefiFolder = "sys/firmware/efi"

func TestReadTellsUEFIFromBIOS(t *testing.T) {
	t.Parallel()

	for file, isBIOS := range map[string]bool{
		"sys/firmware/acpi/tables/DSDT": true, uefiFolder + "/fw_platform_size": false,
	} {
		system := files(nil)
		system[file] = new(fstest.MapFile)
		facts, readErr := Read(t.Context(), programs{listing: "{}"}, system, isoLabel)
		if readErr != nil || facts.BIOS != isBIOS {
			t.Errorf("with %s, Read() = %+v, %v, want BIOS: %t", file, facts, readErr, isBIOS)
		}
	}

	closed := sealed{files(nil), uefiFolder}
	_, readErr := Read(t.Context(), programs{listing: "{}"}, closed, isoLabel)
	told := "tell UEFI from BIOS: look for sys/firmware/efi: "
	if !errors.Is(readErr, fs.ErrPermission) || !strings.HasPrefix(readErr.Error(), told) {
		t.Errorf("Read() = %v, want %q", readErr, told)
	}
}

func TestNotByBIOSSaysWhyADiskCannotStartAPC(t *testing.T) {
	t.Parallel()

	for link, disk := range map[string]struct{ facts, want string }{
		"nvme-Quick":       {`"tran": "nvme", "log-sec": 512`, "it is an NVMe"},
		"mmc-Soldered_0x1": {`"tran": "mmc", "log-sec": 512`, "it is an eMMC or an SD card"},
		"ata-New":          {`"tran": "sata", "log-sec": 4096`, "its sectors are of 4096 bytes"},
		"ata-Mute":         {`"tran": "sata"`, "its sectors are of 0 bytes"},
		"ata-Old":          {`"tran": "sata", "log-sec": 512`, ""},
		"usb-Case":         {`"tran": "usb", "log-sec": 512`, ""},
		"scsi-Card":        {`"tran": "sas", "log-sec": 512`, ""},
		"virtio-One":       {`"tran": "virtio", "log-sec": 512`, ""},
	} {
		found := look(t, programs{
			links: map[string]string{"sda": properties("1", link)},
			listing: `{"blockdevices": [{"name": "sda", "type": "disk", "size": 80026361856, ` +
				disk.facts + `}]}`,
		}).Disks
		if len(found) != 1 || found[0].NotByBIOS() != disk.want {
			t.Errorf("NotByBIOS() of %s, %+v, is not %q", link, found, disk.want)
		}
	}
}
