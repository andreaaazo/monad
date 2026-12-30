// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package main says which legs of an array may be used together. Each word is a file, a copy of
// the superblock of a leg. A start may choose among those before the --, and every other leg that
// it found comes after. With --newest it gives the legs that wrote last, and exits 65 when another
// one may hold writes that they lack. It opens those files and nothing else, and prints their
// names.
//
//nolint:maintidx // The command line stays linear and explicit.
package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/halves"
)

const (
	exitDoubt   = 65
	exitFailure = 1
	newest      = "--newest"
)

var errUsage = errors.New("usage: monad-arrays --newest <superblock>..., or " +
	"monad-arrays <superblock>... -- [<superblock>...]")

func main() {
	log.SetFlags(0)
	log.SetPrefix("monad-arrays: ")
	if err := run(os.Args[1:], os.Stdout); err != nil {
		log.Print(err)
		os.Exit(exitCode(err))
	}
}

func exitCode(err error) int {
	for _, doubt := range []error{halves.ErrApart, halves.ErrStranger, halves.ErrUnsure} {
		if errors.Is(err, doubt) {
			return exitDoubt
		}
	}

	return exitFailure
}

func run(words []string, out io.Writer) error {
	split := slices.Index(words, "--")
	isNewest := len(words) > 1 && words[0] == newest
	if split < 0 && !isNewest {
		return errUsage
	}
	files, choose := words[1:], halves.Newest
	if !isNewest {
		files = slices.Delete(slices.Clone(words), split, split+1)
		choose = func(found []*halves.Leg) ([]*halves.Leg, error) {
			return halves.Choose(found[:split], found)
		}
	}
	found := make([]*halves.Leg, 0, len(files))
	for _, file := range files {
		leg, err := read(file)
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		found = append(found, leg)
	}
	together, err := choose(found)
	if err != nil {
		return fmt.Errorf("no answer: %w", err)
	}
	names := make([]string, 0, len(together))
	for _, leg := range together {
		names = append(names, files[slices.Index(found, leg)]+"\n")
	}
	if _, err = io.WriteString(out, strings.Join(names, "")); err != nil {
		return fmt.Errorf("the answer is not written: %w", err)
	}

	return nil
}

func read(file string) (*halves.Leg, error) {
	//nolint:gosec // The start gives the names of its own copies.
	content, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("it does not read: %w", err)
	}
	leg, err := halves.Read(content)
	if err != nil {
		return nil, fmt.Errorf("it says no history: %w", err)
	}

	return leg, nil
}
