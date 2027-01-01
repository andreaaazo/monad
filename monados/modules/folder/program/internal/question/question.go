// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package question asks the owner, on their terminal, which of two versions stays. The look
// writes the question, and does what the answer says: only it may sign.
//
//nolint:gosec,maintidx,wrapcheck // Each step stays explicit, and each error says what it is.
package question

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

// Later is the answer of who does not choose now.
const Later = 0

const (
	answered = "answer.json"
	asked    = "question.json"
	came     = "outcome.json"
	readable = 0o644
)

const prompt = "Which one stays? Type 1 or 2, or only Enter to choose later: "

// Clash is two versions of the same lines, of which one stays.
const Clash Kind = "clash"

// Kind is how a question is asked. One that is not known asks nothing.
type Kind string

// Question is what the owner has to choose.
type Question struct {
	// Kind says what it is about.
	Kind Kind `json:"kind"`
	// ID is another one as soon as one of the two versions is.
	ID string `json:"id"`
	// What says what the two are about.
	What string `json:"what"`
	// Difference is where the two are not the same, as Git shows it.
	Difference string `json:"difference"`
	// Versions says who wrote each, and when.
	Versions [2]string `json:"versions"`
	// Notice is the line that names it, until it is answered.
	Notice notice.Notice `json:"notice"`
}

// Answer is which version of a question stays.
type Answer struct {
	ID    string `json:"id"`
	Stays int    `json:"stays"`
}

// Outcome is what a look made of an answer, in the words that its owner reads.
type Outcome struct {
	ID   string `json:"id"`
	Says string `json:"says"`
}

type typed struct {
	err  error
	line string
}

// Open is the question that the last look left, or nothing.
func Open(state string) (*Question, error) {
	question := &Question{}
	there, err := read(filepath.Join(state, asked), question)
	if err != nil || !there {
		return nil, err
	}

	return question, nil
}

// Answer leaves which version stays, for the next look.
func (question *Question) Answer(state string, stays int) error {
	return write(filepath.Join(state, answered), &Answer{ID: question.ID, Stays: stays})
}

// Ask shows the two versions and waits for the number of one, or for Later. It holds
// nothing meanwhile: the owner may leave it open for a day.
func (question *Question) Ask(
	ctx context.Context,
	input io.Reader,
	output io.Writer,
) (int, error) {
	shown := fmt.Sprintf("%s\n\n%s\n  1) %s\n  2) %s\n\n", Plain(question.What),
		Plain(question.Difference), Plain(question.Versions[0]), Plain(question.Versions[1]))

	lines := bufio.NewReader(input)
	for {
		if _, err := io.WriteString(output, shown+prompt); err != nil {
			return Later, fmt.Errorf("the question is not shown: %w", err)
		}
		answer, err := line(ctx, lines)
		if err != nil {
			return Later, err
		}
		if chosen := slices.Index([]string{"", "1", "2"}, answer); chosen >= 0 {
			return chosen, nil
		}
		shown = "It is 1 or 2. "
	}
}

// Came is what came of the answer to this question, or nothing as long as no look ended with it.
func (question *Question) Came(state string) (*Outcome, error) {
	if !Taken(state) {
		return nil, nil //nolint:nilnil // It waits for a look.
	}
	outcome := &Outcome{}
	there, err := read(filepath.Join(state, came), outcome)
	if err != nil || !there || outcome.ID != question.ID {
		return nil, err
	}

	return outcome, nil
}

// Tell leaves what came of an answer, for who waits for it.
func (outcome *Outcome) Tell(state string) error {
	return write(filepath.Join(state, came), outcome)
}

// Given is the answer that the owner gave and no look took yet, or nothing.
func Given(state string) (*Answer, error) {
	answer := &Answer{}
	there, err := read(filepath.Join(state, answered), answer)
	if err != nil || !there {
		return nil, err
	}

	return answer, nil
}

// Plain takes away what would move the cursor or hide a line: another device wrote it.
func Plain(text string) string {
	return strings.Map(func(letter rune) rune {
		if letter == '\n' || letter == '\t' || unicode.IsPrint(letter) {
			return letter
		}

		return unicode.ReplacementChar
	}, text)
}

// Put leaves a question, or takes away the one that is no more.
func Put(state string, question *Question) error {
	if question == nil {
		return remove(filepath.Join(state, asked))
	}

	return write(filepath.Join(state, asked), question)
}

// Take takes the answer away, before a look does what it says: one that a cut loses is asked
// again. What the answer before came to goes first, so that nobody reads it for this one.
func Take(state string) error {
	return errors.Join(
		remove(filepath.Join(state, came)), remove(filepath.Join(state, answered)),
	)
}

// Taken says whether a look took the last answer.
func Taken(state string) bool {
	_, err := os.Stat(filepath.Join(state, answered))

	return errors.Is(err, fs.ErrNotExist)
}

// line waits for a line. The end of what is typed is the answer of who types nothing.
func line(ctx context.Context, lines *bufio.Reader) (string, error) {
	heard := make(chan typed, 1)

	go func() {
		line, err := lines.ReadString('\n')
		heard <- typed{err: err, line: line}
	}()

	select {
	case <-ctx.Done():
		return "", fmt.Errorf("no answer: %w", ctx.Err())
	case said := <-heard:
		if said.err != nil && !errors.Is(said.err, io.EOF) {
			return "", fmt.Errorf("the answer does not read: %w", said.err)
		}

		return strings.TrimSpace(said.line), nil
	}
}

func read(file string, into any) (bool, error) {
	content, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err == nil {
		err = json.Unmarshal(content, into)
	}
	if err != nil {
		return true, fmt.Errorf("%s does not read: %w", file, err)
	}

	return true, nil
}

func remove(file string) error {
	if err := os.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s stays: %w", file, err)
	}

	return nil
}

func write(file string, what any) error {
	content, err := json.MarshalIndent(what, "", "  ")
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}

	return place.Write(file, append(content, '\n'), readable)
}
