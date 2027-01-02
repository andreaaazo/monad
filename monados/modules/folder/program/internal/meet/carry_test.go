// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx // Names and fixtures are the specification.
package meet_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/meet"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	secret = "the name of my first machine"
	mebi   = 1 << 20
	r2d2   = "r2d2"
)

// TestTwoDevicesNeverOnTogether is the way of a change by a server, which reads none of it.
func TestTwoDevicesNeverOnTogether(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	pcs[desk].device.Write("machine", secret)
	pcs[desk].signs("a change")
	pcs[desk].rounds()
	pcs[lap].rounds()
	if tip := pcs[lap].has(desk); tip != pcs[desk].gives() {
		t.Fatalf("lap has %q of desk", tip)
	}
	pcs[lap].device.Write("machine", secret+", changed")
	pcs[lap].signs("another change")
	pcs[lap].rounds()
	pcs[desk].later(11 * time.Minute)
	pcs[desk].rounds()
	if tip := pcs[desk].has(lap); tip != pcs[lap].gives() {
		t.Fatalf("desk has %q of lap", tip)
	}
	if files := server.files(); len(files) != 2 {
		t.Fatalf("of two devices the server holds %v", files)
	}
	for name, content := range server.files() {
		for _, word := range []string{
			secret, device.Place(desk), device.Place(lap), "flake.nix", person(t),
		} {
			if strings.Contains(name, word) || strings.Contains(content, word) {
				t.Errorf("the server reads %q", word)
			}
		}
	}
}

// TestARoundIsAskedOnlyForANeed is each thing that starts one, and nothing else.
func TestARoundIsAskedOnlyForANeed(t *testing.T) {
	t.Parallel()

	pcs, _ := served(t, desk, lap)
	one := pcs[desk]
	way := one.by.Way
	asks := func(when string, want bool) {
		t.Helper()

		err := one.by.Ask(t.Context())
		file := filepath.Join(one.Run, "carry.json")
		if _, asked := os.Stat(file); err != nil || (asked == nil) != want {
			t.Fatalf("%s, that it asks for a round is not %v: %v", when, want, err)
		}
		if removed := os.Remove(file); want && removed != nil {
			t.Fatal(removed)
		}
	}
	one.by.Way = func(context.Context, string) bool { return false }
	asks("with no way to the server", false)
	one.by.Way = way
	asks("at first", true)
	one.rounds()
	asks("after a round", false)
	one.device.Write("machine", "desk, changed\n")
	one.signs("a change")
	asks("after a change", true)
	one.rounds()
	for _, passed := range []struct {
		time time.Duration
		asks bool
	}{{9 * time.Minute, false}, {2 * time.Minute, true}, {-20 * time.Minute, true}} {
		one.later(passed.time)
		asks("after more "+passed.time.String(), passed.asks)
	}
	one.device.Delete(device.Place(r2d2))
	one.signs("no server")
	asks("with no server", false)
}

// TestAServerAwayIsAskedForAReason is one that a strange network would know this machine by: what
// starts a round for it. A card that comes and goes starts one each ten minutes at most.
func TestAServerAwayIsAskedForAReason(t *testing.T) {
	t.Parallel()

	one := away(t)
	one.asks("at first", true)
	one.asks("after a round", false)
	one.later(5 * time.Hour)
	one.asks("after five hours", false)
	one.later(2 * time.Hour)
	one.asks("after seven", true)
	for _, ups := range []string{"2", "3"} {
		trial.Fill(t, one.Root, map[string]string{
			"sys/class/net/eth0/carrier_up_count": ups + "\n",
		})
		one.asks("on another network, just after a visit", false)
		one.later(11 * time.Minute)
		one.asks("on another network", true)
	}
	one.later(11 * time.Minute)
	one.asks("still there", false)
	one.device.Write("machine", "desk, changed\n")
	one.signs("a change")
	one.asks("after a change", true)
	if err := os.Remove(filepath.Join(one.Run, "carried")); err != nil {
		t.Fatal(err)
	}
	one.asks("after a start", true)
	if err := os.RemoveAll(filepath.Join(one.Root, "proc")); err != nil {
		t.Fatal(err)
	}
	one.device.Write("machine", "desk, changed again\n")
	one.signs("another change")
	one.asks("after a change, with no IPv6", true)
}

// TestWhatDidNotReachAServerAwayIsNotLeft is each way for a visit to end before the server has all:
// it is asked again after ten minutes, and not at each look. No part of it runs beside another, as
// a stand-in takes the place of age.
func TestWhatDidNotReachAServerAwayIsNotLeft(t *testing.T) {
	programs := os.Getenv("PATH")
	t.Setenv("PATH", programs)
	for why, fails := range map[string]func(one *carries, stops func()){
		"it does not answer": func(one *carries, _ func()) { one.by.Door.Port = 1 },
		"the disk is nearly full": func(one *carries, _ func()) {
			one.by.Door.Port = 1
			one.leaves(0)
		},
		"the round is stopped": func(one *carries, stops func()) {
			one.by.Way = func(context.Context, string) bool {
				stops()

				return true
			}
		},
		"the folder is not sealed": func(*carries, func()) {
			broken := trial.Stand(t, "age", "../trial/testdata/stand", "exit 1\n")
			t.Setenv("PATH", filepath.Dir(broken)+":"+programs)
		},
	} {
		one := away(t)
		one.asks("at first", true)
		one.device.Write("machine", "desk, changed\n")
		one.signs("a change")
		port, way := one.by.Door.Port, one.by.Way
		ctx, stops := context.WithCancel(t.Context())
		fails(one, stops)
		err := one.by.Round(ctx)
		isOurs := why == "the round is stopped" || why == "the folder is not sealed"
		if isOurs != (err != nil) {
			t.Errorf("when %s the round ends with %v", why, err)
		}
		stops()
		t.Setenv("PATH", programs)
		one.by.Door.Port, one.by.Way = port, way
		one.leaves(1 << 30)
		one.asks("when "+why+", at the next look", false)
		one.later(11 * time.Minute)
		one.asks("when "+why+", after ten minutes", true)
		one.later(5 * time.Hour)
		one.asks("when "+why+", once it is mended", false)
	}
}

// TestARoundThatIsStoppedIsMadeAgain is one with nothing new to leave: what the others left waits.
func TestARoundThatIsStoppedIsMadeAgain(t *testing.T) {
	t.Parallel()

	one := away(t)
	one.asks("at first", true)
	one.later(7 * time.Hour)
	ctx, stops := context.WithCancel(t.Context())
	way := one.by.Way
	one.by.Way = func(context.Context, string) bool {
		stops()

		return true
	}
	if err := one.by.Round(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("the round ends with %v: the test tries nothing", err)
	}
	one.by.Way = way
	one.later(11 * time.Minute)
	one.asks("after ten minutes", true)
}

// TestARoundForOneLeavesTheOthersAlone is a server at home that is due, beside one away that is
// not, and then a machine with no way to any.
func TestARoundForOneLeavesTheOthersAlone(t *testing.T) {
	t.Parallel()

	pcs, home := served(t, desk, lap)
	one := pcs[desk]
	there := one.beside(home)
	one.by.Far = func(address string) bool { return strings.HasPrefix(there.at, address+":") }
	one.links(wired)
	one.onAir()
	one.rounds()
	for _, want := range []struct {
		way         bool
		home, there int
	}{{true, 1, 0}, {false, 0, 0}} {
		home.empties()
		there.empties()
		one.later(11 * time.Minute)
		one.by.Way = func(context.Context, string) bool { return want.way }
		one.rounds()
		if len(home.names()) != want.home || len(there.names()) != want.there {
			t.Errorf("with a way %v, home has %v and the other %v", want.way, home.names(),
				there.names())
		}
	}
}

