// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in wire.go.
package tunnel

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const life = "1m"

var (
	// ErrMuch says that who answers gives more than a device does.
	ErrMuch = errors.New("who answers gives more than a new device does")
	// ErrMute says that who answers does not talk as a device does.
	ErrMute = errors.New("who answers does not talk as a new device does")
	// ErrNobody says that no new device answers.
	ErrNobody = errors.New("no new device answers")
	// ErrOther says that another machine answers than the one of before.
	ErrOther = errors.New("another machine answers in the place of the new device")
	// ErrTwo says that more than one machine answers as the new device.
	ErrTwo = errors.New("more than one machine answers as the new device")

	near = regexp.MustCompile(`\bfe[89ab][0-9a-f]:[0-9a-f:.]+`)
)

// Door is where a device that is in meets one that is not yet: an interface of its own, in a
// network that ends with the program, for some seconds.
type Door struct {
	// Interface is its name.
	Interface string `json:"interface"`
	// Table is the one of nftables that holds the two sets.
	Table string `json:"table"`
	// Open is the set of the ports that are open, each for a time.
	Open string `json:"open"`
	// Heard is the set of who sent something to them.
	Heard string `json:"heard"`
	// Port is where it listens.
	Port int `json:"port"`
}

// Errand is what a program goes to do behind the door.
type Errand struct {
	// Key is the file of the private key of this device.
	Key string `json:"key"`
	// Says is told to the new device, once it gave what this one wants.
	Says string `json:"says"`
	// Links are the networks to look on.
	Links []Link `json:"links"`
	// Publics are the keys of the devices that are in: the new one is a guest of one of them.
	Publics []string `json:"publics"`
	// Wants is what the new device gave before, or nothing the first time.
	Wants []byte `json:"wants"`
	// Door is the one that it goes through.
	Door Door `json:"door"`
	// Wire is where the new device is.
	Wire Wire `json:"wire"`
	// Each is how long it waits for an answer to each call.
	Each time.Duration `json:"each"`
}

// Answer is what the errand brings back.
type Answer struct {
	// From is the address of the new device on its network.
	From string `json:"from"`
	// Why is the word of whyNot for an errand that found no device, or none.
	Why string `json:"why"`
	// Gave is what it says of itself, as a stranger would.
	Gave []byte `json:"gave"`
}

// Private is a program with a network of its own, that ends when this one does.
func Private() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Cloneflags: syscall.CLONE_NEWNET, Pdeathsig: syscall.SIGKILL}
}

// Send starts the program that does the errand, makes the interface in its network, and opens
// the port until it ends: when nobody closes it, the kernel does, in a minute.
func (door *Door) Send(ctx context.Context, errand *Errand, goes *exec.Cmd) (*Answer, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	printed, from, err := door.goes(ctx, errand, goes)
	if err != nil {
		return nil, err
	}

	return answered(printed, from)
}

// goes runs the errand in its program, and is what it printed and who answered.
func (door *Door) goes(
	ctx context.Context,
	errand *Errand,
	goes *exec.Cmd,
) (printed []byte, from []string, err error) {
	var out, said bytes.Buffer

	errand.Door, errand.Each = *door, time.Second
	asked, err := json.Marshal(errand)
	if err != nil {
		return nil, nil, err
	}
	waits, err := goes.StdinPipe()
	if err != nil {
		return nil, nil, err
	}
	goes.Stdout, goes.Stderr = &out, &said
	if failed := goes.Start(); failed != nil {
		return nil, nil, failed
	}
	err = door.opens(ctx, goes.Process.Pid)
	if err == nil {
		_, err = waits.Write(asked)
	}
	err = errors.Join(err, waits.Close())
	if ended := goes.Wait(); ended != nil && err == nil {
		err = fmt.Errorf("%w: %s", ended, strings.TrimSpace(said.String()))
	}
	from, listErr := door.guests(ctx)
	err = errors.Join(err, listErr, door.set(context.WithoutCancel(ctx), ""))
	if err != nil {
		return nil, nil, err
	}

	return out.Bytes(), from, nil
}

// guests are the addresses that answered.
func (door *Door) guests(ctx context.Context) ([]string, error) {
	listed, err := run(nft).Text(ctx, "list set "+door.Table+" "+door.Heard)

	return near.FindAllString(listed, -1), err
}

// opens makes the interface in the network of the program, then opens the port.
func (door *Door) opens(ctx context.Context, program int) error {
	_, err := run("ip").Text(ctx, card, adds, named, door.Interface, "netns",
		strconv.Itoa(program), kind, wireguard)
	if err != nil {
		return err
	}

	return door.set(ctx, "add element %s { %d timeout "+life+" }; flush set "+
		door.Table+" "+door.Heard)
}

// answered reads what the errand printed, when one machine alone answered.
func answered(printed []byte, from []string) (*Answer, error) {
	answer := &Answer{}
	if err := json.Unmarshal(printed, answer); err != nil {
		return nil, fmt.Errorf("what the new device gave: %w", err)
	}
	if answer.From != "" {
		from = append(from, answer.From)
	}
	slices.Sort(from)
	if len(slices.Compact(from)) > 1 {
		return nil, ErrTwo
	}
	if why := whyNot(answer.Why); why != nil {
		return nil, why
	}

	return answer, nil
}

// whyNot is the error that a word of an answer stands for, or nothing.
func whyNot(word string) error {
	switch word {
	case wordMuch:
		return ErrMuch
	case wordMute:
		return ErrMute
	case wordNobody:
		return ErrNobody
	case wordOther:
		return ErrOther
	default:
		return nil
	}
}

// set closes the port, then does what follows with it.
func (door *Door) set(ctx context.Context, then string) error {
	does := fmt.Sprintf("destroy element %s %s { %d }", door.Table, door.Open, door.Port)
	if then != "" {
		does += "; " + fmt.Sprintf(then, door.Table+" "+door.Open, door.Port)
	}
	_, err := run(nft).Text(ctx, does)

	return err
}
