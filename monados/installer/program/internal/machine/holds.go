// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // What a disk holds is read by one explicit function each.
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
	volumeOfLVM = "LVM2_member"
)

type volumes struct {
	Reports []volumeReport `json:"report"`
}

type volumeReport struct {
	Volumes []volume `json:"pv"`
}

type volume struct {
	Group string `json:"vg_uuid"` //nolint:tagliatelle // LVM names it so.
	Name  string `json:"pv_name"` //nolint:tagliatelle // LVM names it so.
}

var errNoGroup = errors.New("pvs says nothing of")

func groupsOf(
	ctx context.Context, programs Reader, listed []*device,
) (map[string]string, error) {
	groups := make(map[string]string)
	if !slices.ContainsFunc(listed, hasVolume) {
		return groups, nil
	}

	printed, runErr := programs.Read(
		ctx, "", "pvs", "--reportformat", "json", "--options", "pv_name,vg_uuid",
	)
	if runErr != nil {
		return nil, fmt.Errorf("ask pvs: %w", runErr)
	}
	var told volumes
	if decodeErr := json.Unmarshal(printed, &told); decodeErr != nil {
		return nil, fmt.Errorf("read the answer of pvs: %w", decodeErr)
	}

	for _, report := range told.Reports {
		for _, listed := range report.Volumes {
			groups[path.Base(listed.Name)] = listed.Group
		}
	}

	return groups, nil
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
			format += fmt.Sprintf(" %q", title)
		}
		held = append(held, format)
	}
	for _, child := range candidate.Children {
		held = append(held, heldBy(child)...)
	}

	return held
}

func setsOf(candidate *device, groups map[string]string) ([]string, error) {
	var sets []string
	format, set := textOf(candidate.Format), textOf(candidate.Set)
	switch {
	case format == volumeOfLVM:
		group, isKnown := groups[candidate.Name]
		if !isKnown {
			return nil, fmt.Errorf("%w %s", errNoGroup, candidate.Name)
		}
		if group != "" {
			sets = append(sets, format+" "+group)
		}
	case format == "btrfs", format == "zfs_member", strings.HasSuffix(format, "_raid_member"):
		sets = append(sets, format+" "+set)
	default:
	}
	for _, child := range candidate.Children {
		below, childErr := setsOf(child, groups)
		if childErr != nil {
			return nil, fmt.Errorf("in %s: %w", candidate.Name, childErr)
		}
		sets = append(sets, below...)
	}

	return sets, nil
}

func textOf(written *string) string {
	if written == nil {
		return ""
	}

	return *written
}
