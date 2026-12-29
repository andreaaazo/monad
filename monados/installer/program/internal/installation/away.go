// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each step stays explicit.
package installation

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

const (
	awayText = `A disk of the server is out, and may still let them in. The stick of the key is not
here, or does not read, so it gets no new key, and that disk can start alone with it: never start
the server from it alone. It takes this version once it is back beside the others.
`
	outFormat = "OUT:\n%s"
)

func (todo *job) listAway() []string {
	var away []string
	for index, disk := range todo.plan.Server.Layout.Disks {
		found, isHere := todo.facts.Find(disk.Device)
		if todo.uses(index) || isHere && slices.Contains(todo.spared, found.Details) {
			continue
		}
		name := path.Base(disk.Device) + ", not here"
		if isHere {
			name = found.String() + ", " + path.Base(disk.Device)
		}
		away = append(away, fmt.Sprintf("  disk %d: %s\n", index+1, name))
	}

	return away
}

func (todo *job) tellAway() string {
	away := todo.listAway()
	switch {
	case len(away) == 0:
		return ""
	case todo.isRekeying:
		return fmt.Sprintf(outFormat, strings.Join(away, "")) + rekeyText
	default:
		return fmt.Sprintf(outFormat, strings.Join(away, "")) + awayText
	}
}