// TestWhatDidNotComeFromAServerAwayIsAskedSoon is a server that goes before it gives what another
// device left, beside one that gives all: after ten minutes the first alone is visited again.
func TestWhatDidNotComeFromAServerAwayIsAskedSoon(t *testing.T) {
	t.Parallel()

	pcs, whole := served(t, desk, lap)
	one := pcs[desk]
	pcs[lap].rounds()
	goes := one.beside(whole)
	for name, content := range whole.files() {
		goes.Write(name, content)
	}
	one.by.Far = func(string) bool { return true }
	one.links(wired)
	one.onAir()
	goes.closes()
	goes.most = 2
	goes.opens(one.device.Key)
	one.asks("at first", true)
	whole.empties()
	goes.closes()
	goes.most = 0
	goes.opens(one.device.Key)
	one.later(11 * time.Minute)
	one.asks("after ten minutes", true)
	if len(whole.names()) > 0 || one.has(lap) == "" {
		t.Errorf("the one that gave all has %v, and desk %q of lap", whole.names(), one.has(lap))
	}
	one.later(11 * time.Minute)
	one.asks("once all of it came", false)
}

// TestAFaultWhileAFileComesIsAskedSoon is a round of a server away in which one call of a program
// fails, among the last ones, by which the file of another device comes: it is there ten minutes
// later.
func TestAFaultWhileAFileComesIsAskedSoon(t *testing.T) { //nolint:paralleltest // It sets PATH.
	const last, step = 15, 3

	faulty := breaks(t)
	pcs, _ := served(t, desk, lap)
	one, other := pcs[desk], pcs[lap]
	one.by.Far = func(string) bool { return true }
	one.links(wired)
	one.onAir()
	one.rounds()
	roundWith := func(fault int) int {
		other.device.Write("machine", "lap, before fault "+strconv.Itoa(fault)+"\n")
		other.signs("a change")
		other.rounds()
		one.later(25 * time.Hour)

		return faulty(fault, func() { t.Logf("fault %d: %v", fault, one.by.Round(t.Context())) })
	}
	made := roundWith(0)
	for fault := made - last; fault <= made; fault += step {
		roundWith(fault)
		if one.has(lap) == other.gives() {
			continue
		}
		one.later(11 * time.Minute)
		one.asks("after a fault in the call "+strconv.Itoa(fault), true)
		if one.has(lap) != other.gives() {
			t.Errorf("after a fault in the call %d the file does not come", fault)
		}
	}
}

// TestWhatThisMachineLackedIsAskedSoon is one with no key for longer than a file has tries, whose
// server is away: once it has its key again, what was left there comes ten minutes later.
func TestWhatThisMachineLackedIsAskedSoon(t *testing.T) {
	t.Parallel()

	pcs, _ := served(t, desk, lap)
	one := pcs[desk]
	one.by.Far = func(string) bool { return true }
	one.links(wired)
	one.onAir()
	pcs[lap].rounds()
	key := one.by.Opens
	one.by.Opens = nil
	for range 4 {
		one.asks("with no key", true)
		one.later(11 * time.Minute)
	}
	one.by.Opens = key
	one.asks("once it has its key", true)
	one.took(pcs[lap], "once it has its key")
	one.later(11 * time.Minute)
	one.asks("once all of it came", false)
}

// TestNoiseOnAServerAwayBringsFewVisits is a stolen device that leaves another file that does not
// open each time: on any network it would have this machine show itself at each ten minutes.
func TestNoiseOnAServerAwayBringsFewVisits(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	one := pcs[desk]
	one.by.Far = func(string) bool { return true }
	one.links(wired)
	one.onAir()
	one.rounds()
	one.later(7 * time.Hour)
	leaves := func(noise string) {
		server.Write(digest(pcs[lap].device.Key)[:32]+"-"+digest(noise), noise)
	}
	for visit := range 6 {
		leaves("noise " + strconv.Itoa(visit))
		one.asks("with new noise, visit "+strconv.Itoa(visit), visit < 4)
		one.later(11 * time.Minute)
	}
	one.later(25 * time.Hour)
	leaves("noise of another day")
	one.asks("a day later", true)
	one.later(11 * time.Minute)
	one.asks("a day later, once more", true)
}

// TestAServerAwayThatIsFullGetsFewVisits is one whose disk a stolen device filled, after it took
// the file of this one away: nothing can be left there, and it is not asked at each ten minutes.
func TestAServerAwayThatIsFullGetsFewVisits(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	one := pcs[desk]
	one.by.Far = func(string) bool { return true }
	one.links(wired)
	one.onAir()
	server.does = "internal-sftp -P write -d " + server.Folder
	for visit := range 6 {
		one.asks("of a full server, visit "+strconv.Itoa(visit), visit < 4)
		one.later(11 * time.Minute)
	}
	server.does = "internal-sftp -d " + server.Folder
	one.later(6 * time.Hour)
	one.asks("six hours after the last visit", true)
	if len(server.names()) != 1 {
		t.Errorf("once it has room again it has %v", server.names())
	}
}

// TestARoundThatIsKilledIsMadeAgain is one with nothing new to leave, by what its disk holds while
// it goes on: a kill there leaves that.
func TestARoundThatIsKilledIsMadeAgain(t *testing.T) {
	one := away(t)
	one.asks("at first", true)
	one.later(7 * time.Hour)
	kept := filepath.Join(one.device.State, "carried.json")
	then := filepath.Join(t.TempDir(), "then")
	stand := trial.Stand(t, "prlimit", "../trial/testdata/stand",
		"cp '"+kept+"' '"+then+"'\nexit 255\n")
	programs := os.Getenv("PATH")
	t.Setenv("PATH", filepath.Dir(stand)+":"+programs)
	one.rounds()
	t.Setenv("PATH", programs)
	content, err := os.ReadFile(then) //nolint:gosec // It is the one of this test.
	if err == nil {
		err = os.WriteFile(kept, content, 0o600)
	}
	if err != nil {
		t.Fatal(err)
	}
	one.later(11 * time.Minute)
	one.asks("after ten minutes", true)
}

