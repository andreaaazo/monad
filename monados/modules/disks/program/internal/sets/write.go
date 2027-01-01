// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:dogsled,maintidx,wrapcheck // Each step has one function, and each error names its command.
package sets

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	asking  = "Write keep to make the copy the data, or drop to remove it:"
	copyAt  = looking + "/copy"
	facts   = "ID %d gen %d cgen %d top level %d parent_uuid %s uuid %s"
	flushes = 0x540b
	free    = "--output=avail"
	giveUp  = "%w. The disks can come back without an answer, and without a restart: what " +
		"look-fast holds stays in the data, and monad-disks --help says what that is. But each " +
		"old disk that comes back is written over, and while the data do not open it may be the " +
		"only one with what they held: copy out what you need first, with sudo monad-disks look " +
		"%s. Then: sudo rm %s, and " + anew
	most     = 100
	owned    = "nosuid,nodev,noexec,noatime,subvol"
	subs     = "subvolume"
	taken    = "--output=used"
	top      = looking + "/.data"
	topmost  = "id=5"
	typed    = 0
	toWrite  = "write-disk"
	unlocked = "the %s data are unlocked, so a service may open them: sudo systemctl stop " +
		"systemd-cryptsetup@%s.service, or sudo cryptsetup close %s when a person opened them. " +
		"Then try again"
	unmeasured = -1
	useful     = "the %s data are in use at %s: copy a file straight there, from the shell of " +
		"sudo monad-disks look. A copy that waits has its answer once they are closed: sudo " +
		"umount %s, then try again"
	writing = "copy holds the fast data, for you to write in: %d MiB are free, and what you " +
		"remove there frees nothing before your answer. The data themselves do not change, and " +
		"no service has them open. exit lists what changed, and asks: only keep makes the copy " +
		"the data"
)

var (
	errChanged = errors.New("the data in use changed after this copy was made, and a keep would " +
		"lose that: copy what you need out of it, then drop it")
	errFacts  = errors.New("btrfs does not say what holds the data in use")
	errFilled = errors.New("not kept, as the fast data have no room, and they are as before: " +
		"remove from the copy some of what you added there, then keep it")
	errForeign = errors.New("a subvolume look-fast stands beside the data, and look did not make " +
		"it of them, so nothing was written")
	errNested = errors.New("a copy leaves out each subvolume inside the data, so nothing was " +
		"written")
	errUnended = errors.New("the copy took the place of the data, and the next look --write ends " +
		"the keep")
	errStays = errors.New("something still has the copy open, so nothing was asked")
)

type snapshot struct {
	uuid    string
	parent  string
	changed int
	born    int
}

// WriteDisk is the work of the unit of Look that writes: beside the old disk, which OpenDisk shows
// too, it opens a copy of the data in use for their owner to change. The data themselves change
// only by a keep, in one step of btrfs, after the list of what differs.
func (host *Host) WriteDisk(ctx context.Context, layout *Layout, device, mebibytes string) error {
	room, roomErr := strconv.Atoi(mebibytes)
	held, refusal := look(host.Files, host.Namer).alone(layout)
	if failure := cmp.Or(roomErr, refusal); failure != nil {
		return failure
	}
	open, openErr := host.reveals(ctx, layout, device, room, nil)
	if failure := host.excuses(layout, openErr); failure != nil {
		return failure
	}
	if openErr != nil {
		host.Say(notHere, openErr)
	}
	if len(open) > 0 {
		host.Say(fmt.Sprintf(within, strings.Join(open, joint)))
	}
	kept, copyErr := host.copies(ctx, layout, held, device)
	if copyErr != nil {
		if left := look(host.Files, host.Namer).waiting(layout); left != nil {
			return fmt.Errorf(giveUp, copyErr, left.Device, layout.Look)
		}

		return copyErr
	}
	if shellErr := host.shell(ctx); shellErr != nil && ctx.Err() == nil {
		return shellErr
	}

	return host.settles(ctx, layout, held, kept)
}

