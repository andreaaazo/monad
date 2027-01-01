// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in look.go.
package look

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
)

const orElse = " or "

// arriving is a machine that comes to a history, and which version of each of its files
// stays: its own of itself, and of what the history never had. A version that the history
// once held is an older copy, and undoes nothing.
type arriving struct {
	ever map[string]map[string]bool
	host string
}

// brings says whether a version comes in.
func (arriving *arriving) brings(file, object string) bool {
	return file == device.Place(arriving.host) || arriving.ever[file] == nil ||
		arriving.itself(file) && !arriving.ever[file][object]
}

// itself says whether a file is what makes this machine.
func (arriving *arriving) itself(file string) bool {
	return strings.HasPrefix(file, "hosts/"+arriving.host+"/")
}

// loses says whose version gives way though nobody has it: the one that the machine held,
// or the one of the history over which its own comes. A file that a program writes about the
// machine is of today: the older one is no loss.
func (arriving *arriving) loses(file, object, held, there string) string {
	switch {
	case !arriving.brings(file, object) && !arriving.ever[file][object]:
		return held
	case arriving.itself(file) && !arriving.ever[file][object] && arriving.ever[file] != nil &&
		strings.HasSuffix(file, ".nix"):
		return there
	default:
		return ""
	}
}

// aside keeps for the owner the version of each file that gives way.
func (look *Look) aside(ctx context.Context, from map[string]string) error {
	for _, file := range slices.Sorted(maps.Keys(from)) {
		content, err := look.History.Content(ctx, from[file], file)
		if err == nil && len(content) > 0 {
			_, err = look.History.Keep(ctx, history.Aside, file, content)
		}
		if err != nil {
			return err
		}
	}

	return nil
}

// awaited is each other device that a folder with no history names, and that has one to give: a
// server and a stick sign nothing. One that does not read may have it.
func (look *Look) awaited(ctx context.Context, change *change) ([]string, error) {
	if change.tips.Shared != "" {
		return nil, nil
	}

	return look.signers(ctx, change.here)
}

// meets is the first state of a machine that comes to a history: all of it, with what the
// machine brings. What the folder held is a parent, after the commits by hand of its owner.
func (look *Look) meets(ctx context.Context, now *change, pick string) (*gift, error) {
	ever, err := look.History.Ever(ctx, pick)
	if err != nil {
		return nil, err
	}
	comes := &arriving{ever: ever, host: look.Host}
	lost := make(map[string]string)
	tree, err := look.History.Over(ctx, pick, now.here, func(file string) bool {
		return file == device.Place(look.Host)
	}, func(file, object string) bool {
		if of := comes.loses(file, object, now.here, pick); of != "" {
			lost[file] = of
		}

		return comes.brings(file, object)
	})
	if err != nil {
		return nil, err
	}

	return &gift{state: tree, signs: func(ctx context.Context) (string, error) {
		held, madeErr := look.History.Make(ctx, now.tips, now.here, "what "+look.Host+" held")
		if madeErr == nil {
			_, madeErr = look.History.First(ctx, held)
			madeErr = errors.Join(madeErr, look.aside(ctx, lost))
		}
		if madeErr != nil {
			return "", madeErr
		}

		return look.History.Record(ctx, tree, look.Host+" comes in", pick, held)
	}}, nil
}

// others is each other device whose file is there.
func (look *Look) others(files []string) []string {
	var names []string
	for _, file := range files {
		if name := device.Name(file); name != "" && name != look.Host {
			names = append(names, name)
		}
	}

	return names
}

// signers is the others but the sticks: one only opens copies, so it never comes, and signs
// nothing.
func (look *Look) signers(ctx context.Context, state string) ([]string, error) {
	files, err := look.History.Files(ctx, state)
	if err != nil {
		return nil, err
	}

	var names []string
	for _, name := range look.others(files) {
		file := device.Place(name)
		content, readErr := look.History.Content(ctx, state, file)
		if readErr != nil {
			return nil, readErr
		}
		if one, unread := device.Read(file, content); unread != nil || one.Signs != "" {
			names = append(names, name)
		}
	}

	return names, nil
}

// alone waits for the first visit of one of the names, when there is one: a folder that comes
// from another device has a history there, and one of its own would meet it nowhere.
func alone(names []string) []notice.Notice {
	if len(names) == 0 {
		return nil
	}

	return []notice.Notice{{
		Kind: notice.Waits, Text: "The folder waits for the first visit of " +
			strings.Join(names, orElse) + ", and gives nothing before. If one is gone for good, " +
			"type: sudo monad-folder put-out <name>",
	}}
}

// strangers asks of the devices of a folder that this machine comes to, and of which nobody
// here knows who let them in: a thief makes up a key in no time.
func strangers(taking *taking, names []string) error {
	if len(names) == 0 {
		return nil
	}

	return &stayError{notice: notice.Notice{
		Kind: notice.Stranger,
		Text: "Nothing is taken from " + taking.from + " yet, as nobody here knows who let its " +
			"devices in: " + strings.Join(names, "; ") + ". If one is not yours, put it out " +
			"there first. If all are, type in the folder: git update-ref " +
			history.Beginning + " " + taking.tip,
	}}
}