// TestADiskThatKeepsNothingStartsNoRoundAtEachLook is what a round found, which is not written.
func TestADiskThatKeepsNothingStartsNoRoundAtEachLook(t *testing.T) {
	t.Parallel()

	one := away(t)
	if err := os.Mkdir(filepath.Join(one.device.State, "carried.json"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := one.by.Round(t.Context()); err == nil {
		t.Fatal("the round ends well: the test tries nothing")
	}
	one.asks("at the next look", false)
}

// TestAServerOutOfReachKeepsItsTurn is one away that has no way yet when the machine starts, and
// when it has something new: the one at home gets its visit, and that one its own once there is a
// way.
func TestAServerOutOfReachKeepsItsTurn(t *testing.T) {
	t.Parallel()

	const there = "127.9.9.9"

	one := away(t)
	one.by.Far = func(address string) bool { return address == there }
	way, isThere := one.by.Way, false
	one.by.Way = func(ctx context.Context, address string) bool {
		return way(ctx, address) || isThere && address == there
	}
	content, err := (&device.Device{Address: there, Identity: one.device.Key}).Content()
	if err != nil {
		t.Fatal(err)
	}
	one.device.Write(device.Place("vader"), string(content))
	one.signs("a server away")
	for _, when := range []string{"at the start", "after a change"} {
		isThere = false
		one.asks(when+", of the one at home", true)
		one.asks(when+", with no way to the other", false)
		isThere = true
		one.asks(when+", once there is a way", true)
		one.asks(when+", after it", false)
		one.device.Write("machine", when+"\n")
		one.signs("a change")
	}
}

// TestOnACableAloneAServerAwayIsAskedEachTime is a machine of which only the network at home knows,
// so it learns as soon as before who was put out. One whose radio is on a network asks less, also
// beside a cable, and with no IPv6.
func TestOnACableAloneAServerAwayIsAskedEachTime(t *testing.T) {
	t.Parallel()

	const radio = "sys/class/net/wlan0/"
	for name, story := range map[string]struct {
		files   map[string]string
		less    string
		isAsked bool
	}{
		"a cable": {isAsked: true},
		"a radio on no network": {
			files: map[string]string{radio + "carrier": "0\n"}, isAsked: true,
		},
		"a radio beside it": {files: map[string]string{radio + "carrier": "1\n"}},
		"a radio, with no IPv6": {
			files: map[string]string{radio + "carrier": "1\n"}, less: "proc/net/if_inet6",
		},
	} {
		pcs, _ := served(t, desk, lap)
		one := pcs[desk]
		one.by.Far = func(string) bool { return true }
		one.links(wired)
		if story.files != nil {
			trial.Fill(t, one.Root, map[string]string{
				radio + "device/vendor": "", radio + "phy80211/name": "phy0\n",
				radio + "type": "1\n",
			})
			trial.Fill(t, one.Root, story.files)
		}
		if story.less != "" {
			if err := os.Remove(filepath.Join(one.Root, story.less)); err != nil {
				t.Fatal(err)
			}
		}
		one.asks("at first, on "+name, true)
		one.later(9 * time.Minute)
		one.asks("nine minutes later, on "+name, false)
		one.later(2 * time.Minute)
		one.asks("eleven minutes later, on "+name, story.isAsked)
	}
}

// TestAServerAtHomeIsAskedEachTimeOnTheAir is a laptop at home: only who is there sees it ask.
func TestAServerAtHomeIsAskedEachTimeOnTheAir(t *testing.T) {
	t.Parallel()

	one := away(t)
	one.by.Far = func(string) bool { return false }
	one.asks("at first", true)
	one.later(9 * time.Minute)
	one.asks("nine minutes later", false)
	one.later(2 * time.Minute)
	one.asks("eleven minutes later", true)
}

// TestAServerAwayIsAskedOnceWhatItHasIsForgotten is a list of what the servers hold that went, as
// with a disk that lost it, while the machine is on.
func TestAServerAwayIsAskedOnceWhatItHasIsForgotten(t *testing.T) {
	t.Parallel()

	one := away(t)
	one.asks("at first", true)
	one.later(11 * time.Minute)
	one.asks("with the list", false)
	if err := os.Remove(filepath.Join(one.device.State, "carried.json")); err != nil {
		t.Fatal(err)
	}
	one.asks("without it", true)
}

// TestKnowsWhatIsAway is an address of each kind.
func TestKnowsWhatIsAway(t *testing.T) {
	t.Parallel()

	for address, want := range map[string]bool{
		"10.0.0.1": false, "127.0.0.1": false, "192.168.1.2": false, "203.0.113.9": true,
		"2001:db8::1": true, "fd00::1": false, "fe80::1": false,
	} {
		if meet.IsFar(address) != want {
			t.Errorf("of %s it says %t", address, !want)
		}
	}
}

// TestAStartAsksForARound is a machine that was off for a minute, whose folder in /run is
// empty.
func TestAStartAsksForARound(t *testing.T) {
	t.Parallel()

	pcs, _ := served(t, desk, lap)
	one := pcs[desk]
	one.rounds()
	asks := func() bool {
		t.Helper()

		if err := one.by.Ask(t.Context()); err != nil {
			t.Fatal(err)
		}
		_, err := os.Stat(filepath.Join(one.Run, "carry.json"))

		return err == nil
	}
	if asks() {
		t.Fatal("it asks for a round just after one")
	}
	if err := os.Remove(filepath.Join(one.Run, "carried")); err != nil {
		t.Fatal(err)
	}
	if !asks() {
		t.Fatal("after a start it asks for none")
	}
	for _, torn := range []string{"null", "[]", ""} {
		if err := os.WriteFile(filepath.Join(one.Run, "carried"), []byte(torn), 0o600); err != nil {
			t.Fatal(err)
		}
		if !asks() {
			t.Errorf("with %q in /run it asks for none", torn)
		}
		one.rounds()
	}
}

// TestAServerThatDeletesStopsNobody is a file that goes, and one that stays for a day.
func TestAServerThatDeletesStopsNobody(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	pcs[desk].rounds()
	first := server.names()
	server.empties()
	pcs[desk].later(11 * time.Minute)
	pcs[desk].rounds()
	if found := server.names(); !slices.Equal(found, first) {
		t.Fatalf("once emptied, the server holds %v, not %v", found, first)
	}
	pcs[desk].later(25 * time.Hour)
	pcs[desk].rounds()
	if found := server.names(); len(found) != 1 || slices.Equal(found, first) {
		t.Fatalf("after a day the server holds %v, as before", found)
	}
}

// TestAFileOfNobodyGoesAfterADay is one of a device that this machine does not know: it may
// have come in while this one was off.
func TestAFileOfNobodyGoesAfterADay(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	strange := strings.Repeat("0", 32) + "-" + strings.Repeat("0", 64)
	for _, name := range []string{"notes", strange, strange + ".new"} {
		server.Write(name, "")
	}
	for _, passed := range []struct {
		time time.Duration
		left int
	}{{0, 4}, {23 * time.Hour, 4}, {2 * time.Hour, 2}} {
		pcs[desk].rounds()
		pcs[desk].later(passed.time)
		pcs[desk].rounds()
		if found := server.names(); len(found) != passed.left || !slices.Contains(found, "notes") {
			t.Fatalf("after %s more the server holds %v", passed.time, found)
		}
	}
}

// TestAClockThatWentBackDeletesNothing is a file of nobody that a clock ahead had seen first: it
// has its day all the same.
func TestAClockThatWentBackDeletesNothing(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	strange := strings.Repeat("0", 32) + "-" + strings.Repeat("0", 64)
	server.Write(strange, "")
	for _, passed := range []struct {
		time  time.Duration
		stays bool
	}{{-2 * time.Hour, true}, {23 * time.Hour, true}, {2 * time.Hour, false}} {
		pcs[desk].rounds()
		pcs[desk].later(passed.time)
		pcs[desk].rounds()
		if slices.Contains(server.names(), strange) != passed.stays {
			t.Fatalf("after %s more the server holds %v", passed.time, server.names())
		}
	}
}

// TestAServerKeepsTheFileOfALostHistory is a device that has nothing to put in its place, and
// one whose folder names no other either.
func TestAServerKeepsTheFileOfALostHistory(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	one := pcs[desk]
	one.rounds()
	before := server.names()
	one.device.Git("update-ref", "-d", shared)
	for _, when := range []string{"with no history", "with nobody else"} {
		for range 3 {
			one.rounds()
		}
		if after := server.names(); !slices.Equal(before, after) {
			t.Errorf("%s the server had %v, and has %v", when, before, after)
		}
		one.saysOnly(when)
		one.device.Delete(device.Place(lap))
	}
}

// TestSaysWhichServerLosesTheFile is one that takes each file and has it no more at a later round:
// once may be a server installed again. A file that this device replaces is not lost.
func TestSaysWhichServerLosesTheFile(t *testing.T) {
	t.Parallel()

	for how, holds := range map[string]int{"at each round": 1, "at every other round": 2} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()

			pcs, server := served(t, desk, lap)
			one := pcs[desk]
			one.rounds()
			one.device.Write("machine", "desk, changed\n")
			one.signs("a change")
			one.rounds()
			one.rounds()
			one.saysOnly("of a file that it replaced")
			one.losesEach(holds)
			one.saysOnly("of one file lost")
			one.losesEach(holds)
			one.losesEach(holds)
			one.saysOnly("of each file lost", "silent, devices/r2d2.json: r2d2 takes the file of "+
				"this machine, and has it no more a little later, since "+
				time.Now().Add(-60*time.Hour).Format(time.DateOnly)+"."+broken)
			one.later(5 * time.Hour)
			one.rounds()
			one.saysOnly("once it kept one for a day")
			server.empties()
			one.rounds()
			one.saysOnly("of one file lost later")
		})
	}
}

