// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package history keeps the folder of an owner in Git, beside that folder. The
// owner has their own branch, to read and to write by hand; the others are given
// Shared alone, where each change is signed by the device that made it.
//
//nolint:gosec,maintidx,wrapcheck // Git and the settings name what they are about.
package history

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

const (
	// Branch is the one of the owner.
	Branch = "folder"
	// Lock is the file by which a folder names its release.
	Lock = "flake.lock"
	// Monad is the input by which a folder takes monadOS.
	Monad = "monad"
	// Shared is what the others are given.
	Shared = "refs/monad/folder"

	about      = "%s: %w"
	alike      = "--no-renames"
	allObjects = "--objects"
	all        = "--all"
	ancestor   = "--is-ancestor"
	attributes = "* -text !eol !filter !ident !merge !working-tree-encoding\n*.json -merge\n" +
		Lock + " -merge\n"
	blob        = "blob"
	common      = "merge-base"
	copied      = "copied"
	differ      = "diff-tree"
	drafts      = "index-*"
	fetch       = "fetch"
	fullName    = "--no-abbrev"
	hashObject  = "hash-object"
	indexed     = "index"
	input       = "--stdin"
	lists       = "rev-list"
	largest     = "%w, the largest in %s"
	listTree    = "ls-tree"
	locked      = ".lock"
	logged      = "logs"
	logs        = "log"
	moveName    = "update-ref"
	names       = "--name-only"
	noTags      = "--no-tags"
	noTrace     = "--no-write-fetch-head"
	objects     = "objects"
	oldest      = "--reverse"
	ordered     = "--topo-order"
	ours        = 0o600
	owned       = "refs/heads/" + Branch
	eachRef     = "for-each-ref"
	parse       = "rev-parse"
	pointer     = ".git"
	private     = 0o700
	quiet       = "--quiet"
	raw         = "--raw"
	readable    = 0o644
	reads       = "read-tree"
	record      = "commit-tree"
	shortly     = "--no-patch"
	shows       = "show"
	signer      = "who signed a change: %w"
	store       = "/nix/store/"
	show        = "cat-file"
	strange     = "%w: %s"
	unkept      = "a new change is not kept: %w"
	unread      = "the files of the folder: %w"
	unsigned    = "a change is not signed: %w"
	verify      = "--verify"
	withParents = "--parents"
	writes      = "write-tree"
)

var (
	errLost = errors.New("the disk lost it, or it moves now")
	// ErrFile says that the folder holds what is no plain file.
	ErrFile = errors.New("it is a link, or a folder with a Git history of its own")
	// ErrLeft says that a state holds what no device gives.
	ErrLeft = errors.New("no device gives a file of that name")
	// ErrLong says that a state does not fit on a disk.
	ErrLong = errors.New("no disk here takes so long a name")
	// ErrMany says that a state is far more than the folder of an owner.
	ErrMany = errors.New("it holds more than 10000 files and folders, or 256 MiB")
	// ErrPast says the same of a state with all that came before it: each copy holds that too.
	ErrPast = fmt.Errorf("%w, with what it held before", ErrMany)
	// ErrOther says that the folder has a history that is not this one.
	ErrOther = errors.New("this folder already has a Git history of its own: move it away")
)

// mostFiles and mostBytes are what a state of the folder holds at most: a copy for the others, and
// one for a stick, take no more.
const (
	mostFiles = 10_000
	mostBytes = 256 << 20
)

// heavyBytes is from where a file is large enough to be left out for what the history holds.
const heavyBytes = 1 << 20

// Left is what Here leaves out of the folder, and no other device gets.
type Left struct {
	// Links are the ones into the store of Nix, as a build leaves one where it is typed.
	Links []string
	// Large are the files with which the folder would hold more than the others take.
	Large []string
	// IsPast says that it would only with what it held before, which stays in each copy.
	IsPast bool
}

// LinkError names a link of the folder, which would lead nowhere on another device.
type LinkError struct {
	// File is its place in the folder.
	File string
	// Given says that it stands where the others have a file, or a folder.
	Given bool
}

