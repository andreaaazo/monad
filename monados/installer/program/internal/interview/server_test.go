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
The host file gets the name of the disk, which holds its serial number:` +
		` never make that file public.` + leftOutWords + `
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
	here := serverDisksHere()
	smallFirst := append(slices.Clone(here[3:]), here[:3]...)
	written, encodeErr := json.Marshal(askServer(t, human, smallFirst, nil))
	if encodeErr != nil {
		t.Fatal(encodeErr)
	}
	stick := strings.Split(string(written), `"stick":"`)[1][:36]
	want := `{"partner":{"device":"/dev/disk/by-id/scsi-2","size":884172},"fastStack":"md",` +
		`"stick":"` + stick + `","disks":[` +
		`{"device":"/dev/disk/by-id/nvme-Fast_SERIAL_1","set":"fast","type":"nvme"},` +
		`{"device":"/dev/disk/by-id/scsi-2","set":"none","type":"hdd"}],` +
		`"systemSize":65536}`
	if string(written) != want {
		t.Errorf("Complete() wrote %s, want %s", written, want)
	}

	offered := []string{
		"Fast, 1.0 TB, NVMe SSD, nvme-Fast_SERIAL_1\n" +
			"     holds now: ntfs \"Windows\", vfat \"EFI\"",
		"Slow, 1.0 TB, hard disk, scsi-2 (without the serial number of the disk itself:" +
			" another one in its place can have this name)\n     holds now: locked files",
		"Edge, 40 GB, SSD, ata-Edge_1\n     holds now: partitions of an unknown kind",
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
		if !isLayout || plan.Partner.Device != partner {
			t.Errorf("%s: Complete() = %+v, want the copy on %s", way, plan, partner)
		}
		choices := layout.Choices(layout.Ways(threeKinds()))
		if human.menu != waysMenu || !slices.Equal(human.offered, choices) {
			t.Errorf("%s: Complete() asked %q of %q", way, human.menu, human.offered)
		}
	}
}

func TestCompleteAsksWhichDisksOfAServerSpin(t *testing.T) {
	t.Parallel()

	disks := threeKinds()
	disks[1].Type, disks[2].Type = "", ""
	human := &person{answers: map[string]any{
		serverDisks: []any{[]int{0, 1, 2}, "hard disk", "SSD", "Fast"}, "Disk": true,
	}}
	plan, isLayout := askServer(t, human, disks, nil).(*layout.Layout)
	if !isLayout {
		t.Fatalf("Complete() gave no layout, after %q", human.asked)
	}
	found := make([]string, 0, len(plan.Disks))
	for _, held := range plan.Disks {
		found = append(found, held.Type)
	}
	if !slices.Equal(found, []string{"nvme", "hdd", "ssd"}) {
		t.Errorf("Complete() wrote the kinds %q", found)
	}
}

func TestCompleteKeepsTheDisksOfAServer(t *testing.T) {
	t.Parallel()

	const twin = "/dev/disk/by-id/nvme-Fast_2"
	disks := serverDisksHere()
	disks[2].Type, disks[2].Claim = "", "hdd"
	second := disks[0]
	second.Links = []string{twin}
	disks = append(disks, second)
	for name, current := range map[string]any{
		"two of one model":      written(24576, "nvme", mainLink, twin),
		"one of the disks":      written(24576, "nvme", mainLink),
		"one of an unsure kind": written(24576, "ssd", "/dev/disk/by-id/ata-Edge_1"),
	} {
		human := &person{}
		if kept := askServer(t, human, disks, current); !reflect.DeepEqual(kept, current) {
			t.Errorf("%s: Complete() = %v, want %v", name, kept, current)
		}
		if human.said != nil {
			t.Errorf("%s: Complete() said %q", name, human.said)
		}
	}
}

func TestCompleteAsksAgainForTheDisksThatDoNotHold(t *testing.T) {
	t.Parallel()

	here := serverDisksHere()
	here[1].Links = []string{bulkLink, otherLink}
	const gone = "/dev/disk/by-id/ata-Gone"
	for told, current := range map[string]any{
		"\nThe host file names no disk of the server.": map[string]any{"fastStack": "md"},
		"\nNo disk of this machine has the name " + gone + " for itself alone.\nIf it is only" +
			" unplugged, press Ctrl+C, turn this machine off and plug it in.": written(
			24576, "nvme", mainLink, gone,
		),
		"\nThe host file says that " + here[0].String() +
			" is of the kind: hard disk.": written(24576, "hdd", mainLink),
		"\nThe host file names " + here[0].String() +
			" twice.": written(24576, "nvme", mainLink, mainLink),
		"\nThe host file names " + here[1].String() +
			" twice.": written(24576, "hdd", bulkLink, otherLink),
		"\n" + here[0].String() + " has no room for its part of the host file:" +
			" 1.1 TB are missing.": written(2_000_000, "nvme", mainLink),
	} {
		human := &person{answers: map[string]any{serverDisks: []int{0}, "Disk": true}}
		plan, isLayout := askServer(t, human, here, current).(*layout.Layout)
		if !isLayout || plan.Disks[0].Device != mainLink || plan.SystemSize != 65536 {
			t.Errorf("Complete() kept %v, want a new layout", current)
		}
		if want := []string{told + chooseAgain}; !slices.Equal(human.said, want) {
			t.Errorf("Complete() said %q, want %q", human.said, want)
		}
	}
}

