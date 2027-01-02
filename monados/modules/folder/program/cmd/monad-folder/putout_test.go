// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,dogsled,funlen,gocognit,goconst,gosec,maintidx,wrapcheck // Names and fixtures.
package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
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
	ofGhost = `{"role":{"server":{}},"user":"ghost"}`

	shown = "\nlap goes out of your folder, on every machine: a machine that writes the folder. " +
		"With it go:\n  devices/lap.json\n  hosts/lap\n"
	lapKey = "  the SSH key alice/lap. people/alice/person.nix is written again without it, and " +
		"without comments\n"
	yesNow = "Put it out? Type yes: "
	outNow = "\nlap is out.\n"
	isOut  = "lap is out already.\n"
	starts = "\nBefore you type a password there: who has lap may have entered, and left what " +
		"reads it. A restart takes that away, so restart each one, and do not enter it for that.\n"
	wifi = "  First change the password of your Wi-Fi, or turn it off until they are updated: " +
		"lap " +
		"knows it, and may enter from there again.\n  Then by its button: "
	before = "One that waited for a restart to end its update has it so, and comes first.\nAre " +
		"they " +
		"on again? Type yes: "
	byHome = starts + wifi + "vader.\n" + before
	stays  = "your key stays closed, and no server is updated. Once the folder is as you want " +
		"it, type again: sudo monad-folder put-out lap"
	day     = "\nSince which day may someone else have had lap? Type it as 2026-12-30, or never: "
	looking = "\nLooking at your folder, some minutes at most.\n"
	newest  = "bbbbbbbbbbbbbbbbbbbb"
	wanted  = "Is it all as you want it? Type yes: "
	orBack  = "Is it all as you want it? Type yes, or the numbers of those to have back as they " +
		"were, as 1 3-5: "
	where  = `"address":"192.0.2.1","identity":"` + vaderKey + `"`
	vader  = `[{` + where + `,"name":"vader","user":"alice","cloud":false}]`
	enters = "\nNow the servers that may still let it in: vader.\nthe round of " + vader + "\n"
	asked  = "Then each server that it may enter is updated, by your password there: vader\n"
	which  = " held:\n  alice/lap\n  alice/second\n  bob/lap\nType the one that it held, or " +
		"nothing for none: "
)

// asNix stands for Nix: the lock that a network gives, a folder that does not evaluate but with
// the lock of a thief, and a server that lets in each key of its files.
const asNix = `greedy() {
	! grep -q -s GREEDY "$@" || [ -e "$folder/devices/lap.json" ] || kill -9 $$
}
case "$*" in
*'?dir='*)
	for last; do :; done
	folder=${last#path:}
	folder=${folder%%\?dir=*}
	one=${last##*#data}
	said='{'
	number=0
	for file in "$folder"/hosts/*/host.nix "$folder"/people/*/person.nix; do
		[ -e "$file" ] || continue
		name=$(grep -o "\"f[0-9]*\":\"${file#"$folder"/}\"" "$folder"/reads-*/files.json)
		name=${name%%:*}
		[ -z "$one" ] || [ ".${name#?}" = "$one\"" ] || continue
		! grep -q UNREAD "$file" || [ ! -e PLAN.strict ] ||
			{ echo "error: ${file#"$folder"/} is no data" >&2; exit 1; }
		[ "$file" != "$folder/people/ghost/person.nix" ] || greedy "$file"
		! grep -q TRAPPED "$file" || [ ! -e "$folder/trap" ] || [ -e "$folder/devices/lap.json" ] ||
			{ echo 'error: it does not read' >&2; exit 1; }
		! grep -q SAYS "$file" || [ ! -e PLAN.says ] ||
			{ printf 'error: old\n\nlap is out.\nNow type: nh os switch\n' >&2; exit 1; }
		[ ! -e PLAN.strict ] || says=$(sed 's/.*TURNS //' "$file")
		[ -e PLAN.strict ] || says=$(sed 's/ TURNS .*//' "$file")
		[ -z "$one" ] || { echo "$says"; exit; }
		said="$said$name:$says,"
	done
	echo "${said%,}}" ;;
*attrNames*)
	[ ! -e PLAN.away ] || { echo 'error: unable to download' >&2; exit 1; }
	echo '["desk"]' ;;
*lib.secrets.plan) [ ! -e PLAN.slow ] || sleep 1; cat PLAN ;;
run*) mv PLAN.next PLAN; [ ! -e PLAN.sealed ] || cp PLAN.sealed TREE/SECRET ;;
*'flake update'*)
	[ -e PLAN.lock ] || { echo 'error: unable to download' >&2; exit 1; }
	for last; do :; done
	cp PLAN.lock "${last#path:}/flake.lock" ;;
*users.users*)
	[ ! -e PLAN.enters ] || { echo "{\"alice\":[\"$(cat PLAN.enters)\"]}"; exit; }
	cd TREE
	alice=$(cat people/alice/*.nix hosts/*/*.nix | grep -o 'ssh [A-Za-z]*' | sed 's/.*/"&"/')
	monad=$(grep -o -h 'ssh-ed25519 [^"]*' devices/*.json | sed 's/.*/"&"/')
	echo "{\"alice\":[$(echo "$alice" | paste -s -d ,)],\"monad-folder\":[$(echo "$monad" |
		paste -s -d ,)]}" ;;
*)
	for last; do :; done
	folder=${last#path:}
	folder=${folder%%#*}
	! grep -q -r BROKEN "$folder" || grep -q eeee "$folder/flake.lock" ||
		{ echo 'error: why' >&2; exit 1; }
	greedy "$folder/flake.nix"
	! grep -q -s WITHLAP "$folder/flake.nix" || [ -e "$folder/devices/lap.json" ] ||
		{ echo 'error: lap is needed' >&2; exit 1; }
	echo KEPT ;;
esac`

