// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in meet.go.
package meet

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
)

// tries is how often a day a file that does not open is asked for.
const tries = 3

// leaf is the name of a file on a server: whose it is, what it holds, and whether it is
// still on its way.
var leaf = regexp.MustCompile(`^([0-9a-f]{32})-([0-9a-f]{64})(\.new)?$`)

var (
	// errUnkept is a file that did not come whole from a server that still answers.
	errUnkept = errors.New("the file is not kept")
	errWide   = errors.New("the file is larger than any that a device leaves")
)

// left is a file of another device on a server.
type left struct{ name, digest, owner string }

// serve is one server: this device leaves its file there unless it is there, takes away
// what it left before and what no device of the folder left, then takes what is new, also from
// one that writes nothing.
func (round *round) serve(ctx context.Context, server *other) error {
	answer := round.last.answer(server.name)
	answer.Refused = false
	names, err := round.list(ctx, server)
	if err != nil {
		return err
	}
	answer.Missed = false
	answer.lists(names)
	answer.counts()
	come, does := round.sort(answer, names)
	if len(does) > 0 {
		_, err = round.sftp(ctx, server, does...)
	}
	answer.Refused = errors.Is(whose(err), errUnkept)
	if err != nil && !answer.Refused {
		return err
	}
	if err == nil {
		answer.Kept = round.last.Name
	}
	for _, file := range come {
		err = errors.Join(err, round.take(ctx, server, &file))
	}

	return err
}

// list is the files that devices left on a server, each once, and no more than so many: a
// server may say anything. Those of nobody never hide the others.
func (round *round) list(ctx context.Context, server *other) ([]string, error) {
	const most = 256

	listed, err := round.sftp(ctx, server, "@ls -1")
	names := slices.DeleteFunc(strings.Fields(listed), func(name string) bool {
		return !leaf.MatchString(name)
	})
	slices.Sort(names)

	var known, strange []string
	for _, name := range slices.Compact(names) {
		owner := leaf.FindStringSubmatch(name)[1]
		if owner == mark(round.Key) || round.among.marks[owner] != "" {
			known = append(known, name)
		} else {
			strange = append(strange, name)
		}
	}

	return append(known[:min(len(known), most)], strange[:min(len(strange), most)]...), err
}

// sort says which files of a server this device takes, and what it does there first.
func (round *round) sort(answer *answer, names []string) (come []left, does []string) {
	own := round.last.Name
	if own != "" && !slices.Contains(names, own) {
		does = []string{
			"@put -f \"" + filepath.Join(round.State, sealed, own) + "\" " + own + half,
			"@rename " + own + half + " " + own,
		}
	}
	for _, name := range names {
		parts := leaf.FindStringSubmatch(name)
		owner := round.among.marks[parts[1]]
		switch {
		case owner == "" && round.stale(answer, name, parts[1]):
			does = append(does, "-@rm "+name)
		case owner != "" && parts[3] == "" && round.wants(answer, name):
			come = append(come, left{digest: parts[2], name: name, owner: owner})
		default:
		}
	}

	return come, does
}

// stale says whether a file that no other device of the folder left has to go: an older one of
// this device, once a newer one takes its place or nobody is there to open it, and one that
// was strange for a day. A day that begins later than now is of a clock that was ahead.
func (round *round) stale(answer *answer, name, owner string) bool {
	if owner == mark(round.Key) {
		alone := round.among.tip != "" && len(round.among.opens) == 0

		return name != round.last.Name && (round.last.Name != "" || alone)
	}
	from, known := answer.Strange[name]
	if !known || from.After(time.Now()) {
		answer.Strange[name] = time.Now()

		return false
	}

	return !within(from, day)
}

// wants says whether a file is still to take: a few times a day from each server that has it,
// until one gives it whole.
func (round *round) wants(answer *answer, name string) bool {
	_, done := round.last.Done[name]

	return !done && answer.Tries[name] < tries
}

