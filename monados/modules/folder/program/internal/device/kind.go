// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each kind has its own words.
package device

import (
	"encoding/json"
	"slices"
)

// Writes is a device that signs changes, in the words of its owner.
const Writes = "a machine that writes the folder"

// Keys is each key of a device that its file says: first the one by which it signs, or none there.
// It
// reads also a file that the program does not know.
func Keys(content []byte) (signs string, others []string) {
	var says struct {
		Meets string `json:"meets"`
		Opens string `json:"opens"`
		Signs string `json:"signs"`
	}
	if json.Unmarshal(content, &says) != nil {
		return "", nil
	}

	return says.Signs, slices.DeleteFunc([]string{says.Meets, says.Opens}, func(key string) bool {
		return key == ""
	})
}

// Kind is what the file of a device says that it is, in the words of its owner. One that this
// program does not read is named too: it may have to go.
func Kind(content []byte) string {
	var says struct {
		Address string `json:"address"`
		Opens   string `json:"opens"`
		Signs   string `json:"signs"`
	}

	err := json.Unmarshal(content, &says)
	switch {
	case err == nil && says.Signs != "":
		return Writes
	case err == nil && says.Address != "":
		return "a server"
	case err == nil && says.Opens != "":
		return "a stick that opens its copies"
	default:
		return "a file that does not read"
	}
}
