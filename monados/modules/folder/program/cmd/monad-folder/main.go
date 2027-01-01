// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package main keeps the folder of an owner's machines and people: its history, and the
// same on each of their devices.
//
//nolint:gosec,maintidx,wrapcheck // The names are of this program, and each error says them.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/meet"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/tunnel"
)

const (
	admitWord   = "admit"
	seekWord    = "seek"
	standsWord  = "stands"
	exitFailure = 1
	exitUsage   = 64
	files       = 0o600
	heldFile    = "held"
	holds       = 300_000
	letsIn      = "let-in"
	longest     = 9 * time.Minute
	reading     = 30 * time.Second
	slowest     = 3 * time.Minute
	lookWord    = "look"
	nix         = "nix"
	prefix      = "monad-folder: "
	reads       = 10_000
	stoppedWord = "stopped"
	traces      = 5_000
)

var (
	errKey = errors.New("the agent holds no key of this device, or more than one. " +
		"To see why, type: journalctl --unit monad-folder-key")
	errEnded = errors.New("it was stopped before its end")
	errUsage = errors.New(
		"usage, on a machine of your folder: sudo monad-folder let-in lets in the new one " +
			"that is near it, sudo monad-folder put-out <name> takes a device out",
	)
)

type settings struct {
	Agent  string `json:"agent"`
	Cache  string `json:"cache"`
	Folder string `json:"folder"`
	Host   string `json:"host"`
	Kept   string `json:"kept"`
	// Lib is the library of nixpkgs, which writes a file of data.
	Lib string `json:"lib"`
	// Meet is how this device meets the others, or nothing when it is alone.
	Meet *meeting `json:"meet"`
	// Meets holds the public half of the key by which the others meet it.
	Meets string `json:"meets"`
	// Opens holds the public half of the key that opens what others seal for this device.
	Opens  string `json:"opens"`
	Person string `json:"person"`
	Run    string `json:"run"`
	State  string `json:"state"`

	apart *syscall.SysProcAttr
	file  string
	root  string
	names []string

	// Carry is how this device enters the servers that carry the folder.
	Carry meet.Door `json:"carry"`
	// Enter is how it lets a new device in.
	Enter entering `json:"enter"`

	// Most is how long a state may take to be judged while an owner waits, and wait each answer of
	// Nix on it. The look has neither: it has the time of its unit.
	most, wait time.Duration
}

// entering is the way of a new device, which this one takes with no other in its folder too.
type entering struct {
	// Confined are the words by which systemd-run holds a word of the person as it does a look.
	Confined []string `json:"confined"`
	// Key is the file of the private key by which it meets the others.
	Key string `json:"key"`
	// Held is the file that one let-in at a time holds.
	Held string      `json:"held"`
	Door tunnel.Door `json:"door"`
	Wire tunnel.Wire `json:"wire"`
}

type meeting struct {
	// Called is where a call keeps whom it looked for.
	Called string `json:"called"`
	// Gives is the command that a device that enters runs.
	Gives string      `json:"gives"`
	Wire  tunnel.Wire `json:"wire"`
}

func main() {
	log.SetFlags(0)
	log.SetPrefix(prefix)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])

	stop()

	switch {
	case errors.Is(err, errUsage):
		log.Print(err)
		os.Exit(exitUsage)
	case err != nil:
		log.Print(plain(err.Error()))
		os.Exit(exitFailure)
	default:
	}
}

func run(ctx context.Context, words []string) error {
	const count = 2

	given := settings{}
	if len(words) > count && (words[1] == updatesWord ||
		words[1] == putsOut && len(words) == count+1) {
		words, given.names = words[:count], words[count:]
	}
	if len(words) != count {
		return errUsage
	}
	does, known := map[string]func(context.Context, *settings) error{
		admitWord: admit, approvesWord: approves, "call": call, "carry": carry,
		chooseWord: choose, "give": give, "hear": hear, leavesWord: leaves, letsIn: letIn,
		lookWord: looks, offersWord: offers, putsOut: putOut, putsWord: puts,
		readersWord: readers, resealsWord: reseals, seekWord: seek, standsWord: stands,
		stoppedWord: stops, updatesWord: updates, "visit": visit,
	}[words[1]]
	if !known {
		return errUsage
	}
	content, err := os.ReadFile(words[0])
	if err != nil {
		return fmt.Errorf("the settings: %w", err)
	}

	if err = json.Unmarshal(content, &given); err != nil {
		return fmt.Errorf("the settings do not read: %w", err)
	}

	given.apart, given.file, given.root = tunnel.Private(), words[0], root
	limited, end := given.lasts(ctx, words[1])
	defer end()

	return does(limited, &given)
}

