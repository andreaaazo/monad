// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:godoclint,gosec,maintidx // A seed must replay its story.
package halves_test

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// seeded is where the seeds start, so that some of the stories lose a write by a number.
const seeded = 62000

// note is what a replace writes down of the last disk that it put in, and never takes away: the
// disks in use at each add that is no command of a person, by the identity that mdadm draws.
type note struct {
	disk   *disk
	beside []uint64
}

func (kept *note) hears(tale *story) func(format string, words ...any) {
	return func(format string, words ...any) {
		if !strings.Contains(format, "joins as a spare") {
			return
		}
		each, named := words[0].(*disk)
		typed, told := words[1].(bool)
		if !named || !told || typed || each != kept.disk && each.super != (super{}) {
			return
		}
		kept.disk, kept.beside = each, nil
		for _, used := range tale.having(whole, whole) {
			kept.beside = append(kept.beside, used.identity)
		}
	}
}

func (kept *note) names(used *disk) bool {
	return slices.Contains(kept.beside, used.identity)
}

func TestANewDiskEntersByWhoWasBesideItAndLosesNothing(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		knows func(kept *note, used *disk) bool
		loses bool
	}{
		"by their identities": {(*note).names, false},
		"by their numbers":    {func(*note, *disk) bool { return true }, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			entered, lost := 0, 0
			for seed := range uint64(5 * stories / 4) {
				shape := [][2]uint16{{2, 2}, {3, 2}, {4, 2}, {3, 3}, {4, 3}}[seed%5]
				came, gone := recorded(shape, seeded+seed/5, test.knows)
				entered, lost = entered+came, lost+gone
			}
			t.Logf("%d entered, %d held the only copy of a write", entered, lost)
			if entered == 0 || (lost > 0) != test.loses {
				t.Errorf("%d of %d held the only copy of a write", lost, entered)
			}
		})
	}
}

// The power goes as md gives the new disk its place, before anything is written down of it. The
// disk
// starts again in that place, its source dies, and it is a spare again, with the only copy of a
// write. The disk in use then has the number of the one that was beside it, and is another.
func TestThePowerThatGoesAsMdGivesThePlaceLosesNothing(t *testing.T) {
	t.Parallel()

	shape, seed := [2]uint16{4, 3}, uint64(6136)
	if _, lost := recorded(shape, seed, func(*note, *disk) bool { return true }); lost != 1 {
		t.Errorf("by its number the disk in use costs %d writes, want the story of one", lost)
	}
	if _, lost := recorded(shape, seed, (*note).names); lost != 0 {
		t.Errorf("by its identity the disk in use costs %d writes, want none", lost)
	}
}

// recorded lets in the disk of the record with no look at its bitmap, the other sign of a copy that
// was cut: who was beside it is to be enough alone.
func recorded(
	shape [2]uint16, seed uint64, knows func(kept *note, used *disk) bool,
) (entered, lost int) {
	looks, kept := rand.New(rand.NewPCG(seed, 1)), &note{}
	by := guard{ask: consult, tells: both, hears: true}
	tale := &story{chained: true, dice: rand.New(rand.NewPCG(seed, seed))}
	tale.tellf = kept.hears(tale)
	tale.ask = func(left *disk, inside []*disk, named []uint64) ([]string, error) {
		blind := looks.IntN(4) == 0
		if stays, _ := by.weighs(left, inside, blind); !stays {
			return consult(left, inside, named)
		}
		if left != kept.disk || left.kind != idle ||
			slices.ContainsFunc(tale.having(whole, whole), func(used *disk) bool {
				_, apart := consult(left, []*disk{used}, nil)

				return apart != nil || !knows(kept, used)
			}) {
			return nil, errCut
		}
		entered++
		if tale.alone(left) != 0 {
			lost++
		}

		return []string{"--add-spare"}, nil
	}
	playOn(tale, shape)

	return entered, lost
}
