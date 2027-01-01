// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each word of a start by BIOS stays explicit.
package interview

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const (
	workstationRole = "workstation"
	barredQuestion  = "\nBIOS started this PC, and it must be able to start one of the disks." +
		" It cannot start:"
	barredNeed = "a disk that BIOS may start, or UEFI in the settings of this PC." +
		" BIOS cannot start:"

	barredChoice = "\nBIOS cannot start this PC from the disks you chose:"
	otherChoice  = "\nChoose one that it may start, alone or beside them."

	barredFault = "\nBIOS cannot start this PC from the disks of the host file:"
	otherFault  = "\nIf the settings of this PC have UEFI, press Ctrl+C and choose it there:" +
		" UEFI starts them."
)

var errBIOS = errors.New("a workstation starts by UEFI alone, and BIOS started this PC. Look for" +
	" UEFI in its settings, choose it, and start from this USB stick again. With none there," +
	" this PC can only be a server")

// startsNone says that BIOS started the machine, and that it cannot start it from any of these.
func (interview *Interview) startsNone(disks []machine.Disk) bool {
	return interview.facts.BIOS && !slices.ContainsFunc(disks, func(disk machine.Disk) bool {
		return disk.NotByBIOS() == ""
	})
}

// faultByBIOS says why the disks of the host file cannot start this machine.
func (interview *Interview) faultByBIOS(disks []machine.Disk) string {
	if !interview.startsNone(disks) {
		return ""
	}

	return barredFault + tellBarred(disks) + otherFault
}

// warnBarred names, before the choice, the disks that BIOS cannot start.
func (interview *Interview) warnBarred(disks []machine.Disk) string {
	barred := tellBarred(disks)
	if !interview.facts.BIOS || barred == "" {
		return ""
	}

	return barredQuestion + barred
}

func tellBarred(disks []machine.Disk) string {
	lines := make([]string, 0, len(disks))
	for _, disk := range disks {
		if why := disk.NotByBIOS(); why != "" {
			lines = append(
				lines, fmt.Sprintf("\n  %s, %s: %s", disk, path.Base(disk.Link()), why),
			)
		}
	}

	return strings.Join(lines, "")
}
