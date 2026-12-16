<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# core

- `profiles.nix` imports the `minimal` and `perlless` profiles of nixpkgs and
  sets `system.forbiddenDependenciesRegexes = lib.mkForce [ ];`. The minimal
  profile turns every documentation off, man pages included. perlless keeps
  the boot free of Perl, but its `forbiddenDependenciesRegexes = [ "perl" ]`
  also refuses every package that needs Perl (git, Firefox, GNOME). The
  option is a list, and lists concatenate, so only a priority can empty
  it: this is why `mkForce` is there (principle 6). perlless also turns
  GRUB off, the default boot loader of NixOS, and userborn on.
  `services.userborn.importLegacyState = false` drops the service and the
  package that import the accounts of the old Perl script, which no
  machine of monados ever ran.
- `hardware.nix` sets `hardware.facter.reportPath = config.monad.host.facter;`.
- `identity.nix` maps the contract to NixOS: `networking.hostName`,
  `system.stateVersion` and `time.timeZone`.
- The time zone is a field of the contract: every machine has one, a server
  too, and it works the same way on all of them. The type refuses a name
  that cannot be a zone (`zurich`). A well-formed one that does not exist
  (`Europe/Zurigo`) is caught by a derivation in `system.checks`, when the
  toplevel is built: NixOS does not check it, and `/etc/localtime` would
  point at nothing. Only a build can see the files of `tzdata`: reading
  them at evaluation would build during the evaluation.
- `vm.nix` is `task run`: the whole machine on virtual disks, with its
  partitions, its encryption, GRUB, Plymouth and the login (the user decided;
  before, the VM started the kernel directly and read the programs of the PC).
  - It belongs to no role: it reads the disks from `disko.devices` and the
    accounts from `users.users`, so it works for every host that has a layout.
  - `diskoImagesScript` of disko installs the host, with its own format script,
    and QEMU starts it. Only four things differ from the machine: disks of 1 TB
    that take the space they use, the drivers of QEMU
    (`profiles/qemu-guest.nix`), the password of the disks and the one of the
    accounts. Both are `disko`. The hash has a fixed salt, so it is the same at
    every build (principle 5); it protects nothing.
  - The disks are in `~/.cache/monados/vm/<host>`, about 1.6 GiB for vader, and
    are installed again when the script of disko changes, so when anything in
    the host does. It takes under 2 minutes with KVM. A lock (`flock`) makes a
    second start wait for the install of the first: without it, one of the two
    failed (tried).
  - `-snapshot`: what the VM writes survives a reboot inside it, and is lost
    when it stops. So every start is a first boot.
  - Two workarounds, by principle 8, rest on internals of disko that an update
    can change. Both then stop the command with an error:
    - `testMode`, an option marked internal, gives LUKS the password `disko`
      without asking. The supported way is another key in the LUKS settings
      (`imageBuilder.extraConfig`), so not the layout of the machine;
    - `efivars.fd`, a file of the build of disko, is kept with the disks: the
      entry of GRUB is written there. The documented way is
      `efiInstallAsRemovable`, so not the GRUB of the machine.
  - When sops brings the password of the accounts, the VM needs another way to
    set it: today it writes the file of `hashedPasswordFile` on the disk.
  - `task test:host` starts it for every host, so an update that breaks it is seen
    before the release (see `claude_docs/code/tests.md`).
  - The install runs as the user and not as a Nix build (`diskoImages`): the
    builders of Nix may lack the access to `/dev/kvm`, as on the PC monados is
    developed on, and it then took almost 8 minutes; and each change would
    leave 1.6 GiB in the store.
  - Verified without a window, with vader and with a second host made for the
    trial (one SSD, another user and layout, no hibernation): the menu, the
    passphrase, the login, no failed unit, and a file kept after a reboot.
