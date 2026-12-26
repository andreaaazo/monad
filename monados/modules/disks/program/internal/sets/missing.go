// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Declared names the layout, and the version comes with it.
package sets

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

// Missing names each disk that a set of one of the known versions holds now, and that the
// chosen one does not declare. A version with no layout declares none.
func (host *Host) Missing(chosen string, known ...string) ([]string, error) {
	machine := look(host.Files, host.Namer)
	next, readErr := host.layout(chosen)
	if readErr != nil {
		return nil, readErr
	}
	var missing []string
	for _, version := range known {
		layout, layoutErr := host.layout(version)
		if layoutErr != nil {
			return nil, layoutErr
		}
		for place := range layout.Disks {
			held := &layout.Disks[place]
			if slices.ContainsFunc(layout.parts(held), machine.holds) &&
				!slices.Contains(missing, held.Device) && !machine.declares(next, held.Device) {
				missing = append(missing, held.Device)
			}
		}
	}

	return missing, machine.failure
}

func (host *Host) layout(version string) (*Layout, error) {
	files, nameErr := fs.Sub(host.Files, strings.TrimPrefix(version, "/"))
	if nameErr != nil {
		return nil, nameErr
	}
	layout, readErr := Declared(files)
	if errors.Is(readErr, fs.ErrNotExist) {
		return &Layout{}, nil
	}
	if readErr != nil {
		return nil, fmt.Errorf("the version %s: %w", version, readErr)
	}

	return layout, nil
}

func (machine *server) declares(layout *Layout, device string) bool {
	held, _ := machine.target(device)

	return slices.ContainsFunc(layout.Disks, func(other disk) bool {
		name, present := machine.target(other.Device)

		return other.Device == device || present && name == held
	})
}
