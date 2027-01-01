// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; walk names the step that failed.
package installation

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
)

const unmendedFormat = `No file of the server was changed. Once the cause is gone, run again:
  cloud mend %[1]s %[2]s`

const mendingFormat = `The repair of %[1]s may have begun. Its files are whole. Until this command
says Done, it may not start, the keys from before may still enter, and the password of %[3]s may
be the new one already.
Once the cause is gone, leave the server on, and run again:
  cloud mend %[1]s %[2]s
It closes what this run left open, then begins from the first question. If the server was restarted
since then, start its rescue system on the page of the provider, and run this before:
  cloud reach %[3]s %[2]s`

const mendedFormat = `
Done. %[1]s has the new version, and restarts now. The log of this repair is kept there, in %[5]s.
  identity of %[1]s: %[4]s

1. Open the console of the server on the page of the provider, and leave the menu that it shows
   first. When it asks for the passphrase and writes nothing more, type the 64 letters. If it shows
   the rescue system, turn that off on the page first, and restart.
2. Run: ssh %[3]s@%[2]s
   Answer yes only if it shows the identity above.
3. Keep this folder, with what you changed for the repair: the next update of %[1]s takes it from
   here. An update from an older copy of it lets a lost key in again.%[6]s
4. Copy it again to the stick that you keep away from this PC, and delete the older copies there.
   With where the stick is mounted for STICK, run:
     nix --extra-experimental-features 'nix-command flakes' run path:.#copy -- STICK
`

var errNoHostHere = errors.New("this folder has no such host: run this in the one that has it, or" +
	" first take its files from the disk of the server, by the last steps of the section of" +
	" installer/README.md that sent you here")

// MendCloud writes a new version of a cloud server on its disk, and erases nothing.
func (installation *Installation) MendCloud(
	ctx context.Context, host, address string, server Server,
) error {
	return installation.forCloud(MendAction, host, address, func(todo *job) error {
		return todo.walk(ctx, []step{
			{name: checkHostStep, run: todo.checkInstalled},
			{name: checkServerStep, run: server.Check},
			{name: "read the public key in the folder", run: todo.readNamed},
			{name: evaluateStep, run: todo.evaluate},
			todo.still(step{name: buildStep, run: todo.buildSystem}),
			todo.still(step{name: sendStep, run: todo.giveTo(server)}),
			{name: openDiskStep, run: todo.unlockOn(server)},
			{name: "take the public key of the server", run: todo.takeNamed(server)},
			{name: readIdentityStep, run: todo.readIdentity},
			{name: "write where the server is", run: todo.writeCarrier},
			todo.still(step{name: fillStep, run: todo.fillOf(server)}),
			{name: "mend the server", run: todo.mendOn(server)},
			{name: sayNextStep, run: todo.sayMended},
			{name: restartStep, run: server.Leave},
		})
	})
}

func (todo *job) checkInstalled(ctx context.Context) error {
	if checkErr := todo.checkCloud(ctx); checkErr != nil {
		return checkErr
	}
	name := path.Join(hostsFolder, todo.host, hostFile)
	_, statErr := todo.repository.Stat(name)
	if errors.Is(statErr, fs.ErrNotExist) {
		return fmt.Errorf("%w. It has no %s", errNoHostHere, name)
	}

	return statErr
}

func (todo *job) unlockOn(server Server) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		todo.settleCloud(unmendedFormat)
		followErr := server.Follow(ctx, UnlockAction)
		if followErr == nil || errors.Is(followErr, ErrBegun) || errors.Is(followErr, ErrLost) {
			todo.settleCloud(mendingFormat)
		}

		return followErr
	}
}

func (todo *job) mendOn(server Server) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		if followErr := server.Follow(ctx, MendAction); followErr != nil {
			return followErr
		}
		todo.settleCloud(installedFormat)

		return nil
	}
}

func (todo *job) sayMended(context.Context) error {
	seals := ""
	if todo.isOtherKey {
		seals = fmt.Sprintf(sealFormat, todo.host)
	}

	return todo.person.Say(fmt.Sprintf(
		mendedFormat, todo.host, todo.address, todo.plan.Name, todo.identity, todo.plan.Log, seals,
	))
}
