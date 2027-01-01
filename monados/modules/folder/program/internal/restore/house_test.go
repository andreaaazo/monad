// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx // As in restore_test.go.
package restore_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/restore"
)

// follows is a device that gets the folder of another, with its history.
func (home *home) follows(other *home) {
	home.Git("fetch", "--quiet", "--update-head-ok", other.State+"/history",
		"+"+shared+":"+shared, "+"+shared+":refs/heads/folder")
	home.Git("reset", "--quiet", "--hard")
}

// joins is a device that met another: one change holds what both did.
func (home *home) joins(other *home, words ...string) {
	home.Git("fetch", "--quiet", other.State+"/history", shared+":refs/devices/"+other.name)
	home.Git(slices.Concat([]string{
		"-c", "gpg.format=ssh", "-c", "user.signingKey=" + home.Secret(), "merge", "--quiet",
		"--gpg-sign", "--message", "a join", "refs/devices/" + other.name,
	}, words)...)
	home.Git("update-ref", shared, "HEAD")
}

// gives signs what the folder holds now.
func (home *home) gives() {
	home.Helper()

	tips, err := home.kept.Tips(home.Context())
	if err == nil {
		var tree string
		if tree, err = home.kept.Here(home.Context()); err == nil {
			_, err = home.kept.Sign(home.Context(), tips, tree, "a change")
		}
	}
	if err != nil {
		home.Fatal(err)
	}
}

// forces signs a file by hand, whatever a look would say of it.
func (home *home) forces(file string) {
	home.Git("add", "--force", file)
	home.Git("commit", "--quiet", "--no-gpg-sign", "--message", "a file by hand")
	home.Git("-c", "gpg.format=ssh", "-c", "user.signingKey="+home.Secret(), "commit",
		"--quiet", "--amend", "--gpg-sign", "--no-edit")
	home.Git("update-ref", shared, "HEAD")
}

// signedOn signs the last change again, as on another day.
func (home *home) signedOn(day string) {
	home.Shell("GIT_COMMITTER_DATE=" + day + "T12:00:00 git -c gpg.format=ssh " +
		"-c user.signingKey=" + home.Secret() + " commit --quiet --amend --gpg-sign --no-edit " +
		"--date=" + day + "T12:00:00")
	home.Git("update-ref", shared, "HEAD")
}

// lets is the owner who lets another device in.
func (home *home) lets(other *home) {
	home.presents(other)
	home.gives()
}

func (home *home) presents(other *home) {
	home.Helper()

	content, err := (&device.Device{Signs: other.Key}).Content()
	if err != nil {
		home.Fatal(err)
	}
	home.Write(device.Place(other.name), string(content))
}

// closes writes the key of the stick, with the devices that are in by the first of them.
func (stick *stick) closes(devices ...*home) {
	stick.tb.Helper()

	held := append(make([]string, 0, len(devices)+1), stick.secret)
	for _, one := range devices {
		held = append(held, "# device "+one.Key+" "+one.name+"\n")
	}
	if len(devices) > 0 {
		held = append(held, "# list "+devices[0].Git("rev-parse", shared)+"\n")
	}
	stick.keeps(strings.Join(held, ""))
}

// copies is what the command of the copy does: the files of a device, with its history.
func (stick *stick) copies(home *home, day string, words ...string) string {
	stick.tb.Helper()

	home.Git("bundle", "create", "--quiet", ".monad-folder-history", shared)
	name := "machines-" + day + "-" + home.Git("rev-parse", "--short=16", shared) + ".age"
	stick.seals(home.Folder, name, words...)

	return name
}

// keeps is what the key of the stick holds.
func (stick *stick) keeps(held string) {
	stick.tb.Helper()

	file := filepath.Join(stick.folder, "machines.key.age")
	if err := os.WriteFile(file, []byte(held), files); err != nil {
		stick.tb.Fatal(err)
	}
}

// quoted is a file of the stick as a shell reads it.
func (stick *stick) quoted(name string) string {
	return "'" + strings.ReplaceAll(stick.folder, "'", `'\''`) + "/" + name + "'"
}

func (stick *stick) seals(folder, name string, words ...string) {
	stick.tb.Helper()

	sealed := exec.CommandContext(stick.tb.Context(), "sh", "-c",
		`tar --create --exclude=./.git $2 . | age --encrypt --recipient "$0" --output "$1"`,
		stick.opens, filepath.Join(stick.folder, name), strings.Join(words, " "))
	sealed.Dir = folder
	if printed, err := sealed.CombinedOutput(); err != nil {
		stick.tb.Fatalf("no copy: %v\n%s", err, printed)
	}
}

// asks is what a restore into a folder is given. On a terminal the person is sure.
func (stick *stick) asks(folder string) *restore.Settings {
	return &restore.Settings{
		Age: stick.age, Agent: "none", Folder: folder, From: stick.folder, Git: "git",
		Keygen: "ssh-keygen",
		Asks: func(_ context.Context, question string) (string, error) {
			stick.asked = question

			return stick.answer, nil
		},
	}
}

func (stick *stick) take(folder string) (string, error) {
	said, err := restore.Take(stick.tb.Context(), stick.asks(folder))

	return strings.Join(said, "\n"), err
}

// takes is a restore that ends well, and what it says, or no matter what.
func (stick *stick) takes(folder, want string) {
	stick.tb.Helper()

	if said, err := stick.take(folder); err != nil || want != "" && said != want {
		stick.tb.Fatalf("it says %q, not %q: %v", said, want, err)
	}
}

// refuses is a restore that takes nothing, and says why.
func (stick *stick) refuses(want error, words ...string) {
	stick.tb.Helper()

	folder := stick.tb.TempDir()
	_, err := stick.take(folder)
	if err == nil || want != nil && !errors.Is(err, want) {
		stick.tb.Fatalf("it ends with %v, not %v", err, want)
	}
	for _, some := range words {
		if !strings.Contains(err.Error(), some) {
			stick.tb.Fatalf("it says %q, with no %q", err, some)
		}
	}
	if left, readErr := os.ReadDir(folder); readErr != nil || len(left) > 0 {
		stick.tb.Fatalf("it left %v: %v", left, readErr)
	}
}
