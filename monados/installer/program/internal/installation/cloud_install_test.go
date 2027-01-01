// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx,wrapcheck // Names and fixtures are the specification.
package installation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	beginsAgain = "\nLeave the server on, and run again:\n  cloud install trial " + serverAddress +
		"\nIt waits for what still runs there, then begins from the first question, and shows" +
		" another\npassphrase. Keep every paper until it says Done: what opens the disk is the" +
		" last passphrase that\nwas shown before you typed trial."
	toTheStick = "run:\n     nix --extra-experimental-features 'nix-command flakes'" +
		" run path:.#copy -- STICK\n"
	erasedThere = "What the disk of the server held is lost, and nothing starts from it\nyet." +
		beginsAgain
	publicKey  = "age1pq1there\n"
	reachAgain = "\n  cloud reach alice " + serverAddress
)

var errServer = errors.New("the server failed")

// there is a cloud server that does what its PC asks, up to where it fails.
type there struct {
	fake  *programs
	fails map[string]error
	order Order
}

func TestInstallCloudGoesFromTheQuestionsToTheRestart(t *testing.T) {
	t.Parallel()

	fake, human, paths := onPC(t)
	server, installErr := installing(t, fake, human, paths, nil)
	if installErr != nil {
		t.Fatal(installErr)
	}

	checkRuns(t, fake.ran, []string{
		"server check", "lsblk", "udevadm", "nixos-facter", "nix eval",
		"nix build", "nix build", "server give /format", "server begin",
		"cat /run/monados-cloud/hosts/trial/key.pub",
		"ssh-keygen -l -f /mnt/persist/keys/ssh_host_ed25519_key",
		"ssh-keygen -y -f /mnt/persist/keys/ssh_host_ed25519_key",
		"server fill /system", "server finish", "server leave",
	})
	if server.order.Host != "trial" || server.order.System != "/system" ||
		server.order.Format != "/format" || server.order.Plan.Name != "alice" {
		t.Errorf("the server gets the order %+v", server.order)
	}
	if public := read(t, filepath.Join(paths.Working, hostKey)); public != publicKey {
		t.Errorf("the folder gets the public key %q", public)
	}
	if carrier := read(t, filepath.Join(paths.Working, "devices", "trial.json")); carrier !=
		`{
  "address": "`+serverAddress+`",
  "identity": "ssh-ed25519 AAAA",
  "version": 1
}
` {
		t.Errorf("the devices find the server by %s", carrier)
	}
	for _, told := range []string{
		"\nDone. trial is installed, and restarts now.", "kept there, in /persist/installer.log.",
		"\n  identity of trial: " + identity + "\n", "Run: ssh alice@" + serverAddress + "\n",
		"ssh-keygen -R " + serverAddress + ",",
		"leave the menu that it shows\n   first. When it asks",
		"3. Keep the folder where you ran this: you update trial from it.",
		"in no public repository.",
		"4. Copy that folder again to the stick", "else mends trial. In", toTheStick,
	} {
		if said := human.said[len(human.said)-1]; !strings.Contains(said, told) {
			t.Errorf("InstallCloud() does not end with %q:\n%s", told, said)
		}
	}
}

