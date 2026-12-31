// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; Reach names the one that failed.
package remote

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	cleaning   = 20 * time.Second
	comesUp    = 3 * time.Minute
	enters     = "true"
	inRAM      = "/dev/shm/monados"
	initrdFile = "initrd.gz"
	otherKey   = "Host key verification failed"
	pause      = 2 * time.Second
)

var (
	errDirty = errors.New("up to 350 MB may still be in its memory: remove " + inRAM +
		" there, or restart the machine")
	errLeft = errors.New("it was left before it answered: if the Linux of the provider does not " +
		"answer either, restart the machine from the page of the provider")
	errRefused = errors.New("the system in memory refuses your SSH key: write its public " +
		"half in person.nix, restart the machine from the page of the provider, run this again")
	errSilent = errors.New("the system in memory does not answer: restart the machine from " +
		"the page of the provider, and its Linux comes back; its disks are untouched")
	errStayed = errors.New("its Linux did not start another one in its place, and still runs")
)

// clean takes away what was sent to a Linux that stays, also when the person has stopped.
func (reached *machine) clean(ctx context.Context) error {
	lasting, stop := context.WithTimeout(context.WithoutCancel(ctx), cleaning)
	defer stop()
	if _, cleanErr := reached.read(lasting, "", "rm -rf "+inRAM); cleanErr != nil {
		return errors.Join(errDirty, cleanErr)
	}

	return nil
}

// send writes in the memory of the machine, for root alone. The archive with the identity goes
// before the initrd: after it, the kernel does not read it.
func (reached *machine) send(ctx context.Context, tree, archive string) error {
	_, emptyErr := reached.read(ctx, "", "umask 077 && rm -rf "+inRAM+" && mkdir "+inRAM)
	if emptyErr != nil {
		return emptyErr
	}
	for _, name := range []string{"bzImage", initrdFile, "kexec", "kexec-boot"} {
		before := ""
		if name == initrdFile {
			before = archive
		}
		if sendErr := reached.sendFile(ctx, filepath.Join(tree, name), before); sendErr != nil {
			return fmt.Errorf(stepFormat, name, sendErr)
		}
	}

	return nil
}

func (reached *machine) sendFile(ctx context.Context, path, before string) (err error) {
	file, openErr := os.Open(path) //nolint:gosec // Nix built it, for this command.
	if openErr != nil {
		return openErr
	}
	defer func() { err = errors.Join(err, file.Close()) }()

	limited, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	limit := time.AfterFunc(stands, func() { stop(errStill) })

	target := inRAM + "/" + filepath.Base(path)

	return blame(limited, reached.programs.Send(
		limited, &moving{input: io.MultiReader(strings.NewReader(before), file), limit: limit},
		secureShell, reached.ssh("cat >"+target+" && chmod 700 "+target)...,
	))
}

// start leaves the Linux of the provider for the system in memory, and waits for it. When it
// works the connection dies: a script that comes to its end started nothing.
func (reached *machine) start(ctx context.Context, memory *machine) error {
	told, lostErr := reached.read(
		ctx, "", "cd "+inRAM+" && PATH=$PWD:$PATH bash -e ./kexec-boot 2>&1; true",
	)
	if lostErr == nil {
		return errors.Join(
			fmt.Errorf("%w: %q", errStayed, strings.TrimSpace(told)), reached.clean(ctx),
		)
	}
	if errors.Is(lostErr, errStill) {
		return errors.Join(lostErr, reached.clean(ctx))
	}

	waiting, stop := context.WithTimeout(ctx, comesUp)
	defer stop()
	for {
		_, enterErr := memory.read(waiting, "", enters)
		if enterErr == nil {
			return nil
		}
		if whyErr := reached.why(ctx, waiting, enterErr.Error()); whyErr != nil {
			return errors.Join(whyErr, enterErr)
		}
		select {
		case <-waiting.Done():
		case <-time.After(pause):
		}
	}
}

// why says what ends the wait for the system in memory, and nothing while it may still come up.
// When the Linux of the provider still lets the PC in, nothing took its place.
func (reached *machine) why(ctx, waiting context.Context, said string) error {
	if ctx.Err() != nil {
		return errLeft
	}
	if waiting.Err() != nil {
		return errSilent
	}
	if strings.Contains(said, refusal) {
		return errRefused
	}
	if strings.Contains(said, otherKey) {
		if _, oldErr := reached.read(waiting, "", enters); oldErr == nil {
			return errors.Join(errStayed, reached.clean(ctx))
		}
	}

	return nil
}
