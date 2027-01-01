// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

const stillHeldText = `
No disk of trial was erased. Do what monad-disk-clear says above, then run again:
installer install trial`

func TestInstallSaysThatNothingWasErasedWhenADiskIsStillInUse(t *testing.T) {
	t.Parallel()

	for ended, erased := range map[int]bool{117: false, 75: true, 74: true, 1: true} {
		tried := install(t, func(tried *attempt) {
			tried.fake.format = func() error { return exitError(ended) }
		})
		failure := fmt.Sprint(tried.failure)
		want := stillHeldText
		if erased {
			want = tried.erased()
		}
		if !strings.HasSuffix(failure, want) ||
			strings.Contains(failure, "The erase of the disks had started") != erased {
			t.Errorf("the format ended with %d, and Install() = %q", ended, failure)
		}
	}
}

func TestBeginSaysThatItHadNotBegunWhenTheDiskIsStillInUse(t *testing.T) {
	t.Parallel()

	for ended, erased := range map[int]bool{117: false, 75: true, 74: true, 1: true} {
		tried := onCloud(t, (*Installation).Begin, func(tried *attempt) {
			tried.fake.format = func() error { return exitError(ended) }
		})
		if tried.failure == nil || errors.Is(tried.failure, ErrBegun) != erased ||
			errors.Is(tried.failure, ErrHeld) == erased {
			t.Errorf("the format ended with %d, and Begin() = %v", ended, tried.failure)
		}
	}
}

func TestInstallOfAServerSaysThatTheStickWasWrittenWhenADiskIsStillInUse(t *testing.T) {
	t.Parallel()

	tried := install(t, func(tried *attempt) {
		tried.becomeServer(t)
		tried.fake.format = func() error { return exitError(117) }
	})
	want := `
No disk of trial was erased. What the USB stick held is lost, as it has a new key:
if it opened these disks, only the recovery passphrase on their older paper opens them now.
Do what monad-disk-clear says above, then run again:
installer install trial`
	if failure := fmt.Sprint(tried.failure); !strings.HasSuffix(failure, want) {
		t.Errorf("Install() = %q, want last %q", failure, want)
	}
}
