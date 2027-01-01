// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; follow names the step that failed.
package installation

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const (
	diskKey    = "disk"
	oldRoots   = "nix/var/nix/gcroots/monad-boot"
	partFolder = "monad"
	systemLink = "/nix/var/nix/profiles/system"

	keysScript = `for file in "$1"/etc/ssh/authorized_keys.d/*; do case $file in` +
		` *.gid | *.mode | *.uid) ;; *) held=$(<"$file") || exit 1; echo "$held" ;; esac; done`
)

const repairFormat = `
A new version of %[1]s is written on the disks marked USED. None of them is erased: the files
of the server stay as they are. The password of %[2]s becomes the one you typed.
Keys that enter from now on:
%[3]sKeys that enter no more:
%[4]s%[5]sType repair to go on; anything else stops here, and nothing has changed: `

const (
	deviceText = "a device of your folder: it reaches the sealed copies here, and nothing else"
	restricted = "restrict "
)

const (
	noneText   = "  none\n"
	unreadText = "  perhaps others: not every version from before could be read\n"

	retireText = `The versions from before still let them in, so they leave the disks in use now,
and a spare one at the next start: the menu cannot go back to them.
`
	retireAloneText = `The versions from before still let them in, so they leave the disk now: the
menu cannot go back to them.
`
)

const unrepairedFormat = "No file of the server was changed." + retryFormat

const repairingFormat = `The repair of %[1]s had begun. Its files are whole, and it starts with
the version from before or with the new one. The password of %[2]s may be the new one already.
%[3]sOnce the cause is gone, run again:
installer repair %[1]s`

const stillEnterText = "A key that you took out may still enter, until this command says Done.\n"

const repairedFormat = `
Done. %[1]s starts with the new version. The log of this repair is kept at %[2]s.
%[5]sTake out the USB stick of this ISO, leave the one of the key in the server, and run: reboot
%[6]sThen, from your own computer: ssh %[3]s@ADDRESS, with the address that the screen of
%[1]s shows. Answer yes only if it shows this identity: %[4]s`

const sealedText = "If you turned Secure Boot off for this stick, turn it on again in the" +
	" settings of the firmware.\n"

const movedFormat = `
If the disks moved to another PC, its firmware lacks their keys. Before the reboot, run:
installer enroll %s`

var (
	errNoFiles = errors.New("neither this ISO nor the disks have the files of this host: build" +
		" the one of this host, iso-NAME, in the folder that has them")
	errNoServer = errors.New("this host is not a server")
	errNoStart  = errors.New("the disks do not say which version was written for good, so the" +
		" files of none are taken. With no such folder, start the server once without this USB" +
		" stick, which may note it, then run this again")
	errOldKeys = errors.New("ssh-keygen does not read each key")
	errPlace   = errors.New("the host file and the disks do not agree")
)

// Repair writes a new version of a server on its disks, and erases none of them.
func (installation *Installation) Repair(ctx context.Context, host string) error {
	return installation.work(ctx, repairAction, host, func(todo *job) []step {
		todo.state = stateError(fmt.Sprintf(unrepairedFormat, repairAction, host))

		return []step{
			{name: lookStep, run: todo.lookAtDisks},
			{name: biosStep, run: todo.sayBIOS},
			{name: openDisksStep, run: todo.openSystem},
			{name: "open the system", run: todo.unlockSystem},
			{name: "read the server", run: todo.readServer},
			{name: checkHostStep, run: todo.checkHost},
			{name: evaluateStep, run: todo.evaluate},
			{name: "check the disks of the host", run: todo.checkPlaces},
			{name: compareKeysStep, run: todo.compareKeys},
			{name: "look for the stick of the key", run: todo.findStick},
			{name: buildStep, run: todo.build},
			{name: mountServerStep, run: todo.mountServer},
			{name: readIdentityStep, run: todo.readIdentity},
			{name: loadKeysStep, run: todo.loadKeys},
			{name: askPasswordStep, run: todo.askPassword},
			{name: confirmRepairStep, run: todo.confirmRepair},
			{name: writePasswordStep, run: todo.writePassword},
			{name: installStep, run: todo.installSystem},
			{name: readStartsStep, run: todo.readRepaired},
			{name: "give the stick a new key", run: todo.rekey},
			{name: retireStep, run: todo.retire},
			{name: keepLogStep, run: todo.keepLog},
			{name: sayNextStep, run: todo.sayRepaired},
		}
	})
}

