// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:cyclop,gocognit,goconst,gosec,maintidx,wrapcheck // Fixtures are the specification.
package meet_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"log"
	"math"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/meet"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/tunnel"
)

const (
	bed    = "bed"
	desk   = "desk"
	lap    = "lap"
	shared = "refs/monad/folder"
	wired  = "fe800000000000000000000000000001 02 40 20 80 eth0\n"
)

// TestMain is also the program behind a door: it becomes sshd, then Git.
func TestMain(m *testing.M) {
	if role := os.Getenv("ROLE"); role != "" {
		if err := play(context.Background(), role); err != nil {
			log.Fatal(err)
		}

		return
	}
	m.Run()
}

// TestTwoDevicesTakeFromEachOther is the way of a change, from one to the other.
func TestTwoDevicesTakeFromEachOther(t *testing.T) {
	t.Parallel()

	pcs := house(t, desk, lap)
	pcs[desk].visits()
	if tip := pcs[desk].has(lap); tip != pcs[lap].gives() {
		t.Fatalf("desk has %q of lap", tip)
	}
	back := pcs[lap].asks()
	if back == nil || !back.Back || !slices.Equal(back.Peers, []string{places()[desk].meets}) {
		t.Fatalf("lap, which lacks the change of desk, asks %+v", back)
	}
	pcs[lap].device.Write("machine", "lap, changed\n")
	pcs[lap].signs("a change before the visit back")
	pcs[lap].goes()
	if tip := pcs[lap].has(desk); tip != pcs[desk].gives() {
		t.Fatalf("lap has %q of desk", tip)
	}
	if again := pcs[desk].asks(); again != nil {
		t.Fatalf("a visit given back starts another: %+v", again)
	}
	pcs[lap].visits()
	pcs[desk].goes()
	pcs[lap].visited(2*time.Hour, nil)
	pcs[lap].visits()
	if again := pcs[desk].asks(); again != nil {
		t.Fatalf("with nothing new, desk asks %+v", again)
	}
}

// TestACutLeavesWhatWasThere is a cable that goes while the files arrive.
func TestACutLeavesWhatWasThere(t *testing.T) {
	t.Parallel()

	pcs := house(t, desk, lap)
	noise := make([]byte, 4<<20)
	if _, err := rand.Read(noise); err != nil {
		t.Fatal(err)
	}
	pcs[lap].device.Write("noise", string(noise))
	pcs[lap].signs("noise")
	pcs[lap].cut.Store(2 << 20)
	pcs[desk].visits()
	if tip := pcs[desk].has(lap); tip != "" {
		t.Fatalf("a half is taken for the whole: %s", tip)
	}
	pcs[desk].device.Git("fsck", "--strict")
	pcs[lap].cut.Store(math.MaxInt64)
	pcs[desk].links(wired)
	pcs[desk].visits()
	if tip := pcs[desk].has(lap); tip != pcs[lap].gives() {
		t.Fatalf("after the cut desk has %q of lap", tip)
	}
	left, err := filepath.Glob(filepath.Join(pcs[desk].device.State,
		"history", "objects", "pack", "tmp_*"))
	if err != nil || len(left) > 0 {
		t.Fatalf("the cut left %v: %v", left, err)
	}
}

// TestADeviceGivesTheFolderAlone is what each other key and each other word gets.
func TestADeviceGivesTheFolderAlone(t *testing.T) {
	t.Parallel()

	pcs := house(t, desk, lap, bed)
	pcs[desk].device.Write("draft", "not for the others\n")
	pcs[desk].device.Git("switch", "--quiet", "--create", "draft")
	pcs[desk].device.Git("add", "--force", "draft")
	pcs[desk].device.Git("commit", "--quiet", "--message", "a draft")
	hidden, given := pcs[desk].device.Git("rev-parse", "HEAD"), pcs[desk].gives()

	for name, words := range map[string][]string{
		"a shell":            {"sh", "-c", "id"},
		"another repository": {"git-upload-pack '/etc'"},
		"two commands":       {"git-upload-pack '/news/none'; id"},
		"a push":             {"git-receive-pack '/news/none'"},
		"no command":         nil,
	} {
		said := pcs[lap].types(desk, words...)
		if !strings.Contains(said, "it gives the folder alone") || strings.Contains(said, "uid=") {
			t.Errorf("%s: %s", name, said)
		}
	}
	listed := pcs[lap].git(desk, "ls-remote", "URL")
	if strings.TrimSpace(listed) != given+"\t"+shared {
		t.Errorf("the others see %s", listed)
	}
	said := pcs[lap].git(desk, "fetch", "URL", hidden)
	if !strings.Contains(said, "unadvertised") {
		t.Errorf("a draft is given to who knows its name: %s", said)
	}
	said = pcs[lap].types(desk, "-o", "KexAlgorithms=curve25519-sha256")
	if strings.Contains(said, "it gives the folder alone") {
		t.Errorf("a key exchange that ages is taken: %s", said)
	}
	said = pcs[lap].types(desk, "-N", "-o", "ExitOnForwardFailure=yes",
		"-R", "127.0.0.9:0:127.0.0.1:1")
	if !strings.Contains(said, "forwarding failed") {
		t.Errorf("a port is forwarded: %s", said)
	}
}

