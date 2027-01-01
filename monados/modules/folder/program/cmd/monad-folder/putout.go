// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:err113,gosec,maintidx,wrapcheck // As in main.go, with words for the owner.
package main

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
)

const (
	putsOut  = "put-out"
	runsUnit = "systemd-run"

	andAlso  = " and "
	asWas    = ". Nothing is changed"
	programs = "/run/current-system/sw/bin"
	shortest = 12

	thenAgain = ", then type again: sudo monad-folder put-out "
	unchanged = "nothing is changed"
)

// hold is why a device cannot just go, what its owner does of it, and the words of Nix on it, or
// none: who had the device may have written those.
type hold struct {
	mend, says, why string
	// IsAway says that Nix could not say, as with no network: what the others make of it is not
	// known.
	isAway bool
}

// exit is a device on its way out.
type exit struct {
	*parting

	// Holds is what holds the device, or nothing.
	holds *hold
	// Seen is the tree that the owner is shown, then the one that they approved.
	seen  *offer
	given *settings
	says  io.Writer
	hears io.Reader
	name  string
	// From is the day from which someone else may have had it, once its owner was asked before
	// it went, and since is that day as they type it, or nothing for never.
	from  time.Time
	since string
	// Lost is what it said once nobody read it any more.
	lost []string
}

// putOut takes a device out of the folder, on every machine of its owner.
func putOut(ctx context.Context, given *settings) error {
	if os.Geteuid() != 0 {
		return errors.New("it needs root: type sudo monad-folder put-out <name>")
	}

	return given.expels(ctx, bufio.NewReader(os.Stdin), os.Stdout)
}

// expels is one put-out at a time: what it works on is in one place.
func (given *settings) expels(
	ctx context.Context,
	hears io.Reader,
	says io.Writer,
) (err error) {
	release, err := place.Alone(given.Enter.Held)
	if errors.Is(err, place.ErrHeld) {
		return errTwice
	}
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, release()) }()

	return given.leads(ctx, hears, says)
}

// leads goes on from where the last time stopped: what is done already is not asked. At its end it
// says again what nobody read.
func (given *settings) leads(
	ctx context.Context,
	hears io.Reader,
	says io.Writer,
) (err error) {
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	one := &exit{
		given: given, hears: hears, parting: &parting{}, says: says, seen: &offer{},
	}
	defer func() { err = errors.Join(one.unread(), err) }()
	if len(given.names) > 0 {
		one.name = given.names[0]
	}
	err = one.tells(ctx, leavesWord, &leaving{Name: one.name}, one.parting)
	if err != nil {
		return err
	}
	switch {
	case one.name == one.Host:
		return stop("this machine is ", one.name, " itself: type it on another one", asWas)
	case one.Devices[one.name] == "" && one.Change == "":
		return stop(one.names())
	default:
	}

	err = one.out(ctx)
	if errors.Is(err, context.Canceled) {
		return errStopped
	}
	if err != nil {
		return err
	}

	return one.ends(ctx)
}

// again is the end of a word that left a server as it was.
func (one *exit) again() error {
	return stop("a server that is not updated may still let ", one.name,
		" in. Once it answers, type again: sudo monad-folder put-out ", notice.Typed(one.name))
}

// already is a device that is out: what it gave last is let go, as another may have put it out
// while it put that one out.
func (one *exit) already(ctx context.Context) error {
	err := one.tells(ctx, putsWord, &going{Name: one.name}, &left{})
	if err != nil {
		return err
	}

	return one.prints(one.name, " is out already.\n")
}

// asks says something to the owner, and is the line that they type. A question that nobody reads is
// a stop, and its last line is kept for the end.
func (one *exit) asks(ctx context.Context, words ...string) (string, error) {
	said := plain(words...)
	_, err := io.WriteString(one.says, said)
	if errors.Is(err, syscall.EPIPE) {
		one.lost = append(one.lost, said[strings.LastIndex(said, "\n")+1:]+"\n")

		return "", context.Canceled
	}
	if err != nil {
		return "", err
	}

	return typed(ctx, one.hears)
}