func TestInstallCloudSaysWhatTheDiskHoldsWhenItStops(t *testing.T) {
	t.Parallel()

	const (
		untouched = touchedNone + "  cloud install trial " + serverAddress
		unsure    = "trial may be whole on the disk of the server, or not yet: its start is\n" +
			"written last. To see, restart the server on the page of the provider"
		held = "No disk of the server was erased. On the page of the provider, do what" +
			" monad-disk-clear\nsays above, then run:\n  cloud reach alice " + serverAddress +
			"\n  cloud install trial " + serverAddress
		doubt = "If you had not typed trial yet, this run left the disk of the server as it was." +
			"\nIf you had, what it held is lost, and nothing starts from it yet." + beginsAgain
	)
	for step, want := range map[string]struct {
		failure error
		state   string
	}{
		"check":     {errServer, untouched},
		"nix build": {errProgram, untouched},
		"give":      {errServer, untouched},
		"begin":     {errServer, untouched},
		"begin ":    {ErrBegun, erasedThere},
		"begin  ":   {ErrLost, doubt},
		"begin   ":  {ErrHeld, held},
		"cat":       {errProgram, erasedThere},
		"ssh":       {errProgram, erasedThere},
		"fill":      {errServer, erasedThere},
		"finish":    {errServer, unsure},
		"finish ":   {ErrLost, unsure},
		"leave": {errServer, "trial is installed. When the console of the server asks for no" +
			" passphrase,\nrestart the server on the page of the provider."},
	} {
		fake, human, paths := onPC(t)
		fails := map[string]error{strings.TrimSpace(step): want.failure}
		if errors.Is(want.failure, errProgram) {
			fake.failing = step
		}
		_, installErr := installing(t, fake, human, paths, fails)
		told := fmt.Sprint(installErr)
		others := slices.DeleteFunc(
			[]string{untouched, erasedThere, doubt, held, unsure},
			func(state string) bool {
				return state == want.state || !strings.Contains(told, state)
			},
		)
		if !errors.Is(installErr, want.failure) || !strings.Contains(told, "\n"+want.state) ||
			len(others) != 0 ||
			strings.Contains(strings.Join(human.said, ""), "\nDone. trial") != (step == "leave") ||
			strings.Contains(told, unsure) != strings.Contains(told, "\n  "+identity+"\n") ||
			strings.Count(told, reachAgain) !=
				strings.Count(told, beginsAgain)+strings.Count(told, held) {
			t.Errorf("when %q fails, InstallCloud() = %v, want %q", step, installErr, want.state)
		}
	}
}

func TestInstallCloudGoesNoFurtherThanAnError(t *testing.T) {
	t.Parallel()

	eachStop(t, func(stop *fault) error {
		fake, human, paths := onPC(t)
		fake.stop, human.stop = stop, stop
		_, installErr := installing(t, fake, human, paths, nil)
		if len(stop.after) != 0 {
			t.Errorf("after %q failed, InstallCloud() went on with %q", stop.at, stop.after)
		}

		return installErr
	})
}

func TestInstallCloudChangesThePublicKeyOnlyAfterTheErase(t *testing.T) {
	t.Parallel()

	for failing, want := range map[string]string{
		"begin": "the old key", "fill": publicKey,
	} {
		fake, human, paths := onPC(t)
		write(t, filepath.Join(paths.Working, hostKey), "the old key")
		write(t, filepath.Join(paths.Working, device), `{"address": "`+serverAddress+`"}`)
		_, installErr := installing(t, fake, human, paths, map[string]error{failing: errServer})
		kept := read(t, filepath.Join(paths.Working, hostKey))
		if installErr == nil || kept != want {
			t.Errorf("when %q fails, InstallCloud() = %v, and leaves %q", failing, installErr, kept)
		}
	}
}

func checkRuns(t *testing.T, all, want []string) {
	t.Helper()

	ran := slices.DeleteFunc(slices.Clone(all), func(run string) bool {
		return strings.HasPrefix(run, readNix)
	})
	if len(ran) != len(want) {
		t.Fatalf("it ran %q", ran)
	}
	for position, start := range want {
		if !strings.HasPrefix(ran[position], start) {
			t.Errorf("step %d ran %q, want %q", position, ran[position], start)
		}
	}
}

func installing(
	t *testing.T, fake *programs, human *person, paths Paths, fails map[string]error,
) (*there, error) {
	t.Helper()

	fake.answers["cat"] = publicKey
	fake.answers["ssh-keygen -l"] = "256 " + identity + " no comment (ED25519)\n"
	fake.answers["ssh-keygen -y"] = "ssh-ed25519 AAAA\n"
	server := &there{fake: fake, fails: fails}

	return server, clouds(fake, human, paths).InstallCloud(
		t.Context(), "trial", serverAddress, server,
	)
}

func (server *there) Check(context.Context) error { return server.do("check") }

func (server *there) Fill(_ context.Context, system string) error {
	return server.do("fill", system)
}

func (server *there) Follow(_ context.Context, action string) error { return server.do(action) }

func (server *there) Give(_ context.Context, order []byte, built ...string) error {
	if decodeErr := json.Unmarshal(order, &server.order); decodeErr != nil {
		return decodeErr
	}

	return server.do("give", built...)
}

func (server *there) Leave(context.Context) error { return server.do("leave") }

func (server *there) do(what string, with ...string) error {
	run := strings.Join(append([]string{"server", what}, with...), " ")

	return errors.Join(server.fake.record(run), server.fails[what])
}
