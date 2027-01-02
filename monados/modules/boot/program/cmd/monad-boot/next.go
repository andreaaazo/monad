// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Each fact names itself when it does not read.
package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/andreaaazo/monad/monados/modules/boot/program/internal/running"
)

const (
	command = "command"
	nothing = "nothing"
	restart = "restart"

	bootFile = "boot.json"
	retiring = "--retire"
	roots    = "nix/var/nix/gcroots/monad-boot"

	begins = "%s runs, but in minutes the server goes back by itself to the version before. For " +
		"it to stay, over a new connection from another machine, type:\n  nh os switch"
	comes = "%s runs, and starts once at the next restart, on trial: after that the version " +
		"before it starts. When the server can restart, type:\n  sudo systemctl reboot"
	leaves = "%[1]s runs, but the next restart starts %[2]s, once, on trial. Only for %[1]s to " +
		"stay instead, sudo monad-boot confirm %[1]s. When the server can restart, type:\n" +
		"  sudo systemctl reboot"
	spent = "%[1]s did not stay after its restart, so the last version written is from before " +
		"it. Update again first, to one that stays. Only to give %[1]s up, and keep %[2]s " +
		"alone, sudo monad-boot confirm %[2]s, then this command again."
	lone = "%s runs, but the next restart starts another version, and until then nothing writes " +
		"this one: its guard died. Update again after it. When the server can restart, type:\n" +
		"  sudo systemctl reboot"
	older = "%[1]s runs, but it is not the last version written: the next restart starts %[2]s, " +
		"if a disk took it. When %[2]s works, restart the server once it can, by sudo systemctl " +
		"reboot. When it does not, sudo monad-boot confirm %[1]s keeps this one."
	halfway = "%[1]s runs, but its last write did not end, so a restart may start another " +
		"version. To end it, type:\n  sudo monad-boot confirm %[1]s"
	nowhere = "%[1]s runs, but no disk that is here holds it, so a restart starts another " +
		"version. Put a new disk in the place of the dead one, as monad-disks --help says, or, " +
		"to write it again on the disks that are here, type:\n  sudo monad-boot confirm %[1]s"
	ending = prefix + "nothing was retired: "
	starts = "%[1]s runs on trial, but in minutes the server goes back by itself to the version " +
		"before it. For it to stay, over a new connection from another machine, type:\n" +
		"  sudo monad-boot confirm %[1]s"
	went = "%s did not stay after its restart, and %s runs again. For what the guard saw, type:\n" +
		"  sudo journalctl --identifier=monad-guard"
)

type bootspec struct {
	//nolint:tagliatelle // NixOS names each extension of its bootspec so.
	Server partitions `json:"org.monados.boot.v1"`
}

type partition struct {
	Device string `json:"device"`
}

type partitions struct {
	Disks []partition `json:"disks"`
}

type typed struct {
	word string
	text string
	bars bool
}

type record struct {
	last  map[uint64]string
	slots []string
	tried []string
}

// bars says that a restart may start another version, so no disk enters before the update ends: one
// recorded as the last is on a disk that is here, or none was ever recorded. With the other one on
// no disk a new disk may be the only way on, as when those left take no write.
func (kept *record) bars(version string) bool {
	return len(kept.last) == 0 ||
		slices.ContainsFunc(slices.Collect(maps.Values(kept.last)), func(last string) bool {
			return last != version && slices.Contains(kept.slots, last)
		})
}

func (kept *record) closes(version, started string) bool {
	if len(kept.last) == 0 {
		return version == started
	}

	return slices.Contains(kept.slots, version) && kept.names(version)
}

func (kept *record) gone(booted string) string {
	for _, tried := range kept.tried {
		if tried != booted {
			return tried
		}
	}

	return ""
}

func (kept *record) names(version string) bool {
	return len(kept.last) > 0 &&
		!slices.ContainsFunc(slices.Collect(maps.Values(kept.last)), func(last string) bool {
			return last != version
		})
}

func (kept *record) newest(version string) string {
	if len(kept.last) == 0 {
		return version
	}

	return kept.last[slices.Max(slices.Collect(maps.Keys(kept.last)))]
}

func (kept *record) reads(link string, here []string) error {
	kind, slot, _ := strings.Cut(filepath.Base(link), "-")
	version, err := os.Readlink(link)

	switch {
	case kind == "newest":
		serial, parseErr := strconv.ParseUint(slot, 10, 64)
		kept.last[serial] = version

		return errors.Join(parseErr, err)
	case slot == "trial":
		kept.tried = append(kept.tried, version)
	case slices.Contains(here, kind) && (slot == "a" || slot == "b"):
		kept.slots = append(kept.slots, version)
	default:
		return nil
	}

	return err
}

func (server server) leftToType() (text string, code int) {
	version, err := server.current()
	if err != nil {
		return answer(err)
	}

	found, err := server.next(version)
	if errors.Is(err, fs.ErrPermission) {
		found, err = server.outside(version)
	}

	if err != nil {
		return answer(err)
	}

	return found.word + "\n", 0
}

