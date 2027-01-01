// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

const (
	keeps = "first end the update, as a restart now may drop the version that runs: sudo " +
		"monad-boot status names the command to type"
	typed     = ". Type any restart that it names only once "
	keepFirst = " is not open: " + keeps + mayHang
	mayHang   = ". A restart may not end while /disk/d gives no answer"
	anyOther  = "each other fault that monad-disks status names is mended or over, or the data " +
		"are copied elsewhere"
	connects  = "each disk that is missing is connected, unless it is dead"
	answering = "/disk/%s gives an answer again: until then it does not end"
	mendFirst = " is not open: " + settles
	meanwhile = "then mend, or wait for, each other fault that monad-disks status names, or " +
		"copy the data elsewhere, "
	bootRoots   = "nix/var/nix/gcroots/monad-boot/"
	lastWritten = bootRoots + "newest-9"
	onceHeard   = ", but only once /disk/%s gives an answer again: until then it does not end"
	shutSpare   = "sys/class/block/dm-3/"
	newVersion  = "->/nix/store/new"
	silentStep  = " is not open, for its disk gave no answer at the last start: run sudo " +
		"systemctl restart monad-disks-return.service; if it stays out, sudo journalctl " +
		"--unit=monad-disks-return.service says why"
	startedFrom = "run/booted-system"
	trialRoot   = bootRoots + "1-trial"
	trialRuns   = "run/current-system"
)

type step struct {
	files map[string]string
	want  string
	gone  []string
}

func TestReturnSaysWhatOpensALegAgain(t *testing.T) {
	t.Parallel()

	for name, test := range steps() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			returned := away()
			returned.gone = slices.Concat(test.gone, []string{system + "dev-dm-3/", shutSpare})
			maps.Copy(returned.changed, test.files)
			code, text, seen := attempt(t, returned)
			if line := "integrity-system-3" + test.want; !slices.Contains(seen, line) {
				t.Errorf("run() = %d, %q, %q, want %q", code, text, seen, line)
			}
		})
	}
}

func TestStatusSaysWhatOpensALegAgain(t *testing.T) {
	t.Parallel()

	all := steps()
	maps.Copy(all, map[string]step{
		"a restart, with a disk set aside": {
			files: map[string]string{asideDisks: "integrity-system-1" + wroteOn},
			gone:  []string{system + "dev-dm-1/"}, want: reopens,
		},
		"a restart, once the clock is right": {
			files: map[string]string{
				layout: noting(""), notesFile: "clock 1861920000",
				asideDisks: "integrity-system-1" + wroteOn,
			},
			gone: []string{system + "dev-dm-1/"}, want: reopens + onceRight,
		},
		"to start one on trial once the clock is right": {
			files: map[string]string{
				layout: noting(""), notesFile: "clock 1861920000",
				asideDisks: "integrity-system-1" + wroteOn,
				trialRoot:  newVersion, trialRuns: newVersion,
			},
			gone: []string{system + "dev-dm-1/"}, want: keepOnce("the clock is right"),
		},
		"to ask a silent disk again first": {
			files: map[string]string{silentDisks: "/disk/d used"},
			want:  silentStep,
		},
		"to ask it again, before a version on trial": {
			files: map[string]string{silentDisks: "/disk/d used", trialRuns: newVersion},
			want:  silentStep,
		},
		"a restart, once a silent disk out of its array answers": {
			files: map[string]string{silentDisks: "/disk/c out"},
			gone:  []string{system + "dev-dm-2/"},
			want:  reopens + fmt.Sprintf(onceHeard, "c"),
		},
		"to add a spare to its array first": {
			gone: []string{system + "dev-dm-2/"}, want: mendFirst,
		},
		"nothing, on a disk with no such partition": {
			files: map[string]string{"sys/class/block/sdd/size": "2048"},
			gone:  []string{"sys/class/block/sdd/sdd2/"}, want: " is not open",
		},
		"nothing, on a disk that has just gone": {
			gone: []string{"sys/class/block/sdd/"}, want: " is not open",
		},
	})
	for name, test := range all {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			host := server(t, test.files, append(test.gone, shutSpare)...)
			text, code := run(
				t.Context(),
				[]string{"status"},
				&sets.Host{Files: host, Namer: named, Now: today},
				1000,
			)
			line := "  /disk/d: integrity-system-3" + test.want + "\n"
			if code != 1 || !strings.Contains(text, line) {
				t.Errorf("run() = %d, %q, want %q", code, text, line)
			}
		})
	}
}

