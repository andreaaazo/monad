// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in look.go.
package look

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/rights"
)

const (
	entrants = "came.json"
	heard    = "told"
	unnamed  = "a device that is out since"

	// A day of looks, one a minute: it is counted in looks since a clock may be wrong.
	told = 24 * 60
)

// newcomer is a device that came in lately, went out, or became another.
type newcomer struct {
	// What are the things of it that changed, of one that was there and stays, each with all those
	// who changed it since.
	What map[string]string `json:"what,omitempty"`
	// Is says what it is, of one that does not write the folder.
	Is string `json:"is,omitempty"`
	// By is who let it in, or put it out.
	By string `json:"by,omitempty"`
	// Back is what brings back one that went, or as it was one that changed, when that gives
	// nobody in other hands a key.
	Back string `json:"back,omitempty"`
	// Out is the one other device that did it, when there can be no other.
	Out string `json:"out,omitempty"`
	// From is the state before it came, went or changed first, and Base the one before all that is
	// still told of any device: the names that the keys have there are not of a thief of that day.
	From string `json:"from,omitempty"`
	Base string `json:"base,omitempty"`
	// In says that it is there.
	In bool `json:"in"`
	// Looks are the ones that still say it.
	Looks int `json:"looks"`
}

// news is what a change made of the file of a device.
type news struct {
	last *newcomer
	past *past
	file string
	// The change came after one state, and made the next. The base is the state to trust.
	base, before, next string
}

// hears notes what became of each device since the state that was last told: a look that ended
// before it told loses nothing, as the next begins from there.
func (look *Look) hears(ctx context.Context) error {
	tips, err := look.History.Tips(ctx)
	if err != nil || tips.Shared == "" {
		return err
	}
	content, err := fs.ReadFile(os.DirFS(look.State), heard)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	last := string(content)
	if last == tips.Shared {
		return nil
	}
	isBefore, unread := look.History.Follows(ctx, tips.Shared, last)
	if last != "" && unread == nil && isBefore {
		err = look.came(ctx, last, tips.Shared)
		if err != nil {
			return err
		}
	}

	return place.Write(filepath.Join(look.State, heard), []byte(tips.Shared), readable)
}

// came notes each device that is in by a change and was not before, each that no more is, and
// each of which something changed that others go by, with who said so: a program of the owner
// could do it too, or who stole one of their devices.
func (look *Look) came(ctx context.Context, before, next string) error {
	files, err := look.devicesChanged(ctx, before, next)
	if err != nil || len(files) == 0 {
		return err
	}
	late := look.lately()
	base := look.baseOf(ctx, before, late)
	past, err := look.pastOf(ctx, base, next)
	if err != nil {
		return err
	}
	for _, file := range files {
		name := device.Name(file)
		one, readErr := look.became(ctx, &news{
			base: base, before: before, file: file, last: late[name], next: next, past: past,
		})
		if readErr != nil {
			return readErr
		}
		delete(late, name)
		if one != nil {
			late[name] = one
			one.Base, one.Looks = base, told
		}
	}

	return look.keepsLate(late)
}

// baseOf is the oldest state since which something is still told, or the one before a change.
func (look *Look) baseOf(ctx context.Context, before string, late map[string]*newcomer) string {
	for _, one := range late {
		if one.Base == "" {
			continue
		}
		isOlder, err := look.History.Follows(ctx, before, one.Base)
		if err == nil && isOlder {
			before = one.Base
		}
	}

	return before
}

// became is what there is to say of a device by a change, and what was not said yet, or nothing.
func (look *Look) became(ctx context.Context, news *news) (*newcomer, error) {
	now, err := look.History.Version(ctx, news.next, news.file)
	if err != nil {
		return nil, err
	}
	from, then, err := look.against(ctx, news)
	if err != nil {
		return nil, err
	}
	switch {
	case now == nil:
		return look.gone(ctx, news, from, then)
	case then == nil:
		return news.entered(from, now), nil
	default:
		return news.changed(from, then, now), nil
	}
}

// against is the state that a device is told against, and what its file held there: the one
// before what is still told of it, when it was in all the while, or the one before this change.
func (look *Look) against(ctx context.Context, news *news) (from string, then []byte, err error) {
	if news.last != nil && news.last.From != "" {
		then, err = look.History.Version(ctx, news.last.From, news.file)
		if err == nil {
			return news.last.From, then, nil
		}
	}
	then, err = look.History.Version(ctx, news.before, news.file)

	return news.before, then, err
}

