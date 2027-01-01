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
%sRAID, LVM, btrfs or ZFS joined them. Copy elsewhere first what you need of them, then %s`

const (
	unplugText      = "unplug\nthose that stay, or choose them too. "
	workstationText = "unplug\nthose that stay, or choose them too: a workstation takes two disks. "
	detachText      = "take\nthose that stay off the server, on the page of the provider."
)

const hiddenFormat = `
Locked files cannot be read from here: a disk to erase holds some, and so do these, not touched.
If they worked together, as in a server, these can lose every file too:
%s`

var errShared = errors.New("a disk to erase was joined to others, which stay")

func (todo *job) checkShared(context.Context) error {
	links, way := todo.plan.Disks, workstationText
	if todo.plan.Server != nil {
		links, way = nil, unplugText
		for _, held := range todo.plan.Server.Layout.Disks {
			links = append(links, held.Device)
		}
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

	broken, breaking := sharing(todo.untouched, erased), sharing(erased, todo.untouched)
	if len(broken) > 0 {
		return fmt.Errorf(sharedFormat, errShared, tellAll(breaking), tellAll(broken), way)
	}

	todo.hidden = ""
	locked := lockedOf(todo.untouched)
	if len(locked) > 0 && len(lockedOf(erased)) > 0 {
		todo.hidden = fmt.Sprintf(hiddenFormat, tellAll(locked))
	}

	return nil
}

func lockedOf(disks []machine.Disk) []machine.Disk {
	return slices.DeleteFunc(slices.Clone(disks), func(disk machine.Disk) bool {
		return !disk.Locks()
	})
}

func sharing(disks, others []machine.Disk) []machine.Disk {
	return slices.DeleteFunc(slices.Clone(disks), func(disk machine.Disk) bool {
		return !slices.ContainsFunc(others, func(other machine.Disk) bool {
			return disk.Shares(other.Details)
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