func TestReturnSaysWhatOnlyAStartOpens(t *testing.T) {
	t.Parallel()

	shutLeg := []string{system + "dev-dm-1/", "sys/class/block/dm-1/"}
	first, whole, _ := asked()
	disks := strings.Replace(declared, `{"systemSize"`, `{"disks": [{`+starting(1)+`}, {`+
		starting(2)+`}, {`+starting(3)+`}], "systemSize"`, 1)
	returns(t, map[string]returned{
		"with each other disk whole": {func(test *trial) {
			test.layout, test.gone = disks, shutLeg
		}, []string{"integrity-system-1" + reopens}},
		"of a disk that was silent at the start, and of another one": {func(test *trial) {
			test.layout = disks
			test.gone = slices.Concat(shutLeg, []string{system + "dev-dm-3/", shutSpare})
			test.changed[silentDisks] = "/disk/b used"
		}, []string{
			backs + "5", "integrity-system-1" + reopens, "integrity-system-3" + reopens,
		}},
		"of a btrfs, once its silent disk answers": {func(test *trial) {
			test.layout = disks
			test.gone = []string{"sys/class/block/dm-7/", btrfs + "devices/"}
			test.changed[silentDisks] = "/disk/c out"
		}, []string{backs + "2", "large-2" + reopens}},
		"of a silent disk with no leg to ask": {func(test *trial) {
			test.layout = disks
			test.gone = []string{
				system + "dev-dm-2/", "sys/class/block/dm-2/", system + "dev-dm-3/", shutSpare,
			}
			test.changed[silentDisks] = "/disk/c used"
		}, []string{
			"integrity-system-2" + reopens,
			"integrity-system-3" + reopens + fmt.Sprintf(onceHeard, "c"),
		}},
		"of a silent disk with no leg to ask, while an update is open": {func(test *trial) {
			test.layout = disks
			test.gone = []string{
				system + "dev-dm-2/", "sys/class/block/dm-2/", system + "dev-dm-3/", shutSpare,
			}
			test.changed[silentDisks], test.changed[trialRuns] = "/disk/c used", newVersion
		}, []string{
			"integrity-system-2 is not open: " + keeps + strings.Replace(mayHang, "/d ", "/c ", 1),
			"integrity-system-3" + keepOnce(fmt.Sprintf(answering, "c")),
		}},
		"of a disk whose other leg stays out": {func(test *trial) {
			test.gone = slices.Concat(shutLeg, []string{fast + "dev-dm-5/"})
			test.prints[raw+"5"+block] = written("hers", 2, 0, 1, idle)
		}, []string{
			backs + "5", raw + "5" + block, raw + "4" + block,
			"integrity-fast-1 stays out of md_fast, as it is: no disk in use is a whole copy " +
				"of its array", shut1,
		}},
		"but not of a new disk": {func(test *trial) {
			test.gone = slices.Concat(shutLeg, []string{"sys/class/block/sdb/sdb2/"})
		}, nil},
		"but not of a btrfs, which opens after": {func(test *trial) {
			test.gone = []string{"sys/class/block/dm-7/", system + "dev-dm-2/"}
			test.prints[first[1]] = written("hers", 2, 0, 1, idle, idle)
		}, slices.Concat(first, whole, []string{
			out2 + "no disk in use is a whole copy of its array",
		})},
		"and asks no silent disk whose legs are all open": {func(test *trial) {
			test.gone, test.changed[silentDisks] = nil, "/disk/b used"
		}, nil},
	})
	for name, test := range map[string]struct{ gone, silent, says string }{
		"with a leg to add again": {
			fast + "dev-dm-5/", "", "integrity-fast-1 stays out of md_fast, as it is: ",
		},
		"with its other array stopped": {fast + "degraded", "/disk/b out", "/disk/b: "},
	} {
		t.Run("but not of a mute disk, "+name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				mute := away()
				mute.gone, mute.hangs = slices.Concat(shutLeg, []string{test.gone}), backs+"5"
				mute.changed[silentDisks] = test.silent
				joins(t, mute, 70, failed, []string{
					mute.hangs, test.says + "it gave no answer in 15s",
				})
			})
		})
	}
}

// TestReturnSaysWhatOpensALegOfADiskThatGoesMute takes a disk in use, mute as another one is
// judged: nothing else of this run names its other leg.
func TestReturnSaysWhatOpensALegOfADiskThatGoesMute(t *testing.T) {
	t.Parallel()

	first, whole, _ := asked()
	synctest.Test(t, func(t *testing.T) {
		mute := away()
		mute.gone = []string{system + "dev-dm-2/", fast + "dev-dm-4/", "sys/class/block/dm-4/"}
		mute.hangs = whole[0]
		joins(t, mute, 0, "", slices.Concat(first, whole, []string{
			"integrity-system-0, in use: it gave no answer in 15s",
			bits + "2", enterRest, markRest, "integrity-fast-0" + reopens,
		}))
	})
}

