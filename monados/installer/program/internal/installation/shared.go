// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; follow names the step that failed.
package installation

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const sharedFormat = `%w:
TO ERASE:
%sNOT ERASED, but can lose every file:
%sRAID, LVM, btrfs or ZFS joined them, or one is a whole copy of another. Copy elsewhere first
what you need of those that stay, then %s`

const (
	unplugText      = "unplug them, or choose them too. "
	workstationText = "unplug them, or choose them too, up to two disks. "
	detachText      = "take them off the server, on the page\nof the provider."
)

const hiddenFormat = `
Locked files cannot be read from here, and hide whether a disk to erase worked together with
these, which are not touched. If it did, as in a server, these can lose every file too:
%s`

var errShared = errors.New("a disk to erase was joined to others, which stay")

func (todo *job) checkShared(context.Context) error {
	links, way := todo.plan.Disks, workstationText
	if todo.plan.Server != nil {
		links, way = nil, unplugText
		for _, held := range todo.plan.Server.Layout.Disks {
			links = append(links, held.Device)
		}
		stick, findErr := todo.find(todo.stick.Link())
		if findErr != nil {
			return findErr
		}
		todo.stick = &stick
	}
	if chooseErr := todo.choose(links); chooseErr != nil {
		return chooseErr
	}

	return todo.spare(way+todo.chooseAgain(), tellDisks)
}

func (todo *job) choose(links []string) error {
	todo.erased = make([]machine.Disk, 0, len(links))
	for _, link := range links {
		disk, findErr := todo.find(link)
		if findErr != nil {
			return findErr
		}
		todo.erased = append(todo.erased, disk)
	}

	return nil
}

// spare tells the disks that stay from those to erase, the stick of a key among these. It stops
// when they were joined, and keeps for the last question what locked files hide of it.
func (todo *job) spare(way string, tellAll func(disks []machine.Disk) string) error {
	erased := slices.Clone(todo.erased)
	if todo.stick != nil {
		erased = append([]machine.Disk{*todo.stick}, erased...)
	}
	todo.untouched = slices.DeleteFunc(
		slices.Concat(todo.facts.Disks, todo.facts.Unnamed), func(disk machine.Disk) bool {
			return slices.ContainsFunc(erased, func(gone machine.Disk) bool {
				return gone.Link() == disk.Link()
			})
		},
	)

	broken := related(todo.untouched, erased, (*machine.Details).Shares)
	if len(broken) > 0 {
		breaking := related(erased, todo.untouched, (*machine.Details).Shares)

		return fmt.Errorf(sharedFormat, errShared, tellAll(breaking), tellAll(broken), way)
	}

	todo.hidden = ""
	unsure := related(todo.untouched, erased, (*machine.Details).MayShare)
	if len(unsure) > 0 {
		todo.hidden = fmt.Sprintf(hiddenFormat, tellAll(unsure))
	}

	return nil
}

func related(
	disks, others []machine.Disk, are func(one, other *machine.Details) bool,
) []machine.Disk {
	return slices.DeleteFunc(slices.Clone(disks), func(disk machine.Disk) bool {
		return !slices.ContainsFunc(others, func(other machine.Disk) bool {
			return are(disk.Details, other.Details)
		})
	})
}

func tellDisks(disks []machine.Disk) string {
	told := make([]string, 0, len(disks))
	for _, disk := range disks {
		told = append(told, tell(disk.String(), &disk))
	}

	return strings.Join(told, "")
}
