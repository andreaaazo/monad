// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package installation installs a host, and opens or mends one that is installed: from the ISO,
// without a network, or in the cloud, from the PC of its owner.
//
//nolint:maintidx,wrapcheck // Each step stays explicit; work names the step that failed.
package installation

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"regexp"

	"github.com/andreaaazo/monad/monados/installer/program/internal/firmware"
	"github.com/andreaaazo/monad/monados/installer/program/internal/interview"
	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const (
	errorKey   = "error"
	nameKey    = "name"
	rootFormat = "open the folder: %w"
	readFormat = "read %s: %w"
	stepFormat = "%s: %w"
)

var (
	// ErrLogKept says that the installation failed, and that the disk has its log.
	ErrLogKept = errors.New("the log is kept on the disk")
	// ErrHostName refuses the name of a host.
	ErrHostName = errors.New(
		"the name of a host has small letters, digits and dashes, and starts with a letter",
	)

	errElsewhere   = errors.New("no USB stick installs or mends a server in the cloud")
	errPlaceholder = errors.New("the data of this host are invented")
	errStopped     = errors.New("stopped")
)

const (
	enrollAction  = "enroll"
	installAction = "install"
	openAction    = "open"
	prepareAction = "prepare"
	repairAction  = "repair"

	lookStep          = "look at the disks"
	findAgainStep     = "find the disks again"
	biosStep          = "say that BIOS started it"
	checkFirmwareStep = "check the keys of the firmware"
	checkHostStep     = "check that the host is a real one"
	checkDiskStep     = "check whose disk it is"
	confirmRepairStep = "ask before the repair"
	mountServerStep   = "open the files of the server"
	openDiskStep      = "open the disk"
	checkServerStep   = "check the server"
	compareKeysStep   = "compare the keys"
	fillStep          = "copy the system on the disk"
	restartStep       = "restart the server"
	retireStep        = "retire the versions from before"
	sendStep          = "send the installer to the server"
	checkMountedStep  = "check the persistence root is mounted"
	confirmStep       = "ask before erasing"
	completeHostStep  = "complete the host file"
	enrollKeysStep    = "enroll the keys of the boot"
	askPasswordStep   = "ask for the password"
	askPassphraseStep = "ask for the passphrase of the disks"
	buildStep         = "build the system"
	evaluateStep      = "check the host"
	installStep       = "install the system"
	keepLogStep       = "keep the log"
	loadKeysStep      = "load the keyboard layout"
	makeBootKeysStep  = "make the keys of the boot"
	openDisksStep     = "open the disks"
	readStartsStep    = "read the start back"
	sayNextStep       = "say what comes next"
	writeIdentityStep = "write the identity of the server"
	writeKeyStep      = "write the machine key"
	readIdentityStep  = "read the identity of the server"
	readNetworkStep   = "read the network of the server"
	writeNetworkStep  = "write the network of the server"
	writePasswordStep = "write the password"
	writeReportStep   = "write the hardware report"
)

const (
	untouchedFormat = "In this run no disk was touched." + retryFormat
	enrollFormat    = "No disk was erased." + retryFormat
	retryFormat     = " Once the cause is gone, run again: installer %s %s"
)

// stillHeld is how the script of the format ends, and no other program of it, when it erased
// nothing: something of this machine still uses a disk to erase.
const stillHeld = 117

const stillHeldFormat = "No disk of %[2]s was erased. %[3]sDo what monad-disk-clear says above," +
	" then run again:\ninstaller %[1]s %[2]s"

const keyAgainText = `What the USB stick held is lost, as it has a new key:
if it opened these disks, only the recovery passphrase on their older paper opens them now.
`

const erasedFormat = `The erase of the disks had started: what they held may be lost.
%[1]s is not installed. Once the cause is gone, run again: installer install %[1]s
It finds the files of this host in %[2]s, until this machine turns off.
%[3]s`

const (
	lastKeys     = "Only the passphrase and the recovery keys of the last run open its disks."
	lastRecovery = "The next run shows another recovery passphrase: only the last one opens them."
)

const wholeFormat = `%s is installed, and starts from its disks.
Remove the USB stick and run: reboot
%s`

