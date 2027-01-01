// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,gosec,maintidx // Names and fixtures.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/meet"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	vaderKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIME1tQ6XE3Yi7Ai/MDlpOeq4XtNRpQL5tcLXCZ5eJ0MW"

	restart = " runs it now. A restart may still bring the version before back, which lets in " +
		"who went out. So, once it can stop for some minutes:\n  ssh alice@192.0.2.1\n  sudo " +
		"systemctl reboot\n"
	console = "It then waits for the passphrase of its disk, on its console, on the page of the " +
		"provider. "
	confirm = "Within ten minutes of its return enter again, and do what the greeting says.\n"
	wait    = "\nType yes once its greeting has nothing left to type, or nothing to leave it: "
	good    = " keeps the version for good. The one before still lets in who went out. Once all " +
		"of " +
		"it works, take that away there:\n  sudo monad-boot retire\n  sudo nix-env --profile " +
		"/nix/var/nix/profiles/system --delete-generations old\n"
	has = " has the version of the folder already. It asks your password there, to say whether " +
		"it " +
		"stays.\n"
	shuts = " first takes no more files from any device, until it is updated. It asks your " +
		"password there.\n"
	notYet = ": its version is not confirmed: a restart may bring back the one before\n"
	takes  = " takes the version that your folder makes now. It asks your password there twice: " +
		"to " +
		"try it, then to keep it.\n"
)

// asStop is the owner who stops the round while a server is asked.
const asStop = `kill -INT $PPID
	waits=0
	while [ $waits -lt 3000000 ]; do waits=$((waits + 1)); done`

// asSSH stands for ssh: vader has the version once nh gave it, and does not answer at first, then
// has something left to type; back never keeps it, though it has nothing left to type.
const asSSH = `all=$*
file=${all#*UserKnownHostsFile=}
at=$(echo "$all" | grep -o 'alice@[^ ]*')
echo "knows $at $(cat "${file%% *}")" >>FOLDER/log
case $all in
*'198.51.100.2 sudo sh -c '*) echo 'chown: no' >&2; exit 1 ;;
*' sudo sh -c '*) ;;
*'192.0.2.1 sudo monad-boot stays')
	echo again >>FOLDER/said
	case $(grep -c again FOLDER/said) in
	1) exit 255 ;;
	2) echo 'monad-boot: type it'; exit 65 ;;
	esac ;;
*'192.0.2.2 sudo monad-boot stays' | *'192.0.2.6 sudo monad-boot stays') ;;
*'198.51.100.1 sudo monad-boot stays') STOPS ;;
*'monad-boot stays') exit 1 ;;
*192.0.2.2* | *198.51.100.1*) echo /new; echo /new ;;
*192.0.2.3*) echo first >&2; echo 'no route' >&2; exit 255 ;;
*192.0.2.8*) echo /new; echo /old ;;
*192.0.2.1*) if [ -e FOLDER/gave ]; then echo /new; echo /new; else echo /old; echo /old; fi ;;
*) echo /old; echo /old ;;
esac`

// asNh stands for nh.
const asNh = `file=${NH_SSHOPTS##*UserKnownHostsFile=}
echo "opts $NH_SSHOPTS" >>FOLDER/log
echo "nh knows $(echo "$*" | grep -o 'alice@[^ ]*' | head -n 1) $(cat "$file")" >>FOLDER/log
echo nh on the terminal
case "$*" in
*'switch '*192.0.2.1*) : >FOLDER/gave ;;
*192.0.2.7*) exit 1 ;;
*192.0.2.9*) STOPS ;;
esac`

// fleet is what the round of the servers finds on the terminal of the person: nh, ssh, Nix, and
// neither the agent nor the history of the folder.
type fleet struct {
	t      *testing.T
	folder string
}

