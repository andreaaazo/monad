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

// Lack is a set of disks that misses some of its parts: its name, the disks with these parts as the
// set names them, how many parts it has and how many are not here. It has zero parts when it does
// not say how many.
type Lack struct {
	Name    string
	Disks   []string
	Parts   int
	Missing int
}

// answer is what a part says: which one it is, the missing disks that it names, how many parts
// there are, and whether it only waits to take the place of another.
type answer struct {
	part  string
	disks []string
	parts int
	waits bool
}

type pieces struct {
	here  map[string]bool
	set   string
	title string
	said  answer
	waits bool
}

var errNoParts = errors.New("it does not say how many parts its set has")

// Missing asks each part of a set on these disks how many parts there are, and tells the sets that
// have more than these disks hold, or that do not say it.
func Missing(ctx context.Context, programs Reader, disks []Disk) ([]Lack, error) {
	var found []*pieces
	for _, member := range membersOn(disks) {
		said, askErr := member.ask(ctx, programs)
		if askErr != nil {
			return nil, fmt.Errorf("ask %s of its set: %w", member.Device, askErr)
		}
		position := slices.IndexFunc(found, func(known *pieces) bool {
			return known.set == member.Set
		})
		if position < 0 {
			position = len(found)
			found = append(found, &pieces{
				here: make(map[string]bool), set: member.Set, title: member.name(), waits: true,
			})
		}
		found[position].add(said)
	}

	var lacks []Lack
	for _, known := range found {
		missing := known.said.parts - len(known.here)
		if !known.waits && (known.said.parts == 0 || missing > 0) {
			lacks = append(lacks, Lack{
				Name: known.title, Disks: known.said.disks, Parts: known.said.parts,
				Missing: max(missing, 0),
			})
		}
	}

	return lacks, nil
}

func (known *pieces) add(said answer) {
	known.waits = known.waits && said.waits
	if said.part != "" {
		known.here[said.part] = true
	}
	if said.parts > known.said.parts {
		known.said = said
	}
}

func (member *Member) name() string {
	kind := "RAID"
	switch member.Format {
	case partOfBtrfs:
		kind = partOfBtrfs
	case partOfPool:
		kind = "ZFS"
	case volumeOfLVM:
		kind = "LVM"
	default:
	}
	if member.Title == "" {
		return kind
	}

	return kind + fmt.Sprintf(titleFormat, member.Title)
}

func (member *Member) ask(ctx context.Context, programs Reader) (answer, error) {
	switch member.Format {
	case partOfBtrfs:
		return askBtrfs(ctx, programs, member.Device)
	case partOfRAID:
		return askRAID(ctx, programs, member.Device)
	case volumeOfLVM:
		return askLVM(ctx, programs, member)
	default:
		return answer{}, nil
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

	return answerOf(told["dev_item.uuid"], told["num_devices"])
}

// askLVM asks for the whole group: what the group names of a disk that is not here is its lasting
// name, when LVM kept one. A volume in use whose group is not written on it says nothing.
func askLVM(ctx context.Context, programs Reader, member *Member) (answer, error) {
	group := strings.TrimPrefix(member.Set, volumeOfLVM+" ")
	if group == "" {
		return answer{}, nil
	}
	told, askErr := askPVS(
		ctx, programs, "pv_name,pv_uuid,pv_count,pv_missing,pv_device_id",
		"--select", "vg_uuid="+group,
	)
	if askErr != nil {
		return answer{}, askErr
	}

	var disks []string
	position := -1
	for place := range told {
		listed := &told[place]
		if listed.Name == member.Device {
			position = place
		}
		if listed.Missing != "" && listed.Disk != "" {
			disks = append(disks, listed.Disk)
		}
	}
	if position < 0 {
		return answer{}, errNoParts
	}
	said, countErr := answerOf(told[position].Part, told[position].Count)
	said.disks = disks

	return said, countErr
}

// askRAID asks for what a person reads: what mdadm exports for programs leaves out which part this
// is, or that it only waits to take the place of another.
func askRAID(ctx context.Context, programs Reader, device string) (answer, error) {
	printed, runErr := programs.Read(ctx, "", "mdadm", "--examine", device)
	if runErr != nil {
		return answer{}, fmt.Errorf("read its RAID: %w", runErr)
	}
	told := fieldsOf(string(printed), " : ")
	role := told["Device Role"]
	oldest := regexp.MustCompile(`(?m)^this +\d+ +\d+ +\d+ +(-?\d+) +(active|spare|faulty)?`).
		FindStringSubmatch(string(printed))
	if oldest != nil {
		role = oldest[2] + " " + oldest[1]
	}

	said, countErr := answerOf("", told["Raid Devices"])
	switch {
	case strings.HasPrefix(strings.ToLower(role), "active "):
		said.part = role
	case strings.HasPrefix(role, "spare"), strings.HasPrefix(role, "Replacement "):
		said.waits = true
	default:
	}

	return said, countErr
}

func answerOf(part, count string) (answer, error) {
	parts, countErr := strconv.Atoi(count)
	if countErr != nil {
		return answer{}, fmt.Errorf("%w: %w", errNoParts, countErr)
	}

	return answer{part: part, parts: parts}, nil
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

func membersOn(disks []Disk) []Member {
	var members []Member
	for _, disk := range disks {
		for _, member := range disk.Members {
			if !slices.Contains(members, member) {
				members = append(members, member)
			}
		}
	}

	return members
}
