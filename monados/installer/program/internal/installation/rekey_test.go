// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const onStick = "/dev/disk/by-partuuid/" + stickNumber

// slots are the keys of the system, by the number of their slot.
type slots map[string]string

func TestRepairChangesNoKeyButOfTheOneStickWithItsName(t *testing.T) {
	t.Parallel()

	const (
		before = "look for the stick of the key: "
		later  = "give the stick a new key: "
		two    = "two sticks have the name of the key of this server: leave the one that stays in" +
			" it, and unplug the other. The one left gets the new key, and the other opens the" +
			" disks in use no more\n"
	)
	plugs := func(server *owned) { server.fake.answers["blkid"] = "/dev/sdb1\n/dev/sdd1\n" }
	for name, trial := range map[string]struct {
		change func(server *owned)
		want   string
	}{
		"two from the start": {plugs, before + two + unrepaired},
		"two, and the one that udev links does not read": {func(server *owned) {
			plugs(server)
			server.fake.refusing = "if=" + onStick
		}, before + two + unrepaired},
		"a second one while the system is written": {
			whileWritten(plugs), later + two + halfRepaired,
		},
		"none any more": {
			whileWritten(func(server *owned) {
				server.fake.refusing, server.fake.failure = "blkid", exitError(noneNamed)
			}), later + "the stick of the key is out: plug it in again\n" + halfRepaired,
		},
	} {
		server := losing(t, func(server *owned) {
			server.unplug()
			trial.change(server)
		})
		held := slots{"0": "the lost key", "1": recovery}
		if fmt.Sprint(server.failure) != trial.want || !maps.Equal(server.fake.slots, held) ||
			server.ranOne(writeKeyRun+"of=") ||
			server.hasPassword() != strings.HasPrefix(trial.want, later) {
			t.Errorf("%s: Repair() = %v, with the keys %q", name, server.failure, server.fake.slots)
		}
		server.attempt.checkClosed(t)
	}

	untold := losing(t, func(server *owned) {
		server.unplug()
		server.fake.failing = "blkid"
	})
	if !errors.Is(untold.failure, errProgram) || untold.hasPassword() {
		t.Errorf("nothing says which sticks have the name, and Repair() = %v", untold.failure)
	}
}

func TestRepairGivesTheStickANewKeyWhenADiskIsOut(t *testing.T) {
	t.Parallel()

	for _, change := range out(t) {
		server := losing(t, change)
		if server.failure != nil {
			t.Fatal(server.failure)
		}
		server.checkRekeyed(t)
		file := server.paths.Log + ".key"
		server.checkOrder(t, []string{
			writeKeyRun + "if=" + onStick + " iflag=direct",
			"nixos-install --root " + server.paths.Target +
				" --system /system --no-root-password --no-channel-copy",
			server.verifies("/boot/esp-0", "monados/a/parameters"),
			"cryptsetup luksAddKey --batch-mode --key-file - /dev/md/system " + file,
			writeKeyRun + "of=" + onStick + " iflag=fullblock conv=nocreat,fsync",
			writeKeyRun + "if=" + onStick + " iflag=direct",
			"cryptsetup luksDump --dump-json-metadata /dev/md/system",
			"cryptsetup luksKillSlot --batch-mode --key-file - /dev/md/system 0",
			enterMenu + server.paths.Target + inSystem + "monad-boot retire",
		})
		if _, statErr := os.Stat(file); !errors.Is(statErr, os.ErrNotExist) {
			t.Errorf("the new key stays in %s: %v", file, statErr)
		}
	}
}

func TestRepairLeavesTheStickAsItIs(t *testing.T) {
	t.Parallel()

	changes := here(t)
	changes["the stick is not here"] = func(server *owned) {
		server.unplug()
		server.fake.refusing = "if=" + onStick
	}
	changes["no stick has its name"] = func(server *owned) {
		server.unplug()
		server.fake.refusing, server.fake.failure = "blkid", exitError(noneNamed)
		server.fake.isOut = true
	}
	for name, change := range changes {
		server := losing(t, change)
		held := slots{"0": "the lost key", "1": recovery}
		if server.failure != nil || !maps.Equal(server.fake.slots, held) ||
			server.ranOne(writeKeyRun+"of=") {
			t.Errorf("%s: Repair() = %v, with the keys %q", name, server.failure, server.fake.slots)
		}
		isTold := server.says(`and may still let them in. The stick of the key is not
here, or does not read, so it gets no new key, and that disk can start alone with it: never start
the server from it alone. It takes this version once it is back beside the others.
Type repair`)
		isOut := name == "the stick is not here" || name == "no stick has its name"
		if isTold != isOut {
			t.Errorf("%s, and Repair() says %q", name, server.human.said)
		}
		if name != "no key leaves" && !server.ranOne(enterMenu) {
			t.Errorf("%s, and the versions from before stay", name)
		}
	}
}

func TestRepairCutWhileItWritesTheKeysEndsOnTheNextRun(t *testing.T) {
	t.Parallel()

	cuts := 0
	for stopped := "first"; stopped != ""; cuts++ {
		var cut *owned
		cut, stopped = cutAt(t, cuts+1)
		if stopped != "" {
			cut.checkStillOpens(t, stopped)
		}

		cut.fake.refusing, cut.fake.watch = "", nil
		cut.failure = installer(cut.fake, cut.human, cut.paths).Repair(t.Context(), "trial")
		if cut.failure != nil {
			t.Fatalf("cut at %q, then Repair() = %v", stopped, cut.failure)
		}
		cut.checkRekeyed(t)
	}
	if cuts < 9 {
		t.Errorf("Repair() has only %d steps for the keys", cuts-1)
	}
}