func (todo *job) unlockSystem(ctx context.Context) error {
	name := todo.image.Installed.Name
	askErr := todo.unlock(ctx, recoveryPaper(), [][2]string{{systemArray, name}})
	if askErr != nil {
		return askErr
	}

	return errors.Join(todo.shut...)
}

func (todo *job) readServer(ctx context.Context) error {
	before := len(todo.opened)
	for _, run := range []func(ctx context.Context) error{
		func(ctx context.Context) error { return todo.mountInstalled(ctx, noDiscard) },
		todo.checkDisk, todo.takeHost, todo.nameKey, todo.readKeys,
	} {
		if runErr := run(ctx); runErr != nil {
			return runErr
		}
	}

	return todo.closeFrom(ctx, before)
}

func (todo *job) takeHost(context.Context) error {
	name := path.Join(hostsFolder, todo.host, hostFile)
	_, carriedErr := fs.Stat(os.DirFS(todo.image.Data), name)
	todo.isOfISO = carriedErr == nil
	_, statErr := todo.repository.Stat(name)
	switch {
	case statErr == nil && todo.isOfISO:
		return todo.person.Say("\nThe files of " + todo.host + " are those of this ISO.")
	case statErr == nil:
		return todo.person.Say("\nThis ISO has no files of " + todo.host + ": those that an" +
			" earlier command left in " + todo.paths.Working + " are used.")
	case !errors.Is(statErr, fs.ErrNotExist):
		return statErr
	default:
	}
	version, versionErr := todo.lastVersion()
	if versionErr != nil {
		return errors.Join(errNoFiles, versionErr)
	}
	if carryErr := todo.takeCarried(version); carryErr != nil {
		return errors.Join(errNoFiles, carryErr)
	}
	if _, missErr := todo.repository.Stat(name); missErr != nil {
		return errors.Join(errNoFiles, missErr)
	}

	return todo.person.Say(
		"\nThis ISO has no files of " + todo.host +
			": those of its last version are used:\n  " + version,
	)
}

// lastVersion is the store path of the last system that the boot wrote for good on a disk. It notes
// one before it writes it, and the profile may hold one that was tried and given up: neither counts
// alone.
func (todo *job) lastVersion() (string, error) {
	roots, readErr := todo.readRoots()
	if readErr != nil {
		return "", readErr
	}

	notes, parseErr := readNotes(roots)
	if parseErr != nil {
		return "", parseErr
	}
	for _, serial := range slices.Backward(slices.Sorted(maps.Keys(notes))) {
		for name, version := range roots {
			_, slot, _ := strings.Cut(name, "-")
			if version == notes[serial] && (slot == "a" || slot == "b") {
				return version, nil
			}
		}
	}

	return "", errNoStart
}

func readNotes(roots map[string]string) (map[uint64]string, error) {
	notes := make(map[uint64]string)
	for name, version := range roots {
		number, isNote := strings.CutPrefix(name, "newest-")
		if !isNote {
			continue
		}
		serial, parseErr := strconv.ParseUint(number, 10, 64)
		if parseErr != nil {
			return nil, parseErr
		}
		notes[serial] = version
	}

	return notes, nil
}

func (todo *job) readRoots() (map[string]string, error) {
	folder := filepath.Join(todo.paths.Target, oldRoots)
	links, listErr := os.ReadDir(folder)
	if errors.Is(listErr, fs.ErrNotExist) {
		return nil, errNoStart
	}
	if listErr != nil {
		return nil, listErr
	}
	roots := make(map[string]string, len(links))
	for _, link := range links {
		version, linkErr := os.Readlink(filepath.Join(folder, link.Name()))
		if linkErr != nil {
			return nil, linkErr
		}
		roots[link.Name()] = version
	}

	return roots, nil
}

// takeCarried takes the files of the host and its secrets, which a version on the disks was made
// of. NixOS links each one, beside plain notes of its mode and owner. The person stays the one
// of the ISO: the version may still let in the key that was lost.
func (todo *job) takeCarried(version string) error {
	etc, etcErr := os.Readlink(filepath.Join(todo.paths.Target, version, "etc"))
	if etcErr != nil {
		return etcErr
	}
	carried := os.DirFS(filepath.Join(todo.paths.Target, etc, partFolder))

	return errors.Join(
		fs.WalkDir(carried, hostsFolder, todo.takeLinked(carried)),
		fs.WalkDir(carried, peopleFolder, todo.takeLinked(carried)),
	)
}