// TestEachServerTakesTheVersionOfTheFolder is one that takes it, one that keeps it already, and
// one of each fault: the round goes on after it. Each has an identity of its own, and no server
// restarts before all have the version.
func TestEachServerTakesTheVersionOfTheFolder(t *testing.T) {
	t.Parallel()

	one := fleets(t)
	stands := func(name, address string) *server {
		return &server{
			Address: address, Identity: vaderKey[:len(vaderKey)-2] + name[:2], Name: name,
			User: "alice",
		}
	}
	cloud, nobody, key := stands("vader", "192.0.2.1"), stands("nobody", "192.0.2.4"),
		stands("key", "192.0.2.5")
	cloud.Cloud, nobody.User, key.Identity = true, "", "ssh-ed25519 A\nB"
	printed, err := one.goes(
		strings.Repeat("yes\n", 5)+"\n",
		stands("off", "192.0.2.3"),
		cloud,
		stands("r2d2", "192.0.2.2"),
		stands("wrong", "-oProxyCommand=x"),
		stands("zone", "fe80::1%eth0"),
		key,
		stands("torn", ""),
		nobody,
		stands(
			"strange",
			"192.0.2.4",
		),
		stands("held", "198.51.100.2"),
		stands("fails", "192.0.2.7"),
		stands("tried", "192.0.2.8"),
		stands("back", "192.0.2.6"),
		stands("six", "2001:db8::1"),
	)
	twice := takes + "nh on the terminal\nnh on the terminal\n\n"
	tells := func(name, address string) string {
		return name + strings.Replace(restart, "192.0.2.1", address, 1) + confirm + wait
	}
	want := "\n" + strings.Join(
		[]string{"vader", "held", "fails", "tried", "back", "six", ""}, shuts+"\n",
	)
	want = strings.Replace(want, "\n\nfails", "\nchown: no\n\nfails", 1)
	want += "r2d2" + has + "\nr2d2" + good + "\nvader" + twice + "fails" + takes +
		"nh on the terminal\n\ntried" + twice + "back" + twice + "six" + twice + "vader" +
		restart + console + confirm + wait + "\nvader does not answer yet, or not as " +
		"itself.\n" + wait + "monad-boot: type it\n" + wait + "\nvader" + good + "\n" +
		tells("tried", "192.0.2.8") + "\n" + tells("back", "192.0.2.6") + "\n" +
		tells("six", "2001:db8::1")
	hand := strings.Join([]string{"wrong", "zone", "key", "torn", "nobody"}, ": "+byHand+"\n  ")
	want += "\nNot updated:\n  off: ssh says: no route\n  " + hand + ": " + byHand +
		"\n  strange: strange does not evaluate: error: none\n  held: it still takes files " +
		"from who went out, as it says above\n  fails: nh os test did not end well, as it " +
		"says above: \"When Something Goes Wrong\" of README.md says what to do\n  tried: it " +
		"does not say whether the version stays: enter it, and do what its greeting says\n  " +
		"back: it went back to the version before, which lets in who went out\n  six" + notYet +
		"monad-folder: some servers are not updated\n"
	if err == nil || printed != want {
		t.Fatalf("it says\n%s\nand not\n%s: %v", printed, want, err)
	}
	log := one.told()
	for _, word := range []string{"test", "switch"} {
		if strings.Count(log, "nh os "+word+" path:/the/cache/tree --hostname vader "+
			"--build-host alice@192.0.2.1 --target-host alice@192.0.2.1\n") != 1 {
			t.Errorf("nh is told\n%s", log)
		}
	}
	const opts = "-o ConnectTimeout=10 -o GlobalKnownHostsFile=none -o HostKeyAlias=server " +
		"-o StrictHostKeyChecking=yes -o UpdateHostKeys=no -o UserKnownHostsFile=/"
	for _, asked := range []string{
		"ssh " + opts, "opts " + opts, "knows alice@192.0.2.1 server " +
			vaderKey[:len(vaderKey)-2] + "va\n",
		"knows alice@192.0.2.8 server " + vaderKey[:len(vaderKey)-2] + "tr\n",
		"nh knows alice@192.0.2.1 server " + vaderKey[:len(vaderKey)-2] + "va\n",
		" alice@192.0.2.1 readlink --canonicalize /run/current-system " +
			"/nix/var/nix/profiles/system\n",
		" alice@2001:db8::1 readlink ",
		" --build-host alice@[2001:db8::1] --target-host alice@[2001:db8::1]\n",
	} {
		if !strings.Contains(log, asked) {
			t.Errorf("nobody is told %s, but\n%s", asked, log)
		}
	}
	if count := strings.Count(log, "nh os "); count != 9 {
		t.Errorf("nh runs %d times", count)
	}
}