// TestALossIsToldWhileTheServerAnswers is one that lost each file, then is off for weeks, then
// has another key: each needs a step of its own.
func TestALossIsToldWhileTheServerAnswers(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	one := pcs[desk]
	one.rounds()
	for range 2 {
		server.empties()
		one.rounds()
	}
	if said := one.says(); len(said) != 1 || !strings.Contains(said[0], "has it no more") {
		t.Fatalf("of each file lost it says %q", said)
	}
	server.closes()
	one.later(30 * 24 * time.Hour)
	one.rounds()
	if said := one.says(); len(said) != 1 || !strings.Contains(said[0], "Turn it on.") {
		t.Errorf("of a server that is off it says %q", said)
	}
	server.refuses(one)
	one.saysOnly("of a server that says no", letsNotIn)
}

// TestWhatAServerDidNotTakeIsNotLost is one that was emptied, then wrote nothing for a while.
func TestWhatAServerDidNotTakeIsNotLost(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	one := pcs[desk]
	one.rounds()
	server.empties()
	server.lets(".", 0o500)
	for range 3 {
		one.rounds()
	}
	one.saysOnly("while it writes nothing", keepsNone)
	server.lets(".", 0o700)
	for range 2 {
		one.rounds()
		one.saysOnly("once it writes")
	}
}

// TestAServerThatIsFullIsSaidFirst is one that lost each file, then writes none: of two steps, the
// one for what it does now.
func TestAServerThatIsFullIsSaidFirst(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	one := pcs[desk]
	one.rounds()
	for range 2 {
		server.empties()
		one.rounds()
	}
	server.empties()
	server.lets(".", 0o500)
	one.rounds()
	one.saysOnly("of a server that is full now", keepsNone)
	server.lets(".", 0o700)
}

// TestLeavesOnlyAWholeFile is a sealed file that this device lost or that a disk spoiled: it
// makes another, and no server is to blame.
func TestLeavesOnlyAWholeFile(t *testing.T) {
	t.Parallel()

	for name, spoils := range map[string]func(file string) error{
		"lost":    os.Remove,
		"spoiled": func(file string) error { return os.WriteFile(file, []byte("noise"), 0o600) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			pcs, server := served(t, desk, lap)
			pcs[lap].rounds()
			file := filepath.Join(pcs[lap].device.State, "sealed", server.names()[0])
			if err := spoils(file); err != nil {
				t.Fatal(err)
			}
			before := server.names()
			pcs[lap].rounds()
			if after := server.names(); !slices.Equal(before, after) {
				t.Errorf("a server that has it whole had %v, and has %v", before, after)
			}
			server.empties()
			pcs[lap].rounds()
			pcs[lap].saysOnly("of its own file")
			pcs[desk].rounds()
			pcs[desk].took(pcs[lap], "of a file made again")
		})
	}
}

// TestADeviceThatDoesNotReadMayOpen is the only other one, written by a newer version: what it
// may open stays.
func TestADeviceThatDoesNotReadMayOpen(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	one := pcs[desk]
	one.rounds()
	before := server.names()
	one.device.Write(device.Place(lap), `{"version": 99}`)
	one.signs("lap is newer")
	for range 2 {
		one.rounds()
	}
	if after := server.names(); !slices.Equal(before, after) {
		t.Errorf("the server had %v, and has %v", before, after)
	}
}

// TestAFileOfAnotherStaysWithALostHistory is a device whose folder no longer names the one that
// left it: without the history it cannot tell who is out.
func TestAFileOfAnotherStaysWithALostHistory(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	pcs[lap].rounds()
	left, one := server.names()[0], pcs[desk]
	one.device.Git("update-ref", "-d", shared)
	one.device.Delete(device.Place(lap))
	for range 3 {
		one.rounds()
		one.later(25 * time.Hour)
	}
	if !slices.Contains(server.names(), left) {
		t.Errorf("the server has %v, without the file of lap", server.names())
	}
}

// TestAFileOfADeviceThatDoesNotReadStays is what another left, whose own file in the folder is of
// a newer version: it may hold what that one alone had. The owner reads which file it is, and once
// that one is out, what it left goes as any other of nobody.
func TestAFileOfADeviceThatDoesNotReadStays(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap, bed)
	pcs[lap].rounds()
	left, one := server.names()[0], pcs[desk]
	one.device.Write(device.Place(lap), `{"version": 99}`)
	one.signs("lap is newer")
	for range 3 {
		one.rounds()
		one.later(25 * time.Hour)
	}
	if !slices.Contains(server.names(), left) {
		t.Errorf("the server has %v, without the file of lap", server.names())
	}
	said, err := one.by.Meet.Notices(t.Context())
	if err != nil || !slices.ContainsFunc(said, func(each notice.Notice) bool {
		return slices.Equal(each.Files, []string{device.Place(lap)})
	}) {
		t.Errorf("of the file that does not read it says %v: %v", said, err)
	}
	one.device.Delete(device.Place(lap))
	one.signs("lap is out")
	one.rounds()
	if slices.Contains(server.names(), left) {
		t.Errorf("the server has %v, with the file of a device that is out", server.names())
	}
}

// TestALoneDeviceLosesNothing is one that takes its own file away, as nobody else opens it.
func TestALoneDeviceLosesNothing(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	one := pcs[desk]
	one.rounds()
	one.device.Delete(device.Place(lap))
	one.signs("desk is alone")
	for range 4 {
		one.rounds()
	}
	if said := one.says(); len(server.names()) > 0 || len(said) != 1 ||
		!strings.Contains(said[0], "No server gets the folder") {
		t.Errorf("the server has %v, and desk says %q", server.names(), said)
	}
}

// TestSaysWhichServerSpoilsAFile is what another device left, with another content than its name
// says, or that the disk of the server does not read: that server is to blame, at the third
// time, until the file is whole or gone, or its device is out.
func TestSaysWhichServerSpoilsAFile(t *testing.T) {
	t.Parallel()

	for mends, mended := range map[string]func(one *carries, server *carrier, name, whole string){
		"once it is whole": func(_ *carries, server *carrier, name, whole string) {
			server.Write(name, whole)
		},
		"once it reads": func(_ *carries, server *carrier, name, whole string) {
			server.Write(name, whole)
			server.lets(name, 0o600)
		},
		"once it is gone": func(_ *carries, server *carrier, name, _ string) {
			server.Delete(name)
		},
		"once its device is out": func(one *carries, _ *carrier, _, _ string) {
			one.device.Delete(device.Place(lap))
			one.signs("lap is out")
		},
	} {
		t.Run(mends, func(t *testing.T) {
			t.Parallel()

			pcs, server := served(t, desk, lap, bed)
			pcs[lap].rounds()
			one, name := pcs[desk], server.names()[0]
			whole, other := server.Read(name), name[:33]+strings.Repeat("a", 64)
			server.Write(name, "noise")
			if mends == "once it reads" {
				server.lets(name, 0)
			}
			for range 2 {
				one.rounds()
				one.later(25 * time.Hour)
			}
			one.saysOnly("at the second time")
			one.rounds()
			said := "silent, devices/r2d2.json: What lap left on r2d2" + comesCut +
				time.Now().Add(-50*time.Hour).Format(time.DateOnly) + "." + broken
			one.saysOnly("of a spoiled file", said)
			server.Write(other, "noise")
			for range 4 {
				one.rounds()
				one.saysOnly("of two spoiled files", said)
			}
			server.Delete(other)
			server.lets(name, 0o600)
			mended(one, server, name, whole)
			one.later(25 * time.Hour)
			one.rounds()
			one.saysOnly(mends)
		})
	}
}