// TestADevicePutOutIsRefused is the next visit of one that is no longer in the folder.
func TestADevicePutOutIsRefused(t *testing.T) {
	t.Parallel()

	pcs := house(t, desk, lap, bed)
	pcs[desk].device.Delete(device.Place(lap))
	pcs[desk].signs("lap is lost")
	pcs[lap].visits()
	if pcs[lap].has(desk) != "" || pcs[lap].has(bed) == "" {
		t.Fatalf("lap has %q of desk, %q of bed", pcs[lap].has(desk), pcs[lap].has(bed))
	}
	pcs[bed].device.Delete(device.Place(desk))
	pcs[bed].device.Delete(device.Place(lap))
	pcs[bed].signs("bed is alone")
	pcs[bed].goes()
	if err := pcs[bed].Hear(t.Context(), "", t.TempDir()); !errors.Is(err, meet.ErrAlone) {
		t.Fatalf("a device alone hears: %v", err)
	}
	if err := pcs[bed].Ask(t.Context()); err != nil || pcs[bed].asks() != nil {
		t.Fatalf("a device alone asks for a visit: %v", err)
	}
}

// TestWhoIsPutOutElsewhereIsHeardAlone is a device that the folder still has here: it gets nothing,
// and what it gives is taken, as it may be the one that is right. Once the folder has another key
// of it, it is another device.
func TestWhoIsPutOutElsewhereIsHeardAlone(t *testing.T) {
	t.Parallel()

	pcs := house(t, desk, lap, bed)
	shuts := place.NewShut()
	shuts.Outs[lap] = &place.Out{By: []string{bed}, Key: pcs[desk].keyOf(lap)}
	if err := shuts.Keep(pcs[desk].State); err != nil {
		t.Fatal(err)
	}
	pcs[lap].visits()
	pcs[desk].visits()
	if pcs[lap].has(desk) != "" || pcs[desk].has(lap) == "" || pcs[desk].has(bed) == "" {
		t.Fatalf("lap has %q of desk, which has %q of lap and %q of bed", pcs[lap].has(desk),
			pcs[desk].has(lap), pcs[desk].has(bed))
	}
	shuts.Outs[lap].Key = "another"
	if err := shuts.Keep(pcs[desk].State); err != nil {
		t.Fatal(err)
	}
	pcs[lap].visited(time.Hour, nil)
	pcs[lap].visits()
	if pcs[lap].has(desk) == "" {
		t.Error("a device with another key is refused")
	}
}

