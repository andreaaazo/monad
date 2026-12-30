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
	"slices"
	"strings"
)

const (
	clearScreen = "\x1b[H\x1b[2J\x1b[3J"
	groups      = 8
	groupSize   = 8
	letters     = "cbdefghijklnrtuv"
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

var errOtherGroup = errors.New("that is not the group that was shown: here is the passphrase again")

func (todo *job) givePassphrase(ctx context.Context) error {
	written := drawPassphrase()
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

func drawPassphrase() []string {
	drawn := draw(groups * groupSize)

	written := make([]string, 0, groups)
	for group := range slices.Chunk(drawn, groupSize) {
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