// Settings is what a history needs to know.
type Settings struct {
	// Git is the program.
	Git string
	// Keygen is the ssh-keygen that signs.
	Keygen string
	// Folder is the one of the owner.
	Folder string
	// Place is where the history is.
	Place string
	// Name is the device that signs.
	Name string
	// Key is the public half of its key.
	Key string
	// Agent is the socket of the agent that holds the key.
	Agent string
}

// History is the one of a folder.
type History struct {
	git    *command.Command
	folder string
	place  string
	drafts string
}

// Open is the history of a folder: the first time, it begins.
func Open(ctx context.Context, settings *Settings) (*History, error) {
	history := &History{
		drafts: filepath.Dir(settings.Place),
		folder: settings.Folder,
		place:  settings.Place,
		git: &command.Command{
			Environment: []string{
				"GIT_ATTR_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
				"GIT_DIR=" + settings.Place, "GIT_WORK_TREE=" + settings.Folder, "HOME=/var/empty",
				"LC_ALL=C", "PATH=" + os.Getenv("PATH"), "SSH_AUTH_SOCK=" + settings.Agent,
			},
			Folder: settings.Folder,
			Name:   settings.Git,
			Words: []string{
				"-c",
				"core.autocrlf=false",
				"-c",
				"core.fsync=all",
				"-c",
				"core.hooksPath=/dev/null",
				"-c",
				"gpg.format=ssh",
				"-c",
				"gpg.ssh.program=" + settings.Keygen,
				"-c",
				"user.email=" + settings.Name,
				"-c",
				"user.name=" + settings.Name,
				"-c",
				"user.signingKey=key::" + settings.Key,
			},
		},
	}

	_, err := os.Stat(filepath.Join(settings.Place, "HEAD"))
	if errors.Is(err, fs.ErrNotExist) {
		err = begin(ctx, history.git)
	}
	if err != nil {
		return nil, fmt.Errorf("the history of the folder does not begin: %w", err)
	}
	if failed := errors.Join(history.point(settings.Place), asItIs(settings.Place)); failed != nil {
		return nil, failed
	}

	return history, nil
}

// At is the last state that this machine shared before a time, by its own clock and not by what the
// changes say of theirs, or none when it does not know. Each state holds all the ones before it: so
// it goes no further than an entry that is older than the one before, and says that the clock was
// wrong there.
func (history *History) At(
	ctx context.Context,
	then time.Time,
) (state string, isWrong bool, err error) {
	told, err := history.git.Text(ctx, logs, "-g", "--date=unix", "--format=%H %gd", Shared)
	if err != nil {
		return "", false, fmt.Errorf("the log of the history: %w", err)
	}
	last := int64(0)
	for _, line := range slices.Backward(slices.Collect(strings.Lines(told))) {
		change, selector, _ := strings.Cut(strings.TrimSpace(line), " ")
		_, when, _ := strings.Cut(selector, "@{")
		second, unread := strconv.ParseInt(strings.TrimSuffix(when, "}"), 10, 64)
		if unread != nil {
			return "", false, fmt.Errorf(strange, errTold, line)
		}
		if second < last || second >= then.Unix() {
			return state, second < last, nil
		}
		state, last = change, second
	}

	return state, false, nil
}

// Changed is the files that differ between two trees or changes.
func (history *History) Changed(ctx context.Context, from, until string) ([]string, error) {
	printed, err := history.git.Output(ctx, nil,
		differ, "-r", "-z", names, alike, from, until)
	if err != nil {
		return nil, fmt.Errorf("the changed files: %w", err)
	}

	return split(printed), nil
}

// Content is a file of a tree or change, empty when it is not there.
func (history *History) Content(ctx context.Context, state, file string) ([]byte, error) {
	files, err := history.Files(ctx, state)
	if err != nil || !slices.Contains(files, file) {
		return nil, err
	}
	content, err := history.git.Output(ctx, nil, show, blob, state+":"+file)
	if err != nil {
		return nil, fmt.Errorf(about, file, err)
	}

	return content, nil
}