func TestCompleteStopsWhenItCannotSayWhatDoesNotHold(t *testing.T) {
	t.Parallel()

	human := &person{mute: errMute}
	_, askErr := New(human, ready(serverDisksHere()), "27.05", nil, Others{}).
		Complete(t.Context(), server(), hosted(written(24576, "hdd", mainLink)))
	if !errors.Is(askErr, errMute) || human.asked != nil {
		t.Errorf("Complete() = %v after %q, want %v", askErr, human.asked, errMute)
	}
}

func TestCompleteStopsAtDisksItCannotRead(t *testing.T) {
	t.Parallel()

	const unread = "cannot unmarshal string into Go struct field Layout."
	for field, trial := range map[string]struct {
		value any
		fault string
	}{
		"systemSize":  {value: "much", fault: unread + "systemSize of type uint64"},
		"partner":     {value: bulkLink, fault: unread + "partner of type layout.Partner"},
		"partnerSize": {value: 884172, fault: `unknown field "partnerSize"`},
		"alone":       {value: false, fault: `unknown field "alone"`},
	} {
		human, current := &person{}, written(24576, "nvme", mainLink)
		current[field] = trial.value
		_, askErr := New(human, ready(serverDisksHere()), "27.05", nil, Others{}).
			Complete(t.Context(), server(), hosted(current))
		want := "role: disks: read the disks: json: " + trial.fault +
			": delete role.server.disks from the host file, and the installer works them out again"
		if askErr == nil || askErr.Error() != want {
			t.Errorf("%s: Complete() = %v, want %s", field, askErr, want)
		}
		if human.asked != nil {
			t.Errorf("%s: Complete() asked %q", field, human.asked)
		}
	}
}

func TestCompleteNamesAtOnceAllThatAServerLacks(t *testing.T) {
	t.Parallel()

	const (
		stopped   = "role: this machine cannot be a server yet. It needs:"
		processor = "\n- an Intel or AMD processor with 2 threads or more: this one is "
	)
	here := serverDisksHere()
	for want, change := range map[string]func(facts *machine.Facts){
		processor + `VIA Nano, with 1
- 4 GB of memory or more: Linux finds 2.7 GB, without what the graphics keep
- a disk of 40 GB or more: there is none` + leftOutWords + `
Disks not seen: this USB stick has no driver for PCI card 1000:0097, 8086:9a0b
- a network card for a cable: this USB stick has no driver for PCI card 8086:15f3`: func(
			facts *machine.Facts,
		) {
			facts.Processor = machine.Processor{Maker: "CentaurHauls", Name: "VIA Nano", Threads: 1}
			facts.Memory, facts.Wired, facts.Disks = 5<<29, nil, here[3:]
			facts.DiskCards = []string{"1000:0097", "8086:9a0b"}
			facts.WiredCards = []string{"8086:15f3"}
		},
		processor + "VIA Nano, with 8": func(facts *machine.Facts) {
			facts.Processor = machine.Processor{Maker: "CentaurHauls", Name: "VIA Nano", Threads: 8}
		},
		processor + "Intel N, with 1": func(facts *machine.Facts) {
			facts.Processor = machine.Processor{Maker: "GenuineIntel", Name: "Intel N", Threads: 1}
		},
		"\n- a network card for a cable: there is none": func(facts *machine.Facts) {
			facts.Wired = nil
		},
	} {
		for _, current := range []any{nil, map[string]any{"fastStack": "md"}} {
			facts := ready(here)
			change(facts)
			_, askErr := New(&person{}, facts, "27.05", nil, Others{}).
				Complete(t.Context(), server(), hosted(current))
			if !errors.Is(askErr, errLacks) || askErr.Error() != stopped+want {
				t.Errorf("Complete() = %v, want %s%s", askErr, stopped, want)
			}
		}
	}
}

