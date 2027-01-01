// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each kind has its own words.
package device

import "encoding/json"

// Writes is a device that signs changes, in the words of its owner.
const Writes = "a machine that writes the folder"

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
