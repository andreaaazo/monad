// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const groupStart = "\nFrom your paper, group "

func TestInstallGivesTheFormatThePassphraseThatItShowed(t *testing.T) {
	t.Parallel()

	tried := serve(t)
	shown := tried.passphrases()
	if tried.failure != nil || len(shown) != 1 {
		t.Fatalf("Install() = %v, and showed %q", tried.failure, shown)
	}

	kept := tried.paths.Target + ".recovery"
	if read(t, kept) != shown[0] || modeOf(t, kept) != 0o600 {
		t.Errorf("the format gets %q, %o, want %q", read(t, kept), modeOf(t, kept), shown[0])
	}
	if other := serve(t).passphrases(); other[0] == shown[0] {
		t.Errorf("two servers have the passphrase %q", other[0])
	}
	tried.checkSecret(t, shown[0])

	said := tried.human.said
	cleared := slices.Index(said, clearScreen)
	if cleared < 1 || !strings.Contains(said[cleared-1], shown[0]) ||
		!strings.HasPrefix(said[cleared+1], groupStart) {
		t.Errorf("after the passphrase, Install() does not clear the screen: %q", said)
	}
}

func TestInstallDrawsWhatNobodyGuesses(t *testing.T) {
	t.Parallel()

	tried := serve(t)
	used := slices.Compact(slices.Sorted(strings.SplitSeq(tried.passphrases()[0], "")))
	if key := tried.fake.key; len(used) < 9 || len(key) != 4096 ||
		strings.Count(key, key[:16]) != 1 {
		t.Errorf("a passphrase of the letters %q, a key that starts with %x", used, key[:32])
	}
}

func TestInstallShowsThePassphraseAgainAfterAWrongGroup(t *testing.T) {
	t.Parallel()

	for wrong := 1; wrong <= 2; wrong++ {
		tried := serve(t, func(tried *attempt) { tried.wrong = wrong })
		shown := tried.passphrases()
		asked := strings.Count(strings.Join(tried.human.said, ""), groupStart)
		if tried.failure != nil || len(shown) != 2 || shown[0] != shown[1] || asked != wrong+2 {
			t.Errorf("Install() = %v, after %d groups and %q", tried.failure, asked, shown)
		}
	}
}

func TestInstallAsksTwoGroupsOfEachPassphrase(t *testing.T) {
	t.Parallel()

	asked := make(map[string]int)
	for range 100 {
		var groups []string
		for _, said := range serve(t).human.said {
			if strings.HasPrefix(said, groupStart) {
				groups = append(groups, said)
				asked[said]++
			}
		}
		if len(groups) != 2 || groups[0] == groups[1] {
			t.Fatalf("Install() asks %q", groups)
		}
	}
	if len(asked) != 8 {
		t.Errorf("in 100 installations, Install() asks only %v", slices.Sorted(maps.Keys(asked)))
	}
}

func (tried *attempt) checkSecret(t *testing.T, passphrase string) {
	t.Helper()

	if ran := strings.Join(tried.fake.ran, "\n"); strings.Contains(ran, passphrase) {
		t.Errorf("a program, and so the log, gets the passphrase: %q", ran)
	}
}

func (tried *attempt) passphrases() []string {
	return regexp.MustCompile(`(?:[cbdefghijklnrtuv]{8}-){7}[cbdefghijklnrtuv]{8}`).
		FindAllString(strings.Join(tried.human.said, "\n"), -1)
}
