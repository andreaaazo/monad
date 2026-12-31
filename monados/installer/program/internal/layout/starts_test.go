// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names and fixtures are the executable specification.
package layout

import (
	"testing"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const (
	startsEnd = `, and only from a disk that the start order of
its settings lists. To look there first, press Ctrl+C and restart the PC: no disk has changed
yet, and the installation begins again.`

	noneEnd = `none of these disks: do not go on. Choose others, or
look for UEFI in the settings of this PC, which starts them.`

	onlySecond = `
If disk 2 dies, the server goes on until it is turned off: replace that disk while the server
runs. Once off, it starts again only in a PC with UEFI. If disk 2 was away during an update,
the first restart may bring back the version before, and the next one starts the new one.`
)

func TestStartsSaysWhichDisksStartAServerByBIOS(t *testing.T) {
	t.Parallel()

	const (
		start = "\n\nBy BIOS this PC may start the server from "
		quick = "nvme 1000204886016"
		slow  = "hdd 1000204886016"
	)
	for want, disks := range map[string][]string{
		noneEnd:                                 {quick, quick},
		"each of its disks" + startsEnd:         {slow},
		"disk 2 alone" + startsEnd + onlySecond: {quick, slow},
		"disks 1 and 3 alone" + startsEnd:       {slow, quick, slow},
		"disks 1, 2 and 3 alone" + startsEnd:    {slow, slow, slow, quick},
	} {
		here := chosen(t, disks...)
		for position := range here {
			here[position].Sector = 512
		}
		if told := Starts(&machine.Facts{BIOS: true}, here); told != start+want {
			t.Errorf("Starts() = %q, want %q", told, start+want)
		}
		if told := Starts(&machine.Facts{}, here); told != "" {
			t.Errorf("by UEFI, Starts() = %q", told)
		}
	}
}
