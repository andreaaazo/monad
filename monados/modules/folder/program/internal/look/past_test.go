// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec // As in look_test.go.
package look_test

import (
	"crypto/rand"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const mebibyte = 1 << 20

// TestEachVersionOfAFileCounts is a folder that held much before, and a video: it stays here, with
// the reason, while the rest goes on, and it stays once small edits filled what was left. Then a
// terminal says that no copy can be made, and the small edits go on all the same.
func TestEachVersionOfAFileCounts(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	desk.Write("video", rough(t, 3*mebibyte))
	for _, held := range []int{253 * mebibyte, 255*mebibyte - 1, 300 * mebibyte} {
		desk.held(held)
		line := "k1 = " + strconv.Itoa(held)
		desk.edits(person, strings.Fields(desk.Read(person))[0]+" = ", "k1 = "+strconv.Itoa(held)+" # ")
		desk.goes()
		desk.held(held)
		said := says(desk.looks())
		bed.hears(desk)
		if bed.is("video") || !bed.holds(person, line) || len(said) == 0 || said[0] !=
			"With video the folder would hold more than 256 MiB, with what it held before, and no "+
				"other device would take it: that stays here, and the rest goes on. Move it out of "+
				"the folder" {
			t.Fatalf("after %d MiB bed has it %v, and desk says %q", held>>20, bed.is("video"), said)
		}
		if isFull := len(said) == 2 && strings.HasPrefix(said[1], "The folder holds more than 256 "+
			"MiB with what it held before, so no server and no new PC takes it. "); isFull !=
			(held > 255*mebibyte) {
			t.Errorf("after %d MiB desk says %q", held>>20, said)
		}
	}
}

// TestWhatTheHistoryHoldsCostsNothing is a large file with no room left: under another name, and once
// it is put back after it was deleted.
func TestWhatTheHistoryHoldsCostsNothing(t *testing.T) {
	t.Parallel()

	homes := house(t, "desk", "bed")
	desk, bed := homes[0], homes[1]
	film := rough(t, 3*mebibyte)
	desk.Write("film", film)
	desk.goes()
	desk.held(254 * mebibyte)
	desk.Delete("film")
	desk.Write("films/film", film)
	desk.goes()
	bed.hears(desk)
	if !bed.is("films/film") || bed.is("film") {
		t.Fatalf("under another name it goes from bed: %+v", desk.looks())
	}
	desk.Delete("films")
	desk.goes()
	desk.held(254 * mebibyte)
	desk.Write("film", film)
	desk.goes()
	bed.hears(desk)
	if !bed.is("film") {
		t.Fatalf("put back it stays here: %+v", desk.looks())
	}
}

// TestALargeFileOfTheOthersKeepsItsVersions is one that bed has, in another version of the same size
// beside a new one: with no room for both the new one stays, and with room for none the folder says
// which it is.
func TestALargeFileOfTheOthersKeepsItsVersions(t *testing.T) {
	t.Parallel()

	for held, want := range map[int]string{
		250 * mebibyte: "With video the folder would hold more than ",
		253 * mebibyte: "Nothing leaves the folder, nor comes: it holds more than 10000 files and " +
			"folders, or 256 MiB, with what it held before: each version of disk.img stays. ",
	} {
		desk := house(t, "desk", "bed")[0]
		desk.Write("disk.img", rough(t, 4*mebibyte))
		desk.goes()
		desk.held(held)
		desk.Write("disk.img", rough(t, 4*mebibyte))
		desk.Write("video", rough(t, 5*mebibyte))
		desk.goes()
		desk.held(held + 4*mebibyte)
		said := says(desk.looks())
		if len(said) != 1 || !strings.HasPrefix(said[0], want) || desk.hands("video") {
			t.Errorf("after %d MiB desk says %q", held>>20, said)
		}
	}
}

// TestAFileTooLargeAloneHidesNoOther is one that no state takes, beside one that only the history has
// no room for: both stay, each with its reason.
func TestAFileTooLargeAloneHidesNoOther(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk", "bed")[0]
	desk.held(253 * mebibyte)
	desk.grows("iso", 257*mebibyte)
	desk.Write("video", rough(t, 5*mebibyte))
	desk.goes()
	said := desk.looks()
	if len(said) != 2 || said[0].Kind != notice.Left || said[0].Files[0] != "iso" ||
		said[1].Files[0] != "video" || desk.hands("video") || desk.hands("iso") {
		t.Fatalf("desk says %+v", said)
	}
}

// TestACommitOfWhatStaysHereIsTakenBack is one by hand with a large file, with no room left, and one
// of a word: only the first is refused.
func TestACommitOfWhatStaysHereIsTakenBack(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk", "bed")[0]
	desk.held(255*mebibyte - 1)
	desk.edits(person, "k1 = 1", "k1 = desk")
	desk.means("one word")
	desk.goes()
	if !strings.Contains(desk.Git("show", shared+":"+person), "k1 = desk") {
		t.Fatalf("a word is held back: %+v", desk.looks())
	}
	desk.held(253 * mebibyte)
	desk.Write("video", rough(t, 5*mebibyte))
	desk.means("a video")
	desk.goes()
	said := says(desk.looks())
	if desk.hands("video") || len(said) == 0 || !strings.Contains(said[0], "would stay with each of "+
		"your devices for good, and it holds more than 10000 files and folders, or 256 MiB, with what "+
		"it held before. ") {
		t.Fatalf("desk says %q", said)
	}
}

// TestACopyIsWeighedAsItIsPacked is a log of some MiB with a line more each time: Git keeps each version
// whole, and a copy holds little more than one.
func TestACopyIsWeighedAsItIsPacked(t *testing.T) {
	t.Parallel()

	desk := house(t, "desk", "bed")[0]
	log := rough(t, 2*mebibyte)
	for at := range 4 {
		log += strconv.Itoa(at) + "\n"
		desk.Write("log", log)
		desk.goes()
	}
	place := filepath.Join(desk.State, "history", "past.json")
	known := map[string]any{"change": desk.Git("rev-parse", shared), "kept": 254 * mebibyte}
	content, err := json.Marshal(known)
	if err != nil {
		t.Fatal(err)
	}
	trial.Fill(t, filepath.Dir(place), map[string]string{"past.json": string(content)})
	desk.Write("video", rough(t, 5*mebibyte))
	desk.goes()
	if said := desk.looks(); !desk.hands("video") {
		now, _ := os.ReadFile(place)
		t.Fatalf("it knows %s, and says %+v", now, said)
	}
}

// hands says whether this home gives the others a file.
func (home *home) hands(file string) bool {
	home.tb.Helper()

	return home.Git("ls-tree", "-r", "--name-only", shared, "--", file) != ""
}

// held writes that what this home gave holds so many bytes.
func (home *home) held(size int) {
	home.tb.Helper()

	content, err := json.Marshal(map[string]any{
		"change": home.Git("rev-parse", shared), "kept": size, "packed": size,
	})
	if err != nil {
		home.tb.Fatal(err)
	}
	trial.Fill(home.tb, filepath.Join(home.State, "history"),
		map[string]string{"past.json": string(content)})
}

// rough is a file that nothing makes smaller.
func rough(t *testing.T, size int) string {
	t.Helper()

	made := make([]byte, size)
	if _, err := rand.Read(made); err != nil {
		t.Fatal(err)
	}

	return string(made)
}
