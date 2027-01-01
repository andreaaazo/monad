// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,gocognit,goconst,gosec,maintidx,wrapcheck // Names and fixtures.
package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	alice   = "people/alice/person.nix"
	bob     = "people/bob/person.nix"
	hostLap = "hosts/lap/host.nix"
	secret  = "people/alice/wifi.sops.json"
	stick   = "devices/stick-1.json"
	ofStick = `{"opens":"age1pq1stick","version":1}`
	workers = `{"role":{"workstation":{}},"user":"alice"}`
	served  = `{"role":{"server":{}},"user":"alice"}`

	shown = "\nlap goes out of your folder, on every machine: a machine that writes the folder. " +
		"With it go:\n  devices/lap.json\n  hosts/lap\n"
	lapKey = "  the SSH key alice/lap. people/alice/person.nix is written again without it, and " +
		"without comments\n"
	yesNow = "Put it out? Type yes: "
	outNow = "\nlap is out.\n"
	where  = `"address":"192.0.2.1","identity":"` + vaderKey + `"`
	vader  = `[{` + where + `,"name":"vader","user":"alice","cloud":false}]`
	enters = "\nNow the servers that may still let it in: vader.\nthe round of " + vader + "\n"
	asked  = "Then each server that it may enter is updated, by your password there: vader\n"
	which  = " held:\n  alice/lap\n  alice/second\n  bob/lap\nType the one that it held, or " +
		"nothing for none: "
)

// departure is one put-out: a desk whose folder holds a PC, a stick, a server and two people.
type departure struct {
	*entry

	plan string
}

// ending is a person who stops the program in place of an answer.
type ending func()

// Read never ends: nobody types.
func (stop ending) Read([]byte) (int, error) {
	stop()
	select {}
}

// TestAPCGoesOutOnAYes is put-out as its owner types it, the way back that it prints, and the
// same word typed again.
//
//nolint:paralleltest // It sets PATH.
func TestAPCGoesOutOnAYes(t *testing.T) {
	one := departs(t, nil)
	printed, err := one.puts("lap", "yes\n")
	change := one.desk.Git("rev-parse", given)
	back := "git restore --source=" + change[:12] + "~1 --staged --worktree hosts/lap"
	want := shown + lapKey + strings.ReplaceAll(lapKey, "alice", "bob") + asked + yesNow + outNow +
		"To bring its machine back, type in " + one.desk.Folder + ": " + back + "\n" + enters
	if err != nil || printed != want {
		t.Fatalf("it says\n%s\nand not\n%s: %v", printed, want, err)
	}
	if files := one.desk.Git("diff", "--name-only", change+"~1", change); files != came+"\n"+
		hostLap+"\nhosts/lap/key.pub\n"+alice+"\n"+bob {
		t.Fatalf("with it goes\n%s", files)
	}
	if one.desk.Read(alice) != `{"git":{"author":"Al"},"sshKeys":{"second":"B"}}` ||
		one.desk.Read(bob) != `{"sshKeys":{}}` {
		t.Fatalf("alice is %s, and bob %s", one.desk.Read(alice), one.desk.Read(bob))
	}
	if units := one.told("systemctl "); units !=
		"systemctl start --no-block monad-folder.service\n" {
		t.Fatalf("systemd is told %s", units)
	}
	for _, asked := range []string{
		"nix-instantiate --eval --strict --json --option pure-eval true --expr " + workers + "\n",
		" --argstr lib /the/lib --argstr value {\"sshKeys\":{}}\n",
		"nix --extra-experimental-features nix-command flakes eval --read-only " +
			"--no-write-lock-file --no-eval-cache --json path:" + one.desk.Folder +
			"#lib.secrets.plan\n",
	} {
		if !strings.Contains(one.told(""), asked) {
			t.Errorf("Nix is not asked\n%s\nbut\n%s", asked, one.told(""))
		}
	}
	one.says("", "lap is out already.\n"+enters)

	one.desk.Git(strings.Fields(back)[1:]...)
	if one.desk.Read(hostLap) != workers {
		t.Fatal("the way back brings no machine back")
	}
}

