// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx,wrapcheck // Names and fixtures are the specification.
package installation

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	groupStart    = "\nFrom your paper, group "
	ownPassphrase = "three black cats here"
)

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

func TestInstallSuggestsAPassphraseThatASpaceDoesNotChange(t *testing.T) {
	t.Parallel()

	drawn := make([]string, 0, 3)
	for _, types := range []func(shown string) string{
		strings.ToUpper, strings.TrimSpace,
		func(shown string) string { return strings.ReplaceAll(shown, " ", "") },
	} {
		tried := installTyped(t, func(question string) string {
			return types(suggestedIn(question))
		})
		shown := tried.suggested()
		if len(shown) != 1 {
			t.Fatalf("Install() = %v, and suggests %q", tried.failure, shown)
		}
		whole := strings.ReplaceAll(shown[0], " ", "")
		if tried.failure != nil || tried.handed != whole || len(whole) != 20 {
			t.Errorf(
				"Install() = %v, and the format gets %q, not %q",
				tried.failure,
				tried.handed,
				whole,
			)
		}
		last := clearScreen + "\nEach start asks for the passphrase that you wrote: type it" +
			" there in small letters and with no space."
		if !slices.Contains(tried.human.said, last) {
			t.Errorf("Install() does not say how a start takes it: %q", tried.human.said)
		}
		tried.checkSecret(t, whole)
		drawn = append(drawn, whole)
	}
	slices.Sort(drawn)
	if len(slices.Compact(drawn)) != 3 {
		t.Errorf("three machines are suggested %q", drawn)
	}
}

func TestInstallTakesAnotherPassphraseAsItIsTyped(t *testing.T) {
	t.Parallel()

	const own = "  Tre gatti neri sul 4  "
	tried := installTyped(t, func(string) string { return own })
	if tried.failure != nil || tried.handed != own {
		t.Errorf("Install() = %v, and the format gets %q", tried.failure, tried.handed)
	}
	last := clearScreen + "\nEach start asks for your own passphrase, not for the one that was" +
		" shown: type it there as you did now, with its spaces if it has any."
	if !slices.Contains(tried.human.said, last) {
		t.Errorf("Install() does not say how a start takes it: %q", tried.human.said)
	}
}

func TestInstallAsksAgainForAPassphraseThatIsShortOrThatNoStartTakes(t *testing.T) {
	t.Parallel()

	const (
		other = "use letters with no accent, digits and spaces alone: a start may not take the" +
			" other keys"
		short = "it is too short: who takes the disk can try every short one"
	)
	for refused, told := range map[string]string{
		"a":                          short,
		"fourteen123456":             short,
		"four teen  12 34 56":        short,
		"fifteen1234567è":            other,
		"fifteen1234567\t":           other,
		"fifteen1234567^":            other,
		"-nnnnnnnnnnnnnnnnnnnn":      other,
		strings.Repeat("\x1b[D", 15): other,
	} {
		for _, taken := range []string{"fifteen12345678", "fif teen 12 34 5678"} {
			tried := installTyped(t, typing(refused, taken))
			shown := tried.suggested()
			if tried.failure != nil || tried.handed != taken || len(shown) != 2 ||
				shown[0] != shown[1] || !slices.Contains(tried.human.said, told) {
				t.Errorf(
					"after %q, Install() = %v, and the format gets %q: %q",
					refused, tried.failure, tried.handed, tried.human.said,
				)
			}
		}
	}
}

