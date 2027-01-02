// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step has one function, and each error names its command.
package sets

import (
	"cmp"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/halves"
)

const (
	nobody = "/dev/disk/by-id/none"
	random = "proc/sys/kernel/random/uuid"
	uevent = "uevent"
	typing = "sudo monad-disks replace %s %s"

	forgotten = "a replace was cut, and no start goes on with it: %v. Once nobody needs it, sudo " +
		"rm %s forgets it"
	fallen = "the replace that gives %s its place stopped on a failure, and no start goes on " +
		"with it: sudo journalctl --unit=%s says why, and then " + typing + " goes on with it"
	going = "the replace that gives %s its place has not ended: each start goes on with it by " +
		"itself, and sudo journalctl --unit=%s says how it goes. If none runs, " + typing +
		" goes on with it now"
	unformatted = "the replace that gives %s its place stopped before the disk was formatted, " +
		"and no start goes on with it: " + typing + " does, unless a set used it since"
	noReplace   = "no disk can be replaced now"
	noRoomAlone = "%w: %w: " + typing + " mounts it, and says how to make room"
	ofReplace   = ": it enters with its replace, as system says"
	silentPeer  = " gave no answer at the last start"
	wakesTyped  = ", and starts once the replace that system names is typed"
)

var errUnnamed = errors.New("the kernel does not name the start partition of the new disk")

// takeover is what a replace writes down of itself, from before a set takes the new disk until it
// ends well: the disk that it replaces, the new one, and the PARTUUID of its start partition, which
// each replace draws: as Drawn until the disk is formatted, then as Start. Failed says when a
// start stopped on a failure: no start goes on with it. Beside names the disks that each array used
// as the new one entered it, by the UUID that mdadm draws at each add. It is void when it is of no
// disk that is here: one that is gone, not declared, or formatted since.
type takeover struct {
	Failed time.Time `json:"failed,omitzero"`
	void   error
	Beside map[string][]string `json:"beside,omitempty"`
	Drawn  string              `json:"drawn,omitempty"`
	New    string              `json:"new"`
	Old    string              `json:"old"`
	Start  string              `json:"start"`
}

// Resume goes on with the replace that a stop of the server cut, as Replace does typed again: it
// never formats and never asks. A RefusalError says that it can be tried again later. Any other
// failure ends it for good, and is written down. As nobody is there, it starts no data that miss
// another disk too.
func (host *Host) Resume(ctx context.Context, layout *Layout) error {
	machine := look(host.Files, host.Namer)
	kept := machine.takeover(layout)
	if machine.failure != nil {
		return refuse("%v", machine.failure)
	}
	if kept == nil {
		return nil
	}
	if !kept.goes() || !kept.Failed.IsZero() {
		host.Say(strings.Join(machine.resumes(layout), ""))

		return nil
	}
	run, failure := host.renewal(ctx, layout, kept)
	if failure == nil {
		run.unattended = true
		failure = run.unwatched(ctx)
	}
	if failure == nil {
		failure = run.all(ctx)
	}

	return host.outlives(ctx, layout, failure)
}

// outlives says which failure of a replace that nobody watches can be tried again, and writes any
// other
// one down, beside what the replace wrote meanwhile.
func (host *Host) outlives(ctx context.Context, layout *Layout, failure error) error {
	if failure == nil {
		return nil
	}
	if refusal := RefusalError(""); errors.As(failure, &refusal) || errors.Is(failure, errKernel) {
		return refuse("%v", failure)
	}
	kept := look(host.Files, host.Namer).takeover(layout)
	if !kept.goes() {
		return failure
	}
	kept.Failed = host.Now().UTC()

	return errors.Join(failure, host.keep(ctx, layout.Resume, kept))
}

// reopens opens what the format of the disk had opened, and a start did not.
func (host *Host) reopens(
	ctx context.Context, machine *server, commands map[string]string,
) error {
	for _, name := range slices.Sorted(maps.Keys(commands)) {
		if machine.opened[name] != "" {
			continue
		}
		if _, openErr := host.Run(ctx, "", strings.Fields(commands[name])...); openErr != nil {
			return openErr
		}
	}

	return machine.failure
}

