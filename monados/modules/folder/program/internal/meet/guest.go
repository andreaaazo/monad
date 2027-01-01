// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in meet.go.
package meet

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/tunnel"
)

const (
	// IsIn is what a device that lets a new one in tells it.
	IsIn = "in"

	inside = "let-in"
)

var (
	// ErrEarly says that no look of a new device has written its file yet.
	ErrEarly = errors.New("this device has not looked at its folder yet")
	// ErrGuest says that a guest was asked for something without a network connection.
	ErrGuest = errors.New("a new device answers a connection alone")
)

// guest says whether this device waits to be let in: its folder names others, as its ISO
// left it, it has no history yet, and none of them has told it that it is in. It is told
// again after a start: then the word may have come before the other opened its door.
func (meet *Meet) guest(among *among) bool {
	return among.outside() && !meet.told()
}

// outside says whether this device takes the history of the others, and has not yet.
func (among *among) outside() bool { return among.tip == "" && len(among.others) > 0 }

func (meet *Meet) told() bool {
	_, err := os.Stat(filepath.Join(meet.Run, inside))

	return !errors.Is(err, fs.ErrNotExist)
}

// waits asks for the tunnel in which a guest is found, once: it calls nobody.
func (meet *Meet) waits(among *among) error {
	last := meet.remember()
	age := time.Since(last.At)
	if tunnel.Up(meet.Root, meet.Interface) && age >= 0 && age < anew {
		return nil
	}

	return write(filepath.Join(meet.Run, asked),
		&Meeting{Guest: among.others[0].Meets, Peers: among.keys()})
}

// greets gives who comes through the tunnel what this device says of itself, and visits the
// others once one says that it is in.
func (meet *Meet) greets(ctx context.Context, among *among, from *os.File) error {
	opened, err := net.FileConn(from)
	if err != nil {
		return err
	}
	defer opened.Close() //nolint:errcheck // Its end is the one of this program.

	comes, isTCP := opened.(*net.TCPConn)
	if !isTCP {
		return ErrGuest
	}
	own, err := meet.own(ctx)
	if err != nil {
		return err
	}
	if own == nil {
		return ErrEarly
	}
	gives, err := own.Presents()
	if err != nil {
		return err
	}
	isIn, err := tunnel.Greet(comes, gives, IsIn)
	if err != nil || !isIn {
		return err
	}
	if failed := place.Write(filepath.Join(meet.Run, inside), nil, readable); failed != nil {
		return failed
	}

	return write(filepath.Join(meet.Run, asked), &Meeting{Peers: among.keys()})
}

// outsiders are what the owner reads of a device that is not in, or whose first visit has
// not come.
func (meet *Meet) outsiders(ctx context.Context, among *among) ([]notice.Notice, error) {
	if !meet.guest(among) {
		names := make([]string, 0, len(among.others))
		for _, one := range among.others {
			names = append(names, one.name)
		}

		return []notice.Notice{{
			Kind: notice.Outside, Text: "This machine is in, and waits for the first visit of " +
				strings.Join(names, " or ") + ": type there: nh os switch",
		}}, nil
	}
	own, err := meet.own(ctx)
	if err != nil || own == nil {
		return nil, err
	}
	said := make([]notice.Notice, 0, len(among.others))
	for _, one := range among.others {
		identity, identityErr := device.Identity(
			&device.Named{Device: one.Device, Name: one.name},
			own,
		)
		if identityErr != nil {
			return nil, identityErr
		}
		said = append(said, notice.Notice{
			Files: []string{device.Place(one.name)},
			Kind:  notice.Outside,
			Text: fmt.Sprintf(
				"This machine is not in your folder yet. On %s, on the same network, "+
					"type: sudo monad-folder let-in. Say yes there only if it shows %s",
				one.name,
				identity,
			),
		})
	}

	return said, nil
}

// own is what the folder says of this device, or nothing before its first look.
func (meet *Meet) own(ctx context.Context) (*device.Named, error) {
	here, err := meet.History.Here(ctx)
	if err != nil {
		return nil, err
	}
	file := device.Place(meet.Host)
	content, err := meet.History.Content(ctx, here, file)
	if err != nil || len(content) == 0 {
		return nil, err
	}
	one, err := device.Read(file, content)
	if err != nil {
		return nil, err
	}

	return &device.Named{Device: one, Name: meet.Host}, nil
}
