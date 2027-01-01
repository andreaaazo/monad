// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	ofTheServer = "age1pq1trial\n"
	noKeyReads  = `
The key that opens the secrets of trial, /persist/keys/age.txt on its disks, is missing or
damaged: the new version opens none. The first update that gives it one stops, and says how to make
the key again.`
	mostBytes        = 4096
	otherInTheFolder = `
Your folder has another public key of the secrets of trial than this server, or none. After your yes
this run writes the right one in hosts/trial/key.pub, and builds the new version again.`
	otherOnTheISO = `
This ISO has another public key of the secrets of trial than the server, or none: the new version
names the one of the server.`
	bringTheKey = `

Your folder needs the public key of this server before the next update, as this ISO had another one,
or none. Once it has started, do "Bring the Files of a Server into Your Folder" of
installer/README.md, then seal the secrets for that key, as the last step of its repair says.`
	sealAgain = `lets a lost key in again.
   Its public key of the secrets of trial was another one, or none, and now is right. If the folder
   has secrets, seal them for it before step 4, with a copy of the key of their owner for COPY, and
   update trial after:
     nix --extra-experimental-features 'nix-command flakes' run path:.#secrets -- sync COPY
4. Copy it again to the stick`
)

func TestRepairNamesTheKeyThatTheServerHolds(t *testing.T) {
	t.Parallel()

	for name, trial := range map[string]struct {
		change func(t *testing.T, server *owned)
		isTold bool
	}{
		"the ISO has the same":     {func(*testing.T, *owned) {}, false},
		"the ISO has another":      {keyOfTheISO, true},
		"BIOS started the PC":      {keyOfTheISOByBIOS, true},
		"the ISO lacks it":         {noKeyOfTheISO, true},
		"the ISO lacks the host":   {lacking(), false},
		"no version reads":         {lackingHere(oldOne), false},
		"an install forgot it":     {forgetting, true},
		"the folder does not read": {unreadable, false},
		"a repair was stopped":     {repairedBefore, false},
	} {
		server := mending(t, func(server *owned) { trial.change(t, server) })
		if server.failure != nil {
			t.Fatalf("%s, and Repair() = %v", name, server.failure)
		}
		persist := server.paths.Target + "/persist"
		server.checkOrder(t, []string{
			"mount --mkdir --options subvol=@persist,nodiscard /dev/opened " + persist,
			"age-keygen -y " + persist + "/keys/age.txt", "umount " + persist,
		})
		server.checkKey(t, name, ofTheServer)
		said := server.human.said
		last := said[len(said)-1]
		if slices.Contains(said, otherOnTheISO) != trial.isTold ||
			strings.HasSuffix(last, bringTheKey) != trial.isTold ||
			strings.Contains(last, "Your folder") != trial.isTold ||
			server.says("those of its last version") != (name == "the ISO lacks the host") {
			t.Errorf("%s, and Repair() says %q", name, said)
		}
	}
}

func TestRepairNamesNoKeyWhenTheServerHoldsNoneThatReads(t *testing.T) {
	t.Parallel()

	const other = "AGE-SECRET-KEY-PQ-1TRIAL"
	for name, printed := range map[string]string{
		"it is missing":        "",
		"it prints nothing":    "\n",
		"it is of two keys":    ofTheServer + ofTheServer,
		"it is of other kind":  "age1trial\n",
		"it has a capital":     "age1pq1triaL\n",
		"a word stands beside": "age1pq1trial desk\n",
		"its end is missing":   "age1pq1trial",
		"it is another half":   other + "\n",
	} {
		server := mending(t, func(server *owned) {
			server.fake.answers["age-keygen -y"] = printed
			if printed != "" {
				keyOfTheISO(t, server)

				return
			}
			lacking()(t, server)
			server.fake.failing, server.fake.failure = "age-keygen -y", exitError(1)
		})
		if server.failure != nil || server.says(other) || server.says("Your folder") {
			t.Errorf("%s, and Repair() = %v, said %q", name, server.failure, server.human.said)
		}
		server.checkKey(t, name, "")
	}
}

