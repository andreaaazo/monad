// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"context"
	"errors"
	"io"
	"log"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

const (
	noReader = "nobody read all that it said, so it asked nothing: type the same command again " +
		"in a terminal, with no pipe"
	stepsFile  = "MONAD_DISKS_STEPS"
	wordsAsked = "MONAD_DISKS_WORDS"
	wordsLost  = "MONAD_DISKS_LOST"
)

// forgetful loses one line, as a pipe between two readers.
type forgetful struct{ isReading bool }

func (pipe *forgetful) Write(text []byte) (int, error) {
	if !pipe.isReading {
		pipe.isReading = true

		return 0, syscall.EPIPE
	}

	return len(text), nil
}

func TestEachStepOutlivesTheReaderOfItsOutput(t *testing.T) {
	t.Parallel()

	if name := os.Getenv(stepsFile); name != "" {
		outlivesItsReader([]string{keepName, "/disk/a"})
		takesSteps(t, name)

		return
	}

	name := filepath.Join(t.TempDir(), "steps")
	again := readerless(t, stepsFile+"="+name)
	runErr := again.Run()
	steps, readErr := os.ReadFile(name) //nolint:gosec // The test named it.
	if runErr != nil || readErr != nil || string(steps) != "one\ntwo\nthree\n" {
		t.Errorf("with no reader the steps are %q, %v, %v, want all three", steps, runErr, readErr)
	}
}

func TestAClosedPipeIsNoFaultOfAWrite(t *testing.T) {
	t.Parallel()

	reader, writer, pipeErr := os.Pipe()
	full, openErr := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if pipeErr != nil || openErr != nil {
		t.Fatal(pipeErr, openErr)
	}
	if closeErr := reader.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	for output, want := range map[*os.File]bool{writer: false, full: true} {
		_, writeErr := output.WriteString("said")
		if writeErr == nil || isFault(writeErr) != want {
			t.Errorf("isFault(%v) = %t, want %t", writeErr, !want, want)
		}
		if closeErr := output.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	}
	if isFault(nil) {
		t.Error("isFault(nil) = true, want false")
	}
}

func TestOnlyAChangeOutlivesTheReaderOfItsOutput(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Fatal("run this with no root, which it would use on the disks of this machine")
	}
	t.Parallel()

	if words := os.Getenv(wordsAsked); words != "" {
		os.Args = append(os.Args[:1], strings.Fields(words)...)
		main()
	}

	broken := t.TempDir()
	place(t, filepath.Join(broken, layout), "")
	for words, want := range map[string]string{
		"--help": "signal: broken pipe", "status": "signal: broken pipe",
		"join": "signal: broken pipe", "lets-update": "signal: broken pipe",
		"missing-from " + broken + " " + broken: "signal: broken pipe",
		"join /disk/a":                          "exit status 77", "return-disks": "exit status 77",
	} {
		runErr := readerless(t, wordsAsked+"="+words).Run()
		if runErr == nil || runErr.Error() != want {
			t.Errorf("with no reader %s ends with %v, want %s", words, runErr, want)
		}
	}
}

func TestNothingIsAskedOnceALineWasLost(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		output  io.Writer
		warns   bool
		isAsked bool
	}{
		"every line is read":                      {&strings.Builder{}, true, true},
		"the reader goes before the question":     {goneReader(t), false, false},
		"a line is lost, and the next one is not": {&forgetful{}, true, false},
	} {
		asked := filepath.Join(t.TempDir(), "asked")
		said := &heard{Writer: test.output}
		if test.warns {
			log.New(said, prefix, 0).Print("this erases a disk for good")
		}
		typed, askErr := said.ask(strings.NewReader("erase\n"))(
			t.Context(), "sh", "-c", "echo >"+asked+"; cat",
		)
		_, unasked := os.Stat(asked)
		refusal := sets.RefusalError("")
		if (unasked == nil) != test.isAsked || errors.As(askErr, &refusal) == test.isAsked ||
			(typed == "erase\n") != test.isAsked {
			t.Errorf("%s: ask() = %q, %v, asked %v", name, typed, askErr, unasked)
		}
	}
}

