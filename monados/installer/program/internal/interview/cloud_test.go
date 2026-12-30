// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx,wrapcheck // Names and fixtures are the specification.
package interview

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/installer/program/internal/layout"
	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
)

const (
	diskField   = "disk"
	firstPlace  = machine.Places + "/pci-0000:00:05.0-scsi-0:0:0:0"
	secondPlace = machine.Places + "/pci-0000:00:06.0"
	leftOut     = `
Left out, as a server takes disks of 40 GB or more:
  Small, 39 GB, SSD or hard disk, /dev/disk/by-path/pci-0000:00:08.0
Left out, as they have no place of their own on the PCI bus:
  Far, 80 GB, SSD or hard disk, /dev/sdz
  Lost, 80 GB, SSD or hard disk, /dev/disk/by-path/ip-192.0.2.7:3260-iscsi-lun-1`
	placeMenu = `
role.cloud.disk
Where it is.
The installation erases it whole. The others are not touched.` + leftOut + "\n"
)

// asking is a field of the role, and what the host file says of it.
type asking struct {
	current any
	name    string
}

func TestCompleteAsksForTheDiskOfACloudServerByItsPlace(t *testing.T) {
	t.Parallel()

	human := &person{answers: map[string]any{cloudDisk: "Second"}}
	placed, askErr := placing(t, human, places(), make(map[string]any))
	if askErr != nil || placed != secondPlace {
		t.Errorf("Complete() = %v, %v, want %s", placed, askErr, secondPlace)
	}
	offered := []string{
		"First, 40 GB, pci-0000:00:05.0-scsi-0:0:0:0",
		"Second, 80 GB, pci-0000:00:06.0, holds partitions",
	}
	if !slices.Equal(human.offered, offered) || human.menu != placeMenu {
		t.Errorf("Complete() asked %q of %q", human.menu, human.offered)
	}
}

func TestCompleteKeepsThePlaceOfTheHostFileWhileADiskIsThere(t *testing.T) {
	t.Parallel()

	human := &person{}
	placed, askErr := placing(t, human, places(), map[string]any{diskField: secondPlace})
	if askErr != nil || placed != secondPlace || human.asked != nil || human.said != nil {
		t.Errorf("Complete() = %v, %v, after %q", placed, askErr, human.said)
	}

	for name, gone := range map[string]string{
		"no disk is there":  machine.Places + "/pci-0000:00:07.0",
		"a small one is it": machine.Places + "/pci-0000:00:08.0",
	} {
		human = &person{answers: map[string]any{cloudDisk: "First"}}
		placed, askErr = placing(t, human, places(), map[string]any{diskField: gone})
		if askErr != nil || placed != firstPlace {
			t.Errorf("%s: Complete() = %v, %v, want %s", name, placed, askErr, firstPlace)
		}
		want := "\nThe host file says " + gone + ", and this machine has no disk of 40 GB or" +
			" more there. Choose again: the host file gets the new place."
		if !slices.Equal(human.said, []string{want}) {
			t.Errorf("%s: Complete() said %q, want %q", name, human.said, want)
		}
	}
}

func TestCompleteStopsWhenNoDiskCanBeOfACloudServer(t *testing.T) {
	t.Parallel()

	facts := places()
	facts.Disks = facts.Disks[2:]
	human := &person{}
	_, askErr := placing(t, human, facts, make(map[string]any))
	if !errors.Is(askErr, errNoDisk) || !strings.HasSuffix(askErr.Error(), leftOut) ||
		human.asked != nil {
		t.Errorf("Complete() = %v after %q", askErr, human.asked)
	}
}

func TestCompleteStopsAtAPersonWhoDoesNotAnswerAboutTheDisk(t *testing.T) {
	t.Parallel()

	_, askErr := placing(t, &person{}, places(), make(map[string]any))
	if !errors.Is(askErr, errAsked) {
		t.Errorf("Complete() = %v, want %v", askErr, errAsked)
	}
	human := &person{answers: map[string]any{cloudDisk: "First"}, mute: errAsked}
	_, askErr = placing(t, human, places(), map[string]any{diskField: "gone"})
	if !errors.Is(askErr, errAsked) || human.asked != nil {
		t.Errorf("Complete() = %v after %q, want %v", askErr, human.asked, errAsked)
	}
}