func (todo *job) takeLinked(carried fs.FS) fs.WalkDirFunc {
	return func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.Type() != fs.ModeSymlink || entry.Name() == personFile {
			return walkErr
		}
		stored, linkErr := fs.ReadLink(carried, name)
		if linkErr != nil {
			return linkErr
		}

		return todo.copyFrom(stored, name)
	}
}

func (todo *job) copyFrom(place, name string) error {
	//nolint:gosec // The place is one that the last version gives.
	content, readErr := os.ReadFile(filepath.Join(todo.paths.Target, place))
	if readErr != nil {
		return readErr
	}
	if folderErr := todo.repository.MkdirAll(path.Dir(name), publicFolder); folderErr != nil {
		return folderErr
	}

	return todo.save(name, content)
}

func (todo *job) listVersions() ([]string, error) {
	var versions []string
	for _, links := range []string{profiles + "/system-*-link", oldRoots + "/*-*"} {
		found, listErr := filepath.Glob(filepath.Join(todo.paths.Target, links))
		if listErr != nil {
			return nil, listErr
		}
		for _, link := range found {
			version, readErr := os.Readlink(link)
			if readErr != nil {
				return nil, readErr
			}
			versions = append(versions, version)
			disk, _, _ := strings.Cut(filepath.Base(link), "-")
			todo.rooted = append(todo.rooted, disk)
		}
	}
	slices.Sort(versions)

	return slices.Compact(versions), nil
}

func (todo *job) readKeys(ctx context.Context) error {
	versions, listErr := todo.listVersions()
	if listErr != nil {
		return listErr
	}

	for _, version := range versions {
		printed, readErr := todo.programs.Read(
			ctx, "", "chroot", todo.paths.Target, version+"/sw/bin/bash", "-c", keysScript,
			bash, version,
		)
		if readErr != nil {
			todo.log.WarnContext(ctx, "no keys", slog.Any(errorKey, readErr))
			todo.isUnread = true
		}
		todo.known = append(todo.known, strings.Split(string(printed), "\n")...)
	}
	slices.Sort(todo.known)
	todo.known = slices.DeleteFunc(slices.Compact(todo.known), func(line string) bool {
		return line == ""
	})

	return ctx.Err()
}

// checkRoots takes a disk whose versions the boot did not name for one with a version that does not
// read: the folder is not there, a power cut came before the names, or the disk was out.
func (todo *job) checkRoots(ctx context.Context) {
	disks := 1
	if todo.plan.Server != nil {
		disks = len(todo.plan.Server.Layout.Disks)
	}
	for index := range disks {
		if !slices.Contains(todo.rooted, strconv.Itoa(index)) {
			todo.log.WarnContext(ctx, "no versions", slog.Int(diskKey, index))
			todo.isUnread = true
		}
	}
}

func (todo *job) checkPlaces(context.Context) error {
	if todo.plan.Server == nil {
		return errNoServer
	}
	disks := todo.plan.Server.Layout.Disks
	for _, one := range todo.used {
		if one.Index >= len(disks) || !slices.Contains(one.disk.Links, disks[one.Index].Device) {
			return fmt.Errorf(
				"%w: %s, %s, is disk %d of the server. Write it there, in that place, in %s",
				errPlace, one.disk, one.disk.Link(), one.Index+1,
				filepath.Join(todo.paths.Working, hostsFolder, todo.host, hostFile),
			)
		}
	}

	return nil
}

func (todo *job) compareKeys(ctx context.Context) error {
	todo.checkRoots(ctx)
	names := slices.Sorted(maps.Keys(todo.plan.Enter))
	keys := make([]string, 0, len(names)+len(todo.plan.Signers))
	for _, name := range names {
		keys = append(keys, todo.plan.Enter[name])
	}
	entering, enterErr := todo.fingerprints(ctx, append(keys, todo.plan.Signers...))
	known, knownErr := todo.fingerprints(ctx, todo.known)
	if readErr := errors.Join(enterErr, knownErr); readErr != nil {
		return readErr
	}

	devices := slices.Repeat([]string{deviceText}, len(todo.plan.Signers))
	for position, name := range slices.Concat(names, devices) {
		todo.entering = append(todo.entering, "  "+entering[position]+", "+name+"\n")
	}
	for position, old := range known {
		enters, line := entering, "  "+old+"\n"
		if !strings.HasPrefix(todo.known[position], restricted) {
			enters = entering[:len(names)]
		}
		if !slices.Contains(enters, old) && !slices.Contains(todo.leaving, line) {
			todo.leaving = append(todo.leaving, line)
		}
	}

	return nil
}