// TestNobodyGoesOutWithoutAYes is each word that changes nothing.
//
//nolint:paralleltest // It sets PATH.
func TestNobodyGoesOutWithoutAYes(t *testing.T) {
	one := departs(t, map[string]string{
		alice: `{"sshKeys":{"lap":"A"}}`, bob: `{ }`, stick: ofStick,
	})
	all := "\n  desk: this machine\n  lap: a machine that writes the folder\n  stick-1: a stick " +
		"that opens its copies\n  vader: a server"
	before := one.desk.Git("rev-parse", given)
	if err := one.stops("stick-1"); !errors.Is(err, errStopped) {
		t.Errorf("stopped at a question it says %v", err)
	}
	for _, story := range []struct{ name, types, want string }{
		{"", "", "type the name of the one that goes, as in: sudo monad-folder put-out <name>. " +
			"Nothing is changed. Your folder has:" + all},
		{
			"la\x1b[2Jp", "",
			"your folder has no device la?[2Jp. Nothing is changed. It has:" + all,
		},
		{"desk", "", "this machine is desk itself: type it on another one. Nothing is changed"},
		{"lap", "", "without alice/lap nobody would enter vader, since alice has no other key. " +
			"Write another one under sshKeys in people/alice/person.nix, then type this again in " +
			"two minutes. Nothing is changed"},
		{"stick-1", "alice/none\n", "no key is named alice/none. Nothing is changed"},
		{"stick-1", "\ny\n", "nothing is changed"},
		{"stick-1", "\n", "nothing is changed"},
	} {
		_, err := one.puts(story.name, story.types)
		if err == nil || err.Error() != story.want {
			t.Errorf("wanted %q, it says %v", story.want, err)
		}
		if one.desk.Git("rev-parse", given) != before ||
			one.desk.Git("status", "--porcelain") != "" {
			t.Errorf("after %q the folder changed", story.want)
		}
	}
}

// TestAsksWhichKeyADeviceHeld is one that no key is named after, of each kind.
//
//nolint:paralleltest // It sets PATH.
func TestAsksWhichKeyADeviceHeld(t *testing.T) {
	for _, story := range []struct{ name, file, what, types, goes, then string }{
		{
			"stick-1", ofStick, "a stick that opens its copies", "alice/second",
			strings.ReplaceAll(lapKey, "/lap", "/second") + asked, enters,
		},
		{
			"vader", `{"address":"vader.example.org","version":1}`, "a server", "alice/second",
			"  hosts/vader\n" + strings.ReplaceAll(lapKey, "/lap", "/second"), "",
		},
		{
			"bed", `{"signs":"ssh-ed25519 A","version":2}`, "a machine that writes the folder",
			"", asked, enters,
		},
		{"torn", `{"signs":`, "a file that does not read", "", "", ""},
	} {
		one := departs(t, map[string]string{"devices/" + story.name + ".json": story.file})
		printed, err := one.puts(story.name, story.types+"\nyes\n")
		for _, want := range []string{
			"\nThe folder does not say which SSH key " + story.name + which + "\n" + story.name +
				" goes out of your folder, on every machine: " + story.what + ". With it go:\n  " +
				"devices/" + story.name + ".json\n" + story.goes + yesNow + "\n" + story.name +
				" is out. These take it by themselves as they meet this machine: lap.\n",
			story.then,
		} {
			if err != nil || !strings.Contains(printed, want) {
				t.Errorf("it says\n%s\nand not\n%s: %v", printed, want, err)
			}
		}
		if strings.Contains(printed, "the round of") != (story.then != "") {
			t.Errorf("of the servers it says\n%s", printed)
		}
		if one.desk.Read(bob) != `{"sshKeys": {"lap":"C"}}` {
			t.Errorf("a person who loses no key is written again: %s", one.desk.Read(bob))
		}
		left := one.desk.Git("ls-tree", "--name-only", given, "hosts/"+story.name,
			"devices/"+story.name+".json")
		if left != "" {
			t.Errorf("the others are still given %s", left)
		}
	}
}

