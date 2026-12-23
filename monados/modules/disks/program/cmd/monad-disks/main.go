// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package main provides the program of the disks of a server.
//
//nolint:maintidx // The command line stays linear and explicit.
package main

import (
	"io/fs"
	"os"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/health"
)

const (
	exitConfig   = 78
	exitNotWhole = 1
	exitSoftware = 70
	exitUsage    = 64
	exitWhole    = 0

	prefix = "monad-disks: "

	usage = `Usage: monad-disks status

Says whether each set of the disks of this server is whole: the system, the fast
data and the large data. Under a set that is not, it names each disk and what is
wrong with it. It reads the kernel only, and needs no privilege. What a disk missed
while its btrfs was mounted without it shows only once a read or a scrub meets it.

Exit status: 0 when every set is whole, 1 when one is not, 64 for wrong arguments,
70 when the kernel cannot be read, 78 when this machine declares no server disks.
`
)

func main() {
	text, code := run(os.Args[1:], os.DirFS("/"), health.NameDevice)
	output := os.Stdout
	if code > exitNotWhole {
		output = os.Stderr
	}
	if _, writeErr := output.WriteString(text); writeErr != nil {
		code = exitSoftware
	}
	os.Exit(code)
}

func run(arguments []string, files fs.FS, namer health.Namer) (text string, code int) {
	switch strings.Join(arguments, " ") {
	case "--help":
		return usage, exitWhole
	case "status":
		return status(files, namer)
	default:
		return usage, exitUsage
	}
}

func status(files fs.FS, namer health.Namer) (text string, code int) {
	layout, layoutErr := health.Declared(files)
	if layoutErr != nil {
		return prefix + layoutErr.Error() + "\n", exitConfig
	}
	sets, readErr := health.Read(files, namer, layout)
	if readErr != nil {
		return prefix + readErr.Error() + "\n", exitSoftware
	}

	lines := make([]string, 0, len(sets))
	for _, set := range sets {
		if len(set.Faults) == 0 {
			lines = append(lines, set.Name+": whole\n")

			continue
		}
		code = exitNotWhole
		lines = append(lines, set.Name+": not whole\n  "+strings.Join(set.Faults, "\n  ")+"\n")
	}

	return strings.Join(lines, ""), code
}
