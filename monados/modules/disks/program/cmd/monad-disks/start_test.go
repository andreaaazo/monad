// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

const (
	picked     = "taken by hand, in the menu\n"
	identities = "dev/disk/by-partuuid/"
	notNoted   = "  it is not noted on each of its start partitions, so the next start may run " +
		"from it again: " + unitSays
	apartFile = results + "apart"
	notesFile = "run/monad-boot-start/notes"
	ranFile   = "run/monad-disks-ran"
	whyFile   = "run/monad-disks-start"

	reboots = "run sudo systemctl reboot"
	byMenu  = "  this start runs from the disk chosen in the menu: its files may not be " +
		"the newest\n"
	copyIt = "  what is written now stays on this disk: copy what you need to another machine " +
		"before you restart\n"
	goBack   = "  to go back to the other disks, " + reboots + "\n"
	lastLine = "  the last line of the menu at the start, Files missing or old? Start from one " +
		"disk, starts from the others: to look at their files, "
	look = lastLine + reboots + "\n"
	lost = "  the clock had lost the time when this server started: the disk in use may " +
		"not be the one used last\n"
	onceRight = ", but only once the clock is right"
	stillLost = "  it still says Thu Dec 24 12:00:00 2026: if that is wrong, run sudo date --set " +
		"'YYYY-MM-DD HH:MM' && sudo hwclock --systohc --utc --noadjfile, with the time of " +
		"now in it\n"
	lookedNewer = " looked newer than the disk in use at an earlier start: its files may be newer\n"
	notKept     = "  which disks ran apart could not be written down, so the next start may not " +
		"say which may hold newer files: run sudo systemctl restart monad-disks-return.service; " +
		"if this line stays, sudo journalctl --unit=monad-disks-return.service says why\n"
	notRead = "  what was written down of the disks that ran apart does not read, so a newer one " +
		"may not be named: run sudo rm /var/lib/monad-disks/apart && sudo systemctl restart " +
		"monad-disks-return.service\n"
	onceKept = ", but only once the disks that ran apart are written down"
	parted   = "/disk/b 1797660000 20 1797667200 30\n"
	partedO  = "/disk/e2 1797660000 20 1797667200 30\n"
	unseen   = "-62135596800 0\n"
	forNow   = "  it is for this time alone: the next start goes back to the other disks, and " +
		"may call this one newer\n"
	neither   = "  whether the clock was right at this start is not known: " + unitSays
	unitSays  = "sudo journalctl --boot --unit='monad-boot-align-*' says why\n"
	leaveB    = "  leave /disk/b in: it holds files of fast and large too\n"
	missingB  = "  /disk/b: the disk is missing\n"
	goneB     = missesOne + missingB
	plugIn    = "connect each disk that is missing, then "
	missesOne = "  md_system misses 1 of its 2 disks\n"
	leftB     = "  set aside: /disk/b" + lastWrite + missesOne
	before    = "; last written Sat Dec 19 09:30:00 2026, before this start"
	keepA     = keepOne + "a\n"
	usedA     = keepA + "  in use: /disk/a" + before + "; "
	untold    = "; when it was last written is not known; why this start took it is not known: " +
		"sudo journalctl --boot --unit=monad-arrays.service says why\n"
	version = "taken for the version that the menu started\n"

	undatedAB = "integrity-system-0 /disk/a\nintegrity-system-1 /disk/b\n"
	wroteA    = "integrity-system-0 /disk/a 1797672600 40\n"
	wroteB    = "integrity-system-1 /disk/b 1797667200 30\n"
)

