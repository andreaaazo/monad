// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // As in main.go.
package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/meet"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/tunnel"
)

const root = "/"

var errAlone = errors.New("this device meets no other")

// call finds the others that the meeting names. It reads nothing else of the person.
func call(ctx context.Context, given *settings) error {
	if given.Meet == nil {
		return errAlone
	}
	asked, err := meet.Asked(filepath.Join(given.Run, "meeting.json"))
	if err != nil {
		return err
	}
	links, err := tunnel.Links(given.root)
	if err == nil {
		err = given.stands(ctx, asked.Guest)
	}
	if err != nil {
		return err
	}
	if asked.Guest != "" {
		links = nil
	}

	return tunnel.Call(ctx, &given.Meet.Wire, links, asked.Peers, given.Meet.Called)
}

// stands makes the tunnel with the key of this device, or with the one of a guest, which is
// no secret, while it waits to be let in.
func (given *settings) stands(ctx context.Context, guest string) error {
	file := filepath.Join(os.Getenv("CREDENTIALS_DIRECTORY"), "key")
	if guest != "" {
		err := device.CheckMeets(guest)
		if err != nil {
			return err
		}
		private, _, err := tunnel.Guest(guest)
		if err != nil {
			return err
		}
		file = filepath.Join(filepath.Dir(given.Meet.Called), "guest")
		if failed := place.Write(file, []byte(private+"\n"), files); failed != nil {
			return failed
		}
	}

	return given.Meet.Wire.Make(ctx, given.root, file)
}

func give(ctx context.Context, given *settings) error {
	one, err := given.open(ctx)
	if err != nil {
		return err
	}

	return one.Give(ctx, os.Getenv("SSH_ORIGINAL_COMMAND"))
}

func hear(ctx context.Context, given *settings) error {
	one, err := given.open(ctx)
	if err != nil {
		return err
	}

	return one.Hear(ctx, given.Meet.Gives, os.Getenv("RUNTIME_DIRECTORY"))
}

// visit begins before all that may fail, or the same request would start it again.
func visit(ctx context.Context, given *settings) error {
	if given.Meet == nil {
		return errAlone
	}
	meeting, err := meet.Begin(ctx, given.Run)
	if err != nil {
		return err
	}
	one, err := given.open(ctx)
	if err != nil {
		return err
	}

	return one.Visit(ctx, meeting)
}

func (given *settings) history(ctx context.Context, signs string) (*history.History, error) {
	return history.Open(ctx, &history.Settings{
		Agent: given.Agent, Folder: given.Folder, Git: "git", Key: signs, Keygen: "ssh-keygen",
		Name: given.Host, Place: filepath.Join(given.State, "history"),
	})
}

func (given *settings) meet(kept *history.History, signs string) *meet.Meet {
	one := &meet.Meet{
		Agent: given.Agent, History: kept, Host: given.Host, Key: signs, Root: root,
		Run: given.Run, State: given.State,
	}
	if with := given.Meet; with != nil {
		one.Address = func(public string) string { return with.Wire.Address(public).String() }
		one.Called, one.Interface, one.Port = with.Called, with.Wire.Interface, with.Wire.Port
	}

	return one
}

// open is this device among the others.
func (given *settings) open(ctx context.Context) (*meet.Meet, error) {
	if given.Meet == nil {
		return nil, errAlone
	}

	return given.device(ctx)
}

// device is this device, whether it meets others or not.
func (given *settings) device(ctx context.Context) (*meet.Meet, error) {
	signs, err := key(ctx, given.Agent)
	if err != nil {
		return nil, err
	}
	kept, err := given.history(ctx, signs)
	if err != nil {
		return nil, err
	}

	return given.meet(kept, signs), nil
}
