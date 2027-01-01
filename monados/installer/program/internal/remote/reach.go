// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each step stays explicit; Reach names the one that failed.
package remote

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/installation"
)

const (
	extra             = ".extra"
	credentials       = extra + "/system_credentials/"
	credential        = credentials + "ssh.identity.cred"
	networkCredential = credentials + installation.NetworkCredential + ".cred"
)

const enterFormat = "  ssh -F none -o StrictHostKeyChecking=yes -o UserKnownHostsFile=%s root@%s"

const stopFormat = `Its Linux stops at once, as when the power goes: first stop there what must not
lose data. It comes back when you restart the machine from the page of the provider.
Until then only these keys enter, as root. Check that this PC has one of them:
%s%s Ctrl+C leaves the machine as it is.
Stop: `

const wholeFormat = `The system in memory runs, and the disks are untouched. To enter it, in this
session:
` + enterFormat + `
A restart from the page of the provider brings its Linux back.`

var (
	errOther  = errors.New("it is not that: nothing was sent yet")
	errPerson = errors.New("give the name of a folder of people/, which has small letters, " +
		"digits, - and _ alone, 31 at most, and a letter or _ first")
	errRunning = errors.New("the system in memory runs there already. To begin again, " +
		"restart the machine from the page of the provider. To enter it")

	loginName = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,30}$`)
	ownName   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
)

// Reach starts the system in memory, which only the keys of the person enter, on the machine
// at this address. Nothing is sent before Look is content and the person names what stops.
func (remote *Remote) Reach(ctx context.Context, person, target string) error {
	if !loginName.MatchString(person) {
		return errPerson
	}
	user, address, parseErr := parse(target)
	if parseErr != nil {
		return parseErr
	}

	return remote.alone(address, func() error {
		return remote.takeThePlace(ctx, person, user, address)
	})
}

func (remote *Remote) takeThePlace(ctx context.Context, person, user, address string) error {
	if sayErr := remote.person.Say("Building the system in memory."); sayErr != nil {
		return sayErr
	}
	printed, buildErr := remote.programs.Read(
		ctx, "", nixProgram, append(
			experimental(),
			"build", "--no-link", "--print-out-paths", "path:.#lib.inMemory."+person,
		)...,
	)
	if buildErr != nil {
		return fmt.Errorf(stepFormat, "build the system in memory", buildErr)
	}
	tree := strings.TrimSpace(string(printed))
	keys, keysErr := remote.programs.Read(
		ctx, "", keygen, "-l", "-f", filepath.Join(tree, "keys"),
	)
	if keysErr != nil {
		return fmt.Errorf(stepFormat, "read who enters the system in memory", keysErr)
	}
	provider, found, lookErr := remote.examine(ctx, user, address)
	if lookErr != nil {
		return lookErr
	}
	if askErr := remote.agree(ctx, address, found.one(nameFact), string(keys)); askErr != nil {
		return fmt.Errorf(stepFormat, "nothing was sent", askErr)
	}

	kept, networkErr := found.network()
	if networkErr != nil {
		return networkErr
	}

	return remote.replace(ctx, provider, tree, kept)
}

// agree has the person name the machine whose Linux stops, or its address when it has no name of
// its own.
func (remote *Remote) agree(ctx context.Context, address, name, keys string) error {
	word, how := name, "To stop it, type its name, as above."
	if !ownName.MatchString(name) || strings.HasPrefix(name, "localhost") {
		word, how = address, "It has no name of its own: to stop it, type its address."
	}
	_, askErr := remote.person.Text(
		ctx, fmt.Sprintf(stopFormat, keys, how), func(answer string) error {
			if answer != word {
				return errOther
			}

			return nil
		},
	)

	return askErr
}

// makeIdentity makes the key of the system in memory, one a run, and the archive that hands it
// over as a credential of systemd, with the file of its network. They stay in no file of the PC.
func (remote *Remote) makeIdentity(
	ctx context.Context, address string, kept *network,
) (memory *machine, archive string, err error) {
	folder := filepath.Join(remote.folder, address)
	key := filepath.Join(folder, credential)
	defer func() { err = errors.Join(err, os.RemoveAll(filepath.Join(folder, extra))) }()
	folderErr := errors.Join(
		os.RemoveAll(filepath.Join(folder, extra)), os.MkdirAll(filepath.Dir(key), folderMode),
	)
	if folderErr != nil {
		return nil, "", folderErr
	}

	_, makeErr := remote.programs.Read(
		ctx, "", keygen, "-q", "-t", algorithm, "-N", "", "-C", "", "-f", key,
	)
	if makeErr != nil {
		return nil, "", makeErr
	}
	public, readErr := os.ReadFile(key + ".pub") //nolint:gosec // The key was made here.
	if readErr != nil {
		return nil, "", readErr
	}
	made, isKey := parseKey(string(public))
	if !isKey {
		return nil, "", errUnreadKey
	}
	known, keepErr := made.keep(folder, memoryFile, address)
	if keepErr != nil {
		return nil, "", keepErr
	}
	writeErr := os.WriteFile(
		filepath.Join(folder, networkCredential), []byte(kept.file()), knownMode,
	)
	if writeErr != nil {
		return nil, "", writeErr
	}
	packed, packErr := remote.programs.Read(
		ctx, strings.Join(
			[]string{extra, filepath.Dir(credential), credential, networkCredential, ""}, "\n",
		),
		"cpio", "--create", "--quiet", "--format=newc", "--owner=+0:+0", "--directory="+folder,
	)

	return &machine{
		programs: remote.programs, address: address, known: known, user: administrator,
	}, string(packed), packErr
}

func (remote *Remote) replace(
	ctx context.Context, provider *machine, tree string, kept *network,
) error {
	memory, archive, makeErr := remote.makeIdentity(ctx, provider.address, kept)
	if makeErr != nil {
		return fmt.Errorf(stepFormat, "make the identity of the system in memory", makeErr)
	}
	if sayErr := remote.person.Say("Sending the system in memory, about 350 MB."); sayErr != nil {
		return sayErr
	}
	if sendErr := provider.send(ctx, tree, archive); sendErr != nil {
		failure := errors.Join(sendErr, provider.clean(ctx))

		return fmt.Errorf(stepFormat, "send the system in memory", failure)
	}
	if sayErr := remote.person.Say("Starting it, in 3 minutes at most."); sayErr != nil {
		return sayErr
	}
	if startErr := provider.start(ctx, memory); startErr != nil {
		return fmt.Errorf(stepFormat, "start the system in memory", startErr)
	}
	if settleErr := kept.settle(ctx, memory); settleErr != nil {
		_, restartErr := memory.read(context.WithoutCancel(ctx), "", restart)
		failure := errors.Join(settleErr, restartErr)

		return fmt.Errorf(stepFormat, "read its addresses again", failure)
	}

	return remote.person.Say(fmt.Sprintf(wholeFormat, memory.known, memory.address))
}
