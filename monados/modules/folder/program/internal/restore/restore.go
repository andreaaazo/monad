// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package restore takes the folder of an owner back from the stick of its copies. Whoever
// had the stick may have left a copy on it: only what a device of the owner signed is
// taken, by the list that the passphrase of the stick closes.
//
//nolint:gosec,maintidx,wrapcheck // The owner names the stick, and each step can fail.
package restore

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/meet"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/rights"
)

const (
	closed    = "machines.key.age"
	decrypt   = "--decrypt"
	folders   = 0o755
	listed    = "# device "
	ours      = 0o600
	packed    = place.Draft + "history"
	room      = "a folder for the copies: %w"
	stickless = "the stick: %w"
	written   = "# list "
)

// copies is how the command of the copy names one. Any other name may hold what a terminal
// obeys.
var copies = regexp.MustCompile(`^machines-\d{4}-\d\d-\d\d(-[0-9a-f]{16})?\.age$`)

var (
	// ErrApart says that two copies changed apart, so only the owner can choose.
	ErrApart = errors.New("these copies changed apart, and neither holds the other. " +
		"Each day is by the clock of that device, which a thief sets as they like. Type the " +
		"command again, with the one that you want in place of the stick, or, for one of a " +
		"server, with the device that changed it after the stick")
	// ErrList says that the stick names no device.
	ErrList = errors.New("this stick does not say which devices are yours: it was last copied on " +
		"a PC that keeps no history. Nobody can check who made its copies")
	// ErrNone says that there is no copy.
	ErrNone = errors.New("no copy of a folder is here")
	// ErrOf says that the device that the owner names changed none of them.
	ErrOf = errors.New("that device changed none of them last")
	// ErrStranger says that no copy is signed by who may.
	ErrStranger = errors.New("no device that this stick knows signed a copy of it: whoever " +
		"had the stick may have made them")
)

// Settings is what a restore needs to know.
type Settings struct {
	// Asks puts a question to the person, and gives back what they type. With none there is no
	// terminal.
	Asks func(ctx context.Context, question string) (string, error)
	// Age is the program.
	Age string
	// Git and Keygen are the programs that read the history, and who signed it.
	Git, Keygen string
	// Folder is where the files go. What it already holds stays.
	Folder string
	// From is the folder of the stick, or one copy.
	From string
	// Of is the device whose copy is wanted, or nothing for the newest.
	Of string
	// Agent is the socket of the agent whose keys enter the servers.
	Agent string
	// Door is how they enter.
	Door meet.Door
}

// found is each copy of a stick by its name, the newest day last, and the folder that holds
// them. Chosen is the one that the owner named, if they did.
type found struct {
	stick, chosen string
	names         []string
}

type taking struct {
	*Settings

	age      *command.Command
	kept     *history.History
	drafts   string
	identity []byte
	known    map[string]string
	// The change at which the list of the stick was written.
	since string
	said  []string
	// What is left to say once the files are there.
	next []string
}

// Take puts the newest copy in the folder, and says which one it is.
func Take(ctx context.Context, settings *Settings) (said []string, err error) {
	found, err := find(settings.From)
	if err != nil {
		return nil, err
	}
	shown := cmp.Or(found.chosen, found.names[len(found.names)-1])
	drafts, err := os.MkdirTemp("", "restore-*")
	if err != nil {
		return nil, fmt.Errorf(room, err)
	}
	defer func() { err = errors.Join(err, os.RemoveAll(drafts)) }()

	taking := &taking{
		Settings: settings, drafts: drafts, known: make(map[string]string),
		age: &command.Command{Asks: true, Environment: os.Environ(), Name: settings.Age},
	}
	if err = taking.open(ctx, filepath.Join(found.stick, closed)); err != nil {
		return nil, asItIs(err, found.stick, shown)
	}
	newest, err := taking.newest(ctx, found)
	if err != nil {
		return nil, asItIs(err, found.stick, shown)
	}
	err = taking.place(ctx, newest)

	return append(taking.said, taking.next...), err
}

// asItIs adds how a copy is opened with nothing of monad, where that is what is left to do.
func asItIs(why error, stick, name string) error {
	if !errors.Is(why, ErrList) && !errors.Is(why, ErrStranger) {
		return why
	}
	quoted := func(file string) string {
		return "'" + strings.ReplaceAll(filepath.Join(stick, file), "'", `'\''`) + "'"
	}

	return fmt.Errorf("%w. To see what one holds, type in an empty folder: "+
		"nix --extra-experimental-features 'nix-command flakes' run --inputs-from "+
		"'github:andreaaazo/monad/stable?dir=monados' nixpkgs#age -- "+
		"--decrypt --identity %s %s | tar --extract --skip-old-files --exclude='%s*'",
		why, quoted(closed), quoted(name), place.Draft)
}

