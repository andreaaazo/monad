// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Names and fixtures are the specification.
package main

const (
	addKey    = "typed | cryptsetup luksAddKey /disk/e-part3 -"
	addLarge  = "btrfs device add /dev/mapper/large-4 /persist/large"
	addFast   = "mdadm /dev/md_fast --add-spare /dev/dm-9"
	addSystem = "mdadm /dev/md_system --add-spare /dev/dm-8"
	askKey    = "systemd-ask-password -n --timeout=0 Recovery passphrase of this server:"
	closeFast = "dmsetup remove --retry integrity-fast-4"
	convert   = "btrfs balance start -mconvert=raid1c3,soft /persist/large"
	disks     = `{"disks": [{"start": "/boot/esp-0"}, {"device": "/disk/e",
		"table": "--new=2", "start": "/boot/esp-4", "partitions": {"esp": "/disk/e-part1"},
		"format": ["make e"]}], "systemSize"`
	growFast   = "mdadm --grow /dev/md_fast --raid-devices=3"
	growSystem = "mdadm --grow /dev/md_system --raid-devices=3"
	largest    = "Partition size: 256000 sectors (1000.0 MiB)\n"
	keyOpens   = "typed | cryptsetup open --test-passphrase --key-file=- /dev/md_system"
	nameE      = "read | systemd-escape --path --template=systemd-fsck@.service /disk/e-part1"
	newFast    = "sys/block/md_fast/md/dev-dm-9/"
	newSystem  = "sys/block/md_system/md/dev-dm-8/"
	newLarge   = btrfs + "devices/dm-9"
	mountE     = "systemctl start /boot/esp-4"
	reload     = "systemctl daemon-reload"
	partitions = "sgdisk --new=2 /disk/e"
	mark       = "\xfc\x4e\x2b\xa9"
	leftOut    = "integrity-system-4 was left out of md_system, and may hold writes that it " +
		"lacks: restart, and if it stays out monad-disks status says what to do\n"
	readable   = "monad-disk-readable /disk/e"
	readFast   = "monad-disk-readable /dev/dm-9"
	readSystem = "monad-disk-readable /dev/dm-8"
	relocated  = "Done, had to relocate 3 out of 5 chunks\n"
	signatures = "wipefs --noheadings --output TYPE /disk/e"
	stopE      = "systemctl stop /boot/esp-4 systemd-fsck@e.service"
	spreadData = "btrfs balance start -d /persist/large"
	asksTrial  = "read | /run/booted-system/sw/bin/monad-boot stays"
	takeFast   = "mdadm /dev/md_fast --remove /dev/dm-9"
	tryFast    = "sgdisk --pretend --new=2 --info=3 /disk/e"
	trySystem  = "sgdisk --pretend --new=2 --info=2 /disk/e"
	unreadLeg  = "/disk/e-part2, of md_system, cannot be read, and nothing was written to it: " +
		"a step failed\n"
	toFinish = "\nthis run has ended its copies, but the start partition of the new disk is " +
		"not mounted: run sudo systemctl daemon-reload && sudo " + mountE + "\n" +
		"Keep any disk it replaces until monad-disks status exits 0\n"
	warning = "A monadOS from before /disk/e was declared starts without it: an older one of the " +
		"start menu, or one that nh writes once you type monad-boot without. The data of its " +
		"sets may stay unmounted, as its monad-disks status says: they are still there. To go " +
		"back, when nh brought the older one, run nh os test on the commit that declares the " +
		"disk, then nh os switch over a new connection from another machine; then sudo " +
		"systemctl reboot, and choose nothing in the menu. The disk enters its sets again by " +
		"itself, which can take hours; if status still names it, see monad-disks --help.\n"
)