// Export writes the files of a tree or change in an empty folder.
func (history *History) Export(ctx context.Context, state, into string) error {
	err := history.apart(func(git *command.Command, _ string) error {
		_, err := git.Text(ctx, reads, state)
		if err == nil {
			_, err = git.Text(ctx, "checkout-index", all, "--prefix="+into+"/")
		}

		return err
	})
	if err != nil {
		return fmt.Errorf("a copy of the folder: %w", err)
	}

	return nil
}

// Files is each file of a tree or change.
func (history *History) Files(ctx context.Context, state string) ([]string, error) {
	printed, err := history.git.Output(ctx, nil, listTree, "-r", "-z", names, state)
	if err != nil {
		return nil, fmt.Errorf(unread, err)
	}

	return split(printed), nil
}

// IsLeft says whether Here leaves a file out by its name, or by one above it: what the copy on a
// stick writes, and a file that is not whole yet.
func IsLeft(file string) bool {
	parts := strings.Split(file, "/")

	return parts[0] == copied || slices.ContainsFunc(parts, func(part string) bool {
		return strings.HasPrefix(part, place.Draft)
	})
}

// Here is the tree of what the folder holds now, without what Left and IsLeft name. A folder with
// what is no plain file has none.
func (history *History) Here(ctx context.Context) (string, error) {
	left, err := history.Left(ctx)
	if err != nil {
		return "", err
	}
	words := []string{
		"add", "--force", all, "--",
		".", ":(exclude,top)" + copied, ":(exclude,glob)**/" + place.Draft + "*",
		":(exclude,glob)**/" + place.Draft + "*/**",
	}
	for _, file := range slices.Concat(left.Links, left.Large) {
		words = append(words, ":(exclude,top,literal)"+file)
	}

	var tree string

	err = history.apart(func(git *command.Command, _ string) error {
		_, err = git.Text(ctx, words...)
		if err == nil {
			tree, err = git.Text(ctx, writes)
		}

		return err
	})
	if err != nil {
		return "", fmt.Errorf("the folder does not read whole: %w", err)
	}

	return tree, nil
}

// Left is what Here leaves out. Any thing that is no plain file is refused, but a link into the
// store of
// Nix, and so is one in the place of what the others have: left out, it would take that from them.
// For the same reason a file that they have is refused once it is too large. What is large is named
// with each refusal too: nothing else may read it.
func (history *History) Left(ctx context.Context) (*Left, error) {
	links, sizes, strange := history.walked()
	if sizes == nil {
		return &Left{}, strange
	}
	past, err := history.past(ctx)
	if err != nil {
		return &Left{}, err
	}
	sum := total(sizes)
	if len(links) == 0 && past+sum <= mostBytes {
		return &Left{}, strange
	}
	given, err := history.held(ctx)
	if err != nil {
		return &Left{}, err
	}
	left := &Left{Large: larger(sizes, sum, given)}
	isMany := tooMuch(sizes, given, left.Large)
	if len(left.Large) == 0 && past <= mostBytes {
		left.Large, isMany, err = history.outgrown(ctx, sizes, past, given)
		left.IsPast = len(left.Large) > 0
	}
	if failed := cmp.Or(err, strange); failed != nil {
		return left, failed
	}
	left.Links, err = history.ofBuilds(links, given)

	return left, cmp.Or(err, isMany)
}

// Midway says whether the owner is in the middle of a merge, or of the like: what the
// folder holds then is no state of theirs, and Git counts on its index.
func (history *History) Midway() (bool, error) {
	for _, mark := range []string{"MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "rebase-merge"} {
		_, err := os.Stat(filepath.Join(history.place, mark))
		if err == nil || !errors.Is(err, fs.ErrNotExist) {
			return err == nil, err
		}
	}

	return false, nil
}

// On is the branch of Git that the folder is on, or no name.
func (history *History) On(ctx context.Context) (string, error) {
	name, err := history.git.Text(ctx, "branch", "--show-current")
	if err != nil {
		return "", fmt.Errorf("the branch of the folder: %w", err)
	}

	return name, nil
}

