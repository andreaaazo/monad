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
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

// shuts notes who is out by what another device gave, while a commit by hand waits: nothing of that
// comes into the folder before it, but from now on this machine gives those nothing. So no name
// and no commit of the owner is touched, and the put-out comes its usual way after. What was read
// is remembered once it is all worked out, or a fault would pass for nobody at each later look: so
// does a check of who signed it that was stopped, which looks like a signature that is not good.
func (look *Look) shuts(ctx context.Context, tips *history.Tips, taking *taking) error {
	over := taking.tip + " " + tips.Shared
	if look.shut.Heard[taking.from] == over {
		return nil
	}
	signs, err := look.History.Signs(ctx, []string{taking.tip})
	if err != nil || signs[taking.tip] == "" {
		return err
	}
	here, err := look.History.Here(ctx)
	if err != nil {
		return err
	}
	if taking.now, err = look.compare(ctx, tips, here); err != nil {
		return err
	}
	word, err := look.words(ctx, taking)
	if err != nil {
		return wrong(ctx, taking.from, err)
	}
	state := tips.Shared
	if word != nil {
		state = word.state
	}
	outs, err := look.believed(ctx, taking, state)
	if err != nil {
		return err
	}
	look.shut.Forgets(taking.says)
	look.lists(taking.from, outs)
	look.shut.Heard[taking.from] = over

	return nil
}

// parted is why something does not come, or none, once it is noted who is out by it all the same:
// by what waits, as while nothing can be judged here, and by another key for a device whose file
// was written here too. Until the owner chooses, the old key may be the one of a stolen machine.
// Before the first meeting nobody is known.
func (look *Look) parted(ctx context.Context, taking *taking, gift *gift, why error) error {
	state := taking.now.tips.Shared
	if state == "" {
		return why
	}
	if gift != nil && why != nil {
		state = gift.state
	}
	outs, err := look.believed(ctx, taking, state)
	if err != nil {
		return err
	}
	look.lists(taking.from, outs)

	return why
}

// believed is who is out by a word that waits: who is not in a state that it makes, and who has
// another key in it, though that file does not come.
func (look *Look) believed(
	ctx context.Context,
	taking *taking,
	state string,
) (map[string]*place.Out, error) {
	shared := taking.now.tips.Shared
	outs, err := look.absent(ctx, shared, state)
	if err != nil || len(taking.apart) == 0 {
		return outs, err
	}
	theirs, err := look.absent(ctx, shared, taking.tip)
	if err != nil {
		return nil, err
	}
	maps.DeleteFunc(theirs, func(name string, _ *place.Out) bool {
		return !slices.Contains(taking.apart, device.Place(name))
	})
	maps.Copy(outs, theirs)

	return outs, nil
}

// lists adds who is out by the word of a device.
func (look *Look) lists(by string, outs map[string]*place.Out) {
	for name, out := range outs {
		out.By = []string{by}
		if known := look.shut.Outs[name]; known != nil {
			out.Anew = out.Anew && known.Anew
			out.By = append(out.By, known.By...)
		}
		slices.Sort(out.By)
		out.By = slices.Compact(out.By)
		look.shut.Outs[name] = out
	}
}

// absent is each other device of a state that is not in the next, or has another key there.
func (look *Look) absent(
	ctx context.Context,
	state, next string,
) (map[string]*place.Out, error) {
	absent := make(map[string]*place.Out)
	if state == next {
		return absent, nil
	}
	files, err := look.History.Files(ctx, state)
	if err != nil {
		return nil, err
	}
	for _, file := range files {
		out, readErr := look.misses(ctx, state, next, file)
		if readErr != nil {
			return nil, readErr
		}
		if out != nil {
			absent[device.Name(file)] = out
		}
	}

	return absent, nil
}

// misses is the device of a file that the next state has not, by its key, or none. One that a newer
// monadOS wrote is none, here or there. A server neither: it gets only what it cannot open.
func (look *Look) misses(ctx context.Context, state, next, file string) (*place.Out, error) {
	if device.Name(file) == "" {
		return nil, nil //nolint:nilnil // It is no device.
	}
	content, readErr := look.History.Content(ctx, state, file)
	left, leftErr := look.History.Content(ctx, next, file)
	key, other := keyOf(file, content), keyOf(file, left)
	if key == "" || key == other || left != nil && other == "" {
		return nil, errors.Join(readErr, leftErr)
	}

	return &place.Out{Anew: left != nil, Key: key}, errors.Join(readErr, leftErr)
}

// keyOf is the key of a device, by its file.
func keyOf(file string, content []byte) string {
	one, err := device.Read(file, content)
	if err != nil {
		return ""
	}

	return one.Key()
}

// closes keeps who gets nothing from here, and says it. Whose word is a lie, as the one of a stolen
// machine, only the owner knows: each is believed in this alone, as it ends with the commit, and
// this machine goes on hearing them all. A look that did not come to the others knows nothing new.
func (look *Look) closes(ctx context.Context) ([]notice.Notice, error) {
	until := ""
	if len(look.shut.Outs) > 0 {
		var err error
		if until, err = look.outlive(ctx); err != nil {
			return nil, err
		}
	}
	said := make([]notice.Notice, 0, 1+len(look.shut.Outs))
	if look.unread != nil {
		said = append(said, notice.Notice{
			Kind: notice.Failed,
			Text: "This machine could not read who was put out elsewhere, so until now it gave " +
				"the folder to nobody. It works that out again once a look hears the others: if " +
				"this line stays, another one says what stops the look.",
		})
	}
	for _, name := range slices.Sorted(maps.Keys(look.shut.Outs)) {
		said = append(said, shutting(name, until, look.shut.Outs[name]))
	}
	if !look.isThrough {
		return said, nil
	}

	return said, look.shut.Keep(look.State)
}

// outlive drops what those say who went out of the folder since, and is what the owner has to know
// of who gets nothing until they are out. While a commit by hand waits nothing comes of anybody;
// with none, what such a device writes does.
func (look *Look) outlive(ctx context.Context) (until string, err error) {
	tips, err := look.History.Tips(ctx)
	if err != nil {
		return "", err
	}
	files, err := look.History.Files(ctx, tips.Shared)
	if err != nil {
		return "", err
	}
	look.shut.Forgets(func(by string) bool {
		return !slices.Contains(files, device.Place(by))
	})
	if tips.Own == tips.Shared {
		until = "Until then what it writes may still come in: type no nh os switch before. "
	}

	return until, nil
}

// shutting is the line of a device that gets nothing.
func shutting(name, until string, out *place.Out) notice.Notice {
	who := strings.Join(out.By, ", ")
	text := who + " put " + name + " out of your folder, so this machine gives it nothing more. " +
		"It leaves the folder here once that change comes in. " + until + "If " + name +
		" is yours, put out the one that is not"
	if out.Anew {
		text = who + " gave " + name + " another key, so this machine gives nothing more to the " +
			"one with the key of before. That leaves the folder here once that change comes in. " +
			until + "If you did not install " + name + " again, put out the one that is not yours"
	}

	return notice.Notice{
		Files: []string{device.Place(name)}, Kind: notice.Waits,
		Text: text + ": type sudo monad-folder put-out, and its name.",
	}
}

// shutsOf is who got nothing until now, and why that does not read: then it is nobody, and the
// words of the others say it again.
func shutsOf(state string) (shut *place.Shut, unread error) {
	shut, unread = place.Shuts(state)
	if unread != nil {
		return place.NewShut(), unread
	}

	return shut, nil
}