func TestCompleteStopsAtWhatAServerLacksBeforeItAsksWhoEnters(t *testing.T) {
	t.Parallel()

	for name, trial := range map[string]struct {
		current map[string]any
		asked   []string
	}{
		"a new host":                 {asked: []string{"role"}},
		"a host that names its role": {current: named(serverRole)},
	} {
		human := &person{answers: map[string]any{"role": serverRole}}
		facts := ready(serverDisksHere())
		facts.Wired = nil
		_, askErr := New(human, facts, "27.05", nil, known("bob")).
			Complete(t.Context(), everyRole(), trial.current)
		if !errors.Is(askErr, errLacks) || !slices.Equal(human.asked, trial.asked) {
			t.Errorf("%s: Complete() = %v after %q, want %v", name, askErr, human.asked, errLacks)
		}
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
		asked int
	}{
		"none is chosen": {
			disks: here, human: &person{}, want: errAsked, asked: 1,
			told: "role: disks: nothing should be asked",
		},
		"no kind is given": {
			disks: []machine.Disk{{
				Details: &machine.Details{}, Links: []string{bulkLink}, Size: here[0].Size,
			}},
			want: errAsked, asked: 2,
			human: &person{answers: map[string]any{serverDisks: []any{[]int{0}, 0}}},
			told:  "role: disks: nothing should be asked",
		},
		"no way is chosen": {
			disks: threeKinds(), want: errAsked, asked: 2,
			human: &person{answers: map[string]any{serverDisks: []any{[]int{0, 1, 2}, 0}}},
			told:  "role: disks: nothing should be asked",
		},
		"the owner does not answer": {
			disks: here, human: &person{answers: map[string]any{serverDisks: []int{0}}},
			want: errAsked, told: "role: disks: nothing should be asked", asked: 2,
		},
	} {
		_, askErr := New(trial.human, ready(trial.disks), "27.05", nil, Others{}).
			Complete(t.Context(), server(), hosted(nil))
		if !errors.Is(askErr, trial.want) || !strings.HasPrefix(askErr.Error(), trial.told) {
			t.Errorf("%s: Complete() = %v, want %s", name, askErr, trial.told)
		}
		if len(trial.human.asked) != trial.asked {
			t.Errorf("%s: Complete() went on, and asked %q", name, trial.human.asked)
		}
	}
}

func askServer(t *testing.T, human *person, disks []machine.Disk, current any) any {
	t.Helper()

	facts := ready(disks)
	facts.Unnamed = []machine.Disk{{Links: []string{"/dev/sda"}, Model: "Twin", Type: "ssd"}}
	complete, askErr := New(human, facts, "27.05", nil, Others{}).
		Complete(t.Context(), server(), hosted(current))
	if askErr != nil {
		t.Fatal(askErr)
	}

	return inside(t, inside(t, complete, "role"), "server")["disks"]
}

func ready(disks []machine.Disk) *machine.Facts {
	return &machine.Facts{
		Disks: disks, Memory: 5<<29 + 1, Wired: []string{"eno1"},
		Processor: machine.Processor{Maker: "AuthenticAMD", Name: "AMD Ryzen", Threads: 2},
	}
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

func written(systemSize int, kind string, devices ...string) map[string]any {
	disks := make([]any, 0, len(devices))
	for _, device := range devices {
		disks = append(disks, map[string]any{"device": device, "set": "fast", "type": kind})
	}

	return map[string]any{
		"disks": disks, "fastStack": "md", "partner": nil, "systemSize": systemSize,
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
		{
			Details: &machine.Details{Holds: []string{`ntfs "Windows"`, `vfat "EFI"`}},
			Links:   []string{mainLink}, Model: "Fast", Serial: true, Size: terabyte, Type: "nvme",
		},
		{
			Details: &machine.Details{Holds: []string{"locked files"}},
			Links:   []string{bulkLink}, Model: "Slow", Size: terabyte, Type: "hdd",
		},
		{
			Details: &machine.Details{}, Parted: true,
			Links: []string{"/dev/disk/by-id/ata-Edge_1"}, Model: "Edge", Serial: true,
			Size: 40_000_000_000, Type: "ssd",
		},
		{
			Details: &machine.Details{},
			Links:   []string{"/dev/disk/by-id/ata-Small_1"}, Model: "Small",
			Size: 39_999_999_999, Type: "ssd",
		},
	}
}

func threeKinds() []machine.Disk {
	disks := serverDisksHere()[:3]
	disks[1].Size, disks[2].Size = 4*disks[0].Size, disks[0].Size

	return disks
}
