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
	"strings"
	"syscall"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/rights"
)

const (
	entrants = "came.json"
	unnamed  = "a device that is out since"

	// A day of looks, one a minute: it is counted in looks since a clock may be wrong.
	told = 24 * 60
)

// newcomer is a device that came in lately, went out, or became another.
type newcomer struct {
	// What are the things of it that changed, of one that was there and stays, each with who wrote
	// it
	// so.
	What map[string]string `json:"what,omitempty"`
	// Is says what it is, of one that does not write the folder.
	Is string `json:"is,omitempty"`
	// By is who let it in, or put it out.
	By string `json:"by,omitempty"`
	// Back is what brings back one that went, or as it was one that changed.
	Back string `json:"back,omitempty"`
	// From is the state before it came, or before the first of its changes.
	From string `json:"from,omitempty"`
	// In says that it is there.
	In bool `json:"in"`
	// Looks are the ones that still say it.
	Looks int `json:"looks"`
}

// news is what a change made of the file of a device.
type news struct {
	names func(key string) string
	last  *newcomer
	file  string
	// The change came after one state, and made the next.
	before, next string
}

// version is what a change wrote in the file of a device.
type version struct {
	device *device.Device
	change string
}

// came notes each device that is in by a change and was not before, each that no more is, and
// each of which something changed that others go by, with who said so: a program of the owner
// could do it too, or who stole one of their devices.
func (look *Look) came(ctx context.Context, before, next string) error {
	if before == "" {
		return nil
	}
	files, err := look.devicesChanged(ctx, before, next)
	if err != nil || len(files) == 0 {
		return err
	}
	now, then, err := look.keysOfBoth(ctx, next, before)
	if err != nil {
		return err
	}
	late := look.lately()
	for _, file := range files {
		name := device.Name(file)
		one, readErr := look.became(ctx, &news{
			before: before, file: file, last: late[name], next: next,
			names: func(key string) string { return whose(key, now, then) },
		})
		if readErr != nil {
			return readErr
		}
		delete(late, name)
		if one != nil {
			late[name] = one
		}
	}

	return look.keepsLate(late)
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
		return look.entered(ctx, news, from, now)
	default:
		return look.changed(ctx, news, from, then, now)
	}
}

// against is the state that a device is told against, and what its file held there: the one before
// what
// is still told of it, when it was in all the while, or the one before this change.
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

// gone is a device whose file is gone. It comes back with the keys of before what is still told,
// and
// with its machine as it last was.
func (look *Look) gone(
	ctx context.Context,
	news *news,
	from string,
	then []byte,
) (*newcomer, error) {
	var err error
	if then == nil {
		from = news.before
		if then, err = look.History.Version(ctx, from, news.file); then == nil {
			return nil, err
		}
	}
	one := &newcomer{Is: kind(then), Looks: told}
	one.Back, err = look.backWith(ctx, news.before, from, device.Name(news.file))
	if err != nil {
		return nil, err
	}
	change, err := look.lost(ctx, news.file, news.next, "^"+news.before)
	if err != nil {
		return nil, err
	}
	_, quotes, err := look.versions(ctx, news, news.before)
	if err != nil {
		return nil, err
	}
	one.By, err = look.word(ctx, change, quotes, news.names)

	return one, err
}

// entered is a device that is there since a state, let in by who first wrote what it still is.
func (look *Look) entered(
	ctx context.Context,
	news *news,
	from string,
	now []byte,
) (*newcomer, error) {
	one := &newcomer{From: from, In: true, Is: kind(now), Looks: told}
	writes, err := look.author(ctx, news, from)
	if err != nil {
		return nil, err
	}
	held := read(news.file, now)
	one.By, err = writes(func(was *device.Device) bool { return len(was.Differs(held)) == 0 })

	return one, err
}

// changed is a device with another key, or another place, than in a state, or nothing.
func (look *Look) changed(
	ctx context.Context,
	news *news,
	from string,
	then, now []byte,
) (*newcomer, error) {
	held := read(news.file, now)
	fields := read(news.file, then).Differs(held)
	if len(fields) == 0 {
		return nil, nil //nolint:nilnil // Nothing of it that others go by changed.
	}
	one := &newcomer{
		From: from, In: true, Is: kind(now), Looks: told, What: make(map[string]string),
		Back: restores + from + inBoth + " " + notice.Typed(news.file) +
			" && git commit --message 'as it was' -- " + notice.Typed(news.file),
	}
	writes, err := look.author(ctx, news, from)
	if err != nil {
		return nil, err
	}
	for _, field := range fields {
		one.What[field], err = writes(func(was *device.Device) bool {
			return !slices.Contains(was.Differs(held), field)
		})
		if err != nil {
			return nil, err
		}
	}

	return one, nil
}

