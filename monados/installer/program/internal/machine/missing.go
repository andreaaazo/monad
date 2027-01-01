// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each kind of set is asked by one explicit function; Missing names it.
package machine

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Lack is a set of disks that misses some of its parts: its name, how many parts it has, and how
// many of them are not here.
type Lack struct {
	Name    string
	Parts   int
	Missing int
}

// answer is what a part says of its set: the name, which part it is, empty when it only waits to
// take the place of another, and how many parts there are.
type answer struct {
	name  string
	part  string
	parts int
}

type pieces struct {
	here map[string]bool
	set  string
	said answer
}

var errNoParts = errors.New("it does not say how many parts its set has")

// Missing asks each part of a set on these disks how many parts there are, and tells the sets that
// have more than these disks hold. A pool of ZFS and the RAID of a firmware are not asked.
func Missing(ctx context.Context, programs Reader, disks []Disk) ([]Lack, error) {
	var found []*pieces
	for _, member := range countedOn(disks) {
		said, askErr := member.ask(ctx, programs)
		if askErr != nil {
			return nil, fmt.Errorf("ask %s of its set: %w", member.Device, askErr)
		}
		position := slices.IndexFunc(found, func(known *pieces) bool {
			return known.set == member.Set
		})
		if position < 0 {
			position = len(found)
			found = append(found, &pieces{set: member.Set, here: make(map[string]bool)})
		}
		found[position].add(said)
	}

	var lacks []Lack
	for _, known := range found {
		if missing := known.said.parts - len(known.here); missing > 0 {
			lacks = append(lacks, Lack{
				Name: known.said.name, Parts: known.said.parts, Missing: missing,
			})
		}
	}

	return lacks, nil
}

func (known *pieces) add(said answer) {
	if said.part != "" {
		known.here[said.part] = true
	}
	if said.parts > known.said.parts {
		known.said = said
	}
}

func (member *Member) ask(ctx context.Context, programs Reader) (answer, error) {
	switch member.Format {
	case volumeOfLVM:
		return askLVM(ctx, programs, member.Device)
	case partOfRAID:
		return askRAID(ctx, programs, member.Device)
	default:
		return askBtrfs(ctx, programs, member.Device)
	}
}

func askBtrfs(ctx context.Context, programs Reader, device string) (answer, error) {
	printed, runErr := programs.Read(
		ctx, "", "btrfs", "inspect-internal", "dump-super", device,
	)
	if runErr != nil {
		return answer{}, fmt.Errorf("read its btrfs: %w", runErr)
	}
	told := fieldsOf(string(printed), "\t")

	return answerOf(partOfBtrfs, told["label"], told["dev_item.uuid"], told["num_devices"])
}

func askLVM(ctx context.Context, programs Reader, device string) (answer, error) {
	told, askErr := askPVS(ctx, programs, "pv_uuid,vg_name,pv_count", device)
	if askErr != nil {
		return answer{}, askErr
	}
	if len(told) != 1 {
		return answer{}, errNoParts
	}

	return answerOf("LVM", told[0].Title, told[0].Part, told[0].Parts)
}

// askRAID asks for what a person reads: what mdadm exports for programs leaves out which part this
// is,
// or that it only waits to take the place of another. A RAID of the oldest kind does not say it.
func askRAID(ctx context.Context, programs Reader, device string) (answer, error) {
	printed, runErr := programs.Read(ctx, "", "mdadm", "--examine", device)
	if runErr != nil {
		return answer{}, fmt.Errorf("read its RAID: %w", runErr)
	}
	told := fieldsOf(string(printed), " : ")
	title := regexp.MustCompile(` {2}\(local to host .*\)$`).ReplaceAllString(told["Name"], "")
	part, isTold := told["Device Role"]
	switch {
	case !isTold:
		part = device
	case !strings.HasPrefix(part, "Active device "):
		part = ""
	default:
	}

	return answerOf("RAID", title, part, told["Raid Devices"])
}

func answerOf(kind, title, part, count string) (answer, error) {
	parts, countErr := strconv.Atoi(count)
	if countErr != nil {
		return answer{}, fmt.Errorf("%w: %w", errNoParts, countErr)
	}
	if title != "" {
		kind += fmt.Sprintf(titleFormat, title)
	}

	return answer{name: kind, part: part, parts: parts}, nil
}

func fieldsOf(printed, separator string) map[string]string {
	told := make(map[string]string)
	for line := range strings.Lines(printed) {
		name, value, isField := strings.Cut(line, separator)
		if name = strings.TrimSpace(name); isField && told[name] == "" {
			told[name] = strings.TrimSpace(value)
		}
	}

	return told
}

func countedOn(disks []Disk) []Member {
	var counted []Member
	for _, disk := range disks {
		for _, member := range disk.Members {
			isCounted := slices.Contains(
				[]string{partOfBtrfs, partOfRAID, volumeOfLVM}, member.Format,
			)
			if isCounted && !slices.Contains(counted, member) {
				counted = append(counted, member)
			}
		}
	}

	return counted
}
