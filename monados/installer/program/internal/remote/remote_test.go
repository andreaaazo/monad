// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,maintidx // Test names and fixtures are the executable specification.
package remote

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	address = "192.0.2.2"
	good    = `architecture=x86_64
name=web-1
up=93784
memory=2015232
disk=83886080
mounted=/dev/vda1 on /
firmware=uefi
sealed=0
closed=0
lockdown=[none] integrity confidentiality
addresses=[{"ifname":"lo","addr_info":[{"local":"::1","prefixlen":128,"scope":"host"}]},` +
		`{"ifname":"eth0","address":"` + mac + `","addr_info":[` + leased + `]}]
routes=[{"dst":"default","gateway":"192.0.2.1","dev":"eth0","protocol":"dhcp"}]
routes6=[]
`
	failed = "%s: Look() = %v, want %v"
	last   = "JtpDD3Av4aFE"
	public = "AAAAC3NzaC1lZDI1NTE5AAAAIN6LV4f3uSo9Mt0n4fbvjfhp77+vJ95CjJ6TYKMYwYkJ"
	user   = "1000\n"
	whole  = "SHA256:2kohffUKLz2mLrwz0tIDI8BCMIR0JLW" + last
)

var (
	errDeny = errors.New("ssh failed: Permission denied (publickey)")
	errLost = errors.New("ssh failed: exit status 255\nconnection closed")
	errRoom = errors.New("ssh failed: exit status 142\nbye")
	errSudo = errors.New("ssh failed: exit status 1\nsudo: a password is required")
	errThem = errors.New("another identity than the one that was kept")
)

// lab is a PC, its owner and a machine of a provider.
type lab struct {
	enters, sudo               error
	facts, folder, offered, id string
	answers, calls, said       []string
}

func TestLookSaysWhatRunsThereAndThatItIsEnough(t *testing.T) {
	t.Parallel()

	trial := newLab(t)
	trial.facts += "mounted=/dev/vdb on /\x1b[2Jsrv\n"
	if lookErr := trial.look(t, address); lookErr != nil {
		t.Fatal(lookErr)
	}
	root := "root@" + address + " sh -c '"
	calls := []string{
		"ssh-keyscan -T 10 -t ed25519 " + address, root + "id -u'", root + "exec sh -s'",
	}
	if !slices.Equal(trial.calls, calls) {
		t.Errorf("the PC runs %q, want %q", trial.calls, calls)
	}
	said := []string{askIdentity, address + `, with the identity you gave:
  name     web-1
  running  for 26h3m4s
  starts   by UEFI
  mounted  /dev/vda1 on /
  mounted  /dev/vdb on /\x1b[2Jsrv
  static   none
  asks     DHCP for IPv4: its address is a lease`, enough}
	if !slices.Equal(trial.said, said) {
		t.Errorf("it says %q, want %q", trial.said, said)
	}
	for name, want := range map[string]os.FileMode{"": 0o700, "provider": 0o600} {
		kept, statErr := os.Stat(filepath.Join(trial.folder, address, name))
		if statErr != nil || kept.Mode().Perm() != want {
			t.Errorf("%q is not for the owner alone: %v", name, statErr)
		}
	}
}

func TestLookEntersOnlyTheMachineOfThatConsole(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		change func(trial *lab)
		want   error
	}{
		"another identity":  {func(trial *lab) { trial.offered = "QUJD" }, errStranger},
		"no identity":       {func(trial *lab) { trial.offered = "" }, errNoKey},
		"not a key":         {func(trial *lab) { trial.offered = "%" }, errUnreadKey},
		"a letter is wrong": {func(trial *lab) { trial.answers[0] = "x" + last[1:] }, errStranger},
		"too few letters":   {func(trial *lab) { trial.answers[0] = last[1:] }, context.Canceled},
	} {
		trial := newLab(t)
		test.change(trial)
		if lookErr := trial.look(t, address); !errors.Is(lookErr, test.want) {
			t.Errorf(failed, name, lookErr, test.want)
		}
		if slices.ContainsFunc(trial.calls, func(call string) bool {
			return !strings.HasPrefix(call, "ssh-keyscan ")
		}) {
			t.Errorf("%s: it enters: %q", name, trial.calls)
		}
	}
}

func TestLookTellsWhyItCannotRead(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		change func(trial *lab)
		want   error
		hints  bool
	}{
		"the key is refused": {func(trial *lab) { trial.enters = errDeny }, errShut, true},
		"root is not let in": {func(trial *lab) { trial.enters = errRoom }, errRoot, true},
		"it does not answer": {func(trial *lab) { trial.enters = errLost }, errLost, false},
		"sudo asks": {
			func(trial *lab) { trial.id, trial.sudo = user, errSudo }, errNoPrivilege, true,
		},
		"it is lost before sudo": {
			func(trial *lab) { trial.id, trial.sudo = user, errLost }, errLost, false,
		},
		"root is cut off": {func(trial *lab) { trial.sudo = errLost }, errLost, false},
		"it lacks memory": {func(trial *lab) {
			trial.facts = strings.Replace(good, memory, little, 1)
		}, errLittle, false},
	} {
		trial := newLab(t)
		test.change(trial)
		lookErr := trial.look(t, address)
		hints := errors.Is(lookErr, errShut) || errors.Is(lookErr, errNoPrivilege) ||
			errors.Is(lookErr, errRoot)
		if !errors.Is(lookErr, test.want) || hints != test.hints {
			t.Errorf(failed, name, lookErr, test.want)
		}
		if slices.Contains(trial.said, enough) {
			t.Errorf("%s: it says that the machine is enough", name)
		}
	}
}

