// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	closesDisk = "cryptsetup close system"
	leavesMenu = "The versions from before still let them in, so they leave the disk now: the" +
		"\nmenu cannot go back to them.\nType repair"
	opensDisk   = "cryptsetup open --key-file - /dev/nvme0n1p2 system"
	toldNetwork = "  MACAddress 02:00:00:00:00:01\n  Address 192.0.2.7/24\n" +
		"  Gateway 192.0.2.\\x1b[2J\n"
)

func TestUnlockOpensTheDiskAndErasesNothing(t *testing.T) {
	t.Parallel()

	server := onOwn(t, (*Installation).Unlock)
	if server.failure != nil {
		t.Fatal(server.failure)
	}
	target := server.paths.Target
	server.checkOrder(t, []string{
		opensDisk,
		"mount --mkdir --options subvol=@root,nodiscard /dev/mapper/system " + target,
		"mount --mkdir --options umask=0077 /dev/disk/by-partlabel/monad-part1 " + target + "/boot",
		"chroot " + target + " " + oldOne + "/sw/bin/bash -c " + keysScript + " bash " + oldOne,
		"mkpasswd --method=yescrypt --stdin",
	})
	server.checkSaid(t, []string{
		"\nUSED, opened to read and write, with nothing erased:\n  Fast, 1.0 TB, NVMe SSD\n" +
			"     place: " + serverPlace, unlockQuestion, clearScreen,
		"The password of alice becomes the one you typed.\nKeys that enter from now on:\n" +
			shownOf("K") + ", desk\n" + shownOf("N") + ", laptop\nKeys that enter no more:\n" +
			shownOf("L") + "\n" + leavesMenu,
	})
	if hash := read(t, target+"/persist/passwords/alice"); hash != aHash(43) {
		t.Errorf("the disk holds the password %q", hash)
	}
	if server.says("NOT TOUCHED") {
		t.Errorf("Unlock() finds another disk: %q", server.human.said)
	}
	for _, never := range []string{
		closesDisk, "umount", "mdadm", "nixos-install", enterMenu, "/format", "blkdiscard",
	} {
		if server.ranOne(never) {
			t.Errorf("Unlock() ran %s in %q", never, server.fake.ran)
		}
	}
	server.checkSecret(t, strings.ReplaceAll(recovery, "-", ""))
}

func TestUnlockSaysWhatItLeavesAloneAndThatNoKeyLeaves(t *testing.T) {
	t.Parallel()

	server := onOwn(t, (*Installation).Unlock, func(server *owned) {
		server.lets(oldOne, "K")
		server.replace("lsblk", `{"blockdevices": [`, `{"blockdevices": [{"name": "vdb",
			"type": "disk", "size": 1099511627776, "mountpoints": [null]},`)
		server.fake.answers[udevadm+"/dev/vdb"] = "DEVLINKS=/dev/disk/by-path/pci-0000:00:06.0\n"
	})
	if server.failure != nil {
		t.Fatal(server.failure)
	}
	server.checkSaid(t, []string{
		"NOT TOUCHED:\n  disk without a model, 1.0 TB, SSD or hard disk\n     place: " +
			"/dev/disk/by-path/pci-0000:00:06.0",
		"Keys that enter no more:\n  none\nType repair",
	})
}

func TestUnlockAsksAgainForAPassphraseThatOpensNothing(t *testing.T) {
	t.Parallel()

	server := onOwn(t, (*Installation).Unlock, func(server *owned) {
		types, tries := server.human.types, 0
		server.human.types = func(question string) string {
			if question == unlockQuestion {
				tries++
				if tries < 3 {
					return []string{"too short", strings.Repeat("v", 64)}[tries-1]
				}
			}

			return types(question)
		}
	})
	if server.failure != nil || strings.Count(strings.Join(server.fake.ran, "\n"), opensDisk) != 2 {
		t.Errorf("Unlock() = %v, after %q", server.failure, server.fake.ran)
	}
}

