// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx,wrapcheck // Names and fixtures are the specification.
package interview

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
)

const (
	quickBarred = "\n  Fast, 1.0 TB, NVMe SSD, nvme-Fast_SERIAL_1: it is an NVMe"
	edgeBarred  = "\n  Edge, 40 GB, SSD, ata-Edge_1: its sectors are of 4096 bytes"
)

func TestCompleteRefusesAWorkstationByBIOSBeforeItsFirstQuestion(t *testing.T) {
	t.Parallel()

	const told = "role: a workstation starts by UEFI alone, and BIOS started this PC. Look for" +
		" UEFI in its settings, choose it, and start from this USB stick again. With none there," +
		" this PC can only be a server"
	whole := map[string]any{
		"repository": "alice/monad", "timeZone": "UTC", "user": "alice",
		"role": map[string]any{"workstation": map[string]any{"audio": true}},
	}
	for name, trial := range map[string]struct {
		current map[string]any
		asked   []string
	}{
		"a new host":           {asked: []string{"role"}},
		"a host that is whole": {current: whole},
	} {
		human := &person{answers: map[string]any{"role": "workstation"}}
		complete := func(facts *machine.Facts) error {
			_, askErr := New(human, facts, "27.05", nil, known("alice")).
				Complete(t.Context(), tied(), trial.current)

			return askErr
		}
		askErr := complete(byBIOS(serverDisksHere()))
		if !errors.Is(askErr, errBIOS) || askErr.Error() != told ||
			!slices.Equal(human.asked, trial.asked) {
			t.Errorf("%s: Complete() = %v after %q, want %q", name, askErr, human.asked, told)
		}
		if askErr = complete(ready(serverDisksHere())); errors.Is(askErr, errBIOS) {
			t.Errorf("%s: by UEFI, Complete() = %v", name, askErr)
		}
	}
}

func TestCompleteWantsForAServerByBIOSADiskThatMayStartIt(t *testing.T) {
	t.Parallel()

	disks := serverDisksHere()
	quick, edge, small := disks[0], disks[2], disks[3]
	quick.Sector, edge.Sector, small.Sector = 512, 4096, 512
	for want, here := range map[string][]machine.Disk{
		"a disk of 40 GB or more: there is none" + leftOutWords: {small},
		"a disk that BIOS may start, or UEFI in the settings of this PC. BIOS cannot start:" +
			quickBarred + edgeBarred + leftOutWords: {quick, edge, small},
	} {
		_, askErr := New(&person{}, byBIOS(here), "27.05", nil, Others{}).
			Complete(t.Context(), server(), hosted(nil))
		want = "role: this machine cannot be a server yet. It needs:\n- " + want
		if !errors.Is(askErr, errLacks) || askErr.Error() != want {
			t.Errorf("Complete() = %v, want %q", askErr, want)
		}
	}
}

func TestCompleteAsksAgainForADiskThatMayStartTheServerByBIOS(t *testing.T) {
	t.Parallel()

	here := serverDisksHere()[:3]
	here[1].Sector, here[2].Sector = 512, 4096
	other := here[1]
	other.Links = []string{"/dev/disk/by-id/ata-Not_chosen"}
	here = append(here, other)
	human := &person{answers: map[string]any{
		serverDisks: []any{[]int{0}, []int{0, 1}}, "Disk": true,
	}}
	_, askErr := New(human, byBIOS(here), "27.05", nil, Others{}).
		Complete(t.Context(), server(), hosted(nil))
	menu := "\nBIOS started this PC, and it must be able to start one of the disks." +
		" It cannot start:" + quickBarred + edgeBarred + "\n"
	if askErr != nil || !strings.HasSuffix(human.menu, menu) {
		t.Errorf("Complete() = %v, and asked %q, without %q", askErr, human.menu, menu)
	}
	refusal := []string{"\nBIOS cannot start this PC from the disks you chose:" + quickBarred +
		"\nChoose one that it may start, alone or beside them."}
	if !slices.Equal(human.said, refusal) {
		t.Errorf("Complete() said %q, want %q", human.said, refusal)
	}
	showed(t, human, []string{
		"\n\nBy BIOS this PC may start the server from disk 2 alone, and only",
		"starts the new one.\n\nOnce they are formatted, another way means to install again.",
	})
}

func TestCompleteNamesNoDiskWhenBIOSMayStartEach(t *testing.T) {
	t.Parallel()

	here := serverDisksHere()[1:3]
	here[0].Sector, here[1].Sector = 512, 512
	human := &person{answers: map[string]any{serverDisks: []int{0, 1}, "Disk": true}}
	_, askErr := New(human, byBIOS(here), "27.05", nil, Others{}).
		Complete(t.Context(), server(), hosted(nil))
	if askErr != nil || human.said != nil || strings.Contains(human.menu, "BIOS") {
		t.Errorf("Complete() = %v, after %q and %q", askErr, human.menu, human.said)
	}
}

func TestCompleteJudgesByBIOSTheDisksOfAHost(t *testing.T) {
	t.Parallel()

	here := serverDisksHere()[:3]
	here[1].Sector = 512
	human := &person{}
	complete := func(current any) error {
		_, askErr := New(human, byBIOS(here), "27.05", nil, Others{}).
			Complete(t.Context(), server(), hosted(current))

		return askErr
	}
	if askErr := complete(written(24576, "hdd", bulkLink)); askErr != nil || human.said != nil {
		t.Errorf("Complete() = %v after %q, and BIOS may start its disks", askErr, human.said)
	}

	human.answers = map[string]any{serverDisks: []int{1}, "Disk": true}
	told := []string{"\nBIOS cannot start this PC from the disks of the host file:" + quickBarred +
		"\nIf the settings of this PC have UEFI, press Ctrl+C and choose it there: UEFI starts" +
		" them.\nChoose the disks again: what the host file says of them is replaced."}
	askErr := complete(written(24576, "nvme", mainLink))
	if askErr != nil || !slices.Equal(human.said, told) || human.asked == nil {
		t.Errorf("Complete() = %v, and said %q, want %q", askErr, human.said, told)
	}
}

func byBIOS(disks []machine.Disk) *machine.Facts {
	facts := ready(disks)
	facts.BIOS = true

	return facts
}
