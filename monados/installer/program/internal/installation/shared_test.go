// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	ofTheSet   = `"fstype": "btrfs", "label": "FAMILY", "uuid": "B1"`
	ofAnother  = `"fstype": "btrfs", "label": "FAMILY", "uuid": "B12"`
	behindLUKS = `"fstype": "crypto_LUKS", "uuid": "L1"`
	behindHash = `"children": [{"path": "/dev/dm-0", "fstype": "DM_integrity"}]`
	onCache    = `"children": [{"name": "bcache0", "path": "/dev/bcache0", "fstype": "ext4"}]`
	twinLink   = "/dev/disk/by-id/ata-SDY"

	askedOfLVM = `pvs --all --config devices{scan_lvs=1 preferred_names=["^/dev/mapper/"]}` +
		" --reportformat json --options "
	groupAsked = askedOfLVM + "pv_name,pv_uuid,pv_count,pv_duplicate,pv_missing,pv_device_id" +
		" --select vg_uuid="
	groupsAsked = askedOfLVM + "pv_name,pv_uuid,vg_uuid,vg_name,pv_in_use"
	onGuest     = `"children": [{"name": "GUEST", "path": "/dev/mapper/GUEST", "type": "lvm",
		"fstype": "LVM2_member", "uuid": "V8"}]`
	inSpaces = `"children": [{"path": "/dev/PART", "type": "part", "pttype": "gpt",
		"parttype": "e75caf8f-f680-4cee-afa3-b001e56efc2d"}]`
	onDynamic = `"children": [{"path": "/dev/PART", "type": "part", "pttype": "dos",
		"fstype": "ntfs", "label": "D", "uuid": "1"}]`

	notHere = "\nA disk to erase was part of a set, and other disks of that set may be missing" +
		" here:\n"
	stopHere = "Those that are not connected, or do not read, can lose every file too. If you" +
		" need one of these\nfiles, stop here, connect every disk, and copy it first.\n"
	broken   = "a disk to erase was joined to others, which stay:\nTO ERASE:\n"
	loseAll  = "NOT ERASED, but can lose every file:\n"
	firstSet = "  Fast, 1.0 TB, NVMe SSD\n     serial number: 1\n     holds now: btrfs \"FAMILY\"\n"
	nextTwin = "  Twin, 2.0 TB, SSD or hard disk\n     serial number: SDY\n" +
		"     holds now: btrfs \"FAMILY\"\n"
	lastTwin = "  Twin, 2.0 TB, SSD or hard disk\n     serial number: SDZ\n" +
		"     holds now: btrfs \"FAMILY\"\n"
)

