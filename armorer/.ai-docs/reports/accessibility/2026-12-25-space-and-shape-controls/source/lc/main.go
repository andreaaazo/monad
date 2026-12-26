// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/andreaaazo/monad/armorer/internal/contrast"
	"github.com/andreaaazo/monad/armorer/internal/oklch"
)

func main() {
	lines := bufio.NewScanner(os.Stdin)
	answers := bufio.NewWriter(os.Stdout)

	for lines.Scan() {
		if lines.Text() == "" {
			if err := answers.Flush(); err != nil {
				panic(err)
			}

			continue
		}

		var shape, ground oklch.RGB

		if _, err := fmt.Sscanf(lines.Text(), "%02x%02x%02x %02x%02x%02x", &shape[0], &shape[1], &shape[2], &ground[0], &ground[1], &ground[2]); err != nil {
			panic(err)
		}

		if _, err := fmt.Fprintf(answers, "%.4f\n", contrast.Lc(shape, ground)); err != nil {
			panic(err)
		}
	}
}
