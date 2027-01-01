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
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const (
	ageKeygen     = "age-keygen"
	eraseWord     = "erase"
	gigabyte      = 1_000_000_000
	logFile       = 0o600
	mebibyte      = 1 << 20
	outputFlag    = "--output"
	privateFile   = 0o400
	privateFolder = 0o700
	quietFlag     = "--quiet"
	gnupgBatch    = "--batch"
	gnupgHome     = "--homedir"
	gnupgProgram  = "gpg"
	grubKey       = "grub.pub"
	keyLoader     = "loadkeys"
	keyMaker      = "ssh-keygen"
	leastPassword = 15
	rootFlag      = "--root"
	wholeHash     = `^\$y\$[./A-Za-z0-9]+\$[./A-Za-z0-9]{0,86}\$[./A-Za-z0-9]{43}\n$`
)

const nextFormat = `
Done. Remove the USB stick and run: reboot
The log of this installation is kept at %s.
%s`

const folderFormat = `
After the first login your folder is %[2]s, with the files of %[1]s. Whenever you want
the newest release, run: nh os switch --update
If another PC or disk has your folder too, bring what this one lacks, as your other
hosts and your secrets, and from then on change this folder alone:
  cp --recursive --update=none <the other folder>/. %[2]s`

const secretsFormat = `
That leaves the secrets of the ISO as they are. The ones of the other folder are newer, unless
it is a copy older than this ISO: bring them over those with
  cd <the other folder>
  find people -name '*%[2]s' -exec cp --parents --target-directory=%[1]s {} +`

const longPasswordFormat = "\nPassword of %s, for sudo and for the console of the provider," +
	" %d characters or more"

const eachDisk = `
Formatting the disks. Each of them shows a recovery key, which opens it when the passphrase is
lost: write it down, away from this machine, then press Enter.`

const notMountedFormat = `%w %s: the password and the key would stay on the root,
which the first boot erases`

const tooSmallFormat = `%w: %s.
This host needs %d GB for its system, /boot and the swap file, which takes twice
the RAM with hibernation. %s`

const chooseAgainFormat = `To choose other disks, remove this file:
  %s`

var (
	errDamaged = errors.New(
		"the USB stick is damaged: write the ISO again, on another stick",
	)
	errNoDisk        = errors.New("no disk of this machine has, for itself alone, the name")
	errNoHash        = errors.New("mkpasswd gave no whole hash of it: nobody could log in")
	errShortPassword = errors.New("it is too short. The console of a cloud server is a page of" +
		" the Internet, and nothing there stops who guesses")
	errNotMounted = errors.New("nothing is mounted at")
	errTooSmall   = errors.New("the main disk is too small")
	errUnchecked  = errors.New(
		"the USB stick could not be checked: if it keeps failing, write the ISO on another stick",
	)
)

func (todo *job) askPassword(ctx context.Context) error {
	password, askErr := todo.person.Secret(
		ctx, "\nPassword of "+todo.plan.Name+", for the login and for sudo",
	)
	if askErr != nil {
		return askErr
	}

	return todo.hashPassword(ctx, password)
}

// askLongPassword asks again for one that is too short: nothing on the console of a cloud server,
// a page of the Internet, stops who guesses.
func (todo *job) askLongPassword(ctx context.Context) error {
	question := fmt.Sprintf(longPasswordFormat, todo.plan.Name, leastPassword)
	password, askErr := todo.askUntil(ctx, question, func(password string) error {
		if utf8.RuneCountInString(password) < leastPassword {
			return errShortPassword
		}

		return nil
	})
	if askErr != nil {
		return askErr
	}

	return todo.hashPassword(ctx, password)
}

func (todo *job) askUntil(
	ctx context.Context, question string, check func(secret string) error,
) (string, error) {
	for {
		secret, askErr := todo.person.Secret(ctx, question)
		if askErr != nil {
			return "", askErr
		}
		refusal := check(secret)
		if refusal == nil {
			return secret, nil
		}
		if sayErr := todo.person.Say(refusal.Error()); sayErr != nil {
			return "", sayErr
		}
	}
}

func (todo *job) hashPassword(ctx context.Context, password string) error {
	hash, hashErr := todo.programs.Read(
		ctx, password, "mkpasswd", "--method=yescrypt", "--stdin",
	)
	if hashErr != nil {
		return fmt.Errorf("hash it: %w", hashErr)
	}
	if !regexp.MustCompile(wholeHash).Match(hash) {
		return errNoHash
	}
	todo.password = hash

	return nil
}

