// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx // A seed must replay its story.
package look_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
)

const (
	stories = 8
	turns   = 16
	written = 12
	theirs  = 4
	longest = 2 * time.Minute

	// Stood is a seed whose story once had no end, and under one whose thief left a word under
	// a question.
	stood = 400_004
	under = 1_900_168

	// It is a seed whose device was let in again on one side of a join alone.
	again = 3_200_144

	bedKey    = "devices/bed.json"
	stolenKey = "devices/sofa.json"
)

// tale is a random story of three devices and of an owner who writes on each, also while a
// change arrives, and pulls the plug. Each word that they write is another one: it stays
// where they wrote it until they write over it, there or where they read it.
type tale struct {
	tb     testing.TB
	dice   *rand.Rand
	words  map[string]*home
	thief  *home
	homes  []*home
	before []string
	told   []string
	count  int
	open   bool
}

// limited is a test whose looks have a time of their own: a story that stands still fails by
// its seed.
type limited struct {
	testing.TB

	ctx context.Context //nolint:containedctx // It is what a test gives its looks.
}

func (limited *limited) Context() context.Context { return limited.ctx }

// cuts is the thief who puts bed out.
func (tale *tale) cuts() {
	tale.tells("sofa puts bed out")
	tale.thief.goes()
	tale.thief.Delete(bedKey)
	tale.thief.means("a lie")
	tale.thief.goes()
}

// ends brings all together: with no question open the devices are alike.
func (tale *tale) ends() {
	tale.tb.Helper()

	mine := slices.DeleteFunc(slices.Clone(tale.homes), func(home *home) bool {
		return home == tale.thief
	})
	asked := make(map[*home]bool)
	for range 4 {
		for _, home := range mine {
			home.goes()
			said := home.hears(tale.homes...)
			asked[home] = slices.ContainsFunc(said, func(one notice.Notice) bool {
				return one.Kind == notice.Clash
			})
			tale.holds("the end on " + home.name)
		}
	}
	for _, home := range mine {
		if tale.thief != nil {
			tale.isOut(home)
		}
	}
	if tale.open = slices.Contains(slices.Collect(maps.Values(asked)), true); tale.open {
		return
	}
	for _, home := range mine {
		if !alike(mine[0], home) {
			tale.fails(home.name + " is not like desk")
		}
	}
}

func (tale *tale) fails(what string) {
	tale.tb.Helper()

	tale.tb.Fatalf("%s:\n%s", what, strings.Join(tale.told, "\n"))
}

// hears is a visit, sometimes with the owner who writes in the middle, or with a cut.
func (tale *tale) hears(home *home) {
	other := tale.homes[tale.dice.IntN(len(tale.homes))]
	moment, cut := 1+tale.dice.IntN(16), tale.dice.IntN(3) == 0
	tale.tells("%s hears %s, at step %d, cut %v", home.name, other.name, moment, cut)

	steps := 0
	home.one.Step = func() error {
		steps++
		if steps != moment {
			return nil
		}
		tale.writes(home)
		if cut {
			return errCut
		}

		return nil
	}
	if home != other {
		other.tells(home, shared)
	}
	if err := home.one.Once(tale.tb.Context()); err != nil && !errors.Is(err, errCut) {
		tale.fails(err.Error())
	}
	home.one.Step = nil
}

// holds wants each word where the owner wrote it.
func (tale *tale) holds(when string) {
	tale.tb.Helper()

	for word, home := range tale.words {
		if !home.holds(person, word) {
			tale.fails(when + ": " + word + " is lost on " + home.name)
		}
	}
}

// isOut wants nothing of the thief, but what the one that put it out had seen.
func (tale *tale) isOut(home *home) {
	tale.tb.Helper()

	for word := range strings.FieldsSeq(home.Read(person)) {
		if strings.HasPrefix(word, "sofa") && !slices.Contains(tale.before, word) {
			tale.fails(home.name + " holds " + word + " of the thief")
		}
	}
	if home.is(stolenKey) || !home.is(bedKey) {
		tale.fails(fmt.Sprintf("on %s the thief is in %v, bed %v", home.name,
			home.is(stolenKey), home.is(bedKey)))
	}
}

