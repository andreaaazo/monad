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
	"regexp"
	"slices"
	"strings"
)

// Links is the folder with the names of a disk that never change.
const Links = "/dev/disk/by-id"

const (
	devices   = "/dev/"
	gibibyte  = 1 << 30
	medium    = "/iso"
	mmcPrefix = "mmc-"
	nvme      = "nvme"
	wholeDisk = "disk"
)

// Disk is a disk of the machine. Its links are the names that no other disk here has,
// or the one of the kernel, which a restart can change, when it has none.
type Disk struct {
	Model   string
	Type    string
	Links   []string
	Size    uint64
	Monados bool
	Parted  bool
	Serial  bool
}

// Facts is what the installer knows of the machine: the disks it can install on, those
// it cannot because no name is theirs alone, and the partitions that have a label.
type Facts struct {
	Disks      []Disk
	Partitions []Partition
	Unnamed    []Disk
	Battery    bool
}

// Partition is a partition that a system can open by its label.
type Partition struct {
	Label  string
	Disk   Disk
	Number int
}

// Reader runs a program and returns what it prints.
type Reader interface {
	Read(ctx context.Context, input, name string, arguments ...string) ([]byte, error)
}

type device struct {
	Label       *string   `json:"partlabel"`
	Model       *string   `json:"model"`
	Transport   *string   `json:"tran"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Children    []*device `json:"children"`
	Mountpoints []*string `json:"mountpoints"`
	Number      int       `json:"partn"`
	Size        uint64    `json:"size"`
	Rotational  bool      `json:"rota"`
}

type identity struct {
	links  []string
	serial bool
}

// Read reads the machine whose files are under root.
func Read(ctx context.Context, programs Reader, root fs.FS) (*Facts, error) {
	battery, batteryErr := hasBattery(root)
	if batteryErr != nil {
		return nil, fmt.Errorf("look for a battery: %w", batteryErr)
	}

	facts := &Facts{Battery: battery}
	if disksErr := readDisks(ctx, programs, facts); disksErr != nil {
		return nil, fmt.Errorf("look for the disks: %w", disksErr)
	}

	return facts, nil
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

// Contents says what the disk holds already, so that a person knows it from an equal one.
func (disk Disk) Contents() string {
	switch {
	case disk.Monados:
		return ", holds partitions of a monadOS"
	case disk.Parted:
		return ", holds partitions"
	default:
		return ""
	}
}

// Link is the name to write in a host file: one with the serial number of the disk,
// which no equal disk has, when there is one.
func (disk Disk) Link() string {
	return disk.Links[0]
}

// String describes the disk to the person.
func (disk Disk) String() string {
	return fmt.Sprintf("%s, %d GiB, %s", disk.Model, disk.Size/gibibyte, disk.Type)
}

func (facts *Facts) add(candidate *device, identities map[string]identity) {
	links := ownLinks(candidate.Name, identities)
	isNamed := len(links) > 0
	if !isNamed {
		links = []string{devices + candidate.Name}
	}
	disk := Disk{
		Links:  links,
		Model:  "disk without a model",
		Parted: len(candidate.Children) > 0,
		Serial: tellsSerial(links[0], identities[candidate.Name].serial),
		Size:   candidate.Size,
		Type:   kindOf(candidate),
	}
	if candidate.Model != nil {
		disk.Model = strings.TrimSpace(*candidate.Model)
	}

	disk.Monados = slices.ContainsFunc(candidate.Children, isOurs)
	for _, child := range candidate.Children {
		if child.Label != nil {
			facts.Partitions = append(facts.Partitions, Partition{
				Disk: disk, Label: *child.Label, Number: child.Number,
			})
		}
	}

	switch {
	case !isTarget(candidate):
	case isNamed:
		facts.Disks = append(facts.Disks, disk)
	default:
		facts.Unnamed = append(facts.Unnamed, disk)
	}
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

func identify(
	ctx context.Context,
	programs Reader,
	listed []*device,
) (map[string]identity, error) {
	identities := make(map[string]identity, len(listed))
	for _, candidate := range listed {
		if candidate.Type != wholeDisk {
			continue
		}

		printed, runErr := programs.Read(
			ctx, "", "udevadm", "info", "--query=property",
			"--property=DEVLINKS,ID_SERIAL_SHORT", "--name="+devices+candidate.Name,
		)
		if runErr != nil {
			return nil, fmt.Errorf("ask for the names of %s: %w", candidate.Name, runErr)
		}

		var found identity
		for line := range strings.Lines(string(printed)) {
			property, value, _ := strings.Cut(strings.TrimSpace(line), "=")
			switch property {
			case "DEVLINKS":
				found.links = strings.Fields(value)
			case "ID_SERIAL_SHORT":
				found.serial = true
			default:
			}
		}
		identities[candidate.Name] = found
	}

	return identities, nil
}

func isLasting(link string) bool {
	name, isName := strings.CutPrefix(link, Links+"/")

	return isName && !slices.ContainsFunc(
		[]string{"lvm-pv-uuid-", "nvme-eui.", "nvme-nvme.", "nvme-uuid.", "wwn-"},
		func(prefix string) bool { return strings.HasPrefix(name, prefix) },
	)
}

func isMedium(candidate *device) bool {
	return slices.ContainsFunc(candidate.Mountpoints, func(mountpoint *string) bool {
		return mountpoint != nil && *mountpoint == medium
	}) || slices.ContainsFunc(candidate.Children, isMedium)
}

func isOurs(child *device) bool {
	return child.Label != nil &&
		regexp.MustCompile(`^(disk-main-system|disk-bulk-bulk|system-\d+)$`).
			MatchString(*child.Label)
}

func isTarget(candidate *device) bool {
	return candidate.Type == wholeDisk && candidate.Size >= gibibyte && !isMedium(candidate)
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

func ownLinks(disk string, identities map[string]identity) []string {
	own := slices.DeleteFunc(slices.Clone(identities[disk].links), func(link string) bool {
		if !isLasting(link) {
			return true
		}
		for other, claimed := range identities {
			if other != disk && slices.Contains(claimed.links, link) {
				return true
			}
		}

		return false
	})
	slices.SortFunc(own, func(left, right string) int {
		return cmp.Or(
			cmp.Compare(rank(left), rank(right)),
			cmp.Compare(len(right), len(left)),
		)
	})

	return own
}

func rank(link string) int {
	prefixes := serialPrefixes()
	position := slices.IndexFunc(prefixes, func(prefix string) bool {
		return strings.HasPrefix(path.Base(link), prefix)
	})
	if position < 0 {
		return len(prefixes)
	}

	return position
}

func readDisks(ctx context.Context, programs Reader, facts *Facts) error {
	printed, runErr := programs.Read(
		ctx, "", "lsblk", "--json", "--bytes", "--tree",
		"--output", "NAME,TYPE,TRAN,ROTA,SIZE,MODEL,MOUNTPOINTS,PARTN,PARTLABEL",
	)
	if runErr != nil {
		return fmt.Errorf("list the disks: %w", runErr)
	}

	var listed struct {
		Devices []*device `json:"blockdevices"`
	}
	if decodeErr := json.Unmarshal(printed, &listed); decodeErr != nil {
		return fmt.Errorf("read the list of the disks: %w", decodeErr)
	}

	identities, identifyErr := identify(ctx, programs, listed.Devices)
	if identifyErr != nil {
		return fmt.Errorf("name the disks: %w", identifyErr)
	}

	for _, candidate := range listed.Devices {
		facts.add(candidate, identities)
	}

	return nil
}

func serialPrefixes() []string { return []string{"ata-", "nvme-"} }

func tellsSerial(link string, hasSerial bool) bool {
	return strings.HasPrefix(path.Base(link), mmcPrefix) ||
		hasSerial && rank(link) < len(serialPrefixes())
}