func TestLookTakesTheEndOfTheIdentityAndAUserWithSudo(t *testing.T) {
	t.Parallel()

	trial := newLab(t)
	trial.answers[0], trial.id = last, user
	if lookErr := trial.look(t, "admin@"+address); lookErr != nil {
		t.Fatal(lookErr)
	}
	want := "admin@" + address + " sudo -n sh -c 'exec sh -s'"
	if trial.calls[len(trial.calls)-1] != want {
		t.Errorf("it reads the machine by %q, want %q", trial.calls, want)
	}
}

func TestLookKnowsTheSystemInMemory(t *testing.T) {
	t.Parallel()

	trial := newLab(t)
	memory, keepErr := identity{key: public}.keep(
		filepath.Join(trial.folder, address), memoryFile, address,
	)
	lookErr := trial.look(t, address)
	if keepErr != nil || !errors.Is(lookErr, errRunning) ||
		!strings.Contains(lookErr.Error(), memory+" root@"+address) {
		t.Errorf("Look() = %v", lookErr)
	}
}

func TestLookTakesAnAddressAlone(t *testing.T) {
	t.Parallel()

	for target, want := range map[string]string{
		address:                       "root " + address,
		"admin@2001:DB8::1":           "admin 2001:db8::1",
		"web-1.example.org":           "",
		"fe80::1%eth0":                "",
		"-oProxyCommand=x@" + address: "",
		"@" + address:                 "",
		"":                            "",
	} {
		user, found, parseErr := parse(target)
		if told := strings.TrimSpace(user + " " + found); told != want ||
			(parseErr != nil) != (want == "") {
			t.Errorf("parse(%q) = %q, %v, want %q", target, told, parseErr, want)
		}
	}
}

func TestTheIdentityIsFoundInWhatAConsoleShows(t *testing.T) {
	t.Parallel()

	for answer, want := range map[string]string{
		"256 " + whole + " root@web-1 (ED25519)": whole,
		last:                                     last,
		last + " " + last:                        "",
		last + "x":                               "",
		"":                                       "",
	} {
		if found, readErr := typed(answer); found != want || (readErr != nil) != (want == "") {
			t.Errorf("typed(%q) = %q, %v, want %q", answer, found, readErr, want)
		}
	}
	for _, answer := range []string{"", hashName, whole[:len(whole)-1], strings.ToLower(last)} {
		if isIt, matchErr := (identity{key: public}).matches(answer); isIt || matchErr != nil {
			t.Errorf("matches(%q) = %t, %v", answer, isIt, matchErr)
		}
	}
}

func newLab(t *testing.T) *lab {
	t.Helper()

	return &lab{
		answers: []string{whole}, facts: good, folder: t.TempDir(), offered: public, id: "0\n",
	}
}

func (trial *lab) Read(
	_ context.Context, input, name string, arguments ...string,
) ([]byte, error) {
	script := arguments[len(arguments)-1]
	if name == scanner {
		trial.calls = append(trial.calls, name+" "+strings.Join(arguments, " "))
		keys := address + " ssh-rsa QUJD\n" + address + " ssh-ed25519 " + trial.offered + "\n"

		return []byte(keys), nil
	}
	trial.calls = append(trial.calls, arguments[len(arguments)-2]+" "+script)
	const option = "UserKnownHostsFile="
	options, file, _ := strings.Cut(strings.Join(arguments[:len(arguments)-2], " "), option)
	known, readErr := os.ReadFile(file) //nolint:gosec // The command wrote it.
	isStrict := options == "-F none -o BatchMode=yes -o ConnectTimeout=5 -o ServerAliveInterval=5"+
		" -o GlobalKnownHostsFile=/dev/null -o HostKeyAlgorithms=ssh-ed25519"+
		" -o StrictHostKeyChecking=yes -o "

	switch {
	case readErr != nil:
		return nil, fmt.Errorf("read what the PC knows: %w", readErr)
	case !isStrict || string(known) != address+" ssh-ed25519 "+public+"\n":
		return nil, errThem
	case input == readFacts:
		return []byte(trial.facts), trial.sudo
	default:
		return []byte(trial.id), trial.enters
	}
}

func (trial *lab) Say(message string) error {
	trial.said = append(trial.said, message)

	return nil
}

func (*lab) Send(context.Context, io.Reader, string, ...string) error { return errThem }

func (trial *lab) Text(
	_ context.Context, question string, check func(answer string) error,
) (string, error) {
	trial.said = append(trial.said, question)
	for len(trial.answers) > 0 {
		answer := trial.answers[0]
		trial.answers = trial.answers[1:]
		refused := check(answer)
		if refused == nil {
			return answer, nil
		}
		trial.said = append(trial.said, refused.Error())
	}

	return "", context.Canceled
}

func (trial *lab) look(t *testing.T, target string) error {
	t.Helper()

	return New(trial, trial, trial.folder).Look(t.Context(), target) //nolint:wrapcheck // As it is.
}
