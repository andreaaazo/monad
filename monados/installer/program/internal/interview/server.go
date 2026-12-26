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
	serverWays = "\n" + serverDisks + "\nThese disks can work in two ways. Either way, any one" +
		" of them can break and nothing is lost.\nOnce they are formatted, the other way means" +
		" to install again.\n"
	serverAgreement = "\n\nOnce they are formatted, another way means to install again." +
		"\nUse these disks this way? With n you choose them again."
)

func (interview *Interview) server(ctx context.Context, asked *question) (any, error) {
	if asked.known {
		return asked.current, nil
	}

	return interview.draw(ctx)
}

func (interview *Interview) draw(ctx context.Context) (*layout.Layout, error) {
	for {
		plan, agreed, askErr := interview.propose(ctx)
		if askErr != nil || agreed {
			return plan, askErr
		}
	}
}

func (interview *Interview) propose(ctx context.Context) (*layout.Layout, bool, error) {
	isSmall := func(disk machine.Disk) bool { return disk.Size < layout.Least }
	disks := slices.DeleteFunc(slices.Clone(interview.facts.Disks), isSmall)
	small := slices.DeleteFunc(slices.Clone(interview.facts.Disks),
		func(disk machine.Disk) bool { return !isSmall(disk) })
	leftOut := without("a server takes disks of 40 GB or more", small) + interview.leftOut()
	if len(disks) == 0 {
		return nil, false, noDisk(leftOut)
	}

	chosen, askErr := interview.chooseSome(ctx, serverQuestion+leftOut+"\n", disks)
	if askErr != nil {
		return nil, false, askErr
	}

	plan, wayErr := interview.chooseWay(ctx, chosen)
	if wayErr != nil {
		return nil, false, wayErr
	}
	agreed, confirmErr := interview.person.Confirm(
		ctx, "\n"+plan.Words(chosen)+serverAgreement,
	)

	return plan, agreed, confirmErr
}

func (interview *Interview) chooseSome(
	ctx context.Context, question string, disks []machine.Disk,
) ([]machine.Disk, error) {
	options := make([]string, 0, len(disks))
	for _, disk := range disks {
		options = append(options, describe(&disk))
	}
	positions, askErr := interview.person.ChooseSome(ctx, question, options, 1)

	chosen := make([]machine.Disk, 0, len(positions))
	for _, position := range positions {
		chosen = append(chosen, disks[position])
	}

	return chosen, askErr
}

func (interview *Interview) chooseWay(
	ctx context.Context, chosen []machine.Disk,
) (*layout.Layout, error) {
	ways := layout.Ways(chosen)
	if len(ways) == 1 {
		return ways[0], nil
	}

	position, askErr := interview.person.Choose(ctx, serverWays, layout.Choices(ways))

	return ways[position], askErr
}
