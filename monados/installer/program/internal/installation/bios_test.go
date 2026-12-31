// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
)

const (
	firstWords = `
BIOS started this PC. Many PCs that do so have UEFI too, which starts a server from any disk, and
lets Secure Boot protect it. Look for UEFI in the settings of this PC: if it is there, choose it,
and start from this USB stick again. Go on only if it is not.`

	noSecureWords = `
BIOS has no Secure Boot, so nothing protects the start of this server: who can write on its disks
can change what starts, and then read all that the server opens.`

	wideLine  = "  Wide, 4.0 TB, hard disk, SATA port 2 of controller 00:17.0\n"
	orderHead = `This PC starts by BIOS. At the next start open its settings and,
in the start order, put before any USB stick:
`
	orderTail = `The stick of the key stays in the server, and a PC that tries it
first starts nothing. A new disk goes in while the server runs: an empty one in the first place
stops the start too.

`
	reachedByBIOS = reached + orderHead + wideLine + orderTail

	copyingByBIOS = `
The server is installed. It is still copying one disk to the other, and by BIOS this PC starts
it only from the disk that is being filled: leave it on until this says Done, and do not press
Ctrl+C. Until then, if one of the two disks dies, all may be lost.
system 50%`

	leftBarred = `
trial is installed, but this PC cannot start it yet. It starts by BIOS,
and each disk that BIOS may start has stopped, or holds no whole copy.
` + reachedByBIOS + takeOut + `poweroff
Check the cables of its disks. Then, in this order:
1. If the settings of this PC have UEFI, choose it, with Secure Boot off: the server starts.
2. Otherwise start the PC: a disk that had only stopped starts the server.
3. If nothing starts, start from the USB stick of this ISO again, and run: installer repair trial
   It writes the start again, and erases nothing.
4. If still nothing starts, run there: installer install trial
   It begins again, and erases the disks.`
)

func TestInstallOfAServerByBIOSSaysWhatBIOSMeans(t *testing.T) {
	t.Parallel()

	tried := serveByBIOS(t)
	tried.checkNotEnrolled(t)
	said := tried.human.said
	secure := slices.Index(said, noSecureWords)
	if said[0] != firstWords || secure < 0 || said[secure+1] != withoutQuestion ||
		!strings.HasPrefix(said[secure+2], stickQuestion) {
		t.Errorf("Install() says %q, want first %q, then %q", said, firstWords, noSecureWords)
	}
	last := said[slices.IndexFunc(said, func(told string) bool {
		return strings.Contains(told, askedErase)
	})]
	for _, words := range []string{
		"\n\nBy BIOS this PC may start the server from disk 2 alone, and only from a disk",
		"starts the new one.\nThe installation asks nothing more",
	} {
		if !strings.Contains(last, words) {
			t.Errorf("before the erase, Install() says %q, without %q", last, words)
		}
	}
	done := strings.Replace(nextOfServer, reached, reachedByBIOS, 1)
	if said[len(said)-1] != done {
		t.Errorf("Install() ends with %q, want %q", said[len(said)-1], done)
	}
}

func TestInstallByBIOSGoesOnOnlyOnAYesToNoSecureBoot(t *testing.T) {
	t.Parallel()

	serveByBIOS(t, answers(false)).checkStopped(t)
}

func TestAWorkstationByBIOSIsRefusedBeforeTheErase(t *testing.T) {
	t.Parallel()

	eachAction(t, "by BIOS", func(t *testing.T, act func(*Installation) error) {
		t.Helper()

		tried := prepared(t, []func(tried *attempt){func(tried *attempt) {
			tried.startByBIOS(t, "nvme0n1")
			tried.human.picks = new(int)
		}})
		failure := fmt.Sprint(act(workstations(tried.fake, tried.human, tried.paths)))
		told := "complete the host file: role: a workstation starts by UEFI alone,"
		if !strings.HasPrefix(failure, told) || !tried.says(firstWords) ||
			!strings.Contains(failure, "\nIn this run no disk was touched.") {
			t.Errorf("it gives %q, after %q, want %q", failure, tried.human.said, told)
		}
		if tried.ranOne("nix eval") || tried.ranOne("/format") {
			t.Errorf("it went on, and ran %q", tried.fake.ran)
		}
	})
}

