// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx,wrapcheck // Names and fixtures are the specification.
package halves_test

import (
	"compress/flate"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/halves"
)

const (
	apart    = "it stays out: it may hold writes that the disks in use lack"
	stranger = "it stays out: no disk in use is a whole copy of its array"
	anew     = "--add-spare"

	cutCopy = "++OnvZKRgYGhmQECVprPedD5MHnutS8BUy8+KHuca1XCgA+sOK2XDaIZYQI/mOFyIBYHAwHAgaoPrl4AQs" +
		"HMlVi4U9ba49nmgPBHfOezlnWDVIKUrIHazwVV9x8KHI78e9TAQAxghOsZiYBhFIyCUTAKRsEoGAWjYBSM" +
		"glEwCkbBiAAA"
	wentOn = "++OnvZKRgYEBhEHgV8a1BU80BO96M1Yp36vZ7qGRl5+XqmllwIADzJtuks2ApJ/BDM5iYAJiDgYCAK" +
		"pAAKoPl3r/X7kJ8ubanMXJDsH2W9/vAakUAIovgNovBlX3HwoOPlFvamAgBvz7zwjXNfIAwygYBaNgFIyCUT" +
		"AKRsEoGAWjYBSMghEBAA=="
	wentAlone = "++OnvZKRgYEBhEHgV8a1BU80BO96M1Yp36vZ7qGRl5+XqmllwIADzJtuks2ApJ/BDM5iYAJiDgYCAK" +
		"pAAKoPXT3MtL/tNutLvKczTz8jdPbXr1t+IJUCQPFlUPsloOr+Q8EKU9XrDQyEwf//jHA9IxEwjIJRMApGwS" +
		"gYBaNgFIyCUTAKRsEoGBEAAA=="
	tookItsPlace = "++OnvZKRgYEBhEHgV8a1BU80BO96M1Yp36vZ7qGRl5+XqmllwIADzJtuks2ApJ/BDM5iYA" +
		"JiDgYCAKpAAKoPXT0TlNZYfObir9w71lMnp/q/zQqOAKkUAIovgNovBlX3HwrcVx3Y28BADPj3nxGua+QBhl" +
		"EwCkbBKBgFo2AUjIJRMApGwSgYBSMCAAA="
)

type fact func(left, held *disk, named []uint64) bool

type block struct {
	array    string
	places   string
	counter  uint64
	moment   uint64
	features uint32
	number   uint32
	second   uint32
	size     uint32
	name     byte
}

