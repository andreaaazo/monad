// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,funlen,gocognit,goconst,gosec,maintidx,wrapcheck // Names and fixtures.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/tunnel"
)

const (
	came     = "devices/lap.json"
	searches = "Looking for the new machine, some seconds.\n"
	given    = "refs/monad/folder"
	unasked  = "\nlap is in. This machine opens its door to it at its next version. Type now, " +
		"without sudo: nh os switch\n"
)

// TestMain is also the program that root starts as the person, and the one behind the door:
// this one tells what it was asked, and answers what the test wants.
func TestMain(m *testing.M) {
	const words = 3

	if len(os.Args) < words || strings.HasPrefix(os.Args[1], "-") {
		m.Run()

		return
	}
	if os.Args[2] != "seek" {
		main()

		return
	}
	log.SetFlags(0)
	log.SetPrefix(prefix)
	if err := behind(os.Getenv("DOOR")); err != nil {
		log.Fatal(err)
	}
}

// thenStops is a person who types a word, and stops the program a moment later, or once something
// is
// so.
type thenStops struct {
	stop func()
	once func() bool
	word string
}

// Read is that word.
func (types thenStops) Read(into []byte) (int, error) {
	time.AfterFunc(10*time.Millisecond, func() {
		for types.once != nil && !types.once() {
			time.Sleep(time.Millisecond)
		}
		types.stop()
	})

	return copy(into, types.word+"\n"), nil
}

// entry is one let-in: a desk with a history, and what is behind its door.
type entry struct {
	t     *testing.T
	desk  *trial.Device
	given *settings
	door  string
	log   string
	self  string
}

// TestANewDeviceComesInOnAYes is let-in as its owner types it, twice.
//
//nolint:paralleltest // It sets PATH.
func TestANewDeviceComesInOnAYes(t *testing.T) {
	if !apart(t) {
		return
	}

	one := begins(t)
	lap := one.lap("lap")
	said := presents(t, lap)
	own, err := device.Read("", []byte(one.desk.Read("devices/desk.json")))
	if err != nil {
		t.Fatal(err)
	}
	identity, err := device.Identity(&device.Named{Device: own, Name: "desk"}, lap)
	if err != nil {
		t.Fatal(err)
	}
	question := searches + "\nlap wants to come in, used by alice.\n\n  " + identity +
		"\n\nSay yes only if a terminal of lap, on its own screen, says the same.\n" +
		"Let it in? Type yes: "

	one.answers(gave(said), gave(said))
	if printed, enterErr := one.types("yes\n"); enterErr != nil || printed != question+unasked {
		t.Fatalf("it says\n%s\nand not\n%s: %v", printed, question+unasked, enterErr)
	}
	content, err := lap.Content()
	if err != nil || one.desk.Git("show", given+":"+came)+"\n" != string(content) ||
		one.desk.Read(came) != string(content) {
		t.Fatalf("the folder holds %s: %v", one.desk.Read(came), err)
	}
	if asked := one.asked(); asked != "||"+meets+"|1\nin|"+said+"|"+meets+"|1\n" {
		t.Fatalf("behind the door it asks %q", asked)
	}
	units := one.told("systemctl ") + one.told("systemd-run ")
	if !strings.HasPrefix(units, "systemctl start --no-block monad-folder.service\n") ||
		strings.Count(units, "systemd-run --quiet --collect --wait --pipe --service-type=exec "+
			"--job-mode=replace --setenv=PATH --property=Requires=monad-folder-key.service "+
			"--property=After=monad-folder-key.service --property=User=alice "+one.self+" ") != 2 {
		t.Fatalf("systemd is told\n%s", units)
	}

	one.answers(gave(said), gave(said))
	if printed, enterErr := one.types(""); enterErr != nil || printed != searches+unasked {
		t.Fatalf("the second time it says\n%s: %v", printed, enterErr)
	}

	again := one.lap("lap")
	one.given.Meet = &meeting{}
	one.answers(gave(presents(t, again)), gave(presents(t, again)))
	printed, err := one.types("yes\n")
	if err != nil || !strings.Contains(printed, "used by alice.\nlap was in with other keys, as "+
		"before a new installation: they go out.\n") ||
		!strings.HasSuffix(printed, "\nlap is in. The two folders become one in some minutes.\n") {
		t.Fatalf("after a new installation it says\n%s: %v", printed, err)
	}
	if !strings.Contains(one.desk.Read(came), again.Signs) {
		t.Fatal("the new keys are not in")
	}
}

