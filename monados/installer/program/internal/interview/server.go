// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // The question stays explicit; group names the field.
package interview

import (
	"context"
	"slices"

	"github.com/andreaaazo/monad/monados/installer/program/internal/layout"
	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const (
	serverDisks = "role.server.disks"

	serverQuestion = "\n" + serverDisks + "\nThe disks of the server." +
		" Each one is erased whole; the others are not touched.\n" + serialNotice
	serverAgreement = "\n\nOnce they are formatted, another way means to install again." +
		"\nUse these disks this way? With n you choose them again."
)

func (interview *Interview) server(ctx context.Context, asked *question) (any, error) {
	if asked.known {
		return asked.current, nil
	}

	isSmall := func(disk machine.Disk) bool { return disk.Size < layout.Least }
	disks := slices.DeleteFunc(slices.Clone(interview.facts.Disks), isSmall)
	small := slices.DeleteFunc(slices.Clone(interview.facts.Disks),
		func(disk machine.Disk) bool { return !isSmall(disk) })
	leftOut := without("a server takes disks of 40 GB or more", small) + interview.leftOut()
	if len(disks) == 0 {
		return nil, noDisk(leftOut)
	}

	for {
		chosen, askErr := interview.chooseSome(ctx, serverQuestion+leftOut+"\n", disks)
		if askErr != nil {
			return nil, askErr
		}

		plan := layout.For(chosen)
		agreed, confirmErr := interview.person.Confirm(
			ctx, "\n"+plan.Words(chosen)+serverAgreement,
		)
		if confirmErr != nil {
			return nil, confirmErr
		}
		if agreed {
			return plan, nil
		}
	}
}

func (interview *Interview) chooseSome(
	ctx context.Context, question string, disks []machine.Disk,
) ([]machine.Disk, error) {
	options := make([]string, 0, len(disks))
	for _, disk := range disks {
		options = append(options, describe(disk))
	}
	positions, askErr := interview.person.ChooseSome(ctx, question, options, 1)

	chosen := make([]machine.Disk, 0, len(positions))
	for _, position := range positions {
		chosen = append(chosen, disks[position])
	}

	return chosen, askErr
}
