// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package remote reaches the machine of a provider from the PC of its owner.
//
//nolint:maintidx,wrapcheck // Each step stays explicit; Look names the one that failed.
package remote

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	enough     = "It can become a server of monadOS. Nothing was written on it."
	stepFormat = "%s: %w"

	administrator = "root"
	algorithm     = "ed25519"
	keygen        = "ssh-keygen"
	memoryFile    = "memory"
	nameFact      = "name"
	firmwareFact  = "firmware"
	scanner       = "ssh-keyscan"
	secureShell   = "ssh"
)

var (
	errAddress = errors.New("give [USER@]ADDRESS, with an IP address")

	errNoPrivilege = errors.New("the user is not root, and sudo asks them for a password")
	errRoot        = errors.New(
		"this user may not enter: give the one the provider names for its " +
			"Linux, as debian@ADDRESS or ubuntu@ADDRESS",
	)
	errShut = errors.New("the machine refuses your SSH key, or the key has a passphrase " +
		"and no agent holds it (ssh-add)")
	userName = regexp.MustCompile(`^[a-z_][a-z0-9_-]*$`)
)

// Programs runs the programs of the PC.
type Programs interface {
	Read(ctx context.Context, input, name string, arguments ...string) ([]byte, error)
	Send(ctx context.Context, input io.Reader, name string, arguments ...string) error
}

// Person answers the questions.
type Person interface {
	Say(message string) error
	Text(ctx context.Context, question string, check func(answer string) error) (string, error)
}

// Remote reaches machines, and keeps what it knows of each in a folder that only its owner
// reads.
type Remote struct {
	person   Person
	programs Programs
	folder   string
}

// New returns a Remote.
func New(person Person, programs Programs, private string) *Remote {
	return &Remote{person: person, programs: programs, folder: private}
}

// Look tells the person whether the machine at this address can become a server of monadOS, and
// what runs there now. It writes nothing on it, and enters only the machine whose identity the
// person gives.
func (remote *Remote) Look(ctx context.Context, target string) error {
	user, address, parseErr := parse(target)
	if parseErr != nil {
		return parseErr
	}

	return remote.alone(address, func() error {
		if _, _, lookErr := remote.examine(ctx, user, address); lookErr != nil {
			return lookErr
		}

		return remote.person.Say(enough)
	})
}

func (remote *Remote) examine(ctx context.Context, user, address string) (*machine, facts, error) {
	provider, identityErr := remote.identify(ctx, user, address)
	if identityErr != nil {
		return nil, nil, fmt.Errorf(stepFormat, "check the identity of the machine", identityErr)
	}
	found, readErr := provider.look(ctx)
	if readErr != nil {
		return nil, nil, fmt.Errorf(stepFormat, "read the machine", readErr)
	}
	if sayErr := remote.person.Say(found.told(address)); sayErr != nil {
		return nil, nil, sayErr
	}
	if lackErr := found.check(); lackErr != nil {
		return nil, nil, fmt.Errorf(stepFormat, "it cannot become a server of monadOS", lackErr)
	}

	return provider, found, nil
}

func parse(target string) (user, address string, err error) {
	user, address, hasUser := strings.Cut(target, "@")
	if !hasUser {
		user, address = administrator, target
	}
	parsed, addressErr := netip.ParseAddr(address)
	if addressErr != nil || parsed.Zone() != "" || !userName.MatchString(user) {
		return "", "", errAddress
	}

	return user, parsed.String(), nil
}

func (remote *Remote) identify(ctx context.Context, user, address string) (*machine, error) {
	answer := ""
	_, askErr := remote.person.Text(ctx, askIdentity, func(text string) (refused error) {
		answer, refused = typed(text)

		return refused
	})
	if askErr != nil {
		return nil, askErr
	}
	found, scanErr := scan(ctx, remote.programs, address)
	if scanErr != nil {
		return nil, scanErr
	}
	isIt, readErr := found.matches(answer)
	if readErr != nil {
		return nil, readErr
	}
	folder := filepath.Join(remote.folder, address)
	memory := filepath.Join(folder, memoryFile)
	made, noneErr := os.ReadFile(memory) //nolint:gosec // An earlier run wrote it.
	if noneErr == nil && string(made) == found.line(address) {
		return nil, fmt.Errorf("%w:\n"+enterFormat, errRunning, memory, address)
	}
	if !isIt {
		return nil, errStranger
	}
	known, keepErr := found.keep(folder, "provider", address)

	return &machine{
		programs: remote.programs, address: address, known: known, user: user,
	}, keepErr
}