// closes takes the device off the readers of the secrets, with the key of their owner, and
// names each value that it goes on to read in its own copy.
func (one *exit) closes(ctx context.Context) error {
	open, err := one.open(ctx)
	if ctx.Err() != nil {
		return stop("you stopped it: its key may still open secrets. Type again: sudo "+
			"monad-folder put-out ", notice.Typed(one.name))
	}
	if err != nil || len(open) == 0 {
		return err
	}
	err = one.syncsAll(ctx, open)
	if failed := one.reseals(ctx); failed != nil {
		return failed
	}
	if err != nil {
		return one.later(open)
	}
	if open, err = one.open(ctx); err != nil {
		return err
	}
	if len(open) > 0 {
		return one.later(open)
	}

	return one.prints("\nIt opens them no more. Now write the new values, and update the ",
		"machines that read them.\n")
}

// doubts asks for the day when the device cannot just go: who had it may have written what holds
// it. With no day nothing is changed, as the owner mends what is their own.
func (one *exit) doubts(ctx context.Context) error {
	err := one.prints("\nIt cannot just go: ", one.holds.why, ". Who has ", one.name,
		" may have done that.\n", one.holds.said())
	if err != nil {
		return err
	}
	day, err := one.day(ctx)
	if errors.Is(err, context.Canceled) || errors.Is(err, errStopped) {
		return errors.New(unchanged)
	}
	if err == nil && day.IsZero() {
		err = stop(one.holds.why, asWas, ". ", one.holds.mend,
			strings.TrimRight("\n"+one.holds.said(), "\n"))
	}
	one.from = day

	return err
}

// ends closes the secrets and updates the servers. The folder says for whom they are closed and
// what a server gets, so first the owner agrees on all of it.
func (one *exit) ends(ctx context.Context) error {
	if err := one.settles(ctx); err != nil {
		return err
	}

	return errors.Join(one.closes(ctx), one.updates(ctx))
}

// goes has the device out after the yes, and asks for the day first when something holds it. Nix
// judges what is left unless it is what holds it.
func (one *exit) goes(ctx context.Context) (err error) {
	apart := context.WithoutCancel(ctx)
	if one.holds == nil {
		err = one.puts(apart, false)
	}
	if err != nil || one.holds == nil {
		return err
	}
	err = one.doubts(ctx)
	if err != nil {
		return err
	}
	if one.holds.says == "" {
		one.holds = nil
		err = one.puts(apart, false)
	}
	if err != nil || one.holds == nil {
		return err
	}

	return one.puts(apart, true)
}

// held is the key of SSH that goes with a device after which none is named: its owner says it.
func (one *exit) held(ctx context.Context) ([]string, error) {
	if len(one.Keys) == 0 {
		return nil, nil
	}
	key, err := one.asks(ctx, "\nThe folder does not say which SSH key ", one.name, " held:\n  ",
		strings.Join(one.Keys, "\n  "), "\nType the one that it held, or nothing for none: ")
	if err != nil || key == "" {
		return nil, err
	}
	if !slices.Contains(one.Keys, key) {
		return nil, stop("no key is named ", key, asWas)
	}

	return []string{key}, nil
}

// isMachine says whether the folder makes a machine of the device.
func (one *exit) isMachine() bool {
	return slices.ContainsFunc(one.Files, func(file string) bool {
		return strings.HasPrefix(file, hosts)
	})
}

// later is what the owner types when a key that is out still opens some files.
func (one *exit) later(open []reader) error {
	return stop("a key that is out still opens the secrets of ",
		strings.Join(ownersOf(open), andAlso), ". To take it off, type in ", one.given.Folder,
		": nix run path:.#secrets -- sync <copy of the key>")
}