// begins writes the replace down just before the table of its disk, by the PARTUUID that its start
// partition will have: a table that was cut keeps the one it had.
func (run *renewal) begins(ctx context.Context) error {
	if run.layout.Resume.Result == "" {
		return nil
	}
	if run.held.drawn == "" {
		drawn, drawErr := fs.ReadFile(run.Files, random)
		if drawErr != nil {
			return fmt.Errorf("draw the name of the start partition: %w", drawErr)
		}
		run.held.drawn = strings.TrimSpace(string(drawn))
	}

	return run.keep(ctx, run.layout.Resume, &takeover{
		Failed: time.Time{}, void: nil, Beside: nil, Drawn: run.held.drawn, New: run.held.Device,
		Old: run.dead, Start: "",
	})
}

// notes writes the replace down once the disk is formatted, before a set takes it.
func (run *renewal) notes(ctx context.Context) error {
	if run.layout.Resume.Result == "" {
		return nil
	}
	machine := look(run.Files, run.Namer)
	kept := machine.takeover(run.layout)
	start := cmp.Or(run.held.drawn, machine.startOf(run.held))
	if machine.failure != nil {
		return machine.failure
	}
	if start == "" {
		return errUnnamed
	}
	want := &takeover{
		Failed: time.Time{}, void: nil, Beside: make(map[string][]string), Drawn: "",
		New: run.held.Device, Old: run.dead, Start: start,
	}
	if kept.goes() && kept.New == want.New {
		maps.Copy(want.Beside, kept.Beside)
		if kept.Old == want.Old && kept.Failed.IsZero() {
			return nil
		}
	}

	return run.keep(ctx, run.layout.Resume, want)
}

// meets writes down which disks an array uses, just before the new disk of a replace is added to
// it,
// whoever adds it: what an earlier add wrote down would vouch for one that left since.
func (host *Host) meets(ctx context.Context, layout *Layout, held *part) error {
	machine := look(host.Files, host.Namer)
	kept := machine.takeover(layout)
	if !kept.goes() || kept.New != held.Disk || held.spare ||
		machine.placed(machine.entry(held.array, held.Name)) {
		return machine.failure
	}
	now, readErr := host.beside(ctx, machine, held)
	if readErr != nil || slices.Equal(kept.Beside[held.array], now) {
		return readErr
	}
	kept.Beside[held.array] = now

	return host.keep(ctx, layout.Resume, kept)
}

// beside gives the identity of each disk that an array uses: another one at each add, unlike its
// number.
func (host *Host) beside(
	ctx context.Context, machine *server, held *part,
) ([]string, error) {
	var found []string
	for _, peer := range slices.Concat(held.peers, held.spares) {
		if !machine.serves(held.array, peer.Name) {
			continue
		}
		node, readErr := machine.node(peer.Name)
		if readErr != nil {
			return nil, readErr
		}
		leg, readErr := host.superblock(ctx, node)
		if readErr != nil {
			return nil, used(peer.Name, readErr)
		}
		found = append(found, identity(leg))
	}

	return found, nil
}

func (run *renewal) strikes(ctx context.Context) error {
	if run.layout.Resume.Result == "" {
		return nil
	}
	_, strikeErr := run.Run(ctx, "", remove, force, run.layout.Resume.Result)

	return strikeErr
}

// unwatched refuses what a person who types the command would read and judge: data at rest that
// miss
// another disk too, which may hold newer files.
func (run *renewal) unwatched(ctx context.Context) error {
	if waitErr := run.yields(ctx, run.layout); waitErr != nil {
		return refuse("%v", waitErr)
	}

	return run.machine.unwilling(run.dead, run.parts)
}