// gone is a device whose file is gone. What the trusted state had comes back as it had it: a
// server or a stick always; a machine, with what was written since on it, unless its key had
// changed, as who did that may have the old one too. What came since that state no line has
// back.
func (look *Look) gone(
	ctx context.Context,
	news *news,
	from string,
	then []byte,
) (*newcomer, error) {
	last, err := look.History.Version(ctx, news.before, news.file)
	if err != nil || last == nil && then == nil {
		return nil, err
	}
	one := &newcomer{
		By: listed(news.past.did(news.file, isThere).by), From: from, Is: kind(last),
	}
	isSame := len(read(news.file, then).Differs(read(news.file, last))) == 0
	if then != nil && (one.Is != "" || isSame) {
		one.Back, err = look.backWith(ctx, news.before, from, device.Name(news.file))
	}

	return one, err
}

// changed is a device with another key, or another place, than in a state, or nothing.
func (news *news) changed(from string, then, now []byte) *newcomer {
	fields := read(news.file, then).Differs(read(news.file, now))
	if len(fields) == 0 {
		return nil
	}
	one := &newcomer{From: from, In: true, Is: kind(now), What: make(map[string]string)}
	sure := make(map[string]bool)
	for _, field := range fields {
		who := news.past.did(news.file, says(field))
		one.What[field] = listed(who.by)
		maps.Copy(sure, who.sure)
	}
	names, itself := slices.Collect(maps.Keys(sure)), device.Name(news.file)
	isSure := len(names) == 1 && names[0] != stranger
	if isSure {
		one.Out = names[0]
	}
	if one.Is != "" || isSure && one.Out != itself {
		one.Back = restores + from + inBoth + " " + notice.Typed(news.file) +
			" && git commit --message 'as it was' -- " + notice.Typed(news.file)
	}

	return one
}

// entered is a device that is there since a state, let in by who wrote its file, and each thing
// that it says: but by itself.
func (news *news) entered(from string, now []byte) *newcomer {
	lets := news.past.did(news.file, isThere).by
	for field, value := range read(news.file, now).Goes() {
		if value != "" {
			maps.Copy(lets, news.past.did(news.file, says(field)).by)
		}
	}
	itself := device.Name(news.file)
	maps.DeleteFunc(lets, func(told string, _ bool) bool {
		return len(lets) > 1 && (told == itself || strings.HasPrefix(told, itself+letIn))
	})

	return &newcomer{By: listed(lets), From: from, In: true, Is: kind(now)}
}

// isThere says whether a file holds a device.
func isThere(one *device.Device) string { return strconv.FormatBool(one != nil) }

// says is what a device says in a field, or nothing.
func says(field string) func(one *device.Device) string {
	return func(one *device.Device) string {
		if one == nil {
			return ""
		}

		return one.Goes()[field]
	}
}

// listed is each of some names, in their order. A line names somebody, or says that it cannot.
func listed(names map[string]bool) string {
	if len(names) == 0 {
		return stranger
	}

	return strings.Join(slices.Sorted(maps.Keys(names)), " and ")
}

// kind is what a device is, of one that does not write the folder.
func kind(content []byte) string {
	if what := device.Kind(content); what != device.Writes {
		return what
	}

	return ""
}

// read is the device of a file. One that does not read says nothing of itself.
func read(file string, content []byte) *device.Device {
	one, err := device.Read(file, content)
	if err != nil {
		return &device.Device{}
	}

	return one
}

// devicesChanged are the files of the other devices that differ between the two states.
func (look *Look) devicesChanged(ctx context.Context, before, next string) ([]string, error) {
	files, err := look.History.Changed(ctx, before, next)
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(files, func(file string) bool {
		return device.Name(file) == "" || device.Name(file) == look.Host
	}), nil
}

// keysOfBoth is the keys of the two states.
func (look *Look) keysOfBoth(
	ctx context.Context,
	next, before string,
) (now, then map[string]string, err error) {
	if now, err = look.keysOf(ctx, next); err != nil {
		return nil, nil, err
	}
	then, err = look.keysOf(ctx, before)

	return now, then, err
}

// lately is each device that came in and is still told. What does not read is nothing.
func (look *Look) lately() map[string]*newcomer {
	late := make(map[string]*newcomer)

	content, err := os.ReadFile(filepath.Join(look.State, entrants))
	if err != nil || json.Unmarshal(content, &late) != nil {
		return make(map[string]*newcomer)
	}

	return late
}

func (look *Look) keepsLate(late map[string]*newcomer) error {
	file := filepath.Join(look.State, entrants)
	if len(late) == 0 {
		err := os.Remove(file)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}

		return err
	}
	content, err := json.Marshal(late)
	if err != nil {
		return err
	}

	return place.Write(file, content, readable)
}