func TestRepairStopsWhenNothingSaysWhetherTheKeyReads(t *testing.T) {
	t.Parallel()

	for name, failure := range map[string]error{
		"age-keygen does not start": errProgram, "age-keygen is killed": exitError(-1),
	} {
		server := mending(t, func(server *owned) {
			keyOfTheISO(t, server)
			server.fake.failing, server.fake.failure = "age-keygen -y", failure
		})
		if !errors.Is(server.failure, failure) ||
			!strings.HasSuffix(fmt.Sprint(server.failure), unrepaired) || server.hasPassword() {
			t.Errorf("%s, and Repair() = %v", name, server.failure)
		}
		server.checkKey(t, name, "from the ISO")
	}
}

func TestRepairStopsWhenTheKeyOfTheISODoesNotRead(t *testing.T) {
	t.Parallel()

	server := mending(t, func(server *owned) {
		place := carried(server.paths) + "/" + hostKey
		write(t, server.paths.Working+"/"+hostNix, "from the ISO")
		drop(t, place)
		write(t, place+"/is", "a folder")
	})
	if !strings.Contains(fmt.Sprint(server.failure), "key.pub: is a directory") ||
		server.hasPassword() {
		t.Errorf("Repair() = %v", server.failure)
	}
}

func TestUnlockLeavesThePublicKeyThatTheServerHolds(t *testing.T) {
	t.Parallel()

	for name, trial := range map[string]struct{ named, holds, left, said string }{
		"the folder has the same":  {"age1pq1trial", ofTheServer, ofTheServer, ""},
		"the folder has another":   {"age1pq1old", ofTheServer, ofTheServer, otherInTheFolder},
		"the folder has none":      {"", ofTheServer, ofTheServer, otherInTheFolder},
		"neither has one":          {"", "", "", noKeyReads},
		"the server has two in it": {"", ofTheServer + ofTheServer, "", noKeyReads},
	} {
		server := onOwn(t, (*Installation).Unlock, func(server *owned) {
			server.named = trial.named
			server.holdsPublic(trial.holds)
			write(t, server.paths.Working+"/"+hostKey, "from a run before")
		})
		if server.failure != nil {
			t.Fatalf("%s, and Unlock() = %v", name, server.failure)
		}
		server.checkOrder(t, []string{
			"mount --mkdir --options umask=0077 /dev/disk/by-partlabel/monad-part1 " +
				server.paths.Target + "/boot",
			"ssh-keygen -l -f " + server.paths.Target + "/persist/keys/ssh_host_ed25519_key",
			"age-keygen -y " + server.paths.Target + "/persist/keys/age.txt",
			"mkpasswd --method=yescrypt --stdin",
		})
		told := slices.DeleteFunc(
			[]string{otherInTheFolder, noKeyReads}, func(words string) bool {
				return !slices.Contains(server.human.said, words)
			},
		)
		if left := read(t, server.paths.Working+"/"+hostKey); left != trial.left ||
			strings.Join(told, "") != trial.said {
			t.Errorf("%s: Unlock() leaves %q, and says %q", name, left, told)
		}
	}
}

func TestUnlockStopsBeforeTheYesOnAKeyThatNoVersionCanHave(t *testing.T) {
	t.Parallel()

	for told, change := range map[string]func(server *owned){
		"compare the key of the secrets: the key that opens the secrets of trial," +
			" /persist/keys/age.txt on its disk, is missing or\ndamaged, and hosts/trial/key.pub" +
			" of your folder names it. Move that file out of the folder, so that\nthe new" +
			" version opens no secret": func(server *owned) { server.holdsPublic("") },
		"compare the key of the secrets: the program failed": func(server *owned) {
			server.fake.failing = "age-keygen"
		},
		"read the identity of the server: the program failed": func(server *owned) {
			server.fake.failing = "ssh-keygen -l -f /"
		},
	} {
		server := onOwn(t, (*Installation).Unlock, func(server *owned) {
			server.named = "age1pq1old"
			change(server)
		})
		if !strings.Contains(fmt.Sprint(server.failure), told) ||
			errors.Is(server.failure, ErrBegun) || server.hasPassword() ||
			server.says("Type repair") || server.says(noKeyReads) {
			t.Errorf("Unlock() = %v, want %q, after %q", server.failure, told, server.human.said)
		}
		server.attempt.checkClosed(t)
	}
}

