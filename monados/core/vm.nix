# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  extendModules,
  lib,
  modulesPath,
  pkgs,
  ...
}:
let
  inherit (config.networking) hostName;

  disks = config.disko.devices.disk;

  accounts = lib.filterAttrs (
    _: user: user.hashedPasswordFile != null
  ) config.users.users;

  password = "disko";

  hashedPassword =
    pkgs.runCommandLocal "vm-password" { nativeBuildInputs = [ pkgs.mkpasswd ]; }
      ''
        mkpasswd --method=yescrypt --salt='$y$j9T$monadosv' ${password} >"$out"
      '';

  notice = "Password of ${
    lib.concatStringsSep ", " ([ "the disks" ] ++ lib.attrNames accounts)
  }: ${password}";

  guest = extendModules {
    modules = [
      {
        _file = toString ./vm.nix;
        imports = [ (modulesPath + "/profiles/qemu-guest.nix") ];
        disko = {
          testMode = true;
          memSize = 4096;
          devices.disk = lib.mapAttrs (_: _: { imageSize = "1T"; }) disks;
          imageBuilder = {
            imageFormat = "qcow2";
            extraPostVM = ''
              mv efivars.fd "$out"
            '';
          };
        };
      }
    ];
  };
in
{
  system.build.vm = pkgs.writeShellApplication {
    name = "run-${hostName}-vm";
    runtimeInputs = [
      pkgs.coreutils
      pkgs.qemu_kvm
      pkgs.util-linux
    ];
    text = ''
      installer=${guest.config.system.build.diskoImagesScript}
      state=''${XDG_CACHE_HOME:-$HOME/.cache}/monados/vm/${hostName}

      mkdir --parents -- "$state"
      cd -- "$state"

      exec {lock}>lock
      if ! flock --nonblock "$lock"; then
        printf 'Waiting for the install started by another VM of ${hostName}.\n' >&2
        flock "$lock"
      fi

      if [[ ! -f installed || $(<installed) != "$installer" ]]; then
        rm --force -- installed efivars.fd ./*.qcow2

        printf 'Installing ${hostName} on virtual disks, once for each change of the host. Log: %s\n' \
          "$state/install.log" >&2

        if ! "$installer" ${
          lib.escapeShellArgs (
            lib.concatMap (user: [
              "--post-format-files"
              hashedPassword
              user.hashedPasswordFile
            ]) (lib.attrValues accounts)
          )
        } >install.log 2>&1; then
          printf 'The install of ${hostName} failed. Log: %s\n' "$state/install.log" >&2
          exit 1
        fi

        printf '%s' "$installer" >installed
      fi

      exec {lock}>&-

      printf '%s\n' ${lib.escapeShellArg notice} >&2

      exec qemu-system-x86_64 \
        -machine q35,accel=kvm:tcg \
        -cpu max \
        -smp 4 \
        -m 4G \
        -snapshot \
        -drive if=pflash,format=raw,unit=0,readonly=on,file=${pkgs.OVMF.firmware} \
        -drive if=pflash,format=raw,unit=1,file=efivars.fd \
        ${
          lib.concatMapStringsSep " " (
            disk: "-drive if=virtio,format=qcow2,file=${disk}.qcow2"
          ) (lib.attrNames disks)
        } \
        -nic user,model=virtio-net-pci \
        -vga virtio \
        -device intel-hda \
        -device hda-duplex \
        -usb \
        -device usb-tablet \
        "$@"
    '';
  };
}
