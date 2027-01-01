// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gocognit,goconst,maintidx // Fixtures are the specification.
package device_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
)

const presented = "lap\n{\n  \"meets\": \"" + meets +
	"\",\n  \"person\": \"alice\",\n  \"signs\": \"" +
	key + "\",\n  \"version\": 1\n}\n"

// TestReadsWhatANewDeviceGives is the one form that it has, letter by letter.
func TestReadsWhatANewDeviceGives(t *testing.T) {
	t.Parallel()

	lap, err := device.Presented([]byte(presented))
	if err != nil || lap.Name != "lap" || lap.Person != "alice" || lap.Signs != key ||
		lap.Meets != meets {
		t.Fatalf("it reads %+v: %v", lap, err)
	}
	said, err := lap.Presents()
	if err != nil || string(said) != presented {
		t.Fatalf("it gives %s: %v", said, err)
	}
	long := strings.Repeat("a", 63)
	if _, err = device.Presented([]byte(long + presented[3:])); err != nil {
		t.Fatalf("a name of 63 letters: %v", err)
	}
}

// TestRefusesWhatAStrangerGives is each way to say more, less or something else.
func TestRefusesWhatAStrangerGives(t *testing.T) {
	t.Parallel()

	for what, said := range map[string]string{
		"nothing":         "",
		"no name":         presented[3:],
		"a name too long": strings.Repeat("a", 64) + presented[3:],
		"a place":         "../lap" + presented[3:],
		"a color":         "\x1b[31mlap" + presented[3:],
		"a color inside":  strings.Replace(presented, "alice", "\\u001b[31m", 1),
		"another line":    presented + "\n",
		"a line before":   "\n" + presented,
		"a field more": strings.Replace(presented, "\"person\"",
			"\"note\": \"x\",\n  \"person\"", 1),
		"a field twice": strings.Replace(presented, "\"person\"",
			"\"person\": \"bob\",\n  \"person\"", 1),
		"another order":      "lap\n{\n  \"version\": 1,\n  \"signs\": \"" + key + "\"\n}\n",
		"no key to meet":     "lap\n{\n  \"signs\": \"" + key + "\",\n  \"version\": 1\n}\n",
		"a newer version":    strings.Replace(presented, ": 1", ": 2", 1),
		"no person":          strings.Replace(presented, "alice", "", 1),
		"no key to sign":     strings.Replace(presented, key, "", 1),
		"half of it":         presented[:len(presented)-3],
		"the end of windows": strings.ReplaceAll(presented, "\n", "\r\n"),
	} {
		if lap, err := device.Presented([]byte(said)); !errors.Is(err, device.ErrEntrant) {
			t.Errorf("%s: %+v, %v", what, lap, err)
		}
	}
}

// TestTheIdentityHoldsAllThatBothSay is what one that stands between the two cannot make.
func TestTheIdentityHoldsAllThatBothSay(t *testing.T) {
	t.Parallel()

	desk, lap := named("desk"), named("lap")
	same, err := device.Identity(desk, lap)
	if err != nil || same != "SHA256:uXQiYm7cPHnXMF5B+lge2HIx6znPjC83Y2KlDhUg0Lo" {
		t.Fatalf("it is %s: %v", same, err)
	}
	seen := map[string]bool{same: true}
	for _, change := range []func(one *device.Named){
		func(one *device.Named) { one.Name = "sofa" },
		func(one *device.Named) { one.Meets = strings.ToUpper(meets[:4]) + meets[4:] },
		func(one *device.Named) { one.Person = "bob" },
		func(one *device.Named) { one.Signs = strings.Replace(key, "IME1", "INE1", 1) },
	} {
		for _, first := range []bool{true, false} {
			one, other := named("desk"), named("lap")
			if first {
				change(one)
			} else {
				change(other)
			}
			identity, identityErr := device.Identity(one, other)
			if identityErr != nil || seen[identity] {
				t.Errorf("another device makes %s too: %v", identity, identityErr)
			}
			seen[identity] = true
		}
	}
	turned, err := device.Identity(lap, desk)
	if err != nil || seen[turned] {
		t.Errorf("the two turned make %s too: %v", turned, err)
	}
}

func named(name string) *device.Named {
	return &device.Named{
		Device: &device.Device{Meets: meets, Person: "alice", Signs: key}, Name: name,
	}
}
