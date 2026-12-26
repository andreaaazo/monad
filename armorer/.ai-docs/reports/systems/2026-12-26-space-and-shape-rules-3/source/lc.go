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
		var a, b [3]uint8
		if _, err := fmt.Sscanf(lines.Text(), "%d %d %d %d %d %d", &a[0], &a[1], &a[2], &b[0], &b[1], &b[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("%.1f\n", contrast.Lc(oklch.RGB(a), oklch.RGB(b)))
	}
}
