// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package terminal

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestChooseAsksAgainUntilTheNumberExists(t *testing.T) {
	t.Parallel()

	var screen strings.Builder
	person := New(strings.NewReader("4\n\n2\n"), &screen, silent)

	chosen, askErr := person.Choose(t.Context(), "Which one", []string{"first", "second"})
	if askErr != nil || chosen != 1 {
		t.Fatalf("Choose() = %d, %v; want 1", chosen, askErr)
	}
	if refused := strings.Count(screen.String(), errNotANumber.Error()); refused != 2 {
		t.Fatalf("Choose() refused %d answers, want 2", refused)
	}
}

func TestChooseSomeAsksForAtLeastOne(t *testing.T) {
	t.Parallel()

	person := New(strings.NewReader("\n3 1 3\n"), io.Discard, silent)

	chosen, askErr := person.ChooseSome(t.Context(), "Which", []string{"a", "b", "c"}, 1)
	if askErr != nil || len(chosen) != 2 || chosen[0] != 0 || chosen[1] != 2 {
		t.Fatalf("ChooseSome() = %v, %v; want [0 2]", chosen, askErr)
	}
}

func TestConfirmTakesOnlyYesOrNo(t *testing.T) {
	t.Parallel()

	person := New(strings.NewReader("maybe\nY\n"), io.Discard, silent)

	confirmed, askErr := person.Confirm(t.Context(), "Sure")
	if askErr != nil || !confirmed {
		t.Fatalf("Confirm() = %t, %v; want true", confirmed, askErr)
	}
}

func TestReadStopsWhenThePersonInterrupts(t *testing.T) {
	t.Parallel()

	never, writer := io.Pipe()
	t.Cleanup(func() {
		if closeErr := writer.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, askErr := New(never, io.Discard, silent).Confirm(ctx, "Sure")
	if !errors.Is(askErr, context.Canceled) {
		t.Fatalf("Confirm() = %v, want %v", askErr, context.Canceled)
	}
}

func TestSecretIsTypedTwiceAndHidden(t *testing.T) {
	t.Parallel()

	var modes []bool
	echo := func(_ context.Context, visible bool) error {
		modes = append(modes, visible)

		return nil
	}

	var screen strings.Builder
	typed := "\n\nright\nwrong\n" + strings.Repeat(" space \n", 2)
	secret, askErr := New(strings.NewReader(typed), &screen, echo).Secret(t.Context(), "Password")
	if askErr != nil || secret != " space " {
		t.Fatalf("Secret() = %q, %v; want the spaces kept", secret, askErr)
	}
	for _, refusal := range []error{errEmpty, errDifferent} {
		if !strings.Contains(screen.String(), refusal.Error()) {
			t.Errorf("Secret() did not say %q", refusal)
		}
	}
	for position, visible := range modes {
		if visible != (position%2 == 1) {
			t.Fatalf("the terminal was shown and hidden as %v", modes)
		}
	}
}

func silent(context.Context, bool) error {
	return nil
}
