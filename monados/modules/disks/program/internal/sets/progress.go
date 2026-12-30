// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each line that the status says of a read has one function.
package sets

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"time"
)

const (
	allRead = ": it comes back by itself once all that %s holds reads"
	already = ". A block already does not read, so no disk comes back: what to do shows here " +
		"once the read ends"
	halted = "the read of what %s holds, which goes before a copy of it brings back %s, stopped " +
		"at %d%%: sudo systemctl restart --no-block %s goes on with it, and sudo journalctl " +
		"--unit=%[4]s says why it stopped"
	hundred = 100
	mended  = "sudo monad-disks look %s shows each as it was, in old/%s: copy it from there " +
		"over the one in use with cp --archive, or delete the one in use if nobody needs it"
	mendedShut = "sudo monad-disks look --write %s shows each as it was, in old/%s/@%[2]s: copy " +
		"it from there into copy with cp --archive, or delete the one in copy if nobody needs " +
		"it, then type exit, and answer keep"
	minutes = "15:04"
	naming  = "sudo journalctl --since='%s' --grep='scrub.*path' names the files that hold " +
		"them, not all when they are many"
	ofStart = "if they still do not read, they are of the start of %s, which no file holds: "
	ofStore = ". One of /nix/store: sudo nix-store --repair-path /nix/store/<name> writes it " +
		"again"
	openAlone = ". Once all of it reads, these data open by themselves"
	readAgain = "sudo systemctl restart --no-block %s reads them again"
	readsIt   = "all that %s holds is read before a copy of it brings back %s: %s"
	reinstall = "copy to another machine all that you need of this server, with what both disks " +
		"hold through sudo monad-disks look %s, then install it again, which erases all its disks"
	rooted = ". Each path starts in the subvolume whose number is its root: sudo btrfs " +
		"subvolume list / says which, and a restart deletes @previous"
	stuck   = "%d%% read, and nothing more since %s: a disk in use is very slow, or gives no answer"
	unfiled = "when no file is named, or one cannot be put back, "
	unpaced = "it is read now, and how much is left shows after the first 16 GiB that read"
)

// progress says how far the read is that each old disk of a set waits for, or, once it ended, what
// goes on with it.
func (machine *server) progress(set *declared, mount string, now time.Time) []string {
	began := machine.began()
	waits, kept := machine.toRead(set, began, now)
	if len(waits) == 0 {
		return nil
	}
	old, shut := machine.rereads(set, waits), machine.mounted(mount) == nil
	switch {
	case !began.IsZero() && !kept.over(began):
		line := fmt.Sprintf(readsIt, set.Array, old, kept.goes(began, now))
		if kept.loses(began) {
			line += already
		} else if shut && machine.fills(set, len(waits)) {
			line += openAlone
		}

		return []string{line}
	case len(kept.Lost) > 0:
		return slices.Concat(
			[]string{fmt.Errorf(latent, set.Array, errBlocks, old).Error()},
			kept.mends(set, waits[0].Disk, shut, now), kept.Fault,
		)
	default:
		return append(kept.Fault, fmt.Sprintf(halted, set.Array, old, kept.done(), set.Read.Unit))
	}
}

// began says when the read that runs made the folder of its unit, which goes with it: what was kept
// before is of an earlier one.
func (machine *server) began() time.Time {
	folder, statErr := fs.Stat(machine.files, showing[1:])
	if !machine.found(statErr) {
		return time.Time{}
	}

	return folder.ModTime()
}

// fills says whether the disks that wait fill the array, whose data open then.
func (machine *server) fills(set *declared, waits int) bool {
	places := machine.count(machine.value(path.Join(arrays, set.Array, "md"), raidDisks))

	return machine.many(set, machine.sound)+waits >= places
}

func (machine *server) rereads(set *declared, waits []member) string {
	old := make([]string, 0, len(waits))
	for _, each := range waits {
		machine.reread[each.Name] = fmt.Sprintf(allRead, set.Array)
		old = append(old, each.Name+" of "+each.Disk)
	}

	return strings.Join(old, joint)
}

// toRead gives the disks that wait for the read, and what it kept: the disks that it named, and,
// while one runs that named none yet, each that the configuration gives a place.
func (machine *server) toRead(set *declared, began, now time.Time) ([]member, *record) {
	if set.Read.Unit == "" || machine.asked != nil || !machine.runs(set.Array) {
		return nil, nil
	}
	used, legs := machine.inUse(set.Array), []member(nil)
	kept := machine.recorded(set.Read, used, now)
	switch {
	case kept != nil:
		legs = slices.DeleteFunc(slices.Concat(set.Members, set.Spares), func(held member) bool {
			return !slices.Contains(kept.Waits, held.Name)
		})
	case !began.IsZero() && len(used) < twice:
		legs = set.Members
	default:
	}

	return slices.DeleteFunc(machine.awaited(legs), func(held member) bool {
		return machine.away(held) || !machine.out(set, &held)
	}), kept
}

func (kept *record) done() int {
	return min(hundred*kept.Read/max(kept.Held, 1), hundred-1)
}

func (kept *record) goes(since, now time.Time) string {
	switch {
	case kept == nil || kept.Moved.Before(since):
		return "it is read next"
	case now.Sub(kept.Moved) > slowly:
		return fmt.Sprintf(stuck, kept.done(), clock(kept.Moved, now))
	case kept.Read == 0 || kept.Took == 0:
		return unpaced
	default:
		left := float64(kept.Held-kept.Read) / float64(kept.Read)
		ends := kept.Moved.Add(time.Duration(float64(kept.Took) * left))
		if ends.Before(now) {
			ends = now
		}

		return fmt.Sprintf("%d%% read, until about %s", kept.done(), clock(ends, now))
	}
}

func (kept *record) loses(since time.Time) bool {
	return kept != nil && len(kept.Lost) > 0 && !kept.Since.Before(since)
}

func (kept *record) over(since time.Time) bool {
	return kept != nil && kept.Ended && !kept.Moved.Before(since)
}

func (kept *record) mends(set *declared, device string, shut bool, now time.Time) []string {
	name, again := (&part{array: set.Array}).name(), fmt.Sprintf(readAgain, set.Read.Unit)
	if !slices.ContainsFunc(kept.Lost, func(part int) bool { return part != head }) {
		return []string{again, fmt.Sprintf(ofStart+reinstall, set.Array, device)}
	}
	files, step := journal(kept.Since, now), fmt.Sprintf(mended, device, name)
	switch {
	case shut:
		step = fmt.Sprintf(mendedShut, device, name)
	case name == system:
		files, step = files+rooted, step+ofStore
	default:
	}

	return []string{
		files,
		step,
		"then " + again + ", and names those left",
		fmt.Sprintf(unfiled+reinstall, device),
	}
}

func clock(then, now time.Time) string {
	then = then.In(now.Location())
	if then.Format(time.DateOnly) == now.Format(time.DateOnly) {
		return then.Format(minutes)
	}

	return then.Format("Mon Jan _2 " + minutes)
}

func journal(since, now time.Time) string {
	return fmt.Sprintf(naming, since.In(now.Location()).Format(time.DateOnly+" "+minutes))
}
