// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package history keeps the folder of an owner in Git, beside that folder. The
// owner has their own branch, to read and to write by hand; the others are given
// Shared alone, where each change is signed by the device that made it.
package history

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

const (
	// Branch is the one of the owner.
	Branch = "folder"
	// Shared is what the others are given.
	Shared = "refs/monad/folder"

	owned    = "refs/heads/" + Branch
	pointer  = ".git"
	private  = 0o700
	readable = 0o644
)

var (
	// ErrFile says that the folder holds what is no plain file.
	ErrFile = errors.New("it is a link, or a folder with a Git history of its own")
	// ErrOther says that the folder has a history that is not this one.
	ErrOther = errors.New("this folder already has a Git history of its own: move its .git away")

	excluded = []string{".", ":(exclude,top)copied", ":(exclude,glob)**/.monad-folder-*"}
)

// History is the one of a folder.
type History struct {
	git    command.Command
	folder string
	drafts string
}

// Settings is what a history needs to know.
type Settings struct {
	// Git is the program.
	Git string
	// Folder is the one of the owner.
	Folder string
	// Place is where the history is.
	Place string
	// Name is the device that signs.
	Name string
	// Key is the public half of its key, which an agent holds.
	Key string
	// Agent is the socket of that agent.
	Agent string
	// Keygen is the ssh-keygen that signs.
	Keygen string
}

// Open is the history of a folder: the first time, it begins.
func Open(ctx context.Context, settings *Settings) (*History, error) {
	history := &History{
		drafts: filepath.Dir(settings.Place),
		folder: settings.Folder,
		git: command.Command{
			Environment: []string{
				"GIT_ATTR_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
				"GIT_DIR=" + settings.Place, "GIT_WORK_TREE=" + settings.Folder, "LC_ALL=C",
				"HOME=/var/empty", "PATH=" + os.Getenv("PATH"), "SSH_AUTH_SOCK=" + settings.Agent,
			},
			Name: settings.Git,
			Words: []string{
				"-c", "core.fsync=all", "-c", "core.hooksPath=/dev/null", "-c", "core.autocrlf=false",
				"-c", "gpg.format=ssh", "-c", "gpg.ssh.program=" + settings.Keygen,
				"-c", "user.signingKey=key::" + settings.Key,
				"-c", "user.name=" + settings.Name, "-c", "user.email=" + settings.Name,
			},
		},
	}

	if _, err := os.Stat(filepath.Join(settings.Place, "HEAD")); errors.Is(err, fs.ErrNotExist) {
		if _, err = history.git.Text(ctx, "init", "--quiet", "--object-format=sha256",
			"--initial-branch="+Branch); err != nil {
			return nil, fmt.Errorf("the history of the folder does not begin: %w", err)
		}
	}

	return history, history.point(settings.Place)
}

// Changed is the files that differ between two trees or changes.
func (history *History) Changed(ctx context.Context, from, to string) ([]string, error) {
	printed, err := history.git.Output(ctx, nil,
		"diff-tree", "-r", "-z", "--name-only", "--no-renames", from, to)
	if err != nil {
		return nil, fmt.Errorf("the changed files: %w", err)
	}

	return split(printed), nil
}

// Content is a file of a tree or change, and whether it is there.
func (history *History) Content(ctx context.Context, of, file string) ([]byte, bool, error) {
	files, err := history.Files(ctx, of)
	if err != nil {
		return nil, false, err
	}
	for _, there := range files {
		if there == file {
			content, readErr := history.git.Output(ctx, nil, "cat-file", "blob", of+":"+file)
			if readErr != nil {
				return nil, false, fmt.Errorf("%s: %w", file, readErr)
			}

			return content, true, nil
		}
	}

	return nil, false, nil
}

// Export writes the files of a tree in an empty folder.
func (history *History) Export(ctx context.Context, tree, into string) error {
	git, done, err := history.apart()
	if err != nil {
		return err
	}
	defer done()

	if _, err = git.Text(ctx, "read-tree", tree); err == nil {
		_, err = git.Text(ctx, "checkout-index", "--all", "--prefix="+into+"/")
	}
	if err != nil {
		return fmt.Errorf("a copy of the folder: %w", err)
	}

	return nil
}

// Files is each file of a tree or change.
func (history *History) Files(ctx context.Context, of string) ([]string, error) {
	printed, err := history.git.Output(ctx, nil, "ls-tree", "-r", "-z", "--name-only", of)
	if err != nil {
		return nil, fmt.Errorf("the files of the folder: %w", err)
	}

	return split(printed), nil
}

// Here is the tree of what the folder holds now. A folder with what is no plain
// file has none.
func (history *History) Here(ctx context.Context) (string, error) {
	git, done, err := history.apart()
	if err != nil {
		return "", err
	}
	defer done()

	if _, err = git.Text(ctx, append(
		[]string{"add", "--force", "--all", "--"}, excluded...)...); err != nil {
		return "", fmt.Errorf("the folder does not read whole: %w", err)
	}
	listed, err := git.Output(ctx, nil, "ls-files", "--stage", "-z")
	if err != nil {
		return "", fmt.Errorf("the files of the folder: %w", err)
	}
	for _, file := range split(listed) {
		if !strings.HasPrefix(file, "100") {
			return "", fmt.Errorf("%s: %w", file[strings.Index(file, "\t")+1:], ErrFile)
		}
	}
	tree, err := git.Text(ctx, "write-tree")
	if err != nil {
		return "", fmt.Errorf("the state of the folder: %w", err)
	}

	return tree, nil
}

// On is the branch of Git that the folder is on, or no name.
func (history *History) On(ctx context.Context) (string, error) {
	name, err := history.git.Text(ctx, "branch", "--show-current")
	if err != nil {
		return "", fmt.Errorf("the branch of the folder: %w", err)
	}

	return name, nil
}

// apart is Git with an index of its own, so that the one of the owner stays.
func (history *History) apart() (command.Command, func(), error) {
	folder, err := os.MkdirTemp(history.drafts, "index-*")
	if err != nil {
		return command.Command{}, nil, fmt.Errorf("a draft of the folder: %w", err)
	}

	return history.git.With("GIT_INDEX_FILE=" + filepath.Join(folder, "index")),
		func() { os.RemoveAll(folder) }, nil //nolint:errcheck // The next start empties it.
}

// point writes in the folder where its history is, as Git reads it: in the folder
// itself, each command of Nix would copy the history where every user reads.
func (history *History) point(to string) error {
	file := filepath.Join(history.folder, pointer)
	want := "gitdir: " + to + "\n"

	have, err := os.ReadFile(file) //nolint:gosec // The folder is the one of the settings.
	switch {
	case err == nil && string(have) == want:
		return nil
	case errors.Is(err, fs.ErrNotExist):
		return place.Write(file, []byte(want), readable) //nolint:wrapcheck // It names the file.
	default:
		return fmt.Errorf("%s: %w", file, ErrOther)
	}
}

func split(printed []byte) []string {
	return strings.FieldsFunc(string(printed), func(letter rune) bool { return letter == 0 })
}