func TestNoRoleErasesADiskOfASetThatOthersHoldToo(t *testing.T) {
	t.Parallel()

	for kind, held := range map[string][2]string{
		"btrfs": {ofTheSet, `"children": [{"path": "/dev/sdy1", ` + ofTheSet + `}]`},
		"RAID": {
			`"children": [{"path": "/dev/nvme0n1p1", "fstype": "linux_raid_member", "uuid": "M1"}]`,
			`"fstype": "linux_raid_member", "uuid": "M1"`,
		},
		"the RAID of a firmware": {
			`"fstype": "isw_raid_member"`, `"fstype": "isw_raid_member", "uuid": null`,
		},
		"LVM": {
			`"fstype": "LVM2_member", "uuid": "V1"`,
			`"children": [
				{"name": "sdy1", "path": "/dev/sdy1", "fstype": "LVM2_member", "uuid": "V2"}]`,
		},
		"ZFS": {
			`"children": [{"path": "/dev/nvme0n1p1", "fstype": "zfs_member", "uuid": "7"}]`,
			`"fstype": "zfs_member", "uuid": "7"`,
		},
		"bcachefs": {
			`"fstype": "bcachefs", "uuid": "C1"`,
			`"children": [{"path": "/dev/sdy1", "fstype": "bcachefs", "uuid": "C1"}]`,
		},
		"bcache, put together": {
			`"fstype": "bcache", "uuid": "K1", ` + onCache,
			`"children": [{"path": "/dev/sdy1", "fstype": "bcache", "uuid": "K2", ` +
				onCache + `}]`,
		},
		"bcache, not put together": {
			`"fstype": "bcache", "uuid": "K1"`, `"fstype": "bcache", "uuid": "K2"`,
		},
		"Stratis": {
			`"fstype": "stratis", "uuid": "S1"`, `"fstype": "stratis", "uuid": "S2"`,
		},
		"a whole copy of a disk of LVM": {
			`"fstype": "LVM2_member", "uuid": "V1"`, `"fstype": "LVM2_member", "uuid": "V1"`,
		},
		"the LVM of a virtual machine": {
			strings.ReplaceAll(onGuest, "GUEST", "fedora-guest"),
			strings.ReplaceAll(onGuest, "GUEST", "second-guest"),
		},
		"Storage Spaces": {
			strings.Replace(inSpaces, "PART", "nvme0n1p1", 1),
			strings.Replace(inSpaces, "PART", "sdy1", 1),
		},
		"dynamic disks": {
			strings.Replace(onDynamic, "PART", "nvme0n1p1", 1),
			strings.Replace(onDynamic, "PART", "sdy1", 1),
		},
		"a kind that nobody knows": {
			`"fstype": "new_member", "uuid": "N1", ` + onCache,
			`"fstype": "new_member", "uuid": "N2", ` + onCache,
		},
	} {
		for role, run := range everyRole() {
			tried := run(t, holds(held[0]), beside(t, held[1], held[1]))
			failure := fmt.Sprint(tried.failure)
			erased, kept, _ := strings.Cut(failure, loseAll)
			if !strings.Contains(erased, ": "+broken+"  Fast, 1.0 TB, NVMe SSD\n") ||
				strings.Contains(erased, "Twin") || strings.Contains(kept, "Fast") ||
				!strings.Contains(kept, "     serial number: SDY\n") ||
				!strings.Contains(kept, "     serial number: SDZ\n") {
				t.Errorf("for a %s, of %s, it says %q", role, kind, failure)
			}
			tried.checkWhole(t)
		}
	}
}

func TestNoRoleErasesADiskWhoseSetItCannotTell(t *testing.T) {
	t.Parallel()

	for role, run := range everyRole() {
		tried := run(t, holds(`"fstype": "LVM2_member"`), func(tried *attempt) {
			tried.fake.failing = "pvs"
		})
		if !errors.Is(tried.failure, errProgram) ||
			!strings.Contains(tried.failure.Error(), "list the groups of LVM: ask pvs: ") {
			t.Errorf("for a %s, it says %v", role, tried.failure)
		}
		tried.checkWhole(t)
	}
}

func TestInstallOfAWorkstationSaysWhichDisksLoseTheirFiles(t *testing.T) {
	t.Parallel()

	const way = "RAID, LVM, btrfs, ZFS or the like joined them, or one is a whole copy of" +
		" another. Copy\nelsewhere first what you need of those that stay, then unplug them, or" +
		" choose them too, up to two disks. To choose other disks, remove this file:\n  "
	for told, change := range map[string]func(tried *attempt){
		firstSet + loseAll + nextTwin + lastTwin: func(*attempt) {},
		firstSet + nextTwin + loseAll + lastTwin: chooseBoth,
	} {
		tried := install(t, holds(ofTheSet), beside(t, ofTheSet, ofTheSet), change)
		want := "check what the disks share: " + broken + told + way + tried.paths.Working +
			"/hosts/trial/host.nix" + leftUntouched
		if failure := fmt.Sprint(tried.failure); failure != want {
			t.Errorf("Install() = %q, want %q", failure, want)
		}
		tried.checkWhole(t)
	}
}

