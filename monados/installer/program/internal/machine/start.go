// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each reason stays explicit; readParts names the part.
package machine

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

const sectorOfBIOS = 512

// NotByBIOS says why BIOS cannot start a PC from this disk, and nothing when it may. Only the
// settings of the PC tell whether it does: a card in front of the disk needs its own program.
func (disk Disk) NotByBIOS() string { //nolint:gocritic // A disk is a value, as its String needs.
	isCard := func(link string) bool { return strings.HasPrefix(link, Links+"/"+mmcPrefix) }
	switch {
	case disk.Type == nvme:
		return "it is an NVMe"
	case slices.ContainsFunc(disk.Links, isCard):
		return "it is an eMMC or an SD card"
	case disk.Sector != sectorOfBIOS:
		return fmt.Sprintf("its sectors are of %d bytes", disk.Sector)
	default:
		return ""
	}
}

func (facts *Facts) findStart(root fs.FS) error {
	isUEFI, readErr := exists(root, "sys/firmware/efi")
	facts.BIOS = !isUEFI

	return readErr
}