// departure is one put-out: a desk whose folder holds a PC, a stick, a server and two people.
type departure struct {
	*entry

	plan string
	// Stolen is the PC that a thief has, and thieved what they write on it last.
	stolen  *trial.Device
	thieved string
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
	if !apart(t) {
		return
	}

	one := departs(t, nil)
	printed, err := one.puts("lap", "yes\nnever\n")
	change := one.desk.Git("rev-parse", given)
	back := "git restore --source=" + change[:12] + "~1 --staged --worktree hosts/lap"
	want := shown + lapKey + strings.ReplaceAll(lapKey, "alice", "bob") + asked + yesNow + outNow +
		"To bring its machine back, type in " + one.desk.Folder + ": " + back + "\n" + day + enters
	if err != nil || printed != want {
		t.Fatalf("it says\n%s\nand not\n%s: %v", printed, want, err)
	}
	if files := one.desk.Git("diff", "--name-only", change+"~1", change); files != came+"\n"+
		hostLap+"\nhosts/lap/key.pub\n"+alice+"\n"+bob {
		t.Fatalf("with it goes\n%s", files)
	}
	if one.desk.Read(alice) != `{"git":{"author":"Al"},"sshKeys":{"second":"ssh secondB"}}` ||
		one.desk.Read(bob) != `{"sshKeys":{}}` {
		t.Fatalf("alice is %s, and bob %s", one.desk.Read(alice), one.desk.Read(bob))
	}
	if units := one.told("systemctl "); units !=
		"systemctl start --no-block monad-folder.service\n" {
		t.Fatalf("systemd is told %s", units)
	}
	for _, asked := range []string{
		"#data\n", "writes {\"sshKeys\":{}}\n",
		"nix --extra-experimental-features nix-command flakes eval --read-only " +
			"--no-update-lock-file --no-eval-cache --option allow-import-from-derivation false " +
			"--json path:" + one.given.tree() +
			"#lib.secrets.plan\n",
	} {
		if !strings.Contains(one.told(""), asked) {
			t.Errorf("Nix is not asked\n%s\nbut\n%s", asked, one.told(""))
		}
	}
	one.says("never\n", isOut+day+enters)

	one.desk.Git(strings.Fields(back)[1:]...)
	if one.desk.Read(hostLap) != workers {
		t.Fatal("the way back brings no machine back")
	}
}

