// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const (
	allFast    = "all that md_fast holds is read"
	allSystem  = "all that md_system holds is read"
	askErase   = "systemd-ask-password -n --timeout=0 --echo=yes Type erase to go on:"
	bootFile   = "proc/sys/kernel/random/boot_id"
	enterCache = "mdadm /dev/md_fast --add-spare /dev/dm-5"
	erases     = "this erases for good the system of /disk/b, last written Sun Dec 20 08:02:11 " +
		"2026; the disks in use were last written Sat Dec 19 09:30:00 2026, before this start"
	keepsOn = "first it reads all that the disks in use hold, since what no longer reads there " +
		"may be left only on what it erases. That takes hours: 20, for a hard disk with 8 TB in " +
		"use. Nothing is erased meanwhile. Ctrl+C stops it, and until the next restart sudo " +
		"monad-disks keep /disk/a goes on from there"
	fastInUse = "all that md_fast holds is read at its place"
	fromMenu  = ". To keep it instead, restart, take the last line of the menu, Files missing or " +
		"old? Start from one disk, and run this again from there"
	incomplete = "a disk is missing: connect it first if you can, as it may let what is set " +
		"aside come back"
	noTurn = "monad-disks: nothing was erased: the start partitions of the disks in use did " +
		"not take the next start, which may go back to the other disks: " + unitSays
	onTerminal = "tty --silent"
	readState  = "read | systemctl show --property=ActiveState --value " + readUnit
	retake     = retakes + " monad-boot-align-3.service"
	retakes    = "systemctl restart monad-boot-align-0.service monad-boot-align-1.service " +
		"monad-boot-align-2.service"
	shown     = "what status says"
	system0   = system + "dev-dm-0/"
	system2   = system + "dev-dm-2/"
	startA    = "35 21 8:0 / /boot/esp-0 rw - vfat /dev/sda1 rw,fmask=0077\n"
	takes     = "kept | tee /run/monad-disks-start"
	takesBack = "menu | tee /run/monad-disks-start"
	wroteFast = "integrity-fast-0 /disk/a 1797672600 30\n"
)

type refused struct {
	change func(test *trial)
	want   string
}