func TestEveryRoleGoesOnBesideTheVolumesOfLVMThatStay(t *testing.T) {
	t.Parallel()

	for name, kept := range map[string][2]string{
		"a whole copy": {
			`"fstype": "LVM2_member", "uuid": "V1"`, `"fstype": "LVM2_member", "uuid": "V1"`,
		},
		"a virtual machine": {strings.ReplaceAll(onGuest, "GUEST", "fedora-guest"), ""},
	} {
		for role, run := range everyRole() {
			tried := run(t, holds(`"fstype": "ext4"`), beside(t, kept[0], kept[1]))
			if tried.failure != nil || tried.says(notHere) {
				t.Errorf("for a %s beside %s, it says %v", role, name, tried.failure)
			}
		}
	}
}

func TestInstallErasesADiskThatSharesWithNoneThatStays(t *testing.T) {
	t.Parallel()

	for name, changes := range map[string][]func(tried *attempt){
		"a set of its own":           {holds(ofTheSet)},
		"another set beside":         {holds(ofTheSet), beside(t, ofAnother, ofAnother)},
		"a set of those that stay":   {beside(t, ofTheSet, ofTheSet)},
		"a set whose disks all go":   {holds(ofTheSet), beside(t, ofTheSet, ofAnother), chooseBoth},
		"no name for one that stays": {holds(ofTheSet), beside(t, ofAnother, "")},
	} {
		if tried := install(t, changes...); tried.failure != nil || !tried.ranOne("/format") {
			t.Errorf("with %s, Install() = %v", name, tried.failure)
		}
	}
}

func TestEveryRoleCountsThePartsOfASetThatAreNotHere(t *testing.T) {
	t.Parallel()

	for set, held := range map[string]string{
		`btrfs "FAMILY"`:              ofTheSet,
		`RAID "nas:store"`:            `"fstype": "linux_raid_member", "label": "nas:store", "uuid": "M1"`,
		`LVM "things"`:                `"fstype": "LVM2_member", "uuid": "V1"`,
		`ZFS "tank"`:                  `"fstype": "zfs_member", "label": "tank", "uuid": "7"`,
		`RAID "of a firmware"`:        `"fstype": "isw_raid_member", "label": "of a firmware"`,
		`bcachefs "pool"`:             `"fstype": "bcachefs", "label": "pool", "uuid": "C1"`,
		`bcache "slow"`:               `"fstype": "bcache", "label": "slow", "uuid": "K1"`,
		"stratis":                     `"fstype": "stratis", "uuid": "S1"`,
		`VMFS "store"`:                `"fstype": "VMFS_volume_member", "label": "store", "uuid": "F1"`,
		"Storage Spaces of Windows":   inSpaces,
		`dynamic disk of Windows "D"`: onDynamic,
	} {
		for parts, told := range map[int]string{
			1: "", 2: "1 of its 2 parts is missing", 4: "3 of its 4 parts are missing",
		} {
			switch {
			case regexp.MustCompile("^ZFS|firmware|^bcache|^stratis|^VMFS|Windows").MatchString(set):
				told = notHere + "  " + set + ": it does not say how many parts it has\n" + stopHere
			case told != "":
				told = notHere + "  " + set + ": " + told + "\n" + stopHere
			default:
			}
			for role, run := range everyRole() {
				run(t, holds(held), beside(t, "", ""), func(tried *attempt) {
					tried.partsOf("/dev/nvme0n1", parts)
				}).checkMissing(t, role+", "+set, told)
			}
		}
	}
}

func TestInstallSaysBothWhatIsMissingAndWhatIsLocked(t *testing.T) {
	t.Parallel()

	install(t, holds(ofTheSet), beside(t, behindLUKS, ""), func(tried *attempt) {
		tried.partsOf("/dev/nvme0n1", 2)
	}).checkMissing(t, "workstation", notHere+"  btrfs \"FAMILY\": 1 of its 2 parts is missing\n"+
		stopHere+lockedAway+"  Twin, ")
}

