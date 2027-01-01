// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package look is what the unit of the folder does each minute: it gives the others
// what changed here, once it is ready, or says what it waits for.
//
//nolint:cyclop,gosec,maintidx,wrapcheck // Each part says what it did.
package look

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/question"
)

const (
	folders  = 0o755
	notices  = "notices.json"
	readable = 0o644
	shown    = 3
)

// change is what the folder holds beyond the last state that the others are given.
type change struct {
	tips  *history.Tips
	here  string
	files []string
}

// Look is one look at the folder.
type Look struct {
	// Answer is what the owner chose since the last look, and asked what this one asks.
	answer *question.Answer
	asked  *question.Question
	// Outcome is what came of the answer.
	outcome *question.Outcome
	// Shut is who another device put out, while a commit by hand waits.
	shut *place.Shut
	// Unread is why the list of those did not read, and so nobody got anything until this look.
	unread error
	// Step is told before each step of an arrival. Only a test sets it.
	Step func() error
	// History is the one of the folder.
	History *history.History
	// Judge evaluates it.
	Judge Judge
	// Folder is the one of the owner.
	Folder string
	// State is where the program keeps what it saw and has to say.
	State string
	// Run is where it notes what it is doing: a start of the machine empties it.
	Run string
	// Host is this machine.
	Host string
	// Own is what the folder says of this device.
	Own device.Device
	// Others is what there is to say of the other devices.
	Others []notice.Notice
	// Limits is how much of the changes of others a look takes on.
	Limits Limits
	// IsThrough says that this look came to what the others gave.
	isThrough bool
}

// withPast is what is said of a file that is too large only with what was there before.
const withPast = ", with what it held before"

func (change *change) subject() string { return few(change.files) }

// Once looks, and writes what the owner has to know, and what they have to choose.
func (look *Look) Once(ctx context.Context) error {
	answer, err := question.Given(look.State)
	if err != nil {
		return err
	}
	look.answer, look.asked, look.outcome, look.isThrough = answer, nil, nil, false
	look.shut, look.unread = shutsOf(look.State)
	if _, unheard := os.Stat(filepath.Join(look.State, heard)); errors.Is(unheard, fs.ErrNotExist) {
		err = look.hears(ctx)
		if err != nil {
			return err
		}
	}
	said, err := look.decide(ctx)
	if err != nil {
		return err
	}
	open, err := look.concludes()
	if err != nil {
		return err
	}
	shuts, err := look.closes(ctx)
	if err != nil {
		return err
	}
	err = look.hears(ctx)
	if err != nil {
		return err
	}
	late, err := look.newcomers(ctx)
	if err != nil {
		return err
	}
	aside, files, err := look.History.Kept(ctx)
	if err != nil {
		return err
	}

	return notice.Write(filepath.Join(look.State, notices),
		slices.Concat(said, open, shuts, kept(aside, files), late, look.Others))
}

func (look *Look) compare(
	ctx context.Context,
	tips *history.Tips,
	here string,
) (*change, error) {
	var (
		files []string
		err   error
	)
	if tips.Shared == "" {
		files, err = look.History.Files(ctx, here)
	} else {
		files, err = look.History.Changed(ctx, tips.Shared, here)
	}

	return &change{files: files, here: here, tips: tips}, err
}

func (look *Look) decide(ctx context.Context) ([]notice.Notice, error) {
	branch, err := look.History.On(ctx)
	if err != nil {
		return nil, err
	}
	midway, err := look.History.Midway()
	if err != nil {
		return nil, err
	}
	if midway || branch != history.Branch {
		return aside(branch, midway), nil
	}
	tips, err := look.History.Tips(ctx)
	if err != nil {
		return nil, err
	}
	if failed := errors.Join(look.end(ctx, tips), look.present()); failed != nil {
		return nil, failed
	}
	held, err := look.keys(ctx)
	if err != nil || len(held) > 0 {
		return held, err
	}

	return look.whole(ctx, tips)
}

// end gives the folder back whole after a cut: a lock, and an arrival. An edit on the lines
// of what was arriving stops that one: this look takes it up again.
func (look *Look) end(ctx context.Context, tips *history.Tips) error {
	err := look.heal(ctx, tips)
	if err != nil {
		return err
	}
	err = look.arrival().End(ctx)
	if _, isClash := errors.AsType[*history.ClashError](err); err != nil && !isClash {
		return err
	}
	now, err := look.History.Tips(ctx)
	if err == nil {
		*tips = *now
	}

	return err
}

// gives signs the state of the folder for the others, or says what it waits for. A commit
// that the owner typed meanwhile is for the next look to judge.
func (look *Look) gives(ctx context.Context, change *change) ([]notice.Notice, error) {
	waits, err := look.ready(ctx, change)
	if err != nil || len(waits) > 0 {
		return waits, err
	}
	_, err = look.History.Sign(ctx, change.tips, change.here, change.subject())
	if err == nil {
		return nil, nil
	}
	if now, readErr := look.History.Tips(ctx); readErr == nil && *now != *change.tips {
		return nil, nil
	}

	return nil, err
}

