// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Names and fixtures are the specification.
package device_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
)

const (
	key    = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIME1tQ6XE3Yi7Ai/MDlpOeq4XtNRpQL5tcLXCZ5eJ0MW"
	meets  = "ZGVzayBkZXNrIGRlc2sgZGVzayBkZXNrIGRlc2sgZGU="
	rest   = `"signs": "` + key + `", "version": 1 }`
	sealed = "age1pq1cujr0xzh4dec5vfrpj68"
)

// TestReadsADevice is each file that a folder may hold in devices/.
func TestReadsADevice(t *testing.T) {
	t.Parallel()

	stick := `"opens": "` + sealed + `", `
	other := strings.Replace(key, "AAAAI", "AAAAIA", 1)[:len(key)]
	for content, want := range map[string]error{
		`{ "signs": "` + key + `", "version": 1 }`:                           nil,
		`{ "later": 1, "signs": "` + key + `", "version": 1 }`:               nil,
		`{ "later": true, "signs": "` + key + `", "version": 1 }`:            device.ErrTwice,
		`{ "later": "` + strings.Repeat("x", 8192) + `", ` + rest:            device.ErrTwice,
		`{ "signs": "` + key + `", "version": 2 }`:                           device.ErrVersion,
		`{ "signs": "` + key + `", "signs": "", ` + stick + rest:             device.ErrTwice,
		`{ "signs": "` + other + `", "ſigns": "` + key + `", "version": 1 }`: device.ErrTwice,
		`{ "\u0073igns": "` + key + `", "version": 1 }`:                      device.ErrTwice,
		`{ "signs" : "` + key + `", "version": 1 }`:                          device.ErrTwice,
		`{"signs":"` + key + `","version":1}`:                                nil,
		"{\n  \"signs\": \"" + key + "\",\n  \"version\": 1\n}\n":            nil,
		`{ "Signs": "` + key + `", "version": 1 }`:                           device.ErrTwice,
		`{ "later": { "signs": "` + key + `" }, ` + stick + rest:             device.ErrTwice,
		`{ "later": [ "` + key + `" ], ` + rest:                              device.ErrTwice,
		`{ "later": {}, "signs": "` + key + `", "version": 2 }`:              device.ErrVersion,
		`{ "signs": "` + key + `" }`:                                         device.ErrVersion,
		`{ "signs": "` + key + ` me", "version": 1 }`:                        device.ErrKey,
		`{ "signs": "ssh-rsa AAAA", "version": 1 }`:                          device.ErrKey,
		`{ "version": 1 }`: device.ErrKey,
		`{ "meets": "` + meets + `", "person": "alice", ` + rest:   nil,
		`{ "meets": "` + meets + `x", "person": "alice", ` + rest:  device.ErrMeets,
		`{ "meets": "` + meets + `", "person": "-oalice", ` + rest: device.ErrPerson,
		`{ "meets": "` + meets + `", "person": "a b", ` + rest:     device.ErrPerson,
		`{ "meets": "` + meets + `", ` + rest:                      device.ErrPerson,
		`{ ` + stick + rest:                                        nil,
		`{ ` + stick + `"signs": "x", "version": 1 }`:              device.ErrKey,
		`{ ` + stick + `"meets": "` + meets + `", "version": 1 }`:  device.ErrKey,
		`{ "opens": "age1abc", "version": 1 }`:                     device.ErrOpens,
		`{ "opens": "` + sealed + `\n", "version": 1 }`:            device.ErrTwice,
		`{ "opens": "age1abc", ` + rest:                            device.ErrOpens,
		`{ "opens": "` + sealed + `B", ` + rest:                    device.ErrOpens,
	} {
		expect(t, content, want, func(read *device.Device) string { return read.Signs })
	}
	if _, err := device.Read("devices/desk.json", nil); err == nil {
		t.Error("an empty file is a device")
	}
}

// TestReadsNoNameThatNoScreenShows is a name that an owner could neither read nor type.
func TestReadsNoNameThatNoScreenShows(t *testing.T) {
	t.Parallel()

	content := []byte(`{ "signs": "` + key + `", "version": 1 }`)
	for name, want := range map[string]error{
		"a\"b' c": nil, "casa-di-zoë": nil, "a\nb": device.ErrName, "a\xff": device.ErrName,
		"a\x1b[2J": device.ErrName, "a\u200bb": device.ErrName,
	} {
		if _, err := device.Read(device.Place(name), content); !errors.Is(err, want) {
			t.Errorf("%q: %v, not %v", name, err, want)
		}
	}
}