// find is what the owner named: a stick, or one copy of it.
func find(from string) (*found, error) {
	state, err := os.Stat(from)
	if err != nil {
		return nil, fmt.Errorf(stickless, err)
	}
	found := &found{stick: from}
	if !state.IsDir() {
		found.stick, found.chosen = filepath.Dir(from), filepath.Base(from)
	}
	files, err := os.ReadDir(found.stick)
	if err != nil {
		return nil, fmt.Errorf(stickless, err)
	}
	for _, file := range files {
		if file.Name() == found.chosen || copies.MatchString(file.Name()) {
			found.names = append(found.names, file.Name())
		}
	}
	if len(found.names) == 0 {
		return nil, fmt.Errorf("%s: %w", from, ErrNone)
	}

	return found, nil
}

// lists reads the devices that the key of the stick names, and the change that held them in.
func (taking *taking) lists(held []byte) error {
	for line := range strings.Lines(string(held)) {
		if since, isSince := strings.CutPrefix(line, written); isSince {
			taking.since = strings.TrimSpace(since)
		}
		if one, isDevice := strings.CutPrefix(line, listed); isDevice {
			taking.known[rights.Fingerprint(one)] = notice.Shown(named(one))
		}
	}
	if _, unread := taking.known[""]; unread || len(taking.known) == 0 || taking.since == "" {
		return ErrList
	}

	return nil
}

// open reads the key of the stick, and the devices that it knows.
func (taking *taking) open(ctx context.Context, file string) error {
	held, err := taking.age.Output(ctx, nil, decrypt, "--", file)
	if err != nil {
		return fmt.Errorf("the key of the stick does not open: %w", err)
	}
	taking.identity = held
	if unread := taking.lists(held); unread != nil {
		return unread
	}
	folder := filepath.Join(taking.drafts, "folder")
	if err = os.Mkdir(folder, folders); err != nil {
		return fmt.Errorf(room, err)
	}
	taking.kept, err = history.Open(ctx, &history.Settings{
		Folder: folder, Git: taking.Git, Keygen: taking.Keygen, Name: "restore",
		Place: filepath.Join(taking.drafts, "history"),
	})

	return err
}

// place writes each file that the folder lacks, as the change has it: of what lies beside
// the history in a copy nobody signed anything.
func (taking *taking) place(ctx context.Context, one *copied) error {
	strange, why, err := taking.kept.Strange(ctx, one.change)
	if err != nil {
		return err
	}
	if why != nil {
		return fmt.Errorf("%s: %s: %w", one.name, strange, why)
	}
	from := filepath.Join(taking.drafts, "taken")
	if err = os.Mkdir(from, folders); err != nil {
		return fmt.Errorf(room, err)
	}
	if failed := taking.kept.Export(ctx, one.change, from); failed != nil {
		return failed
	}
	stayed, err := lay(from, taking.Folder)
	if err != nil {
		return err
	}
	taking.said = append(taking.said, "Your folder is back, as "+one.by+one.came+" changed it on "+
		one.day+": "+one.name+".")
	if stayed > 0 {
		taking.said = append(taking.said, "Already here, and left as they were: "+
			strconv.Itoa(stayed)+".")
	}

	return nil
}

// named is the name in a line of the list, after the two words of a key.
func named(one string) string {
	const parts = 3

	words := strings.SplitN(strings.TrimSpace(one), " ", parts)

	return words[len(words)-1]
}

// lay puts each file in the folder, unless it is there, and says how many were.
func lay(from, into string) (stayed int, err error) {
	err = fs.WalkDir(os.DirFS(from), ".", func(name string, entry fs.DirEntry, err error) error {
		file := filepath.Join(into, name)
		switch _, statErr := os.Lstat(file); {
		case err != nil:
			return err
		case entry.IsDir():
			return os.MkdirAll(file, folders)
		case statErr == nil:
			stayed++

			return nil
		default:
			return carry(filepath.Join(from, name), file)
		}
	})
	if err != nil {
		return 0, fmt.Errorf("the folder does not take its files back: %w", err)
	}

	return stayed, nil
}

func carry(from, into string) error {
	state, err := os.Stat(from)
	if err != nil {
		return err
	}
	content, err := os.ReadFile(from)
	if err != nil {
		return err
	}

	return place.Write(into, content, state.Mode().Perm())
}
