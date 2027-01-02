## monad\.audio\.enable

Whether to enable the sound: cards, microphones and Bluetooth headphones, with volumes that survive a reboot for the person of ` monad.users ` only\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/audio/options\.nix](../modules/audio/options.nix)



## monad\.audio\.mode



What the sound card favours: ` fast ` keeps it awake after the first sound, so the next one starts at once, ` saving ` lets it sleep after 5 seconds of silence; on mains, ` monad.power ` keeps that of many recent laptops awake\. Microphones and Bluetooth headphones always sleep\.



*Type:*
one of “fast”, “saving”

*Declared by:*
 - [modules/audio/options\.nix](../modules/audio/options.nix)



## monad\.awake\.enable



Whether to enable a machine that never sleeps, whoever asks: a lid, a key or a program\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/awake/options\.nix](../modules/awake/options.nix)



## monad\.bluetooth\.enable



Whether to enable Bluetooth, with pairings that survive a reboot\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/bluetooth/options\.nix](../modules/bluetooth/options.nix)



## monad\.bluetooth\.mode



What the Bluetooth adapter favours: ` fast ` listens every 0\.16 seconds for a paired device that comes back, ` saving ` every 1\.28\. A change is applied at the next boot\.



*Type:*
one of “fast”, “saving”

*Declared by:*
 - [modules/bluetooth/options\.nix](../modules/bluetooth/options.nix)



## monad\.boot\.enable



Whether to enable the start of the machine: GRUB, signed by keys of the machine kept under monad\.persistence\.root (so monad\.persistence must be on), with one firmware entry monadOS, which finds Windows on another disk while Secure Boot is off, then Plymouth, which asks for the passphrase of the disk\. On a server, by ` server `, the same signed GRUB on each disk, with no Plymouth\. On every machine, no account but root can hold back a switch, and what a power cut or a full start partition left there, as ` FSCK0000.REC `, is deleted before the next one\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/boot/options\.nix](../modules/boot/options.nix)



## monad\.boot\.keys



Where the keys that sign GRUB live, readable by root only: sbctl’s under ` keys/ ` with its ` GUID `, GnuPG’s under ` gnupg/ `, and its public half as ` grub.pub `\. The installer makes them and adds them to the firmware; each switch signs with them, and ` sbctl ` finds them through ` /etc/sbctl/sbctl.conf `\.



*Type:*
absolute path not in the Nix store *(read only)*



*Default:*

```nix
"${config.monad.persistence.root}/keys/sbctl"
```

*Declared by:*
 - [modules/boot/options\.nix](../modules/boot/options.nix)



## monad\.boot\.program



The command ` monad-boot ` of this version, for what asks it whether an update is open, as ` monad.disks.startProgram ` does: ` left-to-type ` answers any account with ` nothing `, ` restart ` or ` command `, what an update still asks for\. Set with ` server `\.



*Type:*
absolute path *(read only)*

*Declared by:*
 - [modules/boot/options\.nix](../modules/boot/options.nix)



## monad\.boot\.server



The start of a server, from any of its disks\. Each switch writes the new version, signed, on every disk, beside the one before; a disk that is missing, fails, or whose copy of the system has stopped or goes on is named, left out, and loses its firmware entry\. Back, it takes that version from another disk at the next start of the machine, and a blank one in its place as soon as ` monad-disks ` mounts it, once its copy of the system is whole; so does what is damaged at the next start\. A version this system never wrote, and a start partition that cannot be read, are named by the failed unit ` monad-boot-align-<n> `, and left alone until a switch writes over them, once the copy of the system on that disk is whole\. GRUB lists each version once, starts the newest of the disks that started last, and goes on to the next copy when one does not load\. With more than one disk, its last entry starts from the files of one, for that start alone: the next one goes back to the others, and ` monad-disks status ` says so\. Before the disks open, a start that fails and a panic restart the machine; a wrong passphrase is asked again, with no limit\. Once they are open, a start that fails stops it, with what to do on the screen, off the network, and so does a panic; a version on trial instead goes back to the one before\. After it no failure waits at a console: what failed is left out, and a panic restarts the machine again, but not after three starts in a row that ended with no shutdown, a power cut too, each within an hour: then a panic stops it, until it has worked for an hour or is shut down\. Each disk starts the machine by UEFI and by BIOS, the older of the two ways, so that it starts in another PC too; one with sectors of 4096 bytes starts by UEFI alone\. BIOS loads GRUB from the room between the table of the disk and its first partition: a switch refuses a disk that has a partition there, unless its type is EF02\. When UEFI started the server, what fails there is named, and the disk takes the version\. Started by BIOS, the machine has no firmware entry and no Secure Boot: nothing checks what is on the disk before it runs\. The command ` kexec `, which starts a kernel past the menu, its signatures and the way back, is not installed\. The start asks nothing of a TPM, even when the machine has one\. Not set, the machine starts from one partition, with the menu of NixOS\.



*Type:*
submodule

*Declared by:*
 - [modules/boot/options\.nix](../modules/boot/options.nix)



## monad\.boot\.server\.choice



File that holds ` menu ` when a person chose in the menu the disks this start runs from, as ` monad.disks.startChoice ` does: then the next start goes back to the others\. With ` kept `, those disks take the next starts too\. Null, no start is taken as chosen\.



*Type:*
null or absolute path



*Default:*

```nix
null
```

*Declared by:*
 - [modules/boot/options\.nix](../modules/boot/options.nix)



## monad\.boot\.server\.disksProgram



Program that names the disks in use which a version does not declare, as ` monad.disks.program ` does, asked before each write\. Null, as in the cloud, says that the server has no sets of disks, and no version lacks one\.



*Type:*
null or absolute path

*Declared by:*
 - [modules/boot/options\.nix](../modules/boot/options.nix)



## monad\.boot\.server\.menu



How many seconds the menu waits before the newest version starts\. The version that started writes the next one: a change is seen from the version after\.



*Type:*
unsigned integer, meaning >=0

*Declared by:*
 - [modules/boot/options\.nix](../modules/boot/options.nix)



## monad\.boot\.server\.minutes



How many minutes a version may run with no switch writing it on a disk, as ` nh os test ` leaves it, and how many a switch may last, or up to 30 seconds more\. Past them a process of the version that started, which no switch touches, takes the server back, as ` wayBack ` says, once what a switch or a ` confirm ` is writing on the disks ends, or after as many minutes more\. It never does for the version that started: when that one is broken too, the server stays as it is\. Started from an older entry of the menu, switch to that version before you test another, or the newest comes back\. A switch writes for good the version that started and one written for good since\. It writes on trial one that runs while that process lives, asked by the ` sudo ` of a connection opened from another machine since it runs: type ` nh os test `, then ` nh os switch ` over a new connection, which ` --target-host ` opens by itself\. A root shell already open is refused\. A version on trial starts once, at the next restart, and the one before starts again after it: so type ` sudo systemctl reboot `, then, over a new connection and within these minutes, the ` sudo monad-boot confirm ` that you read as you enter, and it is written for good\. Not confirmed, or when its start does not end within these minutes, panics or loses its power, the version before is back with nobody there\. Only the start goes back, never the data: a service whose format the new version changed may not read what it finds\. Each step ends with the next command, who enters reads it until none is left, and ` sudo monad-boot status ` says it again\. ` nh os boot `, ` nh os rollback ` and ` nixos-rebuild switch ` are refused until it runs, and ` nh os boot --install-bootloader ` writes for good with no check\. A version that does not declare a disk in use is refused too, the one that started included, and the disk named: ` sudo monad-boot without <disk> ` lets the next one written lack it\. When the disks in use do not read, a switch says so and goes on\. A unit that fails with the new version, and did not before, is refused and named; one that failed before does not count, nor does a mount whose disk is missing\. From another machine ` nh ` still ends in error for both, though the version is written, unless you type ` --continue-on-activation-failure `\. ` journalctl --identifier=monad-guard ` says what it did\.



*Type:*
integer between 1 and 65535 (both inclusive)



*Default:*

```nix
10
```

*Declared by:*
 - [modules/boot/options\.nix](../modules/boot/options.nix)



## monad\.boot\.server\.partitions



Where the EFI system partition of each disk is mounted, in the order of the disks: the one in place ` <n> `, from 0, has the firmware entry ` monadOS <n> `\. Each is the first partition of its disk, where GRUB looks for it\.



*Type:*
non-empty (list of absolute path not in the Nix store)



*Example:*

```nix
[
  "/boot/esp-0"
  "/boot/esp-1"
]
```

*Declared by:*
 - [modules/boot/options\.nix](../modules/boot/options.nix)



## monad\.boot\.server\.wayBack



How the server leaves a version that nobody confirms within ` minutes `\. ` restart ` restarts it into the newest version on its disks, and forces it when systemd does not in 31 minutes\. ` switch ` is for a server whose restart waits for a person, as one that asks for a passphrase: of the versions that ran since the start and were not left this way, the last one written for good, or else the one that started, or the one before a trial, runs again in place of the other, and nothing restarts\. The next restart starts the last one written, even if it never ran\. The kernel of the version left stays until you restart the server\. A switch that lasts longer is killed first\. A way back that does not reach its end is tried again after as many minutes, never by a restart\. A version on trial has these minutes to start, from the moment its encrypted disk opens, and as many to be confirmed, from when it runs\. When no system runs by the end of the first, the server restarts, since nothing is there to switch\.



