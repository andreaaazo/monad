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
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const (
	ageKeygen       = "age-keygen"
	eraseWord       = "erase"
	gibibyte        = 1 << 30
	logFile         = 0o600
	mebibyte        = 1 << 20
	outputFlag      = "--output"
	privateFile     = 0o400
	privateFolder   = 0o700
	revisionSetting = "monad.revision"
	gnupgBatch      = "--batch"
	gnupgHome       = "--homedir"
	gnupgProgram    = "gpg"
)

const nextFormat = `
Done. Remove the USB stick and run: reboot
The log of this installation is kept at %s.
` + tieFormat

const tieFormat = `
After the first login, tie the repository to the one on GitHub:
  cd %s
  git fetch origin
  git reset "$(git config get %s)"
  git branch --set-upstream-to=origin/main
Then git status shows what the installer wrote, with the public key of the machine in
key.pub: send it with a pull request, and on its branch, on your PC, in monados/, run
task secrets:check: when this machine reads a secret, it says what to run next.
Once the branch stable there has it, nh os switch updates this machine.`

const eachDisk = `
Each disk now asks twice for the passphrase that will open it.
Then it shows a recovery key: write it down, away from this machine.
`

const notMountedFormat = `%w %s: the password and the key would stay on the root,
which the first boot erases`

const sameLabelsFormat = `%w:
%s
This system opens its partitions by their labels, and could open those of that disk.
Turn this machine off, which loses the answers given here, and unplug the disk. To leave
it in, give its partitions other labels, after which its system no longer starts:
%s`

const tooSmallFormat = `%w: %s.
This host needs %d GiB for its system, /boot and the swap file, which takes twice
the RAM with hibernation. %s`

const chooseAgainFormat = `To choose other disks, remove this file:
  %s`

var (
	errDamaged = errors.New(
		"the USB stick is damaged: write the ISO again, on another stick",
	)
	errNoDisk     = errors.New("no disk of this machine has, for itself alone, the name")
	errNotMounted = errors.New("nothing is mounted at")
	errSameLabels = errors.New("a disk that stays has the labels of this host")
	errTooSmall   = errors.New("the main disk is too small")
)

func (todo *job) askPassword(ctx context.Context) error {
	password, askErr := todo.person.Secret(
		ctx, "\nPassword of "+todo.plan.Name+", for the login and for sudo",
	)
	if askErr != nil {
		return askErr
	}

	hash, hashErr := todo.programs.Read(
		ctx, password, "mkpasswd", "--method=yescrypt", "--stdin",
	)
	if hashErr != nil {
		return fmt.Errorf("hash it: %w", hashErr)
	}
	todo.password = hash

	return nil
}

func (todo *job) build(ctx context.Context) error {
	if sayErr := todo.person.Say("\nBuilding " + todo.host + "."); sayErr != nil {
		return sayErr
	}

	system, systemErr := todo.buildOne(ctx, todo.plan.System)
	if systemErr != nil {
		return fmt.Errorf("the system: %w", systemErr)
	}

	format, formatErr := todo.buildOne(ctx, todo.plan.Format)
	if formatErr != nil {
		return fmt.Errorf("the script of the disks: %w", formatErr)
	}
	todo.system, todo.format = system, format

	return nil
}

func (todo *job) chooseAgain() string {
	return fmt.Sprintf(
		chooseAgainFormat, filepath.Join(todo.paths.Working, hostsFolder, todo.host, hostFile),
	)
}

func (todo *job) checkMounted(context.Context) error {
	root := filepath.Join(todo.paths.Target, todo.plan.Persistence)

	table, readErr := fs.ReadFile(todo.paths.System, "proc/self/mountinfo")
	if readErr != nil {
		return fmt.Errorf("read the mounts: %w", readErr)
	}
	for line := range strings.Lines(string(table)) {
		if fields := strings.Fields(line); len(fields) > 4 && fields[4] == root {
			return nil
		}
	}

	return fmt.Errorf(notMountedFormat, errNotMounted, root)
}

func (todo *job) checkOthers(ctx context.Context) error {
	if readErr := todo.readMachine(ctx); readErr != nil {
		return readErr
	}

	for _, link := range todo.plan.Disks {
		if _, findErr := todo.find(link); findErr != nil {
			return findErr
		}
	}

	var disks, commands []string
	for _, partition := range todo.facts.Partitions {
		if !slices.Contains(todo.plan.Labels, partition.Label) || todo.erases(partition.Disk) {
			continue
		}
		link := partition.Disk.Link()
		disks = append(disks, fmt.Sprintf("  %s, %s: %s", partition.Disk, link, partition.Label))
		commands = append(commands, fmt.Sprintf(
			"  sfdisk --part-label %s %d old-%s", link, partition.Number, partition.Label,
		))
	}
	if len(commands) == 0 {
		return nil
	}

	return fmt.Errorf(
		sameLabelsFormat, errSameLabels,
		strings.Join(disks, "\n"), strings.Join(commands, "\n"),
	)
}

