// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx,wrapcheck // As in meet.go.
package meet

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
)

const (
	folders = 0o700
	half    = ".new"
	into    = "--output"
	pack    = "pack"
	sealed  = "sealed"
)

var (
	errCut   = errors.New("it is not the file that was left there")
	errLow   = errors.New("the disk of this machine is nearly full")
	errNoKey = errors.New("this device has no key that opens what others seal")
)

// sealed is what this device leaves on the servers: a change, and the keys that open it, or
// nothing when no other opens it.
func (among *among) sealed() string {
	if among.tip == "" || len(among.opens) == 0 {
		return ""
	}
	sum := sha256.Sum256([]byte(strings.Join(among.opens, "\n")))

	return among.tip + " " + hex.EncodeToString(sum[:])
}

// keeps says that only those who get nothing could open what this device leaves. Then the servers
// keep what they have: who put them out may lie, and it may be all that is left of this machine.
func (among *among) keeps() bool { return among.holds && len(among.opens) == 0 }

// open puts beside a sealed file what it holds, once it is the one that its name says.
func (carrier *Carrier) open(ctx context.Context, from, digest, beside string) error {
	if carrier.Opens == nil {
		return errNoKey
	}
	found, _, err := measure(from)
	if err != nil {
		return err
	}
	if found != digest {
		return errCut
	}
	if _, err = carrier.Opens.Seek(0, io.SeekStart); err != nil {
		return err
	}
	opens := age()
	opens.Input = carrier.Opens
	_, err = opens.Text(ctx, "--decrypt", "--identity", "-", into, beside, from)

	return err
}

// keyed says whether the key of this device is one: a file that is empty or damaged opens
// nothing.
func (carrier *Carrier) keyed(ctx context.Context) error {
	if carrier.Opens == nil {
		return errNoKey
	}
	if _, err := carrier.Opens.Seek(0, io.SeekStart); err != nil {
		return err
	}
	reads := age()
	reads.Name, reads.Input = "age-keygen", carrier.Opens
	if _, err := reads.Text(context.WithoutCancel(ctx), "-y"); err != nil {
		return errNoKey
	}

	return nil
}

// seal makes the file that this device leaves on the servers, when the last one is of
// another change, or for other devices, or a day old: the others learn from it that this
// device is there.
func (round *round) seal(ctx context.Context) error {
	last := round.last
	last.Fails = ""
	if last.Tried == last.What && within(last.Sealed, day) {
		return nil
	}
	last.What, last.Name, last.Large = "", "", false
	if last.Tried == "" {
		return nil
	}
	folder := filepath.Join(round.State, sealed)
	err := os.RemoveAll(folder)
	if err == nil {
		err = os.Mkdir(folder, folders)
	}
	if err == nil {
		err = round.wrap(ctx, folder)
	}
	if err != nil {
		last.Fails = brief(err)

		return fmt.Errorf("the folder is not sealed: %w", err)
	}
	last.What, last.Sealed = last.Tried, time.Now()

	return nil
}

// wrap packs what the others are given, and seals it for each of their keys. A file that is
// too large does not stay.
func (round *round) wrap(ctx context.Context, folder string) error {
	draft, room := filepath.Join(folder, half), filepath.Join(folder, pack)
	if err := round.History.Pack(ctx, round.among.tip, room); err != nil {
		return err
	}
	words := []string{"--encrypt", into, draft}
	for _, opens := range round.among.opens {
		words = append(words, "--recipient", opens)
	}
	_, err := age().Text(ctx, append(words, room)...)
	if removeErr := os.Remove(room); err == nil {
		err = removeErr
	}
	if err != nil {
		return err
	}
	digest, size, err := measure(draft)
	if err != nil {
		return err
	}
	if round.last.Large = size > round.Largest; round.last.Large {
		return os.Remove(draft)
	}
	round.last.Name = mark(round.Key) + "-" + digest

	return os.Rename(draft, filepath.Join(folder, round.last.Name))
}

// brief is what a program said when it failed, without its words: each key is a page long.
func brief(err error) string {
	const enough = 200

	said := err.Error()
	if ended, ends := errors.AsType[*command.EndError](err); ends {
		said, _, _ = strings.Cut(ended.Said, "\n")
		if said == "" {
			said = "exit status " + strconv.Itoa(ended.Code)
		}
	}

	return said[:min(len(said), enough)]
}

func age() *command.Command {
	return &command.Command{Environment: []string{"PATH=" + os.Getenv("PATH")}, Name: "age"}
}

// mark is how a file on a server says whose it is: a server that knows the key can tell,
// and it reads no name.
func mark(signs string) string {
	const length = 32

	sum := sha256.Sum256([]byte(signs))

	return hex.EncodeToString(sum[:])[:length]
}

// measure is the digest and the size of a file, once it has reached the disk.
func measure(name string) (digest string, size int64, err error) {
	opened, err := os.Open(name)
	if err != nil {
		return "", 0, err
	}
	sum := sha256.New()
	size, err = io.Copy(sum, opened)

	return hex.EncodeToString(sum.Sum(nil)), size, errors.Join(err, opened.Sync(), opened.Close())
}
