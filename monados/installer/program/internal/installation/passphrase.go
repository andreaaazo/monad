// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; follow names the step that failed.
package installation

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
)

const (
	clearScreen = "\x1b[H\x1b[2J\x1b[3J"
	groups      = 8
	groupSize   = 8
	letters     = "cbdefghijklnrtuv"

	suggestedGroups = 5
	suggestedSize   = 4
)

// how a passphrase is shown, and what joins its groups on the screen and in the file.
type passphrase struct {
	format, between, kept string
}

const passphraseFormat = `
The recovery passphrase of this server. It opens the disks when the USB stick is lost or
broken: with neither of them nobody can, and all they hold is gone.
Write it on paper now, and keep it away from the server. It is never shown again.

  %s

Press Enter once it is written. The screen is then cleared, and two of its eight groups are
asked: `

const cloudPassphraseFormat = `
The passphrase of the disk of this server, 64 letters. After every restart you type them on the
console of the provider, with no space. Nothing else opens the disk: lost, all it holds is gone.
Who has them and a copy of the disk, of any day, reads it all.
Write it on paper now, and use it nowhere else. It is never shown again.

  %s

Press Enter once it is written. The screen is then cleared, and two of its eight groups are
asked: `

const groupFormat = `
From your paper, group %d of the passphrase.
Answer: `

const diskPassphraseFormat = `
The passphrase of %[1]s, which each start asks. Nobody can guess this one:

  %[2]s

Write it on paper now, and keep it away from this machine: once you typed it, it is never shown
again. Type it, with or without the spaces, or another of your own, of %[3]d letters and digits or
more, where you may put spaces`

const (
	suggestedText = "\nEach start asks for the passphrase that you wrote: type it there in" +
		" small letters and with no space."
	ownText = "\nEach start asks for your own passphrase, not for the one that was shown:" +
		" type it there as you did now, with its spaces if it has any."
)

var (
	errOtherPassphrase = errors.New("use letters with no accent, digits and spaces alone: a start" +
		" may not take the other keys")
	errShortPassphrase = errors.New("it is too short: who takes the disk can try every short one")
)

var errOtherGroup = errors.New("that is not the group that was shown: here is the passphrase again")

func (todo *job) givePassphrase(ctx context.Context) error {
	written := drawPassphrase(groups, groupSize)
	way := passphrase{format: passphraseFormat, between: "-", kept: "-"}
	if todo.plan.Server == nil {
		way = passphrase{format: cloudPassphraseFormat, between: " "}
	}
	shown := fmt.Sprintf(way.format, strings.Join(written, way.between))
	for {
		askErr := todo.showPassphrase(ctx, shown, written)
		if errors.Is(askErr, errOtherGroup) {
			askErr = todo.person.Say(errOtherGroup.Error())
		} else if askErr == nil {
			return os.WriteFile(
				todo.plan.Recovery, []byte(strings.Join(written, way.kept)), logFile,
			)
		}
		if askErr != nil {
			return askErr
		}
	}
}

func (todo *job) showPassphrase(ctx context.Context, shown string, written []string) error {
	take := func(string) error { return nil }
	if _, readErr := todo.person.Text(ctx, shown, take); readErr != nil {
		return readErr
	}
	if sayErr := todo.person.Say(clearScreen); sayErr != nil {
		return sayErr
	}

	asked := draw(2)
	first := int(asked[0]) % groups
	second := (first + 1 + int(asked[1])%(groups-1)) % groups
	for _, group := range []int{first, second} {
		typed, askErr := todo.person.Text(ctx, fmt.Sprintf(groupFormat, group+1), take)
		if askErr != nil {
			return askErr
		}
		if !strings.EqualFold(typed, written[group]) {
			return errOtherGroup
		}
	}

	return nil
}

// askPassphrase suggests one for the disks of a workstation, and takes another that is long enough.
// A start takes it as it is typed, so the screen says whether its spaces are a part of it.
func (todo *job) askPassphrase(ctx context.Context) error {
	if todo.plan.Server != nil {
		return nil
	}

	named := "the disk of " + todo.host
	if len(todo.plan.Disks) > 1 {
		named = "the disks of " + todo.host + ", the same for each"
	}
	suggested := drawPassphrase(suggestedGroups, suggestedSize)
	question := fmt.Sprintf(
		diskPassphraseFormat, named, strings.Join(suggested, " "), leastPassword,
	)
	typed, askErr := todo.askUntil(ctx, question, checkPassphrase)
	if askErr != nil {
		return askErr
	}

	told := ownText
	if whole := strings.Join(suggested, ""); strings.EqualFold(unspaced(typed), whole) {
		typed, told = whole, suggestedText
	}
	todo.passphrase = typed

	return todo.person.Say(clearScreen + told)
}

func checkPassphrase(typed string) error {
	switch {
	case !regexp.MustCompile(`^[A-Za-z0-9 ]*$`).MatchString(typed):
		return errOtherPassphrase
	case len(unspaced(typed)) < leastPassword:
		return errShortPassphrase
	default:
		return nil
	}
}

func unspaced(typed string) string { return strings.Join(strings.Fields(typed), "") }

func drawPassphrase(parts, size int) []string {
	drawn := draw(parts * size)

	written := make([]string, 0, parts)
	for group := range slices.Chunk(drawn, size) {
		for position, random := range group {
			group[position] = letters[int(random)%len(letters)]
		}
		written = append(written, string(group))
	}

	return written
}

func draw(size int) []byte {
	drawn := make([]byte, size)
	//nolint:errcheck,revive // It never fails: without randomness Go ends the program.
	rand.Read(drawn)

	return drawn
}