func TestRepairWritesAgainAStickThatHoldsHalfAKey(t *testing.T) {
	t.Parallel()

	server := losing(t, func(server *owned) {
		server.unplug()
		server.fake.loses = true
	})
	if !errors.Is(server.failure, errKeyDiffers) || len(server.fake.slots) != 3 {
		t.Fatalf("Repair() = %v, with %d keys", server.failure, len(server.fake.slots))
	}

	server.fake.key, server.fake.loses = "half a key", false
	again := installer(server.fake, server.human, server.paths).Repair(t.Context(), "trial")
	if again != nil {
		t.Fatal(again)
	}
	server.checkRekeyed(t)
}

func TestRepairKeepsEachKeyWhenTheStickIsPulledOutBeforeItsNewOne(t *testing.T) {
	t.Parallel()

	server := losing(t, func(server *owned) {
		server.unplug()
		server.fake.watch = func(run string) {
			server.fake.isOut = server.fake.isOut || strings.Contains(run, "luksAddKey")
		}
	})
	if !errors.Is(server.failure, errProgram) || len(server.fake.slots) != 3 {
		t.Errorf("Repair() = %v, with %d keys", server.failure, len(server.fake.slots))
	}
	server.checkStillOpens(t, "the stick is pulled out")

	server.fake.isOut, server.fake.watch = false, nil
	again := installer(server.fake, server.human, server.paths).Repair(t.Context(), "trial")
	if again != nil {
		t.Fatal(again)
	}
	server.checkRekeyed(t)
}

func TestRepairDropsNoKeyThatItCannotTry(t *testing.T) {
	t.Parallel()

	for _, cause := range []error{errProgram, exitError(1), exitError(wrongKey + 1)} {
		server := losing(t, func(server *owned) {
			server.unplug()
			server.fake.refusing, server.fake.failure = "--key-slot 0", cause
		})
		if !errors.Is(server.failure, cause) || server.fake.slots["0"] != "the lost key" {
			t.Errorf("Repair() = %v, and the keys are %q", server.failure, server.fake.slots)
		}
	}
}

func (machine *owned) checkStillOpens(t *testing.T, stopped string) {
	t.Helper()

	const told = `
The new version of trial is whole, with the new password of alice, and the
stick of the key was being changed: if a start asks for the recovery passphrase, type it.
` + stillEnters + `Once the cause is gone, run again:
installer repair trial`
	if !strings.HasSuffix(fmt.Sprint(machine.failure), told) {
		t.Errorf("cut at %q, Repair() = %q", stopped, machine.failure)
	}
	held := slices.Collect(maps.Values(machine.fake.slots))
	if !slices.Contains(held, recovery) || !slices.Contains(held, machine.fake.key) {
		t.Errorf("cut at %q, the stick opens nothing: %d keys", stopped, len(held))
	}
}

func (machine *owned) checkRekeyed(t *testing.T) {
	t.Helper()

	held := slices.Collect(maps.Values(machine.fake.slots))
	if len(held) != 2 || !slices.Contains(held, recovery) ||
		!slices.Contains(held, machine.fake.key) || len(machine.fake.key) != keySize {
		t.Errorf("the disks open with %d keys, and the stick holds %d bytes", len(held),
			len(machine.fake.key))
	}
}

func (held slots) act(
	name string, arguments []string, input string,
) (func() ([]byte, error), bool) {
	if name != cryptsetup || held == nil {
		return nil, false
	}
	last := arguments[len(arguments)-1]
	done, isKnown := map[string]func() ([]byte, error){
		openAction:   func() ([]byte, error) { return nil, held.open(arguments, input) },
		"luksAddKey": func() ([]byte, error) { return nil, held.add(last, input) },
		"luksKillSlot": func() ([]byte, error) {
			delete(held, last)

			return nil, nil
		},
		"luksDump": func() ([]byte, error) {
			return json.Marshal(map[string]any{"keyslots": held})
		},
	}[arguments[0]]

	return done, isKnown
}

func (held slots) add(file, input string) error {
	//nolint:gosec // The path is the one the installer gives.
	key, readErr := os.ReadFile(file)
	found, statErr := os.Stat(file)
	if failure := errors.Join(readErr, statErr); failure != nil {
		return failure
	}
	if found.Mode() != privateFile || !slices.Contains(slices.Collect(maps.Values(held)), input) {
		return errProgram
	}
	free := 0
	for held[strconv.Itoa(free)] != "" {
		free++
	}
	held[strconv.Itoa(free)] = string(key)

	return nil
}

func (held slots) open(arguments []string, input string) error {
	only := ""
	if position := slices.Index(arguments, "--key-slot"); position >= 0 {
		only = arguments[position+1]
	}
	for slot, key := range held {
		if key == input && (only == "" || only == slot) {
			return nil
		}
	}

	return errors.Join(exitError(wrongKey))
}

func cutAt(t *testing.T, turn int) (cut *owned, stopped string) {
	t.Helper()

	after := 0
	cut = losing(t, func(server *owned) {
		server.unplug()
		server.fake.watch = func(run string) {
			if after > 0 || strings.Contains(run, "luksAddKey") {
				after++
			}
			if after == turn && !strings.HasPrefix(run, enterMenu) {
				stopped, server.fake.refusing = run, run
			}
		}
	})

	return cut, stopped
}

func whileWritten(change func(server *owned)) func(server *owned) {
	return func(server *owned) {
		server.fake.watch = func(run string) {
			if strings.HasPrefix(run, "nixos-install") {
				change(server)
			}
		}
	}
}