func TestMendCloudBuildsTheVersionAgainForTheKeyOfTheServer(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]func(place string){
		"another": func(place string) { write(t, place, "age1pq1old\n") },
		"none":    func(string) {},
	} {
		fake, human, paths := onPC(t)
		change(filepath.Join(paths.Working, hostKey))
		buildsAgain(fake)
		server, mendErr := mendingFrom(t, fake, human, paths, nil)
		if mendErr != nil {
			t.Fatal(mendErr)
		}
		checkRuns(t, fake.ran, []string{
			"server check", "nix eval", "nix build", "server give", "server unlock",
			"cat /run/monados-cloud/hosts/trial/key.pub", "nix eval", "nix build", "server give",
			"ssh-keygen -l", "ssh-keygen -y", "server fill /again", "server mend", "server leave",
		})
		if held := read(t, filepath.Join(paths.Working, hostKey)); held != publicKey ||
			server.order.System != "/again" ||
			!strings.Contains(human.said[len(human.said)-1], sealAgain) {
			t.Errorf("%s: the folder has %q, the order is %+v, and the end says %q",
				name, held, server.order, human.said)
		}
	}
}

func TestMendCloudTellsTheServerTheKeyOfTheFolder(t *testing.T) {
	t.Parallel()

	for _, both := range []string{publicKey, ""} {
		fake, human, paths := onPC(t)
		if both != "" {
			write(t, filepath.Join(paths.Working, hostKey), both)
		}
		fake.watch = func(string) { fake.answers["cat"] = both }
		server, mendErr := mendingFrom(t, fake, human, paths, nil)
		builds := strings.Count(strings.Join(fake.ran, "\n"), "nix eval ")
		if mendErr != nil || server.order.Named != strings.TrimSpace(both) || builds != 1 ||
			strings.Contains(human.said[len(human.said)-1], "sync COPY") {
			t.Errorf("MendCloud() = %v, tells %q, and evaluates %d times",
				mendErr, server.order.Named, builds)
		}
	}
}

func TestTheFolderTakesOneKeyAloneOfAServer(t *testing.T) {
	t.Parallel()

	const old = "age1pq1old\n"
	for _, left := range []string{
		"", "two\nlines\n", publicKey + publicKey, longKey(mostBytes + 1),
	} {
		if held, runErr := leaving(t, installing, left); held != old ||
			!errors.Is(runErr, errNotOneKey) {
			t.Errorf("InstallCloud() = %v on %q, and the folder has %q", runErr, left, held)
		}
		if held, runErr := leaving(t, mendingFrom, left); held != old ||
			!errors.Is(runErr, errNotOneKey) {
			t.Errorf("MendCloud() = %v on %q, and the folder has %q", runErr, left, held)
		}
	}
	held, mendErr := leaving(t, mendingFrom, longKey(mostBytes))
	if mendErr != nil || held != longKey(mostBytes) {
		t.Errorf("MendCloud() = %v, and the folder has %d bytes", mendErr, len(held))
	}
}

func TestMendCloudStopsOnAFileOfTheFolderThatIsNotOneKey(t *testing.T) {
	t.Parallel()

	const (
		step  = "read the public key in the folder: "
		wrong = step + "hosts/trial/key.pub of this folder is not one public key: delete it, and" +
			" run this again. The\nright one comes from the server\nThis run touched no disk"
	)
	for _, trial := range []struct{ file, holds, told string }{
		{"/is", "a folder", "/hosts/trial/key.pub: is a directory\nThis run touched no disk"},
		{"", "", wrong},
		{"", "age1pq1one\nage1pq1two\n", wrong},
	} {
		fake, human, paths := onPC(t)
		write(t, filepath.Join(paths.Working, hostKey)+trial.file, trial.holds)
		_, mendErr := mendingFrom(t, fake, human, paths, nil)
		if !strings.Contains(fmt.Sprint(mendErr), trial.told) ||
			slices.ContainsFunc(fake.ran, func(run string) bool {
				return strings.HasPrefix(run, "nix eval")
			}) {
			t.Errorf("MendCloud() = %v, want %q, after %q", mendErr, trial.told, fake.ran)
		}
	}
}

func TestRepairStopsBeforeTheYesWhenTheIdentityDoesNotRead(t *testing.T) {
	t.Parallel()

	server := mending(t, func(server *owned) { server.fake.failing = "ssh-keygen -l -f /" })
	failure := fmt.Sprint(server.failure)
	if !strings.Contains(failure, "read the identity of the server: the program failed") ||
		!strings.HasSuffix(failure, unrepaired) || server.says("Type repair") ||
		server.ranOne("nixos-install") || server.hasPassword() {
		t.Errorf("Repair() = %q, after %q", failure, server.fake.ran)
	}
}

