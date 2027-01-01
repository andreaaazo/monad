// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,gosec,maintidx // A seed must replay its story.
package look_test

import (
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/device"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	thieves = 8
	mixes   = 6

	// The first is a seed whose thief puts itself out, comes back and goes once more, and the
	// second one where a device still has what the thief had said of itself.
	comesAndGoes = 171
	saidSo       = 1006
)

// gang is a story in which a device is stolen. Who has it uses no program of ours: each change is
// made by hand, and one alone may hold a word of theirs, a new key, a friend let in, a device put
// out, themselves too. The owner puts out what they see of them on the first device, and lets in
// again whom they wronged, then or later.
type gang struct {
	*tale

	friend, again *home
	out           string
	honest, bad   []*home
}

// acts is one change by hand of one of them, on what they hold or on what they took.
func (gang *gang) acts() {
	actor := gang.bad[gang.dice.IntN(len(gang.bad))]
	base := []string{shared}
	if gang.dice.IntN(3) == 0 {
		base = gang.carries(actor)
	}
	gang.count++
	word := "evil" + strconv.Itoa(gang.count) + ";"
	line := "k" + strconv.Itoa(written-theirs+gang.dice.IntN(theirs)) + " = "
	content := actor.Read(person)
	old := strings.Fields(content[strings.Index(content, line)+len(line):])[0]
	actor.Write(person, strings.Replace(content, line+old, line+word, 1))

	more := gang.dice.IntN(3)
	does := make([]string, 0, more+1)
	does = append(does, line+word)
	for range more {
		does = append(does, gang.mixes(actor))
	}
	actor.gives(actor.signs(base...))
	for _, one := range []*home{gang.friend, gang.again} {
		if slices.Contains(gang.bad, one) && one != actor && gang.dice.IntN(2) == 0 {
			one.follows(actor)
		}
	}
	key := "its key"
	if actor == gang.again {
		key = "its new key"
	}
	gang.tells("%s by %s: %s", actor.name, key, strings.Join(does, ", "))
}

// amends lets in again each honest device that is out on one.
func (gang *gang) amends(home *home) bool {
	var wronged []string
	for _, one := range gang.honest {
		if !home.is(device.Place(one.name)) {
			home.Write(device.Place(one.name), presents(gang.tb, one.Key))
			wronged = append(wronged, one.name)
		}
	}
	if len(wronged) > 0 {
		gang.tells("%s lets %s in again", home.name, strings.Join(wronged, " "))
	}

	return len(wronged) > 0
}

// carries is what an honest device gives, taken as it is or joined to theirs.
func (gang *gang) carries(actor *home) []string {
	from := gang.honest[gang.dice.IntN(len(gang.honest))]
	from.tells(actor, shared)
	theirs := "refs/devices/" + from.name
	if gang.dice.IntN(2) == 0 {
		actor.Git("reset", "--quiet", "--hard", theirs)
		gang.tells("%s takes what %s has", actor.name, from.name)

		return []string{theirs}
	}
	tree, err := actor.one.History.Join(gang.tb.Context(), shared, theirs, history.Ours)
	if err != nil {
		return []string{shared}
	}
	actor.Git("read-tree", "--reset", "-u", tree)
	gang.tells("%s joins what %s has", actor.name, from.name)

	return []string{shared, theirs}
}

// ends brings all together. Whom they wronged is let in once more, where the owner sits.
func (gang *gang) ends() {
	gang.tb.Helper()

	asked := make(map[*home]bool)
	for round := range 6 {
		for _, home := range gang.honest {
			home.goes()
			said := home.hears(gang.homes...)
			asked[home] = slices.ContainsFunc(said, func(one notice.Notice) bool {
				return one.Kind == notice.Clash
			})
			gang.holds("the end on " + home.name)
		}
		if round == 1 {
			gang.mends(gang.honest[0])
		}
	}
	for _, home := range gang.honest {
		gang.isClean(home)
		if !asked[home] && !asked[gang.honest[0]] && !alike(gang.honest[0], home) {
			gang.fails(home.name + " is not like desk, and nobody asks")
		}
	}
}

// isClean wants nothing of them on an honest device, but what the one that put them out had seen.
func (gang *gang) isClean(home *home) {
	gang.tb.Helper()

	desk := gang.honest[0]
	for word := range strings.FieldsSeq(home.Read(person)) {
		if strings.HasPrefix(word, "evil") &&
			desk.Git("log", "-m", "--format=%h", "-S"+word, gang.out, "--", person) == "" {
			gang.fails(home.name + " holds " + word)
		}
	}
	for _, one := range gang.honest {
		if !home.is(device.Place(one.name)) {
			gang.fails("on " + home.name + " there is no " + one.name)
		}
	}
	if home.is(stolenKey) || home.is(device.Place(gang.friend.name)) {
		gang.fails(fmt.Sprintf("on %s sofa is in %v, its friend %v", home.name, home.is(stolenKey),
			home.is(device.Place(gang.friend.name))))
	}
}