// stopped is what systemd says of a look that could not say it: one that was killed, as
// past its memory, or that a fault of its own ended.
func stopped(code, status string) error {
	if code == "exited" && (status == "0" || status == strconv.Itoa(exitFailure)) {
		return nil
	}

	return fmt.Errorf("%w: %s, %s", errEnded, code, status)
}

// stops is the last word of the unit of a look.
func stops(_ context.Context, given *settings) error {
	why := stopped(os.Getenv("EXIT_CODE"), os.Getenv("EXIT_STATUS"))
	if why == nil {
		return nil
	}

	return look.Fail(given.State, why)
}

func key(ctx context.Context, agent string) (string, error) {
	adds := command.Command{Environment: []string{"SSH_AUTH_SOCK=" + agent}, Name: "ssh-add"}
	held, err := adds.Text(ctx, "-L")
	if ended, failed := errors.AsType[*command.EndError](err); failed && ended.Code == 1 {
		return "", errKey
	}
	if err != nil {
		return "", err
	}
	words := strings.Fields(held)
	if strings.Contains(held, "\n") || len(words) < 2 {
		return "", errKey
	}

	return words[0] + " " + words[1], nil
}

// looks is a look at the folder, then the request of a visit and of a round of the servers,
// whatever the look says.
func looks(ctx context.Context, given *settings) error {
	err := once(ctx, given)
	if errors.Is(ctx.Err(), context.Canceled) {
		return err
	}
	if err != nil {
		err = look.Fail(given.State, err)
	}
	one, openErr := given.carrier(ctx)
	if openErr != nil {
		return errors.Join(err, openErr)
	}
	if given.Meet != nil {
		err = errors.Join(err, one.Meet.Ask(ctx))
	}

	return errors.Join(err, one.Ask(ctx))
}

func once(ctx context.Context, given *settings) error {
	return given.holding(ctx, func(one *look.Look) error {
		if err := unlock(ctx, one.History, given.Run); err != nil {
			return err
		}
		carrier := given.carries(given.meet(one.History, one.Own.Signs))
		others, err := carrier.Meet.Notices(ctx)
		if err != nil {
			return err
		}
		servers, err := carrier.Notices(ctx)
		if err != nil {
			return err
		}
		one.Others = slices.Concat(others, servers)

		return one.Once(ctx)
	})
}

// holding does something with the folder while no other program of it works.
func (given *settings) holding(
	ctx context.Context,
	does func(one *look.Look) error,
) (err error) {
	release, err := place.Hold(filepath.Join(given.State, heldFile))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, release()) }()

	signs, err := key(ctx, given.Agent)
	if err != nil {
		return err
	}
	own := device.Device{Person: given.Person, Signs: signs}
	if own.Meets, err = public(given.Meets); err != nil {
		return err
	}
	if own.Opens, err = public(given.Opens); err != nil {
		return err
	}
	kept, err := given.history(ctx, signs)
	if err != nil {
		return err
	}

	return does(&look.Look{
		Folder:  given.Folder,
		History: kept,
		Host:    given.Host,
		Own:     own,
		State:   given.State,
		Judge:   given.judge(),
		Limits: look.Limits{
			Hold: holds,
			Read: reads,
			Told: traces,
			Wait: given.most,
		},
		Run: given.Run,
	})
}

// lasts is the time that a word has: what its owner answers has none, and a word of a put-out has
// it
// for each state that Nix judges, as its owner waits for a reason and not for an error.
func (given *settings) lasts(
	ctx context.Context,
	word string,
) (limited context.Context, end func()) {
	switch word {
	case chooseWord, letsIn, putsOut, updatesWord:
		return ctx, func() {}
	case approvesWord, leavesWord, offersWord, putsWord:
		given.most, given.wait = longest, slowest

		return ctx, func() {}
	default:
		return context.WithTimeout(ctx, longest)
	}
}

// public is the half of a key that the folder shows of this device.
func public(file string) (string, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("a key of this device: %w", err)
	}

	return strings.TrimSpace(string(content)), nil
}

// unlock clears what a power cut left, at the first look after a start: run is empty then.
func unlock(ctx context.Context, kept *history.History, run string) error {
	mark := filepath.Join(run, "unlocked")
	if _, err := os.Stat(mark); err == nil {
		return nil
	}
	if err := kept.Unlock(ctx); err != nil {
		return err
	}
	if err := os.WriteFile(mark, nil, files); err != nil {
		return fmt.Errorf("the mark of the first look: %w", err)
	}

	return nil
}