func TestRepairSaysWhoseFilesItTakesWhenItRunsAgain(t *testing.T) {
	t.Parallel()

	server := mending(t, func(server *owned) { lacking()(t, server) })
	server.human.said = nil
	again := installer(server.fake, server.human, server.paths).Repair(t.Context(), "trial")
	said := "\nThis ISO has no files of trial: those that an earlier command left in " +
		server.paths.Working + " are used."
	if server.failure != nil || again != nil || !slices.Contains(server.human.said, said) ||
		server.says("are those of this ISO") {
		t.Errorf("Repair() = %v, and says %q", again, server.human.said)
	}
}

func (machine *owned) checkKey(t *testing.T, name, want string) {
	t.Helper()

	got := ""
	if slices.Contains(filesIn(t, machine.paths.Working+"/hosts/trial"), keyFile) {
		got = read(t, machine.paths.Working+"/"+hostKey)
	}
	isTold := slices.Contains(machine.human.said, noKeyReads)
	if got != want || isTold != (want == "") {
		t.Errorf("%s: Repair() has the key %q, want %q, and said %q", name, got, want,
			machine.human.said)
	}
}

// buildsAgain gives another system once the disk of the server is open.
func buildsAgain(fake *programs) {
	maps.DeleteFunc(fake.answers, func(run, _ string) bool {
		return strings.HasPrefix(run, "nix build ")
	})
	fake.answers["nix build"] = "/before\n"
	fake.watch = func(run string) {
		if run == "server unlock" {
			fake.answers["nix build"] = "/again\n"
		}
	}
}

type onServer func(
	t *testing.T, fake *programs, human *person, paths Paths, fails map[string]error,
) (*there, error)

// leaving runs against a server that leaves this as its public key, and gives what the folder,
// which had another, holds after.
func leaving(t *testing.T, run onServer, public string) (string, error) {
	t.Helper()

	fake, human, paths := onPC(t)
	write(t, filepath.Join(paths.Working, hostKey), "age1pq1old\n")
	write(t, filepath.Join(paths.Working, device), `{"address": "`+serverAddress+`"}`)
	fake.watch = func(ran string) {
		if strings.HasPrefix(ran, "cat ") {
			fake.answers["cat"] = public
		}
	}
	_, runErr := run(t, fake, human, paths, nil)

	return read(t, filepath.Join(paths.Working, hostKey)), runErr
}

func longKey(size int) string {
	return "age1pq1" + strings.Repeat("q", size-len("age1pq1")-1) + "\n"
}

// holdsPublic has the key of the server give this public half, or not read.
func (machine *owned) holdsPublic(public string) {
	machine.fake.answers["age-keygen -y"] = public
	if public == "" {
		machine.fake.failing, machine.fake.failure = "age-keygen -y", exitError(1)
	}
}

func keyOfTheISO(t *testing.T, server *owned) {
	t.Helper()

	write(t, carried(server.paths)+"/"+hostKey, "from the ISO")
}

func keyOfTheISOByBIOS(t *testing.T, server *owned) {
	t.Helper()

	keyOfTheISO(t, server)
	delete(server.system(t), uefiFile)
	clear(server.variables)
}

func noKeyOfTheISO(t *testing.T, server *owned) {
	t.Helper()

	drop(t, carried(server.paths)+"/"+hostKey)
}

// unreadable is the folder of the person, which a repair has no need to open.
func unreadable(t *testing.T, server *owned) {
	t.Helper()

	folder := server.paths.Target + machineFolder
	chmod(t, folder, 0)
	t.Cleanup(func() { chmod(t, folder, privateFolder) })
}

// repairedBefore is a repair stopped before this one, in the same start of the ISO, when the
// server had another key.
func repairedBefore(t *testing.T, server *owned) {
	t.Helper()

	server.fake.answers["age-keygen -y"] = "age1pq1before\n"
	human := &person{types: answering(recovery, "it", "no")}
	before := installer(server.fake, human, server.paths).Repair(t.Context(), "trial")
	if before == nil || read(t, server.paths.Working+"/"+hostKey) != "age1pq1before\n" {
		t.Fatalf("Repair() = %v, and the key is another", before)
	}
	server.fake.answers["age-keygen -y"], server.fake.ran = ofTheServer, nil
}
