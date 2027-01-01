// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,gosec,maintidx // Names and fixtures.
package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	vaderKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIME1tQ6XE3Yi7Ai/MDlpOeq4XtNRpQL5tcLXCZ5eJ0MW"

	restart = " runs it now. A restart may still bring the version before back, which lets in " +
		"who went out. So, once it can stop for some minutes:\n  ssh alice@192.0.2.1\n  sudo " +
		"systemctl reboot\n"
	console = "It then waits for the passphrase of its disk, on its console, on the page of the " +
		"provider. "
	confirm = "Within ten minutes of its return enter again, and do what the greeting says. Once " +
		"all of it works, take the version before away there:\n  sudo monad-boot retire\n  sudo " +
		"nix-env --profile /nix/var/nix/profiles/system --delete-generations old\n"
	takes = " takes the version that the folder makes now, all that waits there with it. It asks " +
		"your password there twice: to try it, then to keep it.\n"
)

// fleet is what the round of the servers finds on the terminal of the person: nh, ssh, Nix, and
// neither the agent nor the history of the folder.
type fleet struct {
	t      *testing.T
	folder string
}

// TestEachServerTakesTheVersionOfTheFolder is one that takes it, one that keeps it already, one
// that only tried it, and one of each fault: the round goes on after it.
func TestEachServerTakesTheVersionOfTheFolder(t *testing.T) {
	t.Parallel()

	one := fleets(t)
	stands := func(name, address string) *server {
		return &server{Address: address, Identity: vaderKey, Name: name, User: "alice"}
	}
	cloud := stands("vader", "192.0.2.1")
	cloud.Cloud = true
	stranger, nobody, torn := stands(
		"strange",
		"192.0.2.4",
	), stands(
		"nobody",
		"192.0.2.4",
	), stands(
		"torn",
		"",
	)
	stranger.Name, nobody.User = "strange", ""
	six := stands("six", "2001:db8::1")
	key := stands("key", "192.0.2.5")
	key.Identity = "ssh-ed25519 A\nB"
	printed, err := one.goes(
		stands("off", "192.0.2.3"),
		cloud,
		stands("r2d2", "192.0.2.2"),
		stands(
			"wrong",
			"-oProxyCommand=x",
		),
		stands("zone", "fe80::1%eth0"),
		key,
		torn,
		nobody,
		stranger,
		stands("fails", "192.0.2.7"),
		stands("tried", "192.0.2.8"),
		six,
	)
	twice := "nh on the terminal\nnh on the terminal\n\n"
	want := "\nvader" + takes + twice + "vader" + restart + console + confirm +
		"\nr2d2 has the version of the folder already. Enter it: until its greeting has nothing " +
		"left to type, the version before may come back, which lets in who went out.\n" +
		"\nfails" + takes +
		"nh on the terminal\n\ntried" + takes + twice + "tried" +
		strings.Replace(restart, "192.0.2.1", "192.0.2.8", 1) + confirm +
		"\nsix" + takes + twice + "six" +
		strings.Replace(restart, "192.0.2.1", "2001:db8::1", 1) + confirm +
		"\nNot updated:\n  off: ssh says: no route\n"
	want += "  " + strings.Join(
		[]string{"wrong", "zone", "key", "torn", "nobody", "strange"},
		": "+byHand+"\n  ",
	) + ": " + byHand + "\n  fails: nh os test did not end well, as it says above\n" +
		"monad-folder: some servers are not updated\n"
	if err == nil || printed != want {
		t.Fatalf("it says\n%s\nand not\n%s: %v", printed, want, err)
	}
	log := one.told()
	for _, word := range []string{"test", "switch"} {
		if strings.Count(log, "nh os "+word+" path:/the/folder --hostname vader "+
			"--build-host alice@192.0.2.1 --target-host alice@192.0.2.1\n") != 1 {
			t.Errorf("nh is told\n%s", log)
		}
	}
	const opts = "-o ConnectTimeout=10 -o GlobalKnownHostsFile=none -o HostKeyAlias=server " +
		"-o StrictHostKeyChecking=yes -o UpdateHostKeys=no -o UserKnownHostsFile=/"
	for _, asked := range []string{
		"ssh " + opts, "opts " + opts, "knows server " + vaderKey + "\n",
		" alice@192.0.2.1 readlink --canonicalize /run/current-system " +
			"/nix/var/nix/profiles/system\n",
		" alice@2001:db8::1 readlink ",
		" --build-host alice@[2001:db8::1] --target-host alice@[2001:db8::1]\n",
	} {
		if !strings.Contains(log, asked) {
			t.Errorf("nobody is told %s, but\n%s", asked, log)
		}
	}
	if count := strings.Count(log, "nh os "); count != 7 {
		t.Errorf("nh runs %d times", count)
	}
}

// TestAStopSaysWhichServersAreLeft is one that comes as the second of three takes its version:
// the first one has it.
func TestAStopSaysWhichServersAreLeft(t *testing.T) {
	t.Parallel()

	one := fleets(t)
	stands := func(name, address string) *server {
		return &server{Address: address, Identity: vaderKey, Name: name, User: "alice"}
	}
	printed, err := one.goes(stands("vader", "192.0.2.1"), stands("tried", "192.0.2.9"),
		stands("off", "192.0.2.1"))
	if err == nil || !strings.Contains(printed, "\nvader runs it now. ") ||
		!strings.HasSuffix(printed, "\nNot updated:\n  tried: you stopped it\n  off: you "+
			"stopped it\nmonad-folder: some servers are not updated\n") {
		t.Fatalf("it says\n%s: %v", printed, err)
	}
	if count := strings.Count(one.told(), "nh os "); count != 3 {
		t.Errorf("nh runs %d times", count)
	}
}