// TestAKeyThatIsInAsksAgain is one that comes with the name and the key of a device that is
// in, and another thing of its own.
//
//nolint:paralleltest // It sets PATH.
func TestAKeyThatIsInAsksAgain(t *testing.T) {
	if !apart(t) {
		return
	}

	one := begins(t)
	lap := one.lap("lap")
	one.answers(gave(presents(t, lap)), gave(presents(t, lap)))
	if _, err := one.types("yes\n"); err != nil {
		t.Fatal(err)
	}
	for _, other := range []device.Device{
		{Meets: lap.Meets, Person: "bob", Signs: lap.Signs},
		{Meets: meets, Person: lap.Person, Signs: lap.Signs},
		{Meets: lap.Meets, Person: lap.Person, Signs: trial.New(t).Key},
	} {
		one.answers(gave(presents(t, &device.Named{Device: &other, Name: "lap"})))
		if printed, err := one.types(""); !errors.Is(err, errNo) ||
			!strings.Contains(printed, "lap was in with other keys") {
			t.Errorf("%+v comes in: %s, %v", other, printed, err)
		}
	}
	one.answers()
	if _, err := one.types(""); err == nil || one.asked() != "||"+meets+" "+lap.Meets+"|1\n" {
		t.Errorf("with two devices in it looks for the guests of %q: %v", one.asked(), err)
	}
}

// TestSaysThatTwoAnswer is a second new machine on the same network.
//
//nolint:paralleltest // It sets PATH.
func TestSaysThatTwoAnswer(t *testing.T) {
	if !apart(t) {
		return
	}

	one := begins(t)
	one.answers(gave(presents(t, one.lap("lap"))))
	trial.Fill(t, filepath.Dir(one.log), map[string]string{"second": "fe80::2\n"})
	if printed, err := one.types("yes\n"); err == nil || err.Error() != two ||
		printed != searches {
		t.Fatalf("it says %s, %v", printed, err)
	}
}

// TestNobodyComesInWithoutAYes is each other end of let-in: the folder stays as it was.
//
//nolint:paralleltest // It sets PATH.
func TestNobodyComesInWithoutAYes(t *testing.T) {
	if !apart(t) {
		return
	}

	one := begins(t)
	said := presents(t, one.lap("lap"))
	for _, story := range []struct {
		answer, types, want string
		asks                bool
	}{
		{gave(said), "no\n", differ, true},
		{gave(said), "y\n", differ, true},
		{gave(said), "\n", differ, true},
		{gave(said), "", differ, true},
		{gave(presents(t, one.lap("desk"))), "yes\n", "the new machine is named desk, as " +
			"this one: give it another name, and install it again. Nothing is changed", false},
		{gave("lap\n{\n  \"note\": 1\n}\n"), "yes\n", stranger, false},
		{gave("\x1b[2J" + said), "yes\n", stranger, false},
		{`{ "why": "nobody" }`, "yes\n", nobody, false},
		{`{ "why": "much" }`, "yes\n", stranger, false},
		{`{ "why": "mute" }`, "yes\n", stranger, false},
		{`{ "why": "other" }`, "yes\n", two, false},
	} {
		before := one.desk.Git("rev-parse", given)
		one.answers(story.answer)
		printed, err := one.types(story.types)
		if err == nil || err.Error() != story.want {
			t.Errorf("wanted %q, it says %v", story.want, err)
		}
		if strings.Contains(printed, "Type yes") != story.asks {
			t.Errorf("before %q it says %s", story.want, printed)
		}
		if strings.ContainsRune(printed+err.Error(), 0x1b) {
			t.Errorf("a stranger writes on the terminal: %q", printed+err.Error())
		}
		if one.desk.Git("rev-parse", given) != before || one.told("systemctl ") != "" {
			t.Errorf("after %q the folder changed", story.want)
		}
		if _, err = os.Stat(filepath.Join(one.desk.Folder, came)); err == nil {
			t.Errorf("after %q lap is in the folder", story.want)
		}
	}
}