func TestInstallNamesTheMissingDisksThatTheSetNames(t *testing.T) {
	t.Parallel()

	install(t, holds(`"fstype": "LVM2_member", "uuid": "V1"`), func(tried *attempt) {
		tried.fake.answers[groupsAsked] = `{"report": [{"pv": [{"pv_name": "/dev/nvme0n1",
			"pv_uuid": "V1", "vg_uuid": "G1", "vg_name": "things", "pv_in_use": "used"}]}]}`
		tried.fake.answers[groupAsked+"G1"] = `{"report": [{"pv": [
			{"pv_name": "/dev/nvme0n1", "pv_uuid": "V1", "pv_count": "4", "pv_device_id": "S0"},
			{"pv_name": "[unknown]", "pv_missing": "missing", "pv_device_id": ""},
			{"pv_name": "[unknown]", "pv_missing": "missing", "pv_device_id": "S1"},
			{"pv_name": "[unknown]", "pv_missing": "missing", "pv_device_id": "S2"}
		]}]}`
	}).checkMissing(t, "workstation", notHere+
		"  LVM \"things\": 3 of its 4 parts are missing, S1, S2\n"+stopHere)
}

func TestInstallCountsAmongThePartsThoseOfEveryDiskToErase(t *testing.T) {
	t.Parallel()

	for parts, told := range map[int]string{
		2: "",
		3: notHere + "  btrfs \"FAMILY\": 1 of its 3 parts is missing\n" + stopHere,
	} {
		install(t, holds(ofTheSet), beside(t, ofTheSet, ""), chooseBoth, func(tried *attempt) {
			tried.partsOf("/dev/nvme0n1", parts)
			tried.partsOf("/dev/sdy", parts)
		}).checkMissing(t, "workstation, both", told)
	}
}

func TestNoRoleErasesADiskThatDoesNotSayHowManyPartsItsSetHas(t *testing.T) {
	t.Parallel()

	for role, run := range everyRole() {
		tried := run(t, holds(ofTheSet), func(tried *attempt) { tried.fake.failing = "btrfs " })
		if told := "ask /dev/nvme0n1 of its set: read its btrfs: "; !errors.Is(
			tried.failure, errProgram,
		) || !strings.Contains(tried.failure.Error(), told) {
			t.Errorf("for a %s, it says %v, want %q", role, tried.failure, told)
		}
		tried.checkWhole(t)
	}
}

func TestInstallLooksAgainAtWhatTheDisksShareBeforeTheErase(t *testing.T) {
	t.Parallel()

	roles := everyRole()
	for name, looks := range map[string]struct {
		run  func(t *testing.T, changes ...func(tried *attempt)) *attempt
		when func(change func(tried *attempt)) func(tried *attempt)
	}{
		"workstation, at the password": {roles["workstation"], atThePassword},
		"server, at the password":      {roles["server"], atThePassword},
		"server, at the passphrase":    {roles["server"], atThePassphrase},
		"cloud, at the password":       {roles["cloud"], atThePassword},
		"cloud, at the passphrase":     {roles["cloud"], atThePassphrase},
	} {
		tried := looks.run(t, holds(ofTheSet), looks.when(beside(t, ofTheSet, "")))
		if failure := withoutPlaces(fmt.Sprint(tried.failure)); !strings.HasPrefix(
			failure, "find the disks again: "+broken+"  Fast, ",
		) || !strings.Contains(failure, loseAll+nextTwin) {
			t.Errorf("for a %s, it says %q", name, failure)
		}
		tried.checkWhole(t)
	}
}

func TestInstallOfAServerSaysWhatItsStickIsMissing(t *testing.T) {
	t.Parallel()

	serve(t, func(tried *attempt) {
		tried.replace("lsblk", `"fstype": "vfat", "label": "PHOTOS"`,
			`"fstype": "zfs_member", "label": "tank", "uuid": "7"`)
	}).checkMissing(
		t, "server", notHere+"  ZFS \"tank\": it does not say how many parts it has\n"+stopHere,
	)
}

