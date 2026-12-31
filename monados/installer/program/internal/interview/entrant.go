// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // The offer stays explicit; group names the field.
package interview

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
)

const (
	keyWords = 2

	entrantNotice = `They enter from their own computer, with an SSH key and no password.
Compare the number of the key with the one that this command gives there:
  ssh-keygen -l -f ~/.ssh/id_ed25519.pub
`
	keySteps = `
On your PC:
1. If you have no key, make one: ssh-keygen -t ed25519
2. In monados/people/<your name>/person.nix write the first two words of the .pub file it made,
   between the braces of the file: { sshKeys.laptop = "ssh-ed25519 AAAA..."; }
3. `

	isoStep = "Build the ISO again, and write it on this stick"
	pcStep  = "Run this command again"
)

var (
	errKey    = errors.New("is not an SSH key")
	errClosed = errors.New(
		"the person in the host file has no SSH key here, and could not enter the server",
	)
	errNobody = errors.New("nobody here can enter a server: no real person has an SSH key")
)

func (interview *Interview) entrant(
	ctx context.Context, asked *question, people []Person,
) (any, error) {
	names, options, keyErr := numbered(people)
	if keyErr != nil {
		return nil, keyErr
	}
	if asked.known {
		position := slices.Index(names, fmt.Sprint(asked.current))
		if position < 0 {
			return nil, shutOut(errClosed, asked.siblings)
		}

		return asked.current, interview.person.Say(
			"\n" + asked.path + ": " + options[position] + "\n" + entrantNotice,
		)
	}
	if len(names) == 0 {
		return nil, shutOut(errNobody, asked.siblings)
	}

	chosen, askErr := interview.person.Choose(ctx, asked.String()+entrantNotice, options)

	return names[chosen], askErr
}

func fingerprint(key string) (string, error) {
	words := strings.Fields(key)
	if len(words) < keyWords {
		return "", errKey
	}
	content, decodeErr := base64.StdEncoding.DecodeString(words[1])
	if decodeErr != nil {
		return "", fmt.Errorf("%w: %w", errKey, decodeErr)
	}
	digest := sha256.Sum256(content)

	return "SHA256:" + base64.RawStdEncoding.EncodeToString(digest[:]), nil
}

// shutOut adds how a person gets a key in, up to the step that brings it here.
func shutOut(cause error, host map[string]any) error {
	last := isoStep
	if schema.Role(host) == cloudRole {
		last = pcStep
	}

	return fmt.Errorf("%w.%s%s", cause, keySteps, last)
}

func numbered(people []Person) (names, options []string, err error) {
	for _, person := range people {
		if len(person.Keys) == 0 {
			continue
		}
		numbers := []string{person.Name}
		for _, name := range slices.Sorted(maps.Keys(person.Keys)) {
			number, numberErr := fingerprint(person.Keys[name])
			if numberErr != nil {
				return nil, nil, fmt.Errorf("sshKeys.%s of %s %w", name, person.Name, numberErr)
			}
			numbers = append(numbers, name+" "+number)
		}
		names, options = append(names, person.Name), append(options, strings.Join(numbers, ", "))
	}

	return names, options, nil
}
