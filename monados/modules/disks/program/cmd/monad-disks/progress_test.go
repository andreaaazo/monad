// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/monados/modules/disks/program/internal/sets"
)

const (
	backAfterRead = "  /disk/b: integrity-system-1 is not in its array: it comes back by itself " +
		"once all that md_system holds reads\n"
	fastAfterRead = "  /disk/b: integrity-fast-1 is not in its array: it comes back by itself " +
		"once all that md_fast holds reads\n"
	fastMisses = "  not mounted at /persist/fast\n  md_fast misses 1 of its 2 disks\n"
	halfRead   = `{"began":"2026-12-23T22:30:00Z","moved":"2026-12-24T11:50:00Z",` + ofLegs +
		`"parts":[0,1],"read":41,"held":100,"took":2460000000000}`
	lostParts = `{"began":"2026-12-23T22:30:00Z","moved":"2026-12-24T11:50:00Z",` +
		`"since":"2026-12-24T09:41:59Z",` + ofLegs + `"parts":[1],"lost":[0]}`
	namesFiles = "  sudo journalctl --since='2026-12-24 09:41' --grep='scrub.*path' names the " +
		"files that hold them, not all when they are many"
	onceMore = "then sudo systemctl restart --no-block monad-disks-read.service reads them " +
		"again, and names those left\n"
	readNow = "  all that md_system holds is read before a copy of it brings back " +
		"integrity-system-1 of /disk/b: "
	reinstalls = "copy to another machine all that you need of this server, with what both disks " +
		"hold through sudo monad-disks look /disk/b, then install it again, which erases all its " +
		"disks\n"
	unnamed = "  when no file is named, or one cannot be put back, " + reinstalls
)

func TestStatusSaysHowFarTheReadIs(t *testing.T) {
	t.Parallel()

	since := func(before time.Duration) *time.Time {
		at := today().Add(-before)

		return &at
	}
	const (
		next   = readNow + "it is read next\n"
		halted = "  the read of what md_system holds, which goes before a copy of it brings back " +
			"integrity-system-1 of /disk/b, stopped at 41%: sudo systemctl restart --no-block " +
			"monad-disks-read.service goes on with it, and sudo journalctl " +
			"--unit=monad-disks-read.service says why it stopped\n"
		fresh = "it is read now, and how much is left shows after the first 16 GiB that read"
		lost  = ". A block already does not read, so no disk comes back: what to do shows here " +
			"once the read ends\n"
		why = "  a swap file is in use\n  a second fault\n"
	)
	changes := strings.NewReplacer
	failedRead := strings.Replace(
		halfRead, "}", `,"fault":["a swap file is in use","a second fault"],"ended":true}`, 1,
	)
	for name, test := range map[string]struct {
		since  *time.Time
		record string
		want   string
		leg    string
	}{
		"with the time that is left": {
			since(time.Hour), halfRead, readNow + "41% read, until about 12:49\n", backAfterRead,
		},
		"past midnight": {
			since(time.Hour), changes("2460000", "36000000").Replace(halfRead),
			readNow + "41% read, until about Fri Dec 25 02:13\n", backAfterRead,
		},
		"later than it guessed": {
			since(time.Hour), changes("2460000", "60000").Replace(halfRead),
			readNow + "41% read, until about 12:00\n", backAfterRead,
		},
		"with more read than there was": {
			since(time.Hour), changes(`"read":41`, `"read":120`).Replace(halfRead),
			readNow + "99% read, until about 12:00\n", backAfterRead,
		},
		"30 minutes after its last part": {
			since(time.Hour), changes("11:50", "11:30").Replace(halfRead),
			readNow + "41% read, until about 12:29\n", backAfterRead,
		},
		"longer after its last part": {
			since(time.Hour), changes("11:50:00", "11:29:59").Replace(halfRead),
			readNow + "41% read, and nothing more since 11:29: a disk in use is very slow, or " +
				"gives no answer\n", backAfterRead,
		},
		"with a first part that holds nothing": {
			since(time.Hour), changes(`"read":41,`, "").Replace(halfRead),
			readNow + fresh + "\n", backAfterRead,
		},
		"before its first part ends": {
			since(time.Hour), changes(`,"read":41,"held":100,"took":2460000000000`, "").
				Replace(halfRead), readNow + fresh + "\n", backAfterRead,
		},
		"with no time taken": {
			since(time.Hour), changes(`,"took":2460000000000`, "").Replace(halfRead),
			readNow + fresh + "\n", backAfterRead,
		},
		"at the instant that it begins": {
			since(10 * time.Minute), halfRead, readNow + "41% read, until about 12:49\n",
			backAfterRead,
		},
		"when it goes on, and has not begun": {
			since(time.Minute), halfRead, next, backAfterRead,
		},
		"when it goes on, with what a part lost": {
			since(time.Minute), strings.Replace(lostParts, "[0]", `[0],"ended":true`, 1), next,
			backAfterRead,
		},
		"with a part lost, and others to read": {
			since(150 * time.Minute), lostParts, readNow + fresh + lost, backAfterRead,
		},
		"with a part that an earlier one lost": {
			since(time.Hour), lostParts, readNow + fresh + "\n", backAfterRead,
		},
		"when nothing is read yet": {since(time.Minute), "", next, backAfterRead},
		"when what it kept is of another disk": {
			since(time.Hour), changes("system-0", "system-2").Replace(halfRead), next,
			backAfterRead,
		},
		"when it stopped": {nil, halfRead, halted, backAfterRead},
		"when it stopped with nothing read": {
			nil, changes(`,"read":41,"held":100,"took":2460000000000`, "").Replace(halfRead),
			changes("41%", "0%").Replace(halted), backAfterRead,
		},
		"when it failed": {nil, failedRead, why + halted, backAfterRead},
		"when it failed, and what another array holds is read": {
			since(time.Hour), failedRead, why + halted, backAfterRead,
		},
		"when it failed longer than a week ago": {
			nil, changes("2026-12-23", "2026-12-16").Replace(failedRead),
			why + changes("41%", "0%").Replace(halted), backAfterRead,
		},
		"when none began": {nil, "", "", "  /disk/b: integrity-system-1" + strayed},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			asksHowFar(t, partRead(t, map[string]string{wasRead: test.record}, test.since),
				"fast: whole\nlarge: whole\nsystem: not whole\n"+test.want+
					"  md_system misses 1 of its 2 disks\n"+test.leg)
		})
	}
}