func TestEveryRoleNamesTheLockedFilesThatMayGoWithTheErased(t *testing.T) {
	t.Parallel()

	const (
		locked = "  Twin, 2.0 TB, SSD or hard disk\n     serial number: SDY\n" +
			"     holds now: locked files\n"
		open = `"fstype": "ext4"`
	)
	for role, run := range everyRole() {
		for _, test := range []struct {
			held [3]string
			told string
		}{
			{held: [3]string{behindLUKS, behindLUKS, open}, told: lockedAway + locked},
			{held: [3]string{behindHash, behindLUKS, open}, told: lockedAway + locked},
			{held: [3]string{behindLUKS, behindHash, open}, told: lockedAway + locked},
			{held: [3]string{behindLUKS, behindLUKS, behindLUKS}, told: lockedAway + locked +
				strings.Replace(locked, "SDY", "SDZ", 1)},
			{held: [3]string{ofTheSet, behindLUKS, open}, told: lockedAway + locked},
			{held: [3]string{behindLUKS, ofTheSet, open}, told: lockedAway +
				strings.Replace(locked, "locked files", `btrfs "FAMILY"`, 1)},
			{held: [3]string{ofTheSet, ofAnother, open}},
			{held: [3]string{behindLUKS, open, open}},
			{held: [3]string{open, behindLUKS, behindLUKS}},
		} {
			tried := run(t, holds(test.held[0]), beside(t, test.held[1], test.held[2]))
			if tried.failure != nil || tried.says("Locked files") != (test.told != "") ||
				!strings.Contains(tried.lastQuestion(), test.told) {
				t.Errorf(
					"for a %s, with %q, it ends in %v, and asks %q",
					role, test.held, tried.failure, tried.lastQuestion(),
				)
			}
		}
	}
}

func TestInstallOfAServerStopsWhenTheNameOfItsStickIsNoLongerItsOwn(t *testing.T) {
	t.Parallel()

	stick := "/dev/disk/by-id/ata-SDB"
	for name, change := range map[string]func(tried *attempt){
		"another has it too": func(tried *attempt) {
			beside(t, "", "")(tried)
			tried.fake.answers[udevadm+"/dev/sdy"] = "DEVLINKS=" + stick + "\n"
		},
		"it is gone": func(tried *attempt) {
			tried.replace("lsblk", `"name":"sdb"`, `"name":"sdy"`)
			tried.fake.answers[udevadm+"/dev/sdy"] = "DEVLINKS=\n"
		},
	} {
		tried := serve(t, holds(""), func(tried *attempt) {
			tried.fake.watch = func(run string) {
				if strings.HasPrefix(run, "nix store verify") {
					change(tried)
				}
			}
		})
		want := "find the disks again: no disk of this machine has, for itself alone, the name " +
			stick + leftUntouched
		if failure := fmt.Sprint(tried.failure); failure != want {
			t.Errorf("when %s, Install() = %q, want %q", name, failure, want)
		}
		tried.checkWhole(t)
	}
}

func TestInstallOfAServerShowsTheStickThatIsThereNow(t *testing.T) {
	t.Parallel()

	tried := serve(t, func(tried *attempt) {
		tried.fake.watch = func(run string) {
			if strings.HasPrefix(run, "nix store verify") {
				tried.replace("lsblk", "PHOTOS", "TAXES")
			}
		}
	})
	if asked := tried.lastQuestion(); tried.failure != nil ||
		!strings.Contains(asked, `holds now: vfat "TAXES"`) || strings.Contains(asked, "PHOTOS") {
		t.Errorf("Install() = %v, and asks %q", tried.failure, asked)
	}
}

func TestInstallForgetsTheLockedFilesOfADiskUnpluggedMeanwhile(t *testing.T) {
	t.Parallel()

	tried := install(t, holds(behindLUKS), func(tried *attempt) {
		alone := tried.fake.answers["lsblk"]
		beside(t, behindLUKS, "")(tried)
		tried.fake.watch = func(run string) {
			if strings.HasPrefix(run, "nix store verify") {
				tried.fake.answers["lsblk"] = alone
			}
		}
	})
	if tried.failure != nil || tried.says("Locked files") {
		t.Errorf("Install() = %v, and asks %q", tried.failure, tried.lastQuestion())
	}
}

