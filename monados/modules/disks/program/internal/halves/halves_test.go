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
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/halves"
)

const (
	apart = "it stays out, as it may hold writes that the disks in use lack: " +
		"mdadm --add-spare would write over all of it. That is safe only on a server with two " +
		"disks, that never had another, when mdadm --examine of this one says Array State : AA " +
		"and mdadm --examine-badblocks of the one in use says that its list is empty. " +
		"Otherwise leave it out"
	stranger = "it stays out: no disk in use is a whole copy of its array"
	anew     = "--add-spare"

	cutCopy = "++OnvZKRgYGhmQECVprPedD5MHnutS8BUy8+KHuca1XCgA+sOK2XDaIZYQI/mOFyIBYHAwHAgaoPrl4AQs" +
		"HMlVi4U9ba49nmgPBHfOezlnWDVIKUrIHazwVV9x8KHI78e9TAQAxghOsZiYBhFIyCUTAKRsEoGAWjYBSM" +
		"glEwCkbBiAAA"
)

type block struct {
	array    string
	places   string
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
		"it has blocks not written":   {apart, []block{leg(0, "0 -")}, leg(1, "0 1").with(9)},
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

func TestReadsACutCopyThatMdWrote(t *testing.T) {
	t.Parallel()

	written := base64.NewDecoder(base64.StdEncoding, strings.NewReader(cutCopy))
	content, readErr := io.ReadAll(flate.NewReader(written))
	if readErr != nil {
		t.Fatal(readErr)
	}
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

func TestTheStoriesTellASafeAnswerFromAWrongOne(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		ask    rule
		shape  [2]uint16
		losing bool
	}{
		"a person, as told":              {person(1, 2), [2]uint16{2, 2}, false},
		"a person who skips Array State": {person(), [2]uint16{2, 2}, true},
		"a person with a third disk":     {person(1, 2), [2]uint16{3, 2}, true},
		"--re-add, with a spare":         {instead("--re-add"), [2]uint16{3, 2}, true},
		"a person, from one disk":        {person(1, 2), [2]uint16{2, 1}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fault := ""
			for seed := uint64(0); seed < stories && fault == ""; seed++ {
				fault = play(test.shape, seed, test.ask, func(string, ...any) {}).fault
			}
			if (fault != "") != test.losing {
				t.Errorf("the first story that loses a write: %q", fault)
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

func person(letters ...uint16) rule {
	return func(left *disk, inside []*disk) ([]string, error) {
		options, reason := consult(left, inside)
		dotted := slices.ContainsFunc(letters, func(place uint16) bool {
			return !slices.Contains(left.super.roles[:], place)
		})
		if errors.Is(reason, halves.ErrApart) && left.super.places == 2 && !dotted {
			return []string{halves.Anew}, nil
		}

		return options, reason
	}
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
