// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,godoclint,gosec,maintidx // Names and fixtures are the specification.
package main

import (
	"cmp"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/boot/program/internal/running"
)

const (
	asksWord = "left-to-type"
	absence  = "no disk that is here holds it"

	before = "newest-9 a-started 0-a a-started "
	latest = "newest-10 b-tried 0-a a-started 1-b b-tried "
	onRoot = "1-trial b-tried "
)

type update struct {
	runs, kept, waits, back, roots, root, others, says string
	trial, unguarded, dead, enters                     bool
}

func TestOneWordSaysWhatAnUpdateStillAsks(t *testing.T) {
	t.Parallel()

	for name, test := range updates() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			host := updated(t, test)

			said, code := run([]string{shows}, host)
			if code != 0 || !strings.Contains(said, test.says) {
				t.Errorf("status: %d, %q, not %q", code, said, test.says)
			}

			told, exits := run([]string{stay}, host)
			if (exits == exitRefused) != (test.root != nothing && !test.enters) {
				t.Errorf("stays: %d, %q, when the word is %s, and a disk enters: %t", exits, told,
					test.root, test.enters)
			}

			replies(t, host, 0, test.root+"\n", asksWord)
			shuts(t, filepath.Join(host.root, state))
			replies(t, host, 0, test.others+"\n", asksWord)
		})
	}
}

func TestNoWordIsSaidOnAFactThatDoesNotRead(t *testing.T) {
	t.Parallel()

	for said, breaks := range map[string]func(host *server) error{
		unrun:                               loses(currentPath),
		"read which version started: readl": loses(bootedPath),
		"read which version newest-x names: ": func(host *server) error {
			return links(*host, newestAt+"x", started)
		},
		"read which version 0-b names: readlink ": func(host *server) error {
			return os.MkdirAll(filepath.Join(host.root, rootsAt, "0-b"), 0o700)
		},
		"read whether disk 0 is here: stat ": func(host *server) error {
			shuts(t, filepath.Join(host.root, filepath.Dir(firstStart)))

			return nil
		},
		"read which disks start the server: open ": loses(started + "/" + specAt),
		"read which disks start the server: unexpected end ": func(host *server) error {
			return os.Truncate(filepath.Join(host.root, started, specAt), 0)
		},
		"read which versions the disks hold: open ": func(host *server) error {
			shuts(t, filepath.Join(host.root, rootsAt))

			return nil
		},
	} {
		host := updated(t, &update{runs: started, roots: before})
		err := breaks(&host)

		for range 2 {
			text, code := run([]string{asksWord}, host)
			if err != nil || code != exitSoftware || !strings.HasPrefix(text, prefix+said) {
				t.Errorf(unlike, said, err, code, text)
			}

			shuts(t, filepath.Join(host.root, state))
		}
	}
}