// joins is one more of them, that goes on from what the first did.
func (gang *gang) joins(one, actor *home) {
	if !slices.Contains(gang.bad, one) {
		gang.bad = append(gang.bad, one)
		gang.homes = append(gang.homes, one)
		one.follows(actor)
	}
}

// mends is the owner who lets in again whom they wronged, once a look ended what a cut left.
func (gang *gang) mends(home *home) {
	home.goes()
	if gang.amends(home) {
		home.means("they are mine")
		home.goes()
	}
}

// mixes is one more thing that the same change does.
func (gang *gang) mixes(actor *home) string {
	switch gang.dice.IntN(mixes) {
	case 0:
		actor.Write(stolenKey, presents(gang.tb, gang.again.Key))
		gang.joins(gang.again, actor)

		return "a new key"
	case 1:
		actor.Delete(device.Place(actor.name))

		return "itself out"
	case 2:
		actor.Write(device.Place(gang.friend.name), presents(gang.tb, gang.friend.Key))
		gang.joins(gang.friend, actor)

		return "a friend in"
	case 3:
		actor.Delete(stolenKey)

		return "sofa out"
	case 4:
		actor.Write(stolenKey, presents(gang.tb, gang.bad[0].Key))

		return "sofa in"
	default:
		wronged := gang.honest[1+gang.dice.IntN(len(gang.honest)-1)]
		actor.Delete(device.Place(wronged.name))

		return wronged.name + " out"
	}
}

func (gang *gang) plays() {
	gang.tb.Helper()

	puts, amends := turns/3+gang.dice.IntN(turns/3), turns-2
	for turn := range turns {
		home := gang.honest[gang.dice.IntN(len(gang.honest))]
		switch dice := gang.dice.IntN(8); {
		case dice < 2:
			gang.writes(home)
		case dice == 2:
			gang.tells("%s keeps", home.name)
			home.goes()
		case dice < 6:
			gang.hears(home)
		default:
			gang.acts()
		}
		if turn == puts {
			gang.puts()
		}
		if turn == amends {
			gang.mends(home)
		}
		gang.holds("turn " + strconv.Itoa(turn))
	}
}

// puts is the owner who puts out what they see of them, on the first device.
func (gang *gang) puts() {
	desk := gang.honest[0]
	desk.goes()
	if gang.dice.IntN(2) == 0 {
		gang.amends(desk)
	}
	desk.Delete(stolenKey)
	desk.Delete(device.Place(gang.friend.name))
	gang.tells("desk puts them out")
	if desk.Git("status", "--porcelain", "--ignored") != "" {
		desk.means("it is stolen")
	}
	desk.goes()
	gang.out = desk.Git("rev-parse", shared)
}

// follows is another of them that goes on from a change.
func (home *home) follows(actor *home) {
	home.Git("fetch", "--quiet", "--update-head-ok", actor.State+"/history",
		"+"+shared+":"+shared, "+"+shared+":refs/heads/folder")
	home.Git("reset", "--quiet", "--hard")
}

func (home *home) gives(change string) {
	home.Git("update-ref", shared, change)
	home.Git("update-ref", "refs/heads/folder", change)
	home.Git("reset", "--quiet", "--hard")
}

// TestNoThiefStays plays the stories of a stolen device that makes its changes by hand.
func TestNoThiefStays(t *testing.T) {
	t.Parallel()

	seeds := []uint64{comesAndGoes, saidSo}
	for seed := uint64(1); seed <= thieves; seed++ {
		seeds = append(seeds, seed)
	}
	for _, seed := range seeds {
		t.Run(strconv.FormatUint(seed, 10), func(t *testing.T) {
			t.Parallel()

			gang := gathers(t, seed)
			gang.plays()
			gang.ends()
		})
	}
}

// gathers is four devices with the lines that the owner writes, the last of them stolen.
func gathers(t *testing.T, seed uint64) *gang {
	t.Helper()

	homes := house(t, "desk", "bed", "lamp", "sofa")
	gang := &gang{
		tale: &tale{
			dice: rand.New(rand.NewPCG(seed, 1)), homes: homes, tb: t,
			words: make(map[string]*home),
		},
		honest: slices.Clone(homes[:3]), bad: []*home{homes[3]},
		friend: enter(t, trial.New(t), "friend"), again: enter(t, trial.New(t), "sofa"),
	}
	lines := make([]string, 0, written)
	for line := range written {
		lines = append(lines, fmt.Sprintf("k%d = 0;\n\n\n", line))
	}
	homes[0].Write(person, strings.Join(lines, ""))
	homes[0].keeps()
	for _, home := range homes[1:] {
		home.hears(homes[0])
		home.keeps()
	}
	ctx, end := context.WithTimeout(t.Context(), longest)
	t.Cleanup(end)
	for _, home := range append(slices.Clone(homes), gang.friend, gang.again) {
		home.tb = &limited{TB: t, ctx: ctx}
	}

	return gang
}