// TestAListThatDoesNotReadLetsNobodyIn is one that a disk tore: this machine still hears the
// others, and its looks go on, or none would write it again.
func TestAListThatDoesNotReadLetsNobodyIn(t *testing.T) {
	t.Parallel()

	pcs := house(t, desk, lap)
	if err := os.WriteFile(filepath.Join(pcs[desk].State, "shut.json"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := pcs[desk].Hear(t.Context(), "", t.TempDir()); err == nil {
		t.Error("it lets all in")
	}
	pcs[desk].visits()
	if _, err := pcs[desk].Notices(t.Context()); err != nil || pcs[desk].has(lap) == "" {
		t.Errorf("it has %q of lap: %v", pcs[desk].has(lap), err)
	}
}

// TestWhoIsNotLetInIsVisitedMoreOften is a device that cannot come to say that it has news.
func TestWhoIsNotLetInIsVisitedMoreOften(t *testing.T) {
	t.Parallel()

	one := house(t, desk, lap)[desk]
	one.visits()
	shuts := place.NewShut()
	for _, isShut := range []bool{false, true} {
		if isShut {
			shuts.Outs[lap] = &place.Out{By: []string{bed}, Key: one.keyOf(lap)}
		}
		if err := shuts.Keep(one.State); err != nil {
			t.Fatal(err)
		}
		one.visited(11*time.Minute, nil)
		if err := one.Ask(t.Context()); err != nil || (one.asks() != nil) != isShut {
			t.Errorf("with lap out, %v, it asks for %v: %v", isShut, one.asks(), err)
		}
	}
}

// TestAVisitIsAskedOnlyForANeed is each thing that starts one, and nothing else.
func TestAVisitIsAskedOnlyForANeed(t *testing.T) {
	t.Parallel()

	pcs := house(t, desk, lap)
	one := pcs[desk]
	one.visits()
	quiet := func(when string) {
		t.Helper()

		if err := one.Ask(t.Context()); err != nil || one.asks() != nil {
			t.Fatalf("%s it asks for a visit: %v", when, err)
		}
	}
	quiet("after a visit")
	one.links(wired)
	one.visits()
	quiet("on a link where it called")
	one.device.Write("machine", "desk, changed\n")
	one.signs("a change")
	one.visits()
	quiet("once the change is told")
	one.visited(59*time.Minute, nil)
	quiet("within the hour")
	one.visited(61*time.Minute, nil)
	one.visits()
	one.visited(-time.Minute, nil)
	one.visits()
}

// TestSaysWhoIsNotHeard is what the owner reads of the others.
func TestSaysWhoIsNotHeard(t *testing.T) {
	t.Parallel()

	pcs := house(t, desk, lap)
	one := pcs[desk]
	says := func(want string) {
		t.Helper()

		said, err := one.Notices(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if want == "" {
			if len(said) > 0 {
				t.Fatalf("it says %+v", said)
			}

			return
		}
		if len(said) != 1 || said[0].Kind != notice.Silent || said[0].Text != want ||
			!slices.Equal(said[0].Files, []string{"devices/lap.json"}) {
			t.Fatalf("it says %+v", said)
		}
	}

	const day = 24 * time.Hour

	says("")
	pcs[lap].closes()
	one.visits()
	says(never(lap))
	one.visited(0, map[string]time.Time{lap: time.Now().Add(-6 * day)})
	says("")
	last := time.Now().Add(-8 * day)
	one.visited(0, map[string]time.Time{lap: last})
	says("This machine last heard lap on " + last.Format(time.DateOnly) + ": their folders may " +
		"differ since. Turn both on, on the same network, or join them with a cable.")
	pcs[lap].opens()
	one.links(wired)
	one.visits()
	says("")
	if found := one.found(); len(found.Missed) > 0 || time.Since(found.Heard[lap]) > time.Minute ||
		found.Told != one.gives() {
		t.Fatalf("it keeps %+v", found)
	}
}

// TestSaysWhyNothingComes is a device that is there, and whose folder does not arrive.
func TestSaysWhyNothingComes(t *testing.T) {
	t.Parallel()

	for name, story := range map[string]struct {
		does func(desk, lap *pc)
		says string
	}{
		"another key": {func(desk, lap *pc) {
			content := desk.device.Read(device.Place(lap.part.Name))
			desk.device.Write(device.Place(lap.part.Name),
				strings.Replace(content, lap.device.Key, trial.New(t).Key, 1))
			desk.signs("another key")
		}, "Host key verification failed."},
		"a history begun anew":    {func(_, lap *pc) { lap.gets("fresh") }, ""},
		"a file that Git refuses": {func(_, lap *pc) { lap.gets(".git") }, "fatal: "},
		"no room":                 {func(desk, _ *pc) { desk.holds(1 << 30) }, "holds 1 GiB"},
		"a last room":             {func(desk, _ *pc) { desk.holds(1<<30 - 1<<20) }, ""},
		"no history yet": {func(_, lap *pc) {
			lap.device.Git("update-ref", "-d", shared)
			trial.Fill(lap.tb, lap.device.State, map[string]string{"let-in": ""})
		}, ""},
		"no answer": {func(_, lap *pc) { lap.mute.Store(true) }, ""},
		"a key put out": {func(desk, lap *pc) {
			lap.device.Delete(device.Place(desk.part.Name))
			lap.device.Write(device.Place(bed), lap.device.Read(device.Place(lap.part.Name)))
			lap.signs("desk is lost")
		}, "Permission denied (publickey)."},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			pcs := house(t, desk, lap)
			pcs[desk].visits()
			story.does(pcs[desk], pcs[lap])
			pcs[desk].visited(
				2*time.Hour,
				map[string]time.Time{lap: time.Now().Add(-2 * time.Hour)},
			)
			begun := time.Now()
			pcs[desk].visits()
			failed := pcs[desk].found().Failed[lap]
			if (failed == "") != (story.says == "") || !strings.Contains(failed, story.says) {
				t.Errorf("it says %q", failed)
			}
			if took := time.Since(begun); took > 9*time.Second {
				t.Errorf("it waits %v", took)
			}
			said, err := pcs[desk].Notices(t.Context())
			if err != nil || (len(said) > 0) != (story.says != "") {
				t.Errorf("the owner reads %+v: %v", said, err)
			}
			if name == "a history begun anew" && pcs[desk].has(lap) != pcs[lap].gives() {
				t.Error("desk stays with the history of before")
			}
		})
	}
}

// TestADeviceThatJustLeftIsMissed is one that the kernel still calls present.
func TestADeviceThatJustLeftIsMissed(t *testing.T) {
	t.Parallel()

	pcs := house(t, desk, lap)
	one := pcs[desk]
	one.visits()
	heard := one.found().Heard[lap]
	pcs[lap].closes()
	defer pcs[lap].opens()

	one.calls(lap)
	if err := one.Visit(t.Context(), &meet.Meeting{}); err != nil {
		t.Fatal(err)
	}
	found := one.found()
	if !found.Heard[lap].Equal(heard) || !slices.Equal(found.Missed, []string{lap}) {
		t.Fatalf("it keeps %+v", found)
	}
	if said, err := one.Notices(t.Context()); err != nil || len(said) > 0 {
		t.Fatalf("the owner reads %+v: %v", said, err)
	}
}

// TestVisitsWhoIsHereBehindTheTunnel is a door of a device that the call did not find,
// then a tunnel that is not there, then one that is.
func TestVisitsWhoIsHereBehindTheTunnel(t *testing.T) {
	t.Parallel()

	pcs := house(t, desk, lap)
	one := pcs[desk]
	visit := func() {
		t.Helper()

		if err := one.Visit(t.Context(), &meet.Meeting{}); err != nil {
			t.Fatal(err)
		}
	}
	one.calls()
	visit()
	if found := one.found(); one.has(lap) != "" || !slices.Equal(found.Missed, []string{lap}) {
		t.Fatalf("it visits who is not here, or keeps %+v", found)
	}
	one.calls(lap)
	one.Interface = "none"
	visit()
	said, err := one.Notices(t.Context())
	if err != nil || one.has(lap) != "" || len(said) != 1 || said[0].Kind != notice.Failed {
		t.Fatalf("with no tunnel it says %+v: %v", said, err)
	}
	one.Interface = "lo"
	trial.Fill(t, one.Root, map[string]string{"sys/class/net/lo/type": ""})
	visit()
	if said, err = one.Notices(t.Context()); err != nil || one.has(lap) == "" || len(said) > 0 {
		t.Fatalf("in the tunnel it says %+v: %v", said, err)
	}
}

// TestAStoppedVisitIsNoVisit is a machine that turns off in the middle.
func TestAStoppedVisitIsNoVisit(t *testing.T) {
	t.Parallel()

	pcs := house(t, desk, lap)
	pcs[lap].mute.Store(true)
	pcs[desk].calls(lap)
	ctx, stop := context.WithTimeout(t.Context(), time.Second)
	defer stop()

	if err := pcs[desk].Visit(ctx, &meet.Meeting{}); err == nil {
		t.Fatal("it says nothing")
	}
	if _, err := os.Stat(filepath.Join(pcs[desk].device.State, "visits.json")); err == nil {
		t.Fatal("what it did not tell counts as told")
	}
}

// TestAVisitThatWaitsStaysWhole is a device that comes with news before a visit of this
// one begins: this one still tells its own.
func TestAVisitThatWaitsStaysWhole(t *testing.T) {
	t.Parallel()

	pcs := house(t, desk, lap)
	if err := pcs[desk].Ask(t.Context()); err != nil {
		t.Fatal(err)
	}
	pcs[lap].visits()
	if asked := pcs[desk].asks(); asked == nil || asked.Back {
		t.Fatalf("desk asks %+v", asked)
	}
}

// TestTellsSshdAllThatItNeeds is each word of the program that answers a device.
//
//nolint:paralleltest // It sets PATH.
func TestTellsSshdAllThatItNeeds(t *testing.T) {
	one := house(t, desk, lap)[desk]
	room := t.TempDir()
	stand := trial.Stand(t, "sshd", "../trial/testdata/stand", "echo \"$*\"\n")
	hear := exec.CommandContext(t.Context(), os.Args[0])
	hear.Env = append(os.Environ(), "ROLE=hear", "ROOM="+room, "PATH="+filepath.Dir(stand)+":"+
		os.Getenv("PATH"), "PART="+filepath.Join(one.device.State, "part.json"))
	said, err := hear.Output()
	if err != nil {
		t.Fatal(err)
	}
	words := strings.ReplaceAll(string(said), room, "ROOM")
	words = regexp.MustCompile("ForceCommand=.* -o HostKey=").
		ReplaceAllString(words, "ForceCommand=GIVES -o HostKey=")
	want := "-i -e -f /dev/null -o AuthenticationMethods=publickey " +
		"-o AuthorizedKeysFile=ROOM/known -o ClientAliveInterval=5 -o ForceCommand=GIVES " +
		"-o HostKey=ROOM/own.pub -o HostKeyAgent=" + one.device.Agent +
		" -o KbdInteractiveAuthentication=no -o PidFile=none -o StrictModes=no -o UseDNS=no " +
		"-o UsePAM=no -o KexAlgorithms=mlkem768x25519-sha256 -o PasswordAuthentication=no\n"
	if words != want {
		t.Fatalf("sshd gets\n%s\nand not\n%s", words, want)
	}
}

// TestReadsARequestAlone is what a program of the person may put in its place.
func TestReadsARequestAlone(t *testing.T) {
	t.Parallel()

	folder := t.TempDir()
	trial.Fill(t, folder, map[string]string{"right": `{ "peers": ["a"] }`, "secret": "root:x\n"})
	if err := os.Symlink("right", filepath.Join(folder, "link")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(folder, "pipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	if read, err := meet.Asked(filepath.Join(folder, "right")); err != nil || len(read.Peers) != 1 {
		t.Fatalf("a request reads %+v: %v", read, err)
	}
	for _, name := range []string{"link", "pipe", "secret"} {
		read, err := meet.Asked(filepath.Join(folder, name))
		if err == nil || strings.Contains(err.Error(), "'r'") {
			t.Errorf("%s reads %+v: %v", name, read, err)
		}
	}
}

// TestSaysWhomItCannotMeet is each file that names no device to meet: the others are met.
func TestSaysWhomItCannotMeet(t *testing.T) {
	t.Parallel()

	pcs := house(t, desk, lap)
	one := pcs[desk]
	rest := `"signs": "` + one.device.Key + `", "version": 1 }`
	key := `{ "meets": "` + places()[bed].meets + `", `
	for name, content := range map[string]string{
		"a b":   key + `"person": "` + person(t) + `", ` + rest,
		"ghost": key + `"person": "ghost", ` + rest,
		"guest": key + rest, "new": `{ "version": 2 }`, "stick": `{ ` + rest,
	} {
		one.device.Write(device.Place(name), content)
	}
	one.signs("some devices")
	one.visits()
	if one.has(lap) == "" || one.has("ghost")+one.has("guest")+one.has("new") != "" {
		t.Fatal("desk took nothing from lap, or something from who is not there")
	}
	said, err := one.Notices(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	texts := make([]string, 0, len(said))
	for _, wrong := range said {
		texts = append(
			texts,
			string(wrong.Kind)+", "+strings.Join(wrong.Files, " ")+": "+wrong.Text,
		)
	}
	if !slices.Equal(texts, []string{
		"silent, devices/a b.json: This machine cannot meet a b: no machine has such a name",
		"silent, devices/ghost.json: This machine meets ghost, but devices/ghost.json says that " +
			"ghost uses it, who is not in people/",
		"silent, devices/guest.json: This machine cannot meet guest: devices/guest.json, person: " +
			"it is no login name",
		"silent, devices/new.json: This machine cannot meet new: devices/new.json has version 2: " +
			"this monadOS does not know its version: update this machine first",
		"silent, devices/ghost.json: " + never("ghost"),
	}) {
		t.Fatalf("it says\n%s", strings.Join(texts, "\n"))
	}
}

// TestARequestStartsOneVisit is the file that a unit waits for: gone before the visit, or
// it would start it again and again.
func TestARequestStartsOneVisit(t *testing.T) {
	t.Parallel()

	state := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		for _, asked := range []struct {
			files map[string]string
			waits time.Duration
		}{
			{},
			{files: map[string]string{"meeting.json": "half"}},
			{files: map[string]string{"meeting.json/stays": ""}, waits: time.Minute},
		} {
			trial.Fill(t, state, asked.files)
			begun := time.Now()
			_, err := meet.Begin(t.Context(), state)
			if took := time.Since(begun); err == nil || took != asked.waits {
				t.Errorf("of %v it says %v, after %v", asked.files, err, took)
			}
		}
	})
}

// visits is what a visit writes.
type visits struct {
	Failed map[string]string    `json:"failed"`
	Heard  map[string]time.Time `json:"heard"`
	Told   string               `json:"told"`
	Missed []string             `json:"missed"`
}

// part is what the program behind a door needs, to be the same device.
type part struct {
	Name   string       `json:"name"`
	Device trial.Device `json:"device"`
	Port   int          `json:"port"`
}

func (part *part) meet(ctx context.Context) (*meet.Meet, error) {
	kept, err := history.Open(ctx, part.Device.Settings(part.Name, "git"))

	return &meet.Meet{
		Address: func(public string) string {
			for _, where := range places() {
				if where.meets == public {
					return where.address
				}
			}

			return ""
		},
		Agent: part.Device.Agent, Called: filepath.Join(part.Device.State, "called.json"),
		History: kept, Host: part.Name, Key: part.Device.Key, Port: part.Port,
		Root: filepath.Join(part.Device.State, "root"), Run: part.Device.State,
		State: part.Device.State,
	}, err
}

// pc is a device among the others. Its cut ends each connection after so many bytes, as a
// cable does; mute, it lets each wait.
type pc struct {
	*meet.Meet

	device *trial.Device
	door   net.Listener
	tb     testing.TB
	part   part
	cut    atomic.Int64
	mute   atomic.Bool
}

func (one *pc) asks() *meet.Meeting {
	content, err := os.ReadFile(filepath.Join(one.device.State, "meeting.json"))
	if err != nil {
		return nil
	}
	asked := &meet.Meeting{}
	if err = json.Unmarshal(content, asked); err != nil {
		one.tb.Fatal(err)
	}

	return asked
}

// at is where another device answers.
func (one *pc) at(name string) string {
	return net.JoinHostPort(places()[name].address, strconv.Itoa(one.part.Port))
}

// calls is what the call before a visit leaves: whom it looked for on the cable, and who
// is here.
func (one *pc) calls(here ...string) {
	one.tb.Helper()

	called := tunnel.Called{Links: make(map[string]*tunnel.Asked)}
	for _, name := range here {
		called.Here = append(called.Here, places()[name].meets)
	}
	links, err := tunnel.Links(one.Root)
	if err != nil {
		one.tb.Fatal(err)
	}
	for _, link := range links {
		asked := &tunnel.Asked{Ups: link.Ups}
		for _, where := range places() {
			asked.Whom = append(asked.Whom, where.meets)
		}
		called.Links[link.Name] = asked
	}
	one.keeps("called.json", called)
}

func (one *pc) closes() {
	one.tb.Helper()

	if err := one.door.Close(); err != nil {
		one.tb.Error(err)
	}
}

// found is what the visits keep.
func (one *pc) found() *visits {
	one.tb.Helper()

	found := &visits{}
	content, err := os.ReadFile(filepath.Join(one.device.State, "visits.json"))
	if err == nil {
		err = json.Unmarshal(content, found)
	}
	if err != nil {
		one.tb.Fatal(err)
	}

	return found
}

// gets is a history begun anew, with one more file of that name.
func (one *pc) gets(file string) {
	one.tb.Helper()

	tree := exec.CommandContext(one.tb.Context(), "git", "-C", one.device.Folder, "mktree")
	tree.Stdin = strings.NewReader(one.device.Git("ls-tree", shared) + "\n100644 blob " +
		one.device.Git("rev-parse", shared+":machine") + "\t" + file + "\n")
	made, err := tree.Output()
	if err != nil {
		one.tb.Fatal(err)
	}
	one.device.Git("update-ref", shared,
		one.device.Git("commit-tree", "-m", "anew", strings.TrimSpace(string(made))))
}

// git is what Git answers the device, on another one.
func (one *pc) git(name string, words ...string) string {
	address := "ssh://" + person(one.tb) + "@" + one.at(name) + "/news/none"
	for at, word := range words {
		words[at] = strings.Replace(word, "URL", address, 1)
	}
	git := exec.CommandContext(one.tb.Context(), "git", words...)
	git.Dir = one.device.Folder
	git.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
		"GIT_SSH_COMMAND=ssh "+strings.Join(one.ssh(), " "))

	return answer(git)
}

