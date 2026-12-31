// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each word of a start by BIOS stays explicit; follow names the step.
package installation

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const biosText = `
BIOS started this PC. Many PCs that do so have UEFI too, which starts a server from any disk, and
lets Secure Boot protect it. Look for UEFI in the settings of this PC: if it is there, choose it,
and start from this USB stick again. Go on only if it is not.`

const unprotectedText = `
BIOS has no Secure Boot, so nothing protects the start of this server: who can write on its disks
can change what starts, and then read all that the server opens.`

const orderFormat = `This PC starts by BIOS. At the next start open its settings and,
in the start order, put before any USB stick:
%s%sThe stick of the key stays in the server, and a PC that tries it
first starts nothing. A new disk goes in while the server runs: an empty one in the first place
stops the start too.

`

const laterText = "then, as the server has not written their start yet:\n"

const elsewhereText = `By BIOS this PC cannot start the server from the disks just written. Only
UEFI can: look for it in the settings of this PC, or put the disks in one that has it.

`

const barredCopyText = `
The server is installed. It is still copying one disk to the other, and by BIOS this PC starts
it only from the disk that is being filled: leave it on until this says Done, and do not press
Ctrl+C. Until then, if one of the two disks dies, all may be lost.`

const barredFormat = `%[1]s is installed, but this PC cannot start it yet. It starts by BIOS,
and each disk that BIOS may start has stopped, or holds no whole copy.
%[2]sTake out the USB stick of this ISO, leave the one of the key in the server, and run: poweroff
Check the cables of its disks. Then, in this order:
1. If the settings of this PC have UEFI, choose it, with Secure Boot off: the server starts.
2. Otherwise start the PC: a disk that had only stopped starts the server.
3. If nothing starts, start from the USB stick of this ISO again, and run: installer repair %[1]s
   It writes the start again, and erases nothing.
4. If still nothing starts, run there: installer install %[1]s
   It begins again, and erases the disks.`

var errBarred = errors.New("by BIOS this PC starts the server only once the copy is whole")

func (todo *job) sayBIOS(context.Context) error {
	if !todo.facts.BIOS {
		return nil
	}

	return todo.person.Say(biosText)
}

// startsHere says whether this PC may start the server from a disk whose start is whole.
func (todo *job) startsHere() bool {
	return !todo.facts.BIOS || slices.ContainsFunc(todo.starting, func(place int) bool {
		return todo.erased[place].NotByBIOS() == ""
	})
}

func (todo *job) copying() string {
	if todo.startsHere() {
		return copyText
	}

	return barredCopyText
}

func (todo *job) stopWaiting() error {
	if !todo.startsHere() {
		return errBarred
	}

	return todo.person.Say(stoppedText)
}

// written tells the disks whose start is whole from the others. With none that this PC may start,
// each is as good as another.
func (todo *job) written() (whole, later []machine.Disk) {
	for place, disk := range todo.erased {
		if !todo.startsHere() || slices.Contains(todo.starting, place) {
			whole = append(whole, disk)
		} else {
			later = append(later, disk)
		}
	}

	return whole, later
}

// order says which disks go first in the settings of a PC that starts by BIOS, and which after
// them: one with no start yet, put first, would stop the PC there.
func (todo *job) order(whole, later []machine.Disk) string {
	first, last := tellAble(whole), tellAble(later)
	switch {
	case !todo.facts.BIOS:
		return ""
	case first == "":
		return elsewhereText
	case last != "":
		last = laterText + last
	default:
	}

	return fmt.Sprintf(orderFormat, first, last)
}

func tellAble(disks []machine.Disk) string {
	lines := make([]string, 0, len(disks))
	for _, disk := range disks {
		if disk.NotByBIOS() == "" {
			lines = append(lines, "  "+disk.String()+"\n")
		}
	}

	return strings.Join(lines, "")
}
