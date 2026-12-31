// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each number of disks stays explicit.
package layout

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const startsFormat = `

By BIOS this PC may start the server from %s, and only from a disk that the start order of
its settings lists. To look there first, press Ctrl+C and restart the PC: no disk has changed
yet, and the installation begins again.`

const noneText = `

By BIOS this PC may start the server from none of these disks: do not go on. Choose others, or
look for UEFI in the settings of this PC, which starts them.`

const onlyFormat = `
If disk %[1]s dies, the server goes on until it is turned off: replace that disk while the server
runs. Once off, it starts again only in a PC with UEFI. If disk %[1]s was away during an update,
the first restart may bring back the version before, and the next one starts the new one.`

// Starts says from which of the disks of a server this machine may start it, when BIOS does, and
// what the death of the only one means.
func Starts(facts *machine.Facts, disks []machine.Disk) string {
	if !facts.BIOS {
		return ""
	}

	var able []string
	for position, disk := range disks {
		if disk.NotByBIOS() == "" {
			able = append(able, strconv.Itoa(position+1))
		}
	}
	last := len(able) - 1
	switch {
	case len(able) == 0:
		return noneText
	case len(able) == len(disks):
		return fmt.Sprintf(startsFormat, "each of its disks")
	case last == 0:
		return fmt.Sprintf(startsFormat, "disk "+able[0]+" alone") +
			fmt.Sprintf(onlyFormat, able[0])
	default:
		return fmt.Sprintf(
			startsFormat, "disks "+strings.Join(able[:last], ", ")+" and "+able[last]+" alone",
		)
	}
}