// TestAServerIsShutBeforeItsUpdate is the step that root types there, run on a folder of this test:
// it is taken from the account first, and what came since the second goes, while what was there
// stays, as the newest folder of who has no other may be that. With no day nothing goes.
func TestAServerIsShutBeforeItsUpdate(t *testing.T) {
	t.Parallel()

	for name, tried := range map[string]struct {
		since func(time.Time) []string
		left  string
		pkill string
		ends  int
	}{
		"since a day": {left: "before", pkill: "exit 1", since: fromNow},
		"never": {
			left: "before since", pkill: "exit 0", since: func(time.Time) []string { return nil },
		},
		"with who is in it still there": {
			ends: 1, left: "before since", pkill: "exit 3", since: fromNow,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			home := t.TempDir()
			left, done, ends := shutsThere(t, home, tried.pkill, tried.since)
			place := "../.." + home
			want := "chown root: /var/lib/" + place + "/sealed\npkill -KILL -u " + place + "\n"
			if left != tried.left || done != want || ends != tried.ends {
				t.Errorf("it ends with %d, leaves %s and does %s", ends, left, done)
			}
		})
	}
}

// TestAServerWithNoAccountHasNothingToShut is one of a version that carried no folder yet.
func TestAServerWithNoAccountHasNothingToShut(t *testing.T) {
	t.Parallel()

	said, err := exec.CommandContext(t.Context(), "sh", "-c",
		fmt.Sprintf(shut, "../.."+t.TempDir()), "sh", "1").CombinedOutput()
	if err != nil || len(said) != 0 {
		t.Errorf("it says %s: %v", said, err)
	}
}

// TestTheDayIsTold is a server whose files since a day go.
func TestTheDayIsTold(t *testing.T) {
	t.Parallel()

	one := fleets(t)
	day := time.Date(2026, time.December, 31, 0, 0, 0, 0, time.Now().Location())
	printed, err := one.goes("", &server{
		Address: "192.0.2.7", Identity: vaderKey, Name: "fails", Since: "2026-12-31", User: "alice",
	})
	if err == nil ||
		!strings.HasPrefix(printed, "\nfails first takes no more files from any device, "+
			"until it is updated, and deletes what came since 2026-12-31: the devices that are in "+
			"leave theirs again. It asks your password there.\n") {
		t.Fatalf("it says %s: %v", printed, err)
	}
	if !strings.Contains(one.told(), " sh @"+strconv.FormatInt(day.Unix(), 10)+"\n") {
		t.Errorf("ssh is told\n%s", one.told())
	}
}

// TestAStopSaysWhichServersAreLeft is one that comes while a server takes its version, and one that
// comes while a server is asked whether it keeps the one that it has: each says what is true of it,
// and one that was left before keeps its own reason.
func TestAStopSaysWhichServersAreLeft(t *testing.T) {
	t.Parallel()

	const stopped = ": you stopped it\n"
	stands := func(name, address string) *server {
		return &server{Address: address, Identity: vaderKey, Name: name, User: "alice"}
	}
	for name, tried := range map[string]struct {
		left    string
		servers []*server
		runs    int
	}{
		"while it takes its version": {
			left: "  vader" + notYet + "  gone: ssh says: no route\n  tried" + stopped +
				"  off" + stopped,
			servers: []*server{
				stands("vader", "192.0.2.1"), stands("gone", "192.0.2.3"),
				stands("r2d2", "192.0.2.2"), stands("tried", "192.0.2.9"),
				stands("off", "192.0.2.1"),
			},
			runs: 3,
		},
		"while it is asked": {
			left:    "  kept" + notYet + "  off" + stopped,
			servers: []*server{stands("kept", "198.51.100.1"), stands("off", "192.0.2.1")},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			one := fleets(t)
			printed, err := one.goes("yes\n", tried.servers...)
			if err == nil || strings.Contains(printed, "runs it now") || !strings.HasSuffix(
				printed,
				"\nNot updated:\n"+tried.left+"monad-folder: some servers are not updated\n",
			) {
				t.Fatalf("it says\n%s: %v", printed, err)
			}
			if count := strings.Count(one.told(), "nh os "); count != tried.runs {
				t.Errorf("nh runs %d times", count)
			}
		})
	}
}

