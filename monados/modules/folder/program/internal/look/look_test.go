// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package look_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/history"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/judge"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/look"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/notice"
	"github.com/andreaaazo/monad/monados/modules/folder/program/internal/trial"
)

const (
	bed    = "hosts/bed/host.nix"
	desk   = "hosts/desk/host.nix"
	person = "people/alice/person.nix"
)

// machines stands for Nix: the system of a machine is what its files and its people hold,
// and a file that holds BROKEN evaluates for none.
type machines struct {
	device *trial.Device
	kept   string
	asked  int
}

func (stand *machines) Keeps() (string, error) { return stand.kept, nil }

func (stand *machines) Makes(_ context.Context, folder string) (map[string]string, error) {
	stand.asked++
	made := make(map[string]string)

	hosts, err := os.ReadDir(filepath.Join(folder, "hosts"))
	if err != nil {
		return nil, err
	}
	for _, host := range hosts {
		var all strings.Builder
		for _, file := range []string{"hosts/" + host.Name() + "/host.nix", person, "flake.lock"} {
			content, _ := os.ReadFile(filepath.Join(folder, file))
			all.Write(content)
		}
		if strings.Contains(all.String(), "BROKEN") {
			return nil, judge.ErrMachine
		}
		made[host.Name()] = all.String()
	}

	return made, nil
}

// switches is nh os switch: the machine keeps what the folder makes now.
func (stand *machines) switches(t *testing.T) {
	t.Helper()

	made, err := stand.Makes(t.Context(), stand.device.Folder)
	if err != nil {
		t.Fatal(err)
	}
	stand.kept = made["desk"]
}

func begin(t *testing.T) (*trial.Device, *machines, func() []notice.Notice) {
	t.Helper()

	device := trial.New(t)
	device.Write(".gitignore", "*\n")
	device.Write("flake.lock", "{ }\n")
	device.Write("flake.nix", "{ }\n")
	device.Write(bed, "bed 1\n")
	device.Write(desk, "desk 1\n")
	device.Write(person, "alice 1\n")
	stand := &machines{device: device}
	stand.switches(t)

	kept, err := history.Open(t.Context(), &history.Settings{
		Agent: device.Agent, Folder: device.Folder, Git: "git", Key: device.Key,
		Keygen: "ssh-keygen", Name: "desk", Place: filepath.Join(device.State, "history"),
	})
	if err != nil {
		t.Fatal(err)
	}
	one := &look.Look{
		Folder: device.Folder, History: kept, Host: "desk", Judge: stand, Key: device.Key,
		State: device.State,
	}
	again := func() []notice.Notice {
		t.Helper()

		if err := one.Once(t.Context()); err != nil {
			t.Fatal(err)
		}
		said, err := notice.Read(filepath.Join(device.State, "notices.json"))
		if err != nil {
			t.Fatal(err)
		}

		return said
	}
	again()
	again()

	return device, stand, again
}

func shared(device *trial.Device, file string) string {
	return device.Git("show", "refs/monad/folder:"+file)
}

func TestAChangeForThisMachineLeavesOnceItKeepsIt(t *testing.T) {
	t.Parallel()

	device, stand, again := begin(t)
	device.Write(person, "alice 2\n")
	again()
	said := again()
	if len(said) != 1 || said[0].Kind != notice.Waits || shared(device, person) != "alice 1" {
		t.Fatalf("it left before the switch: %v", said)
	}
	stand.switches(t)
	if said = again(); len(said) != 0 || shared(device, person) != "alice 2" {
		t.Fatalf("it did not leave after the switch: %v", said)
	}
	if subject := device.Git("log", "-1", "--format=%an: %s"); subject != "desk: "+person {
		t.Fatalf("the subject is %q", subject)
	}
	if state := device.Git("status", "--porcelain"); state != "" {
		t.Fatalf("Git finds something left: %s", state)
	}
}

func TestAChangeForAnotherMachineLeavesAfterTwoLooks(t *testing.T) {
	t.Parallel()

	device, _, again := begin(t)
	device.Write(bed, "bed 2\n")
	again()
	if shared(device, bed) != "bed 1" {
		t.Fatal("it left while it may still be written")
	}
	if said := again(); len(said) != 0 || shared(device, bed) != "bed 2" {
		t.Fatalf("it did not leave: %v", said)
	}
}
