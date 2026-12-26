// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package interview

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/installer/program/internal/layout"
	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
)

const (
	leftOutWords = `
Left out, as a server takes disks of 40 GB or more:
  Small, 39 GB, SSD, /dev/disk/by-id/ata-Small_1`

	serverMenu = `
role.server.disks
The disks of the server. Each one is erased whole; the others are not touched.
The host file gets the name of the disk, which holds its serial number,` +
		` and the repository is public.` + leftOutWords + `
Left out, as no name in /dev/disk/by-id is theirs alone:
  Twin, 0 MB, SSD, /dev/sda
`

	waysMenu = `
role.server.disks
These disks can work in two ways. Either way, any one of them can break and nothing is lost.
Once they are formatted, the other way means to install again.
`
)

func TestCompleteWorksOutTheDisksOfAServer(t *testing.T) {
	t.Parallel()

	human := &person{answers: map[string]any{
		serverDisks: []any{[]int{1}, []int{0, 1}}, "Disk": []any{false, true},
	}}
	written, encodeErr := json.Marshal(askServer(t, human, serverDisksHere(), nil))
	if encodeErr != nil {
		t.Fatal(encodeErr)
	}
	stick := strings.Split(string(written), `"stick":"`)[1][:36]
	want := `{"partner":"/dev/disk/by-id/scsi-2","partnerSize":884172,"fastStack":"md",` +
		`"stick":"` + stick + `","disks":[` +
		`{"device":"/dev/disk/by-id/nvme-Fast_SERIAL_1","set":"fast","type":"nvme"},` +
		`{"device":"/dev/disk/by-id/scsi-2","set":"none","type":"hdd"}],` +
		`"systemSize":65536,"alone":false}`
	if string(written) != want {
		t.Errorf("Complete() wrote %s, want %s", written, want)
	}

	offered := []string{
		"Fast, 1.0 TB, NVMe SSD, nvme-Fast_SERIAL_1",
		"Slow, 1.0 TB, hard disk, scsi-2 (without the serial number of the disk itself:" +
			" another one in its place can have this name)",
		"Edge, 40 GB, SSD, ata-Edge_1",
	}
	if human.menu != serverMenu || human.least != 1 || !slices.Equal(human.offered, offered) {
		t.Errorf("Complete() asked %q of %q", human.menu, human.offered)
	}
	showed(t, human, []string{"\nDisk 1: Slow", "everything on it is lost"}, []string{
		"\nDisk 1: Fast", "\nDisk 2: Slow", `

Once they are formatted, another way means to install again.
Use these disks this way? With n you choose them again.`,
	})
}

func TestCompleteLetsTheOwnerChooseBetweenSpeedAndRoom(t *testing.T) {
	t.Parallel()

	for way, partner := range map[string]string{
		"Fast": "/dev/disk/by-id/ata-Edge_1", "More room": bulkLink,
	} {
		human := &person{answers: map[string]any{
			serverDisks: []any{[]int{0, 1, 2}, way}, "Disk": true,
		}}
		plan, isLayout := askServer(t, human, threeKinds(), nil).(*layout.Layout)
		if !isLayout || *plan.Partner != partner {
			t.Errorf("%s: Complete() = %+v, want the copy on %s", way, plan, partner)
		}
		choices := layout.Choices(layout.Ways(threeKinds()))
		if human.menu != waysMenu || !slices.Equal(human.offered, choices) {
			t.Errorf("%s: Complete() asked %q of %q", way, human.menu, human.offered)
		}
	}
}

func TestCompleteKeepsTheDisksOfAServer(t *testing.T) {
	t.Parallel()

	current := map[string]any{"alone": true}
	human := &person{}
	if kept := askServer(t, human, nil, current); !reflect.DeepEqual(kept, current) {
		t.Errorf("Complete() = %v, want %v", kept, current)
	}
}

func TestCompleteStopsWithoutTheDisksOfAServer(t *testing.T) {
	t.Parallel()

	here := serverDisksHere()
	for name, trial := range map[string]struct {
		human *person
		want  error
		told  string
		disks []machine.Disk
	}{
		"no disk is large enough": {
			disks: here[3:], human: &person{}, want: errNoDisk,
			told: "role: disks: there is no other disk to install on" + leftOutWords,
		},
		"none is chosen": {
			disks: here, human: &person{}, want: errAsked,
			told: "role: disks: nothing should be asked",
		},
		"no way is chosen": {
			disks: threeKinds(), want: errAsked,
			human: &person{answers: map[string]any{serverDisks: []any{[]int{0, 1, 2}, 0}}},
			told:  "role: disks: nothing should be asked",
		},
		"the owner does not answer": {
			disks: here, human: &person{answers: map[string]any{serverDisks: []int{0}}},
			want: errAsked, told: "role: disks: nothing should be asked",
		},
	} {
		_, askErr := New(trial.human, &machine.Facts{Disks: trial.disks}, "27.05", nil, Others{}).
			Complete(t.Context(), server(), hosted(nil))
		if !errors.Is(askErr, trial.want) || !strings.HasPrefix(askErr.Error(), trial.told) {
			t.Errorf("%s: Complete() = %v, want %s", name, askErr, trial.told)
		}
	}
}

func askServer(t *testing.T, human *person, disks []machine.Disk, current any) any {
	t.Helper()

	facts := &machine.Facts{Disks: disks, Unnamed: []machine.Disk{
		{Links: []string{"/dev/sda"}, Model: "Twin", Type: "ssd"},
	}}
	complete, askErr := New(human, facts, "27.05", nil, Others{}).
		Complete(t.Context(), server(), hosted(current))
	if askErr != nil {
		t.Fatal(askErr)
	}

	return inside(t, inside(t, complete, "role"), "server")["disks"]
}

func showed(t *testing.T, human *person, layouts ...[]string) {
	t.Helper()

	if len(human.agreed) != len(layouts) {
		t.Fatalf("Complete() showed %q, want %d layouts", human.agreed, len(layouts))
	}
	for position, words := range layouts {
		for _, told := range words {
			if !strings.Contains(human.agreed[position], told) {
				t.Errorf("Complete() showed %q, without %q", human.agreed[position], told)
			}
		}
	}
}

func hosted(disks any) map[string]any {
	settings := make(map[string]any)
	if disks != nil {
		settings["disks"] = disks
	}

	return map[string]any{"role": map[string]any{"server": settings}}
}

func server() *schema.Field {
	return &schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{
		"role": {Kind: schema.Variant, Fields: map[string]*schema.Field{
			"server": {Kind: schema.Group, Fields: map[string]*schema.Field{
				"disks": {Kind: schema.Group, Fields: map[string]*schema.Field{
					"disks": {Kind: "worked"},
				}},
			}},
		}},
	}}
}

func serverDisksHere() []machine.Disk {
	const terabyte = 1000204886016

	return []machine.Disk{
		{Links: []string{mainLink}, Model: "Fast", Serial: true, Size: terabyte, Type: "nvme"},
		{Links: []string{bulkLink}, Model: "Slow", Size: terabyte, Type: "hdd"},
		{
			Links: []string{"/dev/disk/by-id/ata-Edge_1"}, Model: "Edge", Serial: true,
			Size: 40_000_000_000, Type: "ssd",
		},
		{
			Links: []string{"/dev/disk/by-id/ata-Small_1"}, Model: "Small",
			Size: 39_999_999_999, Type: "ssd",
		},
	}
}

func threeKinds() []machine.Disk {
	disks := serverDisksHere()[:3]
	disks[1].Size, disks[2].Size = 4*disks[0].Size, disks[0].Size

	return disks
}