// TestOneServerThatIsLeftIsAnEndToo is the only one there is.
func TestOneServerThatIsLeftIsAnEndToo(t *testing.T) {
	t.Parallel()

	printed, err := fleets(t).goes("", &server{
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
	printed, err := one.goes("", &server{
		Address: "192.0.2.1", Identity: vaderKey, Name: "vader", User: "alice",
	})
	if err == nil || printed != "\nNot updated:\n  vader: vader does not evaluate: error: why\n"+
		"monad-folder: some servers are not updated\n" || strings.Contains(one.told(), "nh ") ||
		strings.Contains(one.told(), "ssh ") {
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
	log := one.folder + "/log"
	for name, story := range map[string]string{
		"ssh": strings.NewReplacer("FOLDER", one.folder, "STOPS", asStop).Replace(asSSH),
		"nh":  strings.NewReplacer("FOLDER", one.folder, "STOPS", asStop).Replace(asNh),
		nix: "[ ! -e " + one.folder + "/broken ] || { echo 'error: why' >&2; exit 1; }\n" +
			"case \"$*\" in *.strange.*) echo 'error: none' >&2; exit 1 ;; *) echo '[\"/new\"]' " +
			";; " +
			"esac",
	} {
		trial.Fill(t, one.folder, map[string]string{
			name + "/story": "echo \"${0##*/} $*\" >>" + log + "\n" + story + "\n",
		})
		if err = os.Symlink(stand, filepath.Join(one.folder, name, name)); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"cat", "grep", "head"} {
		tool, toolErr := exec.LookPath(name)
		if toolErr == nil {
			toolErr = os.Symlink(tool, filepath.Join(one.folder, "nh", name))
		}
		if toolErr != nil {
			t.Fatal(toolErr)
		}
	}

	return one
}

// goes is the round, as root starts it: with no more in its environment, and what the person types.
func (one *fleet) goes(types string, servers ...*server) (string, error) {
	one.t.Helper()

	which, err := json.Marshal(servers)
	if err != nil {
		one.t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		one.t.Fatal(err)
	}
	file := write(one.t, &settings{Cache: "/the/cache", Carry: meet.Door{Account: "monad-folder"}})
	runs := exec.CommandContext(one.t.Context(), self, file, updatesWord, string(which))
	runs.Env = []string{
		"PATH=" + one.folder + "/nh:" + one.folder + "/ssh:" + one.folder + "/nix",
	}
	runs.Stdin = strings.NewReader(types)
	printed, err := runs.CombinedOutput()
	if _, ended := errors.AsType[*exec.ExitError](err); err != nil && !ended {
		one.t.Fatal(err)
	}

	return string(printed), err
}

// fromNow is the day as the step is told it: a second.
func fromNow(now time.Time) []string { return []string{"@" + strconv.FormatInt(now.Unix(), 10)} }

// shutsThere runs the step on a folder with a file of before this second and one of after: what it
// leaves, what it does as root, and how it ends.
func shutsThere(
	t *testing.T,
	home, pkill string,
	since func(time.Time) []string,
) (left, done string, ends int) {
	t.Helper()

	log := home + "/log"
	trial.Fill(t, home, map[string]string{"sealed/before": ""})
	for tool, ending := range map[string]string{"chown": "exit 0", "pkill": pkill} {
		story := "#!/bin/sh\necho \"" + tool + " $*\" >>" + log + "\n" + ending + "\n"
		trial.Fill(t, home, map[string]string{"bin/" + tool: story})
		if err := os.Chmod(home+"/bin/"+tool, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(time.Until(time.Now().Truncate(time.Second).Add(time.Second)))
	words := append([]string{"-c", fmt.Sprintf(shut, "../.."+home), "sh"}, since(time.Now())...)
	trial.Fill(t, home, map[string]string{"sealed/since": ""})
	runs := exec.CommandContext(t.Context(), "sh", words...)
	runs.Env = []string{"PATH=" + home + "/bin:" + os.Getenv("PATH")}
	if said, err := runs.CombinedOutput(); runs.ProcessState == nil || len(said) > 0 {
		t.Fatalf("it says %s: %v", said, err)
	}
	files, err := filepath.Glob(home + "/sealed/*")
	if err != nil {
		t.Fatal(err)
	}
	for at, file := range files {
		files[at] = filepath.Base(file)
	}
	told, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}

	return strings.Join(files, " "), string(told), runs.ProcessState.ExitCode()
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