func (tale *tale) plays() {
	tale.tb.Helper()

	for turn := range turns {
		home := tale.homes[tale.dice.IntN(len(tale.homes))]
		switch tale.dice.IntN(5) {
		case 0:
			tale.writes(home)
		case 1:
			tale.tells("%s keeps", home.name)
			home.goes()
		default:
			tale.hears(home)
		}
		if turn == turns/4 && len(tale.homes) > 3 {
			tale.cuts()
		}
		if turn == turns/2 && tale.thief != nil {
			tale.puts()
		}
		tale.holds("turn " + strconv.Itoa(turn))
	}
}

// puts is the owner who puts the thief out, on the first device.
func (tale *tale) puts() {
	desk := tale.homes[0]
	desk.goes()
	tale.before = append(strings.Fields(desk.Read(person)), "")
	tale.tells("desk puts sofa out, bed in is %v", desk.is(bedKey))
	desk.Write(bedKey, presents(tale.tb, tale.homes[1].Key))
	desk.Delete(stolenKey)
	desk.means("it is stolen")
	desk.looks()
	desk.looks()
}

func (tale *tale) tells(form string, words ...any) {
	tale.told = append(tale.told, fmt.Sprintf(form, words...))
}

// writes is a new word in a line. The thief has lines of its own: what is honest there is
// not told apart from what is not.
func (tale *tale) writes(home *home) {
	line := tale.dice.IntN(written - theirs)
	if home == tale.thief {
		line = written - theirs + tale.dice.IntN(theirs)
	}
	tale.count++
	word := home.name + strconv.Itoa(tale.count) + ";"
	key := "k" + strconv.Itoa(line) + " = "
	content := home.Read(person)
	old := strings.Fields(content[strings.Index(content, key)+len(key):])[0]
	home.Write(person, strings.Replace(content, key+old, key+word, 1))
	tale.tells("%s writes %s%s over %s", home.name, key, word, old)
	delete(tale.words, old)
	if home != tale.thief {
		tale.words[word] = home
	}
}

// TestNoStoryLosesAWord plays the stories of an owner whose devices are all theirs, of one of
// whom a device is stolen and put out, and of a thief who puts an honest one out before. At
// least a third end with no question open.
func TestNoStoryLosesAWord(t *testing.T) {
	t.Parallel()

	var open atomic.Int32
	seeds := played(t, stories, stood, under, again)
	t.Cleanup(func() {
		if int(open.Load()) > len(seeds)*2/3 {
			t.Errorf("%d of %d stories end with a question", open.Load(), len(seeds))
		}
	})
	for _, seed := range seeds {
		t.Run(strconv.FormatUint(seed, 10), func(t *testing.T) {
			t.Parallel()

			ctx, end := context.WithTimeout(t.Context(), longest)
			t.Cleanup(end)
			tale := begins(t, seed)
			for _, home := range tale.homes {
				home.tb = &limited{TB: t, ctx: ctx}
			}
			tale.plays()
			tale.ends()
			if tale.open {
				open.Add(1)
			}
		})
	}
}

// begins is three devices with the lines that the owner writes. In half of the stories the
// third one is stolen.
func begins(t *testing.T, seed uint64) *tale {
	t.Helper()

	names := []string{"desk", "bed", "sofa"}
	if seed%4 == 0 {
		names = append(names, "lamp")
	}
	tale := &tale{
		dice: rand.New(rand.NewPCG(seed, 0)), homes: house(t, names...), tb: t,
		words: make(map[string]*home),
	}
	lines := make([]string, 0, written)
	for line := range written {
		lines = append(lines, fmt.Sprintf("k%d = 0;\n\n\n", line))
	}
	tale.homes[0].Write(person, strings.Join(lines, ""))
	tale.homes[0].keeps()
	for _, home := range tale.homes[1:] {
		home.hears(tale.homes[0])
		home.keeps()
	}
	if seed%2 == 0 {
		tale.thief = tale.homes[2]
	}

	return tale
}

// played is the seeds of some stories: the fixed ones, each red once, and a few more. By hand
// it is many of them: MONAD_STORIES=1001-1600 is all from the one to the other.
func played(t *testing.T, few uint64, fixed ...uint64) []uint64 {
	t.Helper()

	first, last := uint64(1), few
	if many := os.Getenv("MONAD_STORIES"); many != "" {
		if _, err := fmt.Sscanf(many, "%d-%d", &first, &last); err != nil {
			t.Fatalf("MONAD_STORIES is as 1001-1600: %v", err)
		}
		fixed = nil
	}
	seeds := slices.Clone(fixed)
	for seed := first; seed <= last; seed++ {
		seeds = append(seeds, seed)
	}

	return seeds
}
