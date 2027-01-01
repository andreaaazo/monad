// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,maintidx // Names and fixtures are the specification.
package look_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
)

const ended = "A look ended while it read what desk gave. It tries again within the hour"

// gets is how many changes some hold, less those of one with a ^ before it.
func (home *home) gets(changes ...string) int {
	home.tb.Helper()

	count, err := strconv.Atoi(home.Git(append([]string{"rev-list", "--count"}, changes...)...))
	if err != nil {
		home.tb.Fatal(err)
	}

	return count
}

// TestAFloodIsReadInPieces is bed, which reads a few signatures at each look: the thief is
// out at the first one, and the rest comes once all is read.
func TestAFloodIsReadInPieces(t *testing.T) {
	t.Parallel()

	const some = 15

	desk, bed := flooded(t)
	bed.one.Limits.Read = some
	desk.tells(bed, shared)
	// The first look reads one more, the last: by whose word the devices are.
	left := bed.gets("refs/devices/desk", "^"+shared) - some
	for range 2 {
		said := others(bed.looks())
		if !slices.Equal(says(said), []string{
			fmt.Sprintf("Still reading what desk gave: %d changes are left", left),
		}) || said[0].Kind != notice.Reading || bed.is(thief) || !bed.is("devices/desk.json") {
			t.Fatalf("%d are left, the thief is in %v: %+v", left, bed.is(thief), said)
		}
		bed.switches()
		left -= some + 1
	}
	bed.looks()
	bed.keeps()
	desk.hears(bed)
	if !alike(desk, bed) || bed.is(thief) {
		t.Fatal("once all is read, the two are not alike")
	}
}

// TestAFolderThatIsFullEmptiesOnceTheThiefIsOut is bed, which may hold less than what a thief
// gives: it says so, and by whom. Desk took it all, and put the thief out: that makes room.
func TestAFolderThatIsFullEmptiesOnceTheThiefIsOut(t *testing.T) {
	t.Parallel()

	desk, bed := flooded(t)
	bed.Write("devices/a-stick.json", `{ "opens": "age1pq1abc", "version": 1 }`+"\n")
	bed.means("a stick, which signs nothing")
	bed.keeps()
	bed.one.Limits.Hold = 30
	desk.Git("update-ref", "refs/heads/before", "refs/monad/folder^")
	desk.tells(bed, "refs/heads/before")
	count := bed.gets("refs/devices/desk", shared)
	theirs := bed.gets("--committer=thief", "refs/devices/desk")
	for range 2 {
		said := others(bed.looks())
		if !slices.Equal(says(said), []string{fmt.Sprintf("Nothing more is taken from desk: with "+
			"it the folder would hold %d changes, more than 30, and thief made %d of them. If you "+
			"did not, thief is in other hands. Type: sudo monad-folder put-out thief",
			count, theirs)}) ||
			said[0].Kind != notice.Refused || !bed.is(thief) || bed.is("people/bob/notes") {
			t.Fatalf("%d by hand: it says %+v", theirs, said)
		}
	}

	bed.hears(desk)
	bed.keeps()
	desk.hears(bed)
	if !alike(desk, bed) || bed.is(thief) {
		t.Fatal("with the thief out, there is no room")
	}
}

// TestALookThatEndedNamesWhatItRead is one that the kernel ended while a change arrived: the
// next takes no more of it than who is in, and says so, for an hour. One that ended even there
// takes nothing.
//
//nolint:cyclop,gocognit // It is one story, told twice.
func TestALookThatEndedNamesWhatItRead(t *testing.T) {
	t.Parallel()

	for _, also := range []string{"", " words"} {
		homes := house(t, "desk", "bed", "thief")
		desk, bed, stolen := homes[0], homes[1], homes[2]
		desk.edits(person, "k1 = 1", "k1 = 9")
		desk.puts(stolen)
		desk.tells(bed, shared)
		mark := filepath.Join(bed.one.Run, "taking")
		note := "desk " + desk.Git("rev-parse", shared) + " " + bed.Git("rev-parse", shared)
		if err := os.WriteFile(mark, []byte(note+also), 0o600); err != nil {
			t.Fatal(err)
		}

		said := others(bed.looks())
		if !slices.Equal(says(said), []string{ended}) || said[0].Kind != notice.Refused ||
			bed.holds(person, "k1 = 9") || bed.is(thief) != (also != "") {
			t.Fatalf("%q: the thief is in %v: %+v", also, bed.is(thief), said)
		}
		bed.switches()
		bed.looks()
		if bed.holds(person, "k1 = 9") {
			t.Fatalf("%q: the next look takes the rest", also)
		}
		old := time.Now().Add(-2 * time.Hour)
		if err := os.Chtimes(mark, old, old); err != nil {
			t.Fatal(err)
		}
		bed.hears(desk)
		bed.keeps()
		desk.hears(bed)
		if _, err := os.Stat(mark); err == nil || !alike(desk, bed) {
			t.Fatalf("%q: an hour later it is not taken", also)
		}
	}
}