func TestReturnSaysWhatARestartWaitsFor(t *testing.T) {
	t.Parallel()

	const later = "1797672601 30"
	for name, test := range map[string]struct {
		change func(test *trial)
		after  string
		code   int
	}{
		"nothing, once it wrote down the disks that ran apart": {func(*trial) {}, "", 0},
		"that note, when it cannot": {func(test *trial) {
			test.fails = putDown("/disk/b 1797672600 40 " + later + "\n")[0]
		}, onceKept, 70},
		"the right clock": {func(test *trial) {
			test.layout = noting(`"disks": [{` + starting(0) + `}, {` + starting(1) + `}], `)
			test.changed[notesFile] = "clock 1861920000"
		}, onceRight, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			returned := away()
			apart(returned, later)
			returned.gone = append(returned.gone, fast+"dev-dm-4/", "sys/class/block/dm-4/")
			returned.prints[raw+"1"+block] = written(ourArray, 1, idle, 1, idle, idle)
			test.change(returned)
			code, text, seen := attempt(t, returned)
			if want := "integrity-fast-0" + reopens + test.after; code != test.code ||
				!slices.Contains(seen, want) {
				t.Errorf("run() = %d, %q, %q, want %d, %q", code, text, seen, test.code, want)
			}
		})
	}
}

func TestReturnSaysWhatItLearntBeforeARestart(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		change func(test *trial)
		after  string
		code   int
	}{
		"that the clock was lost, once a spare is set aside": {func(test *trial) {
			test.layout = strings.Replace(test.layout, "{", `{"notes": "/`+notesFile+`", `, 1)
			test.gone, test.changed[notesFile] = []string{system + "dev-dm-2/"}, "clock 1861920000"
			test.prints[raw+"2"+block] = written(ourArray, 2, idle, idle, 0, idle)
		}, reopens + onceRight, 0},
		"to wait for an old disk, which comes back once the one in use was read": {
			func(test *trial) {
				wasIn(test)
				test.layout = withRead(test.layout)
			}, mendFirst, 0,
		},
		"that a disk set aside before is mute now": {func(test *trial) {
			wasIn(test)
			test.changed[asideDisks], test.hangs = "integrity-system-1"+wroteOn, backs+"5"
		}, reopens + fmt.Sprintf(onceHeard, "b"), 70},
		"that a disk in use is mute, as another one lets a spare in": {func(test *trial) {
			test.gone, test.hangs = []string{system + "dev-dm-2/"}, raw+"0"+block
			test.effects[enterRest] = map[string]string{
				system + "dev-dm-2/state": "write_mostly,spare", system + "dev-dm-2/slot": "none",
			}
		}, reopens + fmt.Sprintf(onceHeard, "a"), 0},
		"nothing of a disk in use that does not read, as another one does": {func(test *trial) {
			test.gone, test.fails = []string{system + "dev-dm-2/"}, raw+"0"+block
			test.effects[enterRest] = map[string]string{
				system + "dev-dm-2/state": "write_mostly,spare", system + "dev-dm-2/slot": "none",
			}
		}, reopens, 0},
		"that the disk in use does not read, beside one set aside before": {func(test *trial) {
			wasIn(test)
			test.changed[asideDisks], test.fails = "integrity-system-1"+wroteOn, raw+"0"+block
		}, mendFirst, 70},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				returned := away()
				test.change(returned)
				returned.gone = append(returned.gone, system+"dev-dm-3/", shutSpare)
				code, text, seen := attempt(t, returned)
				if want := "integrity-system-3" + test.after; code != test.code ||
					!slices.Contains(seen, want) {
					t.Errorf("run() = %d, %q, %q, want %d, %q", code, text, seen, test.code, want)
				}
			})
		})
	}
}

func TestStatusConnectsADiskOfOtherDataBeforeARestart(t *testing.T) {
	t.Parallel()

	host := server(t, map[string]string{
		layout: strings.Replace(declared, "/disk/c\", \"partition\": \"/disk/c-part3",
			"/disk/z\", \"partition\": \"/disk/z-part3", 1),
		asideDisks: "integrity-system-1" + wroteOn, system + "degraded": "1",
	}, system+"dev-dm-1/")
	text, code := run(t.Context(), []string{"status"},
		&sets.Host{Files: host, Namer: named, Now: today}, 1000)
	if code != 1 || !strings.Contains(text, "/disk/z: the disk is missing") ||
		!strings.Contains(text, lastLine+settles) {
		t.Errorf("run() = %d, %q, want no restart before the disk is connected", code, text)
	}
}