func TestInstallAsksForThePassphraseBetweenTheLayoutAndTheErase(t *testing.T) {
	t.Parallel()

	for named, has := range map[string]func(tried *attempt){
		"the disk of trial,":                     func(*attempt) {},
		"the disks of trial, the same for each,": hasTwoDisks,
	} {
		var ranBefore []string
		tried := installTyped(t, nil, has, func(tried *attempt) {
			tried.human.hides = func(string) string {
				ranBefore = slices.Clone(tried.fake.ran)

				return ownPassphrase
			}
		})
		said := tried.human.said
		asked := slices.IndexFunc(said, func(said string) bool {
			return strings.HasPrefix(said, "\nThe passphrase of "+named+" which each start asks.")
		})
		erased := slices.IndexFunc(said, func(said string) bool {
			return strings.Contains(said, "will be lost:")
		})
		if tried.failure != nil || asked < 0 || erased < asked ||
			!slices.Contains(ranBefore, "loadkeys /keymap") ||
			slices.Contains(ranBefore, "/format") {
			t.Errorf("Install() = %v, after %q and %q", tried.failure, ranBefore, said)
		}
	}
}

func TestInstallLeavesThePassphraseOfTheDisksInNoFile(t *testing.T) {
	t.Parallel()

	for name, ends := range map[string]func(stop context.CancelFunc) error{
		"well":     func(context.CancelFunc) error { return nil },
		"in error": func(context.CancelFunc) error { return errProgram },
		"by Ctrl+C": func(stop context.CancelFunc) error {
			stop()

			return context.Canceled
		},
	} {
		tried := prepared(t, nil)
		ctx, stop := context.WithCancel(t.Context())
		tried.fake.format = func() error { return errors.Join(tried.takeHanded(), ends(stop)) }
		tried.failure = installer(tried.fake, tried.human, tried.paths).Install(ctx, "trial")
		stop()
		if (tried.failure == nil) != (name == "well") || tried.handed != ownPassphrase {
			t.Errorf("%s: Install() = %v, the format gets %q", name, tried.failure, tried.handed)
		}
		if _, statErr := os.Stat(tried.recovery()); !errors.Is(statErr, fs.ErrNotExist) {
			t.Errorf("%s: the passphrase is still in %s: %v", name, tried.recovery(), statErr)
		}
	}
}

func TestInstallErasesNothingWhenThePassphraseIsNotHanded(t *testing.T) {
	t.Parallel()

	tried := install(t, func(tried *attempt) {
		if makeErr := os.MkdirAll(tried.recovery()+"/full", 0o700); makeErr != nil {
			t.Fatal(makeErr)
		}
	})
	if tried.failure == nil || tried.ranOne("/format") ||
		!strings.HasSuffix(tried.failure.Error(), leftUntouched) {
		t.Errorf("Install() = %v, after %q", tried.failure, tried.fake.ran)
	}
}

func typing(typed ...string) func(string) string {
	return func(string) string {
		next := typed[0]
		typed = typed[1:]

		return next
	}
}

func installTyped(
	t *testing.T, hides func(question string) string, changes ...func(tried *attempt),
) *attempt {
	t.Helper()

	return install(t, append([]func(tried *attempt){func(tried *attempt) {
		tried.human.hides = hides
		tried.fake.format = tried.takeHanded
	}}, changes...)...)
}

// suggestedIn gives the passphrase that a question shows, as the screen parts it.
func suggestedIn(question string) string {
	return regexp.MustCompile(`(?m)^ {2}((?:[cbdefghijklnrtuv]{4} ){4}[cbdefghijklnrtuv]{4})$`).
		FindString(question)
}

func (tried *attempt) recovery() string { return tried.paths.Target + ".recovery" }

func (tried *attempt) suggested() []string {
	var shown []string
	for _, said := range tried.human.said {
		if found := suggestedIn(said); found != "" {
			shown = append(shown, strings.TrimSpace(found))
		}
	}

	return shown
}

// takeHanded reads, as the format does, the passphrase that the installer hands to it.
func (tried *attempt) takeHanded() error {
	content, readErr := os.ReadFile(tried.recovery())
	if readErr != nil {
		return readErr
	}
	tried.handed = string(content)
	about, statErr := os.Stat(tried.recovery())
	if statErr == nil && about.Mode().Perm() != 0o600 {
		return fmt.Errorf("%w: others read the passphrase: %v", errProgram, about.Mode())
	}

	return statErr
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