// TestADeviceThatDoesNotHearIsToldAgain is one that turns off after the yes.
//
//nolint:paralleltest // It sets PATH.
func TestADeviceThatDoesNotHearIsToldAgain(t *testing.T) {
	if !apart(t) {
		return
	}

	one := begins(t)
	said := presents(t, one.lap("lap"))
	one.answers(gave(said), `{ "why": "nobody" }`)
	_, err := one.types("yes\n")
	if err == nil || err.Error() != "lap is in, but it did not hear it: leave it on, and type "+
		"this again" {
		t.Fatalf("it says %v", err)
	}
	if !strings.Contains(one.desk.Read(came), lap) {
		t.Fatal("lap is not in")
	}
}

// TestLooksForNobodyWhenItCannotLetIn is a folder on a branch, and a machine with no network.
//
//nolint:paralleltest // It sets PATH.
func TestLooksForNobodyWhenItCannotLetIn(t *testing.T) {
	if !apart(t) {
		return
	}

	one := begins(t)
	one.desk.Git("switch", "--quiet", "--create", "try")
	one.answers()
	if printed, err := one.types("yes\n"); err == nil || printed != "" || err.Error() !=
		"The folder is on the branch try: nothing leaves it. To go back, type in it: "+
			"git switch folder" {
		t.Fatalf("it says %s, %v", printed, err)
	}
	one.desk.Git("switch", "--quiet", "folder")
	trial.Fill(t, one.given.root, map[string]string{"proc/net/if_inet6": ""})
	if printed, err := one.types("yes\n"); err == nil || printed != "" || err.Error() != noNetwork {
		t.Fatalf("it says %s, %v", printed, err)
	}
	if one.asked() != "" || one.told("ip ")+one.told("nft ") != "" {
		t.Fatal("it looks for the new machine all the same")
	}
}

// TestOneIsOpenAtATime is let-in in two terminals.
//
//nolint:paralleltest // It sets PATH.
func TestOneIsOpenAtATime(t *testing.T) {
	if !apart(t) {
		return
	}

	one := begins(t)
	release, err := place.Alone(one.given.Enter.Held)
	if err != nil {
		t.Fatal(err)
	}
	one.answers()
	if printed, enterErr := one.types("yes\n"); !errors.Is(enterErr, errTwice) || printed != "" {
		t.Fatalf("it says %s, %v", printed, enterErr)
	}
	if err = release(); err != nil {
		t.Fatal(err)
	}
}

// TestWhatWasFoundBeforeASleepIsNotTaken is a lid that closes for a minute as let-in looks, and
// one that does not. A machine that is slow only makes the sleep look shorter.
//
//nolint:paralleltest // It sets PATH.
func TestWhatWasFoundBeforeASleepIsNotTaken(t *testing.T) {
	if !apart(t) {
		return
	}

	one := begins(t)
	said := presents(t, one.lap("lap"))
	for uptime, want := range map[string]error{"163.75 9.00\n": errSlept, "101.25 9.00\n": errNo} {
		trial.Fill(t, filepath.Dir(one.log), map[string]string{
			"sleeps": uptime, "root/proc/uptime": "100.25 9.00\n",
		})
		one.answers(gave(said))
		if _, err := one.types("no\n"); !errors.Is(err, want) {
			t.Errorf("with %q it says %v", uptime, err)
		}
	}
}