func TestCompleteLetsIntoACloudServerWhoHasAKey(t *testing.T) {
	t.Parallel()

	keys := map[string]string{"laptop": aliceKey}
	human := &person{answers: map[string]any{cloudUser: "alice"}}
	complete, askErr := inCloud(t, human, &machine.Facts{}, asking{name: userField},
		Person{Name: "alice", Keys: keys}, Person{Name: "bob"})
	if askErr != nil || complete != "alice" ||
		!slices.Equal(human.offered, []string{"alice, laptop " + aliceNumber}) {
		t.Errorf("Complete() = %v, %v of %q, want alice", complete, askErr, human.offered)
	}

	human = &person{}
	complete, askErr = inCloud(
		t,
		human,
		&machine.Facts{},
		asking{name: userField, current: "alice"},
		Person{Name: "alice", Keys: keys},
	)
	if askErr != nil || complete != "alice" || len(human.said) != 1 ||
		!strings.HasPrefix(human.said[0], "\nrole.cloud.user: alice, laptop "+aliceNumber) {
		t.Errorf("Complete() = %v, %v, said %q", complete, askErr, human.said)
	}
}

func TestCompleteSendsBackToTheCommandWhoCannotEnterACloudServer(t *testing.T) {
	t.Parallel()

	for current, want := range map[any]error{nil: errNobody, "bob": errClosed} {
		asked := asking{name: userField, current: current}
		_, askErr := inCloud(t, &person{}, &machine.Facts{}, asked, Person{Name: "bob"})
		if !errors.Is(askErr, want) || !strings.HasSuffix(askErr.Error(), "\n3. "+pcStep) {
			t.Errorf("of %v, Complete() = %v, want %v", current, askErr, want)
		}
	}
}

func inCloud(
	t *testing.T, human *person, facts *machine.Facts, asked asking, people ...Person,
) (any, error) {
	t.Helper()

	others := known()
	others.Real = func(context.Context) ([]Person, error) { return people, nil }
	field := &schema.Field{Kind: schema.Text, Description: "Where it is."}
	if asked.name == diskField {
		field.Pattern = machine.Places + `/pci-0000:00:[0-9]{2}\.0(-scsi-0:0:0:0)?`
	}
	written := make(map[string]any)
	if asked.current != nil {
		written[asked.name] = asked.current
	}
	complete, askErr := New(human, facts, "27.05", nil, others).Complete(
		t.Context(),
		&schema.Field{Kind: schema.Group, Fields: map[string]*schema.Field{
			"role": {Kind: schema.Variant, Fields: map[string]*schema.Field{
				"cloud": {Kind: schema.Group, Fields: map[string]*schema.Field{asked.name: field}},
			}},
		}},
		map[string]any{"role": map[string]any{"cloud": written}},
	)
	if askErr != nil {
		return nil, askErr
	}

	return inside(t, inside(t, complete, "role"), "cloud")[asked.name], nil
}

func places() *machine.Facts {
	disk := func(model string, size uint64, links ...string) machine.Disk {
		return machine.Disk{Details: &machine.Details{}, Model: model, Size: size, Links: links}
	}
	second := disk("Second", 2*layout.Least, machine.Places+"/virtio-pci-0000:00:06.0", secondPlace)
	second.Parted = true

	return &machine.Facts{
		Disks: []machine.Disk{
			disk("First", layout.Least, firstPlace), second,
			disk("Small", layout.Least-1, machine.Places+"/pci-0000:00:08.0"),
			disk("Lost", 2*layout.Least, machine.Places+"/ip-192.0.2.7:3260-iscsi-lun-1"),
		},
		Unnamed: []machine.Disk{disk("Far", 2*layout.Least, "/dev/sdz")},
	}
}

func placing(
	t *testing.T, human *person, facts *machine.Facts, written map[string]any,
) (any, error) {
	t.Helper()

	return inCloud(t, human, facts, asking{name: diskField, current: written[diskField]})
}