func TestStatusHoldsEachRestartUntilTheClockIsRight(t *testing.T) {
	t.Parallel()

	waits := plugIn + reboots + onceRight + ", and /disk/c gives an answer again: until then " +
		"it does not end"
	answers(t, "status", server(t, map[string]string{
		layout: noting(""), notesFile: "clock 1861920000", whyFile: "version",
		silentDisks: "/disk/c out", system + "degraded": "1",
		"proc/self/mountinfo": mounted("/", "/persist/large"),
	}, fast+"degraded", "disk/b", system+"dev-dm-1/"), 1, "fast: not whole"+shut+"  "+waits+
		dead+"\n  not mounted at /persist/fast\n  md_fast does not run\n"+missingB+
		"large: not whole\n"+missingB+"system: not whole\n"+lost+stillLost+lastLine+waits+"\n"+
		goneB)
	answers(t, "status", server(t, map[string]string{
		layout: noting(""), asideDisks: "integrity-system-1" + wroteOn,
		notesFile: "clock 1861920000", whyFile: "version", ranFile: wroteA + wroteB,
		"proc/self/mountinfo": mounted("/", "/persist/large", "/persist/fast"),
	}, fast+"degraded", system+"dev-dm-1/"), 1, "fast: not whole\n  md_fast does not run"+
		strings.Replace(restarts, ";", onceRight+";", 1)+"large: whole\nsystem: not whole\n"+
		lost+stillLost+strings.TrimPrefix(kept, "\n")+leaveB+lastLine+reboots+onceRight+"\n"+
		usedA+version+"  set aside: /disk/b"+lastWrite)
}

func TestStatusSaysNothingOfTheStartWhileTheSystemHasItsHalves(t *testing.T) {
	t.Parallel()

	for why, notes := range map[string]string{"version": "clock 1861920000", "menu": "noted"} {
		answers(t, "status", server(t, map[string]string{
			layout: noting(""), whyFile: why, notesFile: notes, ranFile: wroteA + wroteB,
			apartFile: folder, "proc/self/mountinfo": mounted("/", "/persist/fast"),
		}, "disk/c", btrfs+"devices/"), 1, "fast: whole\nlarge: not whole"+shut+"  "+first+"\n"+
			never+"  not mounted at /persist/large\n  /disk/c: the disk is missing\n"+
			"system: not whole\n  /disk/c: the disk is missing\n")
	}
}

func TestStatusSaysThatTheClockWasLostBesideASpare(t *testing.T) {
	t.Parallel()

	for count, want := range map[string][2]string{
		"40": {"", ""},
		"41": {"  /disk/d was written more times than the disk in use: its files may be newer\n" +
			notKept, onceKept},
	} {
		answers(t, "status", server(t, map[string]string{
			layout:  noting(`"disks": [{` + starting(1) + `}], `),
			whyFile: "version", notesFile: "clock 1\nundated /boot/esp-1",
			asideDisks: "integrity-system-2" + wroteOn + "integrity-system-3" + wroteOn,
			ranFile: wroteA + "integrity-system-2 /disk/c 1797667200 35\n" +
				"integrity-system-3 /disk/d 1797667200 " + count,
		}, system+"dev-dm-2/", system+"dev-dm-3/"), 1, "fast: whole\nlarge: whole\n"+
			"system: not whole\n"+lost+want[0]+strings.TrimPrefix(kept, "\n")+"  leave /disk/c in"+
			": it holds files of large too\n  leave /disk/d"+freed+lastLine+reboots+want[1]+
			"\n"+keepA+"  in use: /disk/a, /disk/b"+before+"; "+version+"  set aside: /disk/c"+
			lastWrite+
			"  set aside: /disk/d"+lastWrite)
	}
}