// TestOneServerThatIsLeftIsAnEndToo is the only one there is.
func TestOneServerThatIsLeftIsAnEndToo(t *testing.T) {
	t.Parallel()

	printed, err := fleets(t).goes(&server{
		Address: "192.0.2.3", Identity: vaderKey, Name: "off", User: "alice",
	})
	if err == nil || printed != "\nNot updated:\n  off: ssh says: no route\nmonad-folder: some "+
		"servers are not updated\n" {
		t.Fatalf("it says %s: %v", printed, err)
	}
}

// TestAFolderThatDoesNotEvaluateUpdatesNoServer is one that a server could not be made of.
func TestAFolderThatDoesNotEvaluateUpdatesNoServer(t *testing.T) {
	t.Parallel()

	one := fleets(t)
	trial.Fill(t, one.folder, map[string]string{"broken": ""})
	printed, err := one.goes(&server{Name: "vader"})
	if err == nil || !strings.HasPrefix(printed, "monad-folder: no server is updated: ") ||
		strings.Contains(one.told(), "nh ") {
		t.Fatalf("it says %s: %v", printed, err)
	}
}

// TestReadsWhereEachServerIs is a folder with one of each: a file that does not read gives no
// address, and one that is not there neither.
//
//nolint:paralleltest // It sets PATH.
func TestReadsWhereEachServerIs(t *testing.T) {
	one := departs(t, nil)
	for file, content := range map[string]string{
		"devices/vader.json": `{"address":"192.0.2.1","identity":"` + vaderKey + `","version":1}`,
		"devices/torn.json":  `{"address":"192.0.2.6"`, "hosts/torn/host.nix": served,
		"hosts/none/host.nix": `{"role":{"cloud":{"address":1}},"user":"bob"}`,
	} {
		one.desk.Write(file, content)
	}
	kept := one.desk.History(t, "desk", "git")
	here, err := kept.Here(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	folder := &state{Look: &look.Look{History: kept}, nix: one.given.nix(), of: here}
	servers, err := folder.servers(t.Context(), "lap")
	if err != nil {
		t.Fatal(err)
	}
	found, err := json.Marshal(servers)
	want := `{"none":{"address":"","identity":"","name":"none","user":"bob","cloud":true},` +
		`"torn":{"address":"","identity":"","name":"torn","user":"alice","cloud":false},` +
		`"vader":{"address":"192.0.2.1","identity":"` + vaderKey +
		`","name":"vader","user":"alice","cloud":false}}`
	if err != nil || string(found) != want {
		t.Fatalf("it reads\n%s\nand not\n%s: %v", found, want, err)
	}
}

func fleets(t *testing.T) *fleet {
	t.Helper()

	one := &fleet{folder: t.TempDir(), t: t}
	stand, err := filepath.Abs("../../internal/trial/testdata/stand")
	if err != nil {
		t.Fatal(err)
	}
	cat, err := exec.LookPath("cat")
	if err != nil {
		t.Fatal(err)
	}
	log := one.folder + "/log"
	for name, story := range map[string]string{
		"ssh": "all=$*\nfile=${all#*UserKnownHostsFile=}\n" +
			"echo \"knows $(cat \"${file%% *}\")\" >>" + log +
			"\ncase $all in *192.0.2.2*) echo /new; echo /new ;; " +
			"*192.0.2.3*) echo first >&2; echo 'no route' >&2; exit 255 ;; " +
			"*192.0.2.8*) echo /new; echo /old ;; *) echo /old; echo /old ;; esac",
		"nh": "echo \"opts $NH_SSHOPTS\" >>" + log + "\necho nh on the terminal\n" +
			"case \"$*\" in *192.0.2.7*) exit 1 ;; *192.0.2.9*) kill -INT $PPID; waits=0; " +
			"while [ $waits -lt 3000000 ]; do waits=$((waits + 1)); done ;; esac",
		nix: "[ ! -e " + one.folder + "/broken ] || { echo 'error: why' >&2; exit 1; }\n" +
			"case \"$*\" in *attrNames*) echo '[\"vader\",\"r2d2\",\"off\",\"wrong\",\"zone\"," +
			"\"key\",\"torn\",\"nobody\",\"fails\",\"tried\",\"six\"]' ;; *) echo /new ;; esac",
	} {
		trial.Fill(t, one.folder, map[string]string{
			name + "/story": "echo \"${0##*/} $*\" >>" + log + "\n" + story + "\n",
		})
		if err = os.Symlink(stand, filepath.Join(one.folder, name, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err = os.Symlink(cat, filepath.Join(one.folder, "nh", "cat")); err != nil {
		t.Fatal(err)
	}

	return one
}

// goes is the round, as root starts it: with no more in its environment.
func (one *fleet) goes(servers ...*server) (string, error) {
	one.t.Helper()

	which, err := json.Marshal(servers)
	if err != nil {
		one.t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		one.t.Fatal(err)
	}
	file := write(one.t, &settings{Folder: "/the/folder"})
	runs := exec.CommandContext(one.t.Context(), self, file, updatesWord, string(which))
	runs.Env = []string{
		"PATH=" + one.folder + "/nh:" + one.folder + "/ssh:" + one.folder + "/nix",
	}
	printed, err := runs.CombinedOutput()
	if _, ended := errors.AsType[*exec.ExitError](err); err != nil && !ended {
		one.t.Fatal(err)
	}

	return string(printed), err
}

// told is each line that a program was called with.
func (one *fleet) told() string {
	one.t.Helper()

	content, err := os.ReadFile(one.folder + "/log")
	if err != nil {
		one.t.Fatal(err)
	}

	return string(content)
}