// TestAStopAtTheQuestionLetsNobodyIn is the keys Ctrl and C.
func TestAStopAtTheQuestionLetsNobodyIn(t *testing.T) {
	t.Parallel()

	ctx, stop := context.WithCancel(t.Context())
	waits, end := io.Pipe()
	defer end.Close() //nolint:errcheck // Nobody reads it.

	own := &device.Named{Device: &device.Device{Meets: meets, Person: "alice"}, Name: "desk"}
	one := &entrance{hears: waits, own: own, says: io.Discard, stands: &standing{Name: "desk"}}
	stop()
	if err := one.asks(ctx, &device.Named{Device: own.Device, Name: "lap"}); !errors.Is(
		err, errStopped,
	) {
		t.Fatalf("it says %v", err)
	}
}

// TestAStopAfterTheYesWaitsForTheChange is one that comes as the person's part works.
//
//nolint:paralleltest // It sets PATH.
func TestAStopAfterTheYesWaitsForTheChange(t *testing.T) {
	if !apart(t) {
		return
	}

	one := begins(t)
	said := presents(t, one.lap("lap"))
	one.answers(gave(said), gave(said))
	ctx, stop := context.WithCancel(t.Context())
	err := one.given.enters(ctx, thenStops{stop: stop, word: yes}, io.Discard)
	if err == nil || err.Error() != "lap is in, but it did not hear it: leave it on, and type "+
		"this again" {
		t.Fatalf("it says %v", err)
	}
	if !strings.Contains(one.desk.Read(came), lap) {
		t.Fatal("lap is not in")
	}
}

// TestWantsRoot is let-in without sudo.
func TestWantsRoot(t *testing.T) {
	t.Parallel()

	if os.Geteuid() == 0 {
		t.Skip("this is root")
	}
	err := run(t.Context(), []string{write(t, &settings{}), "let-in"})
	if !errors.Is(err, errRoot) {
		t.Fatalf("it says %v", err)
	}
}

// behind stands for the new device: it gives the next of the answers in a folder.
func behind(folder string) error {
	errand := &tunnel.Errand{}
	if err := json.NewDecoder(os.Stdin).Decode(errand); err != nil {
		return err
	}
	asked, err := filepath.Glob(filepath.Join(folder, "asked-*"))
	if err != nil {
		return err
	}
	number := len(asked) + 1
	told := fmt.Sprintf("%s|%s|%s|%d", errand.Says, errand.Wants, strings.Join(errand.Publics, " "),
		len(errand.Links))
	err = os.WriteFile(filepath.Join(folder, fmt.Sprintf("asked-%d", number)), []byte(told), files)
	if err != nil {
		return err
	}
	answer, err := os.ReadFile(filepath.Join(folder, fmt.Sprintf("answer-%d", number)))
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(answer)

	return err
}