// heal gives back the lock that a power cut left empty: Nix writes it in place.
func (look *Look) heal(ctx context.Context, tips *history.Tips) error {
	file := filepath.Join(look.Folder, history.Lock)
	state, err := os.Stat(file)
	if err != nil || state.Size() > 0 {
		return nil //nolint:nilerr // Without a lock, the evaluation says it.
	}
	if tips.Shared == "" {
		return nil
	}
	content, err := look.History.Content(ctx, tips.Shared, history.Lock)
	if err != nil || len(content) == 0 {
		return err
	}

	return place.Write(file, content, readable)
}

// heavy says which commit by hand no other device would take, and how to have the files without it.
func (look *Look) heavy(ctx context.Context, tips *history.Tips) ([]notice.Notice, error) {
	change, why, err := look.History.Heavy(ctx, tips)
	if err != nil || change == "" {
		return nil, err
	}

	return []notice.Notice{{
		Kind: notice.Refused, Text: "Nothing leaves the folder: of your commits by hand, " +
			change[:brief] + " would stay with each of your devices for good, and " +
			why.Error() + ". To have your files as they are, and none of those commits, type in " +
			"the folder: " + takesBack(tips),
	}}, nil
}

// outgrown says that no copy of the folder can be made any more, and what ends that.
func (look *Look) outgrown(ctx context.Context) ([]notice.Notice, error) {
	isPast, err := look.History.IsPast(ctx)
	if err != nil || !isPast {
		return nil, err
	}

	return []notice.Notice{{
		Kind: notice.Refused,
		Text: "The folder holds more than 256 MiB with what it held before, so no server and no " +
			"new PC takes it. Your PCs keep alike, and a large file stays where it is. A file " +
			"that is deleted stays in the history: only one begun again on all of your PCs is " +
			"small, and no command does that yet",
	}}, nil
}

// present writes the file of this device, unless it is there with these keys.
func (look *Look) present() error {
	file := filepath.Join(look.Folder, device.Place(look.Host))

	content, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("the file of this device: %w", err)
	}
	own, err := device.Read(device.Place(look.Host), content)
	if errors.Is(err, device.ErrVersion) || err == nil && own.Same(&look.Own) {
		return err
	}
	content, err = look.Own.Content()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(file), folders); err != nil {
		return fmt.Errorf("the folder of the devices: %w", err)
	}

	return place.Write(file, content, readable)
}

// ready says why the change stays here, or nothing: whether the owner means it, then
// whether the machines evaluate and this one keeps what the folder makes of it.
func (look *Look) ready(ctx context.Context, change *change) ([]notice.Notice, error) {
	seen, err := look.remember()
	if err != nil {
		return nil, err
	}
	asked, err := look.asks(ctx, change)
	if err != nil || len(asked) > 0 {
		return asked, err
	}

	return look.waits(ctx, seen, change)
}

// brief is how much of the name of a change a person reads.
const brief = 12

// trades gives the others what is ready here, unless the folder waits for one of the names,
// then takes what they gave.
func (look *Look) trades(
	ctx context.Context,
	change *change,
	names []string,
) ([]notice.Notice, error) {
	var (
		err   error
		waits []notice.Notice
	)
	same := len(change.files) == 0 && change.tips.Own == change.tips.Shared
	switch {
	case len(names) > 0:
		waits, err = look.asks(ctx, change)
	case !same:
		waits, err = look.gives(ctx, change)
	default:
	}
	if err != nil || len(names) > 0 && len(waits) > 0 {
		return waits, err
	}
	said, came, err := look.brings(ctx, waits)
	if err != nil {
		return nil, err
	}
	if len(said) > 0 || !same && !came && len(names) == 0 {
		return said, nil
	}

	return look.behind(ctx, names)
}

// weigh decides on the state of the folder. One that the last look did not see may still
// be on its way: nothing moves. A commit that the owner typed meanwhile is for the next one.
func (look *Look) weigh(
	ctx context.Context,
	tips *history.Tips,
	here string,
) ([]notice.Notice, error) {
	change, err := look.compare(ctx, tips, here)
	if err != nil {
		return nil, err
	}
	names, err := look.awaited(ctx, change)
	if err != nil {
		return nil, err
	}
	still, err := look.still(change)
	if err != nil {
		return nil, err
	}
	if !still && (len(change.files) > 0 || tips.Own != tips.Shared) {
		err = look.History.Full(ctx)
		if errors.Is(err, history.ErrFull) {
			err = nil
		}

		return alone(names), err
	}

	return look.trades(ctx, change, names)
}