// TestAServerIsToBlameThoughAnotherGivesTheFile is one of two that has another content: what
// comes from the other hides nothing, and the notice goes once both have it whole.
func TestAServerIsToBlameThoughAnotherGivesTheFile(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	pcs[lap].rounds()
	one, name := pcs[desk], server.names()[0]
	other := one.beside(server)
	other.Write(name, "noise")
	for range 3 {
		one.rounds()
	}
	one.took(pcs[lap], "from the good one")
	one.saysOnly("of the bad one", "silent, devices/bb8.json: What lap left on bb8"+comesCut+
		time.Now().Format(time.DateOnly)+"."+broken)
	other.Write(name, server.Read(name))
	one.later(25 * time.Hour)
	one.rounds()
	one.saysOnly("once both have it whole")
}

// TestBlamesNoServerForAFileThatItKept is one that comes as it was left and does not open, as
// one sealed before this device was in, one past the limit, and a spoiled one that a fault of
// this machine may explain.
func TestBlamesNoServerForAFileThatItKept(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		leaves func(one, lap *carries, server *carrier) string
		says   []string
	}{
		"a file for another device": {func(_, lap *carries, _ *carrier) string {
			return lap.sealsFor(lap, "pack")
		}, nil},
		"a file past the limit": {func(_, _ *carries, _ *carrier) string {
			return strings.Repeat("0", 2*mebi+1)
		}, nil},
		"a wrong file on a full disk": {func(one, _ *carries, _ *carrier) string {
			one.leaves(0)

			return ""
		}, []string{nearlyFull}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			pcs, server := served(t, desk, lap)
			pcs[lap].rounds()
			one, left := pcs[desk], server.names()[0]
			server.empties()
			content := test.leaves(one, pcs[lap], server)
			place := left[:33] + digest(content)
			if content == "" {
				place = left
			}
			server.Write(place, content)
			for range 4 {
				one.rounds()
			}
			one.saysOnly("of "+name, test.says...)
		})
	}
}

// TestAFileThatDoesNotOpenIsTriedAgain is a wrong file under a right name, then the right one:
// three times, and three more a day later.
func TestAFileThatDoesNotOpenIsTriedAgain(t *testing.T) {
	t.Parallel()

	for lost, takes := range map[int]bool{2: true, 3: false} {
		pcs, server := served(t, desk, lap)
		pcs[lap].rounds()
		name := server.names()[0]
		whole := server.Read(name)
		server.Write(name, "noise")
		for range lost {
			pcs[desk].rounds()
		}
		server.Write(name, whole)
		pcs[desk].later(23 * time.Hour)
		pcs[desk].rounds()
		if took := pcs[desk].has(lap) != ""; took != takes {
			t.Errorf("after %d rounds of a wrong file, it takes the right one: %v", lost, took)
		}
		pcs[desk].later(2 * time.Hour)
		pcs[desk].rounds()
		pcs[desk].took(pcs[lap], fmt.Sprintf("a day after %d rounds of a wrong file", lost))
	}
}

// TestAFileGivenUpBeforeComesBack is what a round of an older version kept, which counted no day.
func TestAFileGivenUpBeforeComesBack(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	pcs[lap].rounds()
	pcs[desk].keeps("carried.json", map[string]any{"servers": map[string]any{
		r2d2: map[string]any{"tries": map[string]int{server.names()[0]: 3}},
	}})
	pcs[desk].rounds()
	pcs[desk].took(pcs[lap], "after the update")
}

// TestAFaultOfThisMachineUsesNoTry is each thing that this machine lacks for some rounds, with
// what each does to a file: it says so, and takes the file as soon as it lacks nothing.
func TestAFaultOfThisMachineUsesNoTry(t *testing.T) {
	t.Parallel()

	const (
		noKey = "this device has no key that opens what others seal"
		full  = "the disk of this machine is nearly full"
	)
	for name, fault := range map[string]struct {
		lacks func(desk *carries)
		says  string
		mode  os.FileMode
	}{
		"no key": {func(desk *carries) { desk.by.Opens = nil }, noKey, 0o600},
		"an empty key": {func(desk *carries) {
			desk.by.Opens = strings.NewReader("")
		}, noKey, 0o600},
		"a torn key": {func(desk *carries) {
			desk.by.Opens = strings.NewReader("AGE-SECRET-KEY-PQ-1")
		}, noKey, 0o600},
		"a full history": {
			func(desk *carries) { desk.holds(1 << 30) },
			"the history of the folder holds 1 GiB: it takes no more", 0o600,
		},
		"a full disk": {func(desk *carries) { desk.leaves(8*mebi - 1) }, full, 0o600},
		"a full disk, which stops the file on its way": {
			func(desk *carries) { desk.leaves(0) }, full, 0,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			pcs, server := served(t, desk, lap)
			pcs[lap].rounds()
			left := server.names()[0]
			whole := server.Read(left)
			if fault.says == full {
				server.Write(left, "what a full disk makes of it")
			}
			server.lets(left, fault.mode)
			one, key := pcs[desk], pcs[desk].by.Opens
			fault.lacks(one)
			for range 4 {
				one.rounds()
			}
			one.saysOnly("with a fault", "failed, : This machine does not take all that the "+
				"others left on its servers: "+fault.says+". Once that is mended, it goes on by "+
				"itself.")
			if len(server.names()) != 2 {
				t.Errorf("the server holds %v, not what each left", server.names())
			}
			one.by.Opens = key
			one.holds(0)
			one.leaves(8 * mebi)
			server.lets(left, 0o600)
			server.Write(left, whole)
			one.rounds()
			one.took(pcs[lap], "once it is mended")
			one.saysOnly("once it is mended")
		})
	}
}

// TestALowDiskHidesNoServer is a machine with no room left: what a server does is told of it,
// what the disk stops of the disk alone, and the file that waits there keeps its tries.
func TestALowDiskHidesNoServer(t *testing.T) {
	t.Parallel()

	for name, fault := range faults() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			pcs, server := served(t, desk, lap)
			pcs[lap].rounds()
			one, left, gives := pcs[desk], server.names()[0], server.does
			one.keeps("carried.json", map[string]any{"servers": map[string]any{
				r2d2: map[string]any{"counted": time.Now(), "tries": map[string]int{left: 2}},
			}})
			one.leaves(0)
			fault.round(one, server, left)
			one.saysOnly("of "+name, fault.says)
			server.does = gives
			server.closes()
			server.opens(one.device.Key)
			server.lets(".", 0o700)
			server.lets(left, 0o600)
			one.rounds()
			one.took(pcs[lap], "once it is mended")
			one.leaves(8 * mebi)
			one.rounds()
			one.saysOnly("once the disk has room")
		})
	}
}