func TestKeepErasesWhatIsSetAside(t *testing.T) {
	t.Parallel()

	reads := []string{backs + "1", raw + "1" + block, raw + "0" + block, raw + "2" + block}
	pauses := []string{readState, stopRead}
	starts := slices.Concat([]string{onTerminal}, reads, pauses)
	asks := []string{shown, erases, untyped, askErase}
	turned := append([]string{takes, retake}, reads...)
	erase := slices.Concat(unchecked("md_system"), []string{
		enterOld, "writemostly | tee /sys/block/md_system/md/dev-dm-1/state",
	})
	entered := slices.Concat(erase, strikes(wroteA), putDown(""))
	after := []string{dropRead, startRead}
	usual := slices.Concat(starts, asks, turned, entered, after)
	quick := slices.Concat(returnFast()[:1], returnFast()[2:4])
	dropFast := "rm --force /" + keptFast
	both := []string{
		"fast: " + shown, shown, strings.Replace(erases, "system", "fast", 1), erases,
	}
	for name, test := range map[string]returned{
		"of the disk chosen in the menu":        {func(*trial) {}, usual},
		"to the end, once its terminal is gone": {func(test *trial) { test.cut = enterOld }, usual},
		"beside one whole disk in use, which it reads first": {
			unpaired, slices.Concat(starts[:1], reads[:3], pauses, []string{keepsOn, allSystem},
				asks, turned[:2], reads[:3], entered, after),
		},
		"and keeps what is written of another disk": {func(test *trial) {
			test.changed[apartFile] = parted + strings.Replace(parted, "/b", "/d", 1)
		}, slices.Concat(starts, asks, turned, erase, strikes(wroteA),
			putDown(strings.Replace(parted, "/b", "/d", 1)), after)},
		"when what is written does not read": {func(test *trial) {
			test.changed[apartFile] = folder
		}, slices.Concat(starts, asks, turned, erase, strikes(wroteA), after)},
		"of a server that has no turns": {func(test *trial) {
			test.layout = withReads(ending(away().layout))
		}, slices.Concat(starts, asks, reads, entered, after)},
		"with a spare missing": {func(test *trial) {
			test.gone = append(test.gone, "disk/d", system+"dev-dm-3/")
			test.changed["proc/self/mountinfo"] = strings.Replace(whole()+startA, "esp-3", "3", 1)
			test.effects[retakes] = test.effects[retake]
		}, slices.Insert(slices.Replace(slices.Clone(usual), 12, 13, retakes), 9, incomplete)},
		"while a spare is free, one is out, and md reads after a power cut": {func(test *trial) {
			test.gone = append(test.gone, system+"dev-dm-3/")
			test.changed[system+"sync_action"] = "resync"
		}, usual},
		"of both arrays, with the fast data closed": {func(test *trial) {
			unpaired(test)
			asideInBoth(test)
			closes(test)
		}, slices.Concat(starts[:1], quick, reads[:3], pauses,
			[]string{keepsOn, allFast, dropShown, allSystem},
			both, asks[2:], turned[:2], quick, reads[:3], returnFast()[5:],
			strikes(wroteA+wroteB+wroteFast), []string{dropFast}, erase,
			strikes(wroteA+wroteFast), putDown(""), after)},
		"of the array where the disk works alone": {func(test *trial) {
			asideInBoth(test)
			test.gone = []string{system + "dev-dm-1/", fast + "dev-dm-4/"}
			test.changed[asideDisks] = "integrity-fast-0" + wroteOn + "integrity-system-1" + wroteOn
			test.changed[ranFile] = wroteA + wroteB
		}, slices.Concat(usual[:len(starts)], []string{"fast: " + shown}, usual[len(starts):])},
		"and keeps what is written of a disk whose system stays set aside": {
			asideInFast, slices.Concat(starts[:1], quick, pauses, []string{keepsOn, fastInUse},
				both[:3], asks[2:], quick, returnFast()[5:],
				strikes(wroteA+wroteB+wroteFast), []string{dropFast, startRead}),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			kept := asideOne()
			kept.prints[readState] = "inactive\n"
			test.change(kept)
			code, text, seen := runKeep(t, kept)
			if code != 0 || text != "/disk/a"+keeping || !slices.Equal(seen, test.want) {
				t.Errorf("run() = %d, %q, %q, want %q", code, text, seen, test.want)
			}
		})
	}
}

func TestKeepRefusesADiskThatIsNotInUseBesideAnother(t *testing.T) {
	t.Parallel()

	keepRefuses(t, map[string]refused{
		"a disk that is not declared": {func(test *trial) {
			test.asked = "keep /disk/z"
		}, "/disk/z is not a disk of this server: declare it, and deploy"},
		"a disk that is missing": {func(test *trial) {
			test.gone = append(test.gone, "disk/a")
		}, "/disk/a is missing"},
		"the disk set aside": {func(test *trial) {
			test.asked = "keep /disk/b"
		}, "/disk/b is set aside, and this server runs from the others; sudo monad-disks look " +
			"/disk/b shows its files" + fromMenu},
		"the disk whose fast data alone are set aside": {func(test *trial) {
			test.asked, test.gone = "keep /disk/b", []string{fast + "dev-dm-5/"}
			test.changed[asideDisks] = "integrity-fast-1" + wroteOn
		}, "/disk/b is set aside, and this server runs from the others: the menu chooses the " +
			"system alone, and the start took the fast data of the disks written most; sudo " +
			"monad-disks look /disk/b shows them"},
		"a disk that works in no array": {func(test *trial) {
			unpaired(test)
			test.asked = "keep /disk/c"
		}, "nothing is set aside beside /disk/c: there is nothing to erase"},
		"when nothing is set aside": {func(test *trial) {
			delete(test.changed, asideDisks)
		}, "nothing is set aside beside /disk/a: there is nothing to erase"},
		"when the disk set aside is back": {func(test *trial) {
			test.gone = nil
		}, "nothing is set aside beside /disk/a: there is nothing to erase"},
	})
}

