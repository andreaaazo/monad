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
	lockedFiles = "locked files"
	partOfBtrfs = "btrfs"
	partOfPool  = "zfs_member"
	partOfRAID  = "linux_raid_member"
	titleFormat = " %q"
	volumeOfLVM = "LVM2_member"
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

	told, askErr := askPVS(ctx, programs, "pv_name,vg_uuid,vg_name,pv_in_use")
	if askErr != nil {
		return nil, askErr
	}

	for position := range told {
		listed := told[position]
		if listed.Group == "" {
			listed.Title = ""
		}
		groups[path.Base(listed.Name)] = listed
	}

	return groups, nil
}

func askPVS(
	ctx context.Context, programs Reader, asked ...string,
) ([]volume, error) {
	printed, runErr := programs.Read(
		ctx, "", "pvs", append([]string{"--reportformat", "json", "--options"}, asked...)...,
	)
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

func heldBy(candidate *device) []string {
	var held []string
	format := textOf(candidate.Format)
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

func membersOf(candidate *device, groups map[string]volume) ([]Member, error) {
	var members []Member
	format, set, title := textOf(candidate.Format), textOf(candidate.Set), textOf(candidate.Title)
	isMember := slices.Contains([]string{partOfBtrfs, partOfPool}, format) ||
		strings.HasSuffix(format, "_raid_member")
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
