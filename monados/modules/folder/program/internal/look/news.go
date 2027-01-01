// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in look.go.
package look

import (
	"cmp"
	"context"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/rights"
)

const (
	running = "runs.json"

	// Less is how the owner reads what another device wrote. It would else obey what a file holds:
	// a
	// color hides a line, and a backspace takes away the letters before it.
	Less = " | less -+R -U"

	// Git would call a file that says so binary.
	reads = "git diff --text " + history.Runs + Less
	types = "nh os switch"
)

// tale is what a look said of the changes that this machine does not run, and of which.
type tale struct {
	Since string `json:"since"`
	Until string `json:"until"`
	Says  string `json:"says"`
}

// runs notes what this machine keeps, and which state of the folder first made it. A state that
// makes the same machine is not one that its owner let in: what it brought may do nothing until
// a later one.
type runs struct {
	Made  map[string]string `json:"made"`
	Keeps string            `json:"keeps"`
}

// keeps notes that this machine keeps what a state makes: once for each switch of its owner.
func (look *Look) keeps(ctx context.Context, makes, shared string) error {
	noted := look.runs()
	if noted.Keeps == makes {
		return nil
	}
	if err := look.History.Run(ctx, cmp.Or(noted.Made[makes], shared)); err != nil {
		return err
	}

	return look.notes(&runs{Keeps: makes})
}

// first notes the first state that makes another machine than this one keeps.
func (look *Look) first(makes, shared string) error {
	noted := look.runs()
	if noted.Made[makes] != "" {
		return nil
	}
	if noted.Made == nil {
		noted.Made = make(map[string]string)
	}
	noted.Made[makes] = shared

	return look.notes(noted)
}

// runs is what was noted, or nothing: one that does not read costs the names of one switch.
func (look *Look) runs() *runs {
	noted := &runs{}
	content, err := os.ReadFile(filepath.Join(look.State, running))
	if err != nil || json.Unmarshal(content, noted) != nil {
		return &runs{}
	}

	return noted
}

func (look *Look) notes(noted *runs) error {
	content, err := json.Marshal(noted)
	if err != nil {
		return err
	}

	return place.Write(filepath.Join(look.State, running), content, readable)
}

// switches is how a line ends that asks for a switch. What another device wrote becomes root here
// by it, whatever the owner switches for: so it says who changed what since the last one, and how
// to read it. What cannot be told stops no look: one that stops hears of no device that went out.
func (look *Look) switches(ctx context.Context, seen *looked, shared string) (string, error) {
	const first = "To read it first, type in the folder: " + reads + ". Then type: " + types

	says, err := look.told(ctx, seen, shared)
	switch {
	case ctx.Err() != nil:
		return "", ctx.Err()
	case err != nil:
		//nolint:nilerr // The line says it.
		return "The switch brings what came since the last one, and who changed it cannot be " +
			"told: " + err.Error() + ". " + first, nil
	case says == "":
		return "Type: " + types, nil
	default:
		return "The switch brings what came since the last one: " + says + ". " + first, nil
	}
}

// brings takes what the others gave, and is what the owner reads of it and of what waits here: a
// switch for that takes what came too.
func (look *Look) brings(
	ctx context.Context,
	waits []notice.Notice,
) (said []notice.Notice, came bool, err error) {
	stay, came, err := look.takes(ctx)
	if err != nil || !came || len(waits) == 0 {
		return slices.Concat(waits, stay), came, err
	}
	tips, err := look.History.Tips(ctx)
	if err != nil {
		return nil, false, err
	}
	here, err := look.History.Here(ctx)
	if err != nil {
		return nil, false, err
	}
	change, err := look.compare(ctx, tips, here)
	if err != nil {
		return nil, false, err
	}
	waits, err = look.ready(ctx, change)

	return slices.Concat(waits, stay), came, err
}

// ends is how the line of a state ends which makes another machine than this one keeps: the first
// such state is what the switch lets in.
func (look *Look) ends(
	ctx context.Context,
	seen *looked,
	makes, shared string,
) (string, error) {
	if err := look.first(makes, shared); err != nil {
		return "", err
	}

	return look.switches(ctx, seen, shared)
}

// told is who changed what since the last switch, or nothing. It is worked out once.
func (look *Look) told(ctx context.Context, seen *looked, shared string) (string, error) {
	since, err := look.History.Ran(ctx)
	if err != nil || since == "" {
		return "", err
	}
	if seen.Told != nil && seen.Told.Since == since && seen.Told.Until == shared {
		return seen.Told.Says, nil
	}
	wrote, err := look.writers(ctx, since, shared)
	if err != nil {
		return "", err
	}
	seen.Told = &tale{Since: since, Until: shared, Says: strings.Join(wrote, "; ")}

	return seen.Told.Says, look.keep(seen)
}

// writers is each device that wrote some of the files that differ from a state, with them: first
// who wrote what this machine is made of. A file is of each device that wrote it, not of the last
// one. What this device wrote is no news.
func (look *Look) writers(ctx context.Context, before, next string) ([]string, error) {
	files, err := look.History.Changed(ctx, before, next)
	if err != nil {
		return nil, err
	}
	changes, err := look.History.Since(ctx, before, next)
	if err != nil {
		return nil, err
	}
	signs, err := look.History.Signs(ctx, slices.Compact(slices.Sorted(
		slices.Values(slices.Concat(slices.Collect(maps.Values(changes))...)),
	)))
	if err != nil {
		return nil, err
	}
	now, then, err := look.keysOfBoth(ctx, next, before)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(files, func(one, other string) int {
		return cmp.Compare(look.weight(one), look.weight(other))
	})

	return byWriter(files, changes, func(change string) string {
		if signs[change] == rights.Fingerprint(look.Own.Signs) {
			return ""
		}

		return whose(signs[change], now, then)
	}), nil
}

// byWriter is each name with its files, in the order of those.
func byWriter(files []string, changes map[string][]string, name func(string) string) []string {
	var writers []string
	theirs := make(map[string][]string)
	for _, file := range files {
		for _, writer := range distinct(changes[file], name) {
			if theirs[writer] == nil {
				writers = append(writers, writer)
			}
			theirs[writer] = append(theirs[writer], file)
		}
	}
	for position, writer := range writers {
		writers[position] = writer + " changed " + few(theirs[writer])
	}

	return writers
}

// distinct is each name of some changes, once, and none for one that has no name.
func distinct(changes []string, name func(string) string) []string {
	var names []string
	for _, change := range changes {
		if one := name(change); one != "" && !slices.Contains(names, one) {
			names = append(names, one)
		}
	}

	return names
}

// weight puts first what every machine is made of, then what this one is, and last the others.
func (look *Look) weight(file string) int {
	switch {
	case file == "flake.nix":
		return 0
	case file == history.Lock:
		return 1
	case strings.HasPrefix(file, machines+look.Host+"/"):
		return 2
	case strings.HasPrefix(file, machines):
		return 4 //nolint:mnd // It is a place in a line.
	default:
		return 3 //nolint:mnd // It is a place in a line.
	}
}
