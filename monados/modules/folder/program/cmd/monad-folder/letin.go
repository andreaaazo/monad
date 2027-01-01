// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx,wrapcheck // As in main.go.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/tunnel"
)

const (
	isIn = "in"
	yes  = "yes"

	noNetwork = "this machine is on no network: turn its Wi-Fi on, or join the two machines with " +
		"a cable. Nothing is changed"
	nobody = "no new machine answers. Two minutes after its first start its terminals say that " +
		"it waits to be let in: if it does, put both on the same network. A Wi-Fi may keep its " +
		"machines apart: then join them with a cable. If its terminals name a device that you " +
		"put out, type there: sudo monad-folder put-out <name>, then restart it. If it still " +
		"does not answer, build its ISO again here, and install it again. Nothing is changed"
	two = "more than one machine answers as the new one: turn the others off, and type this " +
		"again. With no other there, someone on this network answers in its place: join the two " +
		"with a cable. Nothing is changed"
	stranger = "what answers is no new machine of this version of monadOS: build its ISO again " +
		"on this machine. Nothing is changed"
	differ = "nothing is changed. If the two were not the same, build the ISO of the new machine " +
		"again here, and install it again: with an older one they differ, and with a machine " +
		"that answers in its place too"
	unheard = "%s is in, but it did not hear it: leave it on, and type this again"
)

var (
	errNo      = errors.New(differ)
	errSlept   = errors.New("this machine slept meanwhile: type this again")
	errStopped = errors.New("stopped: nothing is changed")
	errTwice   = errors.New(
		"another let-in or put-out is open on this machine: answer it, or end it",
	)
	errRoot = errors.New("it needs root: type sudo monad-folder let-in")
)

// standing is what root knows of the folder, which it never reads itself.
type standing struct {
	// Devices is the file of each device, by its name.
	Devices map[string][]byte `json:"devices"`
	// Name is this machine.
	Name string `json:"name"`
}

// entrance is a new device on its way in.
type entrance struct {
	given  *settings
	stands *standing
	own    *device.Named
	says   io.Writer
	hears  io.Reader
	links  []tunnel.Link
}

// letIn finds the new device near this one, asks its owner one word, and lets it in. A stop
// after that word waits until the device is in.
func letIn(ctx context.Context, given *settings) error {
	if os.Geteuid() != 0 {
		return errRoot
	}

	return given.enters(ctx, os.Stdin, os.Stdout)
}

func (given *settings) enters(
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

	one, err := given.entrance(ctx, hears, says)
	if err != nil {
		return err
	}
	//nolint:errcheck,revive // To a person.
	fmt.Fprintln(says, "Looking for the new machine, some seconds.")

	said, err := one.seek(ctx, "", nil)
	if err != nil {
		return err
	}
	comes, err := device.Presented(said)
	if err != nil {
		return errors.New(stranger) //nolint:err113 // The words are for the owner.
	}
	if refusal := one.asks(ctx, comes); refusal != nil {
		return refusal
	}
	if _, err = given.asPerson(context.WithoutCancel(ctx), admitWord, said); err != nil {
		return err
	}
	if _, err = one.seek(ctx, isIn, said); err != nil {
		return fmt.Errorf(unheard, comes.Name) //nolint:err113 // The words are for the owner.
	}

	return one.ends(ctx, comes)
}

