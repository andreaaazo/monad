// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // As in data.go.
package data

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
)

const because = "%w: %w"

// Host is who a machine is for.
type Host struct {
	Role map[string]any `json:"role"`
	User string         `json:"user"`
}

// Person is what the folder says of one.
type Person struct {
	// Whole is all of it.
	Whole map[string]any
	// Keys are the ones by which they enter the machines.
	Keys map[string]string
}

// Said is what the files of data of a folder say, by the names of their folders.
type Said struct {
	Hosts  map[string]*Host
	People map[string]*Person
	// Unread is why the others do not read, by their places: what is no machine and no person is
	// one of them too.
	Unread map[string]error
}

// takes is what a file says, or why it is no machine and no person.
func (said *Said) takes(file string, content []byte) error {
	name := path.Base(path.Dir(file))
	if strings.HasPrefix(file, hosts) {
		host := &Host{}
		if err := json.Unmarshal(content, host); err != nil {
			return fmt.Errorf(because, ErrForm, err)
		}
		said.Hosts[name] = host

		return nil
	}
	var keys struct {
		Keys map[string]string `json:"sshKeys"`
	}
	person := &Person{Whole: make(map[string]any)}
	err := errors.Join(json.Unmarshal(content, &person.Whole), json.Unmarshal(content, &keys))
	if err != nil {
		return fmt.Errorf(because, ErrForm, err)
	}
	person.Keys, said.People[name] = keys.Keys, person

	return nil
}