// Empty forgets what was typed at a terminal and not read yet, so none of it answers a question
// that comes later.
func Empty(terminal *os.File) error {
	_, _, reason := syscall.Syscall(syscall.SYS_IOCTL, terminal.Fd(), flushes, typed)
	if reason != 0 {
		return fmt.Errorf("forget what was typed: %w", reason)
	}

	return nil
}

// answers asks what becomes of the copy, once its owner has read what differs, and does it. What
// was typed before the question is no answer. Any other answer, or none, changes nothing.
func (host *Host) answers(
	ctx context.Context, layout *Layout, held *volume, data, copied *snapshot,
) error {
	stale := data.changed > copied.born
	if stale {
		host.Say(errChanged)
	}
	if emptyErr := host.Empty(); emptyErr != nil {
		return emptyErr
	}
	said, askErr := host.Ask(ctx, asker, echoes, forever, asking)
	if askErr != nil {
		return askErr
	}
	ends, cut, last := "dropped: the data are as they were", error(nil), context.WithoutCancel(ctx)
	switch strings.TrimSpace(said) {
	case "keep":
		if stale {
			return errChanged
		}
		_, keepErr := host.Run(last, "", "exch", held.copied(), held.data())
		if keepErr != nil {
			return cmp.Or(noRoom(keepErr), keepErr)
		}
		ends, cut = "kept: the copy is the data now", errUnended
	case "drop":
	default:
		return nil
	}
	if dropErr := host.drops(last, layout, held); dropErr != nil {
		return errors.Join(cut, dropErr)
	}
	host.Say(ends)

	return nil
}

// noteCopy ends all writes in the copy and notes what it takes, and the disks that then hold it,
// also when the terminal is gone.
func (host *Host) noteCopy(
	ctx context.Context, layout *Layout, held *volume, kept *draft,
) error {
	if closeErr := host.each(ctx, [][]string{{umount, held.shown}}); closeErr != nil {
		return errors.Join(errStays, closeErr)
	}
	openErr := host.each(ctx, [][]string{held.at(top, topmost), {flush, onVolume, top}})
	if openErr != nil {
		return openErr
	}
	used, usedErr := host.measures(ctx, taken)
	if usedErr != nil {
		return usedErr
	}
	if kept.Used != unmeasured {
		kept.Takes = max(1, used-kept.Used)
	}
	kept.Disks = look(host.Files, host.Namer).holders(path.Base(held.from))

	return host.notes(ctx, layout, kept)
}

// compares says what differs in the copy, the first names of each kind, and asks. A copy that
// differs in nothing goes with no question.
func (host *Host) compares(ctx context.Context, layout *Layout, held *volume) error {
	data, copied, listErr := host.lists(ctx, held)
	if listErr != nil {
		return listErr
	}
	counts := make(map[string]int)
	compareErr := host.Compare(ctx, held.data(), held.copied(), func(how, name string) {
		counts[how]++
		if counts[how] <= most {
			host.Say(fmt.Sprintf("%s: %q", how, name))
		}
	})
	if compareErr != nil {
		return compareErr
	}
	host.Say(fmt.Sprintf("in all %d changed, %d added, %d removed, %d not read; above, at most "+
		"%d of each", counts[changed], counts[added], counts[removed], counts[unknown], most))
	if len(counts) == 0 {
		return host.drops(ctx, layout, held)
	}

	return host.answers(ctx, layout, held, data, copied)
}

// copies opens the copy: a new one, or the one that waits for an answer. It first ends a keep that
// was cut after its one step.
func (host *Host) copies(
	ctx context.Context, layout *Layout, held *volume, device string,
) (*draft, error) {
	kept := look(host.Files, host.Namer).waiting(layout)
	data, copied, openErr := host.finds(ctx, layout, held)
	if openErr == nil && copied != nil && data.parent == copied.uuid {
		copied, openErr = nil, host.ends(ctx, layout, held)
	}
	if openErr != nil {
		return nil, openErr
	}
	var noteErr error
	if copied == nil || kept == nil || kept.Began.IsZero() {
		kept, noteErr = host.makes(ctx, layout, held, copied, device)
	} else {
		host.Say("this goes on with the changes of ", kept.Began.Format(time.DateOnly))
		kept.Disks = nil
		noteErr = host.notes(ctx, layout, kept)
	}
	if noteErr != nil {
		return nil, noteErr
	}
	room, roomErr := host.measures(ctx, free)
	if roomErr != nil {
		return nil, roomErr
	}
	host.Say(fmt.Sprintf(writing, room))

	return kept, host.each(ctx, [][]string{{umount, top}, held.at(held.shown, "="+held.name)})
}