// Installation installs the hosts of one ISO.
type Installation struct {
	image    *Image
	person   Person
	programs Programs
	log      *slog.Logger
	paths    Paths
}

// Paths says where the installer works: Working is the folder that holds hosts/ and people/.
type Paths struct {
	System  fs.FS
	Log     string
	Target  string
	Working string
}

// Person answers the questions.
type Person interface {
	interview.Questioner

	Secret(ctx context.Context, question string) (string, error)
}

// Programs runs the programs of the ISO.
type Programs interface {
	Read(ctx context.Context, input, name string, arguments ...string) ([]byte, error)
	Run(ctx context.Context, name string, arguments ...string) error
	Talk(ctx context.Context, name string, arguments ...string) error
}

type job struct {
	*Installation

	kept       error
	facts      *machine.Facts
	stick      *machine.Disk
	firmware   *firmware.Keys
	plan       *plan
	repository *os.Root
	state      stateError
	action     string
	address    string
	disk       string
	format     string
	hidden     string
	host       string
	partition  string
	passphrase string
	system     string
	user       string
	identity   string
	named      string
	recovery   string
	role       string
	microsoft  []byte
	opened     [][]string
	network    []byte
	password   []byte
	erased     []machine.Disk
	untouched  []machine.Disk
	reasons    map[*machine.Details]string
	copies     []*held
	witnesses  []*held
	filled     []string
	starting   []int
	used       []*held
	spared     []*machine.Details
	known      []string
	entering   []string
	leaving    []string
	rooted     []string
	locked     []*held
	unlocked   []string
	shown      []string
	shut       []error
	killed     uint64
	hasSecrets bool
	isErasing  bool
	isOfISO    bool
	isOtherKey bool
	isPartial  bool
	isReadBack bool
	isRekeying bool
	isSettled  bool
	isUnread   bool
}

type stateError string

func (state stateError) Error() string { return string(state) }

type step struct {
	run  func(ctx context.Context) error
	name string
	late bool
}

// New returns an Installation.
func New(
	image *Image,
	paths Paths,
	person Person,
	programs Programs,
	log *slog.Logger,
) *Installation {
	return &Installation{
		image: image, log: log, paths: paths, person: person, programs: programs,
	}
}

// Enroll adds the keys of a host installed already to those of the firmware.
func (installation *Installation) Enroll(ctx context.Context, host string) (err error) {
	if nameErr := checkName(host); nameErr != nil {
		return nameErr
	}

	todo := &job{
		Installation: installation, action: enrollAction, host: host,
		plan:  &plan{Keys: &installation.image.Installed.Keys},
		state: stateError(fmt.Sprintf(enrollFormat, enrollAction, host)),
	}
	defer func() {
		err = errors.Join(err, todo.closeDisk(ctx))
	}()

	return todo.follow(ctx, []step{
		{name: lookStep, run: todo.lookAtDisks},
		{name: biosStep, run: todo.sayBIOS},
		{name: "find the disk", run: todo.findSystem},
		{name: openDiskStep, run: todo.openDisk},
		{name: checkDiskStep, run: todo.checkDisk},
		{name: checkFirmwareStep, run: todo.checkAgain},
		{name: enrollKeysStep, run: todo.enrollKeys},
	})
}

