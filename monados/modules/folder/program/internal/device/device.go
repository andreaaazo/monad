// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package device holds what the folder says of each device that writes it:
// devices/<name>.json, with the public halves of its keys.
//
//nolint:maintidx // Each refusal has its own words.
package device

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Folder is where the devices are, in the folder of the owner.
const Folder = "devices/"

const (
	ending  = ".json"
	version = 1
)

var (
	// ErrKey says that the key of a device is none.
	ErrKey = errors.New("it is no Ed25519 public key")
	// ErrOpens says that what opens for a device is no key.
	ErrOpens = errors.New("it is no post-quantum key of age")
	// ErrVersion says that a newer monadOS wrote the file.
	ErrVersion = errors.New(
		"this monadOS does not know its version: update this machine first",
	)

	key   = regexp.MustCompile(`^ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI[A-P][A-Za-z0-9+/]{42}$`)
	opens = regexp.MustCompile(`^age1pq1[0-9a-z]+$`)
)

// Device is one that may write the folder, or a stick, which only opens a copy of it.
type Device struct {
	// Signs is the public half of the key that signs its changes: a stick has none.
	Signs string `json:"signs,omitempty"`
	// Opens is the public half of the key that opens the copies sealed for it, or none.
	Opens   string `json:"opens,omitempty"`
	Version int    `json:"version"`
}

// New is a device that signs with a key.
func New(signs string) *Device {
	return &Device{Signs: signs, Version: version}
}

// Read is the device that a file says. A field that it does not know belongs to
// a later increment of the same version, and changes nothing of these.
func Read(place string, content []byte) (*Device, error) {
	device := &Device{}
	if err := json.Unmarshal(content, device); err != nil {
		return nil, fmt.Errorf("%s does not read: %w", place, err)
	}
	if device.Version != version {
		return nil, fmt.Errorf("%s has version %d: %w", place, device.Version, ErrVersion)
	}
	if device.Opens != "" && !opens.MatchString(device.Opens) {
		return nil, fmt.Errorf("%s, opens: %w", place, ErrOpens)
	}
	if !key.MatchString(device.Signs) && (device.Signs != "" || device.Opens == "") {
		return nil, fmt.Errorf("%s, signs: %w", place, ErrKey)
	}

	return device, nil
}

// Name is the device of a file, or no name when the file is of none.
func Name(place string) string {
	name, isDevice := strings.CutPrefix(place, Folder)
	name, isFile := strings.CutSuffix(name, ending)
	if !isDevice || !isFile || strings.Contains(name, "/") {
		return ""
	}

	return name
}

// Place is the file of a device.
func Place(name string) string {
	return Folder + name + ending
}

// Content is the file of the device.
func (device *Device) Content() ([]byte, error) {
	content, err := json.MarshalIndent(device, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("the file of a device: %w", err)
	}

	return append(content, '\n'), nil
}
