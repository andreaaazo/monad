// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package device holds what the folder says of each device that writes it:
// devices/<name>.json, with the public halves of its keys.
//
//nolint:maintidx // Each refusal has its own words.
package device

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Folder is where the devices are, in the folder of the owner.
const Folder = "devices/"

const (
	about   = "%q: %w"
	field   = `\s*"[a-z]+": ?(?:"[^"\\]*"|[0-9]+)\s*`
	ending  = ".json"
	version = 1
)

var (
	// ErrAddress says that nobody can reach a server there.
	ErrAddress = errors.New("it is no address that other machines reach")
	// ErrKey says that the key of a device is none.
	ErrKey = errors.New("it is no Ed25519 public key")
	// ErrMeets says that the key by which a device is met is none.
	ErrMeets = errors.New("it is no public key of WireGuard")
	// ErrName says that nobody can read, or type, the name of a device.
	ErrName = errors.New("its name has what no screen shows")
	// ErrOpens says that what opens for a device is no key.
	ErrOpens = errors.New("it is no post-quantum key of age")
	// ErrPerson says that the person of a device is none.
	ErrPerson = errors.New("it is no login name")
	// ErrServer says that a server has a key of who writes or reads the folder.
	ErrServer = errors.New("a server only carries the folder: it has no key of a device")
	// ErrTwice says that a file may be read in two ways.
	ErrTwice = errors.New("it says one thing twice, or not as monadOS writes it")
	// ErrVersion says that a newer monadOS wrote the file.
	ErrVersion = errors.New(
		"this monadOS does not know its version: update this machine first",
	)

	meets  = regexp.MustCompile(`^[A-Za-z0-9+/]{42}[AEIMQUYcgkosw048]=$`)
	person = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]{0,30}$`)
	key    = regexp.MustCompile(`^ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI[A-P][A-Za-z0-9+/]{42}$`)
	opens  = regexp.MustCompile(`^age1pq1[0-9a-z]+$`)

	named = regexp.MustCompile(`"([a-z]+)":`)
	plain = regexp.MustCompile(`^\{` + field + `(?:,` + field + `)*\}\s*$`)
)

// Device is one that may write the folder, a stick, which only opens a copy of it, or a
// server, which only carries it sealed.
type Device struct {
	// Address is where a server is, and nothing on any other.
	Address string `json:"address,omitempty"`
	// Identity is the public half of the key by which a server shows that it is the one.
	Identity string `json:"identity,omitempty"`
	// Meets is the public half of the key by which the others meet it, or nothing on one
	// that none meets.
	Meets string `json:"meets,omitempty"`
	// Opens is the public half of the key that opens what is sealed for it, or nothing.
	Opens string `json:"opens,omitempty"`
	// Person is who uses it, as the others enter it.
	Person string `json:"person,omitempty"`
	// Signs is the public half of the key that signs its changes: a stick and a server have
	// none.
	Signs   string `json:"signs,omitempty"`
	Version int    `json:"version"`
}

// Read is the device that a file says. A field that it does not know belongs to
// a later increment of the same version, and changes nothing of these.
func Read(place string, content []byte) (*Device, error) {
	if !utf8.ValidString(place) || strings.ContainsFunc(place, isHidden) {
		return nil, fmt.Errorf(about, place, ErrName)
	}
	device := &Device{}
	if err := json.Unmarshal(content, device); err != nil {
		return nil, fmt.Errorf("%s does not read: %w", place, err)
	}
	if device.Version != version {
		return nil, fmt.Errorf("%s has version %d: %w", place, device.Version, ErrVersion)
	}
	if !isPlain(content) {
		return nil, fmt.Errorf("%s: %w", place, ErrTwice)
	}
	checks := []func() error{device.keys, device.met}
	if device.Address != "" {
		checks = []func() error{device.server}
	}
	for _, check := range checks {
		if err := check(); err != nil {
			return nil, fmt.Errorf("%s, %w", place, err)
		}
	}

	return device, nil
}

// CheckMeets says whether a public key of WireGuard is one.
func CheckMeets(public string) error {
	if !meets.MatchString(public) {
		return fmt.Errorf(about, public, ErrMeets)
	}

	return nil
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
	device.Version = version
	content, err := json.MarshalIndent(device, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("the file of a device: %w", err)
	}

	return append(content, '\n'), nil
}

// Differs is each thing by which two devices are not the same one: who signs, opens or is met, and
// where a server is.
func (device *Device) Differs(other *Device) []string {
	one, two := device.Goes(), other.Goes()

	return slices.DeleteFunc(slices.Sorted(maps.Keys(one)), func(field string) bool {
		return one[field] == two[field]
	})
}

// Goes is what the others go by, of a device, each under the name of its field.
func (device *Device) Goes() map[string]string {
	return map[string]string{
		"address": device.Address, "identity": device.Identity, "meets": device.Meets,
		"opens": device.Opens, "signs": device.Signs,
	}
}

// Key is what makes a device the one that it is: the key that it signs by, or that of a stick. A
// server has none.
func (device *Device) Key() string { return cmp.Or(device.Signs, device.Opens) }

// Same says whether two devices that write have the same keys and the same person.
func (device *Device) Same(other *Device) bool {
	return device.Meets == other.Meets && device.Opens == other.Opens &&
		device.Person == other.Person && device.Signs == other.Signs
}

// keys says what is wrong with the keys that sign and open, or nothing. Who is met signs: it
// enters by that key.
func (device *Device) keys() error {
	if device.Opens != "" && !opens.MatchString(device.Opens) {
		return fmt.Errorf("opens: %w", ErrOpens)
	}
	if !key.MatchString(device.Signs) && (device.Signs+device.Meets != "" || device.Opens == "") {
		return fmt.Errorf("signs: %w", ErrKey)
	}

	return nil
}

// met says what is wrong with how the others meet the device, or nothing.
func (device *Device) met() error {
	if device.Meets == "" {
		return nil
	}
	if err := CheckMeets(device.Meets); err != nil {
		return fmt.Errorf("meets: %w", err)
	}
	if !person.MatchString(device.Person) {
		return fmt.Errorf("person: %w", ErrPerson)
	}

	return nil
}

// server says what is wrong with a server, or nothing.
func (device *Device) server() error {
	address, err := netip.ParseAddr(device.Address)
	if err != nil || address.Zone() != "" || address.IsUnspecified() || address.IsMulticast() ||
		address.IsLinkLocalUnicast() {
		err = ErrAddress
	} else if device.Meets+device.Opens+device.Signs != "" {
		err = ErrServer
	}
	if err != nil {
		return fmt.Errorf("address: %w", err)
	}
	if !key.MatchString(device.Identity) {
		return fmt.Errorf("identity: %w", ErrKey)
	}

	return nil
}

func isHidden(letter rune) bool { return !unicode.IsPrint(letter) }

// isPlain says whether a file says each thing once, as we write it. Nix reads some of them by their
// words, and no file that is otherwise: modules/folder/devices.nix.
func isPlain(content []byte) bool {
	const most = 8192

	if len(content) >= most {
		return false
	}
	seen := make(map[string]bool)
	for _, field := range named.FindAllSubmatch(content, -1) {
		if seen[string(field[1])] {
			return false
		}
		seen[string(field[1])] = true
	}

	return plain.Match(content)
}