// Install prepares a host, erases its disks and installs it.
func (installation *Installation) Install(ctx context.Context, host string) error {
	return installation.work(ctx, installAction, host, func(todo *job) []step {
		return append(
			append([]step{
				{name: checkHostStep, run: todo.checkHost},
				{name: "forget the old key of the host", run: todo.forgetKey},
				{name: "look for secrets in the folder", run: todo.findSecrets},
			}, todo.preparation()...),
			step{name: checkFirmwareStep, run: todo.checkFirmware},
			step{name: "choose the USB stick of the key", run: todo.onServer(todo.chooseStick)},
			step{name: "check what the disks share", run: todo.checkShared},
			step{name: buildStep, run: todo.build},
			step{name: "check the room on the disk", run: todo.checkRoom},
			step{name: "check the USB stick", run: todo.checkStick},
			step{name: loadKeysStep, run: todo.loadKeys},
			step{name: askPasswordStep, run: todo.askPassword},
			step{name: askPassphraseStep, run: todo.askPassphrase},
			step{name: "give the recovery passphrase", run: todo.onServer(todo.givePassphrase)},
			step{name: findAgainStep, run: todo.findDisks},
			step{name: "read both ends of each disk", run: todo.onServer(todo.readEnds)},
			step{name: confirmStep, run: todo.confirm},
			step{name: "write the key on the USB stick", run: todo.onServer(todo.writeStick)},
			step{name: "format the disks", run: todo.eraseDisks},
			step{name: checkMountedStep, run: todo.checkMounted},
			step{name: writePasswordStep, run: todo.writePassword},
			step{name: writeKeyStep, run: todo.writeKey},
			step{name: writeIdentityStep, run: todo.onServer(todo.writeIdentity)},
			step{name: makeBootKeysStep, run: todo.makeBootKeys},
			step{name: "copy the folder", run: todo.copyFolder},
			step{name: "see which disks the copy still fills", run: todo.onServer(todo.findFilled)},
			step{name: installStep, run: todo.installSystem},
			step{name: readStartsStep, run: todo.readStarts},
			step{name: enrollKeysStep, run: todo.enrollKeys, late: true},
			step{name: keepLogStep, run: todo.keepLog},
			step{name: "wait for the copy of the disks", run: todo.onServer(todo.waitForCopies)},
			step{name: "let each disk start the server", run: todo.writeLateStarts},
			step{name: sayNextStep, run: todo.sayNext},
		)
	})
}

// Prepare writes the files of a host, and checks that they make a system.
func (installation *Installation) Prepare(ctx context.Context, host string) error {
	return installation.work(ctx, prepareAction, host, func(todo *job) []step {
		return append(
			append([]step{{name: checkHostStep, run: todo.checkHost}}, todo.preparation()...),
			step{
				name: "say where the files are",
				run: func(context.Context) error {
					return todo.person.Say(
						host + " is ready in " + todo.paths.Working +
							".\nTo install it: installer install " + host,
					)
				},
			},
		)
	})
}

func (installation *Installation) work(
	ctx context.Context,
	action, host string,
	steps func(todo *job) []step,
) (err error) {
	if nameErr := checkName(host); nameErr != nil {
		return nameErr
	}

	state := stateError(fmt.Sprintf(untouchedFormat, action, host))
	repository, openErr := installation.openFolder()
	if openErr != nil {
		return errors.Join(fmt.Errorf(rootFormat, openErr), state)
	}
	todo := &job{
		Installation: installation, action: action, host: host, repository: repository,
		state: state,
	}
	defer func() {
		err = errors.Join(err, todo.closeDisk(ctx), repository.Close())
	}()

	return todo.follow(ctx, steps(todo))
}

func (todo *job) follow(ctx context.Context, steps []step) error {
	var late error
	todo.killed = todo.countKilled(ctx)
	for _, next := range steps {
		stepErr := todo.take(ctx, next)
		if stepErr == nil {
			continue
		}
		if !next.late {
			todo.judgeCopies(ctx, stepErr)

			return errors.Join(stepErr, late, todo.causes(ctx, stepErr), todo.kept, todo.state)
		}
		todo.log.ErrorContext(ctx, "late", slog.Any(errorKey, stepErr))
		late = stepErr
	}
	if late != nil {
		return errors.Join(late, todo.kept)
	}

	return nil
}

func checkName(host string) error {
	if !regexp.MustCompile(`^[a-z]([a-z0-9-]{0,61}[a-z0-9])?$`).MatchString(host) {
		return fmt.Errorf("%w: %q", ErrHostName, host)
	}

	return nil
}

func (todo *job) preparation() []step {
	return []step{
		{name: "read the machine", run: todo.readMachine},
		{name: biosStep, run: todo.sayBIOS},
		{name: writeReportStep, run: todo.writeReport},
		{name: completeHostStep, run: todo.completeHost},
		{name: "complete the file of the person", run: todo.completePerson},
		{name: evaluateStep, run: todo.evaluate},
	}
}

func (todo *job) take(ctx context.Context, next step) error {
	todo.log.InfoContext(ctx, "step", slog.String(nameKey, next.name))
	if stepErr := next.run(ctx); stepErr != nil {
		return fmt.Errorf(stepFormat, next.name, stepErr)
	}

	return nil
}