func TestReturnGivesOneAnswerOnARestart(t *testing.T) {
	t.Parallel()

	first, whole, last := asked()
	doubted := func(test *trial) {
		test.prints[first[1]] = written(ourArray, 2, idle, idle, idle, idle)
	}
	waits := func(line, once string) string {
		return strings.Replace(line, "and restart", "and restart"+once, 1)
	}
	returns(t, map[string]returned{
		"beside a disk that is not open": {func(test *trial) {
			doubted(test)
			test.gone = []string{system + "dev-dm-2/", system + "dev-dm-3/", shutSpare}
		}, slices.Concat(first, whole, []string{
			out2 + noProof + slower, "integrity-system-3" + reopens,
		})},
		"once the clock is right": {func(test *trial) {
			doubted(test)
			test.layout = strings.Replace(test.layout, "{", `{"notes": "/`+notesFile+`", `, 1)
			test.changed[notesFile] = "clock 1861920000"
			test.prints[first[1]] = written(ourArray, 2, idle, idle, 0, idle)
		}, slices.Concat(first, whole, last, []string{
			waits(out2+"it had a place, and may hold writes that the disks in use lack"+
				leaveIt+"; then do what it says", onceRight), "integrity-system-2" + noted,
		})},
	})
	synctest.Test(t, func(t *testing.T) {
		mute := away()
		doubted(mute)
		mute.hangs = last[0]
		joins(t, mute, 70, failed, slices.Concat(first, whole, last[:1], []string{
			"integrity-system-3 stays out of md_system, as it is: it gave no answer in 15s",
			waits(out2+noProof+slower, fmt.Sprintf(onceHeard, "d")),
		}))
	})
}

func TestReadLeavesToTheReturnADiskThatIsNotOpen(t *testing.T) {
	t.Parallel()

	begins, reads, enters := readings()
	read := toRead()
	read.changed[silentDisks] = "/disk/a used"
	read.gone = append(read.gone, "sys/class/block/dm-4/")
	joins(t, read, 0, "", slices.Concat(begins, reads, enters))
	alone := toRead()
	alone.changed[trialRuns] = newVersion
	alone.prints[raw+"1"+block] = written(ourArray, 1, idle, 1, idle, idle)
	code, text, seen := attempt(t, alone)
	if code != 0 || !slices.ContainsFunc(seen, func(line string) bool {
		return strings.HasSuffix(line, "so leave it, and "+keeps)
	}) {
		t.Errorf("run() = %d, %q, %q, want the update named first", code, text, seen)
	}
}

func TestReturnKeepsAVersionOnTrialBeforeARestart(t *testing.T) {
	t.Parallel()

	const alone = ". It may be the only copy of the last writes, so leave it, and " + keeps
	first, whole, _ := asked()
	returns(t, map[string]returned{
		"for a disk that may hold the last writes": {func(test *trial) {
			wasIn(test)
			test.changed[trialRuns] = newVersion
			test.prints[raw+"1"+block] = written(ourArray, 1, idle, 1, idle, idle)
		}, []string{
			backs + "5", backs + "1", raw + "1" + block, raw + "0" + block,
			"integrity-system-1 stays out of md_system, as it is: it had a place, and may hold " +
				"writes that the disks in use lack" + alone, "integrity-system-1" + noted,
		}},
		"for one beside a copy of another array, and a silent disk": {func(test *trial) {
			wasIn(test)
			test.changed[trialRuns], test.changed[silentDisks] = newVersion, "/disk/d used"
			test.changed[fast+"dev-dm-4/state"] = "spare"
			test.prints[raw+"1"+block] = written(ourArray, 1, idle, 1, idle, idle)
		}, []string{
			backs + "5", backs + "1", raw + "1" + block, raw + "0" + block,
			"integrity-system-1 stays out of md_system, as it is: it had a place, and may hold " +
				"writes that the disks in use lack" + alone + typed + anyOther + ", and " +
				fmt.Sprintf(answering, "d"),
			"integrity-system-1" + noted,
		}},
		"for a spare in doubt, with no command that erases it": {func(test *trial) {
			test.gone = []string{system + "dev-dm-2/"}
			test.changed[trialRuns] = newVersion
			test.prints[first[1]] = written(ourArray, 2, idle, idle, idle, idle)
		}, slices.Concat(first, whole, []string{
			out2 + "no disk in use shows that it holds nothing of its own" + alone,
		})},
	})
}

