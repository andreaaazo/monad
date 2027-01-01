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
	typeOfDynamic  = "0x42"
	volumeOfLVM    = "LVM2_member"
)

// Member is a part of a set of disks, as a RAID: its device, its format, its own number, its set,
// which the other parts name too, and the name that a person gave the set.
type Member struct {
	Device string
	Format string
	Part   string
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
	Count   string `json:"pv_count"`     //nolint:tagliatelle // LVM names it so.
	Disk    string `json:"pv_device_id"` //nolint:tagliatelle // LVM names it so.
	Group   string `json:"vg_uuid"`      //nolint:tagliatelle // LVM names it so.
	InUse   string `json:"pv_in_use"`    //nolint:tagliatelle // LVM names it so.
	Missing string `json:"pv_missing"`   //nolint:tagliatelle // LVM names it so.
	Part    string `json:"pv_uuid"`      //nolint:tagliatelle // LVM names it so.
	Title   string `json:"vg_name"`      //nolint:tagliatelle // LVM names it so.
}

var errNoGroup = errors.New("pvs says nothing of")

// groupsOf finds the group of each volume by the number of the volume: LVM names one of two whole
// copies alone, and both have it.
func groupsOf(
	ctx context.Context, programs Reader, listed []*device,
) (map[string]volume, error) {
	groups := make(map[string]volume)
	if !slices.ContainsFunc(listed, hasVolume) {
		return groups, nil
	}

	told, askErr := askPVS(ctx, programs, "pv_uuid,vg_uuid,vg_name,pv_in_use")
	if askErr != nil {
		return nil, askErr
	}

	for position := range told {
		listed := told[position]
		if listed.Group == "" {
			listed.Title = ""
		}
		groups[listed.Part] = listed
	}

	return groups, nil
}

// askPVS asks for the volumes of a virtual machine too, which are inside a logical one. A shell
// leaves each word as it is: the PC asks a server through one.
func askPVS(
	ctx context.Context, programs Reader, asked ...string,
) ([]volume, error) {
	printed, runErr := programs.Read(ctx, "", "pvs", append([]string{
		"--config", "devices/scan_lvs=1", "--reportformat", "json", "--options",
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

// askTypes asks the table of a disk for the type of the partitions that Linux gives none: of a
// dynamic disk it takes them from the database of Windows, and it cuts one that the disk has no
// room for. Where the table does not read, each that nothing else tells may be of Windows: a disk
// that stays stops nothing.
func askTypes(ctx context.Context, programs Reader, listed []*device) {
	for _, candidate := range listed {
		untyped := slices.DeleteFunc(slices.Clone(candidate.Children), isTyped)
		if len(untyped) == 0 {
			continue
		}
		printed, runErr := programs.Read(
			ctx, "", "partx", "--show", "--noheadings", columnsFlag, "TYPE",
			devices+candidate.Name,
		)
		kind := typeOfDynamic
		isDynamic := slices.Contains(strings.Fields(string(printed)), kind)
		for _, child := range untyped {
			if isDynamic || runErr != nil && isUntold(child) {
				child.Kind = &kind
			}
		}
	}
}

// formatOf tells the disks that Windows joins by the type of their partitions, as nothing else here
// knows them.
func formatOf(candidate *device) string {
	switch textOf(candidate.Kind) {
	case typeOfDynamic,
		"5808c8aa-7e8f-42e0-85d2-e1e90434cfb3", "af9b60a0-1431-4f62-bc68-3311714a69ad":
		return dynamicDisk
	case "e75caf8f-f680-4cee-afa3-b001e56efc2d":
		return storageSpaces
	default:
		return textOf(candidate.Format)
	}
}

func heldBy(candidate *device) []string {
	var held []string
	format := formatOf(candidate)
	if isLocked(format) {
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

// isTyped says that nothing is to ask of a device: it has a type, or is no partition of a table of
// BIOS.
func isTyped(candidate *device) bool {
	return candidate.Type != "part" || textOf(candidate.Table) != "dos" ||
		textOf(candidate.Kind) != ""
}

// isUntold says that the format of a device tells no set, nor that it may hide one.
func isUntold(candidate *device) bool {
	format := textOf(candidate.Format)

	return kindOfSet(format) == "" && !isLocked(format)
}

func isLocked(format string) bool { return format == "crypto_LUKS" || format == "DM_integrity" }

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

// numberOf is what every part of a set says of it, and no other set does. Each disk of bcache, of
// Stratis and of Windows says none here, and may be of one set with any other of its kind.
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
		listed, isKnown := groups[textOf(candidate.Set)]
		if !isKnown {
			return nil, fmt.Errorf("%w %s", errNoGroup, candidate.Name)
		}
		isMember = listed.Group != "" || listed.InUse != ""
		set, title = listed.Group, listed.Title
	}
	if isMember {
		members = append(members, Member{
			Device: candidate.Path, Format: format, Part: textOf(candidate.Set),
			Set: format + " " + set, Title: title,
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