// TestAKeyThatWasNotNamedIsAskedAgain is an owner who did not know which one it held.
//
//nolint:paralleltest // It sets PATH.
func TestAKeyThatWasNotNamedIsAskedAgain(t *testing.T) {
	one := departs(t, map[string]string{stick: ofStick})
	if _, err := one.puts("stick-1", "\nyes\n"); err != nil {
		t.Fatal(err)
	}
	const asks, out = "\nThe folder does not say which SSH key stick-1", "stick-1 is out already.\n"
	for _, story := range []struct{ types, want string }{
		{"\n", asks + which + out},
		{
			"alice/second\nyes\n", asks + which + "\nstick-1 goes out of your folder, on every " +
				"machine: its file is gone already. With it go:\n" +
				strings.ReplaceAll(lapKey, "/lap", "/second") + asked + yesNow +
				"\nstick-1 is out. These take it by themselves as they meet this machine: lap.\n" +
				enters,
		},
		{"", out + enters},
	} {
		printed, err := one.puts("stick-1", story.types)
		if err != nil || printed != story.want {
			t.Fatalf("it says\n%s\nand not\n%s: %v", printed, story.want, err)
		}
	}
}

// TestAStopAfterTheYesPutsItOutAllTheSame is one that comes as the folder changes: it says what
// is left.
//
//nolint:paralleltest // It sets PATH.
func TestAStopAfterTheYesPutsItOutAllTheSame(t *testing.T) {
	one := departs(t, nil)
	ctx, stop := context.WithCancel(t.Context())
	one.given.names = []string{"lap"}
	err := one.given.expels(ctx, yesThen(stop), io.Discard)
	if err == nil || err.Error() != "you stopped it: its key may still open secrets. Type "+
		"again: sudo monad-folder put-out lap\na server that is not updated may still let lap "+
		"in. Once it answers, type again: sudo monad-folder put-out lap" {
		t.Fatalf("it says %v", err)
	}
	if one.desk.Git("ls-tree", "--name-only", given, came) != "" {
		t.Fatal("lap is still in")
	}
	one.says("", "lap is out already.\n"+enters)
}

