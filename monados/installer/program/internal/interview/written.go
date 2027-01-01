// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each fault stays explicit.
package interview

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/andreaaazo/monad/monados/installer/program/internal/layout"
	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const (
	emptyFault    = "\nThe host file names no disk of the server."
	missingFormat = "\nNo disk of this machine has the name %s for itself alone." +
		"\nIf it is only unplugged, press Ctrl+C, turn this machine off and plug it in."
	otherKindFormat = "\nThe host file says that %s is of the kind: %s."
	twiceFormat     = "\nThe host file names %s twice."

	unreadFormat = "read the disks: %w: delete " + serverDisks + " from the host file, and the" +
		" installer works them out again"

	chooseAgain = "\nChoose the disks again: what the host file says of them is replaced."
)

func (interview *Interview) fault(current any) (string, error) {
	plan := &layout.Layout{}
	written, encodeErr := json.Marshal(current)
	if encodeErr != nil {
		return "", fmt.Errorf("encode the disks: %w", encodeErr)
	}
	reader := json.NewDecoder(bytes.NewReader(written))
	reader.DisallowUnknownFields()
	if decodeErr := reader.Decode(plan); decodeErr != nil {
		return "", fmt.Errorf(unreadFormat, decodeErr)
	}

	if len(plan.Disks) == 0 {
		return emptyFault, nil
	}

	disks := make([]machine.Disk, 0, len(plan.Disks))
	for _, held := range plan.Disks {
		disk, found := interview.facts.Find(held.Device)
		isSame := func(other machine.Disk) bool { return other.Link() == disk.Link() }
		switch {
		case !found:
			return fmt.Sprintf(missingFormat, held.Device), nil
		case disk.Type != "" && disk.Type != held.Type:
			return fmt.Sprintf(otherKindFormat, disk, machine.Kind(held.Type)), nil
		case slices.ContainsFunc(disks, isSame):
			return fmt.Sprintf(twiceFormat, disk), nil
		}
		disks = append(disks, disk)
	}
	if noRoom := plan.Check(disks); noRoom != "" {
		return "\n" + noRoom, nil
	}

	return interview.faultByBIOS(disks), nil
}
