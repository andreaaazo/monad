// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx // Names and fixtures are the specification.
package meet_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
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
		for _, word := range []string{secret, desk, lap, "flake.nix", person(t), "devices"} {
			if strings.Contains(name, word) ||
				len(word) > len(lap) && strings.Contains(content, word) {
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

// TestAFileThatDoesNotOpenIsTriedAgain is a round without its key, as a machine whose disk
// was full: three times, and no more.
func TestAFileThatDoesNotOpenIsTriedAgain(t *testing.T) {
	t.Parallel()

	for lost, takes := range map[int]bool{2: true, 3: false} {
		pcs, _ := served(t, desk, lap)
		pcs[lap].rounds()
		key := pcs[desk].by.Opens
		pcs[desk].by.Opens = nil
		for range lost {
			pcs[desk].rounds()
		}
		pcs[desk].by.Opens = key
		pcs[desk].rounds()
		if took := pcs[desk].has(lap) != ""; took != takes {
			t.Errorf("after %d rounds without its key, it takes the file: %v", lost, took)
		}
	}
}

// TestAServerThatStandsStillStopsNoOther is one that lets this device in, and then says
// nothing: the next one gets its part.
func TestAServerThatStandsStillStopsNoOther(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	other := pcs[desk].beside(server)
	other.does = "sleep 60"
	ctx, stop := context.WithTimeout(t.Context(), 8*time.Second)
	defer stop()

	if err := pcs[desk].by.Round(ctx); err != nil {
		t.Fatal(err)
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

// TestTakesOnlyWhatADeviceLeft is each lie that who enters a server can tell.
func TestTakesOnlyWhatADeviceLeft(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap, bed)
	pcs[lap].rounds()
	pcs[desk].rounds()
	name, before := server.names()[0], pcs[lap].gives()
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
		"history is larger than 1 MiB, sealed, so no server gets it: look for a large file " +
		"in it with git log --stat."}) {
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
