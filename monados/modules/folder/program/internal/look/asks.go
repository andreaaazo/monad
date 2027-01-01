// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx,wrapcheck // As in look.go.
package look

import (
	"context"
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
	held, err := look.History.Holds(ctx, change.tips, private)
	if err != nil {
		return nil, err
	}
	if len(held) > 0 {
		return []notice.Notice{{
			Files: held, Kind: notice.Refused,
			Text: "A commit by hand holds a private key, so nothing leaves the folder: " +
				strings.Join(held, ", ") + ". To take your commits back and keep your files, " +
				"type in it: " + takesBack(change.tips),
		}}, nil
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

	return append(gone(before, after, unsaid, mean), look.comers(after, unsaid, mean)...), nil
}

// comers is each device that a file written by hand would let in.
func (look *Look) comers(after, unsaid []string, mean string) []notice.Notice {
	var asked []notice.Notice

	for _, file := range unsaid {
		name := device.Name(file)
		if name != "" && name != look.Host && slices.Contains(after, file) {
			asked = append(asked, notice.Notice{
				Files: []string{file},
				Kind:  notice.Refused,
				Text: "The device " + name + " would " + look.does(
					file,
				) + " your folder, so nothing leaves it. " +
					"If you mean it, type in it: git add --force " +
					notice.Typed(file) + " && " + mean +
					". If not, delete " + file,
			})
		}
	}

	return asked
}

// does is what the device of a file may do with the folder.
func (look *Look) does(file string) string {
	content, err := os.ReadFile(filepath.Join(look.Folder, file))
	if err != nil {
		return writes
	}
	if comes, readErr := device.Read(file, content); readErr == nil && comes.Signs == "" {
		return "open"
	}

	return writes
}

// keys names the private keys in the folder: a history keeps what it once held.
func (look *Look) keys() ([]notice.Notice, error) {
	var found []string

	pattern := regexp.MustCompile(`(?m)` + private)
	err := fs.WalkDir(os.DirFS(look.Folder), ".", func(
		file string, entry fs.DirEntry, err error,
	) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		content, err := os.ReadFile(filepath.Join(look.Folder, file))
		if pattern.Match(content) {
			found = append(found, file)
		}

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("the folder does not read whole: %w", err)
	}
	if len(found) == 0 {
		return nil, nil
	}

	return []notice.Notice{{
		Files: found, Kind: notice.Refused,
		Text: "A private key is in the folder, so nothing leaves it. Move it out, and make " +
			"another if no passphrase guards it: " + strings.Join(found, ", "),
	}}, nil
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
		} else if !strings.HasPrefix(what, "hosts/") && !strings.HasPrefix(what, "people/") {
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
