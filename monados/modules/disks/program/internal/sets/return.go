// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step has one function, and each error names its command.
package sets

import (
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/halves"
)

const (
	answers   = 15 * time.Second
	badBlocks = "bad_blocks"
	idler     = "spare"
	placing   = "Device Role"
)

var (
	errNoWhole   = errors.New("no disk in use is a whole copy of its array")
	errSilent    = fmt.Errorf("it gave no answer in %v", answers)
	errStayed    = errors.New("a disk stays out for a failure, which is named above")
	errUnproven  = errors.New("no disk in use shows that it holds nothing of its own")
	errUnwritten = errors.New("it has blocks that it could not write, which this one may hold")
)

type returning struct {
	*Host

	machine *server
	heard   map[string]*witness
}

type witness struct {
	leg     *halves.Leg
	failure error
}

// ReturnDisks adds again each spare that the start left out of its array, when a disk in use
// shows that it holds nothing of its own: md copies all of it when it takes a place. Any other
// disk that is out stays as it is.
func (host *Host) ReturnDisks(ctx context.Context, layout *Layout) error {
	run := &returning{
		Host: host, machine: look(host.Files, host.Namer), heard: make(map[string]*witness),
	}
	var stayed error
	for place := range layout.Disks {
		for _, each := range layout.parts(&layout.Disks[place]) {
			if !run.machine.stray(each) || !run.machine.runs(each.array) {
				continue
			}
			if failure := run.back(ctx, each); failure != nil {
				run.Say(failure)
				stayed = errStayed
			}
		}
	}

	return errors.Join(stayed, run.machine.failure)
}

func (run *returning) back(ctx context.Context, held *part) error {
	said, readErr := run.superblock(ctx, held.Name)
	if readErr == nil && said[placing] != idler {
		run.Say(held.Name, ", of ", held.array, ": ", halves.ErrApart)

		return nil
	}
	var doubt error
	if readErr == nil {
		doubt, readErr = run.judge(ctx, held)
	}
	stays := held.Name + " stays out of " + held.array + ", as it is: "
	switch {
	case readErr != nil:
		return fmt.Errorf("%s%w", stays, readErr)
	case doubt == nil:
		return run.add(ctx, run.machine, held)
	case errors.Is(doubt, errUnproven):
		run.Say(stays, doubt, ". Only when the server lacks nothing that you wrote, bring it "+
			"back, which writes over all of it: ", run.command(held))
	default:
		run.Say(stays, doubt)
	}

	return nil
}

func (run *returning) command(held *part) string {
	line := "sudo mdadm /dev/" + held.array + " --add-spare " + mapped + held.Name
	if held.slower {
		line += " && echo writemostly | sudo tee /" +
			path.Join(run.machine.entry(held.array, held.Name), role)
	}

	return line
}

func (run *returning) hear(ctx context.Context, name string) *witness {
	if run.heard[name] == nil {
		leg, readErr := run.leg(ctx, name)
		run.heard[name] = &witness{leg: leg, failure: readErr}
	}

	return run.heard[name]
}

func (run *returning) judge(ctx context.Context, held *part) (doubt, failure error) {
	left, readErr := run.leg(ctx, held.Name)
	if readErr != nil {
		return nil, readErr
	}
	inside, doubt, failure := run.witnesses(ctx, held)
	_, reason := halves.Return(left, inside)
	switch {
	case reason == nil:
		if failure != nil {
			run.Say(failure)
		}

		return nil, nil
	case failure != nil:
		return nil, failure
	case doubt != nil:
		return doubt, nil
	case errors.Is(reason, halves.ErrApart):
		return errUnproven, nil
	default:
		return errNoWhole, nil
	}
}

func (run *returning) leg(ctx context.Context, name string) (*halves.Leg, error) {
	content, readErr := run.answer(ctx, "dd", "if="+mapped+name, "bs=4096", "skip=1", "count=1",
		"iflag=direct", "status=none")
	if readErr != nil {
		return nil, readErr
	}

	return halves.Read([]byte(content))
}

func (run *returning) witnesses(
	ctx context.Context, held *part,
) (inside []*halves.Leg, doubt, failure error) {
	for _, peer := range slices.Concat(held.peers, held.spares) {
		entry := run.machine.entry(held.array, peer.Name)
		if !strings.Contains(run.machine.value(entry, role), inSync) {
			continue
		}
		said := run.hear(ctx, peer.Name)
		switch {
		case !strings.Contains(run.machine.value(entry, role), inSync):
		case said.failure != nil:
			failure = errors.Join(failure, used(peer.Name, said.failure))
		case run.machine.value(entry, badBlocks) != "":
			doubt = used(peer.Name, errUnwritten)
		default:
			inside = append(inside, said.leg)
		}
	}

	return inside, doubt, failure
}

func (host *Host) superblock(ctx context.Context, name string) (map[string]string, error) {
	printed, readErr := host.answer(ctx, mdadm, "--examine", mapped+name)
	said := make(map[string]string)
	for line := range strings.Lines(printed) {
		key, value, _ := strings.Cut(line, " : ")
		said[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}

	return said, readErr
}

func (host *Host) answer(ctx context.Context, words ...string) (string, error) {
	var printed string
	given := make(chan error, 1)
	go func() {
		text, readErr := host.Read(ctx, "", words...)
		printed = text
		given <- readErr
	}()
	select {
	case readErr := <-given:
		return printed, readErr
	case <-time.After(answers):
		return "", errSilent
	}
}

func (machine *server) runs(array string) bool {
	return machine.value(path.Join(arrays, array, "md"), degraded) != ""
}

func used(name string, reason error) error {
	return fmt.Errorf("%s, in use: %w", name, reason)
}