func TestInstallOfAWorkstationAsksForTheWordInTheseWords(t *testing.T) {
	t.Parallel()

	for told, other := range map[string]string{
		"": `"fstype": "ext4"`,
		lockedAway + "  Twin, 2.0 TB, SSD or hard disk\n     serial number: SDY\n" +
			"     holds now: locked files\n": behindLUKS,
	} {
		tried := install(t, holds(behindLUKS), beside(t, other, ""))
		want := "\nEverything on these disks will be lost:\n  Fast, 1.0 TB, NVMe SSD\n" +
			"    /dev/disk/by-id/nvme-Fast_1\n" + told +
			"Type erase to go on, anything else to stop: "
		if asked := tried.lastQuestion(); tried.failure != nil || asked != want {
			t.Errorf("Install() = %v, and asks %q, want %q", tried.failure, asked, want)
		}
	}
}

// atThePassword changes the machine once the password is typed.
func atThePassword(change func(tried *attempt)) func(tried *attempt) {
	return func(tried *attempt) {
		tried.fake.watch = func(run string) {
			if strings.HasPrefix(run, "mkpasswd") {
				change(tried)
			}
		}
	}
}

// atThePassphrase changes the machine while a server asks the last group of the passphrase.
func atThePassphrase(change func(tried *attempt)) func(tried *attempt) {
	return func(tried *attempt) {
		types, asked := tried.human.types, 0
		tried.human.types = func(question string) string {
			var group int
			if _, scanErr := fmt.Sscanf(question, groupFormat, &group); scanErr == nil {
				asked++
				if asked == 2 {
					change(tried)
				}
			}

			return types(question)
		}
	}
}

func everyRole() map[string]func(t *testing.T, changes ...func(tried *attempt)) *attempt {
	return map[string]func(t *testing.T, changes ...func(tried *attempt)) *attempt{
		"workstation": install,
		"server":      serve,
		"cloud": func(t *testing.T, changes ...func(tried *attempt)) *attempt {
			t.Helper()

			return onCloud(t, (*Installation).Begin, changes...)
		},
	}
}

// holds makes the disk to erase hold this alone.
func holds(content string) func(tried *attempt) {
	return func(tried *attempt) {
		tried.relist(func(listed []map[string]any) []map[string]any {
			first := listed[slices.IndexFunc(listed, func(device map[string]any) bool {
				return device["name"] == "nvme0n1"
			})]
			delete(first, "children")
			first["path"] = "/dev/nvme0n1"
			maps.Copy(first, deviceOf(content))

			return listed
		})
		tried.partsOf("/dev/nvme0n1", 1)
	}
}

// partsOf makes a disk say that its btrfs, RAID or group of LVM has so many parts.
func (tried *attempt) partsOf(device string, parts int) {
	for ask, told := range map[string]string{
		"btrfs inspect-internal dump-super " + device: "num_devices\t\tPARTS\n" +
			"dev_item.uuid\t\tDEVICE\n",
		"mdadm --examine " + device: "   Raid Devices : PARTS\n" +
			"   Device Role : Active device 0\n",
		groupAsked + "G1": `{"report": [{"pv": [
			{"pv_name": "DEVICE", "pv_uuid": "V1", "pv_count": "PARTS"}]}]}`,
	} {
		tried.fake.answers[ask] = strings.NewReplacer(
			"PARTS", strconv.Itoa(parts), "DEVICE", device,
		).Replace(told)
	}
}

