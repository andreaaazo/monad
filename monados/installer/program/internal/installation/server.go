// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; follow names the step that failed.
package installation

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/layout"
	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

type server struct {
	Enter  map[string]string `json:"enter"`
	Layout *layout.Layout    `json:"layout"`
	Arrays []string          `json:"arrays"`
	Mounts []Mount           `json:"mounts"`
}

const keyboardQuestion = `
The keyboard you type on, as us, uk, it, de, fr, es or de_CH-latin1: the password comes
next, and typed as on another keyboard it would be another password.
Answer: `

const sharedFormat = `%w:
  %s
  %s
They were joined by RAID, LVM, btrfs or ZFS, and to erase the first would break what the
second keeps. If you need nothing of it, %s`

const lastFormat = `
ERASED, with every file on it:
%sBECOMES THE KEY, erased too:
%sNOT TOUCHED:
%s  the USB stick of this ISO
%s%s
The installation asks nothing more: leave the server on until this says Done.
Type erase to go on; anything else stops here, and nothing has changed: `

const lockedText = `
Locked files cannot be read from here: a disk to erase holds some, and so does one that is
not touched. If the two worked together, as in a server, the second loses its files too.
`

const formatText = `
Formatting the disks. Some parts are written to their last byte, which takes most of the
time: every 30 seconds a line says how far the part is.`

const nextServerFormat = `
Done. The log of this installation is kept at %s.
%sTake out the USB stick of this ISO, leave the one of the key in the server, and run: reboot
The server then starts by itself each time, with nobody there.`

const reachFormat = `
Before you turn it off, take a photo of this. Your own computer needs it, once the server is on:
  identity of %[1]s: %[2]s
%[3]s1. Find the address of %[1]s: its screen shows it, and so does your router, beside that MAC.
2. Run: ssh %[4]s@ADDRESS
   Answer yes only if it shows the identity above. If it warns that the identification has
   changed, run ssh-keygen -R ADDRESS, then ssh again: it asks, and you compare.
3. In your copy of %[5]s, on a new branch, run in monados/:
     scp -r %[4]s@ADDRESS:%[6]s hosts/
     git add hosts/%[1]s
     task secrets:check
   When %[1]s reads a secret, the last one says what to run next. Then commit, and open a pull
   request. Until it is in the branch stable, no update of %[1]s works.

`

const halfServerFormat = `%s is installed and starts, but one of its disks was left out.
%sTake out the USB stick of this ISO, leave the one of the key in the server, and run: poweroff
Check the cable of that disk, then start the server: it takes the disk back, and goes on with
the copy, by itself. If the disk stops again, replace it. Until the copy is whole, if another
disk dies, all may be lost.`

const lostServerFormat = `%[1]s is not installed: only the disk that stopped held all of it.
Turn the machine off. Check the cable of that disk, or put another disk in its place. Then start
from the USB stick of this ISO again, and run: installer install %[1]s
It begins again from the first question, and what the disks held is lost.`

const unreadServerFormat = `%[1]s is installed, but a part of what it holds has no second copy.
Check the cables of its disks, then run again: installer install %[1]s
It begins again, and erases the disks. If this happens again, one of them is broken: replace it.`

const (
	fingerprint = `SHA256:[A-Za-z0-9+/]{43}`
	allStart    = ", and starts from its disks."
	someStart   = ` and starts, but not from each of its disks yet. Once it is on, with the copy
whole, it lets every disk start it.`
)

const wholeServerFormat = `%s is installed%s
%sTake out the USB stick of this ISO, leave the one of the key in the server, and run: reboot`

var (
	errNoIdentity  = errors.New("ssh-keygen shows no identity of it")
	errNoKeyboard  = errors.New("there is no keyboard with this name")
	errSmallSystem = errors.New("the system is larger than its part of the disks")
	errShared      = errors.New(
		"these two hold parts of the same data, and only the first is erased",
	)
)

func (todo *job) onServer(run func(ctx context.Context) error) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		if todo.plan.Server == nil {
			return nil
		}

		return run(ctx)
	}
}