// asks shows who comes, and wants a yes, but for one that its owner has let in already.
func (one *entrance) asks(ctx context.Context, comes *device.Named) error {
	content, err := comes.Content()
	if err != nil {
		return err
	}
	before := one.stands.Devices[comes.Name]
	switch {
	case comes.Name == one.stands.Name:
		//nolint:err113 // The words are for the owner.
		return fmt.Errorf("the new machine is named %s, as this one: give it another name, and "+
			"install it again. Nothing is changed", comes.Name)
	case bytes.Equal(before, content):
		return nil
	}
	identity, err := device.Identity(one.own, comes)
	if err != nil {
		return err
	}
	again := ""
	if before != nil {
		again = "\n" + comes.Name +
			" was in with other keys, as before a new installation: they go out."
	}
	//nolint:errcheck,revive // As above.
	fmt.Fprintf(
		one.says,
		"\n%s wants to come in, used by %s.%s\n\n  %s\n\n"+
			"Say yes only if a terminal of %s, on its own screen, says the same.\n"+
			"Let it in? Type yes: ",
		comes.Name,
		comes.Person,
		again,
		identity,
		comes.Name,
	)
	word, err := typed(ctx, one.hears)
	if errors.Is(err, context.Canceled) {
		return errStopped
	}
	if err != nil {
		return err
	}
	if word != yes {
		return errNo
	}

	return nil
}

// ends starts a look, which tells the others, and says what is left to do.
func (one *entrance) ends(ctx context.Context, comes *device.Named) error {
	if err := one.given.starts(ctx); err != nil {
		return err
	}
	then := "The two folders become one in some minutes."
	if one.given.Meet == nil {
		then = "This machine opens its door to it at its next version. Type now, without sudo: " +
			"nh os switch"
	}
	_, err := fmt.Fprintf(one.says, "\n%s is in. %s\n", comes.Name, then)

	return err
}

// awake begins to watch, and says later whether the machine slept meanwhile: on another
// network then, it may have asked who it did not mean to. The time since its start goes on in a
// sleep, the one that a program measures does not.
func awake(root string) (slept func() bool, err error) {
	const doubt = 2 * time.Second

	begun := time.Now()
	since, err := uptime(root)
	if err != nil {
		return nil, err
	}

	return func() bool {
		now, readErr := uptime(root)

		return readErr != nil || now-since-time.Since(begun) > doubt
	}, nil
}

// uptime is the time since the start of the machine.
func uptime(root string) (time.Duration, error) {
	content, err := os.ReadFile(filepath.Join(root, "proc", "uptime"))
	if err != nil {
		return 0, err
	}

	return time.ParseDuration(strings.SplitN(string(content), " ", 2)[0] + "s")
}

// publics are the keys by which the devices that are in are met, in order.
func (one *entrance) publics() []string {
	publics := make([]string, 0, len(one.stands.Devices))
	for name, content := range one.stands.Devices {
		if read, err := device.Read(device.Place(name), content); err == nil && read.Meets != "" {
			publics = append(publics, read.Meets)
		}
	}
	slices.Sort(publics)

	return publics
}

// seek goes behind the door, in a program with a network of its own.
func (one *entrance) seek(ctx context.Context, says string, wants []byte) ([]byte, error) {
	publics := one.publics()
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	goes := exec.CommandContext(ctx, self, one.given.file, seekWord)
	goes.SysProcAttr = one.given.apart
	slept, err := awake(one.given.root)
	if err != nil {
		return nil, err
	}
	answer, err := one.given.Enter.Door.Send(ctx, &tunnel.Errand{
		Key: one.given.Enter.Key, Links: one.links, Publics: publics, Says: says, Wants: wants,
		Wire: one.given.Enter.Wire,
	}, goes)
	if slept() {
		return nil, errSlept
	}
	if err != nil {
		return nil, refused(err)
	}

	return answer.Gave, nil
}

// refused is why the errand found no device, as the owner reads it.
func refused(err error) error {
	for known, words := range map[error]string{
		tunnel.ErrMuch: stranger, tunnel.ErrMute: stranger, tunnel.ErrNobody: nobody,
		tunnel.ErrOther: two, tunnel.ErrTwo: two,
	} {
		if errors.Is(err, known) {
			return errors.New(words) //nolint:err113 // The words are for the owner.
		}
	}

	return err
}