// gives is the last change that the others are given.
func (one *pc) gives() string { return one.device.Git("rev-parse", shared) }

// goes is the two units of a visit that was asked for: the call finds each open door.
func (one *pc) goes() {
	one.tb.Helper()

	var here []string
	for name := range places() {
		door, err := (&net.Dialer{}).DialContext(one.tb.Context(), "tcp", one.at(name))
		if err == nil {
			here = append(here, name)
			if err = door.Close(); err != nil {
				one.tb.Fatal(err)
			}
		}
	}
	one.calls(here...)
	asked, err := meet.Begin(one.tb.Context(), one.device.State)
	if err == nil {
		err = one.Visit(one.tb.Context(), asked)
	}
	if err != nil {
		one.tb.Fatal(err)
	}
}

// has is the last change of another device that this one took, or nothing.
func (one *pc) has(name string) string {
	return one.device.Git("for-each-ref", "--format=%(objectname)", "refs/devices/"+name)
}

// hears is the program behind the door, for one that comes.
func (one *pc) hears(comes net.Conn) error {
	ctx, stop := context.WithCancel(one.tb.Context())
	defer stop()

	if one.mute.Load() {
		<-ctx.Done()

		return ctx.Err()
	}
	room, err := os.MkdirTemp(one.device.State, "room-*")
	if err != nil {
		return err
	}
	hear := exec.CommandContext(ctx, os.Args[0])
	hear.Env = append(os.Environ(), "ROLE=hear", "ROOM="+room,
		"PART="+filepath.Join(one.device.State, "part.json"))
	hear.Stdin = comes
	gives, err := hear.StdoutPipe()
	if err == nil {
		err = hear.Start()
	}
	if err != nil {
		return err
	}
	_, err = io.CopyN(comes, gives, one.cut.Load())
	stop()

	return errors.Join(err, hear.Wait())
}