// TestWhoEndedALookGoesLast is a device that gives something new again after a look ended over
// it: what another says is taken first.
func TestWhoEndedALookGoesLast(t *testing.T) {
	t.Parallel()

	for _, isNoted := range []bool{false, true} {
		homes := house(t, "desk", "bed", "a-thief")
		desk, bed, stolen := homes[0], homes[1], homes[2]
		for _, home := range []*home{desk, stolen} {
			home.edits(person, "k1 = 1", "k1 = "+home.name)
			home.keeps()
			home.tells(bed, shared)
		}
		if isNoted {
			note := []byte(
				"a-thief " + strings.Repeat("0", 64) + " " + bed.Git("rev-parse", shared),
			)
			if err := os.WriteFile(filepath.Join(bed.one.Run, "taking"), note, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		bed.looks()
		if bed.holds(person, "k1 = desk") != isNoted {
			t.Errorf("noted %v: bed holds\n%s", isNoted, bed.Read(person))
		}
	}
}

// TestOnlyALookThatEndedIsNoted is one whose time is over while a change arrives, one that is
// stopped, as at the end of the day, and one that a power cut ends.
func TestOnlyALookThatEndedIsNoted(t *testing.T) {
	t.Parallel()

	again := arrives(t)
	for what, stops := range map[string]func(bed *home, stop context.CancelFunc) error{
		"its time": func(*home, context.CancelFunc) error {
			time.Sleep(time.Second)

			return context.DeadlineExceeded
		},
		"a stop": func(_ *home, stop context.CancelFunc) error {
			stop()

			return context.Canceled
		},
		"a cut": func(bed *home, _ context.CancelFunc) error {
			bed.one.Run = t.TempDir()

			return errCut
		},
	} {
		desk, bed := again()
		desk.tells(bed, shared)
		bed.one.Run = t.TempDir()
		ctx, stop := context.WithCancel(t.Context())
		if what == "its time" {
			ctx, stop = context.WithTimeout(t.Context(), time.Second)
		}
		bed.one.Step = func() error { return stops(bed, stop) }
		if err := bed.one.Once(ctx); err == nil {
			t.Fatalf("%s: the look did not end", what)
		}
		stop()
		bed.one.Step = nil
		_, err := os.Stat(filepath.Join(bed.one.Run, "taking"))
		if (err == nil) != (what == "its time") {
			t.Errorf("%s: a note is there: %v", what, err == nil)
		}
	}
}

// flooded is desk, that took two floods of a thief, each with a line and a lie on who is in,
// then put it out, and bed, that heard none of it.
func flooded(t *testing.T) (desk, bed *home) {
	t.Helper()

	const flood = 20

	homes := house(t, "desk", "bed", "thief")
	desk, bed, stolen := homes[0], homes[1], homes[2]
	for range 2 {
		tip := stolen.Git("rev-parse", shared)
		for place := range flood {
			stolen.Write("people/bob/notes", strconv.Itoa(place)+"\n")
			tip = stolen.signs(tip)
		}
		stolen.tells(desk, tip)
		desk.looks()
		desk.keeps()
		stolen.hears(desk)
		stolen.keeps()
	}
	if !desk.is("people/bob/notes") {
		t.Fatal("desk did not take the floods: the test tries nothing")
	}
	desk.puts(stolen)

	return desk, bed
}

// says is each text that a look has to say.
func says(said []notice.Notice) []string {
	texts := make([]string, 0, len(said))
	for _, one := range said {
		texts = append(texts, one.Text)
	}

	return texts
}