*Type:*
one of “restart”, “switch”



*Default:*

```nix
"restart"
```

*Declared by:*
 - [modules/boot/options\.nix](../modules/boot/options.nix)



## monad\.boot\.startNotes



File where the start of a server says what ` monad.disks.startNotes ` asks, once a disk that runs has its turn in the menu\.



*Type:*
absolute path *(read only)*



*Default:*

```nix
"/run/monad-boot-start/notes"
```

*Declared by:*
 - [modules/boot/options\.nix](../modules/boot/options.nix)



## monad\.boot\.versions



How many versions each disk that starts the machine holds, for what cleans the store\. Null when another boot loader starts it\.



*Type:*
null or (positive integer, meaning >0) *(read only)*



*Default:*
2 on a server, ` boot.loader.grub.configurationLimit ` with the GRUB of NixOS, else null

*Declared by:*
 - [modules/boot/options\.nix](../modules/boot/options.nix)



## monad\.desktop\.enable



Whether to enable the desktop, without the settings of the person who uses it\. It starts with the login of the first console, which ` monad.home ` sets\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/desktop/options\.nix](../modules/desktop/options.nix)



## monad\.desktop\.compositor



Program that draws the desktop and places the windows\. Only one is installed\.



*Type:*
value “hyprland” (singular enum)

*Declared by:*
 - [modules/desktop/options\.nix](../modules/desktop/options.nix)



## monad\.disks\.enable



Whether to enable the disk layout, built by disko\. No layout has a bcache: a disk that says it is part of one is not joined by itself\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.arrays



The program that says which copies of an array may start together, by the superblock of each, and refuses when one of them may hold what the others lack\. The start of a server asks it, and so does the installer before it opens the disks of one\.



*Type:*
absolute path *(read only)*



*Default:*
` monad-arrays ` of ` modules/disks/program `

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.battery



Whether the machine has a battery: a ` BAT* ` in ` /sys/class/power_supply `\.



*Type:*
boolean

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.bulk



Second disk, under ` /persist/bulk `, or ` null `\. The boot never waits for it\.



*Type:*
null or (submodule)

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.bulk\.device



Path of the whole disk in ` /dev/disk/by-id `, by its name with the model and the serial number, if it has one\.



*Type:*
path of a whole disk in /dev/disk/by-id, not of a partition, and not by the number of its maker (nvme-eui\., nvme-uuid\., wwn-), which equal disks can share



*Example:*

```nix
"/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X"
```

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.bulk\.holds



What the disk holds besides the system, each in a subvolume at ` /persist/<dir> `, or ` /persist/bulk/<dir> ` on the bulk disk:

 - ` ai `: local models, in ` models `\.
 - ` data `: media, archives and backups, in ` data `\.
 - ` gaming `: games, in ` gaming `\.
 - ` vms `: VM images and databases, in ` vms `, without copy-on-write\.

At each start every folder, not what is in it, is given to the person who uses the machine, or left as it is without ` monad.users `\.



*Type:*
non-empty (list of (one of “ai”, “data”, “gaming”, “vms”)), each at most once

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.bulk\.type



Kind of disk: ` nvme `, as each disk whose name starts with ` nvme- `; ` ssd ` for a SATA or USB SSD or eMMC; ` hdd ` for a rotational disk\.



*Type:*
one of “nvme”, “ssd”, “hdd”

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.data



Mount point of each data set of a server, for the ` RequiresMountsFor ` of the services that use it: a set whose disk is missing stays unmounted\.



*Type:*
attribute set of absolute path *(read only)*



*Default:*

```nix
{ }
```

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.hibernation



Whether to add a swap file twice as large as the RAM, to hibernate to\. The system also swaps to it when the RAM is full\.



*Type:*
boolean

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.main



System disk\.



*Type:*
submodule

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.main\.device



Path of the whole disk in ` /dev/disk/by-id `, by its name with the model and the serial number, if it has one\.



*Type:*
path of a whole disk in /dev/disk/by-id, not of a partition, and not by the number of its maker (nvme-eui\., nvme-uuid\., wwn-), which equal disks can share



*Example:*

```nix
"/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X"
```

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.main\.holds



What the disk holds besides the system, each in a subvolume at ` /persist/<dir> `, or ` /persist/bulk/<dir> ` on the bulk disk:

 - ` ai `: local models, in ` models `\.
 - ` data `: media, archives and backups, in ` data `\.
 - ` gaming `: games, in ` gaming `\.
 - ` vms `: VM images and databases, in ` vms `, without copy-on-write\.

At each start every folder, not what is in it, is given to the person who uses the machine, or left as it is without ` monad.users `\.



*Type:*
list of (one of “ai”, “data”, “gaming”, “vms”), each at most once

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.main\.type



Kind of disk: ` nvme `, as each disk whose name starts with ` nvme- `; ` ssd ` for a SATA or USB SSD or eMMC; ` hdd ` for a rotational disk\.



*Type:*
one of “nvme”, “ssd”, “hdd”

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.program



The command ` monad-disks ` of this version, for what asks it which disks in use another version does not declare, as ` monad.boot.server.disksProgram ` does\. Null without ` server `, whose disks alone are in sets\.



*Type:*
null or absolute path *(read only)*



*Default:*
` monad-disks ` of ` modules/disks/program ` with ` server `, else null

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.readable



The program that reads both ends of each device given to it, and stops with the reason when one does not answer: a device counts as blank only after it\. The format runs it before its first write, and the installer before it asks to erase\.



*Type:*
package *(read only)*



*Default:*
the program of ` modules/disks/readable.nix `

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.reservedSize



What the layout takes on the main disk before any file, in MiB: ` /boot ` and the swap file\. The installer refuses a disk that has no room for it and for the system\.



*Type:*
positive integer, meaning >0 *(read only)*

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.server



Disks of a server: the system on md RAID1 over dm-integrity, the fast data, and the large data\. Not with ` main `\. Who enters reads which of them are not whole, which disk of a whole one gave blocks that did not read since the last monthly check began, and that the key stick is gone or did not open the system when it was last tried\. ` monad-disks status `, for any account, says the same, when the stick last opened the system, and whether each of them is whole, names the disk that is not, or whose start partition is not mounted, and says when the monthly scrub last read its btrfs whole and, on md, when the monthly check last read both copies\. When disks ran one without the other, it says which of them this start took, why, when each was last written, and how to look at the others\. ` sudo monad-disks keep <disk> `, for a disk in use, then erases for good what was set aside of its sets: it first reads, for hours on a large disk, all that the disks in use hold, stops when a file does not read, and erases once ` erase ` is typed\. ` sudo monad-disks join <disk> ` formats a blank disk, declared and deployed before, and adds it to its sets, in use; for one of a btrfs set it asks the recovery passphrase and spreads the data on it\. It makes no new set\. ` sudo monad-disks replace <old> <new> ` gives a blank disk, declared in the place of a dead one and deployed, the copies that the dead one held; the data stay in use, or come back if a reboot left them unmounted\. When the server stops in the middle, its next start goes on with the copies by itself, once the new disk is formatted; before that, the same command formats it again\. A btrfs with no room for the copy stops it; one with no room for two copies of all it holds keeps the new disk and gives the data back, but it ends in error\. Both say how to make room\. A disk that was away while another one ran comes back by itself, to its place too when a spare took it, once every block that the system in use holds was read: ` monad-disks status ` says how much is left\. When a block does not read, its copy of the system stays out, as it may be the last good one, and ` monad-disks status ` says how to put the file back: leave the disk connected, as its fast data may be in use\. So a server of two disks or more takes no swap file\. ` join ` and ` replace ` end by mounting the start partition of the disk, or in error when it does not mount; right after a start, ` replace ` may ask to try again in a minute\. While one of them, ` keep ` or ` stick ` runs, no update starts, but one to a monadOS from before this check, and neither starts during an update: the second stops at once and names the first\. A monadOS from before the disk was declared, from the start menu, starts without it and may leave the data of its sets unmounted: they are still there, and come back once the newer one starts again\. ` nh os rollback ` and ` nh os switch ` refuse to write one, as ` monad.boot.server ` says\.



*Type:*
submodule

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.server\.disks



The disks, in their order at format: disk ` <n> ` holds the partitions ` esp-<n> `, ` system-<n> ` and ` data-<n> `, and the partner ` partner-<n> `\. A new disk is added at the end\. With one disk alone, its death loses everything\.



*Type:*
non-empty (list of (submodule))

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.server\.disks\.\*\.device



Path of the whole disk in ` /dev/disk/by-id `, by its name with the model and the serial number, if it has one\.



*Type:*
path of a whole disk in /dev/disk/by-id, not of a partition, and not by the number of its maker (nvme-eui\., nvme-uuid\., wwn-), which equal disks can share



*Example:*

```nix
"/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X"
```

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.server\.disks\.\*\.set