func TestStatusSaysWhatToDoWithABlockThatDoesNotRead(t *testing.T) {
	t.Parallel()

	const again = "  sudo systemctl restart --no-block monad-disks-read.service reads them again\n"
	inUse := "  " + lostInUse + "\n" + namesFiles + ". Each path starts in the subvolume whose " +
		"number is its root: sudo btrfs subvolume list / says which, and a restart deletes " +
		"@previous\n" +
		"  sudo monad-disks look /disk/b shows each as it was, in old/system: copy it from there " +
		"over the one in use with cp --archive, or delete the one in use if nobody needs it. One " +
		"of /nix/store: sudo nix-store --repair-path /nix/store/<name> writes it again\n  " +
		onceMore + unnamed
	start := "  " + lostInUse + "\n" + again + "  if they still do not read, they are of the " +
		"start of md_system, which no file holds: " + reinstalls
	began := today().Add(-time.Hour)
	for lost, want := range map[string]string{
		"[0]": inUse, "[-1]": start, "[-1,0]": inUse, "[0,-1]": inUse, `[0],"ended":true`: inUse,
		`[0],"fault":["a step failed"]`: inUse + "  a step failed\n",
	} {
		var since *time.Time
		if strings.Contains(lost, "ended") {
			since = &began
		}
		asksHowFar(t, partRead(t, map[string]string{
			wasRead: strings.Replace(lostParts, "[0]", lost, 1),
		}, since), "fast: whole\nlarge: whole\nsystem: not whole\n"+want+
			"  md_system misses 1 of its 2 disks\n"+backAfterRead)
	}
}

