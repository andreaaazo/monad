// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package meet makes this device and the others of its owner visit each other: each takes
// what the others give, and nobody writes on another.
//
//nolint:gosec,maintidx,wrapcheck // The names are of this program, and each error says them.
package meet

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"syscall"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/tunnel"
)

const (
	anew     = time.Hour
	asked    = "meeting.json"
	because  = "%s: %w"
	largest  = 64 << 10
	long     = 7 * 24 * time.Hour
	private  = 0o600
	readable = 0o644
	seen     = "visits.json"
)

// ErrRequest says that the file of a request holds none.
var ErrRequest = errors.New("what was asked does not read")

var machine = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9_-]{0,61}[A-Za-z0-9])?$`)

// Meet is this device among the others of its owner.
type Meet struct {
	// History is the one of the folder.
	History *history.History
	// Address is where another device is, by its key.
	Address func(public string) string
	// Agent is the socket of the agent that holds the key of this device.
	Agent string
	// Called is where the call keeps whom it looked for.
	Called string
	// Host is this machine.
	Host string
	// Interface is the one that the others are behind.
	Interface string
	// Key is the public half of the key of this device.
	Key string
	// Root is the one of the system.
	Root string
	// Run is where a visit is asked for.
	Run string
	// State is where the program keeps what it saw.
	State string
	// Port is where the others give.
	Port int
}

// Meeting is what a visit asks of the call before it.
type Meeting struct {
	// Guest is the key of the device whose guest this one is, while it waits to be let in.
	Guest string `json:"guest,omitempty"`
	// Peers are the keys of the others.
	Peers []string `json:"peers"`
	// Back says that it only gives back the visit of another, which gives back none.
	Back bool `json:"back"`
}

// visits is what the last visits found.
type visits struct {
	At time.Time `json:"at"`
	// Failed is why nothing came from a device that is there.
	Failed map[string]string    `json:"failed"`
	Heard  map[string]time.Time `json:"heard"`
	Told   string               `json:"told"`
	Missed []string             `json:"missed"`
	// Closed says that this machine had no tunnel to look for the others.
	Closed bool `json:"closed"`
}

// among is what the folder says of the other devices.
type among struct {
	// The tip is the last change that they are given, or nothing before the first.
	tip    string
	others []other
	// Servers only carry the folder, sealed.
	servers []other
	// Opens are the keys of the others that open what is sealed for them.
	opens []string
	// Marks names each other device that writes, by the mark of its key, and signs is that key,
	// by its name.
	marks, signs map[string]string
	// Unread is why this machine does not know who gets nothing: then nobody gets anything.
	unread error
	// Wrong is what the owner has to know of them.
	wrong []notice.Notice
	// Holds says that one of them gets nothing, though it is in the folder.
	holds bool
}

// other is another device that this one meets.
type other struct {
	*device.Device

	name string
	// IsShut says that another one put it out: it is heard, and gets nothing.
	isShut bool
}

// Begin takes what was asked, so that what is asked from now on starts another visit.
func Begin(ctx context.Context, run string) (*Meeting, error) {
	file := filepath.Join(run, asked)
	meeting, err := Asked(file)

	return meeting, errors.Join(err, done(ctx, file))
}

// Asked reads what was asked. Who reads it may have rights that the person who wrote it
// has not: so it follows no link, waits for nobody, and repeats nothing of a file that is
// no request.
func Asked(file string) (*Meeting, error) {
	opened, err := os.OpenFile(file, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, fmt.Errorf("what was asked: %w", err)
	}
	defer opened.Close() //nolint:errcheck // It was only read.

	meeting := &Meeting{}
	content, err := io.ReadAll(io.LimitReader(opened, largest))
	if err != nil || json.Unmarshal(content, meeting) != nil {
		return nil, ErrRequest
	}

	return meeting, nil
}

// Ask asks for a visit when there is a need for one: a change that the others do not
// have, a network where they were not looked for, or an hour without any. One that gets nothing
// here is not let in to say that it has news, so then it is ten minutes.
func (meet *Meet) Ask(ctx context.Context) error {
	among, err := meet.among(ctx)
	if err != nil || len(among.others) == 0 {
		return err
	}
	if meet.guest(among) {
		return meet.waits(among)
	}
	links, err := tunnel.Links(meet.Root)
	if err != nil {
		return err
	}
	last, peers, limit := meet.remember(), among.keys(), anew
	if slices.ContainsFunc(among.others, func(one other) bool { return one.isShut }) {
		limit = again
	}
	age := time.Since(last.At)
	if last.Told == among.tip && age >= 0 && age < limit &&
		!tunnel.Remember(meet.Called).Unasked(links, peers) {
		return nil
	}

	return write(filepath.Join(meet.Run, asked), &Meeting{Peers: peers})
}

// Notices are the devices that the owner believes alike, and that this one does not hear.
func (meet *Meet) Notices(ctx context.Context) ([]notice.Notice, error) {
	among, err := meet.among(ctx)
	if err != nil {
		return nil, err
	}
	last, said := meet.heard(), among.wrong
	if last.Closed && len(among.others) > 0 {
		return append(said, notice.Notice{
			Kind: notice.Failed,
			Text: "This machine cannot look for its other devices, so its folder may differ from " +
				"theirs. Another WireGuard on port 51820 is the usual reason; to read it, type: " +
				"journalctl --unit monad-folder-call --lines 5",
		}), nil
	}
	if among.outside() {
		late, lateErr := meet.outsiders(ctx, among)

		return append(said, late...), lateErr
	}
	for _, one := range among.others {
		if why := last.Failed[one.name]; why != "" {
			said = append(said, silent(device.Place(one.name), "This machine hears "+one.name+
				", but takes nothing from it: "+why)...)
		}
		heard := last.Heard[one.name]
		if slices.Contains(last.Missed, one.name) && time.Since(heard) > long {
			said = append(said, silent(device.Place(one.name), unheard(one.name, heard))...)
		}
	}

	return said, nil
}

// among reads the other devices in the last change that they are given; a folder with no
// history yet says them itself.
func (meet *Meet) among(ctx context.Context) (*among, error) {
	tips, err := meet.History.Tips(ctx)
	if err != nil {
		return nil, err
	}
	shuts, unread := place.Shuts(meet.State)
	found := &among{
		unread: unread,
		marks:  make(map[string]string), signs: make(map[string]string), tip: tips.Shared,
	}
	if state := tips.Shared; state != "" {
		return found, meet.read(ctx, state, shuts, found)
	}
	here, err := meet.History.Here(ctx)
	if err != nil {
		return nil, err
	}

	return found, meet.read(ctx, here, shuts, found)
}

// heard is what the last visits found, with the devices that a server brought since.
func (meet *Meet) heard() *visits {
	last := meet.remember()
	for name, left := range meet.recall().Heard {
		if left.After(last.Heard[name]) {
			last.Heard[name] = left
		}
	}

	return last
}

// read adds each other device of a state of the folder.
func (meet *Meet) read(ctx context.Context, state string, shuts *place.Shut, found *among) error {
	files, err := meet.History.Files(ctx, state)
	if err != nil {
		return err
	}
	for _, file := range files {
		name := device.Name(file)
		if name == "" || name == meet.Host {
			continue
		}
		content, contentErr := meet.History.Content(ctx, state, file)
		if contentErr != nil {
			return contentErr
		}
		one, wrong := judge(files, file, name, content)
		found.wrong = append(found.wrong, wrong...)
		if one != nil {
			found.add(other{Device: one, name: name, isShut: shuts.Has(name, one.Key())})
		}
	}

	return nil
}

// remember is what the last visits found. What does not read is nothing: it costs one
// visit more.
func (meet *Meet) remember() *visits {
	last := &visits{}

	content, err := os.ReadFile(filepath.Join(meet.State, seen))
	if err != nil || json.Unmarshal(content, last) != nil {
		last = &visits{}
	}
	if last.Heard == nil {
		last.Heard = make(map[string]time.Time)
	}

	return last
}

// unheard is what to do about a device that was not heard for long, or never.
func unheard(name string, heard time.Time) string {
	if heard.IsZero() {
		return "This machine has never heard " + name + ". Turn it on, on the same network, and " +
			"type here: sudo monad-folder let-in"
	}

	return "This machine last heard " + name + " on " + heard.Format(time.DateOnly) +
		": their folders may differ since. Turn both on, on the same network, or join " +
		"them with a cable."
}

func (meet *Meet) waiting() bool {
	_, err := os.Stat(filepath.Join(meet.Run, asked))

	return !errors.Is(err, fs.ErrNotExist)
}

// add takes a device for what each of its keys says that it does.
func (among *among) add(one other) {
	if one.Address != "" {
		among.servers = append(among.servers, one)
	}
	if one.Meets != "" {
		among.others = append(among.others, one)
	}
	if one.Opens != "" && !one.isShut {
		among.opens = append(among.opens, one.Opens)
	}
	among.holds = among.holds || one.isShut
	if one.Signs != "" {
		among.marks[mark(one.Signs)], among.signs[one.name] = one.name, one.Signs
	}
}

// keys are the ones by which the others are met.
func (among *among) keys() []string {
	peers := make([]string, 0, len(among.others))
	for _, one := range among.others {
		peers = append(peers, one.Meets)
	}
	slices.Sort(peers)

	return peers
}

// knows says that these are all the devices of the folder. Without its history this one cannot
// tell, nor while the file of another does not read, as one of a newer version: then no file on a
// server is of nobody.
func (among *among) knows() bool { return among.tip != "" && len(among.wrong) == 0 }

// judge is the device of a file, unless none can meet it, and what to say of it.
func judge(
	files []string,
	file, name string,
	content []byte,
) (one *device.Device, wrong []notice.Notice) {
	one, err := device.Read(file, content)
	switch {
	case err != nil:
		return nil, silent(file, "This machine cannot meet "+name+": "+err.Error())
	case !machine.MatchString(name):
		return nil, silent(file, "This machine cannot meet "+name+": no machine has such a name")
	case one.Meets == "":
		return one, nil
	case !slices.Contains(files, "people/"+one.Person+"/person.nix"):
		return one, silent(file, "This machine meets "+name+", but "+file+" says that "+
			one.Person+" uses it, who is not in people/")
	default:
		return one, nil
	}
}

// done takes away the file of a request, so that the next one starts its unit again. One that
// stays would start it at once, for ever: then it waits a minute.
func done(ctx context.Context, file string) error {
	err := os.Remove(file)
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	select {
	case <-ctx.Done():
	case <-time.After(time.Minute):
	}

	return err
}

func write(file string, what any) error {
	content, err := json.Marshal(what)
	if err != nil {
		return fmt.Errorf(because, file, err)
	}

	return place.Write(file, content, readable)
}

func silent(file, text string) []notice.Notice {
	return []notice.Notice{{Files: []string{file}, Kind: notice.Silent, Text: text}}
}