// newcomers says who came in lately, who went, and who became another, once less at each look, and
// no more once it is so no more. One that is as it was is kept unsaid, or its way back would be
// news.
func (look *Look) newcomers(ctx context.Context) ([]notice.Notice, error) {
	late := look.lately()
	if len(late) == 0 {
		return nil, nil
	}

	var said []notice.Notice
	for _, name := range slices.Sorted(maps.Keys(late)) {
		file, one := device.Place(name), late[name]
		isSo := look.isSo(ctx, file, one)
		one.Looks--
		if one.Looks < 0 {
			delete(late, name)
		} else if isSo {
			said = append(said, notice.Notice{
				Files: []string{file}, Kind: notice.Came, Text: one.says(name, look.Host),
			})
		}
	}

	return said, look.keepsLate(late)
}

// isSo says whether the folder is still as the note of a device says. What does not read is said
// on: no fault of one file ends a look.
func (look *Look) isSo(ctx context.Context, file string, late *newcomer) bool {
	content, err := fs.ReadFile(os.DirFS(look.Folder), file)
	isGone := slices.ContainsFunc([]error{fs.ErrNotExist, syscall.EISDIR, syscall.ENOTDIR},
		func(gone error) bool { return errors.Is(err, gone) })
	if len(late.What) == 0 || isGone {
		return isGone != late.In
	}
	then, unread := look.History.Version(ctx, late.From, file)

	return err != nil || unread != nil || len(read(file, then).Differs(read(file, content))) > 0
}

// changes is each thing that changed, by whose word.
func (newcomer *newcomer) changes() string {
	fields := slices.Sorted(maps.Keys(newcomer.What))
	said := make([]string, 0, len(fields))
	for at, field := range fields {
		by := ", by the word of " + newcomer.What[field]
		if at+1 < len(fields) && newcomer.What[fields[at+1]] == newcomer.What[field] {
			by = ""
		}
		said = append(said, field+by)
	}

	return strings.Join(said, ", ")
}

// cure is what to do about a change that the owner does not mean. It names one to put out only when
// there can be no other: else each line would be one that a thief could turn on an honest one.
func (newcomer *newcomer) cure(host string) string {
	const out = "sudo monad-folder put-out "

	back := "type in the folder: " + newcomer.Back
	if newcomer.Out == host {
		return "a program did it here: " + back
	}
	does := "one of your devices is in other hands, or a program there did it: put that one " +
		"out, by " + out + "and its name"
	if newcomer.Out != "" {
		does = newcomer.Out + " is in other hands, or a program there did it: type: " + out +
			notice.Typed(newcomer.Out)
	}
	if newcomer.Back == "" {
		return does
	}

	return does + ". Then " + back
}

// says is what the owner reads of it. What they may type stands at the end.
func (newcomer *newcomer) says(name, host string) string {
	who, means := name, ". If you do not mean it, "
	if newcomer.Is != "" {
		who += ", " + newcomer.Is + ","
	}
	out := "type: sudo monad-folder put-out " + notice.Typed(name)
	switch {
	case len(newcomer.What) > 0:
		return "Of " + who + " this changed: " + newcomer.changes() + ". The others meet it, or " +
			"seal for it, by that" + means + newcomer.cure(host)
	case newcomer.In:
		return who + " came into your folder, let in by " + newcomer.By + means + out
	case newcomer.Back == "":
		return who + " went out of your folder, put out by " + newcomer.By + ". It came, or got " +
			"its key, in the last day, so no line has it back: if you do not mean it, let it in " +
			"again"
	case newcomer.Is != "":
		return who + " went out of your folder, put out by " + newcomer.By + ": nothing is left " +
			"on it any more" + means + "type in the folder: " + newcomer.Back
	default:
		return who + " went out of your folder, put out by " + newcomer.By + means + "do \"If It " +
			"Was Not Lost\" of installer/README.md, which begins with this, in the folder: " +
			newcomer.Back
	}
}

// keysOf is the key of each device of a state, as a signature names it.
func (look *Look) keysOf(ctx context.Context, state string) (map[string]string, error) {
	files, err := look.History.Files(ctx, state)
	if err != nil {
		return nil, err
	}
	keys := make(map[string]string)
	for _, file := range files {
		name := device.Name(file)
		if name == "" {
			continue
		}
		content, contentErr := look.History.Content(ctx, state, file)
		if contentErr != nil {
			return nil, contentErr
		}
		if one, readErr := device.Read(file, content); readErr == nil {
			keys[name] = rights.Fingerprint(one.Signs)
		}
	}

	return keys, nil
}

// whose is the device of a key, by the first of the states that has it.
func whose(key string, states ...map[string]string) string {
	for _, state := range states {
		for _, name := range slices.Sorted(maps.Keys(state)) {
			if key != "" && state[name] == key {
				return name
			}
		}
	}

	return unnamed
}