Which data the partition ` data-<n> ` of the disk holds:

 - ` fast `: services, builds and games, at ` /persist/fast `\. Disks of one kind: the fastest at format, or one slower and larger, whose partner is faster\.
 - ` large `: archives, at ` /persist/large `, on two disks or more\. Each block has two copies: the space is half of the disks, or the sum of the others when one is larger than all of them\.
 - ` none `: nothing, until a second disk makes the large data with it\.

The system is mirrored on the ` fast ` disks and on the partner\. Every other disk holds a spare of it, which takes the place of a disk that dies\.



*Type:*
one of “fast”, “large”, “none”

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.server\.disks\.\*\.type



Kind of disk: ` nvme `, as each disk whose name starts with ` nvme- `; ` ssd ` for a SATA or USB SSD or eMMC; ` hdd ` for a rotational disk\.



*Type:*
one of “nvme”, “ssd”, “hdd”

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.server\.fastStack



How the fast data were formatted, which a disk that joins keeps: ` md `, RAID1 over dm-integrity under LUKS and btrfs; ` btrfs `, RAID1 of btrfs over LUKS on each disk\.



*Type:*
one of “md”, “btrfs”

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.server\.partner



Disk that mirrors a lone ` fast ` disk, for the system and the fast data, or ` null `\. Each write waits for both, and reads come from the faster of the two\.



*Type:*
null or (submodule)

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.server\.partner\.device



Path of the partner, as in ` disks `, where it is out of ` fast ` and of another kind\.



*Type:*
path of a whole disk in /dev/disk/by-id, not of a partition, and not by the number of its maker (nvme-eui\., nvme-uuid\., wwn-), which equal disks can share



*Example:*

```nix
"/dev/disk/by-id/ata-WDC_WD40EFPX-68C6CN0_WD-WX12D3000000"
```

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.server\.partner\.size



Size of ` partner-<n> `, the copy of the fast data on the partner, in MiB\. It is at least that of ` data-<n> ` on the fast disk, or the format may stop\. The rest of the partner is its own ` data-<n> `\. The fast disk leaves its last 64 MiB free, so a disk of the same size, or a few MiB smaller, holds the copy\.



*Type:*
positive integer, meaning >0

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.server\.stick



PARTUUID of the GPT partition of the USB stick whose first 4096 bytes unlock the system\. Without the stick, the boot asks for the recovery passphrase\. Each month the server tries the stick, without a write, and ` monad-disks status ` says when it is gone or does not open\. When it breaks, ` sudo monad-disks stick <USB stick> `, on the server in use, makes another one with this same name: it asks the recovery passphrase, and erases the stick once ` erase ` is typed\. Then it says how many older keys still open the system, and closes them once ` close ` is typed: from then on only this stick and the recovery passphrase open the disks in use, with no way back\. Without that word the older sticks still open them, and the same command, with the new stick, asks again\.



*Type:*
string matching the pattern \[0-9a-f]{8}-(\[0-9a-f]{4}-){3}\[0-9a-f]{12}

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.server\.systemSize



Size of the member of the system on each disk, in MiB: 512 is the least tried, and the installer gives 24 GiB or more\. The rest of the disk, after its ESP, holds its data\. With ` fastStack = "md" `, an old disk of the fast data comes back by itself only while 1 GiB of the system is free\.



*Type:*
integer of 512 or more

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.startChoice



File where the start of a server says why it runs from these disks and not from the others: ` menu `, a person chose them; ` version `, they hold the version that started; ` latest `, they wrote last; ` mdadm `, it could not judge them, or start those it chose, and mdadm shows these written last; ` alone `, the disks written after them did not start; ` kept `, ` sudo monad-disks keep ` erased the others since\.



*Type:*
absolute path *(read only)*



*Default:*

```nix
"/run/monad-disks-start"
```

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.startNotes



File where what starts the machine says, a line each, what ` monad-disks status ` cannot see of a start, as ` monad.boot.startNotes ` does\. Once it is there, that start is judged\. ` noted `: the choice made in the menu is for this start alone\. ` kept `: the disks kept by ` sudo monad-disks keep ` take the next starts too\. ` clock <seconds> `: this start had lost the time, for a disk or a version of that time, in seconds since 1970, was there before\. ` undated <mount point> `: the last start from the disk of that start partition had lost it too\. Null, the status says nothing of the clock\.



*Type:*
null or absolute path



*Default:*

```nix
null
```



*Example:*

```nix
"/run/monad-boot-start/notes"
```

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.startPartitions



Mount point of the EFI system partition of each disk that starts the machine, in the order of the disks, for ` monad.boot.server.partitions `\. Each is the first partition of its disk\.



*Type:*
non-empty (list of absolute path) *(read only)*

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.startProgram



Program of what starts a server, as ` monad.boot.program `, which says whether an update is open\. Asked ` left-to-type `, it answers any account with one word: with any but ` nothing `, and when it does not answer, ` monad-disks status ` names no restart before its command\. Asked ` stays ` by root, it fails with 65 while a restart may start another version, and then no disk enters; when no disk that is here would start another, one enters, as it may be the only way on\. A server that declares ` server ` and sets none does not build\.



*Type:*
absolute path

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.virtual



Path of the one disk of a virtual machine at a provider, in ` /dev/disk/by-path `, by its place and not by a name that holds the number of the machine\. The format alone reads it: an installed machine finds its partitions by their labels, wherever the provider moves the disk\. Not with ` main ` or ` server `\. Everything but the start is encrypted, and at each start the passphrase is asked on the screen of the machine, with no limit of time or of wrong ones\. The format reads it from ` /tmp/recovery `, 64 letters of ` cbdefghijklnrtuv ` and nothing after them, and stops before it writes when they are not that\. Nothing else opens the disk: lost, all it holds is gone\. The disk is never told which of the encrypted space is free, so a copy of it does not show it either\. Made larger at the provider, its new space is there after the next restart, for good: it never gets smaller again\.



*Type:*
path of a whole disk in /dev/disk/by-path, by its place on the PCI bus, which holds no number or address of its machine



*Example:*

```nix
"/dev/disk/by-path/pci-0000:00:05.0-scsi-0:0:0:0"
```

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.firmware\.enable



Whether to enable the firmware of PCs only, without the one of ARM chips, AI cards for servers and network switches, without NVIDIA’s 535\.113\.01, which nouveau reads only when its 570\.144 is missing, and without what NixOS adds for a laptop camera on an IPU6, part of which is unfree\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/firmware/options\.nix](../modules/firmware/options.nix)



## monad\.firmware\.server\.enable



Whether to enable the firmware that a server can use, without the rest, on a real machine: most cards and USB adapters for Wi-Fi, Bluetooth, sound or TV that ask for a firmware do not work\. It needs ` monad.firmware.enable `\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/firmware/options\.nix](../modules/firmware/options.nix)



## monad\.folder\.enable



Whether to enable the history of ` monad.nix.repository `, the folder of the owner’s machines and people, for the person of ` monad.users `\. Each minute the machine signs what changed there, with a key of its own, and keeps it in Git, with who, when and what: ` git log ` in the folder shows it, and ` git restore --source=<change> . ` brings a state back\. An edit for this machine enters the history once ` nh os switch ` keeps it, one for another machine after a minute\. The folder gets a ` .git ` file, and ` devices/<machine>.json ` with the public half of that key\. A private key in the folder stops it\. Each new terminal says what waits for the person, as an edit that needs ` nh os switch `\. A FAT or exFAT stick that ` nix run path:.#copy ` once made is copied again when it is plugged in\. ` sudo monad-folder let-in ` lets in another machine, on the same network, that an ISO of this folder installed: for some seconds it opens port 51821, in UDP, to who is on a network card of this machine, and it asks its owner to compare one identity on the two screens\. ` sudo monad-folder put-out <name> ` takes a device out of the folder on every machine, as a PC that is lost, a stick or a server: its file, its ` hosts/<name>/ ` and its key in ` sshKeys ` go, whose ` person.nix ` is written again without comments; it asks since which day someone else may have had it, makes ` flake.lock ` again with the newest monadOS when it changed since then, names each other file that did, and waits for a yes, or for the numbers of those to have back as they were; what its owner says yes to is then the folder of each device; from a copy of that it takes the device off the readers of the secrets, with a copy of the key of their owner, and names each value to write anew, and last it updates each server that the device could enter, if it is where it was before that day\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/folder/options\.nix](../modules/folder/options.nix)



## monad\.folder\.carry



Whether to enable the part of a server in keeping the folder of its owner alike on their devices: each leaves there its own copy, sealed for the others, and takes theirs, so two PCs that are never on together stay alike, and a copy is away from home\. The server cannot read a copy, nor make one\. Who has a key of ` monad.folder.signers `, or of ` monad.ssh.keys `, enters the account ` monad-folder ` by SFTP, on the port of ` monad.ssh `, and can only read, write and delete there: no shell, no other folder, no way on to another machine\. A device that was stolen can delete the copies, or fill the disk, until ` sudo monad-folder put-out ` shuts that account and updates this server without its key; the others leave theirs again\. The command ` monad-files `, typed over SSH, gives what this server alone knows: where it is, and the public half of its key\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/folder/options\.nix](../modules/folder/options.nix)



