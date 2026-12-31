// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Decoding is one step.
package installation

import (
	"encoding/json"
	"fmt"

	"github.com/andreaaazo/monad/monados/installer/program/internal/interview"
	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
)

// Image is what the ISO says of itself.
type Image struct {
	Choices      interview.Choices `json:"choices"`
	Folders      map[string]string `json:"folders"`
	Installed    *Installed        `json:"installed"`
	Person       *schema.Field     `json:"person"`
	Schema       *schema.Field     `json:"schema"`
	Arrays       string            `json:"arrays"`
	Code         string            `json:"code"`
	Data         string            `json:"data"`
	KeyMap       string            `json:"keyMap"`
	MicrosoftKEK string            `json:"microsoftKek"`
	Nixpkgs      string            `json:"nixpkgs"`
	Redact       string            `json:"redact"`
	Release      string            `json:"release"`
	Revision     string            `json:"revision"`
	Volume       string            `json:"volume"`
}

// Installed says where an installed machine keeps its system and the keys of its boot.
type Installed struct {
	Label      string  `json:"label"`
	Keys       string  `json:"keys"`
	Name       string  `json:"name"`
	Repository string  `json:"repository"`
	Mounts     []Mount `json:"mounts"`
}

// Mount is a part of that disk.
type Mount struct {
	Device  string `json:"device"`
	Options string `json:"options"`
	Path    string `json:"path"`
}

// Decode reads the file the ISO wrote of itself.
func Decode(content []byte) (*Image, error) {
	image := &Image{}
	if decodeErr := json.Unmarshal(content, image); decodeErr != nil {
		return nil, fmt.Errorf("read what the ISO says of itself: %w", decodeErr)
	}

	return image, nil
}
