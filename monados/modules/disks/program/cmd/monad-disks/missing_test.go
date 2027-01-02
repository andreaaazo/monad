// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

import (
	"cmp"
	"maps"
	"strings"
	"testing"
)

const (
	after   = "nix/store/b-after"
	earlier = "nix/store/a-before"
)

const recorded = `{"disks": [{"device": "/disk/a"}, {"device": "/disk/b"}, {"device": "/disk/c"},
	{"device": "/disk/d"}], "sets": {
		"fast": {"array": "md_fast", "members": [
			{"name": "integrity-fast-0", "disk": "/disk/a", "partition": "/disk/a-part3"}]},
		"large": {"members": [
			{"name": "large-2", "disk": "/disk/c", "partition": "/disk/c-part3"}]},
		"system": {"array": "md_system", "members": [
			{"name": "integrity-system-1", "disk": "/disk/b", "partition": "/disk/b-part2"}
		], "spares": [
			{"name": "integrity-system-3", "disk": "/disk/d", "partition": "/disk/d-part2"}]}}}`

func TestTheLayoutOfAnotherVersionIsReadAsItWasRecorded(t *testing.T) {
	t.Parallel()

	files := opened(map[string]string{
		newFast + "state": "in_sync", "disk/e-part3": "->../dev/sde3",
		"nix/store/recorded/" + layout: recorded,
		"nix/store/now/" + layout:      copied(),
	})
	for asked, want := range map[string]string{
		"/nix/store/gone /nix/store/recorded": "/disk/a\n/disk/b\n/disk/c\n/disk/d\n",
		"/nix/store/recorded /nix/store/now":  "/disk/e\n",
	} {
		answers(t, "missing-from "+asked, server(t, files), 0, want)
	}
}

func TestAVersionLacksOnlyADiskInUse(t *testing.T) {
	t.Parallel()

	four := `{"disks": [{"device": "/disk/a"}, {"device": "/disk/b"}, {"device": "/disk/c"},
		{"device": "/disk/d"}], "systemSize"`
	whole := strings.Replace(declared, `{"systemSize"`, four, 1)
	lacks := func(disks ...string) string {
		text := whole
		for _, disk := range disks {
			text = strings.Replace(text, `{"device": "/disk/`+disk+`"}`, `{"device": "/disk/z"}`, 1)
		}

		return text
	}
	joinedDisk := opened(map[string]string{
		newFast + "state": "in_sync", "disk/e-part3": "->../dev/sde3",
	})

	for name, test := range map[string]struct {
		next, asked, want string
		files             map[string]string
		gone              []string
	}{
		"each of them declared":      {next: whole},
		"one of each kind of set":    {next: lacks("a", "c"), want: "/disk/a\n/disk/c\n"},
		"a spare alone":              {next: lacks("d"), want: "/disk/d\n"},
		"one that joined since":      {next: whole, files: joinedDisk, want: "/disk/e\n"},
		"one declared, not in yet":   {next: whole},
		"one that is dead and gone":  {next: lacks("a"), gone: []string{"disk/a"}},
		"no disk at all, by no file": {want: "/disk/a\n/disk/b\n/disk/c\n/disk/d\n"},
		"one by another of its names": {
			next:  strings.Replace(whole, `"/disk/a"}`, `"/disk/other"}`, 1),
			files: map[string]string{"disk/other": "->../dev/sda"},
		},
		"one that two versions declare": {
			next: lacks("a"), asked: " /" + earlier + " /" + earlier, want: "/disk/a\n",
		},
		"one whose own name went away": {next: whole, files: map[string]string{"disk/a": erased}},
		"one with no name, as another": {
			next: lacks("a"), files: map[string]string{"disk/a": erased}, want: "/disk/a\n",
		},
		"each, by versions that are gone": {asked: " /nix/store/c /nix/store/d"},
	} {
		files := map[string]string{
			earlier + "/" + layout: strings.Replace(declared, `{"systemSize"`, four, 1),
			after + "/" + layout:   copied(),
		}
		if test.next != "" {
			files["nix/store/next/"+layout] = test.next
		}
		maps.Copy(files, test.files)
		asked := cmp.Or(test.asked, " /"+earlier+" /"+after)
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			answers(t, "missing-from /nix/store/next"+asked, server(t, files, test.gone...), 0,
				test.want)
		})
	}
}

func TestDisksThatDoNotReadAreNotNamed(t *testing.T) {
	t.Parallel()

	const asked = "missing-from /nix/store/next /" + earlier
	files := map[string]string{earlier + "/" + layout: copied()}
	for want, changed := range map[string]map[string]string{
		"the version /nix/store/next: decode the layout: unexpected end of JSON input": {
			"nix/store/next/" + layout: "",
		},
		"the version /" + earlier + ": the layout names no disk of the system": {
			earlier + "/" + layout: `{"sets": {}}`,
		},
		"read the kernel: read sys/class/block/dm-0/dm/name: is a directory": {
			"sys/class/block/dm-0/dm/name": folder,
		},
	} {
		changed = maps.Clone(changed)
		for name, text := range files {
			if _, there := changed[name]; !there {
				changed[name] = text
			}
		}
		answers(t, asked, server(t, changed), 70, prefix+want+"\n")
	}
	answers(t, "missing-from /nix/store/next", nil, 64, usage)
}
