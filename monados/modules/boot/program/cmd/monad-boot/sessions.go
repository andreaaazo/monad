// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx,wrapcheck // Each fact is read by one function, from the kernel's files.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	administrator = "0"
	asJSON        = "--json=short"
	asValue       = "--value"
	bus           = "org.freedesktop.DBus"
	logind        = "loginctl"
	manager       = "systemctl"
	loginFile     = "sessionid"
	noLogin       = "4294967295"
	self          = "self"
	show          = "show"
	timeout       = 30 * time.Second
)

var errAnswer = errors.New("the bus does not say")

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

func ask(name string, arguments ...string) ([]byte, error) {
	ctx, stop := context.WithTimeout(context.Background(), timeout)
	defer stop()

	program := exec.CommandContext(ctx, name, arguments...)
	program.Stderr = os.Stderr

	text, err := program.Output()
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", name, strings.Join(arguments, " "), err)
	}

	return text, nil
}

func asking(proc string) ([]session, error) {
	logins, err := logins(proc)
	if err != nil {
		return nil, err
	}

	open, err := listed()
	if err != nil {
		return nil, err
	}

	found := make([]session, 0, len(logins))

	for _, login := range logins {
		if !slices.Contains(open, login) {
			continue
		}

		text, showErr := ask(logind, "show-session", "--property=RemoteHost",
			"--property=TimestampMonotonic", "--", login)
		if showErr != nil {
			return nil, showErr
		}

		opened, parseErr := parse(string(text))
		if parseErr != nil {
			return nil, parseErr
		}

		found = append(found, opened)
	}

	return found, nil
}

func listed() ([]string, error) {
	text, err := ask(logind, "list-sessions", asJSON)
	if err != nil {
		return nil, err
	}

	var sessions []struct {
		Session string `json:"session"`
	}

	err = json.Unmarshal(text, &sessions)
	if err != nil {
		return nil, fmt.Errorf("the sessions: %w", err)
	}

	names := make([]string, 0, len(sessions))
	for _, one := range sessions {
		names = append(names, one.Session)
	}

	return names, nil
}

func logins(proc string) ([]string, error) {
	login, err := os.ReadFile(filepath.Join(proc, self, loginFile))
	if string(login) != noLogin {
		return []string{string(login)}, err
	}

	group, err := os.ReadFile(filepath.Join(proc, self, "cgroup"))
	if err != nil {
		return nil, err
	}

	names, err := ask(manager, show, "--property=Refs", asValue, "--",
		filepath.Base(strings.TrimSpace(string(group))))
	if err != nil {
		return nil, err
	}

	var found []string

	for name := range strings.FieldsSeq(string(names)) {
		one, waitErr := waits(proc, name)
		if waitErr != nil {
			return nil, waitErr
		}

		found = append(found, one)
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

func waits(proc, name string) (string, error) {
	text, err := ask("busctl", asJSON, "call", bus, "/org/freedesktop/DBus", bus,
		"GetConnectionCredentials", "s", name)
	if err != nil {
		return "", err
	}

	var answer struct {
		Data []map[string]struct {
			Data json.RawMessage `json:"data"`
		} `json:"data"`
	}

	err = json.Unmarshal(text, &answer)
	if len(answer.Data) != 1 {
		return "", fmt.Errorf("who is %s: %w", name, errors.Join(errAnswer, err))
	}

	who := answer.Data[0]
	if string(who["UnixUserID"].Data) != administrator {
		return noLogin, nil
	}

	login, err := os.ReadFile(filepath.Join(proc, string(who["ProcessID"].Data), loginFile))

	return string(login), err
}
