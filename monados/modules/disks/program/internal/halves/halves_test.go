// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx,wrapcheck // Names and fixtures are the specification.
package halves_test

import (
	"compress/flate"
	"encoding/base64"
	"encoding/binary"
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

type block struct {
	array    string
	places   string
	counter  uint64
	features uint32
	number   uint32
	size     uint32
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
			found, reason := halves.Return(read(t, test.left.bytes()), inside)
			if reason != nil {
				found += reason.Error()
			}
			if found != test.want {
				t.Errorf("Return() = %q, want %q", found, test.want)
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
				three(0, "0 1 2").at(4), three(1, "0 1 2").at(5), three(2, "- 1 2").at(6),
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
	option, reason := halves.Return(read(t, content), []*halves.Leg{read(t, content)})
	if !errors.Is(reason, halves.ErrStranger) || option != "" {
		t.Errorf("beside itself: %q, %v", option, reason)
	}
	source := []*halves.Leg{read(t, changed(changed(content, 160, 0), 8, 1))}
	if option, reason = halves.Return(read(t, content), source); option != anew {
		t.Errorf("beside its source: %q, %v", option, reason)
	}
}

func TestReadsNoSuperblockThatItCannotJudge(t *testing.T) {
	t.Parallel()

	sound := leg(1, "0 1").bytes()
	read(t, changed(sound, 220, 1920))
	for name, content := range map[string][]byte{
		"none":                {},
		"cut short":           sound[:4095],
		"blank":               make([]byte, 4096),
		"another magic":       changed(sound, 0, 0),
		"another version":     changed(sound, 4, 0),
		"another level":       changed(sound, 72, 10),
		"a feature not known": changed(sound, 8, 1|1<<8),
		"a journal":           changed(sound, 8, 1|1<<9),
		"too many numbers":    changed(sound, 220, 1921),
		"a number not listed": changed(sound, 160, 2),
		"a broken checksum":   slices.Concat(sound[:200], []byte{1}, sound[201:]),
		"a role not signed":   slices.Concat(sound[:256], []byte{1}, sound[257:]),
	} {
		if held, readErr := halves.Read(content); !errors.Is(readErr, halves.ErrUnread) {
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
		"--re-add, with a spare": {instead("--re-add"), [2]uint16{3, 2}},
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
		seed  uint64
		shape [2]uint16
	}{
		"one disk, then two, then three": {6352, [2]uint16{3, 1}},
		"its place taken by a spare":     {93, [2]uint16{3, 2}},
		"its place taken, of four disks": {747, [2]uint16{4, 3}},
	} {
		lost := play(story.shape, story.seed, instead("--re-add"), quiet).fault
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
	content := make([]byte, 4096)
	places := strings.Fields(held.places)
	copy(content[16:32], held.array)
	for at, value := range map[int]uint32{
		0: 0xa92b4efc, 4: 1, 8: held.features, 72: 1, 92: held.size, 160: held.number,
		220: uint32(len(places)), //nolint:gosec // A fixture has few places.
	} {
		binary.LittleEndian.PutUint32(content[at:], value)
	}
	binary.LittleEndian.PutUint64(content[200:], held.counter)
	for number, place := range places {
		role := map[string]uint16{"-": 0xffff, "x": 0xfffe}[place]
		if role == 0 {
			role = uint16(place[0] - '0')
		}
		binary.LittleEndian.PutUint16(content[256+2*number:], role)
	}

	return signed(content)
}

func (held block) in(array string) block {
	held.array = array

	return held
}

func (held block) with(features uint32) block {
	held.features = features

	return held
}

func always(*disk, []*disk) ([]string, error) { return []string{halves.Anew}, nil }

func changed(content []byte, at int, value uint32) []byte {
	content = slices.Clone(content)
	binary.LittleEndian.PutUint32(content[at:], value)

	return signed(content)
}

func counting(owns *int) rule {
	given := make(map[*disk]uint64)

	return func(left *disk, inside []*disk) ([]string, error) {
		options, reason := consult(left, inside)
		if reason == nil {
			source := slices.IndexFunc(inside, func(each *disk) bool { return each.kind == whole })
			if left.data&^inside[source].data&^given[left] != 0 {
				*owns++
			}
			given[left] = left.data
		}

		return options, reason
	}
}

func instead(option string) rule {
	return func(left *disk, inside []*disk) ([]string, error) {
		options, reason := consult(left, inside)
		if reason != nil {
			return nil, reason
		}

		return append([]string{option}, options...), nil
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