func updates() map[string]*update {
	const (
		confirms = "type:\n  sudo monad-boot confirm " + tried
		ends     = "its last write did not end"
		switches = "type:\n  nh os switch"
		another  = "newest-10 b-tried "
	)

	ofEach := func(root, others, says string, tests map[string]*update) map[string]*update {
		for _, test := range tests {
			test.root, test.others, test.says = root, others, cmp.Or(test.says, says)
		}

		return tests
	}

	all := ofEach(command, command, switches, map[string]*update{
		"tested": {runs: tried, roots: before},
		"refused once the profile moved": {
			runs: tried, roots: before + "../../profiles/system b-tried ",
		},
		"the version before the last, tested": {runs: tried, roots: before + "1-b b-tried "},
		"one that no disk took":               {runs: tried, roots: before + another},
		"one that no disk took but on trial, the only one recorded": {
			runs: tried, roots: another + onRoot + "0-a a-started ",
		},
		"the one of the older slot, tested, which no disk took again": {
			runs: tried, roots: before + another + "1-b b-tried ",
		},
		"the one before, tested once another one stays": {
			runs: started, trial: true, kept: tried, roots: latest,
		},
		"another one tested over a trial": {
			runs:  other,
			trial: true,
			roots: before + onRoot,
		},
		"held by a slot and tested, with no record": {runs: tried, roots: "1-b b-tried "},
		"another one tested, with no record":        {runs: tried},
		"on trial": {
			runs:  tried,
			trial: true,
			roots: before + onRoot,
			says:  confirms,
		},
		"on trial, once no disk took its confirmation": {
			runs: tried, trial: true, roots: before + onRoot + another, says: confirms,
		},
		"an older entry of the menu": {runs: started, roots: latest, says: behind},
		"before one that no disk took": {
			runs: started, roots: before + another, says: behind, enters: true,
		},
		"before one that a dead disk alone took": {
			runs: started, roots: "newest-9 a-started " + latest, dead: true, says: behind,
			enters: true,
		},
		"before one that no disk took, and recorded again by a write that none took": {
			runs: started, roots: before + another + "newest-11 a-started ", says: ends,
			enters: true,
		},
		"an older entry of the menu, which no disk took again": {
			runs: started, roots: latest + "newest-11 a-started ", says: ends,
		},
		"written by a confirmation that was cut": {
			runs:  tried,
			trial: true,
			kept:  tried,
			roots: latest + "newest-9 a-started ",
			says:  ends,
		},
		"written by a confirmation that was cut, then started": {
			runs: tried, trial: true, kept: tried, says: ends,
			roots: before + onRoot + another,
		},
		"kept, with no record, and not the one that started": {
			runs: tried,
			kept: tried,
			says: ends,
		},
		"written, with no slot that holds it": {
			runs: started, roots: "newest-9 a-started 1-b b-tried ", says: absence, enters: true,
		},
		"written on a disk that is dead": {
			runs: tried, trial: true, kept: tried, roots: latest, dead: true, says: absence,
			enters: true,
		},
		"written on a disk that this version does not know": {
			runs: started, roots: "newest-9 a-started 2-b a-started ", says: absence, enters: true,
		},
	})
	maps.Copy(all, ofEach(restart, command, reboots, map[string]*update{
		"waiting on trial":    {runs: tried, waits: tried, roots: before + onRoot},
		"with its guard dead": {runs: tried, unguarded: true, roots: before},
	}))
	maps.Copy(all, ofEach(restart, nothing, reboots, map[string]*update{
		"kept while another one waits": {runs: started, waits: tried, roots: before + onRoot},
	}))
	maps.Copy(all, ofEach(command, nothing, switches, map[string]*update{
		"the last one written, tested over an older one": {runs: tried, roots: latest},
	}))
	maps.Copy(all, ofEach(nothing, command, idle, map[string]*update{
		"gone back with none, and with no record": {runs: started, trial: true, back: started},
	}))
	maps.Copy(all, ofEach(nothing, nothing, idle, map[string]*update{
		"confirmed": {runs: tried, trial: true, kept: tried, roots: latest},
		"the one before, confirmed in place of the one on trial": {
			runs: started, trial: true, kept: started,
			roots: before + "../../profiles/system b-tried ",
		},
		"written on a disk, with another one dead": {runs: started, roots: before, dead: true},
		"gone back by a restart": {
			runs:  started,
			roots: before + onRoot,
			says:  left,
		},
		"gone back with none": {
			runs: started, trial: true, back: started, roots: before + onRoot, says: left,
		},
		"recorded again by a write that no disk took": {
			runs: started, roots: before + "newest-10 a-started ",
		},
		"the one that started, with no record": {runs: started, roots: "0-a b-tried "},
	}))

	return all
}

func updated(t *testing.T, test *update) server {
	t.Helper()

	seen := test.runs
	if test.unguarded {
		seen = ""
	}

	host, _ := serves(t, test.runs, test.kept, seen)
	if test.trial {
		restarted(t, host)
	}

	err := os.WriteFile(filepath.Join(host.root, state, paused), []byte(test.waits), 0o600)
	if test.back != "" {
		err = errors.Join(err, running.Return(host.root, test.back))
	}

	if test.dead {
		err = errors.Join(err, os.Remove(filepath.Join(host.root, secondStart)))
	}

	for pair := range slices.Chunk(strings.Fields(test.roots), 2) {
		err = errors.Join(err, links(host, rootsAt+pair[0], "/nix/store/"+pair[1]))
	}

	if err != nil {
		t.Fatal(err)
	}

	return host
}

func shuts(t *testing.T, folder string) {
	t.Helper()

	err := os.Chmod(folder, 0)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		openErr := os.Chmod(folder, 0o700)
		if openErr != nil {
			t.Error(openErr)
		}
	})
}