## monad\.folder\.copy



The command that copies the folder on a stick, as ` nix run path:.#copy ` does from the folder\. The machine runs it by itself when that stick is plugged in\.



*Type:*
path in the Nix store

*Declared by:*
 - [modules/folder/options\.nix](../modules/folder/options.nix)



## monad\.folder\.key



Where the private key that signs the changes of this machine is, owned and readable by root alone\. The machine makes it when it is missing\.



*Type:*
absolute path not in the Nix store *(read only)*



*Default:*

```nix
"${config.monad.persistence.root}/keys/folder_ed25519"
```

*Declared by:*
 - [modules/folder/options\.nix](../modules/folder/options.nix)



## monad\.folder\.others



Whether the folder holds another device that this one meets, which ` lib.machines ` reads in ` devices/ `\. The machine then opens port 51820, in UDP, to who is on a network card of its own, and a stranger there, who may even know its public key, gets no answer\. When a card finds a network it looks for the others, with five packets for each, and asks no name to anybody\. Each device takes by itself what the others signed, through WireGuard, by an SSH that gives the history and nothing else, as the person of ` monad.users `\. A machine that is not in yet waits there until another lets it in, by ` sudo monad-folder let-in `, and gives its name, its person and its public keys to that one alone\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/folder/options\.nix](../modules/folder/options.nix)



## monad\.folder\.signers



Public keys of the devices that ` monad.folder.carry ` lets in, which ` lib.machines ` reads in ` devices/ `\. The server learns no name of a device from them, nor a key by which it could seal a copy or call a PC: ` /etc/monad/devices ` holds them alone\.



*Type:*
list of string matching the pattern ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI\[A-P]\[A-Za-z0-9+/]{42}



*Default:*

```nix
[ ]
```



*Example:*

```nix
[
  "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIME1tQ6XE3Yi7Ai/MDlpOeq4XtNRpQL5tcLXCZ5eJ0MW"
]
```

*Declared by:*
 - [modules/folder/options\.nix](../modules/folder/options.nix)



## monad\.folder\.state



Where the history is, and what the folder has to say to its owner\. It belongs to the person of ` monad.users `\.



*Type:*
absolute path not in the Nix store *(read only)*



*Default:*

```nix
"/var/lib/monad-folder"
```

*Declared by:*
 - [modules/folder/options\.nix](../modules/folder/options.nix)



## monad\.graphics\.enable



Whether to enable the drivers of the graphics cards listed in the facter report\. Every card gets the free ones of Mesa\. NVIDIA gets its own driver from the GTX 16 and RTX 20 on, when every NVIDIA card of the machine supports it\. The driver of AMD cards keeps ABM, which dims the backlight of a built-in panel at the cost of its colours, off\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/graphics/options\.nix](../modules/graphics/options.nix)



## monad\.graphics\.battery



Whether the machine has a battery\. With one, the driver of NVIDIA moves power between the processor and the card, to the one that needs it, cuts the power of an idle GTX 16, MX450, MX550 or T series card beside an Intel or AMD one, and lets an RTX 2050, MX570, RTX 30 or newer card turn off while the machine is suspended to idle\.



*Type:*
boolean

*Declared by:*
 - [modules/graphics/options\.nix](../modules/graphics/options.nix)



## monad\.headless\.enable



Whether to enable a machine with nobody at its screen: a monitor, a Bluetooth adapter, a fingerprint reader or a webcam that its hardware report lists turns nothing on, nor do the tools of Hyper-V, VirtualBox or Parallels\. The drivers of Wi-Fi, TV cards and the sound chips of laptops are not there, the others still load, and ` networkctl ` and ` udevadm ` no longer say the maker and the model of a part\. The kernel loads neither KVM nor vhost, for virtual machines, and ` newuidmap ` and ` newgidmap `, for containers without root, have no privilege\. The commands ` host `, ` nc `, ` cpio ` and ` patch ` are not there, and ` su ` hands on no cookie of X11\. A program that draws text finds DejaVu Sans alone\. The cursor of the console is a block that does not blink\. Who enters from a workstation of monadOS finds its terminal, kitty, known\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/headless/options\.nix](../modules/headless/options.nix)



## monad\.health\.enable



Whether to enable the state of a machine that nobody watches, told to who enters by SSH or on its screen: each failed service and what it is for, a clock that too few time servers have confirmed since the start or for nine hours, each file system with less than a tenth of its room left, and the command that says more; on a machine with no ` monad.disks.server `, whose own status says it, also each btrfs that went read-only or whose disk gave errors, and what mends it\. With no fault it says so in one line\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/health/options\.nix](../modules/health/options.nix)



## monad\.home\.enable



Whether to enable the settings and the programs of the person who uses the machine, through home-manager, with those of Hyprland only while ` monad.desktop ` runs it\. The login of the first console is then the desktop, and ends with it; every other console, such as the one of Ctrl+Alt+F2, gives a shell: when the desktop no longer starts, log in there and run ` nh os rollback `, which goes back to the version before\. When no console answers, start an older version from the menu of GRUB, and run it there: without it the next restart starts the broken one\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/home/options\.nix](../modules/home/options.nix)



## monad\.home\.git\.author



Name of the person in their commits\.



*Type:*
string matching the pattern \[^\[:cntrl:]\[:space:]\<>]+( \[^\[:cntrl:]\[:space:]\<>]+)\*



*Example:*

```nix
"Alice Rossi"
```

*Declared by:*
 - [modules/home/options\.nix](../modules/home/options.nix)



## monad\.home\.git\.email



Email of the person in their commits\. It is public in each commit: GitHub gives one that hides the real one, ` <id>+<user>@users.noreply.github.com `\.



*Type:*
string matching the pattern \[^\[:cntrl:]\[:space:]\<>@]+@\[^\[:cntrl:]\[:space:]\<>@]+



*Example:*

```nix
"1234567+alice@users.noreply.github.com"
```

*Declared by:*
 - [modules/home/options\.nix](../modules/home/options.nix)



## monad\.home\.keyboards



Layout printed on each keyboard of the person, by the name the desktop gives it, which ` hyprctl devices ` lists while it is connected\. The desktop applies it whenever the keyboard connects, by USB or Bluetooth\. A keyboard not listed has the layout of the machine: with an empty list, every keyboard has it\. Leave out the built-in keyboard of a laptop: the list holds on every machine of the person, and another laptop can give its own the same name\. One that connects in two ways, as by cable and by Bluetooth, can have two names: list both\. Of two with the same name, the one connected second is listed with ` -1 ` at the end, and has the layout of the machine unless that name is listed too\. Before the desktop, every keyboard has the layout of the machine\.



*Type:*
attribute set of string matching the pattern \[a-z]{2,}



*Example:*

```nix
{
  keychron-k3-keyboard = "ch";
}
```

*Declared by:*
 - [modules/home/options\.nix](../modules/home/options.nix)



## monad\.host



Data of the host, from its folder in ` hosts/ `\.



*Type:*
submodule

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)
 - [roles/server\.nix](../roles/server.nix)
 - [roles/host\.nix](../roles/host.nix)
 - [roles/cloud\.nix](../roles/cloud.nix)
 - [contracts/host](../contracts/host)



## monad\.host\.facter



Path of ` facter.json `, the nixos-facter report of the host\.



*Type:*
absolute path

*Declared by:*
 - [contracts/host](../contracts/host)



## monad\.host\.name



Host name: the name of its folder\.



*Type:*
string matching the pattern \[a-z](\[a-z0-9-]{0,61}\[a-z0-9])?

*Declared by:*
 - [contracts/host](../contracts/host)



## monad\.host\.placeholder



Whether the data of this host are invented, to be evaluated and started in a virtual machine only: the installer refuses it\. Remove it once every value is the one of a real machine\.



*Type:*
boolean



*Default:*

```nix
false
```

*Declared by:*
 - [contracts/host](../contracts/host)



## monad\.host\.recipient



Path of ` key.pub `, the public age key that the installer writes for the machine; ` null ` for a machine that is never installed\.



*Type:*
null or absolute path

*Declared by:*
 - [contracts/host](../contracts/host)



## monad\.host\.role



Role of the machine, with its settings\. Exactly one\.



*Type:*
attribute-tagged union with choices: cloud, server, workstation

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)
 - [roles/server\.nix](../roles/server.nix)
 - [roles/cloud\.nix](../roles/cloud.nix)
 - [contracts/host](../contracts/host)



## monad\.host\.role\.cloud



Server on a virtual machine of a provider, whole with ` disk ` and ` monad.host.user ` alone: of any provider with a screen console, a start by UEFI or BIOS, addresses by DHCP or static on one network card, a disk on the PCI bus with sectors of 512 bytes and 2 GiB of memory, the least tried\. After every restart, one by the provider too, it stands still and answers nothing until you type the passphrase of its disk on that console\. No update that ` nh os switch ` writes restarts it: a new kernel waits for the restart you choose, when you are at the console\. One that you do not confirm gives way to the one before, with no restart, after the minutes of ` monad.boot.server.minutes `; after a restart they count from the passphrase\. When the provider stops it for a while its clock falls behind, and is right again in one step, by an estimate within half an hour: no time server alone can move it\. The Internet reaches one port, 22, by key alone: the keys of ` monad.host.user ` enter the machine, and who has one of them, or of ` monad.folder.signers `, enters the account ` monad-folder ` by SFTP, and can only read, write and delete there\. A service is a slice of ` modules/ `, which this role turns on in ` roles/cloud.nix `, or ` roles/base.nix ` for the server at home too; it opens its own port, and its data go in ` monad.disks.data.fast `, as at home\.