func TestKeepRefusesWhatItCannotJudge(t *testing.T) {
	t.Parallel()

	keepRefuses(t, map[string]refused{
		"when no date of the disks in use reads": {func(test *trial) {
			test.changed[ranFile] = wroteB
		}, "when the disks in use were last written is not known: sudo journalctl --boot " +
			"--unit=monad-arrays.service says why. Restart, and run this again"},
		"when no date of the fast data in use reads": {func(test *trial) {
			asideInBoth(test)
			test.changed[ranFile] = wroteA
		}, "when the disks in use were last written is not known: sudo journalctl --boot " +
			"--unit=monad-arrays.service says why. Restart, and run this again"},
		"when a start partition is not mounted": {func(test *trial) {
			test.changed["proc/self/mountinfo"] = whole()
		}, "whose turn the next start is does not read: /disk/a: not mounted at /boot/esp-0"},
		"when the monthly check runs": {func(test *trial) {
			test.changed[system+"sync_action"] = "check"
		}, "md_system" + beingRead + "system"},
		"when the monthly check of the fast data runs": {func(test *trial) {
			asideInBoth(test)
			test.changed[fast+"sync_action"] = "check"
		}, "md_fast" + beingRead + "fast"},
		"when the disk set aside is of another array": {func(test *trial) {
			test.prints[raw+"1"+block] = written("another array---", 1, idle, 1, idle, idle)
		}, "/disk/b stays as it is: no disk in use is a whole copy of its array"},
		"when a disk in use fails": {func(test *trial) {
			test.changed[system+"dev-dm-2/state"] = "faulty"
		}, "/disk/c is faulty, and it is in use: put a new disk in its place first"},
		"when a disk in use is being copied": {func(test *trial) {
			unpaired(test)
			test.changed[system+"dev-dm-2/slot"] = "1"
		}, "/disk/c is not a whole copy yet: wait until md has copied it, then run this again"},
		"while look is open": {func(test *trial) {
			test.changed["sys/class/block/dm-28/dm/name"] = "look-fast"
		}, "look is open: copy out what you need. To end it: sudo systemctl stop " +
			"'monad-disks-look*' && sudo monad-disks close-disk"},
		"while a copy of the data waits for an answer": {func(test *trial) {
			test.layout, test.changed[keptLook] = withLook(test.layout), written12
		}, copyWaits},
		"when the disk in use does not read": {func(test *trial) {
			test.fails = raw + "0" + block
		}, "what /disk/b holds is not known: integrity-system-0, in use: a step failed"},
		"when the disk set aside gives no answer": {func(test *trial) {
			test.fails = backs + "1"
		}, "what /disk/b holds is not known: a step failed"},
		"when the superblock of the disk set aside does not read": {func(test *trial) {
			test.prints[raw+"1"+block] = "torn"
		}, "what /disk/b holds is not known: " + foreign},
		"when the disk set aside does not say its date": {func(test *trial) {
			test.prints[backs+"1"] = strings.Replace(superblock, "Update", "Old", 1)
		}, "when /disk/b was last written is not known"},
		"when the disk set aside comes back by itself": {func(test *trial) {
			test.prints[raw+"1"+block] = written(ourArray, 1, 0, 1, idle, idle)
		}, "/disk/b holds nothing of its own, and comes back by itself: run sudo systemctl " +
			"restart monad-disks-return.service"},
		"when the disk set aside comes back by itself after a read": {func(test *trial) {
			unpaired(test)
			test.prints[raw+"1"+block] = written(ourArray, 1, 0, 1, idle, idle)
		}, "/disk/b holds nothing of its own, and comes back by itself: run sudo systemctl " +
			"restart monad-disks-return.service"},
		"while an update runs": {func(test *trial) {
			test.holder = holder
		}, "no disk can enter now: " + holder + " runs. Wait for its end, then type this command " +
			"again"},
		"without a terminal": {func(test *trial) {
			test.fails = onTerminal
		}, "keep asks before it erases: run it in a terminal"},
		"when no word is typed": {func(test *trial) {
			test.fails = askErase
		}, "nothing was erased: erase was not typed"},
		"when another word is typed": {func(test *trial) {
			test.prints[askErase] = "yes"
		}, "nothing was erased: erase was not typed"},
	})
}

