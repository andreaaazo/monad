// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Names and fixtures are the specification.
package device_test

import (
	"errors"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
)

const key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIME1tQ6XE3Yi7Ai/MDlpOeq4XtNRpQL5tcLXCZ5eJ0MW"

// TestReadsADevice is each file that a folder may hold in devices/.
func TestReadsADevice(t *testing.T) {
	t.Parallel()

	for content, want := range map[string]error{
		`{ "signs": "` + key + `", "version": 1 }`:                nil,
		`{ "later": true, "signs": "` + key + `", "version": 1 }`: nil,
		`{ "signs": "` + key + `", "version": 2 }`:                device.ErrVersion,
		`{ "signs": "` + key + `" }`:                              device.ErrVersion,
		`{ "signs": "` + key + ` me", "version": 1 }`:             device.ErrKey,
		`{ "signs": "ssh-rsa AAAA", "version": 1 }`:               device.ErrKey,
		`{ "version": 1 }`:                                        device.ErrKey,
	} {
		read, err := device.Read("devices/desk.json", []byte(content))
		if !errors.Is(err, want) || err == nil && read.Signs != key {
			t.Errorf("%s: %v, %v", content, read, err)
		}
	}
	if _, err := device.Read("devices/desk.json", nil); err == nil {
		t.Error("an empty file is a device")
	}
}

// TestNamesADevice is the way from a file to its device, and back.
func TestNamesADevice(t *testing.T) {
	t.Parallel()

	for file, want := range map[string]string{
		"devices/desk.json": "desk", "devices/desk.txt": "", "devices/a/desk.json": "",
		"hosts/desk.json": "", device.Place("bed"): "bed",
	} {
		if name := device.Name(file); name != want {
			t.Errorf("%s is of %q, not of %q", file, name, want)
		}
	}
}