func TestStatusSaysTheSameOfTheFastData(t *testing.T) {
	t.Parallel()

	began := today().Add(-time.Hour)
	ofFast := strings.NewReplacer("system", "fast").Replace
	const (
		opens = ". Once all of it reads, these data open by themselves\n"
		shown = " shows each as it was, in old/fast"
		drop  = " if nobody needs it"
	)
	back := "  sudo monad-disks look /disk/b" + shown + ": copy it from there over the one in " +
		"use with cp --archive, or delete the one in use" + drop + "\n"
	write := "  sudo monad-disks look --write /disk/b" + shown + "/@fast: copy it from there " +
		"into copy with cp --archive, or delete the one in copy" + drop + ", then type exit, " +
		"and answer keep\n"
	closed, inUse := mounted("/", "/persist/large"), mounted(
		"/", "/persist/large", "/persist/fast",
	)
	misses := strings.TrimPrefix(fastMisses, "  not mounted at /persist/fast\n")
	for name, test := range map[string]struct {
		since  *time.Time
		record string
		mounts string
		want   string
	}{
		"closed and read": {
			&began, halfRead,
			closed,
			ofFast(readNow) + "41% read, until about 12:49" + opens + fastMisses,
		},
		"closed and read next": {
			&began, "",
			closed,
			ofFast(readNow) + "it is read next" + opens + fastMisses,
		},
		"in use and read": {
			&began, halfRead,
			inUse,
			ofFast(readNow) + "41% read, until about 12:49\n" + misses,
		},
		"closed, with a block that does not read": {
			nil, lostParts,
			closed,
			"  " + ofFast(lostInUse) + "\n" + namesFiles + "\n" + write + "  " + onceMore +
				unnamed + fastMisses,
		},
		"in use, with a block that does not read": {
			nil, lostParts,
			inUse,
			"  " + ofFast(lostInUse) + "\n" + namesFiles + "\n" + back + "  " + onceMore +
				unnamed + misses,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			root := partRead(t, map[string]string{
				keptFast: ofFast(test.record), system + "degraded": "0", fast + "degraded": "1",
				system + "dev-dm-1/state": "in_sync,write_mostly", system + "dev-dm-1/slot": "1",
				"proc/self/mountinfo": test.mounts + starts,
			}, test.since, fast+"dev-dm-5/")
			asksHowFar(t, root, "fast: not whole\n"+test.want+fastAfterRead+
				"large: whole\nsystem: whole\n")
		})
	}
}

func TestStatusOpensNoDataThatMissAThirdDisk(t *testing.T) {
	t.Parallel()

	began := today().Add(-time.Hour)
	text, _ := run(t.Context(), []string{"status"}, &sets.Host{
		Files: os.DirFS(partRead(t, map[string]string{
			keptFast:              strings.ReplaceAll(halfRead, "system", "fast"),
			fast + "degraded":     "2",
			fast + "raid_disks":   "3",
			"proc/self/mountinfo": mounted("/", "/persist/large") + starts,
		}, &began, fast+"dev-dm-5/")), Namer: named, Now: today,
	}, 1000)
	if !strings.Contains(text, "until about 12:49\n") || strings.Contains(text, "by themselves") {
		t.Errorf("run() = %q, want no word that these data open", text)
	}
}

func TestStatusSaysNoReadOfADiskThatWaitsForNone(t *testing.T) {
	t.Parallel()

	began := today().Add(-time.Hour)
	for name, test := range map[string]struct {
		files map[string]string
		gone  []string
	}{
		"one that is missing": {nil, []string{"disk/b"}},
		"one set aside": {
			map[string]string{asideDisks: "integrity-system-1" + wroteOn}, nil,
		},
		"one that gave no answer": {
			map[string]string{silentDisks: "/disk/b out"}, nil,
		},
		"one of an array that does not run": {nil, []string{system + "degraded"}},
		"one beside two whole ones, with nothing kept": {map[string]string{
			wasRead: "", system + "dev-dm-2/state": "in_sync", system + "dev-dm-2/slot": "1",
		}, nil},
		"one while a copy waits": {map[string]string{
			keptLook: written12, layout: withLook(withReads(declared)),
		}, nil},
		"one that the read does not name": {map[string]string{
			wasRead: strings.Replace(halfRead, `["integrity-system-1"]`, "[]", 1),
		}, nil},
		"a spare that no read names yet": {
			map[string]string{layout: asSpare(), wasRead: ""}, nil,
		},
		"one on a server where no unit reads": {
			map[string]string{layout: declared}, nil,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			files := map[string]string{wasRead: halfRead}
			maps.Copy(files, test.files)
			host := &sets.Host{
				Files: os.DirFS(partRead(t, files, &began, test.gone...)), Namer: named, Now: today,
			}
			said, code := run(t.Context(), []string{"status"}, host, 1000)
			if code != 1 || strings.Contains(said, "is read before") {
				t.Errorf("run() = %d, %q, want no word of a read", code, said)
			}
		})
	}
}