// drops removes what stands beside the data: the copy, or the data as they were before a keep. The
// record goes once btrfs has freed it, or the read would meet a lost block of its files.
func (host *Host) drops(ctx context.Context, layout *Layout, held *volume) error {
	return host.each(ctx, [][]string{
		{btrfs, subs, "delete", "--recursive", "--commit-after", held.copied()},
		{btrfs, subs, flush, top},
		{remove, force, layout.Look},
	})
}

// unwritable says why no copy can be made or answered now. With the array of the data stopped, a
// copy that waits comes first, with the way to go on without its answer.
func (host *Host) unwritable(ctx context.Context, layout *Layout) error {
	machine := look(host.Files, host.Namer)
	if kept := machine.waiting(layout); kept != nil && errors.Is(kept.unread, errNewer) {
		return host.yields(ctx, layout)
	}
	_, refusal := machine.alone(layout)
	if machine.stopped(layout) == nil {
		return refusal
	}

	return cmp.Or(host.yields(ctx, layout), refusal)
}

// ends does what a keep that was cut after its one step had left to do.
func (host *Host) ends(ctx context.Context, layout *Layout, held *volume) error {
	host.Say("the keep that was cut ends now")
	if dropErr := host.drops(ctx, layout, held); dropErr != nil {
		return errors.Join(errUnended, dropErr)
	}

	return nil
}

// excuses lets a copy that waits have its answer also when the old disk has nothing to show.
func (host *Host) excuses(layout *Layout, refusal error) error {
	refused := RefusalError("")
	if errors.As(refusal, &refused) && errors.Is(host.waits(layout), errWaits) {
		return nil
	}

	return refusal
}

// finds opens the data for writes, with all of their btrfs, and gives them and their copy. The
// parts that the read found whole before count no more.
func (host *Host) finds(
	ctx context.Context, layout *Layout, held *volume,
) (data, copied *snapshot, failure error) {
	read := layout.Sets[strings.TrimPrefix(held.name, ofLook)].Read.Result
	failure = host.each(ctx, [][]string{{remove, force, read}})
	if failure == nil {
		failure = host.unlocks(ctx, held)
	}
	if failure == nil {
		failure = host.each(ctx, [][]string{held.at(top, topmost)})
	}
	if failure != nil {
		return nil, nil, failure
	}

	return host.lists(ctx, held)
}

func (host *Host) lists(
	ctx context.Context, held *volume,
) (data, copied *snapshot, failure error) {
	said, readErr := host.Read(ctx, "", btrfs, subs, "list", "-g", "-c", "-u", "-q", top)
	if readErr != nil {
		return nil, nil, readErr
	}
	found, nested := make(map[string]*snapshot), []string(nil)
	for line := range strings.Lines(said) {
		stated, name, _ := strings.Cut(strings.TrimSpace(line), " path ")
		if strings.HasPrefix(path.Join(top, name), held.data()+"/") {
			nested = append(nested, name)
		}
		if found[path.Join(top, name)], failure = stands(stated); failure != nil {
			return nil, nil, failure
		}
	}
	data, copied = found[held.data()], found[held.copied()]
	if len(nested) > 0 {
		failure = fmt.Errorf("%w: %q", errNested, nested)
	}

	return data, copied, cmp.Or(failure, copied.of(data))
}