func (todo *job) checkRoom(ctx context.Context) error {
	disk, findErr := todo.find(todo.plan.MainDisk)
	if findErr != nil {
		return findErr
	}

	size, measureErr := todo.measure(ctx, todo.system)
	if measureErr != nil {
		return fmt.Errorf("measure the system: %w", measureErr)
	}

	needed := todo.plan.Reserved*mebibyte + size
	if disk.Size >= needed {
		return nil
	}

	return fmt.Errorf(
		tooSmallFormat, errTooSmall, disk, (needed+gibibyte-1)/gibibyte, todo.chooseAgain(),
	)
}

func (todo *job) checkStick(ctx context.Context) error {
	sayErr := todo.person.Say(
		"Checking the files of the USB stick: it can take some minutes.",
	)
	if sayErr != nil {
		return sayErr
	}

	_, verifyErr := todo.programs.Read(
		ctx, "", nixProgram, "store", "verify", "--recursive", "--no-trust",
		todo.system, todo.format,
	)
	if verifyErr != nil {
		return fmt.Errorf("%w: %w", errDamaged, verifyErr)
	}

	return nil
}

func (todo *job) confirm(ctx context.Context) error {
	lines := make([]string, 0, len(todo.plan.Disks))
	for _, link := range todo.plan.Disks {
		disk, findErr := todo.find(link)
		if findErr != nil {
			return findErr
		}
		lines = append(lines, "  "+disk.String()+disk.Contents()+"\n    "+link+"\n")
	}

	answer, askErr := todo.person.Text(
		ctx,
		"\nEverything on these disks will be lost:\n"+strings.Join(lines, "")+
			"Type "+eraseWord+" to go on, anything else to stop: ",
		func(string) error { return nil },
	)
	if askErr != nil {
		return askErr
	}
	if answer != eraseWord {
		return fmt.Errorf("%w. %s", errStopped, todo.chooseAgain())
	}

	return nil
}

func (todo *job) copyRepository(ctx context.Context) error {
	target := filepath.Join(todo.paths.Target, todo.plan.Repository)
	if copyErr := os.CopyFS(target, todo.repository.FS()); copyErr != nil {
		return copyErr
	}

	for _, arguments := range [][]string{
		{"init", "--quiet", "--initial-branch=main"},
		{"remote", "add", "origin", todo.plan.Origin},
		{"config", "set", revisionSetting, todo.image.Revision},
	} {
		gitErr := todo.programs.Run(ctx, "git", append([]string{"-C", target}, arguments...)...)
		if gitErr != nil {
			return fmt.Errorf("prepare Git: %w", gitErr)
		}
	}

	if giveErr := todo.giveRepository(target); giveErr != nil {
		return giveErr
	}
	todo.state = stateError(
		fmt.Sprintf(wholeFormat, todo.host, todo.plan.Repository, revisionSetting),
	)

	return nil
}

func (todo *job) eraseDisks(ctx context.Context) error {
	if sayErr := todo.person.Say(eachDisk); sayErr != nil {
		return sayErr
	}

	todo.state = stateError(fmt.Sprintf(erasedFormat, todo.host, todo.paths.Working))

	return todo.programs.Talk(ctx, todo.format)
}

func (todo *job) erases(disk machine.Disk) bool {
	return slices.ContainsFunc(disk.Links, func(link string) bool {
		return slices.Contains(todo.plan.Disks, link)
	})
}

func (todo *job) find(link string) (machine.Disk, error) {
	disk, found := todo.facts.Find(link)
	if !found {
		return disk, fmt.Errorf(aboutFormat, errNoDisk, link)
	}

	return disk, nil
}

func (todo *job) forgetKey(context.Context) error {
	removeErr := todo.repository.Remove(path.Join(hostsFolder, todo.host, keyFile))
	if removeErr != nil && !errors.Is(removeErr, fs.ErrNotExist) {
		return removeErr
	}

	return nil
}

func (todo *job) giveRepository(target string) (err error) {
	copied, openErr := os.OpenRoot(target)
	if openErr != nil {
		return fmt.Errorf("open the copy: %w", openErr)
	}
	defer func() {
		err = errors.Join(err, copied.Close())
	}()

	walkErr := fs.WalkDir(copied.FS(), ".", func(name string, _ fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		return copied.Lchown(name, todo.plan.User, todo.plan.Group)
	})
	if walkErr != nil {
		return fmt.Errorf("give it to %s: %w", todo.plan.Name, walkErr)
	}

	return nil
}