// Bars says what of the kernel keeps a replace that was cut from going on. It reads no disk, and
// starts a program only when a restart is the step to name, as it is asked each minute, for days
// while another disk is missing.
func (host *Host) Bars(ctx context.Context, layout *Layout) error {
	machine := look(host.Files, host.Namer)
	host.lays(ctx, machine, layout)
	kept := machine.takeover(layout)
	parts := machine.entering(layout, kept)
	if parts == nil {
		return nil
	}
	if stayed := machine.stays(layout, kept.Old, kept.New); stayed != nil {
		return stayed
	}
	var faults []string
	for _, held := range parts {
		faults = append(faults, machine.unfilled(held)...)
	}
	if machine.failure == nil && len(faults) > 0 {
		return refuse(because, noReplace, strings.Join(faults, listed))
	}

	if waits := machine.waiting(layout); waits != nil {
		if machine.stopped(layout) != nil {
			return nil
		}

		return refuse("%v", machine.says(layout, waits))
	}

	return machine.unwilling(kept.Old, parts)
}

// entering gives the parts of the new disk of a replace that a start goes on with, once it is open,
// and none when only a try says how it stands: that alone opens the disk, or ends with the reason.
func (machine *server) entering(layout *Layout, kept *takeover) []*part {
	if machine.failure != nil || !kept.goes() || !kept.Failed.IsZero() {
		return nil
	}
	held, parts, unfit := machine.owner(layout, kept.New)
	if unfit != nil {
		return nil
	}
	for name := range held.Open {
		if machine.opened[name] == "" {
			return nil
		}
	}

	return parts
}

// unwilling says why nobody but a person starts the data at rest of these parts.
func (machine *server) unwilling(dead string, parts []*part) error {
	var faults []string
	for _, held := range parts {
		if held.mount != "" && machine.mounted(held.mount) == nil {
			faults = append(faults, machine.atRest(dead, held)...)
		}
	}
	if machine.failure == nil && len(faults) > 0 {
		return refuse(because, noReplace, strings.Join(faults, listed))
	}

	return machine.failure
}

// atRest says why nobody but a person starts data that are at rest. A disk that only wants its
// place back has nobody who typed anything, so its data are to be in use. An array that the start
// left stopped is one that it could not judge.
func (machine *server) atRest(dead string, held *part) []string {
	if dead == nobody {
		return []string{unmounted + held.mount}
	}
	faults := machine.members(held.peers, "", "", nil)
	if held.array != "" && !machine.runs(held.array) {
		faults = append(faults, held.array+" does not run")
	}
	for _, peer := range held.peers {
		if machine.silent[peer.Disk] != "" {
			faults = append(faults, peer.Disk+silentPeer)
		}
	}

	return faults
}

// vouches gives each leg of the new disk that a stop cut after its array took it and before it had
// a place. A person typed the replace for this very disk, so it holds what md put there since. When
// it lists each disk in use, which was there as it entered, md wrote on none without the other, as
// it tells each disk of one that leaves before it ends a write. Its bitmap says too that no copy on
// it began.
func (host *Host) vouches(
	ctx context.Context, layout *Layout, asked *takeover, parts []*part,
) []string {
	if asked.Old == nobody {
		return nil
	}
	run, vouched := host.returning(ctx, layout, nil), []string(nil)
	for _, held := range parts {
		if !held.spare && len(run.machine.apart(held)) > 0 &&
			run.alongside(ctx, held, asked.Beside[held.array]) {
			vouched = append(vouched, held.Name)
		}
	}

	return vouched
}

func (run *returning) alongside(ctx context.Context, held *part, beside []string) bool {
	left, readErr := run.leg(ctx, held.Name)
	if readErr != nil || !left.Spare() {
		return false
	}
	inside, doubt, readErr := run.witnesses(ctx, held, false)
	if readErr != nil || doubt != nil || len(inside) == 0 ||
		slices.ContainsFunc(inside, func(leg *halves.Leg) bool {
			_, apart := halves.Return(left, []*halves.Leg{leg}, nil)

			return apart != nil || !slices.Contains(beside, identity(leg))
		}) {
		return false
	}
	doubt, readErr = run.marked(ctx, held)

	return doubt == nil && readErr == nil
}

