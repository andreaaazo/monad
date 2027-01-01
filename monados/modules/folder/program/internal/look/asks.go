// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx,wrapcheck // As in look.go.
package look

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
)

const (
	// Each person has a folder here.
	people = "people/"
	// Each machine has one here.
	machines = "hosts/"

	unread  = "the folder does not read whole: %w"
	commits = "git commit --all --message '<why>'"
	writes  = "write"

	// It is how the file of a private key looks: of age, of SSH, of PuTTY, of TLS.
	private = `^(age-encryption\.org/v1|-----BEGIN AGE ENCRYPTED FILE-----|` +
		`PuTTY-User-Key-File-)|AGE-SECRET-KEY-(PQ-)?1|-----BEGIN [A-Z ]*PRIVATE KEY( BLOCK)?-----`
)

// asks is what no machine can know: whether the owner means to take away a machine, a
// person or a device, or to let one in. A commit by hand after the last change that was
// given says yes. A key in such a commit stops everything, the first time too.
func (look *Look) asks(ctx context.Context, change *change) ([]notice.Notice, error) {
	refused, err := look.refuses(ctx, change.tips)
	if err != nil || len(refused) > 0 {
		return refused, err
	}
	if change.tips.Shared == "" {
		return nil, nil
	}

	said, mean := change.tips.Own, commits
	if !change.tips.Follows {
		said, mean = change.tips.Shared, takesBack(change.tips)+" && "+commits
	}
	before, err := look.History.Files(ctx, change.tips.Shared)
	if err != nil {
		return nil, err
	}
	after, err := look.History.Files(ctx, change.here)
	if err != nil {
		return nil, err
	}
	unsaid, err := look.History.Changed(ctx, said, change.here)
	if err != nil {
		return nil, err
	}

	comers, err := look.comers(ctx, change, after, unsaid)
	if err != nil {
		return nil, err
	}

	return append(gone(before, after, unsaid, mean), look.strangers(comers, mean)...), nil
}

// comers is each file, written by hand, of a device that would come in.
func (look *Look) comers(
	ctx context.Context,
	change *change,
	after, unsaid []string,
) ([]string, error) {
	var files []string

	for _, file := range unsaid {
		name := device.Name(file)
		if name == "" || name == look.Host || !slices.Contains(after, file) {
			continue
		}
		carries, err := look.onlyCarries(ctx, change, file)
		if err != nil {
			return nil, err
		}
		if !carries {
			files = append(files, file)
		}
	}

	return files, nil
}

// does is what the device of a file may do with the folder.
func (look *Look) does(file string) string {
	content, err := os.ReadFile(filepath.Join(look.Folder, file))
	if err != nil {
		return writes
	}
	comes, err := device.Read(file, content)
	switch {
	case err != nil || comes.Signs != "":
		return writes
	case comes.Address != "":
		return "carry"
	default:
		return "open"
	}
}

// keys names the private keys in the folder: a history keeps what it once held.
func (look *Look) keys(ctx context.Context) ([]notice.Notice, error) {
	stays, leftErr := look.History.Left(ctx)
	if leftErr != nil && !errors.Is(leftErr, history.ErrFile) &&
		!errors.Is(leftErr, history.ErrMany) {
		return nil, leftErr
	}
	found, err := privates(look.Folder, stays.Large)
	if err != nil || len(found) == 0 {
		return nil, err
	}

	return []notice.Notice{{
		Files: found, Kind: notice.Refused,
		Text: "A private key is in the folder, so nothing leaves it. Move it out, and make " +
			"another if no passphrase guards it: " + strings.Join(found, ", "),
	}}, nil
}

// privates is each file of a folder with a private key. What another device gives is asked the
// same as what is here, or one file that only this folder finds would stop each later look. Some
// files are not read: those that no device gets, which may be larger than the memory.
func privates(folder string, aside []string) ([]string, error) {
	var found []string

	pattern := regexp.MustCompile(`(?m)` + private)
	err := fs.WalkDir(os.DirFS(folder), ".", func(
		file string, entry fs.DirEntry, err error,
	) error {
		if err != nil || !entry.Type().IsRegular() || slices.Contains(aside, file) {
			return err
		}
		content, err := os.ReadFile(filepath.Join(folder, file))
		if pattern.Match(content) {
			found = append(found, file)
		}

		return err
	})
	if err != nil {
		return nil, fmt.Errorf(unread, err)
	}

	return found, nil
}