// Unlock takes away what a power cut left half made. No program may use the history
// meanwhile: the first look after a start is alone. An index that was held may be of
// before the last change: it is made again.
func (history *History) Unlock(ctx context.Context) error {
	left, err := filepath.Glob(filepath.Join(history.drafts, drafts))
	if err != nil {
		return fmt.Errorf("the drafts of the folder: %w", err)
	}

	err = fs.WalkDir(os.DirFS(history.drafts), ".", func(
		file string, _ fs.DirEntry, walkErr error,
	) error {
		if strings.HasSuffix(file, locked) {
			left = append(left, filepath.Join(history.drafts, file))
		}

		return walkErr
	})
	if err == nil {
		err = history.unbegun(ctx, left)
	}
	for _, file := range left {
		err = errors.Join(err, os.RemoveAll(file))
	}
	if err != nil || !slices.Contains(left, filepath.Join(history.place, indexed+locked)) {
		return err
	}
	own, err := history.tip(ctx, owned)
	if err == nil && own != "" {
		_, err = history.git.Text(ctx, reads, own)
	}

	return err
}

// apart uses Git with an index of its own, so that the one of the owner stays.
func (history *History) apart(use func(git *command.Command, index string) error) error {
	folder, err := os.MkdirTemp(history.drafts, drafts)
	if err != nil {
		return fmt.Errorf("a draft of the folder: %w", err)
	}

	index := filepath.Join(folder, indexed)
	err = use(history.git.With("GIT_INDEX_FILE="+index), index)

	return errors.Join(err, os.RemoveAll(folder))
}

// Error says what is there.
func (err *LinkError) Error() string { return err.File + ": it is a link" }

// Unwrap is that a link is no plain file.
func (*LinkError) Unwrap() error { return ErrFile }

// held is how many bytes each file holds that the others have, as far as this device gave it.
func (history *History) held(ctx context.Context) (map[string]int, error) {
	const size = 3

	shared, err := history.tip(ctx, Shared)
	if err != nil || shared == "" {
		return nil, err
	}
	listed, err := history.git.Output(ctx, nil, listTree, "-r", "-l", "-z", shared)
	if err != nil {
		return nil, fmt.Errorf(unread, err)
	}
	held := make(map[string]int)
	for _, entry := range split(listed) {
		meta, file, _ := strings.Cut(entry, "\t")
		held[file], err = strconv.Atoi(strings.Fields(meta)[size])
		if err != nil {
			return nil, fmt.Errorf(strange, errTold, entry)
		}
	}

	return held, nil
}

// larger is the files to leave out, the largest first, until the rest is no more than the others
// take.
// Those that they have come last.
func larger(sizes map[string]int, sum int, given map[string]int) []string {
	var large []string
	files := slices.SortedFunc(maps.Keys(sizes), func(one, other string) int {
		_, isGiven := given[one]
		_, isOther := given[other]

		return cmp.Or(
			strings.Compare(strconv.FormatBool(isGiven), strconv.FormatBool(isOther)),
			cmp.Compare(sizes[other], sizes[one]), cmp.Compare(one, other),
		)
	})
	for _, file := range files {
		if sum > mostBytes {
			large, sum = append(large, file), sum-sizes[file]
		}
	}

	return large
}

// isAsGiven says whether a file holds what the others have of it.
func (history *History) isAsGiven(ctx context.Context, file string) (bool, error) {
	has, err := history.git.Text(ctx, hashObject, "--", filepath.Join(history.folder, file))
	if err != nil {
		return false, fmt.Errorf(about, file, err)
	}
	gives, err := history.git.Text(ctx, parse, Shared+":"+file)

	return has == gives, err
}

// news is the sizes of what the history holds not yet. A file as large as the one that was given is
// read only when it would matter.
func (history *History) news(
	ctx context.Context,
	sizes map[string]int,
	past int,
	given map[string]int,
) (map[string]int, error) {
	news := make(map[string]int)
	for file, size := range sizes {
		had, isGiven := given[file]
		isSame := isGiven && had == size
		if isSame && size >= heavyBytes && past+size > mostBytes {
			var err error
			if isSame, err = history.isAsGiven(ctx, file); err != nil {
				return nil, err
			}
		}
		if !isSame {
			news[file] = size
		}
	}

	return news, nil
}