func TestStatusSaysWhichHalfRunsAndWhy(t *testing.T) {
	t.Parallel()

	explained := strings.TrimPrefix(kept, "\n") + leaveB
	for name, test := range map[string]struct {
		files map[string]string
		want  string
		gone  []string
	}{
		"the disk whose version the menu started, written last and most": {
			want: explained + look + usedA + version + leftB,
		},
		"the disk written most": {
			files: map[string]string{
				whyFile: "latest", ranFile: wroteA + "integrity-system-1 /disk/b 1797672600 40\n",
			},
			want: explained + look + usedA + "taken as the one written most\n" + leftB,
		},
		"the disk that mdadm took": {
			files: map[string]string{whyFile: "mdadm"},
			want: explained + look + usedA + "taken as mdadm shows it written last, for the " +
				"start could not judge the disks, or start those it chose: sudo journalctl " +
				"--boot --unit=monad-arrays.service says why\n" + leftB,
		},
		"an older disk, once the others did not start": {
			files: map[string]string{whyFile: "alone"},
			want: explained + look + usedA + "taken as the disks written after it did not " +
				"start: sudo journalctl --boot --unit=monad-arrays.service says why\n" + leftB,
		},
		"a start that did not say why, nor when": {
			files: map[string]string{
				ranFile: "integrity-system-0 /disk/a now\n" + wroteB, notesFile: "clock now",
			},
			gone: []string{whyFile},
			want: explained + look + keepA + "  in use: /disk/a" + untold + leftB,
		},
		"a start whose clock nobody judged yet": {
			gone: []string{notesFile},
			want: neither + explained + look + usedA + version + leftB,
		},
		"another disk written later": {
			files: map[string]string{
				apartFile: parted, ranFile: undatedAB + wroteA +
					"integrity-system-1 /disk/b 1797672601 30\n",
			},
			want: "  /disk/b was written after the disk in use, if the clock was right: its " +
				"files may be newer\n" + explained + look + usedA + version + leftB,
		},
		"another disk written more times, which is not written down": {
			files: map[string]string{
				ranFile: wroteA + "integrity-system-1 /disk/b 1797672600 41\n",
			},
			want: "  /disk/b was written more times than the disk in use: its files may be " +
				"newer\n" + notKept + explained + lastLine + reboots + onceKept + "\n" + usedA +
				version + leftB,
		},
		"another disk that was newer at an earlier start": {
			files: map[string]string{apartFile: parted},
			want:  "  /disk/b" + lookedNewer + explained + look + usedA + version + leftB,
		},
		"another disk that was newer at an earlier start, and is missing": {
			files: map[string]string{apartFile: parted, ranFile: undatedAB + wroteA},
			gone:  []string{"disk/b"},
			want:  "  /disk/b" + lookedNewer + goneB,
		},
		"a disk that is missing since the start, which dated no disk": {
			files: map[string]string{ranFile: undatedAB},
			gone:  []string{"disk/b"},
			want:  goneB,
		},
		"a disk that is missing since the start": {
			files: map[string]string{apartFile: "/disk/b 1797672600 40 " + unseen, ranFile: wroteA},
			gone:  []string{"disk/b"},
			want:  goneB,
		},
		"a disk that is missing since the start, which is not written down": {
			files: map[string]string{ranFile: wroteA + "integrity-system-1 /disk/b\n"},
			gone:  []string{"disk/b"},
			want:  notKept + goneB,
		},
		"a disk that entered since the start, then went away": {
			files: map[string]string{ranFile: wroteA, notesFile: "undated /boot/esp-1"},
			gone:  []string{"disk/b"},
			want:  goneB,
		},
		"another disk, when what was written down does not read": {
			files: map[string]string{apartFile: folder},
			want: notRead + explained + lastLine + reboots + onceKept + "\n" + usedA + version +
				leftB,
		},
		"a disk chosen in the menu, older than the other one, which is not written down": {
			files: map[string]string{
				whyFile: "menu", notesFile: "noted",
				ranFile: wroteA + "integrity-system-1 /disk/b 1797672601 30\n",
			},
			want: byMenu + forNow + copyIt + notKept + explained +
				strings.TrimSuffix(goBack, "\n") + onceKept + "\n" + usedA + picked + leftB,
		},
		"another disk that ran with no clock, whatever its date": {
			files: map[string]string{
				apartFile: parted, ranFile: wroteA + "integrity-system-1 /disk/b 1797672601 41\n",
				notesFile: "undated /boot/esp-1\nundated /boot/esp-4\n",
			},
			want: "  /disk/b last ran with a clock that had lost the time, so no date says which " +
				"was used last: its files may be newer\n" + explained + look +
				usedA + version + leftB,
		},
		"a clock that was lost at the start and is right now, as that of the disk in use": {
			files: map[string]string{notesFile: "clock 1797672600\nundated /boot/esp-4"},
			want:  lost + explained + look + usedA + version + leftB,
		},
		"a clock that is still lost": {
			files: map[string]string{notesFile: "clock 1861920000"},
			want: lost + stillLost + explained + lastLine + reboots + onceRight + "\n" + usedA +
				version + leftB,
		},
		"a clock that was lost, beside a disk out of its array": {
			files: map[string]string{notesFile: "clock 1", asideDisks: ""},
			want:  lost + missesOne + "  /disk/b: integrity-system-1" + strayed,
		},
		"a clock that was lost, beside a disk that is missing": {
			files: map[string]string{
				notesFile: "clock 1", ranFile: wroteA, apartFile: parted,
			},
			gone: []string{"disk/b"},
			want: lost + "  /disk/b" + lookedNewer + lastLine + plugIn + reboots + "\n" + goneB,
		},
		"a disk chosen in the menu, whose other one was taken out since": {
			files: map[string]string{whyFile: "menu", notesFile: "noted"},
			gone:  []string{"disk/b"},
			want: byMenu + forNow + copyIt + "  to go back to the other disks, " + plugIn +
				reboots + "\n" + goneB,
		},
		"another half, beside a version on trial": {
			files: map[string]string{trialRuns: "->/nix/store/new"},
			want:  explained + lastLine + keeps + "\n" + usedA + version + leftB,
		},
		"another half, beside a spare out of its array": {
			gone: []string{system + "dev-dm-2/"},
			want: explained + lastLine + settles + "\n" + usedA + version + leftB +
				"  /disk/c: integrity-system-2" + strayed,
		},
		"another half, beside a leg open on a disk that went away": {
			gone: []string{"sys/class/block/dm-2/slaves/"},
			want: explained + lastLine + settles + "\n" + usedA + version + leftB +
				"  /disk/c: integrity-system-2 is open on a disk that went away\n",
		},
		"another half, beside a disk that gives no answer": {
			files: map[string]string{silentDisks: "/disk/d out"},
			gone:  []string{system + "dev-dm-3/"},
			want: explained + lastLine + reboots + ", but only once /disk/d gives an answer " +
				"again: until then it does not end\n" + usedA + version + leftB +
				"  /disk/d: integrity-system-3" + silent + "; if it gives none again, take it " +
				"out and put a new one in its place: monad-disks --help says how\n",
		},
		"a spare that took the place of the disk set aside, written last": {
			files: map[string]string{
				apartFile:           "/disk/b 1797672600 40 " + unseen,
				ranFile:             wroteA + "integrity-system-3 /disk/d 1797672601 40\n",
				system + "degraded": "0", system + "dev-dm-3/state": "in_sync",
				system + "dev-dm-3/slot": "1",
			},
			want: explained + look + keepA + "  in use: /disk/a, /disk/d" +
				strings.Replace(before, "30:00", "30:01", 1) + "; " + version + "  set aside: " +
				"/disk/b" + lastWrite + "  /disk/d: the spare integrity-system-3 is in use\n",
		},
		"a disk in use whose place has the line of another": {
			files: map[string]string{
				ranFile:             wroteA + wroteB + "integrity-system-3 /disk/e 1797672601 41\n",
				system + "degraded": "0", system + "dev-dm-3/state": "in_sync",
				system + "dev-dm-3/slot": "1",
			},
			want: explained + look + keepA + "  in use: /disk/a, /disk/d" + before + "; " +
				version + "  set aside: /disk/b" + lastWrite +
				"  /disk/d: the spare integrity-system-3 is in use\n",
		},
		"another half, by its name in the menu": {
			files: map[string]string{
				identities + "0ddba11d-7308": "->../../sda1",
				identities + "199f1a22-7308": "->../../sdb1",
				asideDisks: "integrity-system-1" + wroteOn +
					"integrity-system-3" + wroteOn,
			},
			gone: []string{system + "dev-dm-3/"},
			want: explained + "  leave /disk/d" + freed + look + usedA + version + "  set aside: " +
				"/disk/b" + strings.TrimSuffix(lastWrite, "\n") + "; in the menu, Disk 199f1a22\n" +
				"  set aside: /disk/d" + lastWrite + missesOne,
		},
		"a disk chosen in the menu, with a clock that was lost": {
			files: map[string]string{whyFile: "menu", notesFile: "clock 1\nnoted\n"},
			want:  byMenu + forNow + copyIt + lost + explained + goBack + usedA + picked + leftB,
		},
		"a disk of the menu, once it is kept": {
			files: map[string]string{whyFile: "kept", notesFile: "kept"},
			want:  explained + look + usedA + "kept by monad-disks keep\n" + leftB,
		},
		"a disk chosen in the menu, which the next start may keep": {
			files: map[string]string{
				whyFile: "menu", ranFile: wroteA + "integrity-system-1 /disk/b 1797672601 30\n",
			},
			gone: []string{notesFile},
			want: byMenu + notNoted + copyIt + neither + notKept + explained + usedA + picked +
				leftB,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			files := map[string]string{
				layout: noting(`"disks": [{` + starting(1) + `}], `), ranFile: wroteA + wroteB,
				asideDisks: "integrity-system-1" + wroteOn, system + "degraded": "1",
				whyFile: "version", notesFile: "",
			}
			maps.Copy(files, test.files)
			sound := "fast: whole\nlarge: whole\n"
			if slices.Contains(test.gone, "disk/b") {
				sound = strings.ReplaceAll(sound, "whole\n", "not whole\n"+missingB)
			}
			answers(t, "status", server(t, files, append(test.gone, system+"dev-dm-1/")...), 1,
				sound+"system: not whole\n"+test.want)
		})
	}
}