// beside plugs in two disks that differ by their number alone. The second has no name of its own.
func beside(t *testing.T, contents ...string) func(tried *attempt) {
	t.Helper()

	return func(tried *attempt) {
		plugIn(tried.system(t), path.Base(twinLink))
		for position, name := range []string{"sdy", "sdz"} {
			tried.partsOf("/dev/"+name, 1)
			added := deviceOf(
				`"name": "` + name + `", "path": "/dev/` + name + `", "type": "disk",
				"size": 2000398934016,
				"model": "Twin", ` + cmp.Or(
					contents[position],
					`"fstype": null`,
				),
			)
			tried.relist(func(listed []map[string]any) []map[string]any {
				return append(listed, added)
			})
		}
		tried.fake.answers[udevadm+"/dev/sdy"] = "DEVLINKS=" + twinLink + "\nID_SERIAL_SHORT=SDY\n"
		tried.fake.answers[udevadm+"/dev/sdz"] = "DEVLINKS=\nID_SERIAL_SHORT=SDZ\n"
		tried.fake.answers[groupsAsked] = `{"report": [{"pv": [
			{"pv_name": "/dev/nvme0n1", "pv_uuid": "V1", "vg_uuid": "G1", "vg_name": "things"},
			{"pv_name": "/dev/sdy1", "pv_uuid": "V2", "vg_uuid": "G1", "vg_name": "things"},
			{"pv_name": "/dev/sdy", "pv_uuid": "V1", "vg_uuid": "G1", "vg_name": "things"},
			{"pv_name": "/dev/sdz", "pv_uuid": "V1", "vg_uuid": "G1", "vg_name": "things"},
			{"pv_name": "/dev/mapper/fedora-guest", "pv_uuid": "V8", "vg_uuid": "G8"},
			{"pv_name": "/dev/mapper/second-guest", "pv_uuid": "V9", "vg_uuid": "G8"}
		]}]}`
	}
}

func chooseBoth(tried *attempt) {
	tried.replace("nix eval", `["/dev/disk/by-id/nvme-Fast_1"]`,
		`["/dev/disk/by-id/nvme-Fast_1","`+twinLink+`"]`)
}

func deviceOf(content string) map[string]any {
	var device map[string]any
	if decodeErr := json.Unmarshal([]byte("{"+content+"}"), &device); decodeErr != nil {
		panic(decodeErr)
	}

	return device
}

func (tried *attempt) relist(change func(listed []map[string]any) []map[string]any) {
	var listing map[string][]map[string]any
	decodeErr := json.Unmarshal([]byte(tried.fake.answers["lsblk"]), &listing)
	if decodeErr != nil {
		panic(decodeErr)
	}
	listing["blockdevices"] = change(listing["blockdevices"])
	encoded, encodeErr := json.Marshal(listing)
	if encodeErr != nil {
		panic(encodeErr)
	}
	tried.fake.answers["lsblk"] = string(encoded)
}

func (tried *attempt) lastQuestion() string {
	asked := slices.DeleteFunc(slices.Clone(tried.human.said), func(said string) bool {
		return !strings.Contains(said, "\nType ") && !strings.HasPrefix(said, "\nEverything on")
	})
	if len(asked) == 0 {
		return ""
	}

	return withoutPlaces(asked[len(asked)-1])
}

// withoutPlaces leaves out the place of a disk, which a cloud server alone tells.
func withoutPlaces(said string) string {
	return regexp.MustCompile(` {5}place: .*\n`).ReplaceAllString(said, "")
}

func (tried *attempt) checkMissing(t *testing.T, where, told string) {
	t.Helper()

	asked := tried.lastQuestion()
	if tried.failure != nil || !strings.Contains(asked, told) ||
		strings.Contains(asked, notHere) != (told != "") {
		t.Errorf("for a %s, it ends in %v, and asks %q, want %q", where, tried.failure, asked, told)
	}
}

func (tried *attempt) checkWhole(t *testing.T) {
	t.Helper()

	if errors.Is(tried.failure, ErrBegun) || tried.ranOne("/format") || tried.ranOne("env ") ||
		tried.ranOne("sfdisk ") {
		t.Errorf("it ended in %v, and erased a disk: %q", tried.failure, tried.fake.ran)
	}
}
