// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx,wrapcheck // Test names and fixtures are the specification.
package installation

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	mendsAgain = "\nOnce the cause is gone, leave the server on, and run again:\n" +
		"  cloud mend trial " + serverAddress +
		"\nIt closes what this run left open, then begins from the first question."
	noFileChanged = "No file of the server was changed. Once the cause is gone, run again:" +
		"\n  cloud mend trial " + serverAddress
	repairBegun = "The repair of trial may have begun. Its files are whole. Until this command" +
		"\nsays Done, it may not start, the keys from before may still enter, and the password" +
		" of alice may\nbe the new one already." + mendsAgain
)

func TestMendCloudAsksNoQuestionOfTheHostAndErasesNothing(t *testing.T) {
	t.Parallel()

	fake, human, paths := onPC(t)
	write(t, filepath.Join(paths.Working, hostKey), publicKey)
	write(t, filepath.Join(paths.Working, device), `{"address": "192.0.2.3"}`)
	server, mendErr := mendingFrom(t, fake, human, paths, nil)
	if mendErr != nil {
		t.Fatal(mendErr)
	}

	checkRuns(t, fake.ran, []string{
		"server check",
		"nix eval --json --no-update-lock-file path:" + paths.Working + "#", "nix build",
		"server give", "server unlock", "cat /run/monados-cloud/hosts/trial/key.pub",
		"ssh-keygen -l -f /mnt/persist/keys/ssh_host_ed25519_key",
		"ssh-keygen -y -f /mnt/persist/keys/ssh_host_ed25519_key",
		"server fill /system", "server mend", "server leave",
	})
	if at := read(t, filepath.Join(paths.Working, "devices", "trial.json")); !strings.Contains(
		at, `"address": "`+serverAddress+`"`,
	) {
		t.Errorf("after the mend the devices find the server by %s", at)
	}
	if !slices.Contains(fake.ran, "server give") || slices.ContainsFunc(
		fake.ran, func(run string) bool { return strings.Contains(run, "/format") },
	) {
		t.Errorf("the server gets the script that erases, in %q", fake.ran)
	}
	if server.order.Host != "trial" || server.order.System != "/system" ||
		server.order.Plan.Name != "alice" {
		t.Errorf("the server gets the order %+v", server.order)
	}
	for _, told := range []string{
		"\nDone. trial has the new version, and restarts now.",
		"kept there, in /persist/installer.log.",
		"\n  identity of trial: " + identity + "\n", "Run: ssh alice@" + serverAddress + "\n",
		"leave the menu that it shows\n   first. When it asks",
		"3. Keep this folder, with what you changed", "from an older copy of it lets a lost key in",
		"4. Copy it again to the stick", "delete the older copies there", toTheStick,
	} {
		if said := human.said[len(human.said)-1]; !strings.Contains(said, told) {
			t.Errorf("MendCloud() does not end with %q:\n%s", told, said)
		}
	}
}

func TestMendCloudSaysHowTheServerStartsWhenItStops(t *testing.T) {
	t.Parallel()

	const (
		untouched = touchedNone + "  cloud mend trial " + serverAddress
		restarts  = "trial is installed. When the console of the server asks for no passphrase," +
			"\nrestart the server on the page of the provider."
	)
	for step, want := range map[string]struct {
		failure error
		state   string
	}{
		"check":     {errServer, untouched},
		"nix eval":  {errProgram, untouched},
		"nix build": {errProgram, untouched},
		"give":      {errServer, untouched},
		"unlock":    {errServer, noFileChanged},
		"unlock ":   {ErrBegun, repairBegun},
		"unlock  ":  {ErrLost, repairBegun},
		"cat":       {errProgram, repairBegun},
		"ssh":       {errProgram, repairBegun},
		"fill":      {errServer, repairBegun},
		"mend":      {errServer, repairBegun},
		"mend ":     {ErrLost, repairBegun},
		"leave":     {errServer, restarts},
	} {
		fake, human, paths := onPC(t)
		if errors.Is(want.failure, errProgram) {
			fake.failing = step
		}
		_, mendErr := mendingFrom(
			t, fake, human, paths, map[string]error{strings.TrimSpace(step): want.failure},
		)
		told := fmt.Sprint(mendErr)
		others := slices.DeleteFunc(
			[]string{untouched, noFileChanged, repairBegun, restarts}, func(state string) bool {
				return state == want.state || !strings.Contains(told, state)
			},
		)
		if !errors.Is(mendErr, want.failure) || !strings.Contains(told, "\n"+want.state) ||
			len(others) != 0 ||
			strings.Contains(strings.Join(human.said, ""), "\nDone. trial") !=
				(want.state == restarts) ||
			strings.Contains(told, reachAgain) != (want.state == repairBegun) {
			t.Errorf("when %q fails, MendCloud() = %v, want %q", step, mendErr, want.state)
		}
	}
}

func TestMendCloudGoesNoFurtherThanAnError(t *testing.T) {
	t.Parallel()

	eachStop(t, func(stop *fault) error {
		fake, human, paths := onPC(t)
		fake.stop, human.stop = stop, stop
		_, mendErr := mendingFrom(t, fake, human, paths, nil)
		if len(stop.after) != 0 {
			t.Errorf("after %q failed, MendCloud() went on with %q", stop.at, stop.after)
		}

		return mendErr
	})
}

func TestMendCloudTakesAnInstalledCloudServerAlone(t *testing.T) {
	t.Parallel()

	for told, change := range map[string]func(started *Installation, fake *programs){
		"this folder has no such host: run this in the one that has it, or first take its files" +
			" from the disk of the server, by the last steps of the section of" +
			" installer/README.md that sent you here. It has no " + hostNix: func(
			started *Installation, _ *programs,
		) {
			remove(t, filepath.Join(started.paths.Working, hostNix))
		},
		errNoRole.Error(): func(_ *Installation, fake *programs) {
			fake.answers["nix-instantiate"] = `{"role": {"server": {}}}`
		},
		errPlaceholder.Error(): func(_ *Installation, fake *programs) {
			fake.answers["nix-instantiate"] = `{"placeholder": true, "role": {"cloud": {}}}`
		},
	} {
		fake, human, paths := onPC(t)
		started := installedAt(t, fake, human, paths)
		change(started, fake)
		mendErr := started.MendCloud(t.Context(), "trial", serverAddress, &there{fake: fake})
		if !strings.Contains(fmt.Sprint(mendErr), told) || human.said != nil ||
			slices.ContainsFunc(fake.ran, func(run string) bool {
				return strings.HasPrefix(run, "server ") || strings.HasPrefix(run, "nix eval")
			}) {
			t.Errorf("MendCloud() = %v, want %q, after %q", mendErr, told, fake.ran)
		}
	}
}

func installedAt(t *testing.T, fake *programs, human *person, paths Paths) *Installation {
	t.Helper()

	write(t, filepath.Join(paths.Working, hostNix), "the host")
	fake.answers["nix-instantiate"] = cloudHost

	return clouds(fake, human, paths)
}

func mendingFrom(
	t *testing.T, fake *programs, human *person, paths Paths, fails map[string]error,
) (*there, error) {
	t.Helper()

	fake.answers["cat"] = publicKey
	fake.answers["ssh-keygen -l"] = "256 " + identity + " no comment (ED25519)\n"
	fake.answers["ssh-keygen -y"] = "ssh-ed25519 AAAA\n"
	server := &there{fake: fake, fails: fails}

	return server, installedAt(t, fake, human, paths).MendCloud(
		t.Context(), "trial", serverAddress, server,
	)
}