// TestAServerThatGoesIsNoFullDisk is one that lists its files, then is off: as it was there a
// moment ago, nothing is told yet.
func TestAServerThatGoesIsNoFullDisk(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	one := pcs[desk]
	one.rounds()
	pcs[lap].rounds()
	one.leaves(0)
	server.closes()
	server.most = 1
	server.opens(one.device.Key)
	one.rounds()
	one.saysOnly("of a file that is cut")
}

// TestAServerThatGoesBeforeItTakesIsNotFull is one that lists its files and is off before the one
// of this device comes.
func TestAServerThatGoesBeforeItTakesIsNotFull(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	server.closes()
	server.most = 1
	server.opens(pcs[desk].device.Key)
	pcs[desk].rounds()
	pcs[desk].saysOnly("of a server that went", neverLeft)
}

// TestAServerThatGoesHasTheFile is one that takes the file of this device, then is off before it
// gives the one of another: the folder is there.
func TestAServerThatGoesHasTheFile(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	pcs[lap].rounds()
	server.closes()
	server.most = 2
	server.opens(pcs[desk].device.Key)
	pcs[desk].rounds()
	if found := server.names(); len(found) != 2 || pcs[desk].has(lap) != "" {
		t.Fatalf("the server has %v, and desk %q of lap", found, pcs[desk].has(lap))
	}
	pcs[desk].saysOnly("of a server that has the file")
}

// TestADiskWithNoRoomForAFolderIsSaid is one so full that no server is even asked.
func TestADiskWithNoRoomForAFolderIsSaid(t *testing.T) {
	pcs, _ := served(t, desk, lap)
	pcs[desk].rounds()
	pcs[desk].leaves(0)
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "none"))
	pcs[desk].rounds()
	pcs[desk].saysOnly("with no folder", nearlyFull)
}

// TestAFullHistoryHearsTheOthers is a device that leaves the same change each day, for more
// than a week: it needs no room, and is not silent.
func TestAFullHistoryHearsTheOthers(t *testing.T) {
	t.Parallel()

	pcs, _ := served(t, desk, lap)
	pcs[lap].rounds()
	pcs[desk].rounds()
	pcs[desk].visited(0, nil)
	pcs[desk].holds(1 << 30)
	for range 9 {
		pcs[lap].later(25 * time.Hour)
		pcs[lap].rounds()
		pcs[desk].later(25 * time.Hour)
		pcs[desk].rounds()
	}
	if said, err := pcs[desk].Notices(t.Context()); err != nil || len(said) != 0 {
		t.Errorf("of a device that it hears each day it says %v: %v", said, err)
	}
	pcs[desk].saysOnly("with all that it was left")
}

// TestAFaultGoesWithTheLastServer is a folder that has no server any more.
func TestAFaultGoesWithTheLastServer(t *testing.T) {
	t.Parallel()

	pcs, _ := served(t, desk, lap)
	pcs[lap].rounds()
	pcs[desk].by.Opens = nil
	pcs[desk].rounds()
	if said := pcs[desk].says(); len(said) != 1 {
		t.Fatalf("with no key it says %q", said)
	}
	pcs[desk].device.Delete(device.Place(r2d2))
	pcs[desk].signs("no server")
	pcs[desk].saysOnly("with no server")
}

// TestTheEndOfARoundUsesATryForWantOfTimeAlone is a file that takes all the time there is: it
// is given up for a day, or none after it would ever come. A machine that is turned off gives
// up nothing.
func TestTheEndOfARoundUsesATryForWantOfTimeAlone(t *testing.T) {
	programs := os.Getenv("PATH")
	t.Setenv("PATH", programs)
	for why, takes := range map[error]bool{
		context.Canceled: true, context.DeadlineExceeded: false,
	} {
		pcs, _ := served(t, desk, lap)
		pcs[lap].rounds()
		pcs[desk].rounds()
		pcs[lap].device.Write("machine", "lap, changed\n")
		pcs[lap].signs("a change")
		pcs[lap].rounds()

		opens := filepath.Join(t.TempDir(), "opens")
		slow := trial.Stand(t, "age", "../trial/testdata/stand", ": >'"+opens+"'\nexec sleep 60\n")
		t.Setenv("PATH", filepath.Dir(slow)+":"+programs)
		for range 3 {
			if err := pcs[desk].by.Round(endsAt(t, opens, why)); !errors.Is(err, why) {
				t.Fatalf("a round that ends for %v ends with %v", why, err)
			}
		}
		t.Setenv("PATH", programs)
		pcs[desk].rounds()
		if took := pcs[desk].has(lap) == pcs[lap].gives(); took != takes {
			t.Errorf("after three rounds that end for %v, it takes the file: %v", why, took)
		}
	}
}

// TestAServerThatStandsStillStopsNoOther is one that lets this device in, and then says
// nothing: the next one gets its part.
func TestAServerThatStandsStillStopsNoOther(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	other := pcs[desk].beside(server)
	reached := other.stands()
	ctx, stop := context.WithTimeout(t.Context(), 8*time.Second)
	defer stop()

	if err := pcs[desk].by.Round(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(reached); err != nil {
		t.Errorf("no server stood still: %v", err)
	}
	if found := server.names(); len(found) != 1 {
		t.Fatalf("after one that stands still the other holds %v", found)
	}
	if said := pcs[desk].says(); len(said) != 1 || !strings.Contains(said[0], "on bb8.") {
		t.Fatalf("it says %q", said)
	}
}

// TestAServerThatLiesStopsNoOther is one that has the file of a device by its right name, with
// something else in it, and hundreds more: the good one comes from the other.
func TestAServerThatLiesStopsNoOther(t *testing.T) {
	t.Parallel()

	const most = 256

	pcs, server := served(t, desk, lap)
	pcs[lap].rounds()
	other := pcs[desk].beside(server)
	good := server.names()[0]
	whole := server.Read(good)
	for _, one := range []*carrier{server, other} {
		one.Write(good, "a lie")
	}
	for number := range most + 9 {
		for _, one := range []*carrier{server, other} {
			one.Write(fmt.Sprintf("%032x-%064x", 1, number), "")
		}
	}
	for range 4 {
		pcs[desk].rounds()
	}
	server.Delete(good)
	pcs[desk].rounds()
	server.Write(good, whole)
	pcs[desk].rounds()
	if tip := pcs[desk].has(lap); tip != pcs[lap].gives() {
		t.Fatalf("beside a server that lies desk has %q of lap", tip)
	}
	var last struct {
		Servers map[string]struct {
			Strange map[string]time.Time `json:"strange"`
		} `json:"servers"`
	}
	content, err := os.ReadFile(filepath.Join(pcs[desk].device.State, "carried.json"))
	if err != nil || json.Unmarshal(content, &last) != nil {
		t.Fatalf("%s: %v", content, err)
	}
	if found := len(last.Servers["bb8"].Strange); found == 0 || found > most {
		t.Fatalf("of a server that floods it keeps %d names", found)
	}
}

// TestSaysThatNothingIsSealed is a key that is none, and a device with nobody else to open.
func TestSaysThatNothingIsSealed(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	one := pcs[desk]
	one.rounds()
	first := server.names()
	files := map[string]*device.Device{lap: {Opens: "age1pq1qqqqzz09", Signs: pcs[lap].device.Key}}
	one.knows(files)
	if err := one.by.Round(t.Context()); err == nil {
		t.Fatal("it seals for a key that is none")
	}
	if said := one.says(); len(said) != 1 || !strings.HasPrefix(said[0], "failed, : The folder "+
		"cannot be sealed, so your servers keep an older one: age: error: ") {
		t.Fatalf("it says %q", said)
	}
	if found := server.names(); !slices.Equal(found, first) {
		t.Fatalf("the server holds %v, not the last that was sealed", found)
	}
	one.device.Delete(device.Place(lap))
	one.signs("alone")
	one.rounds()
	if said := one.says(); !slices.Equal(said, []string{"silent, : No server gets the folder, " +
		"since nobody else could open it. Copy it to a stick once: \"Copy Your Folder to a " +
		"Stick\" of monados/installer/README.md says how."}) {
		t.Fatalf("alone it says %q", said)
	}
}

// TestSealsForWhoIsInTheFolder is a device that comes, one that goes, and none.
func TestSealsForWhoIsInTheFolder(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap, bed)
	stick := filepath.Join(t.TempDir(), "stick")
	output(t, exec.CommandContext(t.Context(), "age-keygen", "-pq", "-o", stick))
	pcs[desk].knows(map[string]*device.Device{"stick-0": {Opens: strings.TrimSpace(
		output(t, exec.CommandContext(t.Context(), "age-keygen", "-y", stick)),
	)}})
	opens := func(key string) bool { return server.openedBy(key) }
	pcs[desk].rounds()
	if !opens(pcs[lap].opens()) || !opens(pcs[bed].opens()) || !opens(stick) ||
		opens(pcs[desk].opens()) {
		t.Fatal("the file is not for the others alone")
	}
	pcs[desk].device.Delete(device.Place(bed))
	pcs[desk].signs("bed is lost")
	pcs[desk].rounds()
	if !opens(pcs[lap].opens()) || opens(pcs[bed].opens()) {
		t.Fatal("a device that went out opens the file, or the others do not")
	}
	pcs[desk].device.Delete(device.Place(lap))
	pcs[desk].device.Delete(device.Place("stick-0"))
	pcs[desk].signs("desk is alone")
	pcs[desk].rounds()
	if found := server.names(); len(found) > 0 {
		t.Fatalf("for nobody it leaves %v", found)
	}
}