func TestKeepStartsAgainTheReadThatItStopped(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		change func(test *trial)
		code   int
		again  bool
	}{
		"once it erased":  {func(*trial) {}, 0, true},
		"when it refuses": {func(test *trial) { test.prints[askErase] = "" }, 65, true},
		"when it is stopped": {func(test *trial) {
			unpaired(test)
			test.cut = part1
		}, 65, true},
		"when the read stays":    {func(test *trial) { test.fails = stopRead }, 70, true},
		"when it does not start": {func(test *trial) { test.fails = startRead }, 70, true},
		"when a word stays":      {func(test *trial) { test.fails = untyped }, 70, true},
		"but none that did not run": {func(test *trial) {
			test.prints[readState], test.prints[askErase] = "inactive\n", ""
		}, 65, false},
		"nor one of which nothing says so": {
			func(test *trial) { test.fails = readState }, 70, false,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			kept := asideOne()
			kept.prints[readState] = "activating\n"
			test.change(kept)
			code, text, seen := runKeep(t, kept)
			if code != test.code || (seen[len(seen)-1] == startRead) != test.again ||
				strings.Contains(text, "canceled") {
				t.Errorf("run() = %d, %q after %q, want %d", code, text, seen, test.code)
			}
		})
	}
}

func TestKeepStopsWhenTheKernelDoesNotSayWhatADiskLacks(t *testing.T) {
	t.Parallel()

	kept := asideOne()
	kept.changed[system+"dev-dm-0/bad_blocks"] = folder
	code, text, seen := runKeep(t, kept)
	if code != 70 || !strings.Contains(text, "read the kernel: ") ||
		slices.Contains(seen, askErase) {
		t.Errorf("run() = %d, %q after %q, want 70 and no question", code, text, seen)
	}
}

func TestKeepEndsInErrorWhenAStepAfterItFails(t *testing.T) {
	t.Parallel()

	for _, step := range []string{dropRead, putDown("")[0], startRead} {
		kept := asideOne()
		kept.fails = step
		code, text, seen := runKeep(t, kept)
		if code != 70 || seen[len(seen)-1] != startRead || !slices.Contains(seen, putDown("")[0]) {
			t.Errorf("run() = %d, %q after %q, want 70 at %q", code, text, seen, step)
		}
	}
}

