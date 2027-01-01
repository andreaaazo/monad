// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // What a disk holds is read by one explicit function each.
package machine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
)

const (
	dynamicDisk    = "dynamic disk of Windows"
	lockedFiles    = "locked files"
	partOfBcache   = "bcache"
	partOfBcachefs = "bcachefs"
	partOfBtrfs    = "btrfs"
	partOfPool     = "zfs_member"
	partOfRAID     = "linux_raid_member"
	partOfStratis  = "stratis"
	partOfVMFS     = "VMFS_volume_member"
	storageSpaces  = "Storage Spaces of Windows"
	titleFormat    = " %q"
	volumeOfLVM    = "LVM2_member"
)

// Member is a part of a set of disks, as a RAID: its device, its format, its set, which the other
// parts name too, and the name that a person gave the set.
type Member struct {
	Device string
	Format string
	Set    string
	Title  string
}

type volumes struct {
	Reports []volumeReport `json:"report"`
}

type volumeReport struct {
	Volumes []volume `json:"pv"`
}

type volume struct {
	Copy    string `json:"pv_duplicate"` //nolint:tagliatelle // LVM names it so.
	Count   string `json:"pv_count"`     //nolint:tagliatelle // LVM names it so.
	Disk    string `json:"pv_device_id"` //nolint:tagliatelle // LVM names it so.
	Group   string `json:"vg_uuid"`      //nolint:tagliatelle // LVM names it so.
	InUse   string `json:"pv_in_use"`    //nolint:tagliatelle // LVM names it so.
	Missing string `json:"pv_missing"`   //nolint:tagliatelle // LVM names it so.
	Name    string `json:"pv_name"`      //nolint:tagliatelle // LVM names it so.
	Part    string `json:"pv_uuid"`      //nolint:tagliatelle // LVM names it so.
	Title   string `json:"vg_name"`      //nolint:tagliatelle // LVM names it so.
}

var errNoGroup = errors.New("pvs says nothing of")

func groupsOf(
	ctx context.Context, programs Reader, listed []*device,
) (map[string]volume, error) {
	groups := make(map[string]volume)
	if !slices.ContainsFunc(listed, hasVolume) {
		return groups, nil
	}

	told, askErr := askPVS(ctx, programs, "pv_name,pv_uuid,vg_uuid,vg_name,pv_in_use")
	if askErr != nil {
		return nil, askErr
	}

	for position := range told {
		listed := told[position]
		if listed.Part == "" {
			continue
		}
		if listed.Group == "" {
			listed.Title = ""
		}
		groups[path.Base(listed.Name)] = listed
	}

	return groups, nil
}

// askPVS asks for every device, as LVM tells a whole copy of a volume in no other way, and for the
// volumes of a virtual machine too, by the names that lsblk gives them.
func askPVS(
	ctx context.Context, programs Reader, asked ...string,
) ([]volume, error) {
	printed, runErr := programs.Read(ctx, "", "pvs", append([]string{
		"--all", "--config", `devices{scan_lvs=1 preferred_names=["^/dev/mapper/"]}`,
		"--reportformat", "json", "--options",
	}, asked...)...)
	if runErr != nil {
		return nil, fmt.Errorf("ask pvs: %w", runErr)
	}
	var told volumes
	if decodeErr := json.Unmarshal(printed, &told); decodeErr != nil {
		return nil, fmt.Errorf("read the answer of pvs: %w", decodeErr)
	}

	var listed []volume
	for _, report := range told.Reports {
		listed = append(listed, report.Volumes...)
	}

	return listed, nil
}

func hasVolume(candidate *device) bool {
	return textOf(candidate.Format) == volumeOfLVM ||
		slices.ContainsFunc(candidate.Children, hasVolume)
}

// formatOf tells the disks that Windows joins by the type of their partitions, as nothing else here
// knows them. With a table of BIOS, Linux takes the partitions of a dynamic disk from the database
// of
// Windows, and no type is theirs.
func formatOf(candidate *device) string {
	kind := textOf(candidate.Kind)
	switch {
	case kind == "e75caf8f-f680-4cee-afa3-b001e56efc2d":
		return storageSpaces
	case slices.Contains([]string{
		"0x42", "5808c8aa-7e8f-42e0-85d2-e1e90434cfb3", "af9b60a0-1431-4f62-bc68-3311714a69ad",
	}, kind), kind == "" && candidate.Type == "part" && textOf(candidate.Table) == "dos":
		return dynamicDisk
	default:
		return textOf(candidate.Format)
	}
}

func heldBy(candidate *device) []string {
	var held []string
	format := formatOf(candidate)
	if format == "crypto_LUKS" || format == "DM_integrity" {
		format = lockedFiles
	}
	if format != "" {
		if title := textOf(candidate.Title); title != "" {
			format += fmt.Sprintf(titleFormat, title)
		}
		held = append(held, format)
	}
	for _, child := range candidate.Children {
		held = append(held, heldBy(child)...)
	}

	return held
}

// builtOn tells every device that Linux shows on this one. One that it shows on two disks holds
// the files of both, whatever joined them.
func builtOn(candidate *device) []string {
	var built []string
	for _, child := range candidate.Children {
		built = append(append(built, child.Path), builtOn(child)...)
	}

	return built
}

// kindOfSet is the name that a person knows of a format that spreads its files over disks, and
// empty for any other format.
func kindOfSet(format string) string {
	switch format {
	case dynamicDisk, partOfBcache, partOfBcachefs, partOfBtrfs, partOfStratis, storageSpaces:
		return format
	case partOfPool:
		return "ZFS"
	case partOfVMFS:
		return "VMFS"
	case volumeOfLVM:
		return "LVM"
	default:
	}
	if strings.HasSuffix(format, "_raid_member") {
		return "RAID"
	}

	return ""
}

// numberOf is what every part of a set says of it, and no other set does. bcache, Stratis and
// Windows say none here: each of their disks may be of one set with any other of its kind.
func numberOf(candidate *device) string {
	switch formatOf(candidate) {
	case dynamicDisk, partOfBcache, partOfStratis, storageSpaces:
		return ""
	default:
		return textOf(candidate.Set)
	}
}

func membersOf(candidate *device, groups map[string]volume) ([]Member, error) {
	var members []Member
	format, set, title := formatOf(candidate), numberOf(candidate), textOf(candidate.Title)
	isMember := kindOfSet(format) != ""
	if format == volumeOfLVM {
		listed, isKnown := groups[candidate.Name]
		if !isKnown {
			return nil, fmt.Errorf("%w %s", errNoGroup, candidate.Name)
		}
		isMember = listed.Group != "" || listed.InUse != ""
		set, title = listed.Group, listed.Title
	}
	if isMember {
		members = append(members, Member{
			Device: candidate.Path, Format: format, Set: format + " " + set, Title: title,
		})
	}
	for _, child := range candidate.Children {
		below, childErr := membersOf(child, groups)
		if childErr != nil {
			return nil, fmt.Errorf("in %s: %w", candidate.Name, childErr)
		}
		members = append(members, below...)
	}

	return members, nil
}

func textOf(written *string) string {
	if written == nil {
		return ""
	}

	return *written
}
