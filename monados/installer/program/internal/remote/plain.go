// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each kind of a JSON value is explicit, and each error says all.
package remote

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/andreaaazo/monad/monados/installer/program/internal/installation"
)

// Plain drops what would write on a terminal otherwise than as text.
func Plain(letter rune) rune {
	if letter == '\n' || unicode.IsPrint(letter) {
		return letter
	}

	return unicode.ReplacementChar
}

// PlainDisks are the programs of a server that prints on the terminal of its owner: what a disk
// says of itself is text alone there too.
type PlainDisks struct {
	installation.Programs
}

// Read runs a program and returns what it prints.
func (disks PlainDisks) Read(
	ctx context.Context, input, name string, arguments ...string,
) ([]byte, error) {
	printed, readErr := disks.Programs.Read(ctx, input, name, arguments...)
	if readErr != nil || !slices.Contains(
		[]string{listProgram, setsProgram, linksProgram, typesProgram}, name,
	) {
		return printed, readErr
	}

	return plainWords(name, string(printed))
}

func plainWords(name, printed string) ([]byte, error) {
	if slices.Contains([]string{showProgram, keygen, linksProgram, typesProgram}, name) {
		return []byte(strings.Map(Plain, printed)), nil
	}

	return plainJSON(printed)
}

// plainJSON makes each string of a JSON text one line that writes on a terminal as text alone:
// the words of a server can neither act there nor pass for a line of the command.
func plainJSON(printed string) ([]byte, error) {
	decoder := json.NewDecoder(strings.NewReader(printed))
	decoder.UseNumber()
	var value any
	if decodeErr := decoder.Decode(&value); decodeErr != nil {
		return nil, fmt.Errorf("read what the server prints: %w", decodeErr)
	}

	encoded, encodeErr := json.Marshal(plainValue(value))
	if encodeErr != nil {
		return nil, fmt.Errorf("write what the server prints: %w", encodeErr)
	}

	return encoded, nil
}

func oneLine(text string) string { return strings.Map(Plain, strings.ReplaceAll(text, "\n", " ")) }

func plainValue(value any) any {
	switch held := value.(type) {
	case string:
		return oneLine(held)
	case []any:
		for position, item := range held {
			held[position] = plainValue(item)
		}
	case map[string]any:
		plain := make(map[string]any, len(held))
		for name, item := range held {
			plain[oneLine(name)] = plainValue(item)
		}

		return plain
	default:
	}

	return value
}
