// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package terminal

import (
	"cmp"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

const forever = 100

var errBroken = errors.New("the terminal is broken")

type failing struct {
	turn int
}

type interrupted struct {
	cut       func()
	hidden    error
	isVisible bool
}

func (broken *failing) Write(content []byte) (int, error) {
	return len(content), broken.next()
}

func (broken *failing) next() error {
	broken.turn--
	if broken.turn == 0 || broken.turn < -forever {
		return errBroken
	}

	return nil
}

func (shown *interrupted) echo(ctx context.Context, visible bool) error {
	if ctx.Err() != nil {
		return errBroken
	}
	shown.isVisible = visible
	first := shown.hidden
	shown.hidden = nil
	shown.cut()

	return first
}

func TestASecretGoesToATerminalAlone(t *testing.T) {
	t.Parallel()

	const told = "this command shows a secret, and what it writes now goes to no terminal: a\n" +
		"file or another program may keep it. Nothing was asked, and nothing has changed. In a" +
		" terminal\ntype this alone, with no > and no | after it:\n  cloud install trial"
	screen := open(t, "/dev/ptmx")
	taken, given, pipeErr := os.Pipe()
	if pipeErr != nil {
		t.Fatal(pipeErr)
	}
	kept := open(t, filepath.Join(t.TempDir(), "kept"))
	shut, openErr := os.Open("/dev/ptmx")
	if failure := errors.Join(openErr, shut.Close()); failure != nil {
		t.Fatal(failure)
	}
	for name, test := range map[string]struct {
		outputs   []io.Writer
		isRefused bool
	}{
		"a terminal":             {[]io.Writer{screen}, false},
		"a terminal that closed": {[]io.Writer{shut}, true},
		"a terminal twice":       {[]io.Writer{screen, screen}, false},
		"a pipe":                 {[]io.Writer{given}, true},
		"a file":                 {[]io.Writer{kept}, true},
		"nothing that is a file": {[]io.Writer{&strings.Builder{}}, true},
		"nowhere":                {[]io.Writer{open(t, os.DevNull)}, true},
		"a file first":           {[]io.Writer{kept, screen}, true},
		"a pipe last":            {[]io.Writer{screen, given}, true},
	} {
		refusal := CheckScreen("cloud install trial", test.outputs...)
		if (refusal != nil) != test.isRefused {
			t.Errorf("CheckScreen() of %s = %v", name, refusal)
		}
		if refusal != nil && refusal.Error() != told {
			t.Errorf("CheckScreen() of %s says %q, want %q", name, refusal, told)
		}
	}
	if closeErr := errors.Join(taken.Close(), given.Close()); closeErr != nil {
		t.Fatal(closeErr)
	}
}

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

	var screen strings.Builder
	person := New(strings.NewReader("maybe\n\nn\nY\n"), &screen, silent)
	for _, want := range []bool{false, true} {
		confirmed, askErr := person.Confirm(t.Context(), "Sure")
		if askErr != nil || confirmed != want {
			t.Fatalf("Confirm() = %t, %v; want %t", confirmed, askErr, want)
		}
	}
	if refused := strings.Count(screen.String(), errNotYesOrNo.Error()); refused != 2 {
		t.Errorf("Confirm() refused %d answers, want 2", refused)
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

	_, askErr := New(never, &failing{turn: forever}, silent).Confirm(ctx, "Sure")
	if !errors.Is(askErr, context.Canceled) {
		t.Fatalf("Confirm() = %v, want %v", askErr, context.Canceled)
	}
}

func TestTextTakesTheFirstAnswerThatIsNotRefused(t *testing.T) {
	t.Parallel()

	person := New(strings.NewReader("0\n one \ntwo\n"), io.Discard, silent)
	if text, askErr := person.Text(t.Context(), "Name", notZero); askErr != nil || text != "one" {
		t.Errorf("Text() = %q, %v; want one", text, askErr)
	}
}

func TestAQuestionIsNotAskedAgainOnceTheTerminalCloses(t *testing.T) {
	t.Parallel()

	for _, typed := range []string{"", "0\n", "1", "yes"} {
		closed := func() *Terminal {
			return New(strings.NewReader(typed), &failing{turn: forever}, silent)
		}
		options, asked := []string{"first"}, make([]error, 4)
		_, asked[0] = closed().Choose(t.Context(), "Which one", options)
		_, asked[1] = closed().ChooseSome(t.Context(), "Which", options, 0)
		_, asked[2] = closed().Confirm(t.Context(), "Sure")
		_, asked[3] = closed().Text(t.Context(), "Name", notZero)
		for position, askErr := range asked {
			if !errors.Is(askErr, io.EOF) {
				t.Errorf("after %q, the question %d gives %v", typed, position, askErr)
			}
		}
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

func TestCtrlCWhileASecretIsTypedGivesTheEchoBack(t *testing.T) {
	t.Parallel()

	never, writer := io.Pipe()
	t.Cleanup(func() {
		if closeErr := writer.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	isShown := true
	echo := func(ctx context.Context, visible bool) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		isShown = visible
		cancel()

		return nil
	}
	_, askErr := New(never, io.Discard, echo).Secret(ctx, "Password")
	if !errors.Is(askErr, context.Canceled) || !isShown {
		t.Errorf("Secret() = %v, and the terminal shows what is typed: %t", askErr, isShown)
	}
}

func TestASecretThatIsNotTypedWholeIsNone(t *testing.T) {
	t.Parallel()

	typed := []string{"right\n", "wrong\n", "right\n", "right"}
	for lines := range len(typed) + 1 {
		input := strings.NewReader(strings.Join(typed[:lines], ""))
		person := New(input, &failing{turn: forever}, silent)
		secret, askErr := person.Secret(t.Context(), "Password")
		if !errors.Is(askErr, io.EOF) || secret != "" {
			t.Errorf("after %d lines, Secret() = %q, %v; want none", lines, secret, askErr)
		}
	}
}

func TestASecretIsNoneWhenTheTerminalFails(t *testing.T) {
	t.Parallel()

	for turn := 1; ; turn++ {
		broken := &failing{turn: turn}
		input := strings.NewReader("right\nwrong\n" + strings.Repeat("right\n", 2))
		secret, askErr := New(input, broken, func(context.Context, bool) error {
			return broken.next()
		}).Secret(t.Context(), "Password")
		if broken.turn > 0 {
			if askErr != nil || secret != "right" || turn == 1 {
				t.Errorf("Secret() = %q, %v; want right", secret, askErr)
			}

			return
		}
		if !errors.Is(askErr, errBroken) || secret != "" {
			t.Errorf("with the failure %d, Secret() = %q, %v; want none", turn, secret, askErr)
		}
	}
}

func TestASecretThatIsInterruptedLeavesTheTerminalShown(t *testing.T) {
	t.Parallel()

	for name, hidden := range map[string]error{"as it waits": nil, "as it hides": errBroken} {
		ctx, cut := context.WithCancel(t.Context())
		input, typing := io.Pipe()
		shown := &interrupted{cut: cut, hidden: hidden}
		secret, askErr := New(input, io.Discard, shown.echo).Secret(ctx, "Password")
		closeErr := typing.Close()
		if !shown.isVisible || secret != "" || closeErr != nil ||
			!errors.Is(askErr, cmp.Or(hidden, context.Canceled)) {
			t.Errorf("%s: Secret() = %q, %v; shown: %t", name, secret, askErr, shown.isVisible)
		}
	}
}

func TestAnAnswerThatCannotBeRefusedIsNotTaken(t *testing.T) {
	t.Parallel()

	person := New(strings.NewReader("no\nyes\n"), &failing{turn: 2}, silent)
	_, askErr := person.Text(t.Context(), "Which", func(string) error { return errEmpty })
	if !errors.Is(askErr, errBroken) {
		t.Errorf("Text() = %v, want %v", askErr, errBroken)
	}
}

func notZero(answer string) error {
	if answer == "0" {
		return errEmpty
	}

	return nil
}

func silent(context.Context, bool) error {
	return nil
}

func open(t *testing.T, name string) *os.File {
	t.Helper()

	//nolint:gosec // The test names it.
	file, openErr := os.OpenFile(name, os.O_RDWR|os.O_CREATE|syscall.O_NOCTTY, 0o600)
	if openErr != nil {
		t.Fatal(openErr)
	}
	t.Cleanup(func() {
		if closeErr := file.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})

	return file
}