// asksBack asks for the place that a spare took from a disk while it was away: md copies the disk
// before it lets the spare go. A replace that was cut comes first, and one that failed waits for
// its owner.
func (run *returning) asksBack(ctx context.Context, held *part) error {
	layout := run.machine.layout
	if layout.Resume.Result == "" || len(run.machine.used(held)) == 0 ||
		run.machine.placed(run.machine.entry(held.array, held.Name)) {
		return run.machine.failure
	}
	if run.machine.takeover(layout) != nil {
		return run.machine.failure
	}
	owner, _, unfit := run.machine.owner(layout, held.Disk)
	if unfit != nil {
		return unfit
	}
	claim := &renewal{
		Host: run.Host, layout: layout, machine: run.machine, held: owner, single: nil,
		dead: nobody, parts: nil, formatted: true, unattended: true,
	}
	if noteErr := claim.notes(ctx); noteErr != nil {
		return noteErr
	}
	run.Say(held.Name, " is a spare of ", held.array, ", as a spare took its place: ",
		layout.Resume.Unit, " gives it back")
	_, startErr := run.Run(ctx, "", systemctl, start, behind, layout.Resume.Unit)

	return startErr
}

// goes says that a replace did not end, and that its disk is here as it had left it, formatted.
func (kept *takeover) goes() bool {
	return kept != nil && kept.void == nil && !kept.halfway()
}

// halfway says that a replace stopped once its disk had its table, before the end of its format.
func (kept *takeover) halfway() bool {
	return kept.Start == "" && kept.Drawn != ""
}

// startOf gives the PARTUUID of the start partition of a disk.
func (machine *server) startOf(held *disk) string {
	partition, _ := machine.target(held.Partitions.ESP)
	for line := range strings.Lines(machine.called(partition, uevent)) {
		if name, found := strings.CutPrefix(strings.TrimSpace(line), "PARTUUID="); found {
			return name
		}
	}

	return ""
}

// replacing gives the disk that a replace which did not end brings in.
func (machine *server) replacing(layout *Layout) string {
	if kept := machine.takeover(layout); kept != nil &&
		(kept.void == nil || errors.Is(kept.void, errNewer)) {
		return kept.New
	}

	return ""
}

// rises says how an array that did not start, whose disks are all here, comes to run.
func (machine *server) rises(set *declared) string {
	if slices.ContainsFunc(set.Members, func(held member) bool {
		return held.Disk == machine.renewed
	}) {
		return wakesTyped
	}

	return ", and each of its disks is back: " + machine.restarts("")
}

// resumes says what becomes of a replace that did not end.
func (machine *server) resumes(layout *Layout) []string {
	kept := machine.takeover(layout)
	if kept == nil {
		return nil
	}
	if kept.void != nil {
		return []string{fmt.Sprintf(forgotten, kept.void, layout.Resume.Result)}
	}
	if kept.halfway() {
		return []string{fmt.Sprintf(unformatted, kept.New, kept.Old, kept.New)}
	}
	line := going
	if !kept.Failed.IsZero() {
		line = fallen
	}

	return []string{fmt.Sprintf(line, kept.New, layout.Resume.Unit, kept.Old, kept.New)}
}

// takeover gives the replace that did not end.
func (machine *server) takeover(layout *Layout) *takeover {
	if layout.Resume.Result == "" {
		return nil
	}
	said, readErr := fs.ReadFile(machine.files, layout.Resume.Result[1:])
	if !machine.found(readErr) {
		return nil
	}
	kept := &takeover{
		Failed: time.Time{}, void: nil, Beside: nil, Drawn: "", New: "", Old: "", Start: "",
	}
	if kept.void = decode(said, kept); kept.void != nil {
		return kept
	}
	if kept.Beside == nil {
		kept.Beside = make(map[string][]string)
	}
	held, _, unfit := machine.owner(layout, kept.New)
	name := cmp.Or(kept.Start, kept.Drawn)
	if unfit != nil {
		kept.void = unfit
	} else if name == "" || machine.startOf(held) != name {
		kept.void = refuse("%s was formatted since", kept.New)
	}

	return kept
}

func identity(leg *halves.Leg) string {
	drawn := leg.Identity()

	return hex.EncodeToString(drawn[:])
}
