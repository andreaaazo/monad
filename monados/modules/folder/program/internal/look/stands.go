// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in look.go.
package look

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/judge"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
)

const inPlace = "here "

// stands is what nh would build of this machine from the folder itself, and not what a copy of a
// state says that it is: the folder alone has its .git, what a build or a copy left there, an
// empty folder and the time of each file. A flake.nix can ask for any of them, and be one machine
// in the copy and another here. It is worked out once for each folder that it was, and what is
// wrong once more after an hour: it may have been of this machine.
func (look *Look) stands(ctx context.Context, seen *looked) (*verdict, error) {
	now, err := printed(look.Folder)
	if err != nil {
		return nil, err
	}
	known := seen.Judged[now]
	if known != nil && (known.Wrong == "" || lately(known.At)) {
		return known, nil
	}
	found := &verdict{At: time.Now()}
	builds, err := look.Judge.Builds(ctx, look.Folder, look.Host)
	found.Makes = map[string]string{look.Host: builds}
	if errors.Is(err, judge.ErrMachine) {
		found.Wrong = err.Error()
		err = nil
	}
	if err != nil {
		return nil, err
	}
	maps.DeleteFunc(seen.Judged, func(state string, _ *verdict) bool {
		return strings.HasPrefix(state, inPlace)
	})
	seen.Judged[now] = found

	return found, look.keep(seen)
}

// unsure is a machine that Nix cannot judge now. With nothing new since the last switch there is
// nothing to say. Else it is said: a flake.nix may make Nix fail here alone, by words of its own,
// and
// then the switch brings what nobody was told of.
func (look *Look) unsure(
	ctx context.Context,
	seen *looked,
	why error,
	shared string,
) ([]notice.Notice, error) {
	says, err := look.told(ctx, seen, shared)
	if says == "" && err == nil {
		return nil, nil
	}
	ends, err := look.switches(ctx, seen, shared)

	return []notice.Notice{{
		Kind: notice.Unjudged, Text: "Whether this machine runs the folder cannot be told: " +
			why.Error() + ". " + ends,
	}}, err
}

// lately says whether it was within the hour, by a clock that may have been wrong.
func lately(when time.Time) bool {
	age := time.Since(when)

	return age >= 0 && age < again
}

// falls is a folder that makes no machine where it stands, though each change was one that does:
// whoever wrote since the last switch may have made it so.
func (look *Look) falls(
	ctx context.Context,
	seen *looked,
	why, shared string,
) ([]notice.Notice, error) {
	says, err := look.told(ctx, seen, shared)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	text := "The folder makes no machine as it stands here: " + why
	switch {
	case err != nil:
		text += ". Who changed it cannot be told: " + err.Error()
	case says != "":
		text += ". Since the last switch here: " + says
	default:
	}

	return []notice.Notice{{
		Kind: notice.Broken, Text: text + ". To read what changed, type in the folder: " + reads,
	}}, nil
}

// printed is another one as soon as Nix could read a folder otherwise: by a name, what it is, its
// size, or its time, which a link that leads elsewhere has too. A file that goes meanwhile, as the
// one of an editor, is not there.
func printed(folder string) (string, error) {
	sum := sha256.New()
	err := filepath.WalkDir(folder, func(place string, entry fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		is, err := entry.Info()
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(sum, "%s\x00%s\x00%d\x00%d\x00", place, is.Mode(), is.Size(),
			is.ModTime().UnixNano())

		return err
	})
	if err != nil {
		return "", fmt.Errorf("the folder does not read whole: %w", err)
	}

	return inPlace + hex.EncodeToString(sum.Sum(nil)), nil
}