func begins(t *testing.T) *entry {
	t.Helper()

	desk, folder := trial.New(t), t.TempDir()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	one := &entry{
		self: self,
		desk: desk,
		door: filepath.Join(folder, "door"),
		log:  filepath.Join(folder, "log"),
		t:    t,
	}
	system := filepath.Join(folder, "system")
	desk.Write("flake.nix", "{ }\n")
	trial.Fill(t, folder, map[string]string{
		"door/none": "",
		"meets":     meets + "\n", "opens": opening + "\n",
		"root/proc/net/if_inet6":                "fe80 02 40 20 80 eth0\n",
		"root/sys/class/net/eth0/carrier":       "1\n",
		"root/sys/class/net/eth0/device/vendor": "",
		"root/sys/class/net/eth0/type":          "1\n",
		"root/proc/uptime":                      "100.25 9.00\n",
		"system":                                "",
		"log":                                   "",
	})
	tools := map[string]string{
		"ip": "",
		"nft": "cd " + folder + "\n[ ! -e sleeps ] || { read -r now <sleeps; echo \"$now\" " +
			">root/proc/uptime; }\n[ ! -e second ] || { read -r said <second; echo \"$said\"; }",
		"systemctl": "",
		nix: "case \"$*\" in *attrNames*) echo '[\"desk\"]' ;; *) echo " + system +
			" ;; esac",
		"systemd-run": "while [ \"${1#--}\" != \"$1\" ]; do shift; done\nexec \"$@\"",
	}
	for name, story := range tools {
		stand := trial.Stand(t, name, "../../internal/trial/testdata/stand",
			"echo \"${0##*/} $*\" >>"+one.log+"\n"+story+"\n")
		t.Setenv("PATH", filepath.Dir(stand)+":"+os.Getenv("PATH"))
	}
	t.Setenv("DOOR", one.door)

	one.given = &settings{
		Enter: entering{
			Confined: []string{"--property=User=alice"}, Held: filepath.Join(folder, "held"),
		},
		Agent: desk.Agent, Cache: filepath.Join(folder, "cache"), Folder: desk.Folder, Host: "desk",
		Kept: system, Meets: filepath.Join(folder, "meets"), Opens: filepath.Join(folder, "opens"),
		Person: "alice", Run: t.TempDir(),
		State: desk.State,
	}
	if err = os.Mkdir(one.given.Cache, 0o700); err != nil {
		t.Fatal(err)
	}
	one.given.file, one.given.root = write(t, one.given), filepath.Join(folder, "root")
	for range 2 {
		if err = run(t.Context(), []string{one.given.file, "look"}); err != nil {
			t.Fatal(err)
		}
	}

	return one
}

// answers is what the new device says to each search from now on.
func (one *entry) answers(answers ...string) {
	one.t.Helper()

	if err := errors.Join(os.RemoveAll(one.door), os.WriteFile(one.log, nil, files)); err != nil {
		one.t.Fatal(err)
	}
	contents := map[string]string{"none": ""}
	for before, answer := range answers {
		contents[fmt.Sprintf("answer-%d", before+1)] = answer
	}
	trial.Fill(one.t, one.door, contents)
}

// asked is what each search was told.
func (one *entry) asked() string {
	one.t.Helper()

	files, err := filepath.Glob(filepath.Join(one.door, "asked-*"))
	if err != nil {
		one.t.Fatal(err)
	}
	asked := make([]string, 0, len(files))
	for _, file := range files {
		content, readErr := os.ReadFile(file)
		if readErr != nil {
			one.t.Fatal(readErr)
		}
		asked = append(asked, string(content)+"\n")
	}

	return strings.Join(asked, "")
}

func (one *entry) lap(name string) *device.Named {
	one.t.Helper()

	return &device.Named{
		Device: &device.Device{
			Meets:  lap,
			Person: "alice",
			Signs:  trial.New(one.t).Key,
		},
		Name: name,
	}
}

// told is each line that a program of that name was called with.
func (one *entry) told(name string) string {
	one.t.Helper()

	content, err := os.ReadFile(one.log)
	if err != nil {
		one.t.Fatal(err)
	}
	var told []string
	for line := range strings.Lines(string(content)) {
		if strings.HasPrefix(line, name) {
			told = append(told, line)
		}
	}

	return strings.Join(told, "")
}

// types is let-in with what a person types.
func (one *entry) types(words string) (string, error) {
	var printed bytes.Buffer

	err := one.given.enters(one.t.Context(), strings.NewReader(words), &printed)

	return printed.String(), err
}

func gave(said string) string {
	answer, err := json.Marshal(&tunnel.Answer{From: "fe80::1", Gave: []byte(said)})
	if err != nil {
		return err.Error()
	}

	return string(answer)
}

func presents(t *testing.T, one *device.Named) string {
	t.Helper()

	said, err := one.Presents()
	if err != nil {
		t.Fatal(err)
	}

	return string(said)
}