func (todo *job) fingerprints(ctx context.Context, keys []string) ([]string, error) {
	if len(keys) == 0 {
		return nil, nil
	}
	printed, readErr := todo.programs.Read(
		ctx, strings.Join(keys, "\n")+"\n", keyMaker, "-l", "-f", "-",
	)
	if readErr != nil {
		return nil, readErr
	}
	found := regexp.MustCompile(fingerprint).FindAllString(string(printed), -1)
	if len(found) != len(keys) {
		return nil, errOldKeys
	}

	return found, nil
}

func (todo *job) mountServer(ctx context.Context) error {
	var starts []string
	for _, mount := range todo.plan.Mounts {
		options := mount.Options + noDiscard
		if place := slices.Index(todo.plan.Starts, mount.Path); place >= 0 {
			if todo.plan.Server != nil && !todo.uses(place) {
				continue
			}
			options = mount.Options
			starts = append(starts, mount.Path)
		}
		target := filepath.Join(todo.paths.Target, mount.Path)
		if mountErr := todo.mount(ctx, options, mount.Device, target); mountErr != nil {
			return mountErr
		}
	}
	todo.plan.Starts = starts

	return nil
}

func (todo *job) uses(index int) bool {
	return slices.ContainsFunc(todo.used, func(one *held) bool { return one.Index == index })
}

func (todo *job) retires() bool { return todo.isUnread || len(todo.leaving) > 0 }

func (todo *job) confirmRepair(ctx context.Context) error {
	leaving, after := strings.Join(todo.leaving, ""), ""
	if todo.isUnread {
		leaving += unreadText
	}
	if todo.retires() {
		after = retireAloneText
		if todo.plan.Server != nil {
			after = retireText + todo.tellAway()
		}
	} else {
		leaving = noneText
	}
	answer, askErr := todo.person.Text(ctx, fmt.Sprintf(
		repairFormat, todo.host, todo.plan.Name, strings.Join(todo.entering, ""), leaving, after,
	), func(string) error { return nil })
	if askErr != nil {
		return askErr
	}
	if answer != repairAction {
		return errStopped
	}
	enters := ""
	if todo.retires() {
		enters = stillEnterText
	}
	todo.isErasing = true
	todo.state = stateError(fmt.Sprintf(repairingFormat, todo.host, todo.plan.Name, enters))

	return nil
}

func (todo *job) readRepaired(ctx context.Context) error {
	if forgetErr := todo.forgetReads(ctx); forgetErr != nil {
		return forgetErr
	}

	return todo.readEachStart(ctx)
}

func (todo *job) retire(ctx context.Context) error {
	if !todo.retires() {
		return nil
	}
	for _, words := range [][]string{
		{"monad-boot", "retire"},
		{"nix-env", "--profile", systemLink, "--delete-generations", "old"},
	} {
		program := path.Join(systemLink, "sw/bin", words[0])
		runErr := todo.programs.Run(ctx, "nixos-enter", append(
			[]string{rootFlag, todo.paths.Target, "--", program}, words[1:]...,
		)...)
		if runErr != nil {
			return runErr
		}
	}

	return nil
}

func (todo *job) sayRepaired(context.Context) error {
	disks := make([]machine.Disk, 0, len(todo.used))
	for _, one := range todo.used {
		disks = append(disks, *one.disk)
	}
	sealed, moved, brings := "", "", ""
	if todo.isOtherKey {
		brings = "\n" + bringKeyText
	}
	if !todo.facts.BIOS {
		sealed, moved = sealedText, fmt.Sprintf(movedFormat, todo.host)
	}

	return todo.person.Say(fmt.Sprintf(
		repairedFormat, todo.host, todo.plan.Log, todo.plan.Name, todo.identity,
		todo.order(disks, nil), sealed,
	) + moved + brings)
}