// holds is a history that takes so much more room.
func (one *pc) holds(bytes int64) {
	one.tb.Helper()

	large := filepath.Join(one.device.State, "history", "large")
	if err := errors.Join(os.WriteFile(large, nil, 0o600), os.Truncate(large, bytes)); err != nil {
		one.tb.Fatal(err)
	}
}

func (one *pc) keeps(file string, what any) {
	one.tb.Helper()

	content, err := json.Marshal(what)
	if err != nil {
		one.tb.Fatal(err)
	}
	trial.Fill(one.tb, one.device.State, map[string]string{file: string(content)})
}

// keyOf is the key of a device, by what this one holds of it.
func (one *pc) keyOf(name string) string {
	one.tb.Helper()

	other, err := device.Read(device.Place(name), []byte(one.device.Read(device.Place(name))))
	if err != nil {
		one.tb.Fatal(err)
	}

	return other.Key()
}

// links are the addresses that the kernel lists.
func (one *pc) links(addresses string) {
	one.tb.Helper()

	trial.Fill(one.tb, filepath.Join(one.device.State, "root"), map[string]string{
		"proc/net/if_inet6":                   addresses,
		"sys/class/net/eth0/carrier":          "1\n",
		"sys/class/net/eth0/carrier_up_count": "1\n",
		"sys/class/net/eth0/device/vendor":    "",
		"sys/class/net/eth0/type":             "1\n",
	})
}