func TestUnlockChangesNoFileUntilTheYes(t *testing.T) {
	t.Parallel()

	const start, system = `"partlabel": "monad-part1"`, `"partlabel": "monad-part2"`
	second := func(label string) func(server *owned) {
		return func(server *owned) {
			listed := strings.TrimSuffix(server.fake.answers["lsblk"], "]}")
			server.fake.answers["lsblk"] = listed + `, {"name": "vdb", "type": "disk",
				"size": 50000000000, "children": [{"name": "vdb2", ` + label + `}]}]}`
			server.fake.answers[udevadm+"/dev/vdb"] = "DEVLINKS=\n"
		}
	}
	says := func(word string) func(server *owned) {
		return func(server *owned) {
			server.human.types = answersUnlock(word)
		}
	}
	for told, change := range map[string]func(server *owned){
		"find the disk to mend: look for the disks": func(server *owned) {
			server.fake.failing = "lsblk"
		},
		errNotOne.Error() + ". Here 1 have its start, and 0 its system": func(server *owned) {
			server.replace("lsblk", system, `"partlabel": "other"`)
		},
		"Here 0 have its start, and 1 its system": func(server *owned) {
			server.replace("lsblk", start, `"partlabel": "other"`)
		},
		"Here 1 have its start, and 2 its system": second(system),
		"Here 2 have its start, and 1 its system": second(start),
		"Here 1 have its start, and 1 its system": func(server *owned) {
			server.replace("lsblk", start, `"partlabel": "other"`)
			second(start)(server)
		},
		"open the disk: system: the program failed": func(server *owned) {
			server.fake.failing = "cryptsetup open"
		},
		"open the files of the server: the program failed": func(server *owned) {
			server.fake.failing = "mount "
		},
		"another host: it holds 0a1b-nixos-system-pair-27.05.1, not trial": func(server *owned) {
			server.holds(t, "pair-27.05.1")
		},
		"ssh-keygen does not read each key": func(server *owned) {
			server.lets(oldOne, "not a key")
		},
		askPasswordStep + ": hash it": func(server *owned) { server.fake.failing = "mkpasswd" },
		"the repair: stopped":         says("Repair"),
		"the repair: stopped\x00":     says(""),
		"the repair: stopped\x00\x00": says("trial"),
	} {
		server := onOwn(t, (*Installation).Unlock, change)
		if !strings.Contains(fmt.Sprint(server.failure), strings.TrimRight(told, "\x00")) ||
			errors.Is(server.failure, ErrBegun) || server.hasPassword() {
			t.Errorf("for %q, Unlock() = %v, after %q", told, server.failure, server.fake.ran)
		}
		if server.fake.failing == "" {
			server.attempt.checkClosed(t)
		}
	}
}

func TestUnlockAndMendGoNoFurtherThanAnError(t *testing.T) {
	t.Parallel()

	for _, act := range []act{(*Installation).Unlock, (*Installation).Mend} {
		eachStop(t, func(stop *fault) error { return halted(t, act, stop) })
	}
}

func TestAVersionThatDoesNotReadMayLetInAKeyNowOut(t *testing.T) {
	t.Parallel()

	for name, act := range map[string]act{
		"Unlock": (*Installation).Unlock, "Mend": (*Installation).Mend,
	} {
		for _, hides := range []func(server *owned){
			func(server *owned) {
				server.fake.failing = "chroot " + server.paths.Target + " " + oldOne
			},
			func(server *owned) { drop(t, server.paths.Target+bootRoots) },
		} {
			server := onOwn(t, act, func(server *owned) {
				server.lets(oldOne, "K")
				hides(server)
			})
			if server.failure != nil || server.says("no more:\n"+unreadText+leavesMenu) !=
				(name == "Unlock") || server.ranOne(enterMenu) != (name == "Mend") {
				t.Errorf("%s() = %v, says %q, after %q",
					name, server.failure, server.human.said, server.fake.ran)
			}
		}
	}
}

