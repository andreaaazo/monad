// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

const leftKeyOnStick = `
The key was being written on the USB stick: what the stick held may be lost.
The disks of the server are whole. Once the cause is gone, run again: installer install trial`

func TestInstallNeverOffersADiskOfTheServerUnderAnotherName(t *testing.T) {
	t.Parallel()

	tried := serve(t, func(tried *attempt) {
		tried.replace("lsblk", `"name": "nvme0n1", "type": "disk", "tran": "nvme"`,
			`"name": "nvme0n1", "type": "disk", "tran": "usb"`)
	})
	if tried.failure != nil || tried.says("Fast, 1.0 TB, on USB") {
		t.Errorf("Install() = %v, and offers a disk to erase: %q", tried.failure, tried.human.said)
	}
}

func TestInstallNeverOffersTheStickOfTheISOByItsLabel(t *testing.T) {
	t.Parallel()

	tried := serve(t, func(tried *attempt) {
		tried.replace("lsblk", `"model": "Plain"`, `"model": "Plain", "label": "the ISO"`)
	})
	if tried.failure != nil || tried.says("Plain") {
		t.Errorf(
			"Install() = %v, and offers the stick of the ISO: %q", tried.failure, tried.human.said,
		)
	}
}

func TestInstallSaysWhichSticksItCannotOffer(t *testing.T) {
	t.Parallel()

	asked := ""
	tried := serve(t, func(tried *attempt) {
		for _, name := range []string{"sdb", "sdd"} {
			tried.fake.answers[udevadm+"/dev/"+name] = "DEVLINKS=/dev/disk/by-id/usb-Twin-0:0\n"
		}
		tried.fake.answers[udevadm+"/dev/sdc"] = "DEVLINKS=\n"
		tried.human.chooses = func(question string, options []string) int {
			asked = question + strings.Join(options, "\n")
			tried.human.stop = &fault{turn: 1}

			return 0
		}
	})
	if !errors.Is(tried.failure, errProgram) || !strings.HasSuffix(asked, `the stick of this ISO.
Left out, as no name in /dev/disk/by-id is theirs alone:
  SanDisk Ultra, 32 GB, on USB, /dev/sdb
  Plain, 16 GB, on USB, /dev/sdd
Two equal sticks share one. Unplug the other or, if it is the stick of this ISO, use one of
another brand or model.
none of these: I have plugged in another one now`) {
		t.Errorf("Install() = %v, and asks %q", tried.failure, asked)
	}
}

func TestInstallErasesNoDiskWithoutOneKeyThatCanBeRead(t *testing.T) {
	t.Parallel()

	const differs = "the USB stick does not give back the key written on it: use another stick"
	for told, change := range map[string]func(tried *attempt){
		differs:          func(tried *attempt) { tried.fake.loses = true },
		differs + "\x00": func(tried *attempt) { tried.fake.wears = true },
		"an older key of this server is plugged in, and it could start with that one:" +
			" unplug it": func(tried *attempt) {
			tried.fake.answers["blkid"] = "/dev/sdb1\n/dev/sdd1\n"
		},
	} {
		tried := serve(t, change)
		told = "write the key on the USB stick: " + strings.TrimRight(told, "\x00") + leftKeyOnStick
		if fmt.Sprint(tried.failure) != told || tried.ranOne("env ") {
			t.Errorf("Install() = %q, want %q", tried.failure, told)
		}
	}
}

func TestInstallOffersOnlyTheSticksThatCanBecomeTheKey(t *testing.T) {
	t.Parallel()

	tried := serve(t, func(tried *attempt) {
		picked := 0
		tried.human.chooses = func(_ string, options []string) int {
			picked++
			tried.human.said = append(tried.human.said, strings.Join(options, "\n"))
			if picked == 1 {
				tried.replace("lsblk", `"model": "Ultra"`, `"model": "New"`)

				return len(options) - 1
			}

			return 0
		}
		tried.replace("lsblk", `"name": "sda", "type": "disk", "tran": "sata"`,
			`"name": "sda", "type": "disk", "tran": "usb"`)
	})
	if tried.failure != nil {
		t.Fatal(tried.failure)
	}

	again := "\nPlain, 16 GB, on USB\nnone of these: I have plugged in another one now"
	for _, offered := range []string{
		"SanDisk Ultra, 32 GB, on USB, holds partitions" + again,
		"SanDisk New, 32 GB, on USB, holds partitions" + again,
	} {
		if !slices.Contains(tried.human.said, offered) {
			t.Errorf("Install() does not offer %q in %q", offered, tried.human.said)
		}
	}
}