// TestSealsNothingForWhoIsOutElsewhere is a device that the folder still has here, until it is in
// again.
func TestSealsNothingForWhoIsOutElsewhere(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap, bed)
	for _, names := range [][]string{{bed}, nil} {
		pcs[desk].shuts(names...)
		pcs[desk].rounds()
		isOpen := server.openedBy(pcs[bed].opens())
		if !server.openedBy(pcs[lap].opens()) || isOpen != (names == nil) {
			t.Errorf("with %v out the file is not for the others alone", names)
		}
	}
}

// TestAServerKeepsWhatNobodyElseMayOpen is all of them put out elsewhere, maybe by a stolen
// machine: the server keeps the file that it has.
func TestAServerKeepsWhatNobodyElseMayOpen(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap, bed)
	one := pcs[desk]
	one.rounds()
	before := server.names()
	one.shuts(bed, lap)
	one.device.Write("machine", "desk, changed\n")
	one.signs("a change")
	one.later(25 * time.Hour)
	one.rounds()
	one.saysOnly("with all of them out")
	if after := server.names(); !slices.Equal(before, after) {
		t.Errorf("the server had %v, and has %v", before, after)
	}
	if err := os.Remove(filepath.Join(one.device.State, "carried.json")); err != nil {
		t.Fatal(err)
	}
	one.rounds()
	if after := server.names(); !slices.Equal(before, after) {
		t.Errorf("once it forgot its file, the server had %v, and has %v", before, after)
	}
}

