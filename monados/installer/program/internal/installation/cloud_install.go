// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; walk names the step that failed.
package installation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"path"
	"strings"
)

const devicesFolder = "devices"

const beginAgain = `
Leave the server on, and run again:
  cloud install %[1]s %[2]s
It waits for what still runs there, then begins from the first question, and shows another
passphrase. Keep every paper until it says Done: what opens the disk is the last passphrase that
was shown before you typed %[1]s. If the server was restarted since then, start its rescue system
on the page of the provider, and run this before:
  cloud reach %[3]s %[2]s`

const lostFormat = `If you had not typed %[1]s yet, this run left the disk of the server as it was.
If you had, what it held is lost, and nothing starts from it yet.` + beginAgain

const heldCloudFormat = "No disk of the server was erased. On the page of the provider, do what" +
	" monad-disk-clear\nsays above, then run:\n  cloud reach %[3]s %[2]s\n" +
	"  cloud install %[1]s %[2]s"

const erasedCloudFormat = `What the disk of the server held is lost, and nothing starts from it
yet.` + beginAgain

const unknownFormat = `%[1]s may be whole on the disk of the server, or not yet: its start is
written last. To see, restart the server on the page of the provider and open its console there.
When it asks for a passphrase, %[1]s is installed, and the last one shown opens it: go on from
step 7 of "Install a Server in the Cloud", in installer/README.md. This is its identity:
  %[4]s
To begin again, do not restart it.` + beginAgain

const installedFormat = `%[1]s is installed. When the console of the server asks for no passphrase,
restart the server on the page of the provider.`

const nextCloudFormat = `
Done. %[1]s is installed, and restarts now. The log of this installation is kept there, in %[5]s.
  identity of %[1]s: %[4]s

1. Open the console of the server on the page of the provider, and leave the menu that it shows
   first. When it asks for the passphrase and writes nothing more, type the 64 letters, with no
   space. Nobody sees them, and a wrong one asks again. The server waits there after every restart.
   If the console shows the rescue system, turn that off on the page first, and restart.
2. Run: ssh %[3]s@%[2]s
   Answer yes only if it shows the identity above. If it warns that the identification has
   changed, run ssh-keygen -R %[2]s, then ssh again: it asks, and you compare.
3. Keep the folder where you ran this: you update %[1]s from it. It names your keys and what each
   machine is made of: put it in no public repository.
4. Copy that folder again to the stick that you keep away from this PC. If this PC is lost, nothing
   else mends %[1]s. In the folder, with where the stick is mounted for STICK, run:
     nix --extra-experimental-features 'nix-command flakes' run path:.#copy -- STICK
`

// carrier is where the devices of the owner leave their folder, sealed.
type carrier struct {
	Address  string `json:"address"`
	Identity string `json:"identity"`
	Version  int    `json:"version"`
}

// ErrLost says that the PC does not know whether the erase began.
var ErrLost = errors.New("the server stopped before it said how far it was")

func (todo *job) at() (netip.Addr, error) {
	return netip.ParseAddr(todo.address[strings.Index(todo.address, "@")+1:])
}

func (todo *job) beginOn(server Server) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		followErr := server.Follow(ctx, BeginAction)
		switch {
		case followErr == nil || errors.Is(followErr, ErrBegun):
			todo.settleCloud(erasedCloudFormat)
		case errors.Is(followErr, ErrHeld):
			todo.settleCloud(heldCloudFormat)
		case errors.Is(followErr, ErrLost):
			todo.settleCloud(lostFormat)
		default:
		}

		return followErr
	}
}

func (todo *job) fillOf(server Server) func(ctx context.Context) error {
	return func(ctx context.Context) error { return server.Fill(ctx, todo.system) }
}

func (todo *job) finishOn(server Server) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		todo.settleCloud(unknownFormat)
		if followErr := server.Follow(ctx, FinishAction); followErr != nil {
			return followErr
		}
		todo.settleCloud(installedFormat)

		return nil
	}
}

func (todo *job) giveTo(server Server) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		order, encodeErr := json.Marshal(&Order{
			Plan: todo.plan, Format: todo.format, Host: todo.host, Named: todo.named,
			System: todo.system,
		})
		if encodeErr != nil {
			return encodeErr
		}

		if todo.format == "" {
			return server.Give(ctx, order)
		}

		return server.Give(ctx, order, todo.format)
	}
}

func (todo *job) sayInstalled(context.Context) error {
	return todo.person.Say(fmt.Sprintf(
		nextCloudFormat, todo.host, todo.address, todo.plan.Name, todo.identity, todo.plan.Log,
	))
}

func (todo *job) settleCloud(format string) {
	todo.state = stateError(
		fmt.Sprintf(format, todo.host, todo.address, todo.plan.Name, todo.identity),
	)
}

// takeKeys keeps on the PC the two public halves that the server made: the one that reads its
// secrets, and the one that tells it from another machine, with the address where the devices of
// its owner find it.
func (todo *job) takeKeys(ctx context.Context) error {
	public, readErr := todo.readLeft(ctx)
	if readErr != nil {
		return readErr
	}
	if identityErr := todo.readIdentity(ctx); identityErr != nil {
		return identityErr
	}

	if keepErr := todo.keepKey(public); keepErr != nil {
		return keepErr
	}

	return todo.writeCarrier(ctx)
}

// writeCarrier writes in the folder of the owner where their devices leave it, sealed.
func (todo *job) writeCarrier(ctx context.Context) error {
	const version = 1

	place, parseErr := todo.at()
	if parseErr != nil {
		return parseErr
	}
	identity, readErr := todo.programs.Read(
		ctx, "", keyMaker, "-y", "-f", path.Join(todo.paths.Target, todo.plan.Identity),
	)
	if readErr != nil {
		return readErr
	}
	content, encodeErr := json.MarshalIndent(
		carrier{place.String(), strings.TrimSpace(string(identity)), version}, "", "  ",
	)
	if encodeErr != nil {
		return encodeErr
	}
	if folderErr := todo.repository.MkdirAll(devicesFolder, publicFolder); folderErr != nil {
		return folderErr
	}

	return todo.save(path.Join(devicesFolder, todo.host+".json"), append(content, '\n'))
}
