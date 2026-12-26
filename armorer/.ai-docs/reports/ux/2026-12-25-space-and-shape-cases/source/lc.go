// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Command lc prints, as JSON, the lightness contrast of each pair of colors that it reads, one
// "shape ground" of bytes in hexadecimal a line, by the formula of the design system.
package main

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/andreaaazo/monad/armorer/internal/contrast"
	"github.com/andreaaazo/monad/armorer/internal/oklch"
)

const tenths = 10

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	measured := map[string]float64{}
	lines := bufio.NewScanner(os.Stdin)
	for lines.Scan() {
		shape, ground, _ := strings.Cut(lines.Text(), " ")
		front, err := read(shape)
		if err != nil {
			return err
		}
		back, err := read(ground)
		if err != nil {
			return err
		}
		measured[lines.Text()] = math.Round(math.Abs(contrast.Lc(front, back))*tenths) / tenths
	}
	if err := lines.Err(); err != nil {
		return fmt.Errorf("read the pairs: %w", err)
	}
	out := json.NewEncoder(os.Stdout)
	out.SetIndent("", "  ")
	if err := out.Encode(measured); err != nil {
		return fmt.Errorf("write the contrasts: %w", err)
	}
	return nil
}

func read(digits string) (oklch.RGB, error) {
	var color oklch.RGB
	bytes, err := hex.DecodeString(strings.TrimPrefix(digits, "#"))
	if err != nil {
		return color, fmt.Errorf("read the color %q: %w", digits, err)
	}
	if copy(color[:], bytes) != len(color) || len(bytes) != len(color) {
		return color, fmt.Errorf("the color %q has not three bytes", digits)
	}
	return color, nil
}