func TestKeepErasesOnlyOnceTheDisksKeptHaveTheTurn(t *testing.T) {
	t.Parallel()

	undone := []string{takes, retake, takesBack, retake}
	for name, test := range map[string]struct {
		change func(test *trial)
		says   string
		want   []string
		code   int
		took   time.Duration
	}{
		"when their unit does not start": {
			func(test *trial) { test.fails = retake }, noTurn + "a step failed", undone, 70, 0,
		},
		"when it writes no number, beside one of before": {
			func(test *trial) {
				test.changed[notesFile] = "noted\nkept"
				delete(test.effects, retake)
				test.fails = takesBack
			},
			noTurn + "context deadline exceeded\na step failed\n", undone[:3], 70, 5 * time.Minute,
		},
		"when the word of before does not come back": {
			func(test *trial) {
				test.effects[askErase] = map[string]string{system + "dev-dm-2/state": "faulty"}
				test.hangs = takesBack
			},
			"monad-disks: /disk/c is faulty", undone[:3], 65, 5 * time.Minute,
		},
		"when it cannot be asked for": {
			func(test *trial) { test.fails = takes }, noTurn + "a step failed",
			append([]string{takes}, undone[2:]...), 70, 0,
		},
		"when it is cut there, on a start of a version": {
			func(test *trial) { test.cut, test.changed[whyFile] = retake, "version" },
			noTurn + "context canceled",
			[]string{takes, retake, "version | tee /run/monad-disks-start", retake},
			70, 0,
		},
		"when a disk in use failed since the question": {
			func(test *trial) {
				test.effects[askErase] = map[string]string{system + "dev-dm-2/state": "faulty"}
			},
			"monad-disks: /disk/c is faulty", undone, 65, 0,
		},
		"when the kernel does not say how a disk in use is since the question": {
			func(test *trial) {
				test.effects[askErase] = map[string]string{system + "dev-dm-2/state": folder}
			},
			"monad-disks: read the kernel: ",
			slices.Concat(undone[:2], []string{
				backs + "1", raw + "1" + block, raw + "0" + block,
			}, undone[2:]), 70, 0,
		},
		"when the disk set aside was written since the question": {
			func(test *trial) {
				test.prints[backs+"1"+later] = strings.Replace(superblock, ":11", ":12", 1)
			},
			"monad-disks: what is set aside changed since it was shown: run this again\n",
			slices.Concat(undone[:2], []string{
				backs + "1", raw + "1" + block, raw + "0" + block, raw + "2" + block,
			}, undone[2:]), 65, 0,
		},
		"when a disk came back since the question": {
			func(test *trial) {
				asideTwo(test)
				test.changed[system+"dev-dm-3/state"] = "in_sync"
				test.effects[askErase] = map[string]string{system2 + "state": "spare"}
			},
			"monad-disks: what is set aside changed since it was shown: run this again\n",
			slices.Concat(undone[:2], []string{
				backs + "1", raw + "1" + block, raw + "0" + block, raw + "3" + block,
			}, undone[2:]), 65, 0,
		},
		"when another disk is set aside since the question, on a server that has no turns": {
			func(test *trial) {
				test.layout = withReads(ending(away().layout))
				test.gone = append(test.gone, system+"dev-dm-3/")
				test.prints[raw+"3"+block] = written(ourArray, 3, idle, 1, idle, 1)
				test.effects[askErase] = map[string]string{
					asideDisks: "integrity-system-3" + wroteOn, system + "dev-dm-1/state": "spare",
				}
			},
			"monad-disks: what is set aside changed since it was shown: run this again\n",
			[]string{backs + "3", raw + "3" + block, raw + "0" + block, raw + "2" + block},
			65, 0,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				kept, began := asideOne(), time.Now()
				test.change(kept)
				code, text, seen := runKeep(t, kept)
				after := seen[slices.Index(seen, askErase)+1:]
				if code != test.code || !slices.Equal(after, test.want) ||
					time.Since(began) != test.took || !strings.HasPrefix(text, test.says) {
					t.Errorf("run() = %d, %q after %q, want %q", code, text, after, test.want)
				}
			})
		})
	}
}

func TestKeepTakesOutWhatItErasedBeforeAFailure(t *testing.T) {
	t.Parallel()

	kept := asideOne()
	asideTwo(kept)
	kept.changed[system+"dev-dm-3/state"] = "in_sync"
	kept.changed[apartFile] = parted + strings.Replace(parted, "/b", "/c", 1)
	kept.fails = strings.Replace(enterOld, "dm-1", "dm-2", 1)
	code, text, seen := runKeep(t, kept)
	want := slices.Concat(strikes(wroteA), putDown(strings.Replace(parted, "/b", "/c", 1)),
		[]string{kept.fails, startRead})
	if code != 70 || !slices.Equal(seen[len(seen)-len(want):], want) ||
		slices.Contains(seen, dropRead) {
		t.Errorf("run() = %d, %q after %q, want %q last", code, text, seen, want)
	}
}

func TestKeepClosesWhatAKilledReadLeftOpen(t *testing.T) {
	t.Parallel()

	kept := asideOne()
	kept.changed["sys/class/block/dm-21/dm/name"] = "read-fast"
	code, text, seen := runKeep(t, kept)
	at := slices.Index(seen, stopRead)
	if code != 0 || seen[at+1] != "dmsetup remove --retry read-fast" || seen[at+2] != shown {
		t.Errorf("run() = %d, %q after %q, want it closed first", code, text, seen)
	}
}

func asideInBoth(test *trial) {
	test.changed[ranFile] += wroteFast + "integrity-fast-1 /disk/b 1797667200 20\n"
	test.gone = append(test.gone, fast+"dev-dm-5/")
	test.changed[fast+"degraded"] = "1"
	test.changed[asideDisks] = "integrity-fast-1" + wroteOn + "integrity-system-1" + wroteOn
	test.prints[backs+"5"] = superblock
	test.prints[raw+"5"+block] = written(ourArray, 1, idle, 1)
	test.effects[enterCache] = map[string]string{fast + "dev-dm-5/slot": "1"}
	struck := wroteA + wroteB + wroteFast
	test.effects[strikes(struck)[0]] = map[string]string{ranFile: struck}
}

