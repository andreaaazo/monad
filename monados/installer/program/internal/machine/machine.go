// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package machine reads what the installer must know of the machine.
//
//nolint:maintidx // Each fact is read by one explicit function.
package machine

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// Links is the folder with the names of a disk that never change.
const Links = "/dev/disk/by-id"

const (
	gibibyte = 1 << 30
	medium   = "/iso"
	nvme     = "nvme"
	private  = 3
)

// Disk is a disk the system can be installed on.
type Disk struct {
	Model string
	Type  string
	Links []string
	Size  uint64
}

// Facts is what the installer knows of the machine.
type Facts struct {
	Disks   []Disk
	Battery bool
}

// Reader runs a program and returns what it prints.
type Reader interface {
	Read(ctx context.Context, input, name string, arguments ...string) ([]byte, error)
}

type device struct {
	Model       *string   `json:"model"`
	Transport   *string   `json:"tran"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Children    []*device `json:"children"`
	Mountpoints []*string `json:"mountpoints"`
	Size        uint64    `json:"size"`
	Rotational  bool      `json:"rota"`
}

// Read reads the machine whose files are under root.
func Read(ctx context.Context, programs Reader, root fs.FS) (*Facts, error) {
	battery, batteryErr := hasBattery(root)
	if batteryErr != nil {
		return nil, fmt.Errorf("look for a battery: %w", batteryErr)
	}

	disks, disksErr := readDisks(ctx, programs, root)
	if disksErr != nil {
		return nil, fmt.Errorf("look for the disks: %w", disksErr)
	}

	return &Facts{Battery: battery, Disks: disks}, nil
}

// Find returns the disk with this name.
func (facts *Facts) Find(link string) (Disk, bool) {
	position := slices.IndexFunc(facts.Disks, func(disk Disk) bool {
		return slices.Contains(disk.Links, link)
	})
	if position < 0 {
		return Disk{}, false
	}

	return facts.Disks[position], true
}

// Link is the name to write in a host file, which is public: one that does not
// tell the serial number, when the disk has it.
func (disk Disk) Link() string {
	return disk.Links[0]
}

// Public says whether the name of the disk tells nothing of it.
func (disk Disk) Public() bool {
	return rank(path.Base(disk.Link())) < private
}

// String describes the disk to the person.
func (disk Disk) String() string {
	return fmt.Sprintf("%s, %d GiB, %s", disk.Model, disk.Size/gibibyte, disk.Type)
}

func hasBattery(root fs.FS) (bool, error) {
	supplies, globErr := fs.Glob(root, "sys/class/power_supply/*/type")
	if globErr != nil {
		return false, fmt.Errorf("list the power supplies: %w", globErr)
	}

	for _, supply := range supplies {
		kind, kindErr := fs.ReadFile(root, supply)
		if kindErr != nil {
			return false, fmt.Errorf("read a power supply: %w", kindErr)
		}

		scope, scopeErr := fs.ReadFile(root, path.Join(path.Dir(supply), "scope"))
		if scopeErr != nil && !errors.Is(scopeErr, fs.ErrNotExist) {
			return false, fmt.Errorf("read the scope of a power supply: %w", scopeErr)
		}

		if strings.TrimSpace(string(kind)) == "Battery" &&
			strings.TrimSpace(string(scope)) != "Device" {
			return true, nil
		}
	}

	return false, nil
}

func isMedium(candidate *device) bool {
	return slices.ContainsFunc(candidate.Mountpoints, func(mountpoint *string) bool {
		return mountpoint != nil && *mountpoint == medium
	}) || slices.ContainsFunc(candidate.Children, isMedium)
}

func isTarget(candidate *device) bool {
	return candidate.Type == "disk" && candidate.Size > 0 && !isMedium(candidate)
}

func kindOf(candidate *device) string {
	switch {
	case candidate.Transport != nil && *candidate.Transport == nvme:
		return nvme
	case candidate.Rotational:
		return "hdd"
	default:
		return "ssd"
	}
}

func rank(name string) int {
	for position, prefix := range []string{"nvme-eui.", "nvme-uuid.", "wwn-"} {
		if strings.HasPrefix(name, prefix) {
			return position
		}
	}

	return private
}

func readDisks(ctx context.Context, programs Reader, root fs.FS) ([]Disk, error) {
	printed, runErr := programs.Read(
		ctx, "", "lsblk", "--json", "--bytes", "--tree",
		"--output", "NAME,TYPE,TRAN,ROTA,SIZE,MODEL,MOUNTPOINTS",
	)
	if runErr != nil {
		return nil, fmt.Errorf("list the disks: %w", runErr)
	}

	var listed struct {
		Devices []*device `json:"blockdevices"`
	}
	if decodeErr := json.Unmarshal(printed, &listed); decodeErr != nil {
		return nil, fmt.Errorf("read the list of the disks: %w", decodeErr)
	}

	links, linksErr := readLinks(root)
	if linksErr != nil {
		return nil, fmt.Errorf("name the disks: %w", linksErr)
	}

	disks := make([]Disk, 0, len(listed.Devices))
	for _, candidate := range listed.Devices {
		names := links[candidate.Name]
		if len(names) == 0 || !isTarget(candidate) {
			continue
		}

		model := "disk without a model"
		if candidate.Model != nil {
			model = strings.TrimSpace(*candidate.Model)
		}

		disks = append(disks, Disk{
			Links: names,
			Model: model,
			Size:  candidate.Size,
			Type:  kindOf(candidate),
		})
	}

	return disks, nil
}

func readLinks(root fs.FS) (map[string][]string, error) {
	names, listErr := fs.ReadDir(root, strings.TrimPrefix(Links, "/"))
	if listErr != nil {
		return nil, fmt.Errorf("list the names of the disks: %w", listErr)
	}

	links := make(map[string][]string)
	for _, entry := range names {
		name := entry.Name()
		if strings.HasPrefix(name, "nvme-nvme.") {
			continue
		}

		target, linkErr := fs.ReadLink(root, path.Join(strings.TrimPrefix(Links, "/"), name))
		if linkErr != nil {
			return nil, fmt.Errorf("read the name of a disk: %w", linkErr)
		}

		kernelName := path.Base(target)
		links[kernelName] = append(links[kernelName], path.Join(Links, name))
	}

	for _, found := range links {
		slices.SortFunc(found, func(left, right string) int {
			return cmp.Or(
				cmp.Compare(rank(path.Base(left)), rank(path.Base(right))),
				cmp.Compare(left, right),
			)
		})
	}

	return links, nil
}
