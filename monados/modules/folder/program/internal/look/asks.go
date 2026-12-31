// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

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
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
)

const mean = "git commit --all --message '<why>'"

// private is how the file of a private key looks: of age, of SSH, of PuTTY, of TLS.
var private = regexp.MustCompile(`(?m)^(age-encryption\.org/v1|-----BEGIN AGE ENCRYPTED FILE-----|` +
	`PuTTY-User-Key-File-)|AGE-SECRET-KEY-(PQ-)?1|-----BEGIN [A-Z ]*PRIVATE KEY( BLOCK)?-----`)

// asks is what no machine can know: whether the owner means to take away a machine, a
// person or a device, or to let one in. A commit by hand says yes.
func (look *Look) asks(
	ctx context.Context,
	last, own, here string,
) ([]notice.Notice, error) {
	if last == "" {
		return nil, nil
	}
	before, err := look.History.Files(ctx, last)
	if err != nil {
		return nil, err //nolint:wrapcheck // It says what it did.
	}
	after, err := look.History.Files(ctx, here)
	if err != nil {
		return nil, err //nolint:wrapcheck // As above.
	}
	unsaid, err := look.History.Changed(ctx, own, here)
	if err != nil {
		return nil, err //nolint:wrapcheck // As above.
	}

	var asked []notice.Notice

	for _, gone := range without(folders(before), folders(after)) {
		if slices.ContainsFunc(unsaid, func(file string) bool { return within(gone, file) }) {
			asked = append(asked, notice.Notice{
				Files: []string{gone}, Kind: notice.Gone,
				Text: gone + " is gone, so nothing leaves the folder. To put it back, type in it: " +
					"git restore " + gone + ". If you mean it: " + mean,
			})
		}
	}
	for _, file := range unsaid {
		if name := device.Name(file); name != "" && name != look.Host && slices.Contains(after, file) {
			asked = append(asked, notice.Notice{
				Files: []string{file}, Kind: notice.Refused,
				Text: "The device " + name + " would write your folder, so nothing leaves it. " +
					"If you mean it, type in it: git add --force " + file + " && " + mean +
					". If not, delete " + file,
			})
		}
	}

	return asked, nil
}

// keys names the private keys in the folder: a history keeps what it once held.
func (look *Look) keys() ([]notice.Notice, error) {
	var found []string

	err := fs.WalkDir(os.DirFS(look.Folder), ".", func(
		file string, entry fs.DirEntry, walkErr error,
	) error {
		if walkErr != nil || !entry.Type().IsRegular() {
			return walkErr
		}
		//nolint:gosec // The folder is the one of the settings.
		content, readErr := os.ReadFile(filepath.Join(look.Folder, file))
		if readErr == nil && private.Match(content) {
			found = append(found, file)
		}

		return readErr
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

// folders is what the files belong to: a machine, a person or a device.
func folders(files []string) []string {
	var found []string

	for _, file := range files {
		what := file
		if strings.HasPrefix(file, "hosts/") || strings.HasPrefix(file, "people/") {
			for path.Dir(path.Dir(what)) != "." {
				what = path.Dir(what)
			}
		} else if device.Name(file) == "" {
			continue
		}
		if !slices.Contains(found, what) {
			found = append(found, what)
		}
	}

	return found
}

func within(folder, file string) bool {
	return file == folder || strings.HasPrefix(file, folder+"/")
}

func without(names, others []string) []string {
	return slices.DeleteFunc(slices.Clone(names), func(name string) bool {
		return slices.Contains(others, name)
	})
}