// opens hears the others at the door of the device.
func (one *pc) opens() {
	one.tb.Helper()

	one.keeps("part.json", &one.part)
	kept, err := one.part.meet(one.tb.Context())
	if err != nil {
		one.tb.Fatal(err)
	}
	door := listen(one.tb, one.at(one.part.Name))
	one.Meet, one.door = kept, door

	go func() {
		for comes, closed := door.Accept(); closed == nil; comes, closed = door.Accept() {
			go func() {
				log.Println(one.part.Name, "heard:", errors.Join(one.hears(comes), comes.Close()))
			}()
		}
	}()
}

// signs is a look that gives the others what the folder holds.
func (one *pc) signs(subject string) {
	one.tb.Helper()

	here, err := one.History.Here(one.tb.Context())
	if err != nil {
		one.tb.Fatal(err)
	}
	tips, err := one.History.Tips(one.tb.Context())
	if err != nil {
		one.tb.Fatal(err)
	}
	if _, err = one.History.Sign(one.tb.Context(), tips, here, subject); err != nil {
		one.tb.Fatal(err)
	}
}

// ssh is the words that enter another device with the key of this one.
func (one *pc) ssh() []string {
	one.tb.Helper()

	trial.Fill(one.tb, one.device.State, map[string]string{"ssh.pub": one.device.Key})

	return []string{
		"-F", "none", "-o", "BatchMode=yes", "-o", "IdentityAgent=" + one.device.Agent,
		"-o", "IdentityFile=" + filepath.Join(one.device.State, "ssh.pub"), "-o", "LogLevel=ERROR",
		"-o", "StrictHostKeyChecking=no", "-o", "UserKnownHostsFile=/dev/null",
	}
}

