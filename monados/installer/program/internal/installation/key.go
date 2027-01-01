// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; work names the step that failed.
package installation

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	mostOfKey    = 4096
	notAgeKey    = 1
	onePublicKey = `^age1pq1[0-9a-z]+\n$`
)

const otherKeyFormat = `
This ISO has another public key of the secrets of %[1]s than the server, or none: the new version
names the one of the server.`

const bringKeyText = `
Your folder needs the public key of this server before the next update, as this ISO had another one,
or none. Once it has started, do "Bring the Files of a Server into Your Folder" of
installer/README.md, then seal the secrets for that key, as the last step of its repair says.`

const sealFormat = `
   Its public key of the secrets of %[1]s was another one, or none, and now is right. If the folder
   has secrets, seal them for it before step 4, with a copy of the key of their owner for COPY, and
   update %[1]s after:
     nix --extra-experimental-features 'nix-command flakes' run path:.#secrets -- sync COPY`

const keylessFormat = `
The key that opens the secrets of %[1]s, %[2]s on its disks, is missing or
damaged: the new version opens none. The first update that gives it one stops, and says how to make
the key again.`

const folderKeyFormat = `
Your folder has another public key of the secrets of %[1]s than this server, or none. After your yes
this run writes the right one in %[2]s, and builds the new version again.`

const unreadKeyFormat = `the key that opens the secrets of %[1]s, %[2]s on its disk, is missing or
damaged, and %[3]s of your folder names it. Move that file out of the folder, so that
the new version opens no secret`

const wrongFileFormat = `%s of this folder is not one public key: delete it, and run this again. The
right one comes from the server`

var errNotOneKey = errors.New("it is not one key of the kind that the installer makes")

// nameKey has the new version name the key that the server holds, and says when the folder that the
// ISO was made of names another. With none that reads, the new version names no key, since with a
// secret that it cannot open it would refuse to be installed.
func (todo *job) nameKey(ctx context.Context) error {
	private := todo.image.Installed.Key
	own, takeErr := todo.takeKey(ctx, private)
	if takeErr != nil {
		return takeErr
	}
	if own == "" {
		return todo.person.Say(fmt.Sprintf(keylessFormat, todo.host, private))
	}
	if !todo.isOfISO {
		return nil
	}
	name := path.Join(hostsFolder, todo.host, keyFile)
	carried, readErr := fs.ReadFile(os.DirFS(todo.image.Data), name)
	if readErr != nil && !errors.Is(readErr, fs.ErrNotExist) {
		return readErr
	}
	if strings.TrimSpace(string(carried)) == own {
		return nil
	}
	todo.isOtherKey = true

	return todo.person.Say(fmt.Sprintf(otherKeyFormat, todo.host))
}

// takeKey makes the public key from the private one that the server holds, and from nothing else:
// the files of the owner may have none, or the one of an installation before. It gives none when
// that key is missing or damaged.
func (todo *job) takeKey(ctx context.Context, private string) (string, error) {
	public, readErr := todo.programs.Read(
		ctx, "", ageKeygen, "-y", filepath.Join(todo.paths.Target, private),
	)
	if readErr == nil {
		readErr = todo.keepKey(public)
	}
	var ended interface{ ExitCode() int }
	switch {
	case readErr == nil:
		return strings.TrimSpace(string(public)), nil
	case errors.Is(readErr, errNotOneKey):
	case !errors.As(readErr, &ended) || ended.ExitCode() != notAgeKey:
		return "", readErr
	default:
	}
	todo.log.WarnContext(ctx, "no key", slog.Any(errorKey, readErr))

	return "", todo.forgetKey(ctx)
}

func isOneKey(public []byte) bool {
	return len(public) <= mostOfKey && regexp.MustCompile(onePublicKey).Match(public)
}

func (todo *job) keepKey(public []byte) error {
	if !isOneKey(public) {
		return errNotOneKey
	}

	return todo.save(path.Join(hostsFolder, todo.host, keyFile), public)
}

// compareNamed leaves for the PC the public half of the key that the server holds, empty with none.
func (todo *job) compareNamed(ctx context.Context) error {
	name := path.Join(hostsFolder, todo.host, keyFile)
	own, takeErr := todo.takeKey(ctx, todo.plan.Key)
	switch {
	case takeErr != nil:
		return takeErr
	case own == todo.named && own != "":
		return nil
	case own != "":
		return todo.person.Say(fmt.Sprintf(folderKeyFormat, todo.host, name))
	case todo.named != "":
		return stateError(fmt.Sprintf(unreadKeyFormat, todo.host, todo.plan.Key, name))
	default:
	}
	if leaveErr := todo.save(name, nil); leaveErr != nil {
		return leaveErr
	}

	return todo.person.Say(fmt.Sprintf(keylessFormat, todo.host, todo.plan.Key))
}

func (todo *job) readNamed(context.Context) error {
	name := path.Join(hostsFolder, todo.host, keyFile)
	named, readErr := todo.repository.ReadFile(name)
	if errors.Is(readErr, fs.ErrNotExist) {
		return nil
	}
	if readErr != nil {
		return readErr
	}
	todo.named = strings.TrimSpace(string(named))
	if !isOneKey([]byte(todo.named + "\n")) {
		return stateError(fmt.Sprintf(wrongFileFormat, name))
	}

	return nil
}

// takeNamed makes the new version again when the server holds another key than the folder names.
func (todo *job) takeNamed(server Server) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		public, readErr := todo.readLeft(ctx)
		if readErr != nil || strings.TrimSpace(string(public)) == todo.named {
			return readErr
		}
		if keepErr := todo.keepKey(public); keepErr != nil {
			return keepErr
		}
		todo.isOtherKey = true

		return todo.walk(ctx, []step{
			{name: evaluateStep, run: todo.evaluate},
			todo.still(step{name: buildStep, run: todo.buildSystem}),
			todo.still(step{name: sendStep, run: todo.giveTo(server)}),
		})
	}
}

func (todo *job) readLeft(ctx context.Context) ([]byte, error) {
	return todo.programs.Read(
		ctx, "", "cat", path.Join(Handover, hostsFolder, todo.host, keyFile),
	)
}
