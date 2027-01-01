// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Names and fixtures are the specification.
package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/question"
)

const (
	goesOn  = "A look does it now. You need not wait: Ctrl+C leaves it to it.\n"
	prompts = "Which one stays?"
)

// turning is an owner who types once something happened.
type turning struct {
	then func()
	text string
}

func (turning *turning) Read(into []byte) (int, error) {
	turning.then()

	return copy(into, turning.text), nil
}

// TestAnswersNothingElse is a folder with no question, one of a kind that is not known, an owner
// who chooses later, and a question that is another one by the time of the answer.
func TestAnswersNothingElse(t *testing.T) {
	t.Parallel()

	state := t.TempDir()
	if said := answers(t, state, ""); said != "There is nothing to choose.\n" {
		t.Errorf("with no question it says %q", said)
	}
	later := one("x")
	later.Kind = "of a later version"
	asks(t, state, later)
	if said := answers(t, state, "1\n"); said != "There is nothing to choose.\n" {
		t.Errorf("of a kind that it does not know it says %q", said)
	}
	asks(t, state, one("x"))
	if said := answers(t, state, "\n"); !strings.HasSuffix(said, "to choose later: ") {
		t.Errorf("to choose later it says %q", said)
	}
	said := &strings.Builder{}
	hears := &turning{text: "1\n", then: func() { asks(t, state, one("y")) }}
	err := (&choosing{
		hears: hears, patience: time.Second, says: said, state: state,
	}).once(t.Context())
	if err != nil || !strings.HasSuffix(said.String(), "type this again.\n") {
		t.Errorf("%v: with another question it says %q", err, said)
	}
	if !question.Taken(state) {
		t.Error("it left an answer that nobody gave")
	}
}

// TestChoosesWhatStays is a look that takes the answer, and says what came of it in words where
// another device named a file.
func TestChoosesWhatStays(t *testing.T) {
	t.Parallel()

	state := t.TempDir()
	asks(t, state, one("x"))
	before := &question.Outcome{ID: "x", Says: "Of the answer before."}
	if err := before.Tell(state); err != nil {
		t.Fatal(err)
	}
	took := make(chan *question.Answer, 1)
	go func() { took <- looksOnce(t, state, "Done. a\x1b[2Jb") }()
	said := answers(t, state, "2\n")
	if !strings.HasSuffix(said, goesOn+"Done. a\uFFFD[2Jb\n") || !strings.Contains(said, prompts) {
		t.Errorf("it says %q", said)
	}
	if answer := <-took; answer.ID != "x" || answer.Stays != 2 {
		t.Errorf("the look gets %+v", answer)
	}
}

// TestStopsWhileALookWorks is Ctrl+C while a look is at it, which may hold the folder for
// minutes.
func TestStopsWhileALookWorks(t *testing.T) {
	t.Parallel()

	state := t.TempDir()
	asks(t, state, one("x"))
	release, err := place.Hold(filepath.Join(state, history.Held))
	if err != nil {
		t.Fatal(err)
	}
	ctx, stops := context.WithCancel(t.Context())
	go func() {
		taken(t, state)
		time.Sleep(glance)
		stops()
	}()
	said := &strings.Builder{}
	err = (&choosing{
		hears: strings.NewReader("1\n"), patience: time.Hour, says: said, state: state,
	}).once(ctx)
	if err != nil || !strings.HasSuffix(said.String(), goesOn+"A look is still at it. If that "+
		"version cannot come, the folder asks again.\n") {
		t.Errorf("%v: it says %q", err, said)
	}
	if err = release(); err != nil {
		t.Error(err)
	}
}

// TestWhoDoesNotWaitLosesNothing is an owner who goes before a look comes.
func TestWhoDoesNotWaitLosesNothing(t *testing.T) {
	t.Parallel()

	state := t.TempDir()
	asks(t, state, one("x"))
	if said := answers(t, state, "1\n"); !strings.HasSuffix(said, goesOn+
		"Your answer is kept: a look does it once the folder is still.\n") {
		t.Errorf("it says %q", said)
	}
	if answer, err := question.Given(state); err != nil || answer.ID != "x" || answer.Stays != 1 {
		t.Errorf("the look gets %+v: %v", answer, err)
	}
}

func answers(t *testing.T, state, typed string) string {
	t.Helper()

	said := &strings.Builder{}
	err := (&choosing{
		hears: strings.NewReader(typed), patience: time.Second, says: said, state: state,
	}).once(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	return said.String()
}

func asks(t *testing.T, state string, asked *question.Question) {
	t.Helper()

	if err := question.Put(state, asked); err != nil {
		t.Error(err)
	}
}

// looksOnce is a look that waits for an answer, takes it, and says later what came of it.
func looksOnce(t *testing.T, state, says string) *question.Answer {
	t.Helper()

	answer := taken(t, state)
	time.Sleep(2 * glance)
	if err := (&question.Outcome{ID: answer.ID, Says: says}).Tell(state); err != nil {
		t.Error(err)
	}

	return answer
}

func one(name string) *question.Question {
	return &question.Question{
		Difference: "-a\n+b\n", ID: name,
		Kind:     question.Clash,
		Versions: [2]string{"desk", "bed"}, What: "Two devices changed the same lines.",
	}
}

// taken is the answer that a look waits for and takes.
func taken(t *testing.T, state string) *question.Answer {
	t.Helper()

	for question.Taken(state) {
		time.Sleep(time.Millisecond)
	}
	answer, err := question.Given(state)
	if err = errors.Join(err, question.Take(state)); err != nil {
		t.Error(err)
	}

	return answer
}
