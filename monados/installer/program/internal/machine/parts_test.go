// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package machine

import (
	"errors"
	"io/fs"
	"maps"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

const cards = "sys/bus/pci/devices/"

func TestReadKnowsThePartsOfTheMachine(t *testing.T) {
	t.Parallel()

	facts, readErr := Read(t.Context(), programs{listing: "{}"}, tower(nil), isoLabel)
	want := &Facts{
		Processor:  Processor{Maker: "GenuineIntel", Name: "Intel(R) N100", Threads: 2},
		DiskCards:  []string{"1000:0097", "8086:9a0b", "1095:3132"},
		WiredCards: []string{"8086:15f3"},
		Memory:     3957764 << 10,
		Wired: []string{
			"eno1: MAC 52:54:00:12:34:56",
			"eno2: MAC 52:54:00:12:34:57",
			"eno3: MAC 52:54:00:12:34:58",
		},
	}
	if readErr != nil || !reflect.DeepEqual(facts, want) {
		t.Errorf("Read() = %+v, %v, want %+v", facts, readErr, want)
	}
}

func TestReadFailsOnAPartItCannotRead(t *testing.T) {
	t.Parallel()

	const noDriver = "look for the cards with no driver: read a card: "
	folder := &fstest.MapFile{Mode: fs.ModeDir}
	for want, changed := range map[string]map[string]*fstest.MapFile{
		"read the processor: open it: ":             {"proc/cpuinfo": folder},
		"read the memory: open it: ":                {"proc/meminfo": folder},
		"read the memory: decode it: ":              {"proc/meminfo": {Data: []byte("4 GB")}},
		"look for the network cards: read a card: ": {"sys/class/net/eno1/type": folder},
		"look for the network cards: read a card: read sys/class/net/eno2/address: ": {
			"sys/class/net/eno2/address": folder,
		},
		noDriver: {cards + "0000:03:00.0/vendor": folder},
	} {
		_, readErr := Read(t.Context(), programs{listing: "{}"}, tower(changed), isoLabel)
		if readErr == nil || !strings.HasPrefix(readErr.Error(), want) {
			t.Errorf("Read() = %v, want %q", readErr, want)
		}
	}
}

func TestReadFailsOnAPartItMayNotLookFor(t *testing.T) {
	t.Parallel()

	for closed, step := range map[string]string{
		"sys/class/net/eno1/phy80211": "look for the network cards: ",
		cards + "0000:03:00.0/driver": "look for the cards with no driver: ",
	} {
		_, readErr := Read(
			t.Context(),
			programs{listing: "{}"},
			sealed{tower(nil), closed},
			isoLabel,
		)
		want := step + "look for " + closed + ": "
		if !errors.Is(readErr, fs.ErrPermission) || !strings.HasPrefix(readErr.Error(), want) {
			t.Errorf("Read() = %v, want %q", readErr, want)
		}
	}
}

type sealed struct {
	fs.FS

	closed string
}

func (system sealed) Open(name string) (fs.File, error) {
	if name == system.closed {
		return nil, fs.ErrPermission
	}

	return system.FS.Open(name) //nolint:wrapcheck // The machine reads the error of the system.
}

func tower(changed map[string]*fstest.MapFile) fs.FS {
	system := make(fstest.MapFS)
	for name, content := range map[string]string{
		"proc/cpuinfo": "processor\t: 0\nvendor_id\t: GenuineIntel\nmodel name\t: Intel(R) N100\n" +
			"power management:\n\nprocessor\t: 1\nvendor_id\t: GenuineIntel\n",
		"proc/meminfo": "MemTotal:        3957764 kB\nMemFree:          100000 kB\n",

		"sys/class/net/lo/type":            "772\n",
		"sys/class/net/docker0/type":       "1\n",
		"sys/class/net/eno1/type":          "1\n",
		"sys/class/net/eno1/address":       "52:54:00:12:34:56\n",
		"sys/class/net/eno1/device/x":      "",
		"sys/class/net/eno2/type":          "1\n",
		"sys/class/net/eno2/address":       "52:54:00:12:34:57\n",
		"sys/class/net/eno2/device/x":      "",
		"sys/class/net/eno3/type":          "1\n",
		"sys/class/net/eno3/address":       "52:54:00:12:34:58\n",
		"sys/class/net/eno3/device/x":      "",
		"sys/class/net/wlan0/type":         "1\n",
		"sys/class/net/wlan0/address":      "52:54:00:12:34:59\n",
		"sys/class/net/wlan0/device/x":     "",
		"sys/class/net/wlan0/phy80211/x":   "",
		"sys/class/net/wwan0/type":         "65534\n",
		"sys/class/net/wwan0/address":      "\n",
		"sys/class/net/wwan0/device/x":     "",
		cards + "0000:00:17.0/driver/bind": "",

		"sys/firmware/efi/fw_platform_size": "64\n",
	} {
		system[name] = &fstest.MapFile{Data: []byte(content)}
	}
	for place, card := range map[string]string{
		"0000:00:17.0": "0x010601 0x8086 0x7ae2",
		"0000:03:00.0": "0x010700 0x1000 0x0097",
		"0000:04:00.0": "0x010400 0x8086 0x9a0b",
		"0000:05:00.0": "0x020000 0x8086 0x15f3",
		"0000:06:00.0": "0x028000 0x8086 0x2725",
		"0000:07:00.0": "0x018000 0x1095 0x3132",
	} {
		read := strings.Fields(card)
		for position, name := range []string{"class", "vendor", "device"} {
			system[cards+place+"/"+name] = &fstest.MapFile{Data: []byte(read[position] + "\n")}
		}
	}
	maps.Copy(system, changed)

	return system
}
