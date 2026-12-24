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
	for lines.Scan() {
		var theme, shape, ground string

		var a, b oklch.RGB

		if _, err := fmt.Sscanf(lines.Text(), "%s %s #%02x%02x%02x %s #%02x%02x%02x", &theme, &shape, &a[0], &a[1], &a[2], &ground, &b[0], &b[1], &b[2]); err != nil {
			panic(err)
		}

		fmt.Printf("%-6s %-22s %-18s %6.1f\n", theme, shape, ground, contrast.Lc(a, b))
	}
}