func (server server) next(version string) (typed, error) {
	kept, err := server.keeps(version)
	if err != nil {
		return typed{}, err
	}

	booted, err := server.booted()
	if err != nil {
		return typed{}, err
	}

	waits, err := running.Waits(server.root)
	if err != nil {
		return typed{}, fmt.Errorf("read which version waits for a restart: %w", err)
	}

	switch {
	case !kept:
		return server.trial(version, booted, waits)
	case len(waits) > 0:
		return typed{restart, fmt.Sprintf(leaves, version, waits[0]), true}, nil
	default:
		return server.settled(version, booted)
	}
}

func (server server) outside(version string) (typed, error) {
	started, err := os.Readlink(filepath.Join(server.root, bootedLink))
	if err != nil {
		return typed{}, fmt.Errorf(unstarted, err)
	}

	kept, err := server.record()
	if err != nil {
		return typed{}, err
	}

	if kept.closes(version, started) {
		return typed{nothing, "", false}, nil
	}

	return typed{command, "", true}, nil
}

func (server server) present() ([]string, error) {
	version, err := server.current()
	if err != nil {
		return nil, err
	}

	spec := bootspec{}

	//nolint:gosec // The version is the one that runs.
	text, err := os.ReadFile(filepath.Join(server.root, version, bootFile))
	if err == nil {
		err = json.Unmarshal(text, &spec)
	}

	if err != nil {
		return nil, fmt.Errorf("read which disks start the server: %w", err)
	}

	here := make([]string, 0, len(spec.Server.Disks))

	for number, disk := range spec.Server.Disks {
		_, err = os.Stat(filepath.Join(server.root, disk.Device))
		if err == nil {
			here = append(here, strconv.Itoa(number))
		}

		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("read whether disk %d is here: %w", number, err)
		}
	}

	return here, nil
}

func (server server) record() (*record, error) {
	kept := &record{last: make(map[uint64]string), slots: nil, tried: nil}

	here, err := server.present()
	if err != nil {
		return nil, err
	}

	links, err := os.ReadDir(filepath.Join(server.root, roots))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("read which versions the disks hold: %w", err)
	}

	for _, link := range links {
		err = kept.reads(filepath.Join(server.root, roots, link.Name()), here)
		if err != nil {
			return nil, fmt.Errorf("read which version %s names: %w", link.Name(), err)
		}
	}

	return kept, nil
}

func (server server) retire() (text string, code int) {
	_, err := os.Lstat(filepath.Join(server.root, bootedLink))
	if errors.Is(err, os.ErrNotExist) {
		return answer(server.write(retiring))
	}

	version, err := server.current()
	if err != nil {
		return answer(err)
	}

	word, err := server.unended(version)
	if err != nil {
		return answer(err)
	}

	if word != "" {
		return ending + word + "\n", exitRefused
	}

	return answer(server.write(retiring))
}

func (server server) settled(version, booted string) (typed, error) {
	kept, err := server.record()
	if err != nil {
		return typed{}, err
	}

	newest, tried := kept.newest(version), kept.gone(booted)

	switch {
	case newest != version:
		return typed{command, fmt.Sprintf(older, version, newest), kept.bars(version)}, nil
	case kept.closes(version, booted) && tried != "":
		return typed{nothing, fmt.Sprintf(went, tried, version), false}, nil
	case kept.closes(version, booted):
		return typed{nothing, "", false}, nil
	case kept.names(version) && !slices.Contains(kept.slots, version):
		return typed{command, fmt.Sprintf(nowhere, version), false}, nil
	default:
		return typed{command, fmt.Sprintf(halfway, version), kept.bars(version)}, nil
	}
}

func (server server) stays() (text string, code int) {
	version, err := server.current()
	if err != nil {
		return answer(err)
	}

	found, err := server.next(version)
	if err != nil || found.text == "" {
		return answer(err)
	}

	if found.bars {
		code = exitRefused
	}

	return prefix + found.text + "\n", code
}

func (server server) status(words []string) (text string, code int) {
	version, err := server.current()
	if len(words) > 0 {
		version, err = words[0], nil
	}

	if err != nil {
		return answer(err)
	}

	found, err := server.next(version)
	if err != nil {
		return answer(err)
	}

	return prefix + cmp.Or(found.text, version+" stays: nothing is left to type.") + "\n", 0
}

func (server server) trial(version, booted string, waits []string) (typed, error) {
	if slices.Contains(waits, version) {
		return typed{restart, fmt.Sprintf(comes, version), true}, nil
	}

	err := unwatched(running.Watched(server.root))

	switch {
	case errors.Is(err, running.ErrAlone):
		return typed{restart, fmt.Sprintf(lone, version), true}, nil
	case err != nil && !errors.Is(err, running.ErrUnseen):
		return typed{}, err
	case version == booted:
		return typed{command, fmt.Sprintf(starts, version), true}, nil
	default:
		return typed{command, fmt.Sprintf(begins, version), true}, nil
	}
}

func (server server) unended(version string) (string, error) {
	booted, err := server.booted()
	if err != nil {
		return "", err
	}

	kept, err := server.record()
	if err != nil {
		return "", err
	}

	tried := kept.gone(booted)

	found, err := server.next(version)
	if err != nil || found.word != nothing || tried == "" {
		return found.text, err
	}

	return fmt.Sprintf(spent, tried, version), nil
}