func asideTwo(test *trial) {
	test.gone = append(test.gone, system+"dev-dm-2/")
	test.changed[asideDisks] += "integrity-system-2" + wroteOn
	for _, says := range []string{backs + "%", raw + "%" + block} {
		test.prints[strings.Replace(says, "%", "2", 1)] = test.prints[strings.Replace(
			says, "%", "1", 1,
		)]
	}
}

func asideOne() *trial {
	test := away()
	wasIn(test)
	test.asked = "keep /disk/a"
	test.layout, test.size = withReads(strings.Replace(
		ending(test.layout), "{", `{"notes": "/`+notesFile+`", `, 1,
	)), 1<<30
	test.changed[bootFile] = "this start"
	test.changed[apartFile], test.changed[asideDisks] = parted, "integrity-system-1"+wroteOn
	test.changed[notesFile], test.changed[whyFile] = "noted", "menu"
	test.changed["proc/self/mountinfo"] = whole() + startA
	test.changed[ranFile] = wroteA + wroteB
	test.prints[raw+"1"+block] = written(ourArray, 1, idle, 1, idle, idle)
	test.changed[system2+"state"] = "in_sync"
	test.prints[askErase] = "erase\n"
	test.effects[retake] = map[string]string{notesFile: "undated /boot/esp-1\nkept"}

	return test
}

func ending(disks string) string {
	for number, letter := range "abcd" {
		disks = strings.Replace(disks, `"device": "/disk/`+string(letter)+`"`, starting(number), 1)
	}

	return disks
}

// folds puts one line in the place of each whole read, and of what status says.
func folds(seen []string) []string {
	begins, reads, _ := openings()
	reads[0] = strings.TrimSuffix(reads[0], ", and monad-disks status says how much is left")
	place := slices.Concat(reads[:5], []string{"scrub /persist/fast 0 17179869184"}, reads[7:11])
	system := make([]string, len(place))
	for at, line := range place {
		system[at] = strings.NewReplacer("/persist/fast", "/", "fast", "system").Replace(line)
	}
	all := strings.Join(seen, "\x00")
	for name, lines := range map[string][]string{
		allFast: slices.Concat(begins[4:], reads), allSystem: system, fastInUse: place,
	} {
		all = strings.ReplaceAll(all, strings.ReplaceAll(strings.Join(lines, "\x00"), `"disks"`,
			`"start":"this start","disks"`), name)
	}
	seen = strings.FieldsFunc(all, func(sign rune) bool { return sign == 0 })
	for at, line := range seen {
		switch {
		case strings.HasPrefix(line, "system: not whole\n  this start runs from the disk chosen"):
			seen[at] = shown
		case strings.HasPrefix(line, "fast: not whole\n  each copy of these files is kept"):
			seen[at] = "fast: " + shown
		default:
		}
	}

	return seen
}

func keepRefuses(t *testing.T, cases map[string]refused) {
	t.Helper()

	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			kept := asideOne()
			test.change(kept)
			code, text, seen := runKeep(t, kept)
			wrote := slices.DeleteFunc(seen, func(line string) bool {
				return strings.HasPrefix(line, "read | ") ||
					slices.Contains([]string{
						onTerminal, stopRead, keepsOn, allSystem, shown, erases, untyped, askErase,
					}, line)
			})
			if code != 65 || text != "monad-disks: "+test.want+"\n" || len(wrote) > 0 {
				t.Errorf("run() = %d, %q after %q, want 65, %q", code, text, wrote, test.want)
			}
		})
	}
}

func runKeep(t *testing.T, test *trial) (code int, text string, seen []string) {
	t.Helper()

	code, text, seen = attempt(t, test)

	return code, text, folds(seen)
}

// unpaired leaves one whole disk in use, beside a spare that is free.
func unpaired(test *trial) {
	test.changed[system2+"state"] = "spare"
}