func TestReturnWaitsForACopyBeforeARestart(t *testing.T) {
	t.Parallel()

	first, whole, _ := asked()
	returns(t, map[string]returned{
		"of another array": {func(test *trial) {
			test.gone = []string{system + "dev-dm-2/"}
			test.changed[fast+"dev-dm-4/state"] = "spare"
			test.prints[first[1]] = written(ourArray, 2, idle, idle, idle, idle)
		}, slices.Concat(first, whole, []string{
			strings.Replace(out2+noProof+slower, "missing, ", "missing, "+meanwhile, 1),
		})},
		"but not of a disk that is missing, which it says to connect": {func(test *trial) {
			test.gone = []string{system + "dev-dm-2/", system + "dev-dm-3/", shutSpare, "disk/d"}
			test.prints[first[1]] = written(ourArray, 2, idle, idle, idle, idle)
		}, slices.Concat(first, whole, []string{out2 + noProof + slower})},
	})
}

func TestADiskSetAsideHasOneStep(t *testing.T) {
	t.Parallel()

	returns(t, map[string]returned{
		"with another leg not open": {func(test *trial) {
			wasIn(test)
			test.gone = append(test.gone, fast+"dev-dm-5/", "sys/class/block/dm-5/")
			test.prints[raw+"1"+block] = written(ourArray, 1, idle, 1, idle, idle)
		}, []string{
			backs + "1", raw + "1" + block, raw + "0" + block,
			"integrity-system-1 stays out of md_system, as it is: it had a place, and may hold " +
				"writes that the disks in use lack" + leaveIt + "; then do what it says",
			"integrity-system-1" + noted,
		}},
	})
}

func TestReturnAsksTheAnswerOfACopyBeforeARestart(t *testing.T) {
	t.Parallel()

	for stopped, want := range map[string]string{
		fast + "none/": " is not open: no disk comes back before look --write has its answer",
		fast:           reopens,
	} {
		returned := away()
		returned.layout, returned.changed[keptLook] = lookable(returned.layout), written12
		returned.gone = append(returned.gone, shutSpare, stopped)
		_, text, seen := attempt(t, returned)
		if !slices.Contains(seen, "integrity-system-3"+want) {
			t.Errorf("run() without %s = %q, %q, want %q", stopped, text, seen, want)
		}
		delete(returned.changed, keptLook)
		_, _, seen = attempt(t, returned)
		if !slices.Contains(seen, "integrity-system-3"+reopens) {
			t.Errorf("run() without %s and with no copy does %q, want %q", stopped, seen, reopens)
		}
	}
}

func TestReturnHoldsARestartForADiskThatItCouldNotJudge(t *testing.T) {
	t.Parallel()

	for _, record := range []string{keptLook, "run/none"} {
		unread := away()
		wasIn(unread)
		unread.layout, unread.changed[record] = lookable(unread.layout), written12
		unread.gone, unread.fails = append(unread.gone, shutSpare, fast), raw+"0"+block
		_, text, seen := attempt(t, unread)
		if !slices.Contains(seen, "integrity-system-3"+mendFirst) {
			t.Errorf("run() with %s = %q, %q, want %q", record, text, seen, mendFirst)
		}
	}
}

func TestReturnSaysOnceThatARecordDoesNotRead(t *testing.T) {
	t.Parallel()

	unread := away()
	unread.layout, unread.changed[keptLook] = lookable(unread.layout), folder
	if _, text, _ := attempt(t, unread); strings.Count(text, keptLook) != 1 {
		t.Errorf("run() = %q, want the record named once", text)
	}
}

func TestStatusAsksTheAnswerOfACopyBeforeARestart(t *testing.T) {
	t.Parallel()

	const answer = " is not open: first give look --write its answer, as fast says"
	const back = " is not in its array: it comes back once look --write has its answer, as fast " +
		"says"
	asks := strings.Replace(silentStep, "not open", "not in its array", 1)
	for silent, wants := range map[string][]string{
		"":            {answer + "\n", reopens + "\n", back, back},
		"/disk/d out": {answer + "\n", silentStep + "\n", back, back},
		"/disk/c out": {answer + "\n", reopens, back, asks + "\n"},
	} {
		for place, stopped := range []string{fast + "none/", fast} {
			host := server(t, map[string]string{
				layout: lookable(declared), keptLook: written12, silentDisks: silent,
			}, system+"dev-dm-2/", system+"dev-dm-3/", shutSpare, stopped)
			text, code := run(
				t.Context(),
				[]string{"status"},
				&sets.Host{Files: host, Namer: named, Now: today},
				1000,
			)
			first := "each of its disks is back: run sudo systemctl reboot"
			if code != 1 || !strings.Contains(text, "/disk/d: integrity-system-3"+wants[place]) ||
				!strings.Contains(text, "/disk/c: integrity-system-2"+wants[place+2]) ||
				strings.Contains(text, first) != (place == 1) {
				t.Errorf("run() without %s = %d, %q, want %q", stopped, code, text, wants)
			}
		}
	}
}