// sftp is what a server answers to some commands. It gets little room, since what it
// answers may never end.
func (round *round) sftp(ctx context.Context, server *other, lines ...string) (string, error) {
	const memory, most = 256 << 20, 1 << 20

	folder, err := os.MkdirTemp("", "server-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(folder) //nolint:errcheck // The unit has a /tmp of its own.

	known, own, err := round.keep(folder, them+" "+server.Identity+"\n")
	if err != nil {
		return "", err
	}
	runs := command.Command{
		Environment: os.Environ(),
		Most:        most,
		Name:        "prlimit",
		Words: slices.Concat(
			[]string{
				"--as=" + strconv.Itoa(memory), "--fsize=" + strconv.FormatInt(round.Largest, 10),
				"--", "sftp", "-b", "-", "-F", nothing,
			},
			round.enters(known, own),
		),
	}
	place := net.JoinHostPort(server.Address, strconv.Itoa(round.Door.Port))
	said, err := runs.Output(ctx, []byte(strings.Join(lines, "\n")+"\n"),
		"sftp://"+round.Door.Account+"@"+place)

	return string(said), err
}

// take is one file of another device. One that does not open, or is too large, is asked for
// a few times a day.
func (round *round) take(ctx context.Context, server *other, file *left) error {
	room, err := os.MkdirTemp("", "take-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(room) //nolint:errcheck // The unit has a /tmp of its own.

	from := filepath.Join(room, sealed)
	if _, err = round.sftp(ctx, server, "@get "+file.name+" \""+from+"\""); err != nil {
		came, statErr := os.Stat(from)
		if statErr != nil || came.Size() < round.Largest {
			return whose(err)
		}

		return round.blames(ctx, server, file, errWide)
	}
	when, err := round.unseal(ctx, from, file)
	if err != nil {
		return round.blames(ctx, server, file, err)
	}
	round.last.Done[file.name] = time.Now()
	delete(round.last.answer(server.name).Spoiled, file.name)
	if now := time.Now(); when.After(now) {
		when = now
	}
	if when.After(round.last.Heard[file.owner]) {
		round.last.Heard[file.owner] = when
	}

	return nil
}

// blames counts a try of a file that did not open, and notes what this machine lacks, which
// gives it back. With nothing lacking, a server that has another content than it was left is to
// blame, after the last try: one that does not open as it was left may be for other devices. A machine that is turned off blames nobody; a file that takes all the time of
// a server is to blame, or none after it would ever come.
func (round *round) blames(ctx context.Context, server *other, file *left, err error) error {
	if errors.Is(ctx.Err(), context.Canceled) {
		return ctx.Err()
	}
	log.Printf(failed, file.name+", of "+file.owner, err)
	answer := round.last.answer(server.name)
	answer.Tries[file.name]++
	if fault := round.lacks(ctx); fault != nil {
		round.last.Stuck = fault.Error()

		return ctx.Err()
	}
	if _, known := answer.Spoiled[file.name]; !known && errors.Is(err, errCut) &&
		answer.Tries[file.name] >= tries {
		answer.Spoiled[file.name] = time.Now()
	}

	return ctx.Err()
}

func (round *round) unseal(ctx context.Context, from string, file *left) (time.Time, error) {
	beside := filepath.Join(filepath.Dir(from), pack)
	if err := round.open(ctx, from, file.digest, beside); err != nil {
		return time.Time{}, err
	}

	return round.History.Unpack(ctx, file.owner, round.among.signs[file.owner], beside, round.Room)
}

// whose is why a file did not come: sftp ends with 1 when it cannot write it, or the server does
// not read it, and with 255 when the server went.
func whose(err error) error {
	if ended, is := errors.AsType[*command.EndError](err); is && ended.Code == 1 {
		return fmt.Errorf("%w: %w", errUnkept, err)
	}

	return err
}
