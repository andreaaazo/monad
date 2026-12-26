// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package main asks on a terminal what the installer of an ISO asks of a new host
// and of its new person, then prints the answers. Only a test runs it: it is not
// in the ISO.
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
	"path/filepath"

	"github.com/andreaaazo/monad/monados/installer/program/internal/installation"
	"github.com/andreaaazo/monad/monados/installer/program/internal/interview"
	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
	"github.com/andreaaazo/monad/monados/installer/program/internal/terminal"
)

const (
	aliceKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHBsYWNlaG9sZGVyOiBub2JvZHkgaGFzIHRoaXMga2V5"

	hdd = "hdd"

	fastSize = 1_000_204_886_016
	nearSize = 960_197_124_096
	wideSize = 8_001_563_222_016
	memory   = 4 << 30
	threads  = 2
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: questions IMAGE, the installer.json of an ISO")
	}
	if askErr := ask(context.Background(), os.Args[1]); askErr != nil {
		log.Fatal(askErr)
	}
}

func ask(ctx context.Context, path string) error {
	content, readErr := os.ReadFile(path) //nolint:gosec // The path is the one the test gives.
	if readErr != nil {
		return fmt.Errorf("read the image: %w", readErr)
	}
	image, decodeErr := installation.Decode(content)
	if decodeErr != nil {
		return fmt.Errorf("decode the image: %w", decodeErr)
	}
	others, listErr := inRepository(image.Repository)
	if listErr != nil {
		return fmt.Errorf("list the people: %w", listErr)
	}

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

func inRepository(repository string) (interview.Others, error) {
	others := interview.Others{
		Hosts: func(context.Context, string) ([]interview.Host, error) { return nil, nil },
		Real:  func(context.Context) ([]interview.Person, error) { return entrants(), nil },
	}
	people, listErr := os.ReadDir(filepath.Join(repository, "monados", "people"))
	if listErr != nil {
		return others, fmt.Errorf("read the repository: %w", listErr)
	}
	for _, person := range people {
		others.People = append(others.People, person.Name())
	}

	return others, nil
}

func entrants() []interview.Person {
	return []interview.Person{{Name: "alice", Keys: map[string]string{"laptop": aliceKey}}}
}

func facts() *machine.Facts {
	return &machine.Facts{
		Disks: []machine.Disk{
			{
				Links:  []string{machine.Links + "/ata-QEMU_HARDDISK_QM00001"},
				Model:  "QEMU HARDDISK",
				Serial: true,
				Size:   wideSize,
				Type:   hdd,
			},
			{
				Links:  []string{machine.Links + "/nvme-QEMU_NVMe_Ctrl_main"},
				Model:  "QEMU NVMe Ctrl",
				Serial: true,
				Size:   fastSize,
				Type:   "nvme",
			},
			{
				Links:  []string{machine.Links + "/usb-QEMU_HARDDISK_1-0:0"},
				Claim:  hdd,
				Model:  "QEMU USB",
				Serial: true,
				Size:   nearSize,
			},
		},
		Memory:    memory,
		Processor: machine.Processor{Maker: "GenuineIntel", Name: "Intel", Threads: threads},
		Wired:     []string{"eth0: MAC 52:54:00:12:34:56"},
	}
}
