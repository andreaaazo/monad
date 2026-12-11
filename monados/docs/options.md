## monad\.disks\.enable



Whether to enable the disk layout of the workstation, partitioned and mounted by disko\.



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
 - [modules/disks](../modules/disks)



## monad\.disks\.battery

Whether the machine runs on a battery: a BAT\* entry in /sys/class/power_supply\. On a battery, writes to an NVMe disk skip the dm-crypt write queue, which costs less CPU per byte\.



*Type:*
boolean

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.disks\.bulk



Second disk, mounted under /persist/bulk and unlocked after the boot, which never waits for it; null when there is none\. It is formatted only to hold something, so its holds is never empty\.



*Type:*
null or (submodule)

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.disks\.bulk\.device



Stable id of the whole disk: a path in /dev/disk/by-id, not a -partN link\.



*Type:*
string matching the pattern /dev/disk/by-id/\[^/]+



*Example:*

```nix
"/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X"
```

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.disks\.bulk\.holds



The large files the disk holds besides work, whose code and documents live in ` /persist/home ` on the system disk\.
Each gets its own subvolume, mounted at ` /persist/<dir> ` on the system disk and at ` /persist/bulk/<dir> ` on the second one:

 - ` ai `: local models, in ` @models ` (dir ` models `), compressed only on a SATA SSD\.
 - ` data `: media, archives and backups, in ` @data ` (dir ` data `), never compressed\.
 - ` gaming `: games, in ` @gaming ` (dir ` gaming `), never compressed\.
 - ` vms `: disk images of virtual machines and databases, in ` @vms ` (dir ` vms `), never compressed and without copy-on-write\.



*Type:*
non-empty (list of (one of “ai”, “data”, “gaming”, “vms”)), each at most once

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.disks\.bulk\.type



What the disk is; it sets the options of LUKS and btrfs:

 - ` nvme `: an NVMe SSD (by-id ` nvme-… `)\.
 - ` ssd `: a SATA or USB SSD, or eMMC (by-id ` ata-… ` or ` usb-… `, 0 in ` /sys/block/<disk>/queue/rotational `)\.
 - ` hdd `: a spinning disk (1 in ` /sys/block/<disk>/queue/rotational `)\.



*Type:*
one of “nvme”, “ssd”, “hdd”

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.disks\.hibernation



Whether to add a swap file as large as the RAM, read from the facter report, to the system disk, to hibernate to\.



*Type:*
boolean

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.disks\.main



The system disk\.



*Type:*
submodule

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.disks\.main\.device



Stable id of the whole disk: a path in /dev/disk/by-id, not a -partN link\.



*Type:*
string matching the pattern /dev/disk/by-id/\[^/]+



*Example:*

```nix
"/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X"
```

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.disks\.main\.holds



The large files the disk holds besides work, whose code and documents live in ` /persist/home ` on the system disk\.
Each gets its own subvolume, mounted at ` /persist/<dir> ` on the system disk and at ` /persist/bulk/<dir> ` on the second one:

 - ` ai `: local models, in ` @models ` (dir ` models `), compressed only on a SATA SSD\.
 - ` data `: media, archives and backups, in ` @data ` (dir ` data `), never compressed\.
 - ` gaming `: games, in ` @gaming ` (dir ` gaming `), never compressed\.
 - ` vms `: disk images of virtual machines and databases, in ` @vms ` (dir ` vms `), never compressed and without copy-on-write\.



*Type:*
list of (one of “ai”, “data”, “gaming”, “vms”), each at most once

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.disks\.main\.type



What the disk is; it sets the options of LUKS and btrfs:

 - ` nvme `: an NVMe SSD (by-id ` nvme-… `)\.
 - ` ssd `: a SATA or USB SSD, or eMMC (by-id ` ata-… ` or ` usb-… `, 0 in ` /sys/block/<disk>/queue/rotational `)\.
 - ` hdd `: a spinning disk (1 in ` /sys/block/<disk>/queue/rotational `)\.



*Type:*
one of “nvme”, “ssd”, “hdd”

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.host



Facts about the machine\.



*Type:*
submodule

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)
 - [roles/server\.nix](../roles/server.nix)
 - [contracts/host](../contracts/host)



## monad\.host\.facter



Hardware report of nixos-facter, facter\.json in the folder of the host\.



*Type:*
absolute path

*Declared by:*
 - [contracts/host](../contracts/host)



## monad\.host\.name



Host name, taken from the folder name\.



*Type:*
string

*Declared by:*
 - [contracts/host](../contracts/host)



## monad\.host\.role



Role of the machine and its settings\. Each role in roles/ adds itself\.