func TestAVersionThatDoesNotSayWhereItIsStopsTheRepair(t *testing.T) {
	t.Parallel()

	for _, act := range []act{(*Installation).Unlock, (*Installation).Mend} {
		server := onOwn(t, act, func(server *owned) {
			write(t, server.paths.Target+"/nix/var/nix/profiles/system-9-link", "no link")
		})
		if !strings.Contains(fmt.Sprint(server.failure), compareKeysStep+": readlink ") ||
			server.hasPassword() || server.ranOne("nixos-install") {
			t.Errorf("it ends with %v, after %q", server.failure, server.fake.ran)
		}
	}
}

func TestUnlockAsksBeforeItChangesTheAddresses(t *testing.T) {
	t.Parallel()

	const (
		card  = "02:00:00:00:00:01"
		other = "  MACAddress " + card + "\n  Address 198.51.100.7/32\n"
	)
	asked := func(dhcp, routers string) string {
		return "[Match]\nMACAddress=" + card + "\n\n[Network]\nDHCP=" + dhcp +
			"\nIPv6AcceptRA=" + routers + "\nAddress=192.0.2.7/24\n" +
			"\n[Route]\nGateway=192.0.2.1\nGatewayOnLink=yes\n"
	}
	for name, test := range map[string]struct{ held, found, card, answers, want, asks string }{
		"the same": {held: oldNetwork, found: oldNetwork, want: oldNetwork},
		"none on the disk": {
			found: oldNetwork, want: oldNetwork,
			asks: "It takes the one that cloud reach found:\n" + toldNetwork,
		},
		"another": {
			held: oldNetwork, found: newNetwork, answers: "yes change", want: newNetwork,
			asks: toldNetwork + "The one that cloud reach found:\n" + other,
		},
		"asked of the network now": {
			held: asked("no", "no"), found: asked("ipv6", "yes"), answers: "keep",
			card: card, want: asked("no", "no"),
			asks: "  DHCP no\n  IPv6AcceptRA no\n  Address 192.0.2.7/24\n  Gateway 192.0.2.1\n" +
				"The one that cloud reach found:\n" +
				"  MACAddress " + card + "\n  DHCP ipv6\n  IPv6AcceptRA yes\n" +
				"  Address 192.0.2.7/24\n  Gateway 192.0.2.1\n" +
				"DHCP and IPv6AcceptRA say what the server still asks",
		},
		"hidden": {
			held: oldNetwork, found: newNetwork, card: card, answers: "keep", want: oldNetwork,
			asks: other,
		},
		"of another card": {
			held: oldNetwork, found: newNetwork, card: "02:00:00:00:00:02",
			answers: "keep change", want: newNetwork, asks: other,
		},
	} {
		answers := strings.Fields(test.answers)
		server := onNetwork(t, test.held, test.found, test.card, &answers)
		if server.failure != nil || read(t, server.paths.Target+networkFile) != test.want ||
			len(answers) != 0 || !server.says(test.asks) {
			t.Errorf("%s: Unlock() = %v, and says %q", name, server.failure, server.human.said)
		}
	}
}

func TestUnlockStopsOnAddressesItCannotReadOrAskAbout(t *testing.T) {
	t.Parallel()

	for held, asks := range map[string]bool{networkFile + "/is": false, networkFile: true} {
		server := onOwn(t, (*Installation).Unlock, func(server *owned) {
			write(t, server.paths.Target+held, oldNetwork)
			server.human.stop = &fault{at: "type keep"}
		})
		if server.failure == nil || errors.Is(server.failure, ErrBegun) || server.hasPassword() ||
			server.says("type keep") != asks {
			t.Errorf("%s: Unlock() = %v", held, server.failure)
		}
	}
}