func (todo *job) build(ctx context.Context) error {
	if systemErr := todo.buildSystem(ctx); systemErr != nil {
		return systemErr
	}

	format, formatErr := todo.buildOne(ctx, todo.plan.Format)
	if formatErr != nil {
		return fmt.Errorf("the script of the disks: %w", formatErr)
	}
	todo.format = format

	return nil
}

func (todo *job) buildSystem(ctx context.Context) error {
	if sayErr := todo.person.Say("\nBuilding " + todo.host + "."); sayErr != nil {
		return sayErr
	}

	system, systemErr := todo.buildOne(ctx, todo.plan.System)
	if systemErr != nil {
		return fmt.Errorf("the system: %w", systemErr)
	}
	todo.system = system

	return nil
}

func (todo *job) chooseAgain() string {
	return fmt.Sprintf(
		chooseAgainFormat, filepath.Join(todo.paths.Working, hostsFolder, todo.host, hostFile),
	)
}

func (todo *job) checkMounted(context.Context) error {
	root := filepath.Join(todo.paths.Target, todo.plan.Persistence)
	isMounted, readErr := todo.isMounted(root)
	if readErr != nil || isMounted {
		return readErr
	}

	return fmt.Errorf(notMountedFormat, errNotMounted, root)
}

func (todo *job) isMounted(root string) (bool, error) {
	table, readErr := fs.ReadFile(todo.paths.System, mountTable)
	if readErr != nil {
		return false, fmt.Errorf("read the mounts: %w", readErr)
	}
	for line := range strings.Lines(string(table)) {
		if fields := strings.Fields(line); len(fields) > 4 && fields[4] == root {
			return true, nil
		}
	}

	return false, nil
}

func (todo *job) findDisks(ctx context.Context) error {
	if readErr := todo.readMachine(ctx); readErr != nil {
		return readErr
	}

	return todo.checkShared(ctx)
}

func (todo *job) checkRoom(ctx context.Context) error {
	size, measureErr := todo.measure(ctx, todo.system)
	if measureErr != nil {
		return fmt.Errorf("measure the system: %w", measureErr)
	}
	if todo.plan.Server != nil {
		return todo.checkSystemRoom(size)
	}
	disk, findErr := todo.find(todo.plan.MainDisk)
	if findErr != nil {
		return findErr
	}

	needed := todo.plan.Reserved*mebibyte + size
	if disk.Size >= needed {
		return nil
	}

	return fmt.Errorf(
		tooSmallFormat, errTooSmall, disk, (needed+gigabyte-1)/gigabyte, todo.chooseAgain(),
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
		ctx, "", nixProgram, "store", "verify", quietFlag, recursive, "--no-trust",
		todo.system, todo.format,
	)
	if verifyErr != nil {
		return fmt.Errorf("%w: %w", stickError(verifyErr), verifyErr)
	}

	return nil
}

func (todo *job) confirm(ctx context.Context) error {
	if todo.plan.Server != nil {
		return todo.confirmServer(ctx)
	}

	lines := make([]string, 0, len(todo.plan.Disks))
	for _, link := range todo.plan.Disks {
		disk, findErr := todo.find(link)
		if findErr != nil {
			return findErr
		}
		lines = append(lines, "  "+disk.String()+disk.Contents()+"\n    "+link+"\n")
	}

	return todo.askErase(
		ctx, "\nEverything on these disks will be lost:\n"+strings.Join(lines, "")+
			todo.hidden+"Type "+eraseWord+" to go on, anything else to stop: ",
	)
}

func (todo *job) askErase(ctx context.Context, question string) error {
	answer, askErr := todo.person.Text(ctx, question, func(string) error { return nil })
	if askErr != nil {
		return askErr
	}
	if answer != eraseWord {
		return fmt.Errorf("%w. %s", errStopped, todo.chooseAgain())
	}

	return nil
}

func (todo *job) copyFolder(ctx context.Context) error {
	if todo.plan.Server != nil {
		return todo.copyHost(ctx)
	}

	target := filepath.Join(todo.paths.Target, todo.plan.Repository)
	if copyErr := os.CopyFS(target, os.DirFS(todo.paths.Working)); copyErr != nil {
		return copyErr
	}

	return todo.giveFolder(target)
}

