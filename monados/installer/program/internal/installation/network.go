// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; walk names the step that failed.
package installation

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// NetworkCredential names the static addresses of a cloud server, in the system in its memory:
// systemd makes of it a file of systemd-networkd, and the server keeps that file.
const NetworkCredential = "network.network.50-provider"

const (
	credentials  = "run/credentials/@system/"
	changeAnswer = "change"
	keepAnswer   = "keep"

	changeFormat = `
The static addresses of the server, until now:
%sThose that cloud reach found:
%sA rescue system may hide some. Compare them with the page of the provider, and type keep to leave
the first ones, or change to take the second: `
)

var (
	errKeepOrChange = errors.New("type keep or change")
	errOtherCard    = errors.New("no network card here has the MAC address of the first ones")
)

// readNetwork takes the static addresses that cloud reach found. With none, DHCP gives them.
func (todo *job) readNetwork(context.Context) error {
	content, readErr := fs.ReadFile(todo.paths.System, credentials+NetworkCredential)
	if errors.Is(readErr, fs.ErrNotExist) {
		return nil
	}
	todo.network = content

	return readErr
}

// compareNetwork asks before the addresses change: a rescue system that asks DHCP looks the same as
// a server that has moved to it.
func (todo *job) compareNetwork(ctx context.Context) error {
	held, readErr := os.ReadFile(filepath.Join(todo.paths.Target, todo.plan.Network))
	if readErr != nil && !errors.Is(readErr, fs.ErrNotExist) {
		return readErr
	}
	if bytes.Equal(held, todo.network) {
		return nil
	}
	answer, askErr := todo.person.Text(
		ctx, fmt.Sprintf(changeFormat, tellNetwork(held), tellNetwork(todo.network)),
		func(answer string) error {
			switch {
			case answer == keepAnswer && !todo.hasCard(held):
				return errOtherCard
			case answer == keepAnswer, answer == changeAnswer:
				return nil
			default:
				return errKeepOrChange
			}
		},
	)
	if answer == keepAnswer {
		todo.network = held
	}

	return askErr
}

// hasCard tells whether the card that a file names is in this machine: a server made from a copy
// of another has a card of its own.
func (todo *job) hasCard(file []byte) bool {
	//nolint:errcheck // The pattern is right, and no card is an answer.
	cards, _ := fs.Glob(todo.paths.System, "sys/class/net/*/address")

	return len(file) == 0 || slices.ContainsFunc(cards, func(card string) bool {
		address, readErr := fs.ReadFile(todo.paths.System, card)

		return readErr == nil && bytes.Contains(file, append([]byte("MACAddress="), address...))
	})
}

// tellNetwork quotes what a file says, so that it cannot write on the terminal of the person.
func tellNetwork(file []byte) string {
	if len(file) == 0 {
		return "  none: DHCP gives them\n"
	}
	told := make([]string, 0)
	for line := range strings.Lines(string(file)) {
		name, value, _ := strings.Cut(strings.TrimSpace(line), "=")
		if name == "MACAddress" || name == "Address" || name == "Gateway" {
			told = append(told, "  "+name+" "+strings.Trim(strconv.Quote(value), `"`)+"\n")
		}
	}

	return strings.Join(told, "")
}

// writeNetwork leaves the addresses where the server reads them at each start, by
// systemd-networkd, which is not root.
func (todo *job) writeNetwork(context.Context) error {
	file := filepath.Join(todo.paths.Target, todo.plan.Network)
	//nolint:gosec // systemd-networkd reads it.
	folderErr := os.MkdirAll(filepath.Dir(file), publicFolder)

	return errors.Join(folderErr, replace(file, todo.network, publicFile))
}
