// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each fact has one explicit function; group names the field.
package interview

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

// Fields whose answer is a fact of the machine, of the ISO or of the repository.
const (
	batteryField    = "battery"
	deviceField     = "device"
	releaseField    = "stateVersion"
	repositoryField = "repository"
	typeField       = "type"
	userField       = "user"

	anotherOne = "another one"
	someoneNew = "someone new"
)

func (interview *Interview) battery(ctx context.Context, asked *question) (any, error) {
	if !asked.known || asked.current == interview.facts.Battery {
		return interview.facts.Battery, nil
	}

	return interview.correct(ctx, asked, interview.facts.Battery)
}

func (interview *Interview) chooseDisk(ctx context.Context, asked *question) (any, error) {
	free := slices.DeleteFunc(
		slices.Clone(interview.facts.Disks),
		func(disk machine.Disk) bool { return interview.isTaken(disk) },
	)
	if len(free) == 0 {
		return nil, errNoDisk
	}

	options := make([]string, 0, len(free))
	for _, disk := range free {
		options = append(options, describe(disk))
	}

	chosen, askErr := interview.person.Choose(ctx, asked.String(), options)
	if askErr != nil {
		return nil, askErr
	}

	link := free[chosen].Link()
	interview.taken[link] = true

	return link, nil
}

func (interview *Interview) correct(
	ctx context.Context,
	asked *question,
	found any,
) (any, error) {
	confirmed, askErr := interview.person.Confirm(ctx, fmt.Sprintf(
		"\n%s is %v in the host file, but this machine says %v. Write %v?",
		asked.path, asked.current, found, found,
	))
	if askErr != nil {
		return nil, askErr
	}
	if confirmed {
		return found, nil
	}

	return asked.current, nil
}

func (interview *Interview) device(ctx context.Context, asked *question) (any, error) {
	link, isText := asked.current.(string)
	if !isText {
		return interview.chooseDisk(ctx, asked)
	}

	disk, found := interview.facts.Find(link)
	if found && !interview.isTaken(disk) {
		interview.taken[link] = true

		return link, nil
	}

	message := "\nThis machine has no disk " + link + "."
	if found {
		message = "\nThe disk " + link + " is already used."
	}
	if sayErr := interview.person.Say(message); sayErr != nil {
		return nil, sayErr
	}

	return interview.chooseDisk(ctx, asked)
}

func (interview *Interview) diskType(ctx context.Context, asked *question) (any, error) {
	link, isText := asked.siblings[deviceField].(string)
	if !isText {
		return asked.current, nil
	}

	disk, found := interview.facts.Find(link)
	switch {
	case !found || asked.current == disk.Type:
		return asked.current, nil
	case !asked.known:
		return disk.Type, nil
	default:
		return interview.correct(ctx, asked, disk.Type)
	}
}

func (interview *Interview) isTaken(disk machine.Disk) bool {
	return slices.ContainsFunc(disk.Links, func(link string) bool { return interview.taken[link] })
}

func (interview *Interview) offer(
	ctx context.Context,
	asked *question,
	typed string,
	values, shown []string,
) (any, error) {
	if len(values) == 0 {
		return interview.text(ctx, asked)
	}

	options := append([]string{typed}, shown...)
	chosen, askErr := interview.person.Choose(ctx, asked.String(), options)
	if askErr != nil {
		return nil, askErr
	}
	if chosen > 0 {
		return values[chosen-1], nil
	}

	return interview.text(ctx, asked)
}

func (interview *Interview) repository(ctx context.Context, asked *question) (any, error) {
	user, isText := asked.siblings[userField].(string)
	if asked.known || !isText {
		return interview.choice(ctx, asked)
	}

	hosts, readErr := interview.others.Hosts(ctx, user)
	if readErr != nil {
		return nil, readErr
	}
	pattern, patternErr := patternOf(asked)
	if patternErr != nil {
		return nil, patternErr
	}
	for _, host := range hosts {
		if refusal := interview.refuse(asked, pattern, host.Repository); refusal != nil {
			return nil, fmt.Errorf("%q, of the host %s: %w", host.Repository, host.Name, refusal)
		}
	}

	repositories, shown := repositoriesOf(hosts)

	return interview.offer(ctx, asked, anotherOne, repositories, shown)
}

func (interview *Interview) user(ctx context.Context, asked *question) (any, error) {
	if asked.known {
		return asked.current, nil
	}

	return interview.offer(
		ctx, asked, someoneNew, interview.others.People, interview.others.People,
	)
}

func describe(disk machine.Disk) string {
	if disk.Public() {
		return disk.String()
	}

	return disk.String() + " (its only names tell the serial number, and the repository is public)"
}

func inOrder(names []string) []string {
	first := []string{repositoryField, userField}
	slices.SortStableFunc(names, func(left, right string) int {
		return cmp.Compare(slices.Index(first, right), slices.Index(first, left))
	})

	return names
}

func repositoriesOf(hosts []Host) (repositories, shown []string) {
	names := make(map[string][]string, len(hosts))
	for _, host := range hosts {
		if len(names[host.Repository]) == 0 {
			repositories = append(repositories, host.Repository)
		}
		names[host.Repository] = append(names[host.Repository], host.Name)
	}
	for _, repository := range repositories {
		shown = append(shown, repository+", used by "+strings.Join(names[repository], ", "))
	}

	return repositories, shown
}
