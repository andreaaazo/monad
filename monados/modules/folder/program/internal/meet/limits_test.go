// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:errcheck,goconst,gosec,maintidx // Names and fixtures are the specification.
package meet_test

import (
	"crypto/rand"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/meet"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/place"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

// TestSpeaksToAServer is each word that a round says to a server, by a prlimit that writes
// them down, and then does its work: the limits, a file synced before it gets its name, and
// the older one that goes last.
func TestSpeaksToAServer(t *testing.T) {
	program, err := exec.LookPath("prlimit")
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(t.TempDir(), "log")
	stand := trial.Stand(t, "prlimit", "../trial/testdata/stand", "typed=$(cat) words=\"$*\"\n"+
		"printf '%s\\n' \"${words%% -o *}\" \"$typed\" >>"+log+"\n"+
		"printf '%s\\n' \"$typed\" | "+program+" \"$@\"\n")
	t.Setenv("PATH", filepath.Dir(stand)+":"+os.Getenv("PATH"))
	pcs, server := served(t, desk, lap)
	one := pcs[desk]
	one.by.Largest = meet.NewCarrier(one.Meet, one.by.Door).Largest
	one.rounds()
	first := server.names()[0]
	one.device.Write("machine", "desk, changed\n")
	one.signs("a change")
	if err = os.Remove(log); err != nil {
		t.Fatal(err)
	}
	one.rounds()
	second := server.names()[0]
	said, err := os.ReadFile(log)
	limits := "--as=268435456 --fsize=268435456 -- sftp -b - -F none\n"
	want := limits + "@ls -1\n" + limits +
		"@put -f \"" + filepath.Join(one.device.State, "sealed", second) + "\" " +
		second + ".new\n" +
		"@rename " + second + ".new " + second + "\n-@rm " + first + "\n"
	if err != nil || string(said) != want {
		t.Fatalf("it says\n%s\nnot\n%s\n%v", said, want, err)
	}
	pcs[lap].rounds()
	one.rounds()
	if err = os.Remove(log); err != nil {
		t.Fatal(err)
	}
	one.rounds()
	if said, err = os.ReadFile(log); err != nil || string(said) != limits+"@ls -1\n" {
		t.Fatalf("with nothing new it says\n%s\n%v", said, err)
	}
}

// TestGivesLittleRoom is what a file of a server may take of this machine.
func TestGivesLittleRoom(t *testing.T) {
	t.Parallel()

	one := meet.NewCarrier(nil, meet.Door{})
	if one.Largest != 268435456 ||
		one.Room != (history.Room{
			Largest: 268435456, Memory: 536870912, Time: 120 * time.Second,
		}) {
		t.Errorf("it gives %d bytes, and %+v", one.Largest, one.Room)
	}
	if left, err := one.Free(t.TempDir()); err != nil || left < mebi {
		t.Errorf("the disk of this test has %d bytes left: %v", left, err)
	}
	if _, err := one.Free("/nowhere"); err == nil {
		t.Error("a folder that is not there has a disk")
	}
}

// TestAServerThatWritesNothingStillGives is one that lets this device in and takes no file, as
// with a full disk: it is said at once, and what the others left there comes all the same.
func TestAServerThatWritesNothingStillGives(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	pcs[lap].rounds()
	one, gives := pcs[desk], server.does
	server.does = "internal-sftp -R -d " + server.Folder
	for range 3 {
		one.rounds()
	}
	one.took(pcs[lap], "of a server that writes nothing")
	one.saysOnly("of a server that writes nothing", keepsNone)
	server.closes()
	one.rounds()
	one.saysOnly("once it is off", neverLeft)
	server.does = gives
	server.opens(one.device.Key)
	one.rounds()
	one.saysOnly("once it writes")
}

// TestLeavesAFilePastItsLimit is a whole one of another device, larger than this one takes: the
// server that has it does its part all the same.
func TestLeavesAFilePastItsLimit(t *testing.T) {
	t.Parallel()

	pcs, _ := served(t, desk, lap)
	noise := make([]byte, mebi+mebi/2)
	if _, err := rand.Read(noise); err != nil {
		t.Fatal(err)
	}
	pcs[lap].device.Write("noise", string(noise))
	pcs[lap].signs("noise")
	pcs[lap].rounds()
	one := pcs[desk]
	one.by.Largest = mebi
	one.rounds()
	one.later(8 * 24 * time.Hour)
	for range 3 {
		one.rounds()
	}
	if tip := one.has(lap); tip != "" {
		t.Errorf("it takes %q, past its limit", tip)
	}
	if said := one.says(); len(said) > 0 {
		t.Errorf("of the server it says %q", said)
	}
	one.by.Largest = 2 * mebi
	one.rounds()
	if tip := one.has(lap); tip != "" {
		t.Errorf("it asks a fourth time, and takes %q", tip)
	}
	one.later(25 * time.Hour)
	one.rounds()
	if tip := one.has(lap); tip != pcs[lap].gives() {
		t.Errorf("within its limit it takes %q", tip)
	}
}

// TestAFullHistoryTakesNothing is one that holds a gibibyte already.
func TestAFullHistoryTakesNothing(t *testing.T) {
	t.Parallel()

	pcs, _ := served(t, desk, lap)
	pcs[lap].rounds()
	large := filepath.Join(pcs[desk].device.State, "history", "large")
	if err := errors.Join(os.WriteFile(large, nil, 0o600), os.Truncate(large, 1<<30)); err != nil {
		t.Fatal(err)
	}
	pcs[desk].rounds()
	if tip := pcs[desk].has(lap); tip != "" {
		t.Fatalf("a full history takes %q", tip)
	}
	if err := os.Remove(large); err != nil {
		t.Fatal(err)
	}
	pcs[desk].rounds()
	if tip := pcs[desk].has(lap); tip != pcs[lap].gives() {
		t.Fatalf("with room again it takes %q", tip)
	}
}

// TestCountsTheSilenceOfADevice is the clock of another one, a year ahead, and a visit after
// the last file that a server brought.
func TestCountsTheSilenceOfADevice(t *testing.T) {
	t.Parallel()

	const day = 24 * time.Hour

	pcs, _ := served(t, desk, lap)
	one := pcs[desk]
	names := func() int {
		t.Helper()

		said, err := one.Notices(t.Context())
		if err != nil {
			t.Fatal(err)
		}

		return len(said)
	}
	one.visited(0, map[string]time.Time{lap: time.Now().Add(-day)})
	one.keeps("carried.json", map[string]any{
		"heard": map[string]time.Time{lap: time.Now().Add(-8 * day)},
	})
	if names() > 0 {
		t.Error("a device that was heard a day ago is called silent")
	}
	one.visited(0, nil)
	pcs[lap].leavesAhead(365 * day)
	one.rounds()
	if one.has(lap) == "" || names() > 0 {
		t.Fatal("a device whose clock is ahead is not heard")
	}
	one.later(8 * day)
	if names() != 1 {
		t.Error("a device whose clock was ahead is never silent")
	}
}

// TestAVisitWaitsForARound is what a round is writing, which a visit would take for the half
// of another one.
func TestAVisitWaitsForARound(t *testing.T) {
	t.Parallel()

	pcs, _ := served(t, desk, lap)
	kept := filepath.Join(pcs[desk].device.State, "history")
	release, err := place.Hold(filepath.Join(kept, "taking"))
	if err != nil {
		t.Fatal(err)
	}
	half := filepath.Join(kept, "objects", "pack", "tmp_pack_of_a_round")
	if err = os.WriteFile(half, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	ended := make(chan error)
	go func() { ended <- pcs[desk].History.Take(t.Context(), lap, "ssh://nobody/none", "false") }()
	select {
	case <-ended:
		t.Error("it does not wait")
	case <-time.After(300 * time.Millisecond):
	}
	if _, err = os.Stat(half); err != nil {
		t.Errorf("what a round writes is gone: %v", err)
	}
	if err = release(); err != nil {
		t.Fatal(err)
	}
	if err = <-ended; err == nil {
		t.Error("from nobody it takes something")
	}
	if _, err = os.Stat(half); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the half of a visit stays: %v", err)
	}
}

// TestARoundWaitsForAVisit is the history that a visit holds until its end.
func TestARoundWaitsForAVisit(t *testing.T) {
	t.Parallel()

	pcs, _ := served(t, desk, lap)
	state := pcs[desk].device.State
	ended, begun := filepath.Join(state, "ended"), filepath.Join(state, "begun")
	visit := make(chan error)
	go func() {
		visit <- pcs[desk].History.Take(t.Context(), lap, "ssh://nobody/none",
			"sh -c 'touch "+begun+"; sleep 1; touch "+ended+"; exit 1'")
	}()
	for _, err := os.Stat(begun); err != nil; _, err = os.Stat(begun) {
		time.Sleep(10 * time.Millisecond)
	}
	release, err := place.Hold(filepath.Join(state, "history", "taking"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(ended); err != nil {
		t.Errorf("a round writes while a visit does: %v", err)
	}
	if err = errors.Join(release(), t.Context().Err()); err != nil {
		t.Fatal(err)
	}
	if err = <-visit; err == nil {
		t.Error("from nobody it takes something")
	}
}

// TestForgetsWhatIsGone is a server that left the folder, and a file taken long ago.
func TestForgetsWhatIsGone(t *testing.T) {
	t.Parallel()

	pcs, server := served(t, desk, lap)
	pcs[lap].rounds()
	one := pcs[desk]
	one.beside(server)
	one.rounds()
	if done, servers := one.knew(); done != 1 || servers != 2 {
		t.Fatalf("it knows %d files and %d servers", done, servers)
	}
	server.empties()
	one.device.Delete("devices/bb8.json")
	one.signs("one server less")
	one.later(8 * 24 * time.Hour)
	one.rounds()
	if done, servers := one.knew(); done != 0 || servers != 1 {
		t.Fatalf("it still knows %d files and %d servers", done, servers)
	}
}
