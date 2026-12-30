// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

const (
	moved = " gave its number to another device: nothing was written on that one, " +
		"run this again"
)

func TestNoCommandReachesADeviceThatTookTheNumberOfALeg(t *testing.T) {
	t.Parallel()

	first, whole, _ := asked()
	halfway := opened(map[string]string{newFast + "state": "spare", newFast + "slot": "none"})
	parted := away()
	apart(parted, "1797672601 30")
	for name, test := range map[string]struct {
		trial       *trial
		after       string
		leg, device string
		never       string
	}{
		"the question that writes back what it reads": {
			parted, "sync --file-system /" + apartFile, "integrity-system-1", "dm-1", backs + "1",
		},
		"the read of its superblock": {away(), first[0], "integrity-system-2", "dm-2", first[1]},
		"the read of its bitmap":     {away(), whole[1], "integrity-system-2", "dm-2", bits + "2"},
		"its return":                 {away(), bits + "2", "integrity-system-2", "dm-2", enterRest},
		"the read before a join": {
			&trial{changed: opened(nil)}, readFast, "integrity-system-4", "dm-8", readSystem,
		},
		"the look at what it held": {
			&trial{layout: spare(), changed: opened(map[string]string{"dev/dm-8": leg(mark)})},
			readSystem, "integrity-system-4", "dm-8", addSystem,
		},
		"its first entry": {
			&trial{}, unchecked("md_fast")[3], "integrity-fast-4", "dm-9", addFast,
		},
		"its second entry": {
			&trial{changed: halfway}, takeFast, "integrity-fast-4", "dm-9", addFast,
		},
		"the end of a dead one": {
			mirror(nil), trySystem, "integrity-fast-0", "dm-4", dropFast,
		},
		"the end of the next dead one": {
			mirror(nil), shutFast, "integrity-system-0", "dm-0", dropSystem,
		},
		"the look for a copy": {
			closed("1024000"), trySystem, "integrity-fast-1", "dm-5", askFast,
		},
		"the start of its array": {
			closed("1024000"), askFast, "integrity-fast-1", "dm-5", runFast,
		},
		"the copy of a spare":   {spared(), addSystem, "integrity-system-2", "dm-2", swapSpare},
		"the copy to a new one": {spared(), addSystem, "integrity-system-0", "dm-8", swapSpare},
		"the return of a spare": {spared(), swapSpare, "integrity-system-2", "dm-2", takeRest},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			taken(test.trial, test.after, test.device)
			code, text, seen := attempt(t, test.trial)
			if code < 65 || !slices.Contains(seen, test.after) ||
				slices.Contains(seen, test.never) ||
				!strings.Contains(text+strings.Join(seen, "\n"), test.leg+moved) {
				t.Errorf("run() = %d, %q after %q, want no %q", code, text, seen, test.never)
			}
		})
	}
}

// TestReturnAddsNoLegThatItCouldNotAsk gives the leg its number back after the questions.
func TestReturnAddsNoLegThatItCouldNotAsk(t *testing.T) {
	t.Parallel()

	const noted, back = "sync --file-system /" + apartFile, raw + "1" + block
	test := away()
	apart(test, "1797672601 30")
	test.gone = append(test.gone, system+"dev-dm-2/", system+"dev-dm-3/")
	taken(test, noted, "dm-2")
	test.effects[back] = map[string]string{"sys/class/block/dm-2/dm/name": "integrity-system-2"}
	code, text, seen := attempt(t, test)
	if code != 70 || !slices.Contains(seen, back) || slices.Contains(seen, backs+"2") ||
		slices.Contains(seen, enterRest) || !slices.Contains(seen, backs+"3") ||
		!strings.Contains(strings.Join(seen, "\n"), "integrity-system-2"+moved) {
		t.Errorf("run() = %d, %q after %q, want a leg not asked kept out", code, text, seen)
	}
}

func TestReturnGivesNoCommandOnANameThatIsNotThere(t *testing.T) {
	t.Parallel()

	first, whole, last := asked()
	returns(t, map[string]returned{
		"but the restart that gives it": {func(test *trial) {
			test.gone = []string{system + "dev-dm-2/", "dev/mapper/integrity-system-2"}
			test.prints[first[1]] = written(ourArray, 2, idle, idle, idle, idle)
		}, slices.Concat(first, whole, []string{
			out2 + "no disk in use shows that it holds nothing of its own" + leaveIt + opens +
				". No command by hand reaches it before that restart, as udev gave it no name",
		})},
		"or a new disk, for one that no other array uses": {func(test *trial) {
			test.gone = []string{system + "dev-dm-3/", "dev/mapper/integrity-system-3"}
			test.prints[last[1]] = written(ourArray, 3, 2, 3, idle, idle)
		}, slices.Concat(last[:2], whole, []string{
			strings.Replace(out2, "-2", "-3", 1) +
				"no disk in use shows that it holds nothing of its own" + leaveIt + opens + renews +
				". No command by hand reaches it before that restart, as udev gave it no name",
		})},
		"and nothing, with no whole copy in use": {func(test *trial) {
			test.gone = []string{system + "dev-dm-2/", "dev/mapper/integrity-system-2"}
			test.prints[first[1]] = written("hers", 2, 0, 1, idle, idle)
		}, slices.Concat(first, whole, []string{
			out2 + "no disk in use is a whole copy of its array",
		})},
	})
}

func taken(test *trial, after, device string) {
	files := map[string]string{"sys/class/block/" + device + "/dm/name": "another"}
	maps.Copy(files, outcomes(test)[after])
	test.effects = maps.Clone(test.effects)
	if test.effects == nil {
		test.effects = make(map[string]map[string]string)
	}
	test.effects[after] = files
}