*Type:*
submodule

*Declared by:*
 - [roles/cloud\.nix](../roles/cloud.nix)



## monad\.host\.role\.cloud\.disk



Path of the one disk of a virtual machine at a provider, in ` /dev/disk/by-path `, by its place and not by a name that holds the number of the machine\. The format alone reads it: an installed machine finds its partitions by their labels, wherever the provider moves the disk\. Not with ` main ` or ` server `\. Everything but the start is encrypted, and at each start the passphrase is asked on the screen of the machine, with no limit of time or of wrong ones\. The format reads it from ` /tmp/recovery `, 64 letters of ` cbdefghijklnrtuv ` and nothing after them, and stops before it writes when they are not that\. Nothing else opens the disk: lost, all it holds is gone\. The disk is never told which of the encrypted space is free, so a copy of it does not show it either\. Made larger at the provider, its new space is there after the next restart, for good: it never gets smaller again\.



*Type:*
path of a whole disk in /dev/disk/by-path, by its place on the PCI bus, which holds no number or address of its machine



*Example:*

```nix
"/dev/disk/by-path/pci-0000:00:05.0-scsi-0:0:0:0"
```

*Declared by:*
 - [roles/cloud\.nix](../roles/cloud.nix)



## monad\.host\.role\.server



Server at home, whole with ` disks ` and ` monad.host.user ` alone, whatever its hardware\. Its network is a cable: no card or USB adapter for Wi-Fi or TV works, nor most for Bluetooth or sound that ask for a firmware\. A service is a slice of ` modules/ `, which this role turns on in ` roles/server.nix `; its data go in ` monad.disks.data `\. The example to copy is ` hosts/r2d2/host.nix `, without its ` placeholder `\.

What it costs, and what each cost pays for\. How much is in ` docs/benchmarks/ `: a page shows one run of its benchmark, not the worst\.

Beside a plain NixOS whose disks have the same encryption and copies (` disks-server.md `):

 - Programs are written slower: they take less space\.
 - Programs and large files are read slower, small reads and writes are fewer in a second, a small read alone waits longer, and the processor works more for the disks: a damaged block is repaired from its copy, and a disk joins with no new format\.
 - Large files are written slower: no block is left half written\.

Beside a plain NixOS (` network.md `):

 - A name looked up after a silence takes longer: nobody on the network reads it\.
 - A clock that is an hour off takes longer to be right, hours when it went wrong while the server ran: no time server alone can move it, and whoever passes for two moves it slowly once the server runs\.

At rest, a server of eight disks keeps more memory in use than a NixOS with SSH alone on one disk, with no encryption and no copy (` server.md `): it holds the layers of the disks, the clock and what guards the start\.



*Type:*
submodule

*Declared by:*
 - [roles/server\.nix](../roles/server.nix)



## monad\.host\.role\.server\.disks



Disks of a server: the system on md RAID1 over dm-integrity, the fast data, and the large data\. Not with ` main `\. Who enters reads which of them are not whole, which disk of a whole one gave blocks that did not read since the last monthly check began, and that the key stick is gone or did not open the system when it was last tried\. ` monad-disks status `, for any account, says the same, when the stick last opened the system, and whether each of them is whole, names the disk that is not, or whose start partition is not mounted, and says when the monthly scrub last read its btrfs whole and, on md, when the monthly check last read both copies\. When disks ran one without the other, it says which of them this start took, why, when each was last written, and how to look at the others\. ` sudo monad-disks keep <disk> `, for a disk in use, then erases for good what was set aside of its sets: it first reads, for hours on a large disk, all that the disks in use hold, stops when a file does not read, and erases once ` erase ` is typed\. ` sudo monad-disks join <disk> ` formats a blank disk, declared and deployed before, and adds it to its sets, in use; for one of a btrfs set it asks the recovery passphrase and spreads the data on it\. It makes no new set\. ` sudo monad-disks replace <old> <new> ` gives a blank disk, declared in the place of a dead one and deployed, the copies that the dead one held; the data stay in use, or come back if a reboot left them unmounted\. When the server stops in the middle, its next start goes on with the copies by itself, once the new disk is formatted; before that, the same command formats it again\. A btrfs with no room for the copy stops it; one with no room for two copies of all it holds keeps the new disk and gives the data back, but it ends in error\. Both say how to make room\. A disk that was away while another one ran comes back by itself, to its place too when a spare took it, once every block that the system in use holds was read: ` monad-disks status ` says how much is left\. When a block does not read, its copy of the system stays out, as it may be the last good one, and ` monad-disks status ` says how to put the file back: leave the disk connected, as its fast data may be in use\. So a server of two disks or more takes no swap file\. ` join ` and ` replace ` end by mounting the start partition of the disk, or in error when it does not mount; right after a start, ` replace ` may ask to try again in a minute\. While one of them, ` keep ` or ` stick ` runs, no update starts, but one to a monadOS from before this check, and neither starts during an update: the second stops at once and names the first\. A monadOS from before the disk was declared, from the start menu, starts without it and may leave the data of its sets unmounted: they are still there, and come back once the newer one starts again\. ` nh os rollback ` and ` nh os switch ` refuse to write one, as ` monad.boot.server ` says\.



*Type:*
submodule

*Declared by:*
 - [roles/server\.nix](../roles/server.nix)



## monad\.host\.role\.server\.disks\.disks



The disks, in their order at format: disk ` <n> ` holds the partitions ` esp-<n> `, ` system-<n> ` and ` data-<n> `, and the partner ` partner-<n> `\. A new disk is added at the end\. With one disk alone, its death loses everything\.



*Type:*
non-empty (list of (submodule))

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.server\.disks\.disks\.\*\.device



Path of the whole disk in ` /dev/disk/by-id `, by its name with the model and the serial number, if it has one\.



*Type:*
path of a whole disk in /dev/disk/by-id, not of a partition, and not by the number of its maker (nvme-eui\., nvme-uuid\., wwn-), which equal disks can share



*Example:*

```nix
"/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X"
```

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.server\.disks\.disks\.\*\.set



Which data the partition ` data-<n> ` of the disk holds:

 - ` fast `: services, builds and games, at ` /persist/fast `\. Disks of one kind: the fastest at format, or one slower and larger, whose partner is faster\.
 - ` large `: archives, at ` /persist/large `, on two disks or more\. Each block has two copies: the space is half of the disks, or the sum of the others when one is larger than all of them\.
 - ` none `: nothing, until a second disk makes the large data with it\.

The system is mirrored on the ` fast ` disks and on the partner\. Every other disk holds a spare of it, which takes the place of a disk that dies\.



*Type:*
one of “fast”, “large”, “none”

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.server\.disks\.disks\.\*\.type



Kind of disk: ` nvme `, as each disk whose name starts with ` nvme- `; ` ssd ` for a SATA or USB SSD or eMMC; ` hdd ` for a rotational disk\.



*Type:*
one of “nvme”, “ssd”, “hdd”

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.server\.disks\.fastStack



How the fast data were formatted, which a disk that joins keeps: ` md `, RAID1 over dm-integrity under LUKS and btrfs; ` btrfs `, RAID1 of btrfs over LUKS on each disk\.



*Type:*
one of “md”, “btrfs”

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.server\.disks\.partner



Disk that mirrors a lone ` fast ` disk, for the system and the fast data, or ` null `\. Each write waits for both, and reads come from the faster of the two\.



*Type:*
null or (submodule)

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.server\.disks\.partner\.device



Path of the partner, as in ` disks `, where it is out of ` fast ` and of another kind\.



*Type:*
path of a whole disk in /dev/disk/by-id, not of a partition, and not by the number of its maker (nvme-eui\., nvme-uuid\., wwn-), which equal disks can share



*Example:*

```nix
"/dev/disk/by-id/ata-WDC_WD40EFPX-68C6CN0_WD-WX12D3000000"
```

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.server\.disks\.partner\.size



Size of ` partner-<n> `, the copy of the fast data on the partner, in MiB\. It is at least that of ` data-<n> ` on the fast disk, or the format may stop\. The rest of the partner is its own ` data-<n> `\. The fast disk leaves its last 64 MiB free, so a disk of the same size, or a few MiB smaller, holds the copy\.



*Type:*
positive integer, meaning >0

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.server\.disks\.stick



PARTUUID of the GPT partition of the USB stick whose first 4096 bytes unlock the system\. Without the stick, the boot asks for the recovery passphrase\. Each month the server tries the stick, without a write, and ` monad-disks status ` says when it is gone or does not open\. When it breaks, ` sudo monad-disks stick <USB stick> `, on the server in use, makes another one with this same name: it asks the recovery passphrase, and erases the stick once ` erase ` is typed\. Then it says how many older keys still open the system, and closes them once ` close ` is typed: from then on only this stick and the recovery passphrase open the disks in use, with no way back\. Without that word the older sticks still open them, and the same command, with the new stick, asks again\.