func TestALostConnectionClosesTheDisk(t *testing.T) {
	t.Parallel()

	var cut context.CancelFunc
	server := onOwn(t, func(started *Installation, ctx context.Context, order *Order) error {
		ctx, cut = context.WithCancel(ctx)
		defer cut()

		return started.Unlock(ctx, order)
	}, func(server *owned) {
		server.fake.watch = func(run string) {
			if strings.HasPrefix(run, "chroot ") {
				cut()
			}
		}
	})
	if !errors.Is(server.failure, context.Canceled) || !server.ranOne(closesDisk) {
		t.Errorf("Unlock() = %v, after %q", server.failure, server.fake.ran)
	}
	server.attempt.checkClosed(t)
}

func TestTheYesIsTheFirstThatWritesOnTheServer(t *testing.T) {
	t.Parallel()

	server := onOwn(t, (*Installation).Unlock, func(server *owned) {
		write(t, server.paths.Target+"/persist/passwords/alice/is", "a folder")
	})
	if !errors.Is(server.failure, ErrBegun) {
		t.Errorf("Unlock() = %v", server.failure)
	}
	server.attempt.checkClosed(t)
}

func TestMendWritesTheNewVersionAndRetiresTheOlderOnes(t *testing.T) {
	t.Parallel()

	server := onOwn(t, (*Installation).Mend)
	if server.failure != nil {
		t.Fatal(server.failure)
	}
	target := server.paths.Target
	enters := enterMenu + target + inSystem
	server.checkOrder(t, []string{
		"nixos-install --root " + target + " --system /system --no-root-password --no-channel-copy",
		"sysctl --write vm.drop_caches=3", server.verifies("/boot", "monados/a/parameters"),
		enters + "monad-boot retire",
		enters + "nix-env --profile /nix/var/nix/profiles/system --delete-generations old",
	})
	if kept := read(t, target+"/persist/installer.log"); kept != "the log" {
		t.Errorf("the disk keeps the log %q", kept)
	}
	if server.human.said != nil || server.ranOne("umount") || server.ranOne(closesDisk) {
		t.Errorf("Mend() says %q, after %q", server.human.said, server.fake.ran)
	}

	server = onOwn(t, (*Installation).Mend, func(server *owned) { server.lets(oldOne, "K") })
	if server.failure != nil || server.ranOne(enterMenu) {
		t.Errorf("no key leaves, and Mend() = %v, after %q", server.failure, server.fake.ran)
	}
}

func TestUnlockAndMendCountADeviceOfTheFolderAsNoLostKey(t *testing.T) {
	t.Parallel()

	for name, trial := range devices() {
		change := func(server *owned) {
			server.holdsKeys(oldOne, trial.held)
			server.plan.Signers = trial.signers
		}
		unlocked, mended := onOwn(t, (*Installation).Unlock, change),
			onOwn(t, (*Installation).Mend, change)
		if failure := errors.Join(unlocked.failure, mended.failure); failure != nil {
			t.Fatal(failure)
		}
		unlocked.checkSaid(t, trial.said)
		if mended.ranOne(enterMenu) != trial.retires {
			t.Errorf("%s, and Mend() ran %q", name, mended.fake.ran)
		}
	}
}

func TestMendRetiresNothingWhenTheNewVersionDoesNotRead(t *testing.T) {
	t.Parallel()

	server := onOwn(t, (*Installation).Mend, func(server *owned) {
		write(t, server.paths.Target+"/boot/EFI/BOOT/BOOTX64.EFI", "cut short")
	})
	if !errors.Is(server.failure, errNotKept) || server.ranOne(enterMenu) {
		t.Errorf("Mend() = %v, after %q", server.failure, server.fake.ran)
	}
}

func TestMendInstallsOnAnOpenDiskAlone(t *testing.T) {
	t.Parallel()

	server := onOwn(t, (*Installation).Mend, func(server *owned) {
		server.system(t)[mountTable] = &fstest.MapFile{}
	})
	if !errors.Is(server.failure, errNotMounted) || server.ranOne("nixos-install") {
		t.Errorf("Mend() = %v, after %q", server.failure, server.fake.ran)
	}
}

