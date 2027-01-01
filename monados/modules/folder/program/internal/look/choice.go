// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosmopolitan,maintidx,wrapcheck // As in look.go, and the clock is of the owner.
package look

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/question"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/rights"
)

const choose = "monad-folder choose"

// What comes of an answer, as the terminal says it.
const (
	moved = "It changed meanwhile, and nothing was done. If there is still something to choose, " +
		"type this again."
	unfit = "That version cannot come yet, and nothing changed. The line of the folder says why."
)

var (
	errGone  = errors.New("the two versions are no longer apart")
	errTyped = errors.New("the owner wrote the same lines meanwhile")
)

// asked is what the owner reads, with the question when it is one, and what each of its two
// answers says of the version that gives way.
type asked struct {
	question *question.Question
	back     [2]string
	notice   notice.Notice
}

// writer is a device that wrote a change.
type writer struct {
	when   time.Time
	change string
	name   string
}

func (writer *writer) says() string {
	return writer.name + ", " + writer.when.Local().Format("on "+day)
}

// answers takes the answer of the owner away, and is what came of it until more is known.
func (look *Look) answers(says string) error {
	look.outcome = &question.Outcome{ID: look.answer.ID, Says: says}
	look.answer = nil

	return question.Take(look.State)
}

// ask is the question that two versions leave to the owner, or the error when it is another.
// Two devices that put each other out are none: it is the line that says what to type.
func (look *Look) ask(ctx context.Context, taking *taking, err error) (*asked, error) {
	if rival, isRival := errors.AsType[*rights.RivalError](err); isRival {
		return &asked{notice: notice.Notice{
			Kind: notice.Clash,
			Text: rival.Error() + ". Put out the one that is not yours. Type: " +
				"sudo monad-folder put-out, and its name",
		}}, nil
	}
	if clash, isClash := errors.AsType[*history.ClashError](err); isClash {
		held, readErr := look.read(ctx, taking.now, taking.tip)
		if readErr != nil {
			return nil, readErr
		}

		return look.askWhat(ctx, held, taking, clash.Files)
	}

	return nil, err
}

// askWhat shows the folder with the lines of each side, where they differ.
func (look *Look) askWhat(
	ctx context.Context,
	held *rights.Rights,
	taking *taking,
	files []string,
) (*asked, error) {
	folders, err := look.folders(ctx, taking)
	if err != nil {
		return nil, err
	}
	difference, err := look.History.Differ(ctx, folders[0], folders[1])
	if err != nil {
		return nil, err
	}
	last := taking.now.tips.Shared
	ours, err := look.writer(ctx, held, last, taking.tip, files)
	if err != nil {
		return nil, err
	}
	theirs, err := look.writer(ctx, held, taking.tip, last, files)
	if err != nil {
		return nil, err
	}

	where := few(files)
	one := &question.Question{
		Difference: difference, ID: call(difference), Kind: question.Clash,
		Versions: [2]string{ours.says() + ", as this machine has it", theirs.says()},
		What:     ours.name + " and " + theirs.name + " changed the same lines apart, in " + where,
		Notice:   notice.Notice{Files: files, Kind: notice.Clash},
	}
	one.Notice.Text = one.What + ". Each keeps its own until you choose. Type: " + choose
	if slices.ContainsFunc(files, func(file string) bool {
		return len(history.Under(taking.now.files, file)) > 0
	}) {
		one.What = theirs.name + " changed the lines that you are changing here, in " + where
		one.Notice.Text = one.What + ". Yours stay until you choose. Type: " + choose
		one.Versions[0] = "what you wrote here, and this machine does not keep yet"
	}
	one.What += ":"
	back, err := look.partings(ctx, files, theirs.change, ours.change)

	return &asked{back: back, notice: one.Notice, question: one}, err
}