// leaves names the servers that are not updated: the folder did not know them that day, or not
// where
// they are, or knows them no more.
func (one *exit) leaves() error {
	byHand := one.name + " may still enter them. For each of yours, once it started again, do " +
		"\"Update a Server\" of README.md, to its last line"
	if one.since != "" && one.seen.Base == "" {
		return stop("this machine does not know which servers you had before ", one.since,
			", so none is updated, and ", byHand)
	}
	var left []string
	if len(one.seen.Came) > 0 {
		left = append(left, "this machine did not know these servers before "+one.since+
			", and who has "+one.name+" may have put them there: "+
			strings.Join(one.seen.Came, ", "))
	}
	if len(one.seen.Lost) > 0 {
		left = append(left, "since "+one.since+" someone wrote that these are no servers: "+
			strings.Join(one.seen.Lost, ", "))
	}
	for _, server := range one.seen.Moved {
		left = append(left, "since "+one.since+" "+server.How+": only you know which is right")
	}
	if len(left) == 0 {
		return nil
	}

	return stop(strings.Join(left, ". And "), ". They are not updated, and ", byHand)
}

// lets is each server that still lets the device in: by a key that went, or by the door that
// each has for a device that writes.
func (one *exit) lets(keys []string) []string {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(one.Servers)), func(name string) bool {
		return !one.Wrote && !slices.ContainsFunc(keys, func(key string) bool {
			return owner(key) == one.Servers[name].User
		})
	})
}

// locks is why a device cannot go, when it would leave a server that nobody enters.
func (one *exit) locks(keys []string) *hold {
	for _, server := range slices.Sorted(maps.Keys(one.Servers)) {
		user := one.Servers[server].User
		mine := func(key string) bool { return owner(key) == user }
		if slices.ContainsFunc(keys, mine) && !slices.ContainsFunc(one.Keys, func(key string) bool {
			return mine(key) && !slices.Contains(keys, key)
		}) {
			return &hold{
				mend: "Write another one under sshKeys in " + people + user + person +
					", then type this again in two minutes",
				why: "without " + strings.Join(keys, andAlso) + " nobody would enter " + server +
					", since " + user + " has no other key",
			}
		}
	}

	return nil
}

// makesNone is why a device cannot go, when Nix makes nothing of the folder without it.
func (one *exit) makesNone(mend, says string) *hold {
	return &hold{
		mend: mend + thenAgain + notice.Typed(one.name), says: says,
		why: "without " + one.name + " nothing can be made of your folder",
	}
}

// names is each device of the folder, for who types none of them.
func (one *exit) names() string {
	words := make([]string, 1, len(one.Devices)+1)
	words[0] = "type the name of the one that goes, as in: sudo monad-folder put-out <name>" +
		asWas + ". Your folder has:"
	if one.name != "" {
		words[0] = "your folder has no device " + one.name + asWas + ". It has:"
	}
	for _, name := range slices.Sorted(maps.Keys(one.Devices)) {
		what := one.Devices[name]
		if name == one.Host {
			what = "this machine"
		}
		words = append(words, "  "+name+": "+what)
	}

	return strings.Join(words, "\n")
}

// open is each file of secrets that a key which is out still opens.
func (one *exit) open(ctx context.Context) ([]reader, error) {
	var open []reader
	err := one.tells(ctx, readersWord, nil, &open)

	return open, err
}

// others are the machines that hear of it.
func (one *exit) others() []string {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(one.Devices)), func(name string) bool {
		return name == one.Host || name == one.name || one.Devices[name] != device.Writes
	})
}

// out puts the device out on a yes, unless it is out already.
func (one *exit) out(ctx context.Context) error {
	var err error
	keys, isOut := one.own(), len(one.Files) == 0
	if len(keys) == 0 && (!isOut || len(one.Went) == 0) {
		keys, err = one.held(ctx)
	}
	if err != nil {
		return err
	}
	one.holds = one.locks(keys)
	if one.Wrong != "" {
		one.holds = one.makesNone("Mend it in "+one.given.Folder, one.Wrong)
	}
	if isOut && len(keys) == 0 {
		return one.already(ctx)
	}
	word, err := one.asks(ctx, one.shows(keys), "Put it out? Type yes: ")
	if err != nil {
		return err
	}
	if word != yes {
		return errors.New(unchanged)
	}
	one.Went = keys

	return one.goes(ctx)
}