func TestUnlockClosesFirstWhatAnotherRunLeftOpen(t *testing.T) {
	t.Parallel()

	server := onOwn(t, (*Installation).Unlock, func(server *owned) { server.leftOpen(t) })
	if server.failure != nil || !slices.Equal(server.fake.ran[:2], []string{
		"umount --recursive " + server.paths.Target, closesDisk,
	}) {
		t.Errorf("Unlock() = %v, after %q", server.failure, server.fake.ran)
	}
	server = onOwn(t, (*Installation).Unlock, func(server *owned) {
		server.leftOpen(t)
		server.system(t)[mountTable] = &fstest.MapFile{}
	})
	if server.failure != nil || server.ranOne("umount") || server.fake.ran[0] != closesDisk {
		t.Errorf("of a disk with no mount, Unlock() = %v, after %q",
			server.failure, server.fake.ran)
	}
	server = onOwn(t, (*Installation).Unlock, func(server *owned) {
		server.leftOpen(t)
		delete(server.system(t), mountTable)
	})
	if !errors.Is(server.failure, fs.ErrNotExist) || server.ranOne(opensDisk) {
		t.Errorf("of a disk whose mounts do not read, Unlock() = %v, after %q",
			server.failure, server.fake.ran)
	}
}

func TestNothingOpensWhileTheMemoryLetsInAKeyNowOut(t *testing.T) {
	t.Parallel()

	for told, change := range map[string]func(system fstest.MapFS){
		errOldMemory.Error(): func(system fstest.MapFS) {
			system[memoryKeys] = &fstest.MapFile{Data: []byte(
				keyOf("K") + " desk\n" + keyOf("L") + " my laptop\n\n",
			)}
		},
		fs.ErrNotExist.Error(): func(system fstest.MapFS) { delete(system, memoryKeys) },
	} {
		server := onOwn(t, (*Installation).Unlock, func(server *owned) {
			change(server.system(t))
		})
		if !strings.Contains(fmt.Sprint(server.failure), told) || len(server.fake.ran) != 0 {
			t.Errorf("Unlock() = %v, want %q, after %q", server.failure, told, server.fake.ran)
		}
	}
}

func TestADiskThatDoesNotCloseIsSaidOfTheServer(t *testing.T) {
	t.Parallel()

	server := onOwn(t, (*Installation).Unlock, func(server *owned) {
		server.human.types = answersUnlock("no")
		server.fake.failing = closesDisk
	})
	told := "the repair: stopped\nthe disk of the server is still open, and its restart closes" +
		" it: the program failed"
	if !strings.HasSuffix(fmt.Sprint(server.failure), told) {
		t.Errorf("Unlock() = %v, want %q", server.failure, told)
	}
}

func TestMendClosesTheDiskWhenItFailsAlone(t *testing.T) {
	t.Parallel()

	server := onOwn(t, (*Installation).Mend, func(server *owned) {
		server.leftOpen(t)
		server.fake.failing = "nixos-install"
	})
	last := server.fake.ran[len(server.fake.ran)-2:]
	if !errors.Is(server.failure, errProgram) || !slices.Equal(last, []string{
		"umount --recursive " + server.paths.Target, closesDisk,
	}) {
		t.Errorf("Mend() = %v, after %q", server.failure, server.fake.ran)
	}
	server = onOwn(t, (*Installation).Mend, func(server *owned) { server.leftOpen(t) })
	if server.failure != nil || server.ranOne(closesDisk) {
		t.Errorf("Mend() = %v, after %q", server.failure, server.fake.ran)
	}
}

func TestNothingRunsWhenAMachineDoesNotSayWhatIsOpen(t *testing.T) {
	t.Parallel()

	for name, act := range map[string]act{
		"Unlock": (*Installation).Unlock, "Mend": (*Installation).Mend,
	} {
		server := onOwn(t, act, func(server *owned) {
			server.paths.System = sealed{server.system(t)}
		})
		if !errors.Is(server.failure, fs.ErrPermission) || len(server.fake.ran) != 0 {
			t.Errorf("%s() = %v, after %q", name, server.failure, server.fake.ran)
		}
	}
}