// TestReadsWhoOnlyOpensOrCarries is a stick, which signs nothing, and a server, which has no
// key of the folder at all.
func TestReadsWhoOnlyOpensOrCarries(t *testing.T) {
	t.Parallel()

	stick, err := device.Read("devices/stick.json", []byte(`{ "key": "0", "opens": "`+sealed+
		`", "version": 1 }`))
	if err != nil || stick.Opens != sealed || stick.Signs != "" {
		t.Errorf("a stick is %+v: %v", stick, err)
	}
	server := func(address, more string) string {
		return `{ "address": "` + address + `", "identity": "` + key + `", ` + more + ` }`
	}
	const first = `"version": 1`

	for content, want := range map[string]error{
		server("192.0.2.7", first):                                               nil,
		server("2001:db8::7", first):                                             nil,
		server("192.0.2.7", `"version": 2`):                                      device.ErrVersion,
		server("server.example.org", first):                                      device.ErrAddress,
		server("192.0.2.7:22", first):                                            device.ErrAddress,
		server("-oProxyCommand=id", first):                                       device.ErrAddress,
		server("fe80::7", first):                                                 device.ErrAddress,
		server("2001:db8::7%eth0", first):                                        device.ErrAddress,
		server("0.0.0.0", first):                                                 device.ErrAddress,
		server("ff02::1", first):                                                 device.ErrAddress,
		server("192.0.2.7", `"signs": "x", `+first):                              device.ErrServer,
		server("192.0.2.7", `"opens": "x", `+first):                              device.ErrServer,
		server("192.0.2.7", `"meets": "x", `+first):                              device.ErrServer,
		server("192.0.2.7", `"identity": "`+key+`", `+first):                     device.ErrTwice,
		`{ "address": "192.0.2.7", "identity": "` + key + ` x", ` + first + ` }`: device.ErrKey,
		`{ "address": "192.0.2.7", "version": 1 }`:                               device.ErrKey,
	} {
		expect(t, content, want, func(read *device.Device) string { return read.Identity })
	}
}

// TestADeviceIsTheSameWithTheSameKeys is each key that another one changes.
func TestADeviceIsTheSameWithTheSameKeys(t *testing.T) {
	t.Parallel()

	one := device.Device{Meets: meets, Opens: sealed, Person: "alice", Signs: key}
	if other := one; !one.Same(&other) {
		t.Error("a device is not itself")
	}
	for _, other := range []device.Device{
		{Opens: one.Opens, Person: one.Person, Signs: one.Signs},
		{Meets: one.Meets, Person: one.Person, Signs: one.Signs},
		{Meets: one.Meets, Opens: one.Opens, Signs: one.Signs},
		{Meets: one.Meets, Opens: one.Opens, Person: one.Person},
	} {
		if one.Same(&other) {
			t.Errorf("%+v is %+v", other, one)
		}
	}
}

// TestDiffersByWhatOthersGoBy is each field of a device by which the others know, meet or seal.
func TestDiffersByWhatOthersGoBy(t *testing.T) {
	t.Parallel()

	one := device.Device{
		Address:  "a",
		Identity: "i",
		Meets:    "m",
		Opens:    "o",
		Person:   "p",
		Signs:    "s",
	}
	if what := one.Differs(&device.Device{Person: "x"}); !slices.Equal(what,
		[]string{"address", "identity", "meets", "opens", "signs"}) {
		t.Errorf("of all it says %q", what)
	}
	other := one
	if other.Person = "x"; len(one.Differs(&other)) > 0 {
		t.Errorf("of the same it says %q", one.Differs(&other))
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

// expect reads a file, whose key is the one of these tests unless it is refused.
func expect(t *testing.T, content string, want error, holds func(read *device.Device) string) {
	t.Helper()

	read, err := device.Read("devices/desk.json", []byte(content))
	if !errors.Is(err, want) || err == nil && holds(read) != key {
		t.Errorf("%s: %+v, %v", content, read, err)
	}
}
