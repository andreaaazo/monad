## monad\.disks\.enable



Whether to enable the disk layout, built by disko\.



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

Whether the machine has a battery: a ` BAT* ` in ` /sys/class/power_supply `\.



*Type:*
boolean

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.disks\.bulk



Second disk, under ` /persist/bulk `, or ` null `\. The boot never waits for it\.



*Type:*
null or (submodule)

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.disks\.bulk\.device



Path of the whole disk in ` /dev/disk/by-id `\.



*Type:*
string matching the pattern /dev/disk/by-id/\[^/]+



*Example:*

```nix
"/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X"
```

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.disks\.bulk\.holds



What the disk holds besides the system, each in a subvolume at ` /persist/<dir> `, or ` /persist/bulk/<dir> ` on the bulk disk:

 - ` ai `: local models, in ` models `\.
 - ` data `: media, archives and backups, in ` data `\.
 - ` gaming `: games, in ` gaming `\.
 - ` vms `: VM images and databases, in ` vms `, without copy-on-write\.



*Type:*
non-empty (list of (one of “ai”, “data”, “gaming”, “vms”)), each at most once

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.disks\.bulk\.type



Kind of disk: ` nvme `; ` ssd ` for a SATA or USB SSD or eMMC; ` hdd ` for a rotational disk\.



*Type:*
one of “nvme”, “ssd”, “hdd”

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.disks\.hibernation



Whether to add a swap file as large as the RAM, to hibernate to\.



*Type:*
boolean

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.disks\.main



System disk\.



*Type:*
submodule

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.disks\.main\.device



Path of the whole disk in ` /dev/disk/by-id `\.



*Type:*
string matching the pattern /dev/disk/by-id/\[^/]+



*Example:*

```nix
"/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X"
```

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.disks\.main\.holds



What the disk holds besides the system, each in a subvolume at ` /persist/<dir> `, or ` /persist/bulk/<dir> ` on the bulk disk:

 - ` ai `: local models, in ` models `\.
 - ` data `: media, archives and backups, in ` data `\.
 - ` gaming `: games, in ` gaming `\.
 - ` vms `: VM images and databases, in ` vms `, without copy-on-write\.



*Type:*
list of (one of “ai”, “data”, “gaming”, “vms”), each at most once

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.disks\.main\.type



Kind of disk: ` nvme `; ` ssd ` for a SATA or USB SSD or eMMC; ` hdd ` for a rotational disk\.



*Type:*
one of “nvme”, “ssd”, “hdd”

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.host



Data of the host, from its folder in ` hosts/ `\.



*Type:*
submodule

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)
 - [roles/server\.nix](../roles/server.nix)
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
string

*Declared by:*
 - [contracts/host](../contracts/host)



## monad\.host\.role



Role of the machine, with its settings\. Exactly one\.



*Type:*
attribute-tagged union with choices: server, workstation

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)
 - [roles/server\.nix](../roles/server.nix)
 - [contracts/host](../contracts/host)



## monad\.host\.role\.server



Server\.



*Type:*
submodule

*Declared by:*
 - [roles/server\.nix](../roles/server.nix)



## monad\.host\.role\.workstation



Workstation\. Its settings shape the disks at install: changing one later needs a reinstall\.



*Type:*
submodule

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.role\.workstation\.battery



Whether the machine has a battery: a ` BAT* ` in ` /sys/class/power_supply `\.



*Type:*
boolean

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.role\.workstation\.disks\.bulk



Second disk, under ` /persist/bulk `, or ` null `\. The boot never waits for it\.



*Type:*
null or (submodule)

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.role\.workstation\.disks\.bulk\.device



Path of the whole disk in ` /dev/disk/by-id `\.



*Type:*
string matching the pattern /dev/disk/by-id/\[^/]+



*Example:*

```nix
"/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X"
```

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.host\.role\.workstation\.disks\.bulk\.holds



What the disk holds besides the system, each in a subvolume at ` /persist/<dir> `, or ` /persist/bulk/<dir> ` on the bulk disk:

 - ` ai `: local models, in ` models `\.
 - ` data `: media, archives and backups, in ` data `\.
 - ` gaming `: games, in ` gaming `\.
 - ` vms `: VM images and databases, in ` vms `, without copy-on-write\.



*Type:*
non-empty (list of (one of “ai”, “data”, “gaming”, “vms”)), each at most once

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.host\.role\.workstation\.disks\.bulk\.type



Kind of disk: ` nvme `; ` ssd ` for a SATA or USB SSD or eMMC; ` hdd ` for a rotational disk\.



*Type:*
one of “nvme”, “ssd”, “hdd”

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.host\.role\.workstation\.disks\.main



System disk\.



*Type:*
submodule

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.role\.workstation\.disks\.main\.device



Path of the whole disk in ` /dev/disk/by-id `\.



*Type:*
string matching the pattern /dev/disk/by-id/\[^/]+



*Example:*

```nix
"/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X"
```

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.host\.role\.workstation\.disks\.main\.holds



What the disk holds besides the system, each in a subvolume at ` /persist/<dir> `, or ` /persist/bulk/<dir> ` on the bulk disk:

 - ` ai `: local models, in ` models `\.
 - ` data `: media, archives and backups, in ` data `\.
 - ` gaming `: games, in ` gaming `\.
 - ` vms `: VM images and databases, in ` vms `, without copy-on-write\.



*Type:*
list of (one of “ai”, “data”, “gaming”, “vms”), each at most once

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.host\.role\.workstation\.disks\.main\.type



Kind of disk: ` nvme `; ` ssd ` for a SATA or USB SSD or eMMC; ` hdd ` for a rotational disk\.



*Type:*
one of “nvme”, “ssd”, “hdd”

*Declared by:*
 - [modules/disks](../modules/disks)



## monad\.host\.role\.workstation\.hibernation



Whether to add a swap file as large as the RAM, to hibernate to\.



*Type:*
boolean

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.stateVersion



NixOS release of the first install\. Never change it\.



*Type:*
string

*Declared by:*
 - [contracts/host](../contracts/host)


