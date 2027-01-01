// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; walk names the step that failed.
package installation

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/layout"
	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

// What a cloud server and its PC agree on: where the PC leaves its order, in the memory of the
// server, what it may ask, and how a run ends that had begun to write on the disk, or that could
// not begin as the server still uses it.
const (
	Handover     = "/run/monados-cloud"
	OrderFile    = "order.json"
	BeginAction  = "begin"
	FinishAction = "finish"
	UnlockAction = "unlock"
	MendAction   = "mend"
	ExitBegun    = 3
	ExitHeld     = 4
	Target       = "/mnt"

	sector = 512
)

const lastCloudFormat = `
ERASED, with every file on it:
%[1]sIt becomes the disk of %[2]s: its start, then one part that only the passphrase on your paper
opens.
%[3]sFrom here nothing goes back: what the disk holds now is lost, also when this stops halfway.
The installation asks nothing more: leave this PC on and connected until it says Done.
Type %[2]s, the name of the server, to go on; anything else stops, and nothing has changed: `

var (
	// ErrBegun says that a cloud server had begun to write on its disk. In an installation it lost
	// what it held, and nothing starts from it yet.
	ErrBegun = errors.New("the server had begun to write on its disk")
	// ErrHeld says that nothing was erased, as only a restart lets go of a disk to erase.
	ErrHeld = errors.New("a disk to erase is still in use")

	errOutOfMemory = errors.New("the memory of the server ran out")
	errSector      = errors.New("monadOS starts only from a disk with sectors of 512 bytes")
	errSmallDisk   = errors.New("the disk is too small for monadOS")
)

// Order is what the PC has a cloud server do on itself: the host, its plan, what the PC built of
// it, and the public key that the host has in the folder of its owner.
type Order struct {
	Plan   *plan  `json:"plan"`
	Format string `json:"format"`
	Host   string `json:"host"`
	Named  string `json:"named"`
	System string `json:"system"`
}

// Begin asks what only the owner knows, then formats the disk of the cloud server where it runs,
// and makes the secrets of the host there: the public half of its key is all that it leaves in
// the working folder.
func (installation *Installation) Begin(ctx context.Context, order *Order) error {
	return installation.obey(ctx, order, func(todo *job) []step {
		return []step{
			{name: lookStep, run: todo.findPlace},
			{name: readNetworkStep, run: todo.readNetwork},
			{name: askPasswordStep, run: todo.askLongPassword},
			{name: "give the passphrase", run: todo.givePassphrase},
			{name: findAgainStep, run: todo.findPlace},
			{name: "read both ends of the disk", run: todo.readEnds},
			{name: confirmStep, run: todo.confirmCloud},
			todo.still(step{name: "format the disk", run: todo.formatCloud}),
			{name: checkMountedStep, run: todo.checkMounted},
			{name: writePasswordStep, run: todo.writePassword},
			{name: writeKeyStep, run: todo.writeKey},
			{name: writeIdentityStep, run: todo.writeIdentity},
			{name: writeNetworkStep, run: todo.writeNetwork},
			{name: makeBootKeysStep, run: todo.makeBootKeys},
		}
	})
}

// Finish installs the system that the PC copied on the disk after Begin, and reads its start
// back.
func (installation *Installation) Finish(ctx context.Context, order *Order) error {
	return installation.obey(ctx, order, func(todo *job) []step {
		return []step{
			todo.still(step{name: installStep, run: todo.installSystem}),
			{name: readStartsStep, run: todo.readStarts},
			{name: keepLogStep, run: todo.keepLog},
		}
	})
}

func (installation *Installation) obey(
	ctx context.Context, order *Order, steps func(todo *job) []step,
) (err error) {
	working := installation.paths.Working
	folderErr := os.MkdirAll(filepath.Join(working, hostsFolder, order.Host), privateFolder)
	if folderErr != nil {
		return folderErr
	}
	repository, openErr := os.OpenRoot(working)
	if openErr != nil {
		return openErr
	}
	defer func() { err = errors.Join(err, repository.Close()) }()

	todo := &job{
		Installation: installation, format: order.Format, host: order.Host, plan: order.Plan,
		named: order.Named, repository: repository, system: order.System,
	}
	todo.killed = todo.countKilled(ctx)
	walkErr := todo.walk(ctx, steps(todo))
	if walkErr != nil && todo.countKilled(ctx) > todo.killed {
		walkErr = errors.Join(walkErr, errOutOfMemory)
	}
	if walkErr == nil {
		return nil
	}
	walkErr = errors.Join(walkErr, todo.closeDisk(ctx))
	if todo.isErasing {
		return errors.Join(ErrBegun, walkErr)
	}

	return walkErr
}

// walk takes the steps that a cloud server and its PC share between them, up to the first that
// fails.
func (todo *job) walk(ctx context.Context, steps []step) error {
	for _, next := range steps {
		if stepErr := todo.take(ctx, next); stepErr != nil {
			return stepErr
		}
	}

	return nil
}

func (todo *job) confirmCloud(ctx context.Context) error {
	left := tellPlaces(todo.untouched)
	if left != "" {
		left = "NOT TOUCHED:\n" + left
	}

	question := fmt.Sprintf(lastCloudFormat, tellPlaces(todo.erased), todo.host, left+todo.hidden)
	answer, askErr := todo.person.Text(ctx, question, func(string) error { return nil })
	if askErr != nil {
		return askErr
	}
	if answer != todo.host {
		return errStopped
	}

	return nil
}

func (todo *job) findPlace(ctx context.Context) error {
	if readErr := todo.readPlaces(ctx); readErr != nil {
		return readErr
	}
	if chooseErr := todo.choose(todo.plan.Disks); chooseErr != nil {
		return chooseErr
	}
	for _, disk := range todo.erased {
		if disk.Size < layout.Least {
			return fmt.Errorf(
				"%w: %s, and it takes %s", errSmallDisk, disk, machine.Amount(layout.Least),
			)
		}
		if disk.Sector != sector {
			return fmt.Errorf("%w: %s", errSector, disk)
		}
	}

	return todo.spare(ctx, detachText, tellPlaces)
}

func tellPlaces(disks []machine.Disk) string {
	told := make([]string, 0, len(disks))
	for _, disk := range disks {
		told = append(told, disk.Told(disk.String()+"\n     place: "+disk.Link()))
	}

	return strings.Join(told, "")
}

func (todo *job) formatCloud(ctx context.Context) error {
	if sayErr := todo.person.Say("\nFormatting the disk."); sayErr != nil {
		return sayErr
	}

	return todo.runFormat(ctx, todo.format)
}
