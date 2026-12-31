// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each check stays explicit; Look names the step that failed.
package remote

import (
	"context"
	"errors"
	"strings"
)

// How ssh ends when sudo asks a password, when cloud-init does not let a user in, when no key of
// the PC enters, and when it reaches no machine of this identity.
const (
	notBySudo   = "exit status 1\n"
	notThisUser = "exit status 142\n"
	refusal     = "Permission denied"
	unreached   = "exit status 255\n"
)

// machine is one system at an address: its user, and the file with the one identity it may show.
type machine struct {
	programs Programs
	address  string
	become   string
	known    string
	user     string
}

// explain adds to a failure the hint for the sign it bears.
func explain(failure error, hints map[string]error) error {
	for sign, hint := range hints {
		if strings.Contains(failure.Error(), sign) {
			return errors.Join(hint, failure)
		}
	}

	return failure
}

// look reads the machine as root.
func (reached *machine) look(ctx context.Context) (facts, error) {
	number, enterErr := reached.read(ctx, "", "id -u")
	if enterErr != nil {
		return nil, explain(enterErr, map[string]error{refusal: errShut, notThisUser: errRoot})
	}
	hints := make(map[string]error)
	if strings.TrimSpace(number) != "0" {
		reached.become = "sudo -n "
		hints[notBySudo] = errNoPrivilege
	}
	printed, readErr := reached.read(ctx, readFacts, "exec sh -s")
	if readErr != nil {
		return nil, explain(readErr, hints)
	}

	return parseFacts(printed), nil
}

// options lets no file of the PC change how ssh enters, and no other identity pass.
func (reached *machine) options() []string {
	return []string{
		"-F", "none", "-o", "BatchMode=yes",
		"-o", "ConnectTimeout=5", "-o", "ServerAliveInterval=5",
		"-o", "GlobalKnownHostsFile=/dev/null", "-o", "HostKeyAlgorithms=" + keyKind,
		"-o", "StrictHostKeyChecking=yes", "-o", "UserKnownHostsFile=" + reached.known,
	}
}

// read runs a script on the machine, no longer than one may stand still.
func (reached *machine) read(ctx context.Context, input, script string) (string, error) {
	limited, stop := context.WithTimeoutCause(ctx, stands, errStill)
	defer stop()
	printed, readErr := reached.programs.Read(limited, input, secureShell, reached.ssh(script)...)

	return string(printed), blame(limited, readErr)
}

// ssh gives the arguments that run a script on the machine.
func (reached *machine) ssh(script string) []string {
	return append(
		reached.options(),
		reached.user+"@"+reached.address, reached.become+"sh -c '"+script+"'",
	)
}