// TestNoRoundWithAListThatDoesNotRead is a list of who gets nothing that a disk tore: no round is
// asked for, or each look would, and none gives anything.
func TestNoRoundWithAListThatDoesNotRead(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	one := pcs[desk]
	if err := os.WriteFile(filepath.Join(one.State, "shut.json"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	err := one.by.Ask(t.Context())
	if _, missing := os.Stat(filepath.Join(one.Run, "carry.json")); err != nil || missing == nil {
		t.Errorf("it asks for a round: %v", err)
	}
	if err = one.by.Round(t.Context()); err == nil || len(server.names()) > 0 {
		t.Errorf("it leaves %v: %v", server.names(), err)
	}
}

// TestTakesOnlyWhatADeviceLeft is each lie that who enters a server can tell.
func TestTakesOnlyWhatADeviceLeft(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap, bed)
	pcs[lap].rounds()
	name, before := server.names()[0], pcs[lap].gives()
	pcs[desk].rounds()
	mark, whole := name[:33], server.Read(name)
	lies := map[string]string{
		"a file cut short":           whole[:len(whole)-1],
		"nothing":                    "",
		"a file for nobody here":     pcs[lap].sealsFor(pcs[lap], "pack"),
		"a file of another device":   pcs[bed].sealsFor(pcs[desk], "pack"),
		"a pack of nobody":           pcs[bed].sealsFor(pcs[desk], "noise"),
		"a change that is no note":   pcs[bed].sealsFor(pcs[desk], "folder"),
		"a small file that is large": pcs[bed].sealsFor(pcs[desk], "bomb"),
		"a file past the limit":      strings.Repeat("0", 2*mebi+1),
	}
	for lie, content := range lies {
		server.Write(mark+digest(content), content)
		pcs[desk].rounds()
		if tip := pcs[desk].has(lap); tip != before {
			t.Errorf("by %s desk has %q of lap", lie, tip)
		}
		if said := pcs[desk].says(); len(said) > 0 {
			t.Errorf("by %s it says %v", lie, said)
		}
	}
	if tip := pcs[desk].has(bed); tip != "" {
		t.Errorf("desk took %q of bed", tip)
	}
}

// TestTakesAFileByItsOwnName is a good and newer one, under a name that is not its own, then
// under its own.
func TestTakesAFileByItsOwnName(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	pcs[lap].rounds()
	name := server.names()[0]
	whole := server.Read(name)
	server.empties()
	server.Write(name[:33]+strings.Repeat("a", 64), whole)
	pcs[desk].rounds()
	if tip := pcs[desk].has(lap); tip != "" {
		t.Errorf("under another name desk takes %q of lap", tip)
	}
	server.Write(name, whole)
	pcs[desk].rounds()
	if tip := pcs[desk].has(lap); tip != pcs[lap].gives() {
		t.Errorf("under its own name desk has %q of lap", tip)
	}
}

// TestAnOlderFileChangesNothing is a server that goes back.
func TestAnOlderFileChangesNothing(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	pcs[lap].rounds()
	old := server.files()
	pcs[lap].device.Write("machine", "lap, changed\n")
	pcs[lap].signs("a change")
	pcs[lap].rounds()
	pcs[desk].rounds()
	server.empties()
	for name, content := range old {
		server.Write(name, content)
	}
	pcs[desk].later(11 * time.Minute)
	pcs[desk].rounds()
	if tip := pcs[desk].has(lap); tip != pcs[lap].gives() {
		t.Fatalf("desk went back to %q", tip)
	}
}

// TestSaysWhichServerCarriesNothing is what the owner reads of a server.
func TestSaysWhichServerCarriesNothing(t *testing.T) {
	t.Parallel()

	const cure = " Turn it on. If it has another address, or another SSH key since it was " +
		"installed again, write it in devices/r2d2.json."

	pcs, server := served(t, desk, lap)
	one := pcs[desk]
	says := func(want ...string) {
		t.Helper()

		if said := one.says(); !slices.Equal(said, want) {
			t.Fatalf("it says %q", said)
		}
	}
	says()
	server.closes()
	one.rounds()
	says("silent, devices/r2d2.json: This machine never left the folder on r2d2." + cure)
	server.opens(pcs[lap].device.Key)
	one.later(11 * time.Minute)
	one.rounds()
	says("silent, devices/r2d2.json: r2d2 does not let this machine in yet, so it carries the " +
		"folder for the others alone. From a machine that it lets in, update it: \"Update a " +
		"Server\" of monados/README.md says how.")
	server.closes()
	server.opens(one.device.Key)
	one.later(11 * time.Minute)
	one.rounds()
	says()
	server.closes()
	one.later(6 * 24 * time.Hour)
	one.rounds()
	says()
	one.later(2 * 24 * time.Hour)
	last := time.Now().Add(-8 * 24 * time.Hour)
	says("silent, devices/r2d2.json: This machine last left the folder on r2d2 on " +
		last.Format(time.DateOnly) + "." + cure)
}

// TestSaysThatNoWayLeadsToAServer is a laptop on a journey, and a network with no way to a server
// away: nothing is said of one that it left not long ago.
func TestSaysThatNoWayLeadsToAServer(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	one := pcs[desk]
	way := one.by.Way
	one.by.Way = func(context.Context, string) bool { return false }
	one.saysOnly("on no network")
	trial.Fill(t, one.Root, map[string]string{
		"proc/net/route": "wlan0\t0001A8C0\t00000000\t0001\t0\t0\t0\t00FFFFFF\n",
	})
	if err := os.Remove(filepath.Join(one.Root, "proc", "net", "if_inet6")); err != nil {
		t.Fatal(err)
	}
	if said := one.says(); len(said) != 1 {
		t.Errorf("on a network with no IPv6 it says %q", said)
	}
	one.links(wired)
	address := netip.MustParseAddrPort(server.at).Addr().String()
	last := time.Now().Add(-8 * 24 * time.Hour).Format(time.DateOnly)
	for isFar, why := range map[bool]string{
		false: " It looks for it from the network of that server alone, which is not here.",
		true:  " The network it is on does not lead to " + address + ".",
	} {
		one.by.Far = func(string) bool { return isFar }
		one.by.Way = func(context.Context, string) bool { return false }
		one.saysOnly("before the first visit",
			"silent, devices/r2d2.json: This machine never left the folder on r2d2."+why)
		one.by.Way = way
		one.rounds()
		one.by.Way = func(context.Context, string) bool { return false }
		one.saysOnly("just after one")
		one.later(8 * 24 * time.Hour)
		one.saysOnly("after a week", "silent, devices/r2d2.json: This machine last left the "+
			"folder on r2d2 on "+last+"."+why)
		if err := os.Remove(filepath.Join(one.device.State, "carried.json")); err != nil {
			t.Fatal(err)
		}
	}
}

// TestAFaultOfBeforeIsNotSaidAway is a server that did not let this machine in, or did not write
// its file, and that no way leads to since: it may do its part by now.
func TestAFaultOfBeforeIsNotSaidAway(t *testing.T) {
	t.Parallel()

	for _, isShut := range []bool{true, false} {
		pcs, server := served(t, desk, lap)
		one := pcs[desk]
		one.links(wired)
		if isShut {
			server.closes()
			server.opens(pcs[lap].device.Key)
		} else {
			server.does = "internal-sftp -P write -d " + server.Folder
		}
		one.rounds()
		one.by.Way = func(context.Context, string) bool { return false }
		said := one.says()
		if len(said) != 1 || !strings.Contains(said[0], "never left the folder on") {
			t.Errorf("shut %v: it says %q", isShut, said)
		}
	}
}

// TestAServerThatRefusesIsNoFullDisk is a fault of each at once.
func TestAServerThatRefusesIsNoFullDisk(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	one := pcs[desk]
	server.closes()
	server.opens(pcs[lap].device.Key)
	one.leaves(0)
	one.rounds()
	said := one.says()
	if len(said) != 1 || !strings.Contains(said[0], "does not let this machine in") {
		t.Errorf("it says %q", said)
	}
}

// TestSaysThatTheFolderIsTooLarge is a file past the limit: the one before it stays there.
func TestSaysThatTheFolderIsTooLarge(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	pcs[desk].rounds()
	first := server.names()
	pcs[desk].by.Largest = mebi
	noise := make([]byte, 2*mebi)
	if _, err := rand.Read(noise); err != nil {
		t.Fatal(err)
	}
	pcs[desk].device.Write("noise", string(noise))
	pcs[desk].signs("noise")
	pcs[desk].rounds()
	if said := pcs[desk].says(); !slices.Equal(said, []string{"refused, : The folder with its " +
		"history is larger than 1 MiB, sealed, so no server gets it."}) {
		t.Fatalf("it says %q", said)
	}
	if found := server.names(); !slices.Equal(found, first) {
		t.Fatalf("the server holds %v, not the last that had room", found)
	}
}

// TestADeviceIsHeardByAServer is the silence of one that this device meets nowhere else.
func TestADeviceIsHeardByAServer(t *testing.T) {
	t.Parallel()

	pcs, _ := served(t, desk, lap)
	one := pcs[desk]
	one.visited(0, nil)
	silent := func() int {
		t.Helper()

		said, err := one.Notices(t.Context())
		if err != nil {
			t.Fatal(err)
		}

		return len(said)
	}
	if silent() != 1 {
		t.Fatal("a device never heard is not named")
	}
	pcs[lap].rounds()
	one.rounds()
	if silent() != 0 {
		t.Fatal("a device that left its file is not heard")
	}
	one.later(8 * 24 * time.Hour)
	if silent() != 1 {
		t.Fatal("a device that is silent for a week is not named")
	}
}

// breaks puts stand-ins before the programs of a round. With it one call fails of those that a
// round makes, or none, and it says how many they were.
func breaks(t *testing.T) func(fault int, does func()) int {
	t.Helper()

	box := t.TempDir()
	calls, fails := filepath.Join(box, "calls"), filepath.Join(box, "fails")
	for _, name := range []string{"sftp", "age", "age-keygen", "git"} {
		program, err := exec.LookPath(name)
		if err != nil {
			t.Fatal(err)
		}
		stand := trial.Stand(t, name, "../trial/testdata/stand", `
if [ -e '`+fails+`' ]; then
	echo >>'`+calls+`'
	[ "$(wc -l <'`+calls+`')" != "$(cat '`+fails+`')" ] || exit 255
fi
exec '`+program+`' "$@"
`)
		t.Setenv("PATH", filepath.Dir(stand)+":"+os.Getenv("PATH"))
	}

	return func(fault int, does func()) int {
		t.Helper()

		trial.Fill(t, box, map[string]string{"calls": "", "fails": strconv.Itoa(fault)})
		does()
		content, err := fs.ReadFile(os.DirFS(box), "calls")
		if err = errors.Join(err, os.Remove(fails)); err != nil {
			t.Fatal(err)
		}

		return len(content)
	}
}

// away is a device on a wireless network, whose server is away from home.
func away(t *testing.T) *carries {
	t.Helper()

	pcs, _ := served(t, desk, lap)
	one := pcs[desk]
	one.by.Far = func(string) bool { return true }
	one.links(wired)
	one.onAir()

	return one
}

// onAir makes the card of this machine one of a wireless network.
func (one *carries) onAir() {
	one.tb.Helper()

	trial.Fill(one.tb, one.Root, map[string]string{"sys/class/net/eth0/phy80211/name": "phy0\n"})
}

// asks is a look: whether it has to ask for a round, and the round.
func (one *carries) asks(when string, want bool) { //nolint:revive // It is what the test expects.
	one.tb.Helper()

	err := one.by.Ask(one.tb.Context())
	_, missing := os.Stat(filepath.Join(one.Run, "carry.json"))
	if err != nil || (missing == nil) != want {
		one.tb.Errorf("%s, that it asks for a round is not %v: %v", when, want, err)
	}
	if missing == nil {
		one.rounds()
	}
}
