// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package firmware reads the keys of Secure Boot, and says whether those of the machine
// can join them.
//
//nolint:maintidx // Each list is read by one explicit function.
package firmware

import (
	"crypto/x509"
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"slices"
)

// PK, KEK, Allowed and Forbidden name the lists of keys that the firmware holds.
const (
	PK        = "PK"
	KEK       = "KEK"
	Allowed   = "db"
	Forbidden = "dbx"
)

const (
	folder     = "sys/firmware/efi/efivars/"
	global     = "-8be4df61-93ca-11d2-aa0d-00e098032b8c"
	images     = "-d719b2cb-3d3a-4596-a3bc-dad00e67656f"
	attributes = 4
	readFormat = "read %s: %w"
)

const (
	kindSize   = 16
	headerSize = 28
	hashSize   = 48
	ownerSize  = 16
	wordSize   = 4
)

const (
	certificates = "\xa1\x59\xc0\xa5\xe4\x94\xa7\x4a\x87\xb5\xab\x15\x5c\x2b\xf0\x72"
	hashes       = "\x26\x16\xc4\xc1\x4c\x50\x92\x40\xac\xa9\x41\xf9\x36\x93\x43\x28"
)

const (
	microsoft2011 = "Microsoft Corporation KEK CA 2011"
	microsoft2023 = "Microsoft Corporation KEK 2K CA 2023"
	sbctlDB       = "Database Key"
	sbctlKEK      = "Key Exchange Key"
)

var (
	errList     = errors.New("it is not a list of keys")
	errVariable = errors.New("the variable is too short")
)

// State says what the firmware does with a new key.
type State int

const (
	// Absent has no Secure Boot.
	Absent State = iota
	// Foreign holds a list that sbctl refuses, or cuts when it writes it back.
	Foreign
	// Locked takes none, since it is not in Setup Mode.
	Locked
	// Enrolled takes none either, and already holds those of this machine.
	Enrolled
	// Emptied takes it, but lost the keys of its maker.
	Emptied
	// Ready takes it beside the keys of its maker.
	Ready
)

// Keys is what the firmware holds for Secure Boot.
type Keys struct {
	Held      map[string]bool
	Lists     map[string][]byte
	State     State
	Former    bool
	Microsoft bool
}

type entry struct {
	content string
	name    string
}

// Read reads the keys of the firmware whose variables are under root. Own gives the
// certificates of this machine by the list they belong to, and Held says which lists have
// theirs. Former says that another monadOS left its keys, and Microsoft that the KEK trusts
// Microsoft and lacks its key of 2023.
func Read(root fs.FS, own map[string][]byte) (*Keys, error) {
	mode, modeErr := variable(root, "SetupMode"+global)
	if modeErr != nil {
		return nil, fmt.Errorf("read SetupMode: %w", modeErr)
	}
	if mode == nil {
		return &Keys{}, nil
	}

	keys := &Keys{
		Held: make(map[string]bool), Lists: make(map[string][]byte), State: Ready,
	}
	if !slices.Equal(mode, []byte{1}) {
		keys.State = Locked
	}
	found := make(map[string][]entry)
	for name, file := range map[string]string{
		KEK: KEK + global, Allowed: Allowed + images, Forbidden: Forbidden + images,
	} {
		list, listErr := variable(root, file)
		if listErr != nil {
			return nil, fmt.Errorf(readFormat, name, listErr)
		}
		entries, entriesErr := entriesOf(list)
		if entriesErr != nil && keys.State != Locked {
			return nil, fmt.Errorf(readFormat, name, entriesErr)
		}
		keys.Lists[name], found[name] = list, entries
	}
	keys.judge(found, own)

	return keys, nil
}

func (keys *Keys) judge(found map[string][]entry, own map[string][]byte) {
	for name, certificate := range own {
		others := slices.DeleteFunc(slices.Clone(found[name]), func(one entry) bool {
			return one.content == string(certificate)
		})
		keys.Held[name] = len(others) < len(found[name])
		found[name] = others
	}

	emptied := len(found[Allowed]) == 0 || len(found[Forbidden]) == 0
	keys.State = keys.settle(emptied)
	keys.Former = slices.ContainsFunc(slices.Concat(found[KEK], found[Allowed]), ofMonadOS)
	keys.Microsoft = holds(found[KEK], microsoft2011) && !holds(found[KEK], microsoft2023)
}

func (keys *Keys) settle(emptied bool) State {
	switch {
	case keys.State == Locked && keys.Held[Allowed] && keys.Held[KEK]:
		return Enrolled
	case !keepable(keys.Lists[KEK]) || !keepable(keys.Lists[Allowed]):
		return Foreign
	case keys.State == Ready && emptied:
		return Emptied
	default:
		return keys.State
	}
}

func entriesOf(lists []byte) ([]entry, error) {
	var entries []entry
	for len(lists) > 0 {
		contents, whole := contentsOf(lists)
		if whole == 0 {
			return nil, errList
		}
		for _, content := range contents {
			entries = append(entries, entry{
				content: string(content[ownerSize:]), name: nameOf(content[ownerSize:]),
			})
		}
		lists = lists[whole:]
	}

	return entries, nil
}

func contentsOf(lists []byte) (contents [][]byte, whole int) {
	if len(lists) < headerSize {
		return nil, 0
	}
	whole = size(lists, 0)
	start, each := headerSize+size(lists, 1), size(lists, 2)
	if whole > len(lists) || start > whole {
		return nil, 0
	}
	if start == whole {
		return nil, whole
	}
	if each <= ownerSize || (whole-start)%each != 0 {
		return nil, 0
	}

	return slices.Collect(slices.Chunk(lists[start:whole], each)), whole
}

func holds(entries []entry, name string) bool {
	return slices.ContainsFunc(entries, func(one entry) bool { return one.name == name })
}

func keepable(lists []byte) bool {
	for len(lists) > 0 {
		_, whole := contentsOf(lists)
		if whole == 0 {
			return true
		}
		kind := string(lists[:kindSize])
		known := kind == certificates || kind == hashes && size(lists, 2) == hashSize
		if !known || size(lists, 1) != 0 {
			return false
		}
		lists = lists[whole:]
	}

	return true
}

func nameOf(content []byte) string {
	certificate, parseErr := x509.ParseCertificate(content)
	if parseErr != nil {
		return ""
	}

	return certificate.Subject.CommonName
}

func ofMonadOS(one entry) bool {
	return one.name == sbctlDB || one.name == sbctlKEK
}

func size(lists []byte, position int) int {
	return int(binary.LittleEndian.Uint32(lists[kindSize+position*wordSize:]))
}

func variable(root fs.FS, name string) ([]byte, error) {
	content, readErr := fs.ReadFile(root, folder+name)
	if errors.Is(readErr, fs.ErrNotExist) {
		return nil, nil
	}
	if readErr != nil {
		return nil, fmt.Errorf("read the variable: %w", readErr)
	}
	if len(content) < attributes {
		return nil, errVariable
	}

	return content[attributes:], nil
}