func TestStatusGivesTheStepsOfTheReadAlone(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		wasRead: lostParts, system + "dev-dm-0/bad_blocks": "8 16",
		"sys/fs/btrfs/system/devinfo/1/error_stats": strings.Replace(
			clean, "read_errs 0", "read_errs 16", 1,
		),
	}
	began := today().Add(-150 * time.Minute)
	for name, test := range map[string]struct {
		since *time.Time
		scrub string
		want  string
	}{
		"while it runs":             {&began, scrubbed, pieces},
		"once it ended":             {nil, scrubbed, pieces},
		"once a scrub met the same": {nil, strings.Replace(scrubbed, "}", `,"lost":true}`, 1), ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			changed := maps.Clone(files)
			changed[results+"system.json"] = test.scrub
			text, code := run(t.Context(), []string{"status"}, &sets.Host{
				Files: os.DirFS(partRead(t, changed, test.since)), Namer: named, Now: today,
			}, 1000)
			if want := test.want + "  /disk/a: system had errors\n"; code != 1 ||
				!strings.Contains(text, want) || strings.Contains(text, "--reset") {
				t.Errorf("run() = %d, %q, want %q, and no step beside those of the read", code,
					text, want)
			}
		})
	}
}

func TestStatusSaysHowFarTheReadOfASpareIs(t *testing.T) {
	t.Parallel()

	began := today().Add(-time.Hour)
	text, _ := run(t.Context(), []string{"status"}, &sets.Host{
		Files: os.DirFS(partRead(t, map[string]string{
			layout: asSpare(), wasRead: halfRead,
		}, &began)), Namer: named, Now: today,
	}, 1000)
	if want := readNow + "41% read, until about 12:49\n"; !strings.Contains(text, want) {
		t.Errorf("run() = %q, want %q", text, want)
	}
}

func TestStatusSaysTheHoursOfWhoReadsIt(t *testing.T) {
	t.Parallel()

	began := today().Add(-time.Hour)
	for record, want := range map[string]string{
		halfRead:  "until about 13:49\n",
		lostParts: "--since='2026-12-24 10:41'",
	} {
		since := &began
		if record == lostParts {
			since = nil
		}
		text, _ := run(t.Context(), []string{"status"}, &sets.Host{
			Files: os.DirFS(partRead(t, map[string]string{wasRead: record}, since)), Namer: named,
			Now: func() time.Time { return today().In(time.FixedZone("CET", 3600)) },
		}, 1000)
		if !strings.Contains(text, want) {
			t.Errorf("run() = %q, want %q", text, want)
		}
	}
}

func asSpare() string {
	const old = `{"name": "integrity-system-1", "disk": "/disk/b", "partition": "/disk/b-part2"}`
	head, rest, _ := strings.Cut(withReads(declared), old)

	return strings.TrimRight(head, ", \n\t") +
		strings.Replace(rest, `"spares": [`, `"spares": [`+old+",", 1)
}

func asksHowFar(t *testing.T, root, want string) {
	t.Helper()

	answers(t, "status", os.DirFS(root), 1, want)
}

// halfway is a server whose second disk is out of the system, and whose read runs since a time.
func partRead(
	t *testing.T, changed map[string]string, since *time.Time, gone ...string,
) string {
	t.Helper()

	files := map[string]string{layout: withReads(declared), system + "degraded": "1"}
	maps.Copy(files, changed)
	if _, in := files[system+"dev-dm-1/state"]; !in {
		gone = append(gone, system+"dev-dm-1/")
	}
	root := tree(t, files, gone...)
	if since != nil {
		runs := filepath.Join(root, "run", "monad-disks-read")
		place(t, runs, folder)
		if timeErr := os.Chtimes(runs, *since, *since); timeErr != nil {
			t.Fatal(timeErr)
		}
	}

	return root
}