func TestADeadDiskHoldsNoRestartThatTheAnswerOfACopyNeeds(t *testing.T) {
	t.Parallel()

	open, closed := mounted("/", "/persist/large"), mounted("/")
	for name, test := range map[string]struct{ record, dead, mounts, want string }{
		"a dead spare":                    {keptLook, "disk/d", open, reopens},
		"a dead disk of an open btrfs":    {keptLook, "disk/c", open, mendFirst},
		"a dead disk of a closed btrfs":   {keptLook, "disk/c", closed, reopens},
		"a dead spare, no copy":           {"run/none", "disk/d", open, mendFirst},
		"a dead disk of a btrfs, no copy": {"run/none", "disk/c", closed, mendFirst},
	} {
		shutLeg := map[string]string{"disk/d": "integrity-system-2", "disk/c": "integrity-system-3"}
		lost := []string{
			test.dead, fast, system + "dev-dm-2/", system + "dev-dm-3/", "sys/class/block/dm-2/",
			"sys/class/block/dm-3/",
		}
		if test.mounts == closed {
			lost = append(lost, btrfs+"devices/")
		}
		changed := map[string]string{
			layout: lookable(declared), test.record: written12, "proc/self/mountinfo": test.mounts,
		}
		text, _ := run(
			t.Context(),
			[]string{"status"},
			&sets.Host{Files: server(t, changed, lost...), Namer: named, Now: today},
			1000,
		)
		restarts := strings.Contains(text, "each of its disks is back: run sudo systemctl reboot")
		if !strings.Contains(text, shutLeg[test.dead]+test.want) ||
			restarts != (test.want == reopens) {
			t.Errorf("run() with %s = %q, want %q", name, text, test.want)
		}
		returned := away()
		maps.Copy(returned.changed, changed)
		returned.layout, returned.gone = lookable(returned.layout), lost
		delete(returned.changed, layout)
		_, _, seen := attempt(t, returned)
		if !slices.Contains(seen, shutLeg[test.dead]+test.want) {
			t.Errorf("run() with %s does %q, want %q", name, seen, test.want)
		}
	}
}

func TestStatusSendsToNoOtherDiskWhileACopyWaits(t *testing.T) {
	t.Parallel()

	const alone = "leave /disk/b as it is, first give look --write its answer, as fast says\n"
	for offered, lost := range map[string][]string{
		lastLine: nil, "connect each disk that is missing, then": {"disk/c", btrfs + "devices/"},
	} {
		for _, record := range []string{keptLook, "run/none"} {
			host := server(t, map[string]string{
				layout: lookable(noting("")), record: written12, notesFile: "",
				whyFile: "version", ranFile: wroteA + wroteB,
				asideDisks: "integrity-system-1" + wroteOn, system + "degraded": "1",
				"proc/self/mountinfo": mounted("/"),
			}, append(lost, system+"dev-dm-1/")...)
			text, _ := run(
				t.Context(),
				[]string{"status"},
				&sets.Host{Files: host, Namer: named, Now: today},
				1000,
			)
			if strings.Contains(text, offered) == (record == keptLook) ||
				strings.Contains(text, alone) != (record == keptLook && lost != nil) {
				t.Errorf("run() with %s = %q, want %q only with no copy", record, text, offered)
			}
		}
	}
}

func keepOnce(waits ...string) string {
	return " is not open: " + keeps + typed + strings.Join(waits, ", and ") + mayHang
}

func lookable(layout string) string {
	return withLook(strings.Replace(
		layout, `"array": "md_fast"`, `"read": {"key": "/keys/fast"}, "array": "md_fast"`, 1,
	))
}

