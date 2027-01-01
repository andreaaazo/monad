// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package installation

import (
	"os"
	"testing"

	"github.com/andreaaazo/monad/monados/installer/program/internal/layout"
)

const awaySaid = `A disk of the server is out, and may still let them in. So the stick of the key
gets a new key, and that disk starts alone only with the recovery passphrase, the one of the day it
went out if you changed it since, or with a copy of the stick as it is now: destroy any copy. No
other key opens the disks in use any more.
`

func TestRepairNamesEachDiskThatIsOut(t *testing.T) {
	t.Parallel()

	for name, change := range out(t) {
		server := losing(t, change)
		if server.failure != nil {
			t.Fatal(server.failure)
		}
		server.checkSaid(t, []string{"OUT:\n  " + name + "\n" + awaySaid + "Type repair"})
	}
}

func TestRepairNamesNoDiskThatIsHere(t *testing.T) {
	t.Parallel()

	for name, change := range here(t) {
		server := losing(t, change)
		if server.failure != nil || server.says("OUT:") {
			t.Errorf("%s: Repair() = %v, and says %q", name, server.failure, server.human.said)
		}
	}
}

func out(t *testing.T) map[string]func(server *owned) {
	t.Helper()

	return map[string]func(server *owned){
		"disk 2: nvme-Quick_2, not here": func(server *owned) {
			server.unplug()
		},
		"disk 2: Quick, 1.0 TB, NVMe SSD, nvme-Quick_2": func(server *owned) {
			server.replace(examineSlow, "110\nArray State : AA", "120\nArray State : A.")
			server.finds(systemParts, "sda2")
		},
		"disk 3: ata-Large_3, not here": func(server *owned) { server.addThird(t) },
		"disk 3: Large, 1.0 TB, SSD or hard disk, ata-Large_3": func(server *owned) {
			server.addThird(t)
			server.plugThird("spare")
			server.fake.refusing = "--examine /dev/mapper/part-sdc2"
		},
		"disk 3: Blank, 1.0 TB, SSD or hard disk, ata-Large_3": func(server *owned) {
			server.addThird(t)
			server.plugThird("spare")
			server.replace("lsblk", "system-2", "unknown")
			server.replace("lsblk", `"Large"`, `"Blank"`)
		},
	}
}

func here(t *testing.T) map[string]func(server *owned) {
	t.Helper()

	return map[string]func(server *owned){
		"no key leaves": func(server *owned) {
			server.lets(oldOne, "K")
			server.unplug()
		},
		"each disk is here": func(*owned) {},
		"a spare is here": func(server *owned) {
			server.addThird(t)
			server.plugThird("spare")
		},
	}
}

func (machine *owned) addThird(t *testing.T) {
	t.Helper()

	linkErr := os.Symlink(oldOne, machine.paths.Target+bootRoots+"/2-a")
	if linkErr != nil {
		t.Fatal(linkErr)
	}
	machine.decide(t, func(decided *plan) {
		held := decided.Server.Layout
		held.Disks = append(
			held.Disks,
			layout.Disk{Device: "/dev/disk/by-id/ata-Large_3", Set: "large"},
		)
	})
}

func (machine *owned) unplug() {
	machine.replace("lsblk", `"nvme0n1", "type": "disk"`, `"nvme0n1", "type": "rom"`)
}

func (machine *owned) plugThird(role string) {
	machine.replace("lsblk", `{"blockdevices": [`, `{"blockdevices": [
		{"name": "sdc", "type": "disk", "size": 1000204886016, "model": "Large", "children": [
			{"name": "sdc2", "partlabel": "system-2", "fstype": "DM_integrity"}]},`)
	machine.fake.answers[udevadm+"/dev/sdc"] = "DEVLINKS=/dev/disk/by-id/ata-Large_3\n"
	machine.fake.answers["mdadm --examine /dev/mapper/part-sdc2"] = "Array UUID : a\n" +
		"Update Time : Sat Dec 26 21:47:24 2026\nEvents : 110\nArray State : AAA ('A')\n" +
		"Device Role : " + role + "\n"
}

func losing(t *testing.T, change func(server *owned)) *owned {
	t.Helper()

	return mending(t, func(server *owned) {
		server.lets(oldOne, "L")
		server.decide(t, func(decided *plan) { decided.Server.Layout.Stick = stickNumber })
		change(server)
	})
}