*Type:*
attribute-tagged union with choices: server, workstation

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)
 - [roles/server\.nix](../roles/server.nix)
 - [contracts/host](../contracts/host)



## monad\.host\.role\.server



Server machine\.



*Type:*
submodule

*Declared by:*
 - [roles/server\.nix](../roles/server.nix)



## monad\.host\.role\.workstation



Workstation machine\.



*Type:*
submodule

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.role\.workstation\.battery



Whether the machine runs on a battery: a BAT\* entry in /sys/class/power_supply\. On a battery, writes to an NVMe disk skip the dm-crypt write queue, which costs less CPU per byte\.



*Type:*
boolean

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.role\.workstation\.disks\.bulk



Second disk, mounted under /persist/bulk and unlocked after the boot, which never waits for it; null when there is none\. It is formatted only to hold something, so its holds is never empty\.



*Type:*
null or (submodule)

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.role\.workstation\.disks\.bulk\.device



Stable id of the whole disk: a path in /dev/disk/by-id, not a -partN link\.



*Type:*
string matching the pattern /dev/disk/by-id/\[^/]+



*Example:*

```nix
"/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X"
```

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.host\.role\.workstation\.disks\.bulk\.holds



The large files the disk holds besides work, whose code and documents live in ` /persist/home ` on the system disk\.
Each gets its own subvolume, mounted at ` /persist/<dir> ` on the system disk and at ` /persist/bulk/<dir> ` on the second one:

 - ` ai `: local models, in ` @models ` (dir ` models `), compressed only on a SATA SSD\.
 - ` data `: media, archives and backups, in ` @data ` (dir ` data `), never compressed\.
 - ` gaming `: games, in ` @gaming ` (dir ` gaming `), never compressed\.
 - ` vms `: disk images of virtual machines and databases, in ` @vms ` (dir ` vms `), never compressed and without copy-on-write\.



*Type:*
non-empty (list of (one of “ai”, “data”, “gaming”, “vms”)), each at most once

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.host\.role\.workstation\.disks\.bulk\.type



What the disk is; it sets the options of LUKS and btrfs:

 - ` nvme `: an NVMe SSD (by-id ` nvme-… `)\.
 - ` ssd `: a SATA or USB SSD, or eMMC (by-id ` ata-… ` or ` usb-… `, 0 in ` /sys/block/<disk>/queue/rotational `)\.
 - ` hdd `: a spinning disk (1 in ` /sys/block/<disk>/queue/rotational `)\.



*Type:*
one of “nvme”, “ssd”, “hdd”

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.host\.role\.workstation\.disks\.main



The system disk\.



*Type:*
submodule

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.role\.workstation\.disks\.main\.device



Stable id of the whole disk: a path in /dev/disk/by-id, not a -partN link\.



*Type:*
string matching the pattern /dev/disk/by-id/\[^/]+



*Example:*

```nix
"/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X"
```

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.host\.role\.workstation\.disks\.main\.holds



The large files the disk holds besides work, whose code and documents live in ` /persist/home ` on the system disk\.
Each gets its own subvolume, mounted at ` /persist/<dir> ` on the system disk and at ` /persist/bulk/<dir> ` on the second one:

 - ` ai `: local models, in ` @models ` (dir ` models `), compressed only on a SATA SSD\.
 - ` data `: media, archives and backups, in ` @data ` (dir ` data `), never compressed\.
 - ` gaming `: games, in ` @gaming ` (dir ` gaming `), never compressed\.
 - ` vms `: disk images of virtual machines and databases, in ` @vms ` (dir ` vms `), never compressed and without copy-on-write\.



*Type:*
list of (one of “ai”, “data”, “gaming”, “vms”), each at most once

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.host\.role\.workstation\.disks\.main\.type



What the disk is; it sets the options of LUKS and btrfs:

 - ` nvme `: an NVMe SSD (by-id ` nvme-… `)\.
 - ` ssd `: a SATA or USB SSD, or eMMC (by-id ` ata-… ` or ` usb-… `, 0 in ` /sys/block/<disk>/queue/rotational `)\.
 - ` hdd `: a spinning disk (1 in ` /sys/block/<disk>/queue/rotational `)\.



*Type:*
one of “nvme”, “ssd”, “hdd”

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.host\.role\.workstation\.hibernation



Whether the workstation can hibernate, to a swap file as large as the RAM\. It shapes the disk at install, so changing it later needs a reinstall\.



*Type:*
boolean

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.stateVersion



NixOS release of the first install\. Never change it afterwards\.



*Type:*
string

*Declared by:*
 - [contracts/host](../contracts/host)