// types is what another device answers to words typed on this one.
func (one *pc) types(name string, words ...string) string {
	ctx, stop := context.WithTimeout(one.tb.Context(), 10*time.Second)
	defer stop()

	return answer(exec.CommandContext(ctx, "ssh", slices.Concat(one.ssh(), []string{
		"-p", strconv.Itoa(one.part.Port), person(one.tb) + "@" + places()[name].address,
	}, words)...))
}

// visited is a last visit of so long ago, that missed lap.
func (one *pc) visited(ago time.Duration, heard map[string]time.Time) {
	one.tb.Helper()

	one.keeps("visits.json", map[string]any{
		"at": time.Now().Add(-ago), "heard": heard, "missed": []string{lap}, "told": one.gives(),
	})
}

// visits is the two units that follow a look.
func (one *pc) visits() {
	one.tb.Helper()

	if err := one.Ask(one.tb.Context()); err != nil {
		one.tb.Fatal(err)
	}
	if one.asks() == nil {
		one.tb.Fatal("it asks for no visit")
	}
	one.goes()
}

// answer is what a program says, and how it fails.
func answer(run *exec.Cmd) string {
	said, err := run.CombinedOutput()
	if err != nil {
		return string(said) + err.Error()
	}

	return string(said)
}

// house is some devices that know each other, each with a change of its own. It holds its port
// until the end, so that no other house gets it.
func house(t *testing.T, names ...string) map[string]*pc {
	t.Helper()

	free := listen(t, "127.0.0.1:0")
	port := netip.MustParseAddrPort(free.Addr().String()).Port()
	t.Cleanup(func() {
		if err := free.Close(); err != nil {
			t.Error(err)
		}
	})

	pcs := make(map[string]*pc)
	for _, name := range names {
		owner := trial.New(t)
		pcs[name] = &pc{
			device: owner,
			part:   part{Device: *owner, Name: name, Port: int(port)},
			tb:     t,
		}
		pcs[name].cut.Store(math.MaxInt64)
	}
	for name, one := range pcs {
		one.device.Write("flake.nix", "{ }\n")
		one.device.Write("machine", name+"\n")
		one.device.Write("people/"+person(t)+"/person.nix", "{ }\n")
		for _, other := range pcs {
			content, err := (&device.Device{
				Meets: places()[other.part.Name].meets, Person: person(t), Signs: other.device.Key,
			}).Content()
			if err != nil {
				t.Fatal(err)
			}
			one.device.Write(device.Place(other.part.Name), string(content))
		}
		one.links("")
		one.opens()
		t.Cleanup(one.closes)
		one.signs("the first of " + name)
	}

	return pcs
}