func (todo *job) askKeyboard(ctx context.Context) error {
	_, askErr := todo.person.Text(ctx, keyboardQuestion, func(answer string) error {
		if !regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`).MatchString(answer) {
			return errNoKeyboard
		}
		if _, loadErr := todo.programs.Read(ctx, "", keyLoader, answer); loadErr != nil {
			return errNoKeyboard
		}

		return nil
	})

	return askErr
}

func (todo *job) checkShared(context.Context) error {
	for _, held := range todo.plan.Server.Layout.Disks {
		disk, findErr := todo.find(held.Device)
		if findErr != nil {
			return findErr
		}
		todo.erased = append(todo.erased, disk)
	}

	return todo.spare(
		append([]machine.Disk{*todo.stick}, todo.erased...),
		"unplug the second or choose both. "+todo.chooseAgain(),
	)
}

// spare tells the disks that stay from the chosen ones, and stops when erasing one of these would
// break one of those.
func (todo *job) spare(chosen []machine.Disk, way string) error {
	for _, other := range slices.Concat(todo.facts.Disks, todo.facts.Unnamed) {
		if slices.ContainsFunc(chosen, func(disk machine.Disk) bool {
			return disk.Link() == other.Link()
		}) {
			continue
		}
		todo.untouched = append(todo.untouched, other)
		position := slices.IndexFunc(chosen, func(disk machine.Disk) bool {
			return disk.Shares(other.Details)
		})
		if position >= 0 {
			return fmt.Errorf(
				sharedFormat, errShared, chosen[position], other, way,
			)
		}
	}

	return nil
}

func (todo *job) checkSystemRoom(size uint64) error {
	if room := todo.plan.Server.Layout.SystemSize * mebibyte; size >= room {
		return fmt.Errorf(
			"%w: %s, and %s has %s for it", errSmallSystem, machine.Amount(size),
			hostFile, machine.Amount(room),
		)
	}

	return nil
}

func (todo *job) confirmServer(ctx context.Context) error {
	plan := todo.plan.Server.Layout
	becoming := make([]string, 0, len(todo.erased))
	for position, disk := range todo.erased {
		becoming = append(
			becoming, tell(fmt.Sprintf("Disk %d: %s", position+1, disk), &disk),
			"     becomes: "+plan.Becomes(position)+"\n",
		)
	}
	locked := ""
	holdsLocked := func(disk machine.Disk) bool { return disk.Locks() }
	if slices.ContainsFunc(todo.untouched, holdsLocked) &&
		slices.ContainsFunc(append(todo.erased, *todo.stick), holdsLocked) {
		locked = lockedText
	}
	left := make([]string, 0, len(todo.untouched))
	for _, disk := range todo.untouched {
		left = append(left, tell(disk.String(), &disk))
	}

	return todo.askErase(ctx, fmt.Sprintf(
		lastFormat,
		strings.Join(becoming, ""),
		tell(nameStick(todo.stick), todo.stick),
		strings.Join(left, ""),
		locked,
		plan.Ends(todo.erased),
	))
}

func (todo *job) copyHost(context.Context) error {
	host := filepath.Join(hostsFolder, todo.host)
	target := filepath.Join(todo.paths.Target, todo.plan.Repository)
	copyErr := os.CopyFS(
		filepath.Join(target, host), os.DirFS(filepath.Join(todo.paths.Working, host)),
	)
	if copyErr != nil {
		return copyErr
	}

	return todo.giveRepository(target)
}

func (todo *job) reach() string {
	cards := make([]string, 0, len(todo.facts.Wired))
	for _, card := range todo.facts.Wired {
		cards = append(cards, "  network card "+card+"\n")
	}

	return fmt.Sprintf(
		reachFormat, todo.host, todo.identity, strings.Join(cards, ""), todo.plan.Name,
		strings.TrimSuffix(todo.plan.Origin, ".git"),
		path.Join(todo.plan.Repository, hostsFolder, todo.host),
	)
}

func (todo *job) readEnds(ctx context.Context) error {
	arguments := make([]string, 0, len(todo.plan.Disks)+1)
	arguments = append(arguments, todo.plan.Disks...)
	if todo.stick != nil {
		arguments = append(arguments, todo.stick.Link())
	}
	_, readErr := todo.programs.Read(ctx, "", todo.plan.Readable, arguments...)

	return readErr
}

func (todo *job) writeIdentity(ctx context.Context) error {
	key := filepath.Join(todo.paths.Target, todo.plan.Identity)

	makeErr := todo.programs.Run(
		ctx, keyMaker, "-q", "-t", "ed25519", "-N", "", "-C", "", "-f", key,
	)
	if makeErr != nil {
		return makeErr
	}

	return todo.readIdentity(ctx)
}

func (todo *job) readIdentity(ctx context.Context) error {
	key := filepath.Join(todo.paths.Target, todo.plan.Identity)
	shown, showErr := todo.programs.Read(ctx, "", keyMaker, "-l", "-f", key)
	if showErr != nil {
		return showErr
	}
	todo.identity = regexp.MustCompile(fingerprint).FindString(string(shown))
	if todo.identity == "" {
		return errNoIdentity
	}

	return nil
}

func number(name string, disk *machine.Disk) string {
	if disk.Number == "" {
		return "  " + name
	}

	return "  " + name + "\n     serial number: " + disk.Number
}

func tell(name string, disk *machine.Disk) string {
	told := number(name, disk) + "\n"
	holds := strings.Join(disk.Holds, ", ")
	switch {
	case disk.Monados:
		holds = "a monadOS: " + holds
	case holds == "" && disk.Parted:
		holds = "partitions of an unknown kind"
	case holds == "":
		holds = "nothing recognized"
	default:
	}

	return told + "     holds now: " + holds + "\n"
}