// whole weighs what the folder holds, and names what a build left there. Nothing is given of a
// folder with what is no plain file, or that no other device would take.
func (look *Look) whole(ctx context.Context, tips *history.Tips) ([]notice.Notice, error) {
	here, err := look.History.Here(ctx)
	if errors.Is(err, history.ErrFile) {
		return []notice.Notice{strange(err)}, nil
	}
	if err == nil {
		err = look.History.Weigh(ctx, here)
	}
	if errors.Is(err, history.ErrMany) {
		return []notice.Notice{{
			Kind: notice.Refused, Text: "Nothing leaves the folder, nor comes: " + err.Error() +
				". Make that small again, or move out of the folder what is not of your machines",
		}}, nil
	}
	if err != nil {
		return nil, err
	}
	stays, err := look.History.Left(ctx)
	if err != nil {
		return nil, err
	}
	past, err := look.outgrown(ctx)
	if err != nil {
		return nil, err
	}
	said, err := look.weigh(ctx, tips, here)

	return slices.Concat(said, left(stays.Links), large(stays), beside(stays.Beside), past), err
}

// Fail says, in place of what the last look had to say, that this one failed.
func Fail(state string, why error) error {
	return errors.Join(why, notice.Write(filepath.Join(state, notices), []notice.Notice{{
		Kind: notice.Failed, Text: "The folder could not be looked at: " + why.Error(),
	}}))
}

func aside(branch string, midway bool) []notice.Notice {
	text := "The folder is on an older state: nothing leaves it. To go back, type in it: "
	back := "git switch " + history.Branch
	switch {
	case midway:
		text = "The folder is in the middle of a merge, or of the like: nothing leaves it. " +
			"To see how to end it, type in it: "
		back = "git status"
	case branch != "":
		text = "The folder is on the branch " + branch +
			": nothing leaves it. To go back, type in it: "
	default:
	}

	return []notice.Notice{{Kind: notice.Aside, Text: text + back}}
}

// beside names each file, or folder, that had one name with a folder, or a file, once the device
// that chose between them is out.
func beside(names []string) []notice.Notice {
	const text = "%s and %s had one name, one as a file and one as a folder, and the device " +
		"that chose between them is out. Keep what you need, then delete the second or give it " +
		"another name"

	said := make([]notice.Notice, 0, len(names))
	for _, name := range names {
		first := name[:strings.LastIndex(name, "~")]
		said = append(said, notice.Notice{
			Files: []string{first, name}, Kind: notice.Kept,
			Text: fmt.Sprintf(text, named(first), named(name)),
		})
	}

	return said
}

// kept says where the versions are that gave way to others, and that nobody else has.
func kept(aside string, files []string) []notice.Notice {
	if len(files) == 0 {
		return nil
	}
	text := "A version of yours gave way to that of another device, and is kept apart: " +
		files[0] + ". To see it, type in the folder: git show " +
		notice.Typed(history.Aside+":"+files[0]) +
		". To forget it: "
	if len(files) > 1 {
		text = "Versions of yours gave way to others, and are kept apart: " +
			strings.Join(files, ", ") + ". To see one, type in the folder: git show " +
			history.Aside + ":<its name>. To forget them all: "
	}

	return []notice.Notice{{
		Files: files, Kind: notice.Kept,
		Text: text + "git update-ref -d " + history.Aside + " " + aside,
	}}
}

// large names the files that stay here, as with them no other device would take the folder.
func large(stays *history.Left) []notice.Notice {
	alone := slices.DeleteFunc(slices.Clone(stays.Large), func(file string) bool {
		return slices.Contains(stays.Past, file)
	})

	return slices.Concat(staying(alone, ""), staying(stays.Past, withPast))
}

// staying is what is said of these files, or nothing.
func staying(files []string, past string) []notice.Notice {
	if len(files) == 0 {
		return nil
	}

	return []notice.Notice{{
		Files: files,
		Kind:  notice.Left,
		Text: "With " + few(files) + " the folder would hold more than 256 MiB" + past +
			", and no other device would take it: that stays here, and the rest goes on. Move it " +
			"out of the folder",
	}}
}

// left names the links that a build left in the folder, which stay here.
func left(links []string) []notice.Notice {
	if len(links) == 0 {
		return nil
	}
	typed := make([]string, len(links))
	for at, link := range links {
		typed[at] = notice.Typed(link)
	}

	return []notice.Notice{{
		Files: links, Kind: notice.Left,
		Text: "A build of Nix left " + strings.Join(links, ", ") + " in the folder: no other " +
			"device gets that. Once you need it no more, type in the folder: rm " +
			strings.Join(typed, " "),
	}}
}

// strange says what in the folder is no plain file, and what to do with a link.
func strange(err error) notice.Notice {
	said := notice.Notice{
		Kind: notice.Refused, Text: "Nothing leaves the folder. In it, " + err.Error(),
	}
	if link, isLink := errors.AsType[*history.LinkError](err); isLink {
		does := "delete it: type in the folder: rm "
		if link.Given {
			does = "take back what was there: type in the folder: git restore --source=" +
				history.Shared + " --staged --worktree "
		}
		said.Files = []string{link.File}
		said.Text += ". Put the file that it names in its place, or " + does +
			notice.Typed(link.File)
	}

	return said
}