// TestTheOwnerSeesWhatADeviceGave is one that wrote all that the folder holds.
//
//nolint:paralleltest // It sets PATH.
func TestTheOwnerSeesWhatADeviceGave(t *testing.T) {
	one := departs(t, nil)
	err := one.given.holding(t.Context(), func(held *look.Look) error {
		folder := &state{Look: held, nix: one.given.nix(), of: given}
		found, err := folder.parts(t.Context(), "desk")
		if err == nil && !slices.Equal(found.Gave, []string{
			came, "devices/vader.json", "flake.nix", hostLap, "hosts/lap/key.pub",
			"hosts/vader/host.nix", alice, bob,
		}) {
			t.Errorf("desk gave %q", found.Gave)
		}

		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestSaysWhatTheDeviceWroteLast is what stays, and lets others in.
func TestSaysWhatTheDeviceWroteLast(t *testing.T) {
	t.Parallel()

	one := &exit{name: "lap", parting: &parting{
		Begun: true, Devices: map[string]string{"lap": device.Writes},
		Files: []string{came}, Gave: []string{"devices/evil.json", alice},
	}}
	want := "\nlap goes out of your folder, on every machine: a machine that writes the folder. " +
		"With it go:\n  devices/lap.json\nIt changed these too, which stay. If someone else may " +
		"have had it, look at them before you say yes: devices/evil.json, people/alice/person.nix\n"
	if said := one.shows(nil); said != want {
		t.Fatalf("it says\n%s\nand not\n%s", said, want)
	}
}

// TestADeviceThatWentByHandLeavesNothing is one whose file its owner took away, with git rm.
//
//nolint:paralleltest // It sets PATH.
func TestADeviceThatWentByHandLeavesNothing(t *testing.T) {
	one := departs(t, map[string]string{bob: `{ }`})
	one.desk.Git("rm", "-r", "--quiet", came, "hosts/lap")
	one.desk.Git("commit", "--quiet", "--message", "it is sold")
	for range 2 {
		if err := run(t.Context(), []string{one.given.file, "look"}); err != nil {
			t.Fatal(err)
		}
	}
	one.says("yes\n", "\nlap goes out of your folder, on every machine: its file is gone already. "+
		"With it go:\n"+lapKey+asked+yesNow+outNow+enters)
	one.says("", "lap is out already.\n"+enters)
}

// TestAMachineLeftBehindByHandGoes is one whose file alone its owner took away.
//
//nolint:paralleltest // It sets PATH.
func TestAMachineLeftBehindByHandGoes(t *testing.T) {
	one := departs(t, nil)
	one.desk.Git("rm", "--quiet", came)
	one.desk.Git("commit", "--quiet", "--message", "it is sold")
	for range 2 {
		if err := run(t.Context(), []string{one.given.file, "look"}); err != nil {
			t.Fatal(err)
		}
	}
	printed, err := one.puts("lap", "yes\n")
	if err != nil || !strings.Contains(printed, ": its file is gone already. With it go:\n"+
		"  hosts/lap\n"+lapKey) || one.desk.Git("ls-tree", "--name-only", given, hostLap) != "" {
		t.Fatalf("it says %s: %v", printed, err)
	}
}

// TestTheSecretsGetTheReadersThatStay is a PC that read some, then a word that stopped before
// their end.
//
//nolint:paralleltest // It sets PATH.
func TestTheSecretsGetTheReadersThatStay(t *testing.T) {
	const (
		closed = "{}"
		owned  = `"owner":{"file":"people/alice/owner.pub","key":"age1"}`
		opened = `{"` + secret + `":{"add":{},` + owned + `,"remove":["age1pq1lap"]},` +
			`"people/alice/new.sops.json":{"add":{"host desk":"age1"},` + owned + `,"remove":[]}}`
		values = "\nA key that is out still opens these secrets. Whoever has it keeps what it " +
			"could read, so once it is off write a new value for each:\n  " + secret +
			": home, work\n"
		place = "\nTo take it off, type where your copy of the key of people/alice/owner.pub is, " +
			"as /run/media/you/KEYS/owner.age, or nothing to do it later: "
	)

	one := departs(t, map[string]string{
		alice: `{ }`, bob: `{ }`,
		secret: `{"work":"ENC[1]","home":"ENC[2]","sops":{"mac":"ENC[3]"}}`,
	})
	later := "a key that is out still opens the secrets of people/alice/owner.pub. To take it " +
		"off, type in " + one.desk.Folder + ": nix run path:.#secrets -- sync <copy of the key>"
	one.reads(opened)
	printed, err := one.puts("lap", "yes\n")
	if err == nil || err.Error() != later || !strings.HasSuffix(printed, values+place+enters) {
		t.Fatalf("it says\n%s: %v", printed, err)
	}
	if one.told("nix run") != "" {
		t.Fatal("it runs the command with no key")
	}

	one.reads(opened, opened, closed)
	printed, err = one.puts("lap", "/keys/wrong.age\n")
	if err == nil || err.Error() != later ||
		printed != "lap is out already.\n"+values+place+enters {
		t.Fatalf("with a wrong key it says\n%s: %v", printed, err)
	}
	pty := "systemd-run --quiet --collect --wait --pty --service-type=exec --uid=alice " +
		"--working-directory=" + one.desk.Folder + " --setenv=PATH=/run/current-system/sw/bin "
	if ran := one.told("systemd-run --quiet --collect --wait --pty "); ran !=
		pty+"nix run path:.#secrets -- sync /keys/wrong.age\n"+
			pty+one.self+" "+one.given.file+" updates "+vader+"\n" {
		t.Fatalf("it runs %q", ran)
	}
	one.reads(opened, closed)
	one.says("/keys/owner.age\n", "lap is out already.\n"+values+place+"\nIt opens them no "+
		"more. Now write the new values, and update the machines that read them.\n"+enters)
	one.says("", "lap is out already.\n"+enters)

	one.reads(opened)
	if err = one.stops("lap"); err == nil || err.Error() != later+"\na server that is not updated "+
		"may still let lap in. Once it answers, type again: sudo monad-folder put-out lap" {
		t.Fatalf("stopped after the device is out it says %v", err)
	}
	if err = os.Remove(one.plan); err != nil {
		t.Fatal(err)
	}
	_, err = one.puts("lap", "")
	if err == nil || !strings.HasPrefix(err.Error(), "the folder does not say who reads its "+
		"secrets: cat: ") {
		t.Fatalf("with no plan it says %v", err)
	}
}

// TestAFolderWithNoHistoryLosesTheDevice is a new PC with the folder of one that is lost, as
// a stick gave it.
//
//nolint:paralleltest // It sets PATH.
func TestAFolderWithNoHistoryLosesTheDevice(t *testing.T) {
	one := departs(t, nil)
	err := errors.Join(os.RemoveAll(filepath.Join(one.desk.State, "history")),
		os.Remove(filepath.Join(one.desk.State, "looked.json")))
	if err != nil {
		t.Fatal(err)
	}
	one.says("yes\n", shown+lapKey+strings.ReplaceAll(lapKey, "alice", "bob")+
		"This folder has no history yet: only your stick still has them.\n"+yesNow+
		"\nlap is out. The history of the folder begins in some minutes.\n"+
		"\nIt may still enter vader, until you do \"Update a Server\" of README.md for each.\n")
	for range 2 {
		if err = run(t.Context(), []string{one.given.file, "look"}); err != nil {
			t.Fatal(err)
		}
	}
	if left := one.desk.Git("ls-tree", "-r", "--name-only", given, "devices", "hosts"); left !=
		"devices/desk.json\ndevices/vader.json\nhosts/desk/host.nix\nhosts/vader/host.nix" {
		t.Fatalf("the history begins with\n%s", left)
	}
	if one.desk.Read(alice) != `{"git":{"author":"Al"},"sshKeys":{"second":"B"}}` {
		t.Fatalf("alice is %s", one.desk.Read(alice))
	}
}

// TestAMachineWithNoFileOfItsOwnGoesToo is one installed before it could have any, which only
// its folder in hosts/ names.
//
//nolint:paralleltest // It sets PATH.
func TestAMachineWithNoFileOfItsOwnGoesToo(t *testing.T) {
	one := departs(t, map[string]string{"hosts/old/host.nix": workers, bob: `{ }`})
	printed, err := one.puts("old", "alice/second\nyes\n")
	if err != nil ||
		!strings.Contains(printed, "\nold goes out of your folder, on every machine: a "+
			"machine that never wrote the folder. With it go:\n  hosts/old\n"+
			strings.ReplaceAll(lapKey, "/lap", "/second")+asked+yesNow+"\nold is out.") {
		t.Fatalf("it says %s: %v", printed, err)
	}
	if printed, err = one.puts("old", ""); err != nil || printed != "old is out already.\n"+enters {
		t.Fatalf("typed again it says %s: %v", printed, err)
	}
}

// TestAServerThatIsLeftIsSaid is one that did not answer, as a PC goes, then once it does; and
// a stick, which no server ever let in.
//
//nolint:paralleltest // It sets PATH.
func TestAServerThatIsLeftIsSaid(t *testing.T) {
	one := departs(t, map[string]string{stick: ofStick})
	trial.Fill(t, filepath.Dir(one.plan), map[string]string{"plan.left": ""})
	printed, err := one.puts("lap", "yes\n")
	if err == nil || err.Error() != "a server that is not updated may still let lap in. Once it "+
		"answers, type again: sudo monad-folder put-out lap" ||
		!strings.HasSuffix(printed, enters) {
		t.Fatalf("it says %s, %v", printed, err)
	}
	if err = os.Remove(one.plan + ".left"); err != nil {
		t.Fatal(err)
	}
	one.says("", "lap is out already.\n"+enters)
	if printed, err = one.puts("stick-1", "\nyes\n"); err != nil ||
		strings.Contains(printed, "vader") {
		t.Fatalf("for a stick it says %s, %v", printed, err)
	}
}

// TestSaysWhatComesNext is a folder with other devices: the ones that write it hear of it, and
// one with no history still waits for them.
func TestSaysWhatComesNext(t *testing.T) {
	t.Parallel()

	for want, begun := range map[string]bool{
		"\nlap is out. These take it by themselves as they meet this machine: bed, sofa.\n": true,
		"\nlap is out of this folder, which still waits for the first visit of bed, sofa. Type " +
			"this there too, or put that one out here if it is gone as well.\n": false,
	} {
		one := &exit{
			name: "lap",
			parting: &parting{Begun: begun, Host: "desk", Devices: map[string]string{
				"bed":     device.Writes,
				"desk":    device.Writes,
				"lap":     device.Writes,
				"sofa":    device.Writes,
				"stick-1": "a stick",
				"vader":   "a server",
			}},
		}
		if said := one.then(); said != want {
			t.Errorf("it says\n%s\nand not\n%s", said, want)
		}
	}
}

// TestPutOutWantsRootAndOneName is the command without sudo, and with two names.
func TestPutOutWantsRootAndOneName(t *testing.T) {
	t.Parallel()

	if os.Geteuid() == 0 {
		t.Skip("this is root")
	}
	file := write(t, &settings{})
	for _, words := range [][]string{{file, "put-out"}, {file, "put-out", "lap"}} {
		if err := run(t.Context(), words); err == nil || err.Error() !=
			"it needs root: type sudo monad-folder put-out <name>" {
			t.Errorf("%v: %v", words, err)
		}
	}
	for _, words := range [][]string{{file, "put-out", "lap", "bed"}, {file, "let-in", "lap"}} {
		if err := run(t.Context(), words); !errors.Is(err, errUsage) {
			t.Errorf("%v: %v", words, err)
		}
	}
}

// departs is that desk. The data are in JSON, which its Nix gives back as it is.
func departs(t *testing.T, files map[string]string) *departure {
	t.Helper()

	one := begins(t)
	folder := t.TempDir()
	leaves := &departure{entry: one, plan: filepath.Join(folder, "plan")}
	for name, story := range map[string]string{
		"systemd-run": "all=$*\n" +
			"case $all in *' updates '*) echo \"the round of ${all##* updates }\"; " +
			"[ ! -e " + leaves.plan + ".left ] || exit 1; exit ;; esac\n" +
			"while [ \"${1#--}\" != \"$1\" ]; do shift; done\nexec \"$@\"",
		"nix-instantiate": "for last; do :; done\nprintf '%s' \"$last\"",
		nix: "case \"$*\" in *attrNames*) echo '[\"desk\"]' ;; *lib.secrets.plan) cat " +
			leaves.plan + " ;; run*) mv " + leaves.plan + ".next " + leaves.plan +
			" ;; *) echo " + one.given.Kept + " ;; esac",
	} {
		stand := trial.Stand(t, name, "../../internal/trial/testdata/stand",
			"echo \"${0##*/} $*\" >>"+one.log+"\n"+story+"\n")
		t.Setenv("PATH", filepath.Dir(stand)+":"+os.Getenv("PATH"))
	}
	leaves.reads("{}")
	one.given.Lib = "/the/lib"
	one.given.file = write(t, one.given)
	file, err := one.lap("lap").Content()
	if err != nil {
		t.Fatal(err)
	}
	for file, content := range map[string]string{
		alice: `{"git":{"author":"Al"},"sshKeys":{"lap":"A","second":"B"}}`,
		bob:   `{"sshKeys": {"lap":"C"}}`, came: string(file), hostLap: workers,
		"hosts/lap/key.pub": "age1pq1lap\n", "hosts/desk/host.nix": workers,
		"hosts/vader/host.nix": served, "devices/vader.json": "{" + where + `,"version":1}`,
	} {
		one.desk.Write(file, content)
	}
	for file, content := range files {
		one.desk.Write(file, content)
	}
	one.desk.Git("add", "--force", "--all")
	one.desk.Git("commit", "--quiet", "--message", "all that I have")
	for range 2 {
		if err = run(t.Context(), []string{one.given.file, "look"}); err != nil {
			t.Fatal(err)
		}
	}

	return leaves
}

// puts is put-out with what a person types.
func (one *departure) puts(name, words string) (string, error) {
	one.t.Helper()

	if err := os.WriteFile(one.log, nil, files); err != nil {
		one.t.Fatal(err)
	}
	var printed bytes.Buffer
	one.given.names = nil
	if name != "" {
		one.given.names = []string{name}
	}
	err := one.given.expels(one.t.Context(), bufio.NewReader(strings.NewReader(words)), &printed)

	return printed.String(), err
}

// reads is who has to read the secrets, now and after each run of their command.
func (one *departure) reads(plans ...string) {
	one.t.Helper()

	for place, plan := range plans {
		err := os.WriteFile(one.plan+strings.Repeat(".next", place), []byte(plan), files)
		if err != nil {
			one.t.Fatal(err)
		}
	}
}

// says wants the put-out of the PC to print these words, and to end well.
func (one *departure) says(types, want string) {
	one.t.Helper()

	printed, err := one.puts("lap", types)
	if err != nil || printed != want {
		one.t.Fatalf("it says\n%s\nand not\n%s: %v", printed, want, err)
	}
}

// stops is put-out until its first question, where the owner stops it.
func (one *departure) stops(name string) error {
	ctx, stop := context.WithCancel(one.t.Context())
	defer stop()

	one.given.names = nil
	if name != "" {
		one.given.names = []string{name}
	}

	return one.given.expels(ctx, ending(stop), io.Discard)
}