// ofBuild refuses a link that no build left, and one in the place of what was given.
func (history *History) ofBuild(link string, given []string) error {
	target, err := os.Readlink(filepath.Join(history.folder, link))
	if err != nil {
		return err
	}
	stands := slices.ContainsFunc(given, func(file string) bool {
		return file == link || strings.HasPrefix(file, link+"/")
	})
	if stands || !strings.HasPrefix(target, store) {
		return &LinkError{File: link, Given: stands}
	}

	return nil
}

// total is how many bytes some files hold together.
func total(sizes map[string]int) int {
	sum := 0
	for _, size := range sizes {
		sum += size
	}

	return sum
}

// weight is how many bytes a file gives to a state: none, when a look leaves it out.
func weight(file string, entry fs.DirEntry) int {
	state, err := entry.Info()
	if err != nil || entry.IsDir() || IsLeft(file) || strings.HasPrefix(file+"/", pointer+"/") {
		return 0
	}

	return int(state.Size())
}

// ofBuilds are these links, once a build left each of them.
func (history *History) ofBuilds(links []string, given map[string]int) ([]string, error) {
	for _, link := range links {
		if err := history.ofBuild(link, slices.Collect(maps.Keys(given))); err != nil {
			return nil, err
		}
	}

	return links, nil
}

// outgrown is the files to leave out so that a copy of all that the folder ever held stays small
// enough, and why one that the others have cannot be: each version of it is kept. A small one is
// never of them: what is not of a large file goes on, whatever it makes of the copies.
func (history *History) outgrown(
	ctx context.Context,
	sizes map[string]int,
	past int,
	given map[string]int,
) (large []string, why, err error) {
	heavy, err := history.news(ctx, sizes, past, given)
	if err != nil {
		return nil, nil, err
	}
	sum := past + total(heavy)
	maps.DeleteFunc(heavy, func(_ string, size int) bool { return size < heavyBytes })
	large = larger(heavy, sum, given)
	for _, file := range large {
		if _, isGiven := given[file]; isGiven {
			return large, fmt.Errorf("%w: it keeps each version of %s", ErrPast, file), nil
		}
	}

	return large, tooMuch(heavy, nil, large), nil
}

// past is how many bytes all that the others were given holds, as Git keeps it: no copy is larger.
// It is worked out once for each change that they get, by what that one added.
func (history *History) past(ctx context.Context) (int, error) {
	shared, err := history.tip(ctx, Shared)
	if err != nil || shared == "" {
		return 0, err
	}
	file := filepath.Join(history.place, "past")
	change, before := "", 0
	known, err := os.ReadFile(file)
	if err == nil {
		name, bytes, _ := strings.Cut(string(known), " ")
		if count, unread := strconv.Atoi(bytes); unread == nil {
			change, before = name, count
		}
	}
	if change == shared {
		return before, nil
	}
	count, err := history.used(ctx, shared, "^"+change)
	if change == "" || err != nil {
		before = 0
		count, err = history.used(ctx, shared)
	}
	if err != nil {
		return 0, err
	}
	count += before

	return count, place.Write(file, []byte(shared+" "+strconv.Itoa(count)), ours)
}

// point writes in the folder where its history is, as Git reads it: in the folder
// itself, each command of Nix would copy the history where every user reads.
func (history *History) point(target string) error {
	file := filepath.Join(history.folder, pointer)
	want := "gitdir: " + target + "\n"

	have, err := os.ReadFile(file)
	switch {
	case err == nil && string(have) == want:
		return nil
	case errors.Is(err, fs.ErrNotExist):
		return place.Write(file, []byte(want), readable)
	default:
		return fmt.Errorf(about, file, ErrOther)
	}
}