func (todo *job) installSystem(ctx context.Context) error {
	installErr := todo.programs.Run(
		ctx, "nixos-install", "--root", todo.paths.Target, "--system", todo.system,
		"--no-root-password", "--no-channel-copy",
	)
	if installErr != nil {
		return installErr
	}
	todo.state = stateError(fmt.Sprintf(installedFormat, todo.host, todo.paths.Working))

	return nil
}

func (todo *job) keepLog(context.Context) error {
	content, readErr := os.ReadFile(todo.paths.Log)
	if readErr != nil {
		return readErr
	}

	//nolint:gosec // The path is the one the configuration of the host gives.
	writeErr := os.WriteFile(
		filepath.Join(todo.paths.Target, todo.plan.Log), content, logFile,
	)
	if writeErr != nil {
		return writeErr
	}
	todo.kept = ErrLogKept

	return nil
}

func (todo *job) loadKeys(ctx context.Context) error {
	return todo.programs.Run(ctx, "loadkeys", todo.plan.KeyMap)
}

func (installation *Installation) openRepository() (*os.Root, error) {
	working := installation.paths.Working

	if _, statErr := os.Stat(working); errors.Is(statErr, fs.ErrNotExist) {
		partial := working + ".partial"
		if removeErr := os.RemoveAll(partial); removeErr != nil {
			return nil, fmt.Errorf("remove an unfinished copy: %w", removeErr)
		}
		copyErr := os.CopyFS(partial, os.DirFS(installation.image.Repository))
		if copyErr != nil {
			return nil, fmt.Errorf("copy the one of the ISO: %w", copyErr)
		}
		if renameErr := os.Rename(partial, working); renameErr != nil {
			return nil, fmt.Errorf("finish the copy: %w", renameErr)
		}
	}

	repository, openErr := os.OpenRoot(working)
	if openErr != nil {
		return nil, fmt.Errorf("open %s: %w", working, openErr)
	}

	return repository, nil
}

func (todo *job) sayNext(context.Context) error {
	return todo.person.Say(
		fmt.Sprintf(nextFormat, todo.plan.Log, todo.plan.Repository, revisionSetting),
	)
}

func (todo *job) makeBootKeys(ctx context.Context) error {
	if todo.plan.Keys == nil {
		return nil
	}
	folder := filepath.Join(todo.paths.Target, *todo.plan.Keys)
	gnupg := filepath.Join(folder, "gnupg")
	if folderErr := os.MkdirAll(gnupg, privateFolder); folderErr != nil {
		return folderErr
	}

	if keysErr := todo.sbctl(ctx, "create-keys"); keysErr != nil {
		return keysErr
	}

	keyErr := todo.programs.Run(ctx, gnupgProgram, gnupgHome, gnupg, gnupgBatch,
		"--passphrase", "", "--quick-gen-key", "monadOS boot", "rsa4096", "sign", "never")
	if keyErr != nil {
		return keyErr
	}
	exportErr := todo.programs.Run(ctx, gnupgProgram, gnupgHome, gnupg, gnupgBatch, "--yes",
		"--export", outputFlag, filepath.Join(folder, "grub.pub"))
	if exportErr != nil {
		return exportErr
	}

	return todo.programs.Run(ctx, "gpgconf", gnupgHome, gnupg, "--kill", "gpg-agent")
}

func (todo *job) writePassword(context.Context) error {
	file := filepath.Join(todo.paths.Target, todo.plan.Password)
	if folderErr := os.MkdirAll(filepath.Dir(file), privateFolder); folderErr != nil {
		return folderErr
	}

	return os.WriteFile(file, todo.password, privateFile)
}

func (todo *job) writeKey(ctx context.Context) error {
	key := filepath.Join(todo.paths.Target, todo.plan.Key)
	if _, statErr := os.Lstat(key); statErr == nil {
		return fmt.Errorf("never replace %s: %w", key, fs.ErrExist)
	}

	folder := filepath.Dir(key)
	if folderErr := os.MkdirAll(folder, privateFolder); folderErr != nil {
		return folderErr
	}
	//nolint:gosec // G302 wants 0600, and a folder needs its search bit.
	if modeErr := os.Chmod(folder, privateFolder); modeErr != nil {
		return modeErr
	}

	if makeErr := todo.programs.Run(ctx, ageKeygen, "-pq", outputFlag, key); makeErr != nil {
		return fmt.Errorf("make it: %w", makeErr)
	}
	if modeErr := os.Chmod(key, privateFile); modeErr != nil {
		return modeErr
	}

	public, readErr := todo.programs.Read(ctx, "", ageKeygen, "-y", key)
	if readErr != nil {
		return fmt.Errorf("read its public half: %w", readErr)
	}

	return todo.repository.WriteFile(path.Join(hostsFolder, todo.host, keyFile), public, publicFile)
}