func (todo *job) eraseDisks(ctx context.Context) (err error) {
	told, last := eachDisk, lastKeys
	if todo.plan.Server != nil {
		told, last = formatText, lastRecovery
	}
	if sayErr := todo.person.Say(told); sayErr != nil {
		return sayErr
	}
	if todo.plan.Server == nil {
		defer func() { err = errors.Join(err, os.RemoveAll(todo.plan.Recovery)) }()
		writeErr := os.WriteFile(todo.plan.Recovery, []byte(todo.passphrase), logFile)
		if writeErr != nil {
			return writeErr
		}
	}

	todo.isErasing = true
	todo.state = stateError(fmt.Sprintf(erasedFormat, todo.host, todo.paths.Working, last))
	if todo.plan.Server != nil {
		return todo.programs.Talk(ctx, "env", "MONAD_RECOVERY_KEPT=1", todo.format)
	}

	return todo.programs.Talk(ctx, todo.format)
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

func (todo *job) giveFolder(target string) (err error) {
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
	return todo.programs.Run(
		ctx, "nixos-install", rootFlag, todo.paths.Target, "--system", todo.system,
		"--no-root-password", "--no-channel-copy",
	)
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
	if todo.plan.Server != nil {
		return todo.askKeyboard(ctx)
	}

	return todo.programs.Run(ctx, keyLoader, todo.plan.KeyMap)
}

func (installation *Installation) openFolder() (*os.Root, error) {
	working := installation.paths.Working

	if _, statErr := os.Stat(working); errors.Is(statErr, fs.ErrNotExist) {
		partial := working + ".partial"
		if removeErr := os.RemoveAll(partial); removeErr != nil {
			return nil, fmt.Errorf("remove an unfinished copy: %w", removeErr)
		}
		copyErr := os.CopyFS(partial, os.DirFS(installation.image.Data))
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
	if todo.plan.Server != nil {
		return todo.person.Say(
			fmt.Sprintf(nextServerFormat, todo.plan.Log, todo.reach()),
		)
	}

	return todo.person.Say(
		fmt.Sprintf(nextFormat, todo.plan.Log, todo.sayFolder()),
	)
}

func (todo *job) sayFolder() string {
	said := fmt.Sprintf(folderFormat, todo.host, todo.plan.Repository)
	if todo.hasSecrets {
		said += fmt.Sprintf(secretsFormat, todo.plan.Repository, encrypted)
	}

	return said
}

func (todo *job) findSecrets(context.Context) error {
	return fs.WalkDir(
		todo.repository.FS(), ".", func(name string, _ fs.DirEntry, walkErr error) error {
			todo.hasSecrets = todo.hasSecrets || strings.HasSuffix(name, encrypted)

			return walkErr
		},
	)
}

func (todo *job) makeBootKeys(ctx context.Context) (err error) {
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

	defer func() {
		err = errors.Join(err, todo.programs.Run(
			context.WithoutCancel(ctx), "gpgconf", gnupgHome, gnupg, "--kill", "gpg-agent",
		))
	}()
	keyErr := todo.programs.Run(ctx, gnupgProgram, gnupgHome, gnupg, gnupgBatch,
		"--passphrase", "", "--quick-gen-key", "monadOS boot", "rsa4096", "sign", "never")
	if keyErr != nil {
		return keyErr
	}

	return todo.programs.Run(ctx, gnupgProgram, gnupgHome, gnupg, gnupgBatch, "--yes",
		"--export", outputFlag, filepath.Join(folder, grubKey))
}

func stickError(verifyErr error) error {
	for _, sign := range []string{"was modified!", "Input/output error"} {
		if strings.Contains(verifyErr.Error(), sign) {
			return errDamaged
		}
	}

	return errUnchecked
}

func (todo *job) writePassword(context.Context) error {
	file := filepath.Join(todo.paths.Target, todo.plan.Password)
	if folderErr := os.MkdirAll(filepath.Dir(file), privateFolder); folderErr != nil {
		return folderErr
	}

	return replace(file, todo.password, privateFile)
}

// replace writes a file beside the old one first, so that a cut leaves one of them whole.
func replace(file string, content []byte, mode fs.FileMode) error {
	beside := file + ".new"
	if removeErr := os.RemoveAll(beside); removeErr != nil {
		return removeErr
	}
	//nolint:gosec // The path is the one the configuration of the host gives.
	written, createErr := os.OpenFile(beside, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if createErr != nil {
		return createErr
	}
	_, writeErr := written.Write(content)
	if keepErr := errors.Join(writeErr, written.Sync(), written.Close()); keepErr != nil {
		return keepErr
	}

	return os.Rename(beside, file)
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