// own is each key of SSH with the name of the device.
func (one *exit) own() []string {
	return slices.DeleteFunc(slices.Clone(one.Keys), func(key string) bool {
		return key != owner(key)+"/"+one.name
	})
}

// prints says something to the owner, or keeps it for the end once nobody reads. A name comes from
// the folder: it moves no terminal.
func (one *exit) prints(words ...string) error {
	said := plain(words...)
	_, err := io.WriteString(one.says, said)
	if errors.Is(err, syscall.EPIPE) {
		one.lost = append(one.lost, said)

		return nil
	}

	return err
}

// puts gives the word of the owner, says what it did, and tells the others. A stop waits for its
// end: what the owner reads next is true. It changes nothing when it finds what is wrong with
// the folder that is left, unless the device goes anyway.
func (one *exit) puts(ctx context.Context, anyway bool) error {
	found := &left{}
	err := one.tells(ctx, putsWord, &going{
		Anyway: anyway, Keys: one.Went, Name: one.name,
	}, found)
	if err == nil && found.Wrong != "" {
		mend := "Mend it in " + one.given.Folder
		if found.Later {
			mend = "Once Nix can say what the folder makes"
		}
		one.holds = one.makesNone(mend, found.Wrong)
		one.holds.isAway = found.Later
	}
	if err != nil || found.Wrong != "" {
		return err
	}
	one.Change = found.Change
	err = one.prints(one.then())
	if err != nil {
		return err
	}

	return one.given.starts(ctx)
}

// reseals gives each device the secrets that are closed by now: a stop takes back none of them. One
// that changed meanwhile, as by a new value, stays as it is.
func (one *exit) reseals(ctx context.Context) error {
	var newer paths
	err := one.tells(context.WithoutCancel(ctx), resealsWord,
		&approval{Name: one.name, Tree: one.seen.Tree}, &newer)
	if err != nil || len(newer) == 0 {
		return err
	}

	return one.prints("\nThese changed meanwhile, and stay as they are now: ",
		strings.Join(newer, ", "), ".\n")
}

// restarts waits until the servers started again, when someone else may have had the device: a
// start empties the home of the person there, and what it may have got.
func (one *exit) restarts(ctx context.Context, servers []string) error {
	if one.since == "" {
		return nil
	}
	where := make(map[bool][]string)
	for _, name := range servers {
		where[one.Servers[name].Cloud] = append(where[one.Servers[name].Cloud], name)
	}
	words := []string{
		"\nBefore you type a password there: who has ",
		one.name,
		" may have entered, and left what ",
		"reads it. A restart takes that away, so restart each one, and do not enter it for that.\n",
	}
	if house := where[false]; len(house) > 0 {
		words = append(words, "  First change the password of your Wi-Fi, or turn it off until ",
			"they are updated: ", one.name, " knows it, and may enter from there again.\n  Then ",
			"by its button: ", strings.Join(house, ", "), ".\n")
	}
	others := one.unsure()
	if cloud := where[true]; len(cloud)+len(others) > 0 {
		words = append(words, "  On the page of its provider: ",
			cmp.Or(strings.Join(cloud, ", "), "one in the cloud"),
			". There first close the other sessions of your account, take out each key and token ",
			"that is not yours, change its password, and let only your own address in at port 22. ",
			"Then restart it, and type the passphrase of its disk.\n")
	}
	if len(others) > 0 {
		words = append(words, "  Also these, in one of the two ways, if they are yours: ",
			strings.Join(others, ", "), ".\n")
	}
	words = append(words, "One that waited for a restart to end its update has it so, and comes ",
		"first.\n")
	word, err := one.asks(ctx, append(words, "Are they on again? Type yes: ")...)
	if err == nil && word == yes {
		return nil
	}
	if err != nil && !errors.Is(err, context.Canceled) {
		return err
	}

	return one.again()
}