// concludes leaves the question of this look, and what came of the last answer. A look that did
// not come to the others knows nothing of either: the question stays with its line, and the
// answer for the next look.
func (look *Look) concludes() (said []notice.Notice, err error) {
	if !look.isThrough {
		left, openErr := question.Open(look.State)
		if openErr != nil || left == nil {
			return nil, openErr
		}

		return []notice.Notice{left.Notice}, nil
	}
	if look.answer != nil {
		err = look.answers(moved)
	}
	if err == nil {
		err = question.Put(look.State, look.asked)
	}
	if err == nil && look.outcome != nil {
		err = look.outcome.Tell(look.State)
	}

	return nil, err
}

// folders is what the folder holds with the lines of ours, and with those of the other.
func (look *Look) folders(ctx context.Context, taking *taking) ([]string, error) {
	sides := []history.Side{history.Ours, history.Theirs}
	folders := make([]string, 0, len(sides))
	for _, side := range sides {
		one := *taking
		one.side = side
		gift, err := look.next(ctx, &one)
		if err != nil || gift == nil {
			return nil, errors.Join(err, errGone)
		}
		folder, err := look.under(ctx, &one, gift)
		if err != nil {
			return nil, err
		}
		folders = append(folders, folder)
	}

	return folders, nil
}

// gaveUp keeps what the owner wrote here and gave up for the version of another device: no
// change holds it. What else they wrote is joined, and stays in the folder.
func (look *Look) gaveUp(ctx context.Context, taking *taking, gift *gift) error {
	if taking.side != history.Theirs {
		return nil
	}
	apart := *taking
	apart.side = history.Neither
	_, err := look.under(ctx, &apart, gift)
	clash, isClash := errors.AsType[*history.ClashError](err)
	if !isClash {
		return err
	}
	held, err := look.History.Files(ctx, taking.now.here)
	if err != nil {
		return err
	}
	lost := slices.DeleteFunc(slices.Clone(taking.now.files), func(file string) bool {
		return !slices.Contains(held, file) || !slices.ContainsFunc(clash.Files,
			func(place string) bool { return len(history.Under([]string{file}, place)) > 0 })
	})
	for _, file := range lost {
		err = look.apart(ctx, taking, file)
		if err != nil {
			return err
		}
	}

	return nil
}

// apart keeps a file as the owner was writing it, and what to say of it.
func (look *Look) apart(ctx context.Context, taking *taking, file string) error {
	content, err := look.History.Content(ctx, taking.now.here, file)
	if err != nil {
		return err
	}
	name, err := look.History.Keep(ctx, history.Aside, file, content)
	if err != nil {
		return err
	}
	taking.back = "To see what you had written here, type in your folder: " +
		see(history.Aside, name)

	return nil
}

// isAnswered says whether the owner answered this question, and turns what is taken to their
// side. The answer is used once, whatever comes of it.
func (look *Look) isAnswered(taking *taking, asked *asked) (bool, error) {
	if look.answer == nil || asked.question == nil || look.answer.ID != asked.question.ID {
		return false, nil
	}
	side := map[int]history.Side{1: history.Ours, 2: history.Theirs}[look.answer.Stays]
	if side == history.Neither {
		return false, nil
	}
	taking.side, taking.back = side, asked.back[look.answer.Stays-1]

	return true, look.answers(moved)
}

// opens leaves a question to the owner, and is the line that names it: one at a time.
func (look *Look) opens(asked *asked) []notice.Notice {
	if look.asked != nil {
		return nil
	}
	look.asked = asked.question

	return []notice.Notice{asked.notice}
}

// partings is what to say of each of two versions, once it gave way.
func (look *Look) partings(
	ctx context.Context,
	files []string,
	changes ...string,
) (ways [2]string, err error) {
	for side, change := range changes {
		held, readErr := look.History.Files(ctx, change)
		if readErr != nil {
			return ways, readErr
		}
		ways[side] = "The version that gave way was without " + few(files) + "."
		for _, file := range files {
			if len(history.Under(held, file)) > 0 {
				ways[side] = "To see the version that gave way, type in your folder: " +
					see(change, file)

				break
			}
		}
	}

	return ways, nil
}

