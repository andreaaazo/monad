## monad\.boot\.enable

Whether to enable the start of the machine: GRUB, which finds Windows on another disk at every boot, then Plymouth, which asks for the passphrase of the disk\.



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



Path of the whole disk in ` /dev/disk/by-id `\.



*Type:*
path of a whole disk in /dev/disk/by-id, not of a partition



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



*Type:*
non-empty (list of (one of “ai”, “data”, “gaming”, “vms”)), each at most once

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.bulk\.type



Kind of disk: ` nvme `; ` ssd ` for a SATA or USB SSD or eMMC; ` hdd ` for a rotational disk\.



*Type:*
one of “nvme”, “ssd”, “hdd”

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.hibernation



Whether to add a swap file as large as the RAM, to hibernate to\.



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



Path of the whole disk in ` /dev/disk/by-id `\.



*Type:*
path of a whole disk in /dev/disk/by-id, not of a partition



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



*Type:*
list of (one of “ai”, “data”, “gaming”, “vms”), each at most once

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.disks\.main\.type



Kind of disk: ` nvme `; ` ssd ` for a SATA or USB SSD or eMMC; ` hdd ` for a rotational disk\.



*Type:*
one of “nvme”, “ssd”, “hdd”

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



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



Workstation\. Every setting but ` user ` shapes the disks at install: changing one later needs a reinstall\.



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
path of a whole disk in /dev/disk/by-id, not of a partition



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



*Type:*
non-empty (list of (one of “ai”, “data”, “gaming”, “vms”)), each at most once

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.workstation\.disks\.bulk\.type



Kind of disk: ` nvme `; ` ssd ` for a SATA or USB SSD or eMMC; ` hdd ` for a rotational disk\.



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



Path of the whole disk in ` /dev/disk/by-id `\.



*Type:*
path of a whole disk in /dev/disk/by-id, not of a partition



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



*Type:*
list of (one of “ai”, “data”, “gaming”, “vms”), each at most once

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.workstation\.disks\.main\.type



Kind of disk: ` nvme `; ` ssd ` for a SATA or USB SSD or eMMC; ` hdd ` for a rotational disk\.



*Type:*
one of “nvme”, “ssd”, “hdd”

*Declared by:*
 - [modules/disks/options\.nix](../modules/disks/options.nix)



## monad\.host\.role\.workstation\.hibernation



Whether to add a swap file as large as the RAM, to hibernate to\.



*Type:*
boolean

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.role\.workstation\.user



Login name of the person who uses the machine, the only member of ` wheel `\. The hash of the password is read at every boot from ` passwords/<name> ` under ` monad.persistence.root `\.



*Type:*
string matching the pattern \[a-z_]\[a-z0-9_-]{0,30}

*Declared by:*
 - [roles/workstation\.nix](../roles/workstation.nix)



## monad\.host\.stateVersion



NixOS release of the first install\. Never change it\.



*Type:*
string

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



## monad\.network\.enable



Whether to enable the network: wired and Wi-Fi, addresses from DHCP, DNS over TLS, and a firewall with no open port\.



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



## monad\.persistence\.enable



Whether to enable the state that survives a reboot, with ` / ` on a tmpfs and ` /etc ` read-only\.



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



Directories that survive a reboot, bound from the same path under ` monad.persistence.root `, which is ` noexec `, ` nosuid ` and ` nodev `: a directory that holds programs needs a file system of its own\.



*Type:*
list of absolute path not in the Nix store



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



## monad\.persistence\.files



Files that survive a reboot, bound from the same path under ` monad.persistence.root `\.



*Type:*
list of absolute path not in the Nix store



*Default:*

```nix
[ ]
```

*Declared by:*
 - [modules/persistence/options\.nix](../modules/persistence/options.nix)



## monad\.persistence\.root



Where the persistent file system is mounted, in the initrd\. The disk layout mounts it here\.



*Type:*
absolute path not in the Nix store *(read only)*



*Default:*

```nix
"/persist"
```

*Declared by:*
 - [modules/persistence/options\.nix](../modules/persistence/options.nix)



## monad\.persistence\.users



By login name, what survives a reboot in the home of each user, bound from the same path under ` monad.persistence.root ` and owned by the user\. The rest of the home is lost at every reboot\.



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



Directories of the home that survive a reboot, relative to it\.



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



Login name of the person who uses the machine, the only member of ` wheel `\. The hash of the password is read at every boot from ` passwords/<name> ` under ` monad.persistence.root `\.



*Type:*
string matching the pattern \[a-z_]\[a-z0-9_-]{0,30}



*Example:*

```nix
"alice"
```

*Declared by:*
 - [modules/users/options\.nix](../modules/users/options.nix)