// halted goes on only when it cannot read the keys of a version from before.
func halted(t *testing.T, follow act, stop *fault) error {
	t.Helper()

	server := onOwn(t, follow, func(server *owned) {
		server.fake.stop, server.human.stop = stop, stop
	})
	if strings.HasPrefix(stop.at, "chroot ") && server.failure == nil {
		return errProgram
	}
	onwards := slices.DeleteFunc(slices.Clone(stop.after), isClosing)
	if len(onwards) != 0 {
		t.Errorf("after %q failed, it went on with %q", stop.at, onwards)
	}
	if server.failure != nil {
		server.attempt.checkClosed(t)
	}

	return server.failure
}

func isClosing(run string) bool {
	return run == closesDisk || strings.HasPrefix(run, "umount ") || run == clearScreen ||
		run == "ssh-keygen -l -f -"
}

// sealed is a machine that does not say which disks are open.
type sealed struct{ fstest.MapFS }

//nolint:unparam // It is the shape of fs.StatFS.
func (sealed) Stat(name string) (fs.FileInfo, error) {
	return nil, &fs.PathError{Op: "stat", Path: name, Err: fs.ErrPermission}
}

func (machine *owned) leftOpen(t *testing.T) {
	t.Helper()

	system := machine.system(t)
	system["dev/mapper/system"] = &fstest.MapFile{}
	table := system[mountTable]
	system[mountTable] = &fstest.MapFile{Data: append(slices.Clone(table.Data), []byte(
		"29 1 0:26 / "+machine.paths.Target+" rw - btrfs /dev/mapper/system rw\n",
	)...)}
}

func answersUnlock(word string) func(question string) string {
	return func(question string) string {
		switch {
		case question == unlockQuestion:
			return strings.ReplaceAll(recovery, "-", " ")
		case strings.Contains(question, "Type repair"):
			return word
		default:
			return question
		}
	}
}

// onOwn has a cloud server that monadOS runs on, with a key that is lost, follow an order of its
// PC.
func onOwn(t *testing.T, follow act, changes ...func(server *owned)) *owned {
	t.Helper()

	server := &owned{}
	onCloud(t, func(started *Installation, ctx context.Context, order *Order) error {
		server.failure = follow(started, ctx, order)

		return server.failure
	}, func(tried *attempt) {
		server.attempt = tried
		tried.keys = tried.paths.Target + "/persist/keys/sbctl"
		server.holds(t, "trial-27.05.1")
		linkVersions(t, tried.paths.Target+bootRoots)
		server.lets(oldOne, "K", "L")
		tried.replace("lsblk", `"partlabel": "disk-main-ESP"}`, `"partlabel": "monad-part1"},
			{"name": "nvme0n1p2", "type": "part", "partlabel": "monad-part2"}`)
		tried.system(t)[memoryKeys] = &fstest.MapFile{Data: []byte(
			keyOf("K") + " desk\n" + keyOf("N") + " my laptop\n\n",
		)}
		tried.fake.answers["cryptsetup open"] = ""
		tried.human.types = answersUnlock("repair")
		for _, change := range changes {
			change(server)
		}
	})

	return server
}

// onNetwork mends a server with this card, whose disk holds these static addresses, where cloud
// reach found others. It takes these answers when it asks.
func onNetwork(t *testing.T, held, found, card string, answers *[]string) *owned {
	t.Helper()

	return onOwn(t, (*Installation).Unlock, func(server *owned) {
		if held != "" {
			write(t, server.paths.Target+networkFile, held)
		}
		server.reached(t, found)
		server.system(t)["sys/class/net/eth0/address"] = &fstest.MapFile{Data: []byte(card + "\n")}
		server.system(t)["sys/class/net/a/address"] = &fstest.MapFile{Mode: fs.ModeDir}
		types := server.human.types
		server.human.types = func(question string) string {
			if !strings.Contains(question, "type keep") {
				return types(question)
			}
			answer := (*answers)[0]
			*answers = (*answers)[1:]

			return answer
		}
	})
}
