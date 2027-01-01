// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:gosec,maintidx,wrapcheck // As in meet.go.
package meet

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/command"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/tunnel"
)

const (
	back    = "back"
	failed  = "%s: %v"
	forward = "news"
	nothing = "none"
	unborn  = "find remote ref " + history.Shared
	them    = "device"
)

var (
	// ErrAlone says that the folder holds no other device.
	ErrAlone = errors.New("the folder holds no other device")
	// ErrAsked says that a device asked for what is not given.
	ErrAsked = errors.New("it gives the folder alone")

	useless = regexp.MustCompile(`(?s)fatal: Could not read from remote repository\..*`)
	gone    = regexp.MustCompile(`ssh: connect to host|timed out|not responding`)
	wanted  = regexp.MustCompile(`^git-upload-pack '/(back|news)/([0-9a-f]{64}|none)'$`)
)

// Give gives the folder to the device that asks for it, and visits it back when it has a
// change that this one never saw.
func (meet *Meet) Give(ctx context.Context, words string) error {
	said := wanted.FindStringSubmatch(words)
	if said == nil {
		return fmt.Errorf("%q: %w", words, ErrAsked)
	}
	if said[1] == forward && said[2] != nothing {
		if err := meet.answer(ctx, said[2]); err != nil {
			return err
		}
	}

	return meet.History.Give()
}

// Hear becomes the sshd that answers the connection on its input: it lets in the devices
// of the folder alone, each to run one command. The room is an empty folder, of this
// connection alone.
func (meet *Meet) Hear(ctx context.Context, gives, room string) error {
	among, err := meet.among(ctx)
	if err == nil {
		err = among.unread
	}
	if err != nil {
		return err
	}
	if len(among.others) == 0 {
		return ErrAlone
	}
	if meet.guest(among) {
		return meet.greets(ctx, among, os.Stdin)
	}

	known := make([]string, 0, len(among.others))
	for _, one := range among.others {
		if !one.isShut {
			known = append(known, "restrict "+one.Signs+"\n")
		}
	}
	enter, own, err := meet.keep(room, known...)
	if err != nil {
		return fmt.Errorf("who may enter: %w", err)
	}
	sshd, err := exec.LookPath("sshd")
	if err != nil {
		return fmt.Errorf("sshd: %w", err)
	}

	return syscall.Exec(sshd, slices.Concat([]string{sshd, "-i", "-e", "-f", os.DevNull}, options(
		"AuthenticationMethods=publickey", "AuthorizedKeysFile="+enter, "ClientAliveInterval=5",
		"ForceCommand="+gives, "HostKey="+own, "HostKeyAgent="+meet.Agent,
		"KbdInteractiveAuthentication=no", "PidFile=none", "StrictModes=no", "UseDNS=no",
		"UsePAM=no",
	)), os.Environ())
}

// Visit takes what each other device gives, of those that the call before it found. One
// that is not there is only noted.
func (meet *Meet) Visit(ctx context.Context, meeting *Meeting) error {
	among, err := meet.among(ctx)
	if err != nil {
		return err
	}
	here := tunnel.Remember(meet.Called).Here
	last := meet.remember()
	last.Closed = !tunnel.Up(meet.Root, meet.Interface)
	last.Failed, last.Missed = make(map[string]string), nil
	why := back
	if !meeting.Back {
		why, last.Told = forward, among.tip
	}
	if meeting.Guest != "" {
		among.others = nil
	}
	for _, one := range among.others {
		if !slices.Contains(here, one.Meets) {
			last.Missed = append(last.Missed, one.name)

			continue
		}
		last.found(one.name, meet.take(ctx, &one, why+"/"+cmp.Or(among.tip, nothing)))
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	last.At = time.Now()

	return write(filepath.Join(meet.State, seen), last)
}

// answer asks for a visit back, when another device has a change that this one never saw.
func (meet *Meet) answer(ctx context.Context, change string) error {
	has, err := meet.History.Has(ctx, change)
	if err != nil || has || meet.waiting() {
		return err
	}
	among, err := meet.among(ctx)
	if err != nil {
		return err
	}

	return write(filepath.Join(meet.Run, asked), &Meeting{Back: true, Peers: among.keys()})
}

// enters is the words for ssh with which this device enters another one that is known. One
// that has no key yet shows those of its person.
func (meet *Meet) enters(known, own string) []string {
	shows := []string{"IdentityAgent=" + meet.Agent}
	if meet.Key != "" {
		shows = append(shows, "IdentitiesOnly=yes", "IdentityFile="+own)
	}

	return options(append(shows,
		"BatchMode=yes", "ConnectTimeout=5", "GlobalKnownHostsFile=none", "HostKeyAlias="+them,
		"LogLevel=ERROR", "ServerAliveCountMax=3", "ServerAliveInterval=2",
		"StrictHostKeyChecking=yes", "UpdateHostKeys=no", "UserKnownHostsFile="+known,
	)...)
}

// keep writes in a folder the keys that are known there, and the one of this device.
func (meet *Meet) keep(folder string, keys ...string) (known, own string, err error) {
	known, own = filepath.Join(folder, "known"), filepath.Join(folder, "own.pub")

	return known, own, errors.Join(
		os.WriteFile(known, []byte(strings.Join(keys, "")), private),
		os.WriteFile(own, []byte(meet.Key+"\n"), private),
	)
}

func (meet *Meet) take(ctx context.Context, one *other, asks string) error {
	var known, own string

	folder, err := os.MkdirTemp("", "visit-*")
	if err == nil {
		defer os.RemoveAll(folder) //nolint:errcheck // The unit has a /tmp of its own.

		known, own, err = meet.keep(folder, them+" "+one.Signs+"\n")
	}
	if err != nil {
		return fmt.Errorf("a visit: %w", err)
	}
	ssh := append([]string{"ssh", "-F", nothing}, meet.enters(known, own)...)
	if meet.Interface != "" {
		ssh = append(ssh, "-o", "BindInterface="+meet.Interface)
	}
	place := net.JoinHostPort(meet.Address(one.Meets), strconv.Itoa(meet.Port))

	return meet.History.Take(ctx, one.name,
		"ssh://"+one.Person+"@"+place+"/"+asks, strings.Join(ssh, " "))
}

// found notes how a visit ended: a device that left since the call is missed, and one that
// is there has its reason, unless it has nothing to give yet.
func (last *visits) found(name string, err error) {
	if err != nil {
		log.Printf("%s: %v", name, err)
	}
	if err != nil && gone.MatchString(err.Error()) {
		last.Missed = append(last.Missed, name)

		return
	}
	last.Heard[name] = time.Now()
	if err != nil && !strings.Contains(err.Error(), unborn) {
		last.Failed[name] = reason(err)
	}
}

// reason is the last thing that a program said of why it failed, before what Git says
// after each failure of ssh.
func reason(err error) string {
	ended, failed := errors.AsType[*command.EndError](err)
	if !failed {
		return err.Error()
	}
	said := strings.TrimSpace(useless.ReplaceAllString(ended.Said, ""))

	return said[strings.LastIndex(said, "\n")+1:]
}

// options are the words for ssh or sshd of each option given, and of those that both need.
func options(given ...string) []string {
	given = append(given, "KexAlgorithms=mlkem768x25519-sha256", "PasswordAuthentication=no")
	words := make([]string, 0, 2*len(given))
	for _, option := range given {
		words = append(words, "-o", option)
	}

	return words
}