func steps() map[string]step {
	without := func(start string) string {
		return strings.Replace(whole(), start, "/elsewhere", 1)
	}
	disks := strings.Replace(declared, `{"systemSize"`,
		`{"disks": [{`+starting(1)+`}, {`+starting(3)+`}], "systemSize"`, 1)

	return map[string]step{
		"a restart, with each other disk whole": {want: reopens},
		"a restart, with a spare whole in its place": {
			files: map[string]string{
				system + "dev-dm-2/slot": "1", system + "dev-dm-2/state": "in_sync",
			},
			want: reopens,
		},
		"a restart, with an array that does not run": {
			gone: []string{fast}, want: reopens,
		},
		"to mend a copy on a silent disk first": {
			files: map[string]string{
				silentDisks: "/disk/a used", system + "dev-dm-0/bad_blocks": "8 16",
			},
			want: mendFirst,
		},
		"a restart, with another leg closed too": {
			gone: []string{"sys/class/block/dm-6/"}, want: reopens,
		},
		"a restart, with the start of another disk not mounted": {
			files: map[string]string{layout: disks, "proc/self/mountinfo": without("/boot/esp-1")},
			want:  reopens,
		},
		"a restart, once the version on trial is confirmed": {
			files: map[string]string{
				lastWritten: newVersion, bootRoots + "0-b": newVersion,
				startedFrom: newVersion, trialRuns: newVersion,
			},
			want: reopens,
		},
		"a restart, with what runs recorded again by a write that no disk took": {
			files: map[string]string{bootRoots + "newest-10": "->/nix/store/a-server"},
			want:  reopens,
		},
		"a restart, with the last version written tested over an older one": {
			files: map[string]string{
				lastWritten: newVersion, bootRoots + "0-b": newVersion, trialRuns: newVersion,
			},
			want: reopens,
		},
		"a restart, with another version that waits on trial, or did not stay": {
			files: map[string]string{trialRoot: newVersion}, want: reopens,
		},
		"a restart, back on the version before the one on trial": {
			files: map[string]string{
				trialRoot: newVersion, startedFrom: newVersion,
			},
			want: reopens,
		},
		"a restart, once the version before the one on trial is confirmed": {
			files: map[string]string{
				startedFrom:                          newVersion,
				"nix/var/nix/profiles/system":        "->system-7-link",
				"nix/var/nix/profiles/system-7-link": newVersion,
			},
			want: reopens,
		},
		"a restart, with no root of the start": {gone: []string{bootRoots}, want: reopens},
		"a restart, with no record of the last version written": {
			gone: []string{lastWritten}, want: reopens,
		},
		"to keep an older version, started from the menu": {
			files: map[string]string{lastWritten: newVersion, bootRoots + "0-b": newVersion},
			want:  keepFirst,
		},
		"to keep an older version, started from the menu, which no disk took again": {
			files: map[string]string{
				lastWritten: newVersion, bootRoots + "0-b": newVersion,
				bootRoots + "newest-10": "->/nix/store/a-server",
			},
			want: keepFirst,
		},
		"to keep the version before one that no disk took": {
			files: map[string]string{bootRoots + "newest-10": newVersion}, want: keepFirst,
		},
		"to end a confirmation that was cut once a disk took it": {
			files: map[string]string{
				bootRoots + "newest-10": newVersion, bootRoots + "0-b": newVersion,
				startedFrom: newVersion, trialRuns: newVersion,
			},
			want: keepFirst,
		},
		"to start one on trial once a copy is mended": {
			files: map[string]string{
				trialRoot: newVersion, trialRuns: newVersion,
				system + "dev-dm-0/bad_blocks": "8 16",
			},
			want: keepOnce(anyOther),
		},
		"to start one on trial once a disk is connected": {
			files: map[string]string{trialRoot: newVersion, trialRuns: newVersion},
			gone:  []string{"disk/a"}, want: keepOnce(connects),
		},
		"to start one on trial once a disk is connected, and a copy is mended": {
			files: map[string]string{
				trialRoot: newVersion, trialRuns: newVersion,
				fast + "dev-dm-5/bad_blocks": "8 16",
			},
			gone: []string{"disk/a"}, want: keepOnce(connects, anyOther),
		},
		"to start one on trial once a silent disk answers": {
			files: map[string]string{
				trialRoot: newVersion, trialRuns: newVersion, silentDisks: "/disk/a used",
			},
			want: keepOnce(fmt.Sprintf(answering, "a")),
		},
		"to start one on trial once a copy on a silent disk is mended": {
			files: map[string]string{
				trialRoot: newVersion, trialRuns: newVersion, silentDisks: "/disk/a used",
				system + "dev-dm-0/bad_blocks": "8 16",
			},
			want: keepOnce(anyOther, fmt.Sprintf(answering, "a")),
		},
		"to keep a version tested": {
			files: map[string]string{trialRuns: newVersion}, want: keepFirst,
		},
		"to keep one that a refused switch left as the profile": {
			files: map[string]string{
				trialRuns:                            newVersion,
				"nix/var/nix/profiles/system":        "->system-7-link",
				"nix/var/nix/profiles/system-7-link": newVersion,
			},
			want: keepFirst,
		},
		"to keep the one of the older slot, tested": {
			files: map[string]string{bootRoots + "0-b": newVersion, trialRuns: newVersion},
			want:  keepFirst,
		},
		"to keep one that no disk took": {
			files: map[string]string{bootRoots + "newest-10": newVersion, trialRuns: newVersion},
			want:  keepFirst,
		},
		"to keep one that no disk took but on trial, the only one recorded": {
			files: map[string]string{
				lastWritten: newVersion, trialRoot: newVersion, trialRuns: newVersion,
			},
			want: keepFirst,
		},
		"to keep the one of the older slot, which no disk took again": {
			files: map[string]string{
				bootRoots + "newest-10": newVersion, bootRoots + "0-b": newVersion,
				trialRuns: newVersion,
			},
			want: keepFirst,
		},
		"to start one that waits on trial, or to keep it, tested again": {
			files: map[string]string{trialRoot: newVersion, trialRuns: newVersion},
			want:  keepFirst,
		},
		"to confirm a version that started on trial": {
			files: map[string]string{
				trialRoot: newVersion, startedFrom: newVersion,
				trialRuns: newVersion,
			},
			want: keepFirst,
		},
		"to confirm it again, once no disk took it": {
			files: map[string]string{
				trialRoot: newVersion, startedFrom: newVersion,
				trialRuns: newVersion, bootRoots + "newest-10": newVersion,
			},
			want: keepFirst,
		},
		"to keep another one, tested over a trial": {
			files: map[string]string{
				trialRoot: newVersion, startedFrom: newVersion,
				trialRuns: "->/nix/store/third",
			},
			want: keepFirst,
		},
		"to keep the version before, once the one on trial was confirmed": {
			files: map[string]string{
				lastWritten: newVersion, bootRoots + "0-b": newVersion,
				startedFrom: newVersion,
			},
			want: keepFirst,
		},
		"to keep one, with no root of the start": {
			files: map[string]string{trialRuns: newVersion}, gone: []string{bootRoots},
			want: keepFirst,
		},
		"to keep one, with no record of the last version written": {
			files: map[string]string{bootRoots + "0-b": newVersion, trialRuns: newVersion},
			gone:  []string{lastWritten}, want: keepFirst,
		},
		"a restart, once a silent disk in use answers": {
			files: map[string]string{silentDisks: "/disk/a used"},
			want:  reopens + fmt.Sprintf(onceHeard, "a"),
		},
		"to keep one, before the other faults": {
			files: map[string]string{
				trialRuns: newVersion, system + "dev-dm-0/bad_blocks": "8 16",
			},
			want: keepOnce(anyOther),
		},
		"to mend a copy first": {
			files: map[string]string{system + "dev-dm-0/bad_blocks": "8 16"}, want: mendFirst,
		},
		"to wait for a copy first": {
			files: map[string]string{fast + "dev-dm-4/state": "spare"}, want: mendFirst,
		},
		"to wait for a copy with no place yet first": {
			files: map[string]string{
				system + "dev-dm-0/slot": "none", system + "dev-dm-0/state": "spare",
			},
			want: mendFirst,
		},
		"to mend a spare first": {
			files: map[string]string{system + "dev-dm-2/state": "faulty"}, want: mendFirst,
		},
		"to wait for a spare first": {
			files: map[string]string{
				system + "dev-dm-2/slot": "1", system + "dev-dm-2/state": "spare",
			},
			want: mendFirst,
		},
		"to connect a disk first": {gone: []string{"disk/a"}, want: mendFirst},
		"to mend the errors of a btrfs first": {
			files: map[string]string{btrfs + "devinfo/2/error_stats": "read_errs 1"},
			want:  mendFirst,
		},
		"to add a disk to its btrfs first": {
			gone: []string{btrfs + "devices/dm-6"}, want: mendFirst,
		},
		"a restart, once a silent disk not open answers": {
			files: map[string]string{silentDisks: "/disk/c out"},
			gone:  []string{"sys/class/block/dm-2/", system + "dev-dm-2/"},
			want:  reopens + fmt.Sprintf(onceHeard, "c"),
		},
		"a restart, once a silent disk whose array does not run answers": {
			files: map[string]string{silentDisks: "/disk/b used"},
			gone:  []string{fast + "degraded"},
			want:  reopens + fmt.Sprintf(onceHeard, "b"),
		},
		"to mend a leg open on a disk that went away first": {
			gone: []string{"sys/class/block/dm-2/slaves/"}, want: mendFirst,
		},
		"to wait for the copy of another array first": {
			files: map[string]string{fast + "degraded": "1", fast + "dev-dm-4/state": "spare"},
			want:  mendFirst,
		},
		"to connect a disk with no leg open first": {
			gone: []string{"disk/a", "sys/class/block/dm-0/", "sys/class/block/dm-4/"},
			want: mendFirst,
		},
		"to save the data of a btrfs that takes no write first": {
			files: map[string]string{
				"proc/self/mountinfo": mounted("/", "/persist/fast") + starts +
					strings.Replace(mounted("/persist/large"), "rw,ssd", "ro", 1),
			},
			want: mendFirst,
		},
	}
}