*Type:*
string matching the pattern \[0-9a-f]{8}-(\[0-9a-f]{4}-){3}\[0-9a-f]{12}

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.server\.disks\.systemSize



Size of the member of the system on each disk, in MiB: 512 is the least tried, and the installer gives 24 GiB or more\. The rest of the disk, after its ESP, holds its data\. With ` fastStack = "md" `, an old disk of the fast data comes back by itself only while 1 GiB of the system is free\.



*Type:*
integer of 512 or more

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.workstation



Workstation\. Every setting but ` audio `, ` bluetooth `, ` desktop `, ` keyboard ` and ` wifi ` shapes the disks at install: changing one later needs a reinstall\. Of the files its person keeps in the home, only those in ` ~/.ssh ` survive a reboot\. The built-in camera of a laptop on Intel’s IPU6, as in many from Tiger Lake to Meteor Lake, may not work: monadOS does not set it up\.



*Type:*
submodule

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.role\.workstation\.audio



What the sound card favours: ` fast ` keeps it awake after the first sound, so the next one starts at once, ` saving ` lets it sleep after 5 seconds of silence; on mains, ` monad.power ` keeps that of many recent laptops awake\. Microphones and Bluetooth headphones always sleep\.



*Type:*
one of “fast”, “saving”

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.role\.workstation\.battery



Whether the machine has a battery: a ` BAT* ` in ` /sys/class/power_supply `\.



*Type:*
boolean

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.role\.workstation\.bluetooth



What the Bluetooth adapter favours: ` fast ` listens every 0\.16 seconds for a paired device that comes back, ` saving ` every 1\.28\. A change is applied at the next boot\.



*Type:*
one of “fast”, “saving”

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.role\.workstation\.desktop



Program that draws the desktop and places the windows\. Only one is installed\.



*Type:*
value “hyprland” (singular enum)

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.role\.workstation\.disks\.bulk



Second disk, under ` /persist/bulk `, or ` null `\. The boot never waits for it\.



*Type:*
null or (submodule)

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.role\.workstation\.disks\.bulk\.device



Path of the whole disk in ` /dev/disk/by-id `, by its name with the model and the serial number, if it has one\.



*Type:*
path of a whole disk in /dev/disk/by-id, not of a partition, and not by the number of its maker (nvme-eui\., nvme-uuid\., wwn-), which equal disks can share



*Example:*

```nix
"/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X"
```

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.workstation\.disks\.bulk\.holds



What the disk holds besides the system, each in a subvolume at ` /persist/<dir> `, or ` /persist/bulk/<dir> ` on the bulk disk:

 - ` ai `: local models, in ` models `\.
 - ` data `: media, archives and backups, in ` data `\.
 - ` gaming `: games, in ` gaming `\.
 - ` vms `: VM images and databases, in ` vms `, without copy-on-write\.

At each start every folder, not what is in it, is given to the person who uses the machine, or left as it is without ` monad.users `\.



*Type:*
non-empty (list of (one of “ai”, “data”, “gaming”, “vms”)), each at most once

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.workstation\.disks\.bulk\.type



Kind of disk: ` nvme `, as each disk whose name starts with ` nvme- `; ` ssd ` for a SATA or USB SSD or eMMC; ` hdd ` for a rotational disk\.



*Type:*
one of “nvme”, “ssd”, “hdd”

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.workstation\.disks\.main



System disk\.



*Type:*
submodule

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.role\.workstation\.disks\.main\.device



Path of the whole disk in ` /dev/disk/by-id `, by its name with the model and the serial number, if it has one\.



*Type:*
path of a whole disk in /dev/disk/by-id, not of a partition, and not by the number of its maker (nvme-eui\., nvme-uuid\., wwn-), which equal disks can share



*Example:*

```nix
"/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X"
```

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.workstation\.disks\.main\.holds



What the disk holds besides the system, each in a subvolume at ` /persist/<dir> `, or ` /persist/bulk/<dir> ` on the bulk disk:

 - ` ai `: local models, in ` models `\.
 - ` data `: media, archives and backups, in ` data `\.
 - ` gaming `: games, in ` gaming `\.
 - ` vms `: VM images and databases, in ` vms `, without copy-on-write\.

At each start every folder, not what is in it, is given to the person who uses the machine, or left as it is without ` monad.users `\.



*Type:*
list of (one of “ai”, “data”, “gaming”, “vms”), each at most once

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.workstation\.disks\.main\.type

Kind of disk: ` nvme `, as each disk whose name starts with ` nvme- `; ` ssd ` for a SATA or USB SSD or eMMC; ` hdd ` for a rotational disk\.



*Type:*
one of “nvme”, “ssd”, “hdd”

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.workstation\.hibernation



Whether to add a swap file twice as large as the RAM, to hibernate to\. The system also swaps to it when the RAM is full\.



*Type:*
boolean

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.role\.workstation\.keyboard\.layout



Layout printed on the keyboard of the machine, as named by XKB: ` us `, or ` ch ` for the Swiss German one\. It is a layout, not a keyboard: two machines can have the same one\. A keyboard that ` monad.home.keyboards ` lists has its own in the desktop\.



*Type:*
string matching the pattern \[a-z]{2,}

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.role\.workstation\.wifi



What the Wi-Fi card favours: ` fast ` keeps it always awake and looks for a lost network at least every minute, ` saving ` lets it sleep between packets and waits up to five minutes\.



*Type:*
one of “fast”, “saving”

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.stateVersion



NixOS release of the first install\. Never change it\.



*Type:*
NixOS release not newer than the pinned nixpkgs, 27\.05

*Declared by:*
 - [contracts/host](../contracts/host)



## monad\.host\.timeZone



Time zone of the host, as named in the tz database\.



*Type:*
string matching the pattern UTC|\[A-Z]\[A-Za-z_]+(/\[A-Z]\[A-Za-z_-]+)+



*Example:*

```nix
"Europe/Zurich"
```

*Declared by:*
 - [contracts/host](../contracts/host)



## monad\.host\.user



Person who uses the machine, by the name of their folder in ` people/ `, which is their login name\. Before the first install, change it by renaming the folder too\. An installed machine refuses to switch to another name, with which nobody could log in\.



*Type:*
name of a folder of people/, which holds their person\.nix, written as people/luke/person\.nix, a string matching the pattern \[a-z_]\[a-z0-9_-]{0,30}

*Declared by:*
 - [roles/host\.nix](../roles/host.nix)



## monad\.journal\.enable



Whether to enable a journal that survives a restart, of 1 GiB and 90 days at most, and no other record of who entered or was refused\. A server of an older version keeps the two that it has until you type ` sudo rm /var/log/btmp /var/log/wtmp `: nothing makes them again\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/journal/options\.nix](../modules/journal/options.nix)



## monad\.keyboard\.enable



Whether to enable the layout of the keyboard, the same at the passphrase of the disk and at the login\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/keyboard/options\.nix](../modules/keyboard/options.nix)



## monad\.keyboard\.layout



Layout printed on the keyboard of the machine, as named by XKB: ` us `, or ` ch ` for the Swiss German one\. It is a layout, not a keyboard: two machines can have the same one\. A keyboard that ` monad.home.keyboards ` lists has its own in the desktop\.



*Type:*
string matching the pattern \[a-z]{2,}



*Example:*

```nix
"ch"
```

*Declared by:*
 - [modules/keyboard/options\.nix](../modules/keyboard/options.nix)



## monad\.memory\.enable



Whether to enable the compression of the memory left idle when the RAM fills up, before it goes to the swap file, or in the RAM on a machine without one; without ` systemd-oomd `, which NixOS runs and gives nothing to watch, so the kernel alone ends a program when the memory is over\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/memory/options\.nix](../modules/memory/options.nix)



## monad\.memory\.compressed



How many GiB of idle memory the RAM holds compressed at most, on a machine without a swap file; ` null ` for as many as the RAM\. What finds them again takes 4\.8 MiB of RAM for each of these GiB from the start, used or not\. Data that shrink to a third get about 0\.6 GiB of room for each\.



*Type:*
null or (positive integer, meaning >0)



*Default:*

```nix
null
```

*Declared by:*
 - [modules/memory/options\.nix](../modules/memory/options.nix)



## monad\.memory\.endsThrashing



Whether the kernel ends the program that holds the most memory once all that it could throw away was used in the last second, and not only once nothing is left to throw away\. What that program had not saved is lost\. Without it a program that takes memory without end makes the kernel read the files in use again and again from the disk, and on one hard disk nobody got in for 68 and 103 seconds, where with it they waited for 31 and 40\.



*Type:*
boolean



*Default:*

```nix
false
```

*Declared by:*
 - [modules/memory/options\.nix](../modules/memory/options.nix)



## monad\.network\.enable



