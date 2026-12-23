// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package main provides the program of the disks of a server.
//
//nolint:maintidx // The command line stays linear and explicit.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"strings"
	"syscall"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

const (
	exitConfig   = 78
	exitNoRoot   = 77
	exitNotWhole = 1
	exitRefused  = 65
	exitSoftware = 70
	exitUsage    = 64
	exitWhole    = 0

	joined    = " is in its sets. monad-disks status shows what is still being copied.\n"
	joinWords = 2
	prefix    = "monad-disks: "

	usage = `Usage: monad-disks status
       monad-disks join <disk>

status says whether each set of the disks of this server is whole: the system, the
fast data and the large data. Under a set that is not, it names each disk and what is
wrong with it. It reads the kernel only, and needs no privilege. What a disk missed
while its btrfs was mounted without it shows only once a read or a scrub meets it.

join formats a blank disk, declared at the end of the list and deployed before, and adds
it to its sets, which stay in use. It needs root. It writes whole each partition that md
mirrors, and shows no progress; then md copies the data by itself. When it stops halfway,
run it again. Once a disk of the data joins, a generation that does not declare it leaves
those data unmounted.

For a disk of a btrfs, which must be mounted, join asks the recovery passphrase, and ends
once the data are spread on the disk too, which can take hours and stops with the
session. Each run spreads them from the start, and status does not see data that are not
spread. A btrfs with no room stops it after the disk is in: free some space there, then
run it again.

Exit status: 0 when every set is whole, or the disk joined; 1 when a set is not whole; 64
for wrong arguments; 65 when the join is refused; 70 when the kernel cannot be read or a
step fails; 77 without root; 78 when this machine declares no server disks.
`
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGHUP, syscall.SIGTERM,
	)
	text, code := run(ctx, os.Args[1:], &sets.Host{
		Files: os.DirFS("/"), Namer: sets.NameDevice, Claim: claim,
		Ask: ask(os.Stdin, os.Stderr), Run: command(os.Stderr),
	}, os.Geteuid())
	stop()
	output := os.Stdout
	if code > exitNotWhole {
		output = os.Stderr
	}
	if _, writeErr := output.WriteString(text); writeErr != nil {
		code = exitSoftware
	}
	os.Exit(code)
}

func ask(terminal io.Reader, output io.Writer) sets.Asker {
	return func(ctx context.Context, words ...string) (string, error) {
		return execute(ctx, terminal, output, words)
	}
}

func claim(device string) error {
	//nolint:gosec // The layout names the disk.
	held, claimErr := os.OpenFile(device, os.O_RDONLY|syscall.O_EXCL, 0)
	if claimErr == nil {
		claimErr = held.Close()
	}
	if claimErr != nil {
		return fmt.Errorf("claim the disk: %w", claimErr)
	}

	return nil
}

func command(output io.Writer) sets.Runner {
	return func(ctx context.Context, given string, words ...string) (string, error) {
		return execute(ctx, strings.NewReader(given), output, words)
	}
}

func execute(
	ctx context.Context, input io.Reader, output io.Writer, words []string,
) (string, error) {
	name := strings.Join(words, " ")
	log.New(output, prefix, 0).Print(name)
	//nolint:gosec // The layout gives the words, and no shell reads them.
	program := exec.CommandContext(ctx, words[0], words[1:]...)
	program.Cancel = func() error { return program.Process.Signal(syscall.SIGTERM) }
	program.Stdin, program.Stderr = input, output
	printed, runErr := program.Output()
	if runErr != nil {
		return "", fmt.Errorf("%s: %w", name, runErr)
	}

	return string(printed), nil
}

func join(ctx context.Context, host *sets.Host, device string) (text string, code int) {
	layout, layoutErr := sets.Declared(host.Files)
	if layoutErr != nil {
		return prefix + layoutErr.Error() + "\n", exitConfig
	}
	joinErr := host.Join(ctx, layout, device)
	if refusal := sets.RefusalError(""); errors.As(joinErr, &refusal) {
		return prefix + refusal.Error() + "\n", exitRefused
	}
	if joinErr != nil {
		return prefix + joinErr.Error() + "\n", exitSoftware
	}

	return device + joined, exitWhole
}

func run(ctx context.Context, words []string, host *sets.Host, user int) (text string, code int) {
	switch {
	case slices.Equal(words, []string{"--help"}):
		return usage, exitWhole
	case slices.Equal(words, []string{"status"}):
		return status(host)
	case len(words) != joinWords || words[0] != "join":
		return usage, exitUsage
	case user != 0:
		return prefix + "join needs root: run it through sudo\n", exitNoRoot
	default:
		return join(ctx, host, words[1])
	}
}

func status(host *sets.Host) (text string, code int) {
	layout, layoutErr := sets.Declared(host.Files)
	if layoutErr != nil {
		return prefix + layoutErr.Error() + "\n", exitConfig
	}
	found, readErr := sets.Read(host.Files, host.Namer, layout)
	if readErr != nil {
		return prefix + readErr.Error() + "\n", exitSoftware
	}

	lines := make([]string, 0, len(found))
	for _, set := range found {
		if len(set.Faults) == 0 {
			lines = append(lines, set.Name+": whole\n")

			continue
		}
		code = exitNotWhole
		lines = append(lines, set.Name+": not whole\n  "+strings.Join(set.Faults, "\n  ")+"\n")
	}

	return strings.Join(lines, ""), code
}