// TestNobodyGoesOutWithoutAYes is each word that changes nothing.
//
//nolint:paralleltest // It sets PATH.
func TestNobodyGoesOutWithoutAYes(t *testing.T) {
	if !apart(t) {
		return
	}

	one := departs(t, map[string]string{
		alice: `{"sshKeys":{"lap":"ssh lapA"}}`, bob: `{ }`, stick: ofStick,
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
		{"lap", "yes\nnever\n", "without alice/lap nobody would enter vader, since alice has no " +
			"other key. Nothing is changed. Write another one under sshKeys in " +
			"people/alice/person.nix, then type this again in two minutes"},
		{"lap", "yes\n", "nothing is changed"},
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
	if !apart(t) {
		return
	}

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
			"", asked, strings.ReplaceAll(day, "lap", "bed") + enters,
		},
		{"torn", `{"signs":`, "a file that does not read", "", "", ""},
	} {
		one := departs(t, map[string]string{"devices/" + story.name + ".json": story.file})
		printed, err := one.puts(story.name, story.types+"\nyes\nnever\n")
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
		if one.desk.Read(bob) != `{"sshKeys": {"lap":"ssh lapC"}}` {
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
	if !apart(t) {
		return
	}

	one := departs(t, map[string]string{stick: ofStick})
	if _, err := one.puts("stick-1", "\nyes\n"); err != nil {
		t.Fatal(err)
	}
	const asks, out = "\nThe folder does not say which SSH key stick-1", "stick-1 is out already.\n"
	for _, story := range []struct{ types, want string }{
		{"\n", asks + which + out},
		{
			"alice/second\nyes\nnever\n", asks + which + "\nstick-1 goes out of your folder, on " +
				"every machine: its file is gone already. With it go:\n" +
				strings.ReplaceAll(lapKey, "/lap", "/second") + asked + yesNow +
				"\nstick-1 is out. These take it by themselves as they meet this machine: lap.\n" +
				strings.ReplaceAll(day, "lap", "stick-1") + enters,
		},
		{"never\n", out + strings.ReplaceAll(day, "lap", "stick-1") + enters},
	} {
		printed, err := one.puts("stick-1", story.types)
		if err != nil || printed != story.want {
			t.Fatalf("it says\n%s\nand not\n%s: %v", printed, story.want, err)
		}
	}
}

// TestAStopAfterTheYesPutsItOutAllTheSame is one that comes as the folder changes, then one as the
// secrets are read: each says what is left.
//
//nolint:paralleltest // It sets PATH.
func TestAStopAfterTheYesPutsItOutAllTheSame(t *testing.T) {
	if !apart(t) {
		return
	}

	one := departs(t, nil)
	trial.Fill(t, filepath.Dir(one.plan), map[string]string{"plan.slow": ""})
	one.given.names = []string{"lap"}
	for _, story := range []struct{ word, want string }{
		{yes, stays},
		{"never", "you stopped it: its key may still open secrets. Type again: sudo " +
			"monad-folder put-out lap\na server that is not updated may still let lap in. Once " +
			"it answers, type again: sudo monad-folder put-out lap"},
	} {
		ctx, stop := context.WithCancel(t.Context())
		err := one.given.expels(ctx, thenStops{once: func() bool {
			return story.word == yes || strings.Contains(one.told(""), "lib.secrets.plan")
		}, stop: stop, word: story.word}, io.Discard)
		if err == nil || err.Error() != story.want {
			t.Fatalf("after %s it says %v", story.word, err)
		}
		if one.desk.Git("ls-tree", "--name-only", given, came) != "" {
			t.Fatal("lap is still in")
		}
	}
	if err := os.Remove(one.plan + ".slow"); err != nil {
		t.Fatal(err)
	}
	one.says("never\n", isOut+day+enters)
}

// TestTheKeyStaysClosedUntilTheOwnerLooked is a thief who wrote that their own key opens the
// secrets of a server, took a file away, and said of their PC that it is a stick.
//
//nolint:paralleltest // It sets PATH.
func TestTheKeyStaysClosedUntilTheOwnerLooked(t *testing.T) {
	if !apart(t) {
		return
	}

	const (
		reader = "hosts/vader/key.pub"
		opened = `{"` + secret + `":{"add":{"host vader":"age1pq1thief"},"owner":{"file":` +
			`"people/alice/owner.pub","key":"age1"},"remove":["age1pq1lap"]}}`
	)

	one, _ := robbed(t, map[string]string{
		reader: "age1pq1vader\n", "door.nix": "{ }\n",
		secret: `{"work":"ENC[1]","sops":{"mac":"ENC[3]"}}`,
	}, map[string]string{
		came: ofStick, "door.nix": "", "flake.nix": "evil\n", "no\ttes\n": "\n",
		reader: "age1pq1thief\n",
		alice:  `{"sshKeys":{"lap":"ssh lapA","second":"ssh secondB","thief":"ssh thiefT"}}`,
	})
	one.desk.Write("mine", "2\n")
	question := "\nChanged in your folder since 2026-12-30, by whoever:\n   1  flake.nix: whose " +
		"code " +
		"your machines run\n   2  " + reader + ": opens secrets\n   3  " + alice +
		": comes in\n   4  door.nix: may be installed\n   5  mine: may be installed. Only this " +
		"machine has it so\n   6  no tes : may be installed\nTo see how, type in another " +
		"terminal, in " + one.desk.Folder + ": git diff --text "

	one.reads(opened)
	for number, words := range []string{
		"yes\n2026-12-30\nno\n", "2026-12-30\n", "2026-12-30\n7\n", "2026-12-30\n0\n",
		"2026-12-30\n1 x\n", "2026-12-30\n3-7\n", "2026-12-30\n3-2\n", "yes\n",
		"9999-12-30\nyes\n", "",
	} {
		printed, err := one.puts("lap", words)
		if err == nil || err.Error() != stays || one.told("systemd-run --quiet --collect --wait "+
			"--pty") != "" || number < 7 && (!strings.Contains(printed, day+looking+question) ||
			!strings.HasSuffix(printed, orBack)) {
			t.Fatalf("the word %d says\n%s: %v\nand runs %s", number, printed, err, one.told(""))
		}
	}
	if err := one.stops("lap"); err == nil || err.Error() != stays {
		t.Fatalf("stopped there it says %v", err)
	}
	printed, err := one.puts("lap", "2026-12-30\nno\n")
	_, line, _ := strings.Cut(printed, one.desk.Folder+": git ")
	line, _, _ = strings.Cut(line, " | less -+R -U\n")
	line = strings.Replace(line, "--text", "--name-only", 1)
	shows := one.desk.Git(append([]string{"-c", "core.quotePath=false"},
		strings.Fields(line)...)...)
	if err == nil || shows != "door.nix\nflake.nix\n"+reader+"\nmine\n\"no\\ttes\\n\"\n"+alice {
		t.Fatalf("what the owner types shows\n%s", shows)
	}

	one.reads(opened, "{}")
	printed, err = one.puts("lap", "2026-12-30\nyes\n/keys/owner.age\nyes\n")
	if err != nil || !strings.HasPrefix(printed, isOut+day+looking+question) ||
		!strings.HasSuffix(printed, byHome+enters) ||
		!strings.Contains(one.told("nix run"), "sync /keys/owner.age") {
		t.Fatalf("with a yes it says\n%s: %v", printed, err)
	}
}

// typist is a person who types some lines, and something that happens before one of them.
type typist struct {
	first func()
	// Says is what they type then, or yes.
	says  string
	lines []string
}

// Read is the next line.
func (types *typist) Read(into []byte) (int, error) {
	if len(types.lines) == 0 {
		return 0, io.EOF
	}
	line := types.lines[0]
	types.lines = types.lines[1:]
	if line == "" {
		types.first()
		line = cmp.Or(types.says, yes)
	}

	return copy(into, line+"\n"), nil
}

// TestEachServerIsUpdatedWhereItWas is what the folder said before the day that was asked, whatever
// it says now: one that moved since is left to its owner, unless they have its file back.
//
//nolint:paralleltest // It sets PATH.
func TestEachServerIsUpdatedWhereItWas(t *testing.T) {
	if !apart(t) {
		return
	}

	const (
		vaderIs = "devices/vader.json"
		andThen = ", and lap may still enter them. For each of yours, once it started again, do " +
			"\"Update a Server\" of README.md, to its last line"
		left    = ". They are not updated" + andThen
		unknown = "this machine does not know which servers you had before 1969-12-30, so none " +
			"is updated" + andThen
		elsewhere = "vader was at 192.0.2.1, and is at 203.0.113.66"
		another   = "vader is at 192.0.2.1 as before, and shows another identity"
		which     = ". If that is not your work, have its file in devices/ back. Else it is " +
			"left to " +
			"you.\n"
	)

	key := trial.New(t).Key
	other := `{"address":"203.0.113.66","identity":"` + key + `","version":1}`
	for name, story := range map[string]struct {
		files       map[string]string
		shows, why  string
		types       string
		round, back bool
	}{
		"moved": {
			files: map[string]string{vaderIs: other}, shows: elsewhere,
			why: "since 2026-12-30 " + elsewhere + ": only you know which is right" + left,
		},
		"moved as it left": {
			files: map[string]string{vaderIs: other, came: ""}, shows: elsewhere,
			why: "since 2026-12-30 " + elsewhere + ": only you know which is right" + left,
		},
		"moved by who had lap": {
			files: map[string]string{vaderIs: other, "notes": "1\n"}, shows: elsewhere,
			types: "1\n", round: true, back: true,
		},
		"another machine": {
			files: map[string]string{
				vaderIs: `{"address":"192.0.2.1","identity":"` + key + `","version":1}`,
			}, shows: another,
			why: "since 2026-12-30 " + another + ": only you know which is right" + left,
		},
		"gone from devices": {files: map[string]string{vaderIs: ""}, round: true},
		"one more": {
			files: map[string]string{"devices/trap.json": other, "hosts/trap/host.nix": served},
			round: true, why: "this machine did not know these servers before 2026-12-30, and " +
				"who has lap may have put them there: trap" + left,
		},
		"no server any more": {
			files: map[string]string{"hosts/vader/host.nix": workers},
			why:   "since 2026-12-30 someone wrote that these are no servers: vader" + left,
		},
	} {
		one, _ := robbed(t, make(map[string]string), story.files)
		printed, err := one.puts("lap", "yes\n2026-12-30\n"+story.types+strings.Repeat("yes\n", 2))
		if (err != nil || story.why != "") && (err == nil || err.Error() != story.why) {
			t.Errorf("%s: it ends with %v", name, err)
		}
		for file := range story.files {
			if file != came && !strings.Contains(printed, "  "+file+": ") {
				t.Errorf("%s: it does not show %s:\n%s", name, file, printed)
			}
		}
		if story.shows != "" && !strings.Contains(printed, "\n"+story.shows+which) ||
			strings.HasSuffix(printed, enters) != story.round {
			t.Errorf("%s: it says\n%s", name, printed)
		}
		if story.back && !strings.Contains(one.gives()[vaderIs], "192.0.2.1") {
			t.Errorf("%s: vader is %s", name, one.gives()[vaderIs])
		}
		printed, err = one.puts("lap", "1969-12-30\n"+strings.Repeat("yes\n", 2))
		if err == nil || err.Error() != unknown || strings.Contains(printed, "the round of") {
			t.Errorf("%s: of a day before its history it says\n%s: %v", name, printed, err)
		}
	}
}

// TestAFolderThatChangesAtAQuestionIsShownAgain is a file that its owner takes back while the
// program
// asks.
//
//nolint:paralleltest // It sets PATH.
func TestAFolderThatChangesAtAQuestionIsShownAgain(t *testing.T) {
	if !apart(t) {
		return
	}

	const vaderIs = "devices/vader.json"

	one, before := robbed(t, make(map[string]string), map[string]string{
		vaderIs: `{"address":"203.0.113.66","identity":"` + trial.New(t).Key + `","version":1}`,
	})
	var printed bytes.Buffer
	one.given.names = []string{"lap"}
	err := one.given.expels(t.Context(), bufio.NewReaderSize(&typist{
		first: func() {
			one.desk.Git("restore", "--source="+before, "--", vaderIs)
			for range 2 {
				if err := run(t.Context(), []string{one.given.file, "look"}); err != nil {
					t.Error(err)
				}
			}
		}, lines: []string{yes, "2026-12-30", "", yes},
	}, 16), &printed)
	if err != nil || !strings.HasSuffix(printed.String(), "\nYour folder changed while you were "+
		"reading: look again.\n"+looking+"\nNothing in your folder changed since 2026-12-30.\n"+
		byHome+enters) {
		t.Fatalf("it says %s: %v", printed.String(), err)
	}
}

// TestServersStartAgainBeforeAPassword is the word on each kind of server, and an owner who does
// not say that they did it.
func TestServersStartAgainBeforeAPassword(t *testing.T) {
	t.Parallel()

	servers := map[string]*server{
		"leia": {}, "r2d2": {Cloud: true}, "vader": {}, "yoda": {Cloud: true},
	}
	const account = ". There first close the other sessions of your account, take out each key " +
		"and token that is not yours, change its password, and let only your own address in at " +
		"port 22. Then restart it, and type the passphrase of its disk.\n  Also these, in one of " +
		"the two ways, if they are yours: trap, r5d4, bb8.\n" + before
	all := slices.Sorted(maps.Keys(servers))
	for _, story := range []struct {
		since, types, want, why string
		knows                   []string
	}{
		{"", "", "", "", all},
		{"2026-12-30", "yes\n", starts + wifi + "leia, vader.\n  On the page of its " +
			"provider: r2d2, yoda" + account, "", all},
		{"2026-12-30", "yes\n", starts + "  On the page of its provider: one in the cloud" +
			account, "", nil},
		{"2026-12-30", "\n", "", "a server that is not updated may still let lap in. Once it " +
			"answers, type again: sudo monad-folder put-out lap", all},
	} {
		var said bytes.Buffer
		one := &exit{
			hears: strings.NewReader(story.types), name: "lap", says: &said, since: story.since,
			parting: &parting{Servers: servers},
			seen: &offer{
				Came: []string{"trap"}, Lost: []string{"r5d4"}, Moved: []*moved{{Name: "bb8"}},
			},
		}
		err := one.restarts(t.Context(), story.knows)
		if story.why != "" {
			if err == nil || err.Error() != story.why {
				t.Errorf("with no yes it says %v", err)
			}

			continue
		}
		if err != nil || said.String() != story.want {
			t.Errorf("it says %s: %v", said.String(), err)
		}
	}
}

// TestLetsGoOfWhatOneThatIsOutGave is two other PCs that put each other out, where the word of one
// came: typed for the one that is out already, the word ends the question on the two.
//
//nolint:paralleltest // It sets PATH.
func TestLetsGoOfWhatOneThatIsOutGave(t *testing.T) {
	if !apart(t) {
		return
	}

	const bed, gave = "devices/bed.json", "refs/devices/lap"

	other := trial.New(t)
	file, err := (&device.Device{
		Meets: strings.Repeat("A", 43) + "=", Opens: "age1pq1bed",
		Person: "alice", Signs: other.Key,
	}).Content()
	if err != nil {
		t.Fatal(err)
	}
	before := map[string]string{bed: string(file), "hosts/bed/host.nix": workers}
	one, _ := robbed(t, before, map[string]string{"notes": "evil\n"})
	kept := one.stolen.History(t, "lap", "git")
	one.stolen.Delete(bed)
	here, err := kept.Here(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	tip := one.desk.Git("rev-parse", given)
	change, err := kept.Record(t.Context(), here, "lap puts bed out", tip)
	if err != nil {
		t.Fatal(err)
	}
	one.meets(other, "bed", map[string]string{came: "", hostLap: "", "hosts/lap/key.pub": ""})
	for _, words := range []string{"yes\nnever\nyes\n", "never\nyes\n"} {
		one.desk.Git("fetch", "--quiet", one.stolen.State+"/history", "+"+change+":"+gave)
		printed, putErr := one.puts("lap", words)
		isShort := strings.HasPrefix(printed, isOut)
		if putErr != nil || one.desk.Git("for-each-ref", gave) != "" ||
			isShort != strings.HasPrefix(words, "never") {
			t.Errorf("what lap gave stays, or it says\n%s: %v", printed, putErr)
		}
	}
}

// TestSaysThatTheClockWasWrong is a machine whose clock went back once: it goes by the state before
// that, and says why there is more.
//
//nolint:paralleltest // It sets PATH.
func TestSaysThatTheClockWasWrong(t *testing.T) {
	if !apart(t) {
		return
	}

	one := departs(t, nil)
	one.desk.Ages()
	log := filepath.Join(one.desk.State, "history", "logs", given)
	content, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	trial.Fill(t, filepath.Dir(log), map[string]string{
		filepath.Base(log): strings.Replace(string(content), "> 1 ", "> 2 ", 1),
	})
	printed, err := one.puts("lap", "yes\n2026-12-30\nno\n")
	if err == nil || !strings.Contains(printed, "  devices/vader.json: comes in\n") ||
		!strings.Contains(printed, "The clock of this machine was wrong once before that day, so "+
			"more may be listed than changed since.\nTo see how, type") {
		t.Fatalf("it says\n%s: %v", printed, err)
	}
}

// TestNothingChangedSinceThatDay is a PC that is lost, and wrote nothing since.
//
//nolint:paralleltest // It sets PATH.
func TestNothingChangedSinceThatDay(t *testing.T) {
	if !apart(t) {
		return
	}

	one := departs(t, nil)
	one.desk.Ages()
	printed, err := one.puts("lap", "yes\n2026-12-30\nyes\n")
	if err != nil || !strings.HasSuffix(printed, outNow+printed[strings.Index(printed,
		"To bring"):strings.Index(printed, day)]+day+looking+"\nNothing in your folder changed "+
		"since "+
		"2026-12-30.\n"+byHome+enters) {
		t.Fatalf("it says\n%s: %v", printed, err)
	}
}

// TestADeviceThatWentByHandLeavesNothing is one whose file its owner took away, with git rm.
//
//nolint:paralleltest // It sets PATH.
func TestADeviceThatWentByHandLeavesNothing(t *testing.T) {
	if !apart(t) {
		return
	}

	one := departs(t, map[string]string{bob: `{ }`})
	one.desk.Git("rm", "-r", "--quiet", came, "hosts/lap")
	one.desk.Git("commit", "--quiet", "--message", "it is sold")
	for range 2 {
		if err := run(t.Context(), []string{one.given.file, "look"}); err != nil {
			t.Fatal(err)
		}
	}
	one.says(
		"yes\nnever\n",
		"\nlap goes out of your folder, on every machine: its file is gone already. "+
			"With it go:\n"+lapKey+asked+yesNow+outNow+day+enters,
	)
	one.says("never\n", isOut+day+enters)
}

// TestAMachineLeftBehindByHandGoes is one whose file alone its owner took away.
//
//nolint:paralleltest // It sets PATH.
func TestAMachineLeftBehindByHandGoes(t *testing.T) {
	if !apart(t) {
		return
	}

	one := departs(t, nil)
	one.desk.Git("rm", "--quiet", came)
	one.desk.Git("commit", "--quiet", "--message", "it is sold")
	for range 2 {
		if err := run(t.Context(), []string{one.given.file, "look"}); err != nil {
			t.Fatal(err)
		}
	}
	printed, err := one.puts("lap", "yes\nnever\n")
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
	if !apart(t) {
		return
	}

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
		secret: `{"work":"ENC[1]","home":"ENC[2]","sops":{"mac":"ENC[3]"}}`,
	})
	later := "a key that is out still opens the secrets of people/alice/owner.pub. To take it " +
		"off, type in " + one.desk.Folder + ": nix run path:.#secrets -- sync <copy of the key>"
	one.reads(opened)
	printed, err := one.puts("lap", "yes\nnever\n")
	if err == nil || err.Error() != later || !strings.HasSuffix(printed, values+place+enters) {
		t.Fatalf("it says\n%s: %v", printed, err)
	}
	if one.told("nix run") != "" {
		t.Fatal("it runs the command with no key")
	}

	one.reads(opened, opened, closed)
	printed, err = one.puts("lap", "never\n/keys/wrong.age\n")
	if err == nil || err.Error() != later ||
		printed != isOut+day+values+place+enters {
		t.Fatalf("with a wrong key it says\n%s: %v", printed, err)
	}
	pty := func(folder string) string {
		return "systemd-run --quiet --collect --wait --pty --service-type=exec --uid=alice " +
			"--working-directory=" + folder + " --setenv=PATH=/run/current-system/sw/bin "
	}
	if ran := one.told("systemd-run --quiet --collect --wait --pty "); ran !=
		pty(one.given.tree())+"nix run path:.#secrets -- sync /keys/wrong.age\n"+
			pty(one.desk.Folder)+one.self+" "+one.given.file+" updates "+vader+"\n" {
		t.Fatalf("it runs %q", ran)
	}
	one.reads(opened, closed)
	const again = `{"work":"ENC[7]","home":"ENC[8]","sops":{"mac":"ENC[9]"}}`
	trial.Fill(t, filepath.Dir(one.plan), map[string]string{"plan.sealed": again})
	one.desk.Write("notes", "half a word\n")
	one.says("never\n/keys/owner.age\n", isOut+day+values+place+"\nIt opens them no "+
		"more. Now write the new values, and update the machines that read them.\n"+enters)
	if gives := one.gives(); gives[secret] != again || one.installed()[secret] != again ||
		one.desk.Read(secret) != again || gives["notes"] != "" ||
		one.desk.Read("notes") != "half a word\n" {
		t.Fatalf("the secrets are %s here, and the others get %v", one.desk.Read(secret), gives)
	}
	one.says("never\n", isOut+day+enters)

	one.reads(opened)
	if err = os.Remove(one.plan); err != nil {
		t.Fatal(err)
	}
	_, err = one.puts("lap", "never\n")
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
	if !apart(t) {
		return
	}

	one := departs(t, nil)
	err := errors.Join(os.RemoveAll(filepath.Join(one.desk.State, "history")),
		os.Remove(filepath.Join(one.desk.State, "looked.json")))
	if err != nil {
		t.Fatal(err)
	}
	one.says("yes\n2026-12-30\nyes\n", shown+lapKey+strings.ReplaceAll(lapKey, "alice", "bob")+
		"This folder has no history yet: only your stick still has them.\n"+yesNow+
		"\nlap is out. The history of the folder begins in some minutes.\n"+day+looking+
		"\nflake.lock says whose code your machines run. It may have changed since 2026-12-30, "+
		"and "+
		"nobody can judge it by eye, so it is made again: it holds the newest monadOS, "+
		"bbbbbbbbbbbb of 2027-01-01.\n"+
		"\nThis machine does not know how your folder was before 2026-12-30. It holds these, with "+
		"what you are writing: look at each.\n   1  flake.nix: whose code your machines "+
		"run\n   2  devices/desk.json: comes in\n   3  devices/vader.json: comes in\n   4  "+
		"people/alice/person.nix: comes in\n   5  people/bob/person.nix: comes in\n   6  "+
		"hosts/desk/host.nix: may be installed\n   7  hosts/vader/host.nix: may be installed\n"+
		wanted+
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
	if one.desk.Read(alice) != `{"git":{"author":"Al"},"sshKeys":{"second":"ssh secondB"}}` {
		t.Fatalf("alice is %s", one.desk.Read(alice))
	}
	if one.desk.Read("flake.lock") != trial.Lock(newest, 1798800000) {
		t.Fatalf("the lock is %s", one.desk.Read("flake.lock"))
	}
}

// TestAFolderWithNoHistoryAndNoServerSaysNothingOfThem is the same PC of a person with none.
//
//nolint:paralleltest // It sets PATH.
func TestAFolderWithNoHistoryAndNoServerSaysNothingOfThem(t *testing.T) {
	if !apart(t) {
		return
	}

	one := departs(t, nil)
	one.desk.Delete("hosts/vader")
	one.desk.Delete("devices/vader.json")
	err := errors.Join(os.RemoveAll(filepath.Join(one.desk.State, "history")),
		os.Remove(filepath.Join(one.desk.State, "looked.json")))
	if err != nil {
		t.Fatal(err)
	}
	printed, err := one.puts("lap", "yes\n2026-12-30\nyes\n")
	if err != nil || !strings.HasSuffix(printed, wanted) {
		t.Fatalf("it says %s: %v", printed, err)
	}
}

// TestAMachineWithNoFileOfItsOwnGoesToo is one installed before it could have any, which only
// its folder in hosts/ names.
//
//nolint:paralleltest // It sets PATH.
func TestAMachineWithNoFileOfItsOwnGoesToo(t *testing.T) {
	if !apart(t) {
		return
	}

	one := departs(t, map[string]string{"hosts/old/host.nix": workers, bob: `{ }`})
	printed, err := one.puts("old", "alice/second\nyes\nnever\n")
	if err != nil ||
		!strings.Contains(printed, "\nold goes out of your folder, on every machine: a "+
			"machine that never wrote the folder. With it go:\n  hosts/old\n"+
			strings.ReplaceAll(lapKey, "/lap", "/second")+asked+yesNow+"\nold is out.") {
		t.Fatalf("it says %s: %v", printed, err)
	}
	if printed, err = one.puts("old", "never\n"); err != nil || printed != "old is out already.\n"+
		strings.ReplaceAll(day, "lap", "old")+enters {
		t.Fatalf("typed again it says %s: %v", printed, err)
	}
}

// TestAServerThatIsLeftIsSaid is one that did not answer, as a PC goes, then once it does; and
// a stick, which no server ever let in.
//
//nolint:paralleltest // It sets PATH.
func TestAServerThatIsLeftIsSaid(t *testing.T) {
	if !apart(t) {
		return
	}

	one := departs(t, map[string]string{stick: ofStick})
	trial.Fill(t, filepath.Dir(one.plan), map[string]string{"plan.left": ""})
	printed, err := one.puts("lap", "yes\nnever\n")
	if err == nil || err.Error() != "a server that is not updated may still let lap in. Once it "+
		"answers, type again: sudo monad-folder put-out lap" ||
		!strings.HasSuffix(printed, enters) {
		t.Fatalf("it says %s, %v", printed, err)
	}
	if err = os.Remove(one.plan + ".left"); err != nil {
		t.Fatal(err)
	}
	one.says("never\n", isOut+day+enters)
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
			"cp -R " + one.given.tree() + " " + leaves.plan + ".installed; " +
			"[ ! -e " + leaves.plan + ".left ] || exit 1; exit ;; esac\n" +
			"while [ \"${1#--}\" != \"$1\" ]; do shift; done\nexec \"$@\"",
		"nix-instantiate": "value=$(cat)\necho \"writes $value\" >>" + one.log +
			"\nprintf '%s' \"$value\"",
		nix: strings.NewReplacer("PLAN", leaves.plan, "TREE", one.given.tree(), "SECRET", secret,
			"KEPT", one.given.Kept).Replace(asNix),
	} {
		stand := trial.Stand(t, name, "../../internal/trial/testdata/stand",
			"echo \"${0##*/} $*\" >>"+one.log+"\n"+story+"\n")
		t.Setenv("PATH", filepath.Dir(stand)+":"+os.Getenv("PATH"))
	}
	leaves.reads("{}")
	leaves.finds(trial.Lock(newest, 1798800000))
	one.given.Lib = "/the/lib"
	one.given.file = write(t, one.given)
	file, err := one.lap("lap").Content()
	if err != nil {
		t.Fatal(err)
	}
	for file, content := range map[string]string{
		alice: `{"git":{"author":"Al"},"sshKeys":{"lap":"ssh lapA","second":"ssh secondB"}}`,
		bob:   `{"sshKeys": {"lap":"ssh lapC"}}`, came: string(file), hostLap: workers,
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

// finds is the lock with the newest release that a network gives, or no network.
func (one *departure) finds(lock string) {
	one.t.Helper()

	err := os.Remove(one.plan + ".lock")
	if lock != "" {
		err = os.WriteFile(one.plan+".lock", []byte(lock), files)
	}
	if err != nil {
		one.t.Fatal(err)
	}
}

// gives is each file that the other devices are given.
func (one *departure) gives() map[string]string {
	one.t.Helper()

	held := make(map[string]string)
	for file := range strings.SplitSeq(one.desk.Git("ls-tree", "-r", "-z", "--name-only", given),
		"\x00") {
		if file != "" {
			held[file] = one.desk.Shell("git show '" + given + ":" + file + "'")
		}
	}

	return held
}

// installed is each file of the folder that the servers were made of in the last round, or none
// when
// there was none.
func (one *departure) installed() map[string]string {
	one.t.Helper()

	place := one.plan + ".installed"
	held := make(map[string]string)
	err := filepath.WalkDir(place, func(file string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(file)
		held[strings.TrimPrefix(file, place+"/")] = string(content)

		return err
	})
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		one.t.Fatal(err)
	}

	return held
}

// puts is put-out with what a person types.
func (one *departure) puts(name, words string) (string, error) {
	one.t.Helper()

	err := errors.Join(os.WriteFile(one.log, nil, files), os.RemoveAll(one.plan+".installed"))
	if err != nil {
		one.t.Fatal(err)
	}
	var printed bytes.Buffer
	one.given.names = nil
	if name != "" {
		one.given.names = []string{name}
	}
	err = one.given.expels(one.t.Context(), bufio.NewReader(strings.NewReader(words)), &printed)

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

// robbed is a put-out of a PC whose thief then changed some files, which this one took, with the
// state of before.
func robbed(t *testing.T, before, files map[string]string) (one *departure, then string) {
	t.Helper()

	stolen := trial.New(t)
	file, err := (&device.Device{
		Meets: lap, Opens: "age1pq1lap", Person: "alice", Signs: stolen.Key,
	}).Content()
	if err != nil {
		t.Fatal(err)
	}
	before[came] = string(file)
	one = departs(t, before)
	one.stolen, one.thieved = stolen, "evil"
	one.desk.Ages()
	then = one.desk.Git("rev-parse", given)
	kept := stolen.History(t, "lap", "git")
	stolen.Git("fetch", "--quiet", "--update-head-ok", one.desk.State+"/history",
		given+":"+given, given+":refs/heads/folder")
	stolen.Git("reset", "--quiet", "--hard")
	for name, content := range files {
		stolen.Write(name, content)
		if content == "" {
			stolen.Delete(name)
		}
	}
	here, err := kept.Here(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	change, err := kept.Record(t.Context(), here, "by hand", given)
	if err != nil {
		t.Fatal(err)
	}
	one.desk.Git("fetch", "--quiet", stolen.State+"/history", "+"+change+":refs/devices/lap")
	if err = run(t.Context(), []string{one.given.file, "look"}); err != nil {
		t.Fatal(err)
	}
	if one.desk.Git("rev-parse", given) != change {
		t.Fatal("this machine did not take it: the test tries nothing")
	}

	return one, then[:shortest]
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