// onlyCarries says whether a file is of a server, which reads and writes nothing of the
// folder, and was of no device before: nobody is let in by it, or put out.
func (look *Look) onlyCarries(ctx context.Context, change *change, file string) (bool, error) {
	before, err := look.History.Content(ctx, change.tips.Shared, file)
	if err != nil {
		return false, err
	}
	now, err := look.History.Content(ctx, change.here, file)
	if err != nil {
		return false, err
	}

	return isServer(file, now) && (len(before) == 0 || isServer(file, before)), nil
}

// isServer says whether the content of a file is of a server, and holds nothing else: the
// evaluation of a machine may read there what this program does not. The question names one
// that does not read.
func isServer(file string, content []byte) bool {
	one, err := device.Read(file, content)
	if err != nil || one.Address == "" {
		return false
	}
	whole, err := json.Marshal(one)
	var held bytes.Buffer

	return err == nil && json.Compact(&held, content) == nil && bytes.Equal(held.Bytes(), whole)
}

// owners is what the files belong to: a machine, a person or a device.
func owners(files []string) []string {
	var found []string

	for _, file := range files {
		what := path.Dir(file)
		for strings.Count(what, "/") > 1 {
			what = path.Dir(what)
		}
		if device.Name(file) != "" {
			what = file
		} else if !strings.HasPrefix(what, machines) && !strings.HasPrefix(what, people) {
			continue
		}
		if !slices.Contains(found, what) {
			found = append(found, what)
		}
	}

	return found
}

// gone is each machine, person or device that is no longer there, and nobody said so.
func gone(before, after, unsaid []string, mean string) []notice.Notice {
	var asked []notice.Notice

	there := owners(after)
	for _, what := range owners(before) {
		if slices.Contains(there, what) || !slices.ContainsFunc(unsaid, func(file string) bool {
			return file == what || strings.HasPrefix(file, what+"/")
		}) {
			continue
		}
		asked = append(asked, notice.Notice{
			Files: []string{what}, Kind: notice.Gone,
			Text: what + " is gone, so nothing leaves the folder. To put it back, type in it: " +
				"git restore --source=" + history.Shared + " --staged --worktree " +
				notice.Typed(what) +
				". If you mean it: " + mean,
		})
	}

	return asked
}

// takesBack is what the owner types to take their commits back, and keep their files.
func takesBack(tips *history.Tips) string {
	if tips.Shared == "" {
		return "git update-ref -d HEAD"
	}

	return "git reset " + history.Shared
}

// refuses says which commit by hand no device may have: one that is too much for the others, or
// that
// holds a private key. The first is asked first, as the second reads each file.
func (look *Look) refuses(ctx context.Context, tips *history.Tips) ([]notice.Notice, error) {
	heavy, err := look.heavy(ctx, tips)
	if err != nil || len(heavy) > 0 {
		return heavy, err
	}
	held, err := look.History.Holds(ctx, tips, private)
	if err != nil || len(held) == 0 {
		return nil, err
	}

	return []notice.Notice{{
		Files: held, Kind: notice.Refused,
		Text: "A commit by hand holds a private key, so nothing leaves the folder: " +
			strings.Join(held, ", ") + ". To take your commits back and keep your files, " +
			"type in it: " + takesBack(tips),
	}}, nil
}

// strangers asks of each device that comes in.
func (look *Look) strangers(files []string, mean string) []notice.Notice {
	asked := make([]notice.Notice, 0, len(files))
	for _, file := range files {
		asked = append(asked, notice.Notice{
			Files: []string{file},
			Kind:  notice.Refused,
			Text: "The device " + device.Name(file) + " would " + look.does(file) +
				" your folder, so nothing leaves it. If you mean it, type in it: git add --force " +
				notice.Typed(file) + " && " + mean + ". If not, delete " + file,
		})
	}

	return asked
}