Whether to enable the network: wired and Wi-Fi, addresses from DHCP, IPv6 ones for the Internet made without the MAC but in the cloud, and temporary ones too where the Wi-Fi is on, DNS over TLS, a clock that follows two authenticated servers that agree and answer within a second, or else the one of the board, and a firewall that opens no port but those that another slice asks for, and lets no ICMP redirect in or out; without ` systemd-machined `, the registry of containers and virtual machines\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/network/options\.nix](../modules/network/options.nix)



## monad\.network\.clients



Who gets an answer from the ports that the firewall opens, and from a ping: ` wired `, only a machine on a network that a cable of this one reaches, whatever its router lets through, and the Wi-Fi is off, since its way out would let the Internet in; ` anywhere `, the Internet too, and with no ` wifi ` the Wi-Fi is off and the machine also takes the static addresses of ` /persist/etc/systemd/network/50-provider.network `, which the installer writes\. The console of the machine never depends on it\.



*Type:*
one of “anywhere”, “wired”

*Declared by:*
 - [modules/network/options\.nix](../modules/network/options.nix)



## monad\.network\.hosted



Whether a host may stop this machine while it runs, as a provider does to a virtual one: its clock comes back behind by as long as the stop, and for some minutes still counts as right\. The hardware report says that a machine is virtual, never who may stop it\. With it, a clock more than thirty seconds off is right again in one step whenever two time servers agree, and one less off within six minutes of that\. The date then jumps under the programs that run, nearly always forward, and one that counts on a date that only goes on may be hurt\. Without it the date jumps only when the service starts; later an hour takes half a day\. Whoever holds the network and passes for two time servers, by their keys or by an authority that signs for both, moves the clock at a start, and with this at any time; one time server alone never does\. The network alone moves it by seconds once it runs, by up to 47 in a day in which it keeps every answer away, and by some two minutes at a start\.



*Type:*
boolean



*Default:*

```nix
false
```

*Declared by:*
 - [modules/network/options\.nix](../modules/network/options.nix)



## monad\.network\.wifi



What the Wi-Fi card favours: ` fast ` keeps it always awake and looks for a lost network at least every minute, ` saving ` lets it sleep between packets and waits up to five minutes\.



*Type:*
one of “fast”, “saving”

*Declared by:*
 - [modules/network/options\.nix](../modules/network/options.nix)



## monad\.nix\.enable



Whether to enable the upkeep of Nix: a weekly cleanup, which keeps the versions in the menu of GRUB and the recent ones, and the flake commands\. nh updates the machine: ` nixos-rebuild `, ` nixos-option ` and ` nixos-build-vms ` are not on it\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/nix/options\.nix](../modules/nix/options.nix)



## monad\.nix\.folder



Whether ` monad.nix.repository ` holds the whole folder of the owner, with its ` flake.nix `: ` nh os switch --update ` then brings this machine to the newest release, and the sources of nixpkgs, 209 MiB, stay on it, where ` nixpkgs#<program> ` and ` <nixpkgs> ` find them with no network\. Without it the machine keeps there the files of its own host alone, ` nh os switch ` has no folder to read, and another PC updates it: nh on that PC runs ` dix ` here to show what an update changes\. The same names then lead to the same commit on GitHub: the first use after a start needs the network and 1 GiB of memory\.



*Type:*
boolean

*Declared by:*
 - [modules/nix/options\.nix](../modules/nix/options.nix)



## monad\.nix\.leftovers



Whether what no version of the system uses stays in the store after a power cut\. Without it, the first start after one, or after any other end with no shutdown, deletes all of it before Nix answers, what you built or downloaded by hand and never linked included: the cut may have left paths that Nix counts as good and that are gone or empty, and the next update would take them\. With a data disk out, or a version of the system not whole, nothing is deleted and the service ` nix-leftovers ` fails; the weekly cleanup is skipped until the first week after a start where it ends well\. Nix answers all the same\. Each week only old versions of the system lose their place, not a ` result ` link nor another profile, root’s too; then what nothing keeps is deleted\.



*Type:*
boolean

*Declared by:*
 - [modules/nix/options\.nix](../modules/nix/options.nix)



## monad\.nix\.nixpkgs\.narHash



Hash of the sources of nixpkgs that this system is built from\. Without ` monad.nix.folder `, Nix refuses a download that differs from it\.



*Type:*
string matching the pattern sha256-\[A-Za-z0-9+/]{43}=



*Example:*

```nix
"sha256-47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU="
```

*Declared by:*
 - [modules/nix/options\.nix](../modules/nix/options.nix)



## monad\.nix\.part\.contents



What ` /etc/monad ` holds beside the files of ` monad.nix.part.files `, by the place in the folder of its owner: a file of that folder of which this machine may read a part alone\.



*Type:*
attribute set of string



*Default:*

```nix
{ }
```



*Example:*

```nix
{ "devices/0.json" = builtins.toJSON { version = 1; }; }
```

*Declared by:*
 - [modules/nix/options\.nix](../modules/nix/options.nix)



## monad\.nix\.part\.fields



Fields of its people that this machine reads: their ` person.nix ` in ` /etc/monad ` holds no other\. ` null ` for all\.



*Type:*
null or (list of string)



*Example:*

```nix
[
  "sshKeys"
]
```

*Declared by:*
 - [modules/nix/options\.nix](../modules/nix/options.nix)



## monad\.nix\.part\.files



Files that this machine is built from, by their place in the folder of its owner\. ` /etc/monad ` holds them at the same place, as they are, to update the machine from there when that folder is lost\. Every user of the machine reads them: name no secret in clear, and nothing of another machine\.



*Type:*
attribute set of absolute path



*Default:*

```nix
{ }
```



*Example:*

```nix
{ "flake.nix" = ./flake.nix; }
```

*Declared by:*
 - [modules/nix/options\.nix](../modules/nix/options.nix)



## monad\.nix\.part\.hosts



The ` host.nix ` of this machine, by the name of its folder in ` hosts/ `\. ` /etc/monad ` holds its value alone: no comment, and what it imports written in it\.



*Type:*
attribute set of absolute path



*Default:*

```nix
{ }
```



*Example:*

```nix
{ web = ./hosts/web/host.nix; }
```

*Declared by:*
 - [modules/nix/options\.nix](../modules/nix/options.nix)



## monad\.nix\.part\.people



The ` person.nix ` of each person that this machine is built from, by the name of their folder in ` people/ `\. ` /etc/monad ` holds the value of its ` monad.nix.part.fields ` alone, as for ` monad.nix.part.hosts `\.



*Type:*
attribute set of absolute path



*Default:*

```nix
{ }
```



*Example:*

```nix
{ alice = ./people/alice/person.nix; }
```

*Declared by:*
 - [modules/nix/options\.nix](../modules/nix/options.nix)



## monad\.nix\.repository



Where the machine keeps the folder of its owner, with ` flake.nix `, ` hosts/ ` and ` people/ `, or its own host alone without ` monad.nix.folder `\. It belongs to the person who uses the machine, or to ` root ` without ` monad.users `\. The disk layout mounts a file system of its own here\.



*Type:*
absolute path not in the Nix store *(read only)*



*Default:*

```nix
"${config.monad.persistence.root}/monad"
```

*Declared by:*
 - [modules/nix/options\.nix](../modules/nix/options.nix)



## monad\.people



Data of each person, from their folder in ` people/ `, whose name is their login name\.



*Type:*
attribute set of (submodule)

*Declared by:*
 - [roles/people\.nix](../roles/people.nix)
 - [contracts/person](../contracts/person)



## monad\.people\.\<name>\.git\.author



Name of the person in their commits\.



*Type:*
string matching the pattern \[^\[:cntrl:]\[:space:]\<>]+( \[^\[:cntrl:]\[:space:]\<>]+)\*

*Declared by:*
 - [roles/people\.nix](../roles/people.nix)



## monad\.people\.\<name>\.git\.email



Email of the person in their commits\. It is public in each commit: GitHub gives one that hides the real one, ` <id>+<user>@users.noreply.github.com `\.



*Type:*
string matching the pattern \[^\[:cntrl:]\[:space:]\<>@]+@\[^\[:cntrl:]\[:space:]\<>@]+

*Declared by:*
 - [roles/people\.nix](../roles/people.nix)



## monad\.people\.\<name>\.keyboards



Layout printed on each keyboard of the person, by the name the desktop gives it, which ` hyprctl devices ` lists while it is connected\. The desktop applies it whenever the keyboard connects, by USB or Bluetooth\. A keyboard not listed has the layout of the machine: with an empty list, every keyboard has it\. Leave out the built-in keyboard of a laptop: the list holds on every machine of the person, and another laptop can give its own the same name\. One that connects in two ways, as by cable and by Bluetooth, can have two names: list both\. Of two with the same name, the one connected second is listed with ` -1 ` at the end, and has the layout of the machine unless that name is listed too\. Before the desktop, every keyboard has the layout of the machine\.



*Type:*
attribute set of string matching the pattern \[a-z]{2,}

*Declared by:*
 - [roles/people\.nix](../roles/people.nix)



## monad\.people\.\<name>\.placeholder



Whether this person is invented, for the hosts that are placeholders: the installer neither offers them nor installs a host that names them, and ` cloud reach ` refuses them\. Remove it once every value is the one of a real person\.