func TestALegComesBackOnlyWithNothingOfItsOwn(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		want   string
		inside []block
		left   block
	}{
		"merely old": {anew, []block{leg(0, "0 -")}, leg(1, "0 1")},
		"merely old, by one of the two in use": {
			anew, []block{three(3, "- 1 - 0"), three(1, "- 1 - 0")}, three(2, "0 1 2"),
		},
		"merely old, its place taken": {
			anew, []block{leg(0, "0 - 1"), leg(2, "0 - 1")}, leg(1, "0 1 -"),
		},
		"a spare, by any number": {anew, []block{leg(2, "- - 1 0")}, leg(4, "- - 1 0 -")},
		"a copy cut":             {anew, []block{leg(0, "0 -")}, leg(1, "0 1").with(3)},
		"a copy cut, bad blocks": {anew, []block{leg(0, "0 -")}, leg(1, "0 1").with(139)},
		"a replacement cut":      {anew, []block{leg(0, "0 -")}, leg(2, "0 1 1").with(19)},
		"merely old, bad blocks": {anew, []block{leg(0, "0 -")}, leg(1, "0 1").with(9)},

		"it ran alone":                 {apart, []block{leg(0, "0 -")}, leg(1, "- 1")},
		"it saw the other die":         {apart, []block{leg(0, "0 -")}, leg(1, "x 1")},
		"a number that md gives twice": {apart, []block{leg(2, "- - 1")}, leg(0, "0 - 1")},
		"a number of a grown array":    {apart, []block{three(2, "- - 2")}, three(0, "0 - 2")},
		"a spare, its half out":        {apart, []block{leg(0, "0 -")}, leg(2, "- 1 -")},
		"a copy cut, from another":     {apart, []block{leg(0, "0 -")}, leg(2, "- 1 0").with(3)},
		"a copy cut, its source out":   {apart, []block{leg(2, "- 1 0")}, leg(1, "0 1").with(3)},

		"it knows a spare":  {apart, []block{leg(2, "- - 1"), leg(1, "- - 1")}, leg(0, "0 1 -")},
		"it knows a faulty": {apart, []block{leg(2, "- - 1"), leg(1, "- x 1")}, leg(0, "0 1 -")},

		"only its own number in use": {apart, []block{leg(1, "- 1")}, leg(1, "- 1")},
		"a number past its list":     {apart, []block{leg(1, "- 1")}, leg(0, "0")},
		"the one it knows is a copy not finished": {
			apart, []block{three(0, "0 1 2").with(3), three(2, "0 1 2")}, three(1, "0 1 -"),
		},
		"the one it knows has blocks that it could not write": {
			apart, []block{three(0, "0 1 2").with(9), three(2, "0 1 2")}, three(1, "0 1 -"),
		},
		"an array of another size":    {apart, []block{three(0, "0 -")}, leg(1, "0 1")},
		"it is faulty":                {apart, []block{leg(0, "0 -")}, leg(1, "0 x")},
		"it ran alone, bad blocks":    {apart, []block{leg(0, "0 -")}, leg(1, "- 1").with(9)},
		"a replacement never swapped": {apart, []block{leg(0, "0 -")}, leg(1, "0 1").with(17)},
		"a bitmap with no copy":       {apart, []block{leg(0, "0 -")}, leg(1, "0 1").with(129)},
		"a place past the last":       {apart, []block{leg(0, "0 -")}, leg(1, "0 2")},

		"it knows a place past the last": {apart, []block{leg(0, "0 -")}, leg(1, "2 1")},
		"a copy cut, a place too far":    {apart, []block{leg(0, "0 -")}, leg(1, "0 2").with(3)},
		"faulty, as it was copied":       {apart, []block{leg(0, "0 -")}, leg(1, "0 x").with(3)},

		"no leg in use": {stranger, nil, leg(2, "0 1 -")},
		"another array": {stranger, []block{leg(0, "0 1").in("hers")}, leg(2, "0 1 -")},
		"no whole leg":  {stranger, []block{leg(0, "0 1").with(3)}, leg(2, "0 1 -")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			inside := make([]*halves.Leg, 0, len(test.inside))
			for _, held := range test.inside {
				inside = append(inside, read(t, held.bytes()))
			}
			found, reason := halves.Return(read(t, test.left.bytes()), inside, nil)
			if reason != nil {
				found += reason.Error()
			}
			if found != test.want {
				t.Errorf("Return() = %q, want %q", found, test.want)
			}
		})
	}
}

func TestALegWithAPlaceComesBackByTheMomentThatItSharesAndTheRecord(t *testing.T) {
	t.Parallel()

	left := leg(0, "0 - 1").called('l').at(10).since(9)
	held := leg(2, "- - 1").called('h').at(40).since(10)
	const names = "hl"

	for name, test := range map[string]struct {
		want       string
		named      string
		left, held block
	}{
		"merely old, one update past the moment": {anew, names, left, held},
		"merely old, at the moment":              {anew, names, left.since(10), held},
		"two updates past it, where a number may be given again": {
			apart, names, left.since(8), held,
		},
		"far past it":                {apart, names, left.at(1 << 40), held.since(1 << 39)},
		"a counter below its moment": {apart, names, left.since(11), held.since(11)},

		"the moment of the disk in use at its own":        {anew, names, left, held.since(9)},
		"the moment of the disk in use before its own":    {apart, names, left, held.since(8)},
		"the disk in use whole again since, by one write": {apart, names, left, held.since(11)},

		"no record":                     {apart, "", left, held},
		"the record of the others":      {apart, "h", left, held},
		"named as it was before an add": {apart, "hL", left, held},

		"its bitmap not read":                 {apart, names, left.since(0), held},
		"the bitmap of the other not read":    {apart, names, left, held.since(0)},
		"no bitmap, by its features":          {apart, names, left.with(0), held},
		"no bitmap, by those of the other":    {apart, names, left, held.with(0)},
		"it does not list the one in use":     {apart, names, leg(0, "0 - -").like(left), held},
		"it lists the one in use as faulty":   {apart, names, leg(0, "0 - x").like(left), held},
		"it lists it in another place":        {apart, names, leg(0, "0 - 0").like(left), held},
		"it lists none so far":                {apart, names, leg(0, "0").like(left), held},
		"it lists only its own number":        {apart, names, leg(2, "- - 1").like(left), held},
		"an array of another size":            {apart, names, left, three(2, "- - 1").like(held)},
		"it is a spare":                       {apart, names, leg(3, "- - - -").like(left), held},
		"it is a copy that was cut":           {apart, names, left.with(3), held},
		"it is faulty":                        {apart, names, leg(0, "x - 1").like(left), held},
		"it could not write some blocks":      {anew, names, left.with(9), held},
		"the other could not":                 {stranger, names, left, held.with(9)},
		"the other is a copy not finished":    {stranger, names, left, held.with(3)},
		"the other is a spare":                {stranger, names, left, leg(2, "- - -").like(held)},
		"the other is of another array":       {stranger, names, left, held.in("hers")},
		"the other has a place past the last": {stranger, names, left, leg(2, "- - 2").like(held)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			named := make([]halves.Identity, 0, len(test.named))
			for _, name := range []byte(test.named) {
				named = append(named, halves.Identity{name})
			}
			inside := []*halves.Leg{read(t, test.held.bytes())}
			found, reason := halves.Return(read(t, test.left.bytes()), inside, named)
			if reason != nil {
				found += reason.Error()
			}
			if found != test.want {
				t.Errorf("Return() = %q, want %q", found, test.want)
			}
		})
	}
}

