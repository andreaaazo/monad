// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package main asks on a terminal what the installer of an ISO asks of a new host
// and of its new person, then prints the answers. It offers the real people that the
// ISO carries, and those it is given. Only a test runs it: it is not in the ISO.
//
//nolint:maintidx // Each step stays explicit.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"github.com/andreaaazo/monad/monados/installer/program/internal/installation"
	"github.com/andreaaazo/monad/monados/installer/program/internal/interview"
	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
	"github.com/andreaaazo/monad/monados/installer/program/internal/terminal"
)

const (
	aliceKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHBsYWNlaG9sZGVyOiBub2JvZHkgaGFzIHRoaXMga2V5"

	marks = `{ folder }: builtins.mapAttrs
  (name: _: (import "${folder}/${name}/person.nix").placeholder or false)
  (if builtins.pathExists folder then builtins.readDir folder else { })`

	hdd = "hdd"

	fastSize = 1_000_204_886_016
	nearSize = 960_197_124_096
	wideSize = 8_001_563_222_016
	memory   = 4 << 30
	threads  = 2
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: questions IMAGE [PERSON...], the installer.json of an ISO")
	}
	if askErr := ask(context.Background(), os.Args[1], os.Args[2:]); askErr != nil {
		log.Fatal(askErr)
	}
}

func ask(ctx context.Context, path string, more []string) error {
	content, readErr := os.ReadFile(path) //nolint:gosec // The path is the one the test gives.
	if readErr != nil {
		return fmt.Errorf("read the image: %w", readErr)
	}
	image, decodeErr := installation.Decode(content)
	if decodeErr != nil {
		return fmt.Errorf("decode the image: %w", decodeErr)
	}
	others, listErr := inFolder(ctx, filepath.Join(image.Data, "people"), more)
	if listErr != nil {
		return fmt.Errorf("list the people: %w", listErr)
	}

	others.Chosen = image.Choices

	person := terminal.New(os.Stdin, os.Stdout, nil)
	asked := interview.New(person, facts(), image.Release, image.Folders, others)
	answers := make(map[string]any)
	for _, fields := range []*schema.Field{image.Schema, image.Person} {
		answered, askErr := asked.Complete(ctx, fields, nil)
		if askErr != nil {
			return fmt.Errorf("ask: %w", askErr)
		}
		maps.Copy(answers, answered)
		if role, isGroup := answered["role"].(map[string]any); isGroup && role["server"] != nil {
			break
		}
	}

	printed, encodeErr := json.Marshal(answers)
	if encodeErr != nil {
		return fmt.Errorf("encode the answers: %w", encodeErr)
	}
	log.Print("answers: ", string(printed))

	return nil
}

func inFolder(
	ctx context.Context, folder string, more []string,
) (interview.Others, error) {
	offered := make([]interview.Person, 0, len(more))
	others := interview.Others{
		Real: func(context.Context) ([]interview.Person, error) { return offered, nil },
	}
	//nolint:gosec // The image names the folder.
	reading := exec.CommandContext(
		ctx, "nix-instantiate", "--eval", "--strict", "--json", "--expr", marks,
		"--argstr", "folder", folder,
	)
	reading.Stderr = os.Stderr
	printed, readErr := reading.Output()
	if readErr != nil {
		return others, fmt.Errorf("read the folder: %w", readErr)
	}
	var invented map[string]bool
	if decodeErr := json.Unmarshal(printed, &invented); decodeErr != nil {
		return others, fmt.Errorf("decode the marks: %w", decodeErr)
	}
	for _, name := range slices.Sorted(maps.Keys(invented)) {
		others.People = append(others.People, name)
		if !invented[name] {
			offered = append(offered, interview.Person{Name: name})
		}
	}
	for _, name := range more {
		offered = append(offered, interview.Person{
			Keys: map[string]string{"laptop": aliceKey},
			Name: name,
		})
	}

	return others, nil
}

func facts() *machine.Facts {
	return &machine.Facts{
		Disks: []machine.Disk{
			{
				Details: &machine.Details{Holds: []string{`ext4 "PHOTOS"`}},
				Links:   []string{machine.Links + "/ata-QEMU_HARDDISK_QM00001"},
				Model:   "QEMU HARDDISK",
				Serial:  true,
				Size:    wideSize,
				Type:    hdd,
			},
			{
				Details: &machine.Details{},
				Links:   []string{machine.Links + "/nvme-QEMU_NVMe_Ctrl_main"},
				Model:   "QEMU NVMe Ctrl",
				Serial:  true,
				Size:    fastSize,
				Type:    "nvme",
			},
			{
				Details: &machine.Details{Holds: []string{"locked files"}},
				Links:   []string{machine.Links + "/usb-QEMU_HARDDISK_1-0:0"},
				Claim:   hdd,
				Model:   "QEMU USB",
				Serial:  true,
				Size:    nearSize,
			},
		},
		Memory:    memory,
		Processor: machine.Processor{Maker: "GenuineIntel", Name: "Intel", Threads: threads},
		Wired:     []string{"eth0: MAC 52:54:00:12:34:56"},
	}
}