// asItIs tells Git to change no file on its way in or out, whatever the folder says in a
// file of its own: the state that is judged is the one that the folder holds. Nor does Git
// join the lines of what a program writes: two versions of a secret make one that no key
// opens.
func asItIs(history string) error {
	file := filepath.Join(history, "info", "attributes")

	have, err := os.ReadFile(file)
	if err == nil && string(have) == attributes {
		return nil
	}
	if err = os.MkdirAll(filepath.Dir(file), private); err != nil {
		return fmt.Errorf("the attributes of the history: %w", err)
	}

	return place.Write(file, []byte(attributes), readable)
}

func begin(ctx context.Context, git *command.Command) error {
	_, err := git.Text(ctx, "init", quiet, "--object-format=sha256", "--initial-branch="+Branch)
	for _, one := range []string{
		"core.logAllRefUpdates always", "gc.reflogExpire never", "gc.reflogExpireUnreachable never",
	} {
		if err == nil {
			_, err = git.Text(ctx, append([]string{"config"}, strings.Fields(one)...)...)
		}
	}

	return err
}

// unbegun forgets the log of each name that was cut as it began, before its lock goes: Git writes
// the log, then the name, and a log alone is the one of a name that the disk lost. A name that
// does not read is for who asks for it.
func (history *History) unbegun(ctx context.Context, locks []string) error {
	var failed error

	for _, lock := range locks {
		name, isName := strings.CutPrefix(strings.TrimSuffix(lock, locked), history.place+"/refs/")
		if !isName {
			continue
		}
		if misses, err := history.misses(ctx, "refs/"+name); err == nil && misses {
			failed = errors.Join(failed, begun(filepath.Join(history.place, logged, "refs", name)))
		}
	}

	return failed
}

// used is how many bytes a change holds, with all that came before it, or after another one.
func (history *History) used(ctx context.Context, changes ...string) (int, error) {
	words := append([]string{lists, allObjects, "--disk-usage"}, changes...)
	told, err := history.git.Text(ctx, words...)
	if err != nil {
		return 0, fmt.Errorf("how large the history is: %w", err)
	}
	count, err := strconv.Atoi(told)
	if err != nil {
		return 0, fmt.Errorf(strange, errTold, told)
	}

	return count, nil
}

// walked is each link of the folder, and how many bytes each file holds. With them is the first
// thing
// that is neither, nor a folder, which is refused: what comes after it is walked all the same.
func (history *History) walked() (links []string, sizes map[string]int, strange error) {
	sizes = make(map[string]int)

	err := fs.WalkDir(os.DirFS(history.folder), ".", func(
		file string, entry fs.DirEntry, err error,
	) error {
		switch {
		case err != nil:
			return err
		case entry.Type() == fs.ModeSymlink:
			links = append(links, file)
		case path.Base(file) == pointer && file != pointer,
			!entry.IsDir() && !entry.Type().IsRegular():
			strange = cmp.Or(strange, fmt.Errorf(about, file, ErrFile))
		default:
			sizes[file] = weight(file, entry)
		}

		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	return links, sizes, strange
}

// begun takes away a log that tells of no more than one change. A longer one is of a name that
// was there.
func begun(log string) error {
	told, err := os.ReadFile(log)
	if err == nil && strings.Count(string(told), "\n") <= 1 {
		err = os.Remove(log)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	return err
}

func split(printed []byte) []string {
	return strings.FieldsFunc(string(printed), func(letter rune) bool { return letter == 0 })
}

// tooMuch says why a folder cannot leave without some files: the others have one of them, and then
// it
// is the one that grew here the most, or they are many.
func tooMuch(sizes, given map[string]int, large []string) error {
	const apart = 100

	isGiven := func(file string) bool {
		_, is := given[file]

		return is
	}
	if slices.ContainsFunc(large, isGiven) {
		most := slices.MaxFunc(slices.Collect(maps.Keys(given)), func(one, other string) int {
			return cmp.Compare(sizes[one]-given[one], sizes[other]-given[other])
		})

		return fmt.Errorf("%w: %s grew here", ErrMany, most)
	}
	if len(large) > apart {
		return fmt.Errorf(largest, ErrMany, path.Dir(large[0]))
	}

	return nil
}
