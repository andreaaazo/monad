// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names and fixtures are the executable specification.
package remote

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

const (
	disk    = "disk=83886080"
	least   = "memory=1843200"
	little  = "memory=1843199"
	memory  = "memory=2015232"
	mute    = "sealed="
	unknown = "firmware="
	short   = "disk=78124999"
)

func TestEachFactThatAMachineLacksIsRefused(t *testing.T) {
	t.Parallel()

	for line, changes := range map[string]map[string]error{
		"architecture=x86_64": {"architecture=aarch64": errProcessor, "": errProcessor},
		memory:                {little: errLittle, "memory=": errUnread, "": errLittle},
		disk:                  {short: errLittle, "disk=": errUnread, "": errLittle},
		"firmware=uefi":       {"": errUnread, unknown: errUnread, "firmware=other": errUnread},
		"sealed=0":            {"sealed=1": errSealed, mute: errUnread, "": errUnread},
		"closed=0":            {"closed=1": errClosed, "closed=": errClosed, "": errClosed},
		"lockdown=[none] integrity confidentiality": {
			"lockdown=none [integrity] confidentiality": errClosed,
			"lockdown=": errClosed, "": errClosed,
		},
		"routes6=[]": {"routes6=": errUnread, "": errUnread},
	} {
		for change, want := range changes {
			refused := parseFacts(strings.Replace(good, line, change, 1)).check()
			if !errors.Is(refused, want) {
				t.Errorf("%q in place of %q: %v, want %v", change, line, refused, want)
			}
		}
	}
}

func TestAMachineWithTheLeastIsEnough(t *testing.T) {
	t.Parallel()

	for line, change := range map[string]string{
		"": "", memory: least, disk: "disk=2048\ndisk=78125000\ndisk=2048",
		"firmware=uefi\nsealed=0\n": "firmware=bios\n",
	} {
		if refused := parseFacts(strings.Replace(good, line, change, 1)).check(); refused != nil {
			t.Errorf("%q in place of %q is refused: %v", change, line, refused)
		}
	}
}

func TestATooSmallMachineIsToldItsSize(t *testing.T) {
	t.Parallel()

	refused := parseFacts(strings.Replace(good, disk, short, 1)).check()
	if !strings.Contains(fmt.Sprint(refused), "39999 MB, and it needs 40000") {
		t.Errorf("it is refused with %v", refused)
	}
}
