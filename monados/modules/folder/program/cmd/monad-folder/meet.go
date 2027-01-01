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

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/meet"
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
	links, err := tunnel.Links(root)
	if err == nil {
		private := filepath.Join(os.Getenv("CREDENTIALS_DIRECTORY"), "key")
		err = given.Meet.Wire.Make(ctx, root, private)
	}
	if err != nil {
		return err
	}

	return tunnel.Call(ctx, &given.Meet.Wire, links, asked.Peers, given.Meet.Called)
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
	return &meet.Meet{
		Address: func(public string) string { return given.Meet.Wire.Address(public).String() },
		Agent:   given.Agent, Called: given.Meet.Called, History: kept, Host: given.Host,
		Interface: given.Meet.Wire.Interface, Key: signs, Port: given.Meet.Wire.Port, Root: root,
		Run: given.Run, State: given.State,
	}
}

// open is this device among the others.
func (given *settings) open(ctx context.Context) (*meet.Meet, error) {
	if given.Meet == nil {
		return nil, errAlone
	}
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
