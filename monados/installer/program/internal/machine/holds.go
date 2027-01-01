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
	partOfRAID  = "linux_raid_member"
	titleFormat = " %q"
	volumeOfLVM = "LVM2_member"
)

// Member is a part of a set of disks, as a RAID: its device, its format, and its set, which the
// other parts name too.
type Member struct {
	Device string
	Format string
	Set    string
}

type volumes struct {
	Reports []volumeReport `json:"report"`
}

type volumeReport struct {
	Volumes []volume `json:"pv"`
}

type volume struct {
	Group string `json:"vg_uuid"`  //nolint:tagliatelle // LVM names it so.
	Name  string `json:"pv_name"`  //nolint:tagliatelle // LVM names it so.
	Part  string `json:"pv_uuid"`  //nolint:tagliatelle // LVM names it so.
	Parts string `json:"pv_count"` //nolint:tagliatelle // LVM names it so.
	Title string `json:"vg_name"`  //nolint:tagliatelle // LVM names it so.
}

var errNoGroup = errors.New("pvs says nothing of")

func groupsOf(
	ctx context.Context, programs Reader, listed []*device,
) (map[string]string, error) {
	groups := make(map[string]string)
	if !slices.ContainsFunc(listed, hasVolume) {
		return groups, nil
	}

	told, askErr := askPVS(ctx, programs, "pv_name,vg_uuid")
	if askErr != nil {
		return nil, askErr
	}

	for _, listed := range told {
		groups[path.Base(listed.Name)] = listed.Group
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

func (candidate *device) memberOf(set string) Member {
	format := textOf(candidate.Format)

	return Member{Device: candidate.Path, Format: format, Set: format + " " + set}
}

func membersOf(candidate *device, groups map[string]string) ([]Member, error) {
	var members []Member
	format, set := textOf(candidate.Format), textOf(candidate.Set)
	switch {
	case format == volumeOfLVM:
		group, isKnown := groups[candidate.Name]
		if !isKnown {
			return nil, fmt.Errorf("%w %s", errNoGroup, candidate.Name)
		}
		if group != "" {
			members = append(members, candidate.memberOf(group))
		}
	case format == partOfBtrfs, format == "zfs_member", strings.HasSuffix(format, "_raid_member"):
		members = append(members, candidate.memberOf(set))
	default:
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