*Type:*
boolean



*Default:*

```nix
false
```

*Declared by:*
 - [contracts/person](../contracts/person)



## monad\.people\.\<name>\.sshKeys



Public SSH keys of the person who enters, Ed25519 only, each under the name of the device that holds its private half\. No comment after the key: the name here already says which device it is, and ssh-keygen writes the one of a computer there\.



*Type:*
attribute set of string matching the pattern ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI\[A-P]\[A-Za-z0-9+/]{42}

*Declared by:*
 - [roles/people\.nix](../roles/people.nix)



## monad\.persistence\.enable



Whether to enable the state that survives a reboot, with ` / ` empty at every boot and ` /etc ` read-only; the entry of a crash in the journal holds the name of the program, with no stack trace\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/persistence/options\.nix](../modules/persistence/options.nix)



## monad\.persistence\.directories



Directories that survive a reboot, outside the homes, bound from the same path under ` monad.persistence.root `, which is ` noexec `, ` nosuid ` and ` nodev `: a directory that holds programs needs a file system of its own\.



*Type:*
list of absolute path in its shortest form, not in the Nix store



*Default:*

```nix
[ ]
```



*Example:*

```nix
[
  "/var/lib/iwd"
]
```

*Declared by:*
 - [modules/persistence/options\.nix](../modules/persistence/options.nix)



## monad\.persistence\.root



Where the persistent file system is mounted, in the initrd\. The disk layout mounts it here\.



*Type:*
absolute path in its shortest form, not in the Nix store *(read only)*



*Default:*

```nix
"/persist"
```

*Declared by:*
 - [modules/persistence/options\.nix](../modules/persistence/options.nix)



## monad\.persistence\.users



By login name, what survives a reboot in the home of each user, bound from the same path under ` monad.persistence.root ` and owned by the user\. What holds them there belongs to root, who alone opens it\. The rest of the home is lost at every reboot\.



*Type:*
attribute set of (submodule)



*Default:*

```nix
{ }
```



*Example:*

```nix
{
  alice = {
    directories = [
      "Documents"
    ];
  };
}
```

*Declared by:*
 - [modules/persistence/options\.nix](../modules/persistence/options.nix)



## monad\.persistence\.users\.\<name>\.directories



Directories of the home that survive a reboot, relative to it, none inside another\.



*Type:*
list of relative path



*Default:*

```nix
[ ]
```



*Example:*

```nix
[
  "Documents"
]
```

*Declared by:*
 - [modules/persistence/options\.nix](../modules/persistence/options.nix)



## monad\.persistence\.users\.\<name>\.private



Directories of the home that survive a reboot as ` directories ` do, and that only the user opens: their mode is ` 0700 `, set again at every boot\.



*Type:*
list of relative path



*Default:*

```nix
[ ]
```



*Example:*

```nix
[
  ".ssh"
]
```

*Declared by:*
 - [modules/persistence/options\.nix](../modules/persistence/options.nix)



## monad\.power\.enable



Whether to enable the two power profiles of the machine: ` performance ` on mains, ` power-saver ` on battery\. ` performance ` holds the speed of the processor up, with a battery only where ` power-saver ` can let it go again\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/power/options\.nix](../modules/power/options.nix)



## monad\.power\.battery



Whether the machine has a battery\. With one the profile follows the charger\. Without one it is always ` performance `, and the SATA links stay at full power\.



*Type:*
boolean

*Declared by:*
 - [modules/power/options\.nix](../modules/power/options.nix)



## monad\.power\.server\.enable



Whether to enable the processor of a server, left to the kernel: at rest nothing holds its speed up, and under load nothing caps it\. Not with ` enable `\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/power/options\.nix](../modules/power/options.nix)



## monad\.secrets\.enable



Whether to enable the secrets of the people in the folder of the owner, encrypted with sops, which this machine decrypts with its own age key\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/secrets/options\.nix](../modules/secrets/options.nix)



## monad\.secrets\.keyFile



Where sops-nix reads the age key of this machine: a post-quantum key under the persistence root, readable by root only, which the installer writes\.



*Type:*
absolute path not in the Nix store *(read only)*



*Default:*

```nix
"${config.monad.persistence.root}/keys/age.txt"
```

*Declared by:*
 - [modules/secrets/options\.nix](../modules/secrets/options.nix)



## monad\.secrets\.recipient



Path of ` key.pub `, the public age key of this machine, which does not exist before its install; ` null ` for a machine that is never installed\. A file that is not one line with one post-quantum key, ` age1pq1 `, stops the evaluation\.



*Type:*
null or absolute path

*Declared by:*
 - [modules/secrets/options\.nix](../modules/secrets/options.nix)



## monad\.secrets\.values



The values this machine decrypts, by name\. One is declared only when its file lists the key at ` recipient `; when that key exists and the file does not list it, the evaluation warns\. With one declared, the machine compares its own key with ` recipient ` at each start and before each switch: another key skips the values and warns, until a release declares it; a missing or damaged key fails their unit and refuses the switch\.



*Type:*
attribute set of (submodule)



*Default:*

```nix
{ }
```

*Declared by:*
 - [modules/secrets/options\.nix](../modules/secrets/options.nix)



## monad\.secrets\.values\.\<name>\.file



The file, encrypted with sops as JSON, that holds the value under its name\. It lies in the folder of a person in ` people/ `, whose ` owner.pub ` says who owns it\.



*Type:*
absolute path

*Declared by:*
 - [modules/secrets/options\.nix](../modules/secrets/options.nix)



## monad\.secrets\.values\.\<name>\.path



Where the value is, readable by ` user ` alone, once this machine decrypts it\. A service that reads it starts only when it exists, with ` ConditionPathExists= ` and ` After=sops-install-secrets.service `\.



*Type:*
absolute path not in the Nix store *(read only)*



*Default:*

```nix
"/run/secrets/${name}"
```

*Declared by:*
 - [modules/secrets/options\.nix](../modules/secrets/options.nix)



## monad\.secrets\.values\.\<name>\.user



The account that reads the value\.



*Type:*
string

*Declared by:*
 - [modules/secrets/options\.nix](../modules/secrets/options.nix)



## monad\.ssh\.enable



Whether to enable the way in from another machine: SSH on port 22, by key alone, for the person of ` monad.users `\. With ` monad.folder.carry `, who has a key of ` monad.folder.signers `, or of the person, enters the account ` monad-folder ` by SFTP too, and can only read, write and delete there\. The screen of the machine shows, before any login, what the owner needs to enter the first time: its SSH identity, its addresses and the MAC of each wired card\. A login with a terminal says when the last one with a terminal was, and from which address; one with none, as ` ssh HOST COMMAND ` or ` scp `, is in the journal alone\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/ssh/options\.nix](../modules/ssh/options.nix)



## monad\.ssh\.hostKey



Where the private key that identifies this machine is, owned and readable by root alone\. Without it SSH does not start and a switch is refused; nothing makes another by itself, which its owner could not tell from an impostor\.



*Type:*
absolute path not in the Nix store *(read only)*



*Default:*

```nix
"${config.monad.persistence.root}/keys/ssh_host_ed25519_key"
```

*Declared by:*
 - [modules/ssh/options\.nix](../modules/ssh/options.nix)



## monad\.ssh\.keepsMemory



Whether to enable 224 MiB of memory that no other program takes for what lets a person in: 32 each for SSH and the journal, 16 each for the logins and D-Bus, 96 for the sessions, 32 for systemd\. What they do not use, the others have\. Without it a program that takes memory without end makes the kernel throw away what these had read, and on a hard disk nobody gets in while they wait to read it again\. The role of the server at home turns it on; in the cloud nobody waited less with it\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/ssh/options\.nix](../modules/ssh/options.nix)



## monad\.ssh\.keys



Public SSH keys of the person who enters, Ed25519 only, each under the name of the device that holds its private half\. No comment after the key: the name here already says which device it is, and ssh-keygen writes the one of a computer there\.



*Type:*
attribute set of string matching the pattern ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI\[A-P]\[A-Za-z0-9+/]{42}



*Example:*

```nix
{
  laptop = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIME1tQ6XE3Yi7Ai/MDlpOeq4XtNRpQL5tcLXCZ5eJ0MW";
}
```

*Declared by:*
 - [modules/ssh/options\.nix](../modules/ssh/options.nix)



## monad\.users\.enable



Whether to enable the person who uses the machine, with ` root ` locked and ` sudo ` for ` wheel ` only\.



*Type:*
boolean



*Default:*

```nix
false
```



*Example:*

```nix
true
```

*Declared by:*
 - [modules/users/options\.nix](../modules/users/options.nix)



## monad\.users\.name



Login name of the person who uses the machine, the only member of ` wheel `\. The hash of the password is read at every boot from ` passwords/<name> ` under ` monad.persistence.root `: without it, a switch is refused\.



*Type:*
string matching the pattern \[a-z_]\[a-z0-9_-]{0,30}



*Example:*

```nix
"alice"
```

*Declared by:*
 - [modules/users/options\.nix](../modules/users/options.nix)


