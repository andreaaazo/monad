// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx // As in restore_test.go.
package restore_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/restore"
)

// family is a house whose first PC, old, let in the others, and was sold since.
type family struct {
	*stick

	old, desk, bed *home
}

// told is a story of a copy, and what it gives back.
type told struct {
	tells func(family *family)
	gives string
}

// TestAfterTheFirstPCWasSold is who counts once the PC that let in all the others is out. The
// history alone does not say who let that one in: the list does, by what the owner held then.
func TestAfterTheFirstPCWasSold(t *testing.T) {
	t.Parallel()

	for name, one := range kept() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			family := settle(t)
			one.tells(family)
			family.gives(one.gives)
		})
	}
	for name, tells := range strangers() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			family := settle(t)
			tells(family)
			family.refuses(restore.ErrStranger, "no device that this stick knows signed it")
		})
	}
}

// TestTheOneOfTwoThatTheOwnerNames counts by the change of the list too, which only the other
// one holds.
func TestTheOneOfTwoThatTheOwnerNames(t *testing.T) {
	t.Parallel()

	family := settle(t)
	family.sells()
	family.bed.writes("of bed")
	beside := family.copies(family.bed, early)
	family.desk.writes("of desk")
	family.closes(family.desk, family.bed)
	family.copies(family.desk, late)
	family.refuses(restore.ErrApart)

	stick := family.folder
	named, empty := filepath.Join(
		stick,
		"mine.age",
	), filepath.Join(
		stick,
		"machines-2026-01-01.age",
	)
	err := errors.Join(
		os.Rename(filepath.Join(stick, beside), named), os.WriteFile(empty, nil, files),
	)
	if err != nil {
		t.Fatal(err)
	}
	family.folder = named
	family.gives("of bed")
	family.takes(t.TempDir(), "Your folder is back, as bed changed it on "+
		time.Now().Format(time.DateOnly)+": mine.age."+offline)
	family.folder = empty
	family.refuses(restore.ErrStranger, "/machines-2026-01-01.age' | tar")
}

func settle(t *testing.T) *family {
	t.Helper()

	stick, old := begin(t)
	desk, bed := live(t, "desk"), live(t, "bed")
	old.Git("mv", "devices/desk.json", "devices/old.json")
	old.presents(desk)
	old.lets(bed)
	desk.follows(old)
	bed.follows(old)

	return &family{bed: bed, desk: desk, old: old, stick: stick}
}

// befriends is a thief with the history of a device, who lets in a friend by a key of their
// own: the copy is of that friend.
func (family *family) befriends(home *home) *home {
	thief, friend := live(family.tb, "thief"), live(family.tb, "friend")
	thief.follows(home)
	thief.presents(thief)
	thief.lets(friend)
	friend.follows(thief)
	friend.writes("of a thief")
	family.copies(friend, early)

	return friend
}

// gives is a restore that ends well, with what the last device wrote.
func (family *family) gives(want string) {
	family.tb.Helper()

	folder := family.tb.TempDir()
	family.takes(folder, "")
	given, err := os.ReadFile(filepath.Join(folder, person))
	if err != nil || string(given) != want {
		family.tb.Errorf("it gives back %q, not %q: %v", given, want, err)
	}
}

// leaves is a copy that does not count, over the last change of a device.
func (family *family) leaves(home *home) {
	thief := live(family.tb, "thief")
	thief.follows(home)
	thief.writes("of a thief")
	family.copies(thief, late)
}

// sells is the first PC that goes, by the word of the second, which the third hears.
func (family *family) sells() {
	family.desk.Delete("devices/old.json")
	family.desk.gives()
	family.bed.follows(family.desk)
}

// writes is an edit of the owner, signed.
func (home *home) writes(content string) {
	home.Write(person, content)
	home.gives()
}

// kept is each copy of the owner that may be there then, and what it gives back.
func kept() map[string]told {
	return map[string]told{
		"before the list": {gives: "of bed", tells: func(family *family) {
			family.sells()
			family.closes(family.desk, family.bed)
			family.bed.writes("of bed")
			family.copies(family.bed, early)
		}},
		"after the list": {gives: "of bed", tells: func(family *family) {
			family.closes(family.desk, family.old, family.bed)
			family.sells()
			family.bed.writes("of bed")
			family.copies(family.bed, early)
		}},
		"and the second one too": {gives: "of bed", tells: func(family *family) {
			family.sells()
			family.bed.Delete("devices/desk.json")
			family.bed.gives()
			family.closes(family.bed)
			family.bed.writes("of bed")
			family.copies(family.bed, early)
		}},
		"and one came after the list": {gives: "of lamp", tells: func(family *family) {
			family.sells()
			family.closes(family.desk, family.bed)
			lamp := live(family.tb, "lamp")
			family.bed.lets(lamp)
			lamp.follows(family.bed)
			lamp.writes("of lamp")
			family.copies(lamp, early)
		}},
		"in the copy of the list": {gives: "of desk", tells: func(family *family) {
			family.sells()
			family.desk.writes("of desk")
			family.closes(family.desk, family.bed)
			family.copies(family.desk, early)
		}},
		"in a copy older than the list": {gives: "of bed", tells: func(family *family) {
			family.sells()
			family.bed.writes("of bed")
			family.copies(family.bed, early)
			family.desk.follows(family.bed)
			family.desk.writes("of desk")
			family.closes(family.desk, family.bed)
			family.leaves(family.desk)
		}},
		"in a copy beside the list": {gives: "of bed", tells: func(family *family) {
			family.sells()
			family.bed.writes("of bed")
			family.copies(family.bed, early)
			family.desk.writes("of desk")
			family.closes(family.desk, family.bed)
			family.leaves(family.desk)
		}},
	}
}

// strangers is each copy that must give nothing back then.
func strangers() map[string]func(family *family) {
	return map[string]func(family *family){
		"but the copy is of a friend of a thief": func(family *family) {
			family.sells()
			family.closes(family.desk, family.bed)
			family.befriends(family.bed)
		},
		"but that friend is beside the list": func(family *family) {
			family.sells()
			family.befriends(family.bed)
			family.desk.writes("of desk")
			family.closes(family.desk, family.bed)
			family.leaves(family.desk)
		},
		"but that friend is on the list": func(family *family) {
			family.sells()
			friend := family.befriends(family.bed)
			family.desk.writes("of desk")
			family.closes(family.desk, family.bed, friend)
			family.leaves(family.desk)
		},
		"but no copy holds the change of the list": func(family *family) {
			family.sells()
			family.copies(family.desk, early)
			family.desk.writes("of desk")
			family.closes(family.desk, family.bed)
		},
		"but the copy is of another history": func(family *family) {
			family.sells()
			family.desk.writes("of desk")
			family.closes(family.desk, family.bed)
			other := live(family.tb, "other")
			other.writes("of a thief")
			family.copies(other, early)
			family.leaves(family.desk)
		},
	}
}