func TestABitmapThatIsNotThatOfItsLegProvesNothing(t *testing.T) {
	t.Parallel()

	left := changed(leg(0, "0 - 1").called('l').at(1).since(1).bytes(), 4128, 0)
	held := leg(2, "- - 1").called('h').at(40).since(1).bytes()
	named := []halves.Identity{{'l'}}
	returns := func(left, held []byte) string {
		option, reason := halves.Return(read(t, left), []*halves.Leg{read(t, held)}, named)

		return option + fmt.Sprint(reason)
	}
	if found := returns(left, held); found != anew+"<nil>" {
		t.Errorf("Return() = %q", found)
	}
	for name, change := range strange() {
		if found := returns(change(left), held); found != apart {
			t.Errorf("%s, of the one that is out: Return() = %q", name, found)
		}
		if found := returns(left, change(held)); found != apart {
			t.Errorf("%s, of the one in use: Return() = %q", name, found)
		}
	}
}

func TestABitmapGivesTheLastWholeMomentOfItsLeg(t *testing.T) {
	t.Parallel()

	held := leg(1, "0 1").at(40).since(38).bytes()
	if moment := read(t, held).Moment(); moment != 38 {
		t.Errorf("Moment() = %d, want 38", moment)
	}
	for name, change := range strange() {
		if moment := read(t, change(held)).Moment(); moment != 0 {
			t.Errorf("%s: Moment() = %d, want none", name, moment)
		}
	}
}

func TestADiskInUseVouchesForASpareByANumberThatMdGivesOnce(t *testing.T) {
	t.Parallel()

	first, spare := leg(0, "0 - - -"), leg(3, "0 - - -")

	for name, test := range map[string]struct {
		held, spare block
		want        bool
	}{
		"number 0":                           {first, spare, true},
		"number 1":                           {leg(1, "- 1 - -"), leg(3, "0 1 - -"), true},
		"number 1, in the place of number 0": {leg(1, "- 0 - -"), leg(3, "x 0 - -"), true},
		"number 2":                           {leg(2, "- - 1 -"), leg(3, "- - 1 -"), false},
		"number 0, which it does not list":   {first, leg(3, "- 1 - -"), false},
		"number 0, which it calls faulty":    {first, leg(3, "x 1 - -"), false},
		"number 0, in a place too far":       {first, leg(3, "2 1 - -"), false},

		"not a spare":      {first, leg(3, "0 - - 1"), false},
		"a faulty one":     {first, leg(3, "0 - - x"), false},
		"a copy cut":       {first, leg(3, "0 - - 1").with(3), false},
		"of another array": {first, spare.in("theirs"), false},
		"of another size":  {first, three(3, "0 - - -"), false},

		"a copy not finished":  {first.with(3), spare, false},
		"blocks that it lacks": {first.with(9), spare, false},
		"another spare":        {leg(1, "0 - - -"), leg(3, "0 1 - -"), false},

		"two halves last written at one second and one count, as each clock was lost": {
			three(3, "- 1 - 0 -").at(45).on(3), three(4, "- - - 0 -").at(45).on(3), false,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if read(t, test.held.bytes()).Vouches(read(t, test.spare.bytes())) != test.want {
				t.Errorf("Vouches() = %t, want %t", !test.want, test.want)
			}
		})
	}
}