func TestEachLineThatIsLostCountsForTheQuestion(t *testing.T) {
	t.Parallel()

	if words := os.Getenv(wordsLost); words != "" {
		speaker, asked, _ := strings.Cut(words, " ")
		asksAfterALoss(t, speaker, asked)

		return
	}

	for _, speaker := range []string{"nobody", "Say", "Run", "Read", "Probe"} {
		asked := filepath.Join(t.TempDir(), "asked")
		again := readerless(t, wordsLost+"="+speaker+" "+asked)
		again.Stdout, again.Stderr = nil, nil
		if runErr := again.Run(); runErr != nil {
			t.Errorf("after a line that %s lost: %v", speaker, runErr)
		}
		if _, unasked := os.Stat(asked); (unasked == nil) != (speaker == "nobody") {
			t.Errorf("after a line that %s lost, the question: %v", speaker, unasked)
		}
	}
}

func TestNothingIsErasedWhenTheQuestionIsNotAsked(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		given       *trial
		asks, wants string
	}{
		{asideOne(), askErase, "nothing was erased: " + noReader + "\n"},
		{blankStick(), askErase, "nothing was erased: " + noReader + "\n"},
		{blankStick(), askKey, "no passphrase was given: " + noReader + "\n"},
		{olderStick(), askClose, noReader + stillOpened},
	} {
		before := maps.Clone(test.given.slots)
		test.given.fails, test.given.how = test.asks, sets.RefusalError(unheard)
		code, text, seen := attempt(t, test.given)
		if code != 65 || text != "monad-disks: "+test.wants || seen[len(seen)-1] != test.asks ||
			!maps.Equal(test.given.slots, before) {
			t.Errorf("%s: run() = %d, %q, after %q", test.given.asked, code, text, seen)
		}
	}
}

// asksAfterALoss loses one line of the real server, whose output then has a reader again.
func asksAfterALoss(t *testing.T, speaker, asked string) {
	t.Helper()

	name := filepath.Join(t.TempDir(), "output")
	if makeErr := syscall.Mkfifo(name, 0o600); makeErr != nil {
		t.Fatal(makeErr)
	}
	reads := func() *os.File {
		//nolint:gosec // The test named it.
		reader, openErr := os.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
		if openErr != nil {
			t.Fatal(openErr)
		}

		return reader
	}
	first := reads()
	output, openErr := os.OpenFile(name, os.O_WRONLY, 0) //nolint:gosec // As above.
	if openErr != nil {
		t.Fatal(openErr)
	}
	os.Stderr = output
	host := thisServer()
	if closeErr := first.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	switch speaker {
	case "Say":
		host.Say("this erases a disk for good")
	case "Run", "Read", "Probe":
		runs := map[string]sets.Runner{"Run": host.Run, "Read": host.Read, "Probe": host.Probe}
		_, runErr := runs[speaker](t.Context(), "", "sh", "-c", "exit 3")
		t.Log(runErr)
	default:
	}
	second := reads()
	_, askErr := host.Ask(t.Context(), "sh", "-c", "echo >"+asked)
	t.Log(askErr)
	if closeErr := errors.Join(second.Close(), output.Close()); closeErr != nil {
		t.Fatal(closeErr)
	}
}

func goneReader(t *testing.T) *os.File {
	t.Helper()

	reader, writer, pipeErr := os.Pipe()
	if pipeErr != nil {
		t.Fatal(pipeErr)
	}
	if closeErr := reader.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
	t.Cleanup(func() {
		if closeErr := writer.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})

	return writer
}

func takesSteps(t *testing.T, name string) {
	t.Helper()

	lasting := context.WithoutCancel(t.Context())
	for _, step := range []string{
		"echo one >>" + name, "echo two >>" + name, "kill -s PIPE $$; echo deaf >>" + name,
		"echo three >>" + name,
	} {
		_, stepErr := command(os.Stderr)(lasting, "", "sh", "-c", step)
		t.Log(stepErr)
	}
}

func readerless(t *testing.T, asked string) *exec.Cmd {
	t.Helper()

	writer := goneReader(t)
	//nolint:gosec // It is this test again, with the words of its own table.
	again := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+t.Name()+"$")
	again.Env = append(os.Environ(), asked)
	again.Stdout, again.Stderr = writer, writer

	return again
}