// author finds who made the file of a device what it still is, in some way: the first of its last
// changes, one after the other, that all had it so.
func (look *Look) author(
	ctx context.Context,
	news *news,
	from string,
) (by func(isSo func(was *device.Device) bool) (string, error), err error) {
	versions, quotes, err := look.versions(ctx, news, from)
	if err != nil {
		return nil, err
	}
	early, err := look.keysOf(ctx, from)
	names := func(key string) string {
		if name := whose(key, early); name != unnamed {
			return name
		}

		return news.names(key)
	}

	return func(isSo func(was *device.Device) bool) (string, error) {
		change := ""
		for _, one := range slices.Backward(versions) {
			if !isSo(one.device) {
				break
			}
			change = one.change
		}

		return look.word(ctx, change, quotes, names)
	}, err
}

// versions is what each change since a state wrote in the file of a device, the oldest first.
func (look *Look) versions(
	ctx context.Context,
	news *news,
	from string,
) ([]*version, history.Quotes, error) {
	walk, err := look.History.Walk(ctx, news.next, "^"+from)
	if err != nil {
		return nil, nil, err
	}
	written, quotes, err := look.History.Written(ctx, device.Folder, news.next, "^"+from)
	if err != nil {
		return nil, nil, err
	}
	var (
		changes []string
		objects []string
	)
	for _, line := range walk {
		if object := written[line[0]][news.file]; object != "" {
			changes, objects = append(changes, line[0]), append(objects, object)
		}
	}
	contents, err := look.History.Blobs(ctx, objects)
	if err != nil {
		return nil, nil, err
	}
	versions := make([]*version, len(changes))
	for at, change := range changes {
		versions[at] = &version{change: change, device: read(news.file, contents[objects[at]])}
	}

	return versions, quotes, nil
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

// word is whose word a change is: of who signed it, or of whom it quotes. Who signed it may
// have made that up, but this machine.
func (look *Look) word(
	ctx context.Context,
	change string,
	quotes history.Quotes,
	names func(key string) string,
) (string, error) {
	signs, err := look.History.Signs(ctx, []string{change})
	signer, quote := signs[change], quotes[change]
	switch {
	case quote.Key == "":
		return names(signer), err
	case signer == rights.Fingerprint(look.Own.Signs):
		return names(quote.Key), err
	default:
		return names(quote.Key) + " (as " + names(signer) + " says)", err
	}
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
		if one.Looks < 0 || !isSo && len(one.What) == 0 {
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
// on:
// no fault of one file ends a look.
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

// cure is what to do about a change that the owner does not mean. A machine with another key by its
// own word, or by one that nobody knows, gets its old one back from nobody: who has it may have
// that too.
func (newcomer *newcomer) cure(name, host, out string) string {
	authors := slices.Compact(slices.Sorted(maps.Values(newcomer.What)))
	does := "one of them is in other hands, or a program there did it: put that one out, then type"
	switch {
	case newcomer.Is == "" && slices.ContainsFunc(authors, func(author string) bool {
		return author == name || author == unnamed
	}):
		return name + " is in other hands: " + out
	case slices.Equal(authors, []string{host}):
		does = "a program did it here: type"
	case len(authors) == 1:
		does = authors[0] + " is in other hands, or a program there did it: put it out, then type"
	default:
	}

	return does + " in the folder: " + newcomer.Back
}

// says is what the owner of this machine reads of it. What they may type stands at the end.
func (newcomer *newcomer) says(name, host string) string {
	who, means := name, ". If you do not mean it, "
	if newcomer.Is != "" {
		who += ", " + newcomer.Is + ","
	}
	out := "type: sudo monad-folder put-out " + notice.Typed(name)
	switch {
	case len(newcomer.What) > 0:
		return "Of " + who + " this changed: " + newcomer.changes() + ". The others meet it, or " +
			"seal for it, by that" + means + newcomer.cure(name, host, out)
	case newcomer.In:
		return who + " came into your folder, let in by " + newcomer.By + means + out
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