func listen(tb testing.TB, address string) net.Listener {
	tb.Helper()

	door, err := (&net.ListenConfig{}).Listen(tb.Context(), "tcp", address)
	if err != nil {
		tb.Fatal(err)
	}

	return door
}

// never is what the owner of desk reads of a device that it never heard.
func never(name string) string {
	return "This machine has never heard " + name + ". Turn it on, on the same network, and type " +
		"here: sudo monad-folder let-in"
}

func person(tb testing.TB) string {
	tb.Helper()

	who, err := user.Current()
	if err != nil {
		tb.Fatal(err)
	}

	return who.Username
}

// places is where each device answers, and the key that the others meet it by.
func places() map[string]struct{ address, meets string } {
	return map[string]struct{ address, meets string }{
		bed:  {"127.0.0.4", "YmVkIGJlZCBiZWQgYmVkIGJlZCBiZWQgYmVkIGJlZCA="},
		desk: {"127.0.0.2", "ZGVzayBkZXNrIGRlc2sgZGVzayBkZXNrIGRlc2sgZGU="},
		lap:  {"127.0.0.3", "bGFwIGxhcCBsYXAgbGFwIGxhcCBsYXAgbGFwIGxhcCA="},
	}
}

func play(ctx context.Context, role string) error {
	if role == "server" {
		return serves()
	}
	behind, file := &part{}, os.Getenv("PART")
	content, err := os.ReadFile(file)
	if err == nil {
		err = json.Unmarshal(content, behind)
	}
	if err != nil {
		return err
	}
	one, err := behind.meet(ctx)
	if err != nil {
		return err
	}
	if role == "give" {
		return one.Give(ctx, os.Getenv("SSH_ORIGINAL_COMMAND"))
	}

	return one.Hear(ctx, "ROLE=give PART="+file+" PATH="+os.Getenv("PATH")+" "+os.Args[0],
		os.Getenv("ROOM"))
}