// makes writes the record before the copy, so no copy is ever left without one. A copy whose record
// is gone, or does not read, gets a new one, which does not know what it takes.
func (host *Host) makes(
	ctx context.Context, layout *Layout, held *volume, copied *snapshot, device string,
) (*draft, error) {
	used, failure := host.measures(ctx, taken)
	if copied != nil {
		used = unmeasured
		host.Say("this goes on with a copy whose record is gone or does not read")
	}
	kept := &draft{Began: host.Now().UTC(), Device: device, Disks: nil, Used: used, Takes: 0}
	if failure == nil {
		failure = host.notes(ctx, layout, kept)
	}
	if failure == nil && copied == nil {
		_, failure = host.Run(ctx, "", btrfs, subs, "snapshot", held.data(), held.copied())
	}

	return kept, failure
}

func (host *Host) measures(ctx context.Context, what string) (mebibytes int, failure error) {
	said, readErr := host.Read(ctx, "", "df", what, "--block-size=1M", top)
	if readErr != nil {
		return 0, readErr
	}
	fields := strings.Fields(said)

	return strconv.Atoi(fields[len(fields)-1])
}

func (host *Host) notes(ctx context.Context, layout *Layout, kept *draft) error {
	return host.keep(ctx, job{Key: "", Result: layout.Look, Unit: ""}, kept)
}

// settles closes the copy, has its answer, and lets the data go, also when the old disk gives no
// answer and holds the rest.
func (host *Host) settles(
	ctx context.Context, layout *Layout, held *volume, kept *draft,
) error {
	last := context.WithoutCancel(ctx)
	if closeErr := host.noteCopy(last, layout, held, kept); closeErr != nil {
		return closeErr
	}
	answerErr := ctx.Err()
	if answerErr == nil {
		answerErr = host.compares(ctx, layout, held)
	}

	return errors.Join(answerErr, host.each(last, [][]string{{umount, lazily, top}}))
}

// of says why this is no copy of the data, nor the data that a keep put aside for this copy.
func (held *snapshot) of(data *snapshot) error {
	switch {
	case data == nil:
		return errFacts
	case held != nil && held.parent != data.uuid && data.parent != held.uuid:
		return errForeign
	default:
		return nil
	}
}

func (held *volume) at(place, subvolume string) []string {
	return (&part{reached: place}).mounts(held.name, owned+subvolume)
}

func (held *volume) copied() string {
	return path.Join(top, held.name)
}

func (held *volume) data() string {
	return path.Join(top, "@"+strings.TrimPrefix(held.name, ofLook))
}

// alone gives the fast data to write in while they are closed, which is when no service has them:
// their LUKS then opens for look alone.
func (machine *server) alone(layout *Layout) (held *volume, refusal error) {
	for name := range layout.Sets {
		set := layout.Sets[name]
		if set.Read.Key == "" {
			continue
		}
		held = machine.closedBy(&part{array: set.Array, read: set.Read}, ofLook+name, copyAt)
		held.asks, held.writes = true, true
		switch mount := layout.Mounts[name]; {
		case machine.mounted(mount) != nil:
			refusal = refuse(useful, name, mount, mount)
		case !machine.runs(set.Array):
			refusal = refuse("%s does not run: monad-disks status says what it misses", set.Array)
		case held.open != "":
			refusal = refuse(unlocked, name, name, name)
		default:
		}

		return held, cmp.Or(machine.failure, refusal)
	}

	return nil, refuse("no data of this server stay closed while a disk is out: copy a file " +
		"straight to its place, from the shell of sudo monad-disks look")
}

func noRoom(failure error) error {
	if errors.Is(failure, syscall.ENOSPC) {
		return errFilled
	}

	return nil
}

func stands(stated string) (*snapshot, error) {
	found, skipped := &snapshot{uuid: "", parent: "", changed: 0, born: 0}, 0
	_, scanErr := fmt.Sscanf(stated, facts, &skipped, &found.changed, &found.born, &skipped,
		&found.parent, &found.uuid)
	if scanErr != nil {
		return nil, errors.Join(errFacts, scanErr)
	}

	return found, nil
}
