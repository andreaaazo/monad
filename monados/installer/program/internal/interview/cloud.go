// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // The question stays explicit; group names the field.
package interview

import (
	"context"
	"fmt"
	"path"
	"regexp"
	"slices"

	"github.com/andreaaazo/monad/monados/installer/program/internal/layout"
	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const (
	cloudRole = "role.cloud"
	cloudDisk = cloudRole + ".disk"
	cloudUser = cloudRole + ".user"

	cloudNotice = "The installation erases it whole. The others are not touched."
	movedFormat = "\nThe host file says %v, and this machine has no disk of 40 GB or more there." +
		" Choose again: the host file gets the new place."
)

// place asks for the disk of a cloud server, by a name of its place that the host file takes.
func (interview *Interview) place(ctx context.Context, asked *question) (any, error) {
	pattern, patternErr := patternOf(asked)
	if patternErr != nil {
		return nil, patternErr
	}

	disks, leftOut := interview.placed(pattern)
	if slices.ContainsFunc(disks, func(disk machine.Disk) bool {
		return slices.Contains(disk.Links, fmt.Sprint(asked.current))
	}) {
		return asked.current, nil
	}
	if len(disks) == 0 {
		return nil, noDisk(leftOut)
	}
	if asked.known {
		if sayErr := interview.person.Say(fmt.Sprintf(movedFormat, asked.current)); sayErr != nil {
			return nil, sayErr
		}
	}

	options := make([]string, 0, len(disks))
	for _, disk := range disks {
		options = append(options, fmt.Sprintf(
			"%s, %s, %s%s",
			disk.Model, machine.Amount(disk.Size), path.Base(disk.Link()), disk.Contents(),
		))
	}
	chosen, askErr := interview.person.Choose(
		ctx, asked.String()+cloudNotice+leftOut+"\n", options,
	)

	return disks[chosen].Link(), askErr
}

// placed gives the disks that a cloud server can take, each with the names that its host file
// takes, and says why it leaves out the others.
func (interview *Interview) placed(pattern *regexp.Regexp) (disks []machine.Disk, leftOut string) {
	var small []machine.Disk
	elsewhere := slices.Clone(interview.facts.Unnamed)
	for _, disk := range interview.facts.Disks {
		places := slices.DeleteFunc(slices.Clone(disk.Links), func(link string) bool {
			return !pattern.MatchString(link)
		})
		switch {
		case disk.Size < layout.Least:
			small = append(small, disk)
		case len(places) == 0:
			elsewhere = append(elsewhere, disk)
		default:
			disk.Links = places
			disks = append(disks, disk)
		}
	}

	return disks, without(tooSmall, small) +
		without("they have no place of their own on the PCI bus", elsewhere)
}
