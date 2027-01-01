// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each refusal has its own words, and a sum never fails.
package device

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"regexp"
)

var (
	// ErrEntrant says that what a new device gives of itself is none of what one gives.
	ErrEntrant = errors.New("what answers is no new device of this monadOS")

	entrant = regexp.MustCompile(
		`\A([A-Za-z0-9](?:[A-Za-z0-9_-]{0,61}[A-Za-z0-9])?)\n(\{\n(?s:.*)\n\}\n)\z`,
	)
)

// Named is a device with its name.
type Named struct {
	*Device

	// Name is the one of its machine.
	Name string
}

// Presents is what a new device gives of itself to one that is in.
func (named *Named) Presents() ([]byte, error) {
	content, err := named.Content()

	return append([]byte(named.Name+"\n"), content...), err
}

// Presented is the device that said this of itself. It comes from a stranger: whatever a new
// device would not write, letter by letter, is refused.
func Presented(said []byte) (*Named, error) {
	parts := entrant.FindSubmatch(said)
	if parts == nil {
		return nil, ErrEntrant
	}
	one, err := Read(Place(string(parts[1])), parts[2])
	if err != nil || one.Meets == "" {
		return nil, ErrEntrant
	}
	named := &Named{Device: one, Name: string(parts[1])}
	same, err := named.Presents()
	if err != nil || !bytes.Equal(same, said) {
		return nil, ErrEntrant
	}

	return named, nil
}

// Identity is what the owner compares on two screens: all that the one that is in and the new
// one say of themselves, keys and names. Who stands between the two makes another.
func Identity(in, comes *Named) (string, error) {
	sum := sha256.New()
	for _, one := range []*Named{in, comes} {
		said, err := one.Presents()
		if err != nil {
			return "", err
		}
		_, err = sum.Write(said)
		if err != nil {
			return "", err
		}
	}

	return "SHA256:" + base64.RawStdEncoding.EncodeToString(sum.Sum(nil)), nil
}
