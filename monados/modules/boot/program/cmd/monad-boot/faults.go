// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each fact is read by one function, and systemd's errors name it.
package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/boot/program/internal/running"
)

const retried = "auto-restart"

type fault struct {
	Name  string `json:"unit"`
	State string `json:"sub"`
}

func (one fault) failed() (bool, error) {
	if one.State != retried {
		return true, nil
	}

	status, err := ask(manager, show, "--property=ExecMainStatus", asValue, "--", one.Name)

	return strings.TrimSpace(string(status)) != "0", err
}

func faults() ([]string, error) {
	text, err := ask(manager, "list-units", "--state=failed,"+retried, "--output=json")
	if err != nil {
		return nil, err
	}

	var listed []fault

	err = json.Unmarshal(text, &listed)
	if err != nil {
		return nil, fmt.Errorf("the failed units: %w", err)
	}

	var found []string

	for _, one := range listed {
		failed, showErr := one.failed()
		if showErr != nil {
			return nil, showErr
		}

		if failed {
			found = append(found, one.Name)
		}
	}

	return found, nil
}

func (server server) before() error {
	current, err := server.current()
	if err != nil {
		return err
	}

	kept, err := server.keeps(current)
	if err != nil || !kept {
		return err
	}

	err = running.Forget(server.root)
	if err != nil {
		return fmt.Errorf("forget which units failed: %w", err)
	}

	found, err := server.failing()
	if err != nil {
		return err
	}

	err = running.Fail(server.root, found)
	if err != nil {
		return fmt.Errorf("keep which units fail: %w", err)
	}

	return nil
}

func (server server) failing() ([]string, error) {
	found, err := server.faults()
	if err != nil {
		return nil, fmt.Errorf("find which units fail: %w", err)
	}

	return found, nil
}

func (server server) sound(version string) error {
	found, err := server.failing()
	if err != nil {
		return err
	}

	before, err := running.Failed(server.root)
	if err != nil {
		return fmt.Errorf("read which units failed before: %w", err)
	}

	broken := slices.DeleteFunc(slices.Clone(found), func(one string) bool {
		return slices.Contains(before, one)
	})
	if len(broken) > 0 {
		return fmt.Errorf(breaks, errRefused, version, strings.Join(broken, ", "))
	}

	if len(found) == 0 {
		return nil
	}

	_, err = fmt.Fprintf(server.talk, forgives, strings.Join(found, ", "))

	return err
}