func TestAStartTakesTheHalfThatWroteLastOfTheDisksNamed(t *testing.T) {
	t.Parallel()

	const none = "no disk named holds a whole copy that no other disk went on from"
	alone, other, old := leg(0, "0 -"), leg(1, "- 1"), leg(0, "0 1").at(5)

	for name, test := range map[string]struct {
		want  string
		found []block
		named int
	}{
		"two that ran together":     {"01", []block{old, leg(1, "0 1").at(5)}, 2},
		"one written once more":     {"10", []block{old, leg(1, "0 1").at(6)}, 2},
		"one written twice more":    {"1", []block{old, leg(1, "0 1").at(7)}, 2},
		"two halves":                {"1", []block{alone.at(5), other.at(9)}, 2},
		"two halves, as many":       {"0", []block{alone.at(5), other.at(5)}, 2},
		"two halves, the one named": {"0", []block{alone.at(5), other.at(9)}, 1},
		"two halves, a long life":   {"1", []block{alone.at(5), other.at(1 << 32)}, 2},

		"a copy not finished, with its source": {
			"01", []block{old, leg(1, "0 1").with(3).at(5)}, 2,
		},
		"only a copy not finished": {none, []block{leg(1, "0 1").with(3).at(5)}, 1},
		"none named":               {none, []block{alone.at(5)}, 0},

		"an old one, and the one that went on": {"1", []block{old, other.at(9)}, 2},
		"an old one, named alone":              {none, []block{old, other.at(9)}, 1},
		"an old one, as many":                  {"1", []block{old, other.at(5)}, 2},
		"an old one, and a copy of the other": {
			"0", []block{old, other.with(3).at(9)}, 1,
		},

		"two that ran together, bad blocks on one": {
			"01", []block{old, leg(1, "0 1").with(9).at(5)}, 2,
		},
		"two that ran together, bad blocks": {
			"01", []block{old.with(9), leg(1, "0 1").with(9).at(5)}, 2,
		},
		"an old one, and the one that went on, bad blocks": {
			"1", []block{old, other.with(9).at(9)}, 2,
		},
		"an old one, named alone, the other with bad blocks": {
			none, []block{old, other.with(9).at(9)}, 1,
		},

		"another array":        {"0", []block{old, leg(1, "0 1").in("hers").at(5)}, 2},
		"another size":         {"0", []block{old, three(1, "0 1").at(5)}, 2},
		"the same number":      {"0", []block{old, old}, 2},
		"another in its place": {none, []block{old, leg(1, "0 0").at(5)}, 2},
		"a number past its list": {
			"0", []block{leg(0, "0").at(5), leg(1, "0 1").at(5)}, 2,
		},
		"a place past the last": {
			"0", []block{leg(0, "0 2").at(5), leg(1, "0 2").at(5)}, 2,
		},
		"one in line with a part of the others": {
			"12", []block{
				three(0, "0 1 2").at(5), three(1, "0 1 2").at(6), three(2, "0 1 2").at(6),
			}, 2,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			found := make([]*halves.Leg, 0, len(test.found))
			for _, held := range test.found {
				found = append(found, read(t, held.bytes()))
			}
			together, reason := halves.Choose(found[:test.named], found)
			if got := said(together, found, reason); got != test.want {
				t.Errorf("Choose() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestAStartJoinsByANumberThatMdGivesAgainOnlyWhatOneUpdateWrote(t *testing.T) {
	t.Parallel()

	zero, one := leg(0, "0 1").on(7).at(5), leg(1, "0 1").on(7).at(5)
	first, third := leg(0, "0 - 1").on(7).at(5), leg(2, "0 - 1").on(7).at(5)
	second, fourth := leg(2, "- - 0 1").on(7).at(5), leg(3, "- - 0 1").on(7).at(5)

	for name, test := range map[string]struct {
		want string
		pair [2]block
	}{
		"one update":              {"01", [2]block{second, fourth}},
		"another second":          {"0", [2]block{second, fourth.on(8)}},
		"another disk beside one": {"0", [2]block{second, leg(3, "- - 0 1 -").like(fourth)}},
		"a disk that left one":    {"0", [2]block{second, leg(3, "x - 0 1").like(fourth)}},
		"one apart":               {"1", [2]block{second, fourth.at(6)}},

		"one number given once":    {"01", [2]block{first, third}},
		"the same, another second": {"0", [2]block{first, third.on(8)}},
		"the same, one apart":      {"1", [2]block{first, third.at(6)}},

		"numbers given once, another second": {"01", [2]block{zero, one.on(8)}},
		"numbers given once, one apart":      {"10", [2]block{zero, one.at(6)}},
	} {
		found := []*halves.Leg{read(t, test.pair[0].bytes()), read(t, test.pair[1].bytes())}
		together, reason := halves.Choose(found, found)
		if got := said(together, found, reason); got != test.want {
			t.Errorf("%s: Choose() = %q, want %q", name, got, test.want)
		}
	}
}

func TestTwoHalvesThatPassForOneStartApart(t *testing.T) {
	t.Parallel()

	for told, story := range map[string]struct {
		by    func(one, two *super) bool
		seed  uint64
		shape [2]uint16
	}{
		"the second of the last update": {func(one, two *super) bool {
			return one.events == two.events && one.roles == two.roles
		}, 22564, [2]uint16{4, 2}},
		"the counter of the last update": {func(one, two *super) bool {
			return one.events != two.events
		}, 6128, [2]uint16{4, 2}},
		"the same, beside a number given once": {func(one, two *super) bool {
			return one.events != two.events && min(one.seat.number, two.seat.number) < 2
		}, 23188, [2]uint16{4, 3}},
	} {
		tale := play(story.shape, story.seed, consult, func(string, ...any) {})
		passes := slices.ContainsFunc(tale.twins(), func(twins [2]*super) bool {
			return story.by(twins[0], twins[1])
		})
		if fault := newStart(tale).pairs(); fault != "" || !passes {
			t.Errorf("%s: two halves pass for one: %t, joined: %q", told, passes, fault)
		}
	}
}

func TestTheNewestIsGivenOnlyWhenNoOtherDiskMayHoldMore(t *testing.T) {
	t.Parallel()

	first, second, went := leg(0, "0 1").at(9), leg(1, "0 1").at(9), leg(1, "- 1").at(40)
	spared, spare := leg(0, "0 x 1").at(21), leg(2, "0 x 1").at(21)

	for name, test := range map[string]struct {
		want  string
		found []block
	}{
		"both to the end":               {"01", []block{first, second}},
		"cut between their two writes":  {"10", []block{first, second.at(10)}},
		"while one of them is replaced": {"01", []block{leg(0, "0 1 1"), leg(1, "0 1 1")}},
		"one alone here":                {"0", []block{went}},
		"one alone here, bad blocks":    {"0", []block{went.with(9)}},

		"one died, and the other went on":      {"1", []block{first, went}},
		"one died, the other by one write":     {"1", []block{first, went.at(10)}},
		"one died, and a spare took its place": {"01", []block{spared, spare, second.at(1)}},
		"two writes behind":                    {"1", []block{first, second.at(11)}},

		"each went on alone":        {apart, []block{leg(0, "0 -").at(40), went.at(38)}},
		"the older went on alone":   {apart, []block{first.at(40), went.at(38)}},
		"each wrote the same times": {apart, []block{leg(0, "0 -").at(40), went}},
		"one went on beside a spare, then the other alone": {
			apart, []block{spared, went},
		},
		"the same, with the spare too":   {apart, []block{spared, went, spare}},
		"the same, with the spare alone": {apart, []block{spare, went}},
		"one went on beside a spare, the other alone before it": {
			apart, []block{spared.at(60), went, spare.at(60)},
		},
		"the other has a number that md gives twice": {
			apart, []block{leg(0, "0 - 1").at(9), leg(2, "- - 1").at(40)},
		},
		"a clone of the same disk": {apart, []block{first, first}},

		"one died, and the other could not write some blocks": {
			stranger, []block{first, went.with(9)},
		},
		"a disk of another array": {stranger, []block{first, second.in("hers")}},
		"no whole copy": {
			"no disk named holds a whole copy that no other disk went on from",
			[]block{leg(1, "0 1").with(3)},
		},
		"no disk": {"no disk named holds a whole copy that no other disk went on from", nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			found := make([]*halves.Leg, 0, len(test.found))
			for _, held := range test.found {
				found = append(found, read(t, held.bytes()))
			}
			newest, reason := halves.Newest(found)
			if got := said(newest, found, reason); got != test.want {
				t.Errorf("Newest() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestDoubtsTheDisksOfASpareThatMdWrote(t *testing.T) {
	t.Parallel()

	first, left, spare := inflate(t, wentOn), inflate(t, wentAlone), inflate(t, tookItsPlace)
	for name, test := range map[string]struct {
		want  string
		found [][]byte
	}{
		"one that worked, and the one alone": {apart, [][]byte{first, left}},
		"the spare, and the one alone":       {apart, [][]byte{spare, left}},
		"all of them":                        {apart, [][]byte{first, left, spare}},
		"the two that worked together":       {"01", [][]byte{first, spare}},
	} {
		found := make([]*halves.Leg, 0, len(test.found))
		for _, content := range test.found {
			found = append(found, read(t, content))
		}
		newest, reason := halves.Newest(found)
		if got := said(newest, found, reason); got != test.want {
			t.Errorf("%s: Newest() = %q, want %q", name, got, test.want)
		}
	}
}

func TestReadsACutCopyThatMdWrote(t *testing.T) {
	t.Parallel()

	content := inflate(t, cutCopy)
	option, reason := halves.Return(read(t, content), []*halves.Leg{read(t, content)}, nil)
	if !errors.Is(reason, halves.ErrStranger) || option != "" {
		t.Errorf("beside itself: %q, %v", option, reason)
	}
	source := []*halves.Leg{read(t, changed(changed(content, 160, 0), 8, 1))}
	if option, reason = halves.Return(read(t, content), source, nil); option != anew {
		t.Errorf("beside its source: %q, %v", option, reason)
	}
}

func TestReadsTheIdentityThatMdadmDrew(t *testing.T) {
	t.Parallel()

	for packed, want := range map[string]string{
		cutCopy:      "18a1b91d3b48e6b35057e20ecf6aa68b",
		wentOn:       "4ffa6d601f372b09736340533fb5efbc",
		wentAlone:    "fd873caf744b970397cc12cdfafada4e",
		tookItsPlace: "28a3ccd1fa6ddc3b9593654fed6a5358",
	} {
		if found := read(t, inflate(t, packed)).Identity(); hex.EncodeToString(found[:]) != want {
			t.Errorf("Identity() = %x, want %s", found, want)
		}
	}
}

func TestTwoLegsShareAWriteByItsSecondAndItsCount(t *testing.T) {
	t.Parallel()

	const second, count = 1798608800, 22
	written := inflate(t, tookItsPlace)
	for name, test := range map[string]struct {
		content []byte
		second  int64
		count   uint64
		want    bool
	}{
		"the same":               {written, second, count, true},
		"with parts of a second": {changed(written, 196, 0xffffff00), second, count, true},
		"far in the future":      {changed(written, 196, 1), 1<<32 + second, count, true},
		"a second before":        {written, second - 1, count, false},
		"a second after":         {written, second + 1, count, false},
		"once less":              {written, second, count - 1, false},
		"once more":              {written, second, count + 1, false},
		"no second known":        {changed(written, 192, 0), 0, count, false},
	} {
		if alongside := read(t, test.content).Alongside(test.second, test.count); alongside !=
			test.want {
			t.Errorf("%s: Alongside() = %t, want %t", name, alongside, test.want)
		}
	}
}

func TestReadsNoSuperblockThatItCannotJudge(t *testing.T) {
	t.Parallel()

	sound := leg(1, "0 1").bytes()
	read(t, changed(sound, 220, 1920))
	for name, content := range map[string][]byte{
		"none":                 {},
		"cut short":            sound[:4095],
		"one byte more":        append(sound[:4096:4096], 0),
		"a bitmap cut short":   append(sound[:4096:4096], make([]byte, 4095)...),
		"more than a bitmap":   append(sound[:4096:4096], make([]byte, 4097)...),
		"blank but for a byte": slices.Concat(make([]byte, 511), []byte{1}, sound[512:]),
		"another magic":        changed(sound, 0, 0),
		"another version":      changed(sound, 4, 0),
		"another level":        changed(sound, 72, 10),
		"a feature not known":  changed(sound, 8, 1|1<<8),
		"a journal":            changed(sound, 8, 1|1<<9),
		"too many numbers":     changed(sound, 220, 1921),
		"a number not listed":  changed(sound, 160, 2),
		"a broken checksum":    slices.Concat(sound[:200], []byte{1}, sound[201:]),
		"a role not signed":    slices.Concat(sound[:256], []byte{1}, sound[257:]),
	} {
		if held, readErr := halves.Read(content); !errors.Is(readErr, halves.ErrUnread) {
			t.Errorf("%s: Read() = %v, %v", name, held, readErr)
		}
	}
}

func TestReadsASuperblockThatMdadmErased(t *testing.T) {
	t.Parallel()

	sound := leg(1, "0 1").bytes()
	for name, content := range map[string][]byte{
		"alone":                     make([]byte, 4096),
		"before a bitmap":           make([]byte, 8192),
		"whatever follows it there": slices.Concat(make([]byte, 512), sound[512:]),
	} {
		if held, readErr := halves.Read(content); !errors.Is(readErr, halves.ErrErased) {
			t.Errorf("%s: Read() = %v, %v", name, held, readErr)
		}
	}
}

func TestTheStoriesTellAWrongAnswer(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		ask   rule
		shape [2]uint16
	}{
		"any disk that is out":   {always, [2]uint16{2, 2}},
		"--re-add, with a spare": {again, [2]uint16{3, 2}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fault := ""
			for seed := uint64(0); seed < stories && fault == ""; seed++ {
				fault = play(test.shape, seed, test.ask, func(string, ...any) {}).fault
			}
			if fault == "" {
				t.Error("no story loses a write")
			}
		})
	}
}

func TestTheRuleKeepsWhatAWrongOneLoses(t *testing.T) {
	t.Parallel()

	quiet := func(string, ...any) {}
	for name, story := range map[string]struct {
		ask   rule
		seed  uint64
		shape [2]uint16
	}{
		"--re-add, of one disk, then two, then three": {again, 2132, [2]uint16{3, 1}},
		"--re-add, its place taken by a spare":        {again, 134, [2]uint16{3, 2}},
		"--re-add, its place taken, of four disks":    {again, 51, [2]uint16{4, 3}},
	} {
		lost := play(story.shape, story.seed, story.ask, quiet).fault
		kept := play(story.shape, story.seed, consult, quiet)
		if lost == "" || kept.fault != "" || kept.places != 3 || kept.back == 0 {
			t.Errorf("%s: %q, %q, %d places", name, lost, kept.fault, kept.places)
		}
	}
}

func TestNoDiskIsWrittenOverWithAWriteThatItsSourceLacks(t *testing.T) {
	t.Parallel()

	owns := 0
	for seed := range uint64(stories) {
		play([2]uint16{3, 1 + uint16(seed%3)}, seed, counting(&owns), func(string, ...any) {})
	}
	if owns != 0 {
		t.Errorf("%d disks were written over with a write of their own", owns)
	}
}

func (held block) at(counter uint64) block {
	held.counter = counter

	return held
}

func (held block) bytes() []byte {
	content := make([]byte, 8192)
	places := strings.Fields(held.places)
	copy(content[16:32], held.array)
	content[168] = held.name
	for at, value := range map[int]uint32{
		0: 0xa92b4efc, 4: 1, 8: held.features, 72: 1, 92: held.size, 96: 8, 160: held.number,
		192: held.second,
		220: uint32(len(places)), //nolint:gosec // A fixture has few places.
	} {
		binary.LittleEndian.PutUint32(content[at:], value)
	}
	binary.LittleEndian.PutUint64(content[200:], held.counter)
	binary.LittleEndian.PutUint32(content[4096:], 0x6d746962)
	copy(content[4104:4120], held.array)
	binary.LittleEndian.PutUint64(content[4128:], held.moment)
	if held.moment == 0 {
		content = content[:4096]
	}
	for number, place := range places {
		role := map[string]uint16{"-": 0xffff, "x": 0xfffe}[place]
		if role == 0 {
			role = uint16(place[0] - '0')
		}
		binary.LittleEndian.PutUint16(content[256+2*number:], role)
	}

	return signed(content)
}

func (held block) called(name byte) block {
	held.name = name

	return held
}

func (held block) in(array string) block {
	held.array = array

	return held
}

func (held block) like(other block) block {
	other.number, other.places, other.size = held.number, held.places, held.size

	return other
}

func (held block) on(second uint32) block {
	held.second = second

	return held
}

func (held block) since(moment uint64) block {
	held.moment = moment

	return held
}

func (held block) with(features uint32) block {
	held.features = features

	return held
}

func again(left *disk, inside []*disk, named []uint64) ([]string, error) {
	options, reason := consult(left, inside, named)
	if reason != nil {
		return nil, reason
	}

	return append([]string{"--re-add"}, options...), nil
}

func always(*disk, []*disk, []uint64) ([]string, error) { return []string{halves.Anew}, nil }

func changed(content []byte, at int, value uint32) []byte {
	content = slices.Clone(content)
	binary.LittleEndian.PutUint32(content[at:], value)

	return signed(content)
}

func counting(owns *int) rule {
	return func(left *disk, inside []*disk, named []uint64) ([]string, error) {
		options, reason := consult(left, inside, named)
		if reason == nil {
			source := slices.IndexFunc(inside, func(each *disk) bool { return each.kind == whole })
			if left.data&^inside[source].data&^left.stale != 0 {
				*owns++
			}
		}

		return options, reason
	}
}

func facts() map[string]fact {
	return map[string]fact{
		"the record": func(left, _ *disk, named []uint64) bool {
			return slices.Contains(named, left.super.seat.identity)
		},
		"the limit": func(left, _ *disk, _ []uint64) bool {
			return left.super.events <= left.super.cleared+1
		},
		"the place that it lists": func(left, held *disk, _ []uint64) bool {
			return left.super.roles[held.super.seat.number] == held.super.seat.place
		},
		"the moment that it shares": func(left, held *disk, _ []uint64) bool {
			return left.super.cleared <= held.super.cleared &&
				held.super.cleared <= left.super.events
		},
	}
}

func without(dropped string) rule {
	return func(left *disk, inside []*disk, named []uint64) ([]string, error) {
		options, reason := consult(left, inside, named)
		if reason == nil || left.super.seat.kind != whole || !slices.ContainsFunc(inside,
			func(held *disk) bool {
				proven := held.super.seat.kind == whole && !held.super.marks &&
					held.super.places == left.super.places && held.number != left.number
				for name, holds := range facts() {
					proven = proven && (name == dropped || holds(left, held, named))
				}

				return proven
			}) {
			return options, reason
		}

		return []string{anew}, nil
	}
}

func leg(number uint32, places string) block {
	return block{array: "ours", places: places, features: 1, number: number, size: 2}
}

func said(together, found []*halves.Leg, reason error) string {
	words := []string{fmt.Sprint(reason)}
	if reason == nil {
		words = words[:0]
	}
	for _, leg := range together {
		words = append(words, strconv.Itoa(slices.Index(found, leg)))
	}

	return strings.Join(words, "")
}

func read(t *testing.T, content []byte) *halves.Leg {
	t.Helper()

	held, readErr := halves.Read(content)
	if readErr != nil {
		t.Fatal(readErr)
	}

	return held
}

func signed(content []byte) []byte {
	content = slices.Clone(content)
	clear(content[216:220])
	count := min(int(binary.LittleEndian.Uint32(content[220:])), 1920)
	sum := uint64(0)
	for at := 0; at < 256+2*count; at += 4 {
		sum += uint64(binary.LittleEndian.Uint32(content[at:]))
	}
	binary.LittleEndian.PutUint32(content[216:], uint32(sum)+uint32(sum>>32))

	return content
}

func strange() map[string]func(content []byte) []byte {
	return map[string]func(content []byte) []byte{
		"another magic":    func(content []byte) []byte { return changed(content, 4096, 0) },
		"another array":    func(content []byte) []byte { return changed(content, 4104, 0) },
		"in another place": func(content []byte) []byte { return changed(content, 96, 16) },
		"before its leg":   func(content []byte) []byte { return changed(content, 96, 1<<32-8) },
		"no feature":       func(content []byte) []byte { return changed(content, 8, 0) },
		"nothing after it": func(content []byte) []byte { return content[:4096] },
		"zeros after it": func(content []byte) []byte {
			return slices.Concat(content[:4096], make([]byte, 4096))
		},
	}
}

func three(number uint32, places string) block {
	return block{array: "ours", places: places, features: 1, number: number, size: 3}
}

func inflate(t *testing.T, packed string) []byte {
	t.Helper()

	written := base64.NewDecoder(base64.StdEncoding, strings.NewReader(packed))
	content, readErr := io.ReadAll(flate.NewReader(written))
	if readErr != nil {
		t.Fatal(readErr)
	}

	return content
}