func TestStatusSaysNothingOfTheFilesOfANewDisk(t *testing.T) {
	t.Parallel()

	const old, blank = `"integrity-system-1", "disk": "/disk/b"`, `"disk": "/disk/n"`
	instead := strings.Replace(noting(`"disks": [{`+strings.Replace(starting(1), "k/b", "k/n", 1)+
		`}], `), old, `"integrity-system-1", `+blank, 1)
	beside := strings.Replace(noting(""), `{"name": `+old,
		`{"name": "integrity-system-4", `+blank+`}, {"name": `+old, 1)
	for name, test := range map[string]struct {
		layout, notes, ran, leg string
		gone                    []string
	}{
		"in the place of one that was newer": {
			layout: instead, ran: "integrity-system-1 /disk/b 1797672601 41\n", leg: "1",
		},
		"in the place of one that had lost the time": {
			layout: instead, ran: wroteB, notes: "undated /boot/esp-1", leg: "1",
		},
		"in the place of one that was missing": {
			layout: instead, ran: "integrity-system-1 /disk/b\n", leg: "1",
		},
		"beside the others": {layout: beside, ran: wroteB, leg: "4"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			files, short := map[string]string{
				layout: test.layout, ranFile: wroteA + test.ran, notesFile: test.notes,
				whyFile: "version", apartFile: parted, "disk/n": "->../dev/sdn",
				"disk/n-part1": "->../dev/sdn1", "sys/class/block/sdn1/dev": "8:9",
			}, ""
			var gone []string
			if test.leg == "1" {
				files[system+"degraded"], short = "1", missesOne
				gone = []string{system + "dev-dm-1/", "sys/class/block/dm-1/"}
			}
			answers(t, "status", server(t, files, gone...), 1, "fast: whole\nlarge: whole\n"+
				"system: not whole\n"+short+"  /disk/n: integrity-system-"+test.leg+
				" is not open\n")
		})
	}
}

func TestStatusSaysThatASpareWasNewerOnceItIsMissing(t *testing.T) {
	t.Parallel()

	for notes, want := range map[string][2]string{
		"":                 {"", ""},
		"clock 1":          {lost, lastLine + plugIn + reboots + "\n"},
		"clock 1861920000": {lost + stillLost, lastLine + plugIn + reboots + onceRight + "\n"},
	} {
		answers(t, "status", server(t, map[string]string{
			layout: noting(""), whyFile: "version", notesFile: notes, ranFile: wroteA + wroteB,
			apartFile: strings.Replace(parted, "/b", "/d", 1),
		}, "disk/d", system+"dev-dm-3/"), 1, "fast: whole\nlarge: whole\nsystem: not whole\n"+
			want[0]+"  /disk/d"+lookedNewer+want[1]+"  /disk/d: the disk is missing\n")
	}
}

func noting(more string) string {
	return strings.Replace(declared, "{", `{"notes": "/`+notesFile+`", `+more, 1)
}