// rounds updates these servers, on the terminal of the owner.
func (one *exit) rounds(ctx context.Context, servers []string) error {
	if len(servers) == 0 {
		return nil
	}
	named := make([]*server, 0, len(servers))
	for _, name := range servers {
		named = append(named, one.Servers[name])
	}
	which, err := json.Marshal(named)
	if err != nil {
		return err
	}
	self, err := os.Executable()
	if err == nil {
		err = one.prints("\nNow the servers that may still let it in: ",
			strings.Join(servers, ", "), ".\n")
	}
	if err == nil && len(one.lost) > 0 {
		return one.again()
	}
	if err == nil {
		err = one.terminal(ctx, one.given.Folder, self, one.given.file, updatesWord, string(which))
	}
	if _, ended := errors.AsType[*exec.ExitError](err); ended {
		return one.again()
	}

	return err
}

// shows is all that goes with the device.
func (one *exit) shows(keys []string) string {
	what := one.Devices[one.name]
	if what == "" {
		what = "its file is gone already"
	}
	words := []string{
		"\n" + one.name + " goes out of your folder, on every machine: " + what + ". With it go:",
	}
	if slices.Contains(one.Files, device.Place(one.name)) {
		words = append(words, "  "+device.Place(one.name))
	}
	if one.isMachine() {
		words = append(words, "  "+hosts+one.name)
	}
	for _, key := range keys {
		words = append(words, "  the SSH key "+key+". "+people+owner(key)+person+
			" is written again without it, and without comments")
	}
	if servers := one.lets(keys); one.Begun && len(servers) > 0 {
		words = append(words, "Then each server that it may enter is updated, by your password "+
			"there: "+strings.Join(servers, ", "))
	}
	if !one.Begun {
		words = append(words, "This folder has no history yet: only your stick still has them.")
	}

	return strings.Join(words, "\n") + "\n"
}

// still is what the others do until they get a folder of which they can make something, or
// nothing when they took the device out.
func (one *exit) still() string {
	others := strings.Join(one.others(), andAlso)
	if others == "" || one.holds == nil && !one.Alone || one.holds != nil && one.holds.isAway {
		return ""
	}

	return "Until you say yes to a folder here, " + others + " keeps " + one.name + " in, and " +
		"takes what it writes: type no nh os switch there"
}

// stillThen is still, before more words.
func (one *exit) stillThen() string {
	if still := one.still(); still != "" {
		return still + ". "
	}

	return ""
}

// syncs runs the command of the secrets, as the person and on their terminal: it asks the
// passphrase of the key that opens the ones of this owner.
func (one *exit) syncs(ctx context.Context, owner string) error {
	copied, err := one.asks(ctx, "\nTo take it off, type where your copy of the key of ", owner,
		" is, as /run/media/you/KEYS/owner.age, or nothing to do it later: ")
	if err != nil || copied == "" {
		return err
	}
	if copied, err = filepath.Abs(copied); err != nil {
		return err
	}
	err = one.terminal(ctx, one.given.tree(), nix, "run", "path:.#secrets", "--", "sync", copied)
	if _, ended := errors.AsType[*exec.ExitError](err); ended {
		return nil
	}

	return err
}

// syncsAll closes each of these files, with the key of each of their owners in turn.
func (one *exit) syncsAll(ctx context.Context, open []reader) error {
	values := make([]string, 0, len(open))
	for _, file := range open {
		values = append(values, "  "+file.File+": "+strings.Join(file.Values, ", ")+"\n")
	}
	err := one.prints(
		"\nA key that is out still opens these secrets. Whoever has it keeps what it ",
		"could read, so once it is off write a new value for each:\n",
		strings.Join(values, ""),
	)
	if err != nil {
		return err
	}
	for _, owner := range ownersOf(open) {
		if err == nil {
			err = one.syncs(ctx, owner)
		}
	}

	return err
}

