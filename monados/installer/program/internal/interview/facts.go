// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each fact has one explicit function; group names the field.
package interview

import (
	"cmp"
	"context"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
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

	kindFormat = `
%s
Is this disk a hard disk or an SSD? Linux cannot be sure: a USB adapter or a disk card can
answer in the place of the disk.
  %s; %s
A hard disk spins: its label gives a speed, as 5400 or 7200 RPM, and you can hear it. An SSD
has nothing that moves.
`

	serialNotice = "The host file gets the name of the disk, which holds its serial number," +
		" and the repository is public."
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
		func(disk machine.Disk) bool { return interview.isTaken(disk.Links) },
	)
	if len(free) == 0 {
		return nil, noDisk(interview.leftOut())
	}

	options := make([]string, 0, len(free))
	for _, disk := range free {
		options = append(options, describe(&disk))
	}

	chosen, askErr := interview.person.Choose(
		ctx, asked.String()+serialNotice+interview.leftOut()+"\n", options,
	)
	if askErr != nil {
		return nil, askErr
	}

	link := free[chosen].Link()
	interview.taken[link] = true
	delete(asked.siblings, typeField)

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
	if found && !interview.isTaken(disk.Links) {
		interview.taken[link] = true

		return link, nil
	}

	message := fmt.Sprintf(missingFormat, link)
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
	case !found || asked.current == disk.Type || asked.known && disk.Type == "":
		return asked.current, nil
	case !asked.known:
		settled := []machine.Disk{disk}
		askErr := interview.settle(ctx, asked.path, settled)

		return settled[0].Type, askErr
	default:
		return interview.correct(ctx, asked, disk.Type)
	}
}

func (interview *Interview) isTaken(links []string) bool {
	return slices.ContainsFunc(links, func(link string) bool { return interview.taken[link] })
}

func (interview *Interview) leftOut() string {
	leftOut := without("no name in "+machine.Links+" is theirs alone", interview.facts.Unnamed)
	if len(interview.facts.DiskCards) > 0 {
		leftOut += "\nDisks not seen: " + undriven(interview.facts.DiskCards)
	}

	return leftOut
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

func (interview *Interview) settle(
	ctx context.Context, where string, disks []machine.Disk,
) error {
	kinds := []string{"hdd", "ssd"}
	options := []string{machine.Kind(kinds[0]), machine.Kind(kinds[1])}
	for position := range disks {
		disk := &disks[position]
		if disk.Type != "" {
			continue
		}
		claim := "it does not say"
		if disk.Claim != "" {
			claim = "it says: " + machine.Kind(disk.Claim)
		}
		chosen, askErr := interview.person.Choose(
			ctx, fmt.Sprintf(kindFormat, where, describe(disk), claim), options,
		)
		if askErr != nil {
			return askErr
		}
		disk.Type = kinds[chosen]
	}

	return nil
}

func (interview *Interview) user(ctx context.Context, asked *question) (any, error) {
	role := schema.Role(asked.siblings)
	enters := role == serverRole || role == cloudRole
	if asked.known && !enters {
		return asked.current, nil
	}

	people, readErr := interview.others.Real(ctx)
	if readErr != nil {
		return nil, readErr
	}
	if enters {
		return interview.entrant(ctx, asked, people)
	}

	names := make([]string, 0, len(people))
	for _, person := range people {
		names = append(names, person.Name)
	}

	return interview.offer(ctx, asked, someoneNew, names, names)
}

func describe(disk *machine.Disk) string {
	shown := disk.String() + ", " + path.Base(disk.Link()) + disk.Contents()
	if disk.Serial {
		return shown
	}

	return shown + " (without the serial number of the disk itself:" +
		" another one in its place can have this name)"
}

func inOrder(names []string) []string {
	first := []string{repositoryField, userField}
	slices.SortStableFunc(names, func(left, right string) int {
		return cmp.Compare(slices.Index(first, right), slices.Index(first, left))
	})

	return names
}

func noDisk(leftOut string) error {
	return fmt.Errorf("%w%s", errNoDisk, leftOut)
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

func without(why string, disks []machine.Disk) string {
	if len(disks) == 0 {
		return ""
	}

	lines := make([]string, 0, len(disks))
	for _, disk := range disks {
		lines = append(lines, "\n  "+disk.String()+", "+disk.Link())
	}

	return "\nLeft out, as " + why + ":" + strings.Join(lines, "")
}