//nolint:funlen // Each state of a disk that md still fills is one case.
func TestInstallByBIOSTellsWhenThisPCCannotStartTheServerYet(t *testing.T) {
	t.Parallel()

	const (
		barred = "wait for the copy of the disks: by BIOS this PC starts the server only once the" +
			" copy is whole\nthe log is kept on the disk" + leftBarred
		each  = "let each disk start the server: "
		again = `Check the cables of its disks, then run again: installer install trial
It begins again, and erases the disks. If this happens again, one of them is broken: replace it.`
		copied = "1 recover 1 / 2"
		whole  = "0 idle none"
	)
	half := strings.Replace(leftHalf, reached, reachedByBIOS, 1)
	fast := orderHead + "  Fast, 1.0 TB, SSD or hard disk\n"
	later := fast + "then, as the server has not written their start yet:\n" + wideLine + orderTail
	for name, test := range map[string]filled{
		"the copy ends": {
			able: []string{"sda"}, system: []string{copied, whole}, writes: 2, runs: 2,
			said: copyingByBIOS,
		},
		"the copy ends, and BIOS may start each disk": {
			able: []string{"nvme0n1", "sda"}, system: []string{copied, whole}, writes: 2, runs: 2,
			said: fast + wideLine + orderTail,
		},
		"the owner stops waiting": {
			able: []string{"sda"}, system: []string{copied}, isStopped: true, runs: 1,
			said: copyingByBIOS, told: barred, left: leftBarred,
		},
		"the owner stops waiting, and BIOS may start the other disk": {
			able: []string{"nvme0n1", "sda"}, system: []string{copied}, isStopped: true, runs: 1,
			said: stopped + "\n" + strings.Replace(nextOfServer, reached, reached+later, 1),
		},
		"a part does not read, and only the other disk has a start": {
			able: []string{"sda"}, system: []string{copied, whole + "; 128 8"}, runs: 1,
			said: copyingByBIOS,
			told: "wait for the copy of the disks: system: a part of a disk does not read or write",
			left: "\ntrial is installed, but a part of what it holds has no second copy.\n" + again,
		},
		"no disk has a start any more": {
			able: []string{"sda"}, system: []string{copied, whole}, runs: 2, told: each,
			lost: "/boot/EFI/monados/inputs",
		},
		"the only disk that BIOS may start dies": {
			able: []string{"sda"}, system: []string{copied, whole}, dies: "ata-SDA_longer",
			writes: 2, runs: 2, said: copyingByBIOS, told: each + halfCopied,
			left: stoppedWide + "the log is kept on the disk" + leftBarred,
		},
		"the other disk dies": {
			able: []string{"sda"}, system: []string{copied, whole}, dies: "nvme-Fast_1_1",
			writes: 2, runs: 2, said: copyingByBIOS, told: each + halfCopied,
			left: stoppedFast + half,
		},
		"the disk that BIOS may start gets no start": {
			able: []string{"sda"}, system: []string{copied, whole}, runs: 2, told: each,
			left: leftBarred,
		},
		"it gets no start, and the stick of the ISO is unplugged": {
			able: []string{"sda"}, system: []string{copied, whole}, fails: 2, isUnplugged: true,
			refusing: "gpgv ", runs: 2, told: each + "the program failed\n",
			left: leftOut + "The memory of this machine ran out.\nthe log is kept on the disk" +
				leftBarred,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				tried := test.install(t)
				told, isDone := fmt.Sprint(tried.failure), test.told == ""
				left := cmp.Or(test.left, tried.erasedServer())
				if test.ran != test.runs || !tried.says(test.said) ||
					(tried.failure == nil) != isDone || tried.says("\nDone.") != isDone ||
					!isDone && !strings.HasPrefix(told, test.told) ||
					!isDone && !strings.HasSuffix(told, left) {
					t.Errorf("Install() = %q, and says %q, want %+v", told, tried.human.said, test)
				}
			})
		})
	}
}

func TestRepairByBIOSSaysWhichDisksGoFirst(t *testing.T) {
	t.Parallel()

	const (
		done = "\nDone. trial starts with the new version. The log of this repair is kept at" +
			" /persist/installer.log.\n"
		elsewhere = "By BIOS this PC cannot start the server from the disks just written. Only\n" +
			"UEFI can: look for it in the settings of this PC, or put the disks in one that has" +
			" it.\n\n"
	)
	for sector, words := range map[string]string{
		"512":  orderHead + "  Slow, 1.0 TB, SSD or hard disk\n" + orderTail,
		"4096": elsewhere,
	} {
		server := mending(t, func(server *owned) {
			delete(server.system(t), uefiFile)
			clear(server.variables)
			server.replace("lsblk", `"name": "sda", `, `"name": "sda", "log-sec": `+sector+`, `)
		})
		want := done + words + takeOut + "reboot\nThen, from your own computer: ssh" +
			" alice@ADDRESS, with the address that the screen of\ntrial shows. Answer yes only if" +
			" it shows this identity: " + identity
		if server.failure != nil || !server.says(firstWords) ||
			server.human.said[len(server.human.said)-1] != want {
			t.Errorf("Repair() = %v, and says %q, want %q", server.failure, server.human.said, want)
		}
	}
}

func TestEnrollByBIOSSaysToLookForUEFI(t *testing.T) {
	t.Parallel()

	machine := again(t, func(machine *owned) {
		delete(machine.system(t), uefiFile)
		clear(machine.variables)
	})
	if !errors.Is(machine.failure, errNoSecureBoot) || machine.human.said[0] != firstWords {
		t.Errorf("Enroll() = %v, after %q", machine.failure, machine.human.said)
	}
}

func (tried *attempt) startByBIOS(t *testing.T, able ...string) {
	t.Helper()

	if len(able) == 0 {
		return
	}
	delete(tried.system(t), uefiFile)
	clear(tried.variables)
	answers(true)(tried)
	for _, name := range able {
		tried.replace("lsblk", `"name": "`+name+`", `, `"name": "`+name+`", "log-sec": 512, `)
	}
	if slices.Contains(able, "nvme0n1") {
		tried.replace("lsblk", `"tran": "nvme"`, `"tran": "sas"`)
	}
}

func serveByBIOS(t *testing.T, changes ...func(tried *attempt)) *attempt {
	t.Helper()

	return serve(t, append([]func(tried *attempt){func(tried *attempt) {
		tried.startByBIOS(t, "sda")
		tried.replace("nix eval", `["/boot"]`, `["/boot","/other"]`)
		tried.replace("lsblk", `"name": "sdc", `, `"name": "sdc", "log-sec": 512, `)
		writeStart(t, tried.paths.Target+"/other")
	}}, changes...)...)
}