// settles turns what is taken to the side that the owner chose, or asks them.
func (look *Look) settles(
	ctx context.Context,
	taking *taking,
	err error,
) (isSettled bool, said []notice.Notice, askErr error) {
	asked, askErr := look.ask(ctx, taking, err)
	if askErr != nil {
		return false, nil, askErr
	}
	if isSettled, err = look.isAnswered(taking, asked); isSettled || err != nil {
		return isSettled, nil, err
	}

	return false, look.opens(asked), nil
}

// writer is who wrote the files last on one side, and when.
func (look *Look) writer(
	ctx context.Context,
	held *rights.Rights,
	side, other string,
	files []string,
) (*writer, error) {
	change, when, err := look.History.Wrote(ctx, side, other, files)
	if err != nil {
		return nil, err
	}
	if change == "" {
		change = side
		if when, err = look.History.When(ctx, side); err != nil {
			return nil, err
		}
	}
	name, err := held.Writer(ctx, change)
	if name == "" {
		name = "a device that is no longer in"
	}

	return &writer{change: change, name: name, when: when}, err
}

// call is the name of a question: what it shows is all that the answer changes. What else either
// side writes meanwhile makes no other question of it.
func call(difference string) string {
	sum := sha256.Sum256([]byte(difference))

	return hex.EncodeToString(sum[:])
}

// few names the first files, and how many more there are.
func few(files []string) string {
	names := make([]string, min(len(files), shown))
	for position := range names {
		names[position] = named(files[position])
	}
	if len(files) <= shown {
		return strings.Join(names, ", ")
	}

	return fmt.Sprintf("%s and %d more", strings.Join(names, ", "), len(files)-shown)
}

// named is a file in a line that the owner reads. Another device may have named it as a part of
// that line: a name with more than letters stands apart, and a long one ends early.
func named(file string) string {
	const longest = 80

	if letters := []rune(file); len(letters) > longest {
		file = string(letters[:longest]) + "…"
	}

	return notice.Typed(file)
}

// see is what to type to read a file of a change. Another device may have named the file: one
// with a letter that no terminal shows is seen with all of its change.
func see(change, file string) string {
	if question.Plain(file) != file || strings.ContainsAny(file, "\n\t") {
		return "git show " + change
	}

	return "git show " + notice.Typed(change+":"+file)
}

// typed is for who writes the same lines while a version comes in: it is no question yet, as
// they may not be done. So is a folder in the place of a file that comes, with what no device
// gives.
func (look *Look) typed(ctx context.Context, taking *taking, err error) error {
	said := notice.Notice{Kind: notice.Clash}
	if clash, isClash := errors.AsType[*history.ClashError](err); isClash {
		said.Files = clash.Files
	}
	held, err := look.History.Files(ctx, taking.now.here)
	if err != nil {
		return err
	}
	for _, file := range said.Files {
		if stands := look.within(file, held); stands != "" {
			said.Text = taking.from + " has a file where your folder " + named(file) + " is, and " +
				named(stands) + " stays in that. Move it out of there, and the file comes."

			return &stayError{notice: said, why: said.Text}
		}
	}
	said.Text = taking.from + " changed the lines that you are writing, in " + few(said.Files) +
		". Yours stay, and you choose once you are done."

	return &stayError{comes: moved, notice: said, why: said.Text}
}

// within is the first thing in a folder of the owner that a state does not hold, or none: what does
// not read is none either.
func (look *Look) within(folder string, held []string) string {
	var found string
	err := fs.WalkDir(os.DirFS(look.Folder), folder,
		func(file string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || file == folder || slices.Contains(held, file) {
				return err
			}
			found = file

			return fs.SkipAll
		})
	if err != nil {
		return ""
	}

	return found
}