// tells gives a word to the program of the person, and reads its answer.
func (one *exit) tells(ctx context.Context, word string, says, hears any) error {
	input, err := json.Marshal(says)
	if err != nil {
		return err
	}
	told, err := one.given.asPerson(ctx, word, input)
	if err != nil {
		return stop(err.Error())
	}
	if err = json.Unmarshal(told, hears); err != nil {
		return fmt.Errorf("what the folder says: %w", err)
	}

	return nil
}

// terminal runs a program as the person, on their terminal and in a folder.
func (one *exit) terminal(ctx context.Context, folder string, words ...string) error {
	runs := exec.CommandContext(ctx, runsUnit, slices.Concat(unit("--pty"), []string{
		"--uid=" + one.given.Person, "--working-directory=" + folder,
		"--setenv=PATH=" + programs,
	}, words)...)
	runs.Stdin, runs.Stdout, runs.Stderr = os.Stdin, one.says, one.says

	return runs.Run()
}

// then is what comes once the device is out, and the way back.
func (one *exit) then() string {
	gone, others := "\n"+one.name+" is out", strings.Join(one.others(), ", ")
	switch {
	case !one.Begun && others != "":
		return gone + " of this folder, which still waits for the first visit of " + others +
			". Type this there too, or put that one out here if it is gone as well.\n"
	case !one.Begun:
		return gone + ". The history of the folder begins in some minutes.\n"
	case one.still() != "":
		gone += " here. " + one.still()
	case others != "" && one.holds == nil:
		gone += ". These take it by themselves as they meet this machine: " + others
	default:
	}
	if !one.isMachine() {
		return gone + ".\n"
	}

	return gone + ".\nTo bring its machine back, type in " + one.given.Folder +
		": git restore --source=" + one.Change[:shortest] + "~1 --staged --worktree " +
		notice.Typed(hosts+one.name) + "\n"
}

// unread is all that it said and nobody read, if anything.
func (one *exit) unread() error {
	if len(one.lost) == 0 {
		return nil
	}

	return stop("nobody read this, which it said:\n", strings.Join(one.lost, ""))
}

// updates gives the servers a version that lets the device in no more. In a folder with no
// history yet this machine may have no key that enters them: their owner lends one first.
func (one *exit) updates(ctx context.Context) error {
	servers := one.lets(one.Went)
	named := slices.Concat(servers, one.unsure())
	isSure := !one.Begun || one.since == "" || one.seen.Base != ""
	if isSure && len(named) == 0 {
		return nil
	}
	if ctx.Err() != nil {
		return one.again()
	}
	if !one.Begun {
		return one.prints(
			"\nIt may still enter ",
			strings.Join(named, ", "),
			", until you do \"Update a Server\" of README.md for each.\n",
		)
	}
	if err := one.restarts(ctx, servers); err != nil {
		return err
	}

	return errors.Join(one.rounds(ctx, servers), one.leaves())
}

// starts begins a look, which tells the others.
func (given *settings) starts(ctx context.Context) error {
	_, err := given.runs(ctx, nil, "systemctl", "start", "--no-block", "monad-folder.service")

	return err
}

// said is the words of Nix, or nothing.
func (hold *hold) said() string {
	if hold.says == "" {
		return ""
	}

	return notice.Quoted(hold.says) + "\n"
}

// ownersOf is the public half of each key that takes a reader off some files. They come in
// the order of their folders, which each file shares with its owner.
func ownersOf(files []reader) []string {
	owners := make([]string, 0, len(files))
	for _, file := range files {
		owners = append(owners, file.Owner)
	}

	return slices.Compact(owners)
}

// plain is a text with no letter that a terminal obeys, but the end of a line.
func plain(words ...string) string {
	lines := strings.Split(strings.Join(words, ""), "\n")
	for number, line := range lines {
		lines[number] = notice.Shown(line)
	}

	return strings.Join(lines, "\n")
}

// stop is an end with nothing left to do, in the words of the owner.
func stop(words ...string) error { return errors.New(plain(words...)) }

// unit is how systemd runs a program for one that waits, with that way in and out.
func unit(way string) []string {
	return []string{"--quiet", "--collect", "--wait", way, "--service-type=exec"}
}