// entrance asks the folder how it stands, before anything opens.
func (given *settings) entrance(
	ctx context.Context,
	hears io.Reader,
	says io.Writer,
) (*entrance, error) {
	told, err := given.asPerson(ctx, standsWord, nil)
	if err != nil {
		return nil, err
	}
	one := &entrance{given: given, hears: hears, says: says, stands: &standing{}}
	if err = json.Unmarshal(told, one.stands); err != nil {
		return nil, fmt.Errorf("how the folder stands: %w", err)
	}
	own, err := device.Read(device.Place(one.stands.Name), one.stands.Devices[one.stands.Name])
	if err != nil {
		return nil, err
	}
	one.own = &device.Named{Device: own, Name: one.stands.Name}
	if one.links, err = tunnel.Links(given.root); err != nil {
		return nil, err
	}
	if len(one.links) == 0 {
		return nil, errors.New(noNetwork) //nolint:err113 // The words are for the owner.
	}

	return one, nil
}

// asPerson runs a word of this program as the person, while their agent holds the key of the
// device, held as the look is: root reads no file of theirs, and leaves none. It may come right
// after another one, as systemd stops that agent: its job takes the place of the stop.
func (given *settings) asPerson(ctx context.Context, word string, input []byte) ([]byte, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}

	words := slices.Concat(unit("--pipe"), []string{
		"--job-mode=replace",
		"--setenv=PATH",
		"--property=Requires=monad-folder-key.service",
		"--property=After=monad-folder-key.service",
	}, given.Enter.Confined, []string{self, given.file, word})

	return given.runs(ctx, input, runsUnit, words...)
}

// runs is what a program prints; what it says goes to the owner as it is. The keys Ctrl and C
// reach this program alone: it says when to stop the other.
func (*settings) runs(
	ctx context.Context,
	input []byte,
	name string,
	words ...string,
) ([]byte, error) {
	var said strings.Builder

	runs := exec.CommandContext(ctx, name, words...)
	runs.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	runs.Stdin, runs.Stderr = bytes.NewReader(input), &said
	printed, err := runs.Output()
	if _, failed := errors.AsType[*exec.ExitError](err); failed && said.Len() > 0 {
		//nolint:err113 // The words are of the program that failed.
		return nil, errors.New(strings.TrimPrefix(strings.TrimSpace(said.String()), prefix))
	}

	return printed, err
}

// admit is the word of the owner, in the history: root gives the new device on the input.
func admit(ctx context.Context, given *settings) error {
	said, err := io.ReadAll(os.Stdin)
	if err != nil {
		return err
	}
	comes, err := device.Presented(said)
	if err != nil {
		return err
	}

	return given.holding(ctx, func(one *look.Look) error { return one.Lets(ctx, comes) })
}

// seek is the errand behind the door.
func seek(ctx context.Context, _ *settings) error { return tunnel.Seek(ctx, os.Stdin, os.Stdout) }

// stands says how the folder stands, or why it takes no word now.
func stands(ctx context.Context, given *settings) error {
	return given.holding(ctx, func(one *look.Look) error {
		state, err := one.Stands(ctx)
		if err != nil {
			return err
		}
		devices, err := devicesOf(ctx, one, state)
		if err != nil {
			return err
		}

		return json.NewEncoder(os.Stdout).Encode(&standing{Name: given.Host, Devices: devices})
	})
}

// devicesOf is the file of each device in a state, by its name.
func devicesOf(ctx context.Context, one *look.Look, state string) (map[string][]byte, error) {
	files, err := one.History.Files(ctx, state)
	if err != nil {
		return nil, err
	}
	devices := make(map[string][]byte)
	for _, file := range files {
		if name := device.Name(file); name != "" {
			if devices[name], err = one.History.Content(ctx, state, file); err != nil {
				return nil, err
			}
		}
	}

	return devices, nil
}

// typed is one line of a person, unless they stop the program first.
func typed(ctx context.Context, hears io.Reader) (string, error) {
	type line struct {
		err  error
		word string
	}

	came := make(chan line, 1)
	go func() {
		word, err := bufio.NewReader(hears).ReadString('\n')
		if errors.Is(err, io.EOF) {
			err = nil
		}
		came <- line{err: err, word: strings.TrimSpace(word)}
	}()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case read := <-came:
		return read.word, read.err
	}
}
