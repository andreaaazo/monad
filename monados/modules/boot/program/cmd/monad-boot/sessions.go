// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each fact is read by one explicit function, which names it.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"
)

const timeout = 30 * time.Second

type session struct {
	host   string
	opened time.Duration
}

func (one session) proves(since time.Duration, own []net.Addr) bool {
	host, err := netip.ParseAddr(one.host)
	host = host.Unmap().WithZone("")

	return err == nil && one.opened > since && !host.IsLoopback() &&
		!slices.ContainsFunc(own, func(network net.Addr) bool {
			return strings.HasPrefix(network.String(), host.String()+"/")
		})
}

func loginctl(arguments ...string) ([]byte, error) {
	ctx, stop := context.WithTimeout(context.Background(), timeout)
	defer stop()

	//nolint:gosec // The words are those of this file, and the names that logind gave.
	program := exec.CommandContext(ctx, "loginctl", arguments...)
	program.Stderr = os.Stderr

	text, err := program.Output()
	if err != nil {
		return nil, fmt.Errorf("loginctl %s: %w", strings.Join(arguments, " "), err)
	}

	return text, nil
}

func sessions() ([]session, error) {
	text, err := loginctl("list-sessions", "--json=short")
	if err != nil {
		return nil, err
	}

	var listed []struct {
		Session string `json:"session"`
	}

	err = json.Unmarshal(text, &listed)
	if err != nil {
		return nil, fmt.Errorf("the sessions: %w", err)
	}

	found := make([]session, 0, len(listed))

	for _, one := range listed {
		text, err = loginctl("show-session", "--property=RemoteHost",
			"--property=TimestampMonotonic", "--", one.Session)
		if err != nil {
			continue
		}

		opened, parseErr := parse(string(text))
		if parseErr != nil {
			return nil, parseErr
		}

		found = append(found, opened)
	}

	return found, nil
}

func parse(text string) (session, error) {
	fields := make(map[string]string)

	for line := range strings.Lines(text) {
		name, value, _ := strings.Cut(strings.TrimSpace(line), "=")
		fields[name] = value
	}

	opened, err := strconv.ParseInt(fields["TimestampMonotonic"], 10, 64)
	if err != nil {
		return session{}, fmt.Errorf("when a session opened: %w", err)
	}

	return session{fields["RemoteHost"], time.Duration(opened) * time.Microsecond}, nil
}
