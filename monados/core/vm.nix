# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  extendModules,
  lib,
  modulesPath,
  options,
  pkgs,
  ...
}:
let
  inherit (config.networking) hostName;

  isServer = options.monad.disks.server.isDefined;

  isVirtual = options.monad.disks.virtual.isDefined;

  disks = config.disko.devices.disk;

  drive =
    disk:
    "-drive if=none,id=${disk},format=qcow2,file=${disk}.qcow2 "
    + (
      if isVirtual then
        "-device virtio-scsi-pci -device scsi-hd,drive=${disk}"
      else
        "-device virtio-blk-pci,drive=${disk},serial=${disk}"
    );

  accounts = lib.filterAttrs (
    _: user: user.hashedPasswordFile != null
  ) config.users.users;

  password = "disko";

  passphrase = if isVirtual then lib.strings.replicate 8 "bdfghijk" else password;

  hashedPassword =
    pkgs.runCommandLocal "vm-password" { nativeBuildInputs = [ pkgs.mkpasswd ]; }
      ''
        mkpasswd --method=yescrypt --salt='$y$j9T$monadosv' ${password} >"$out"
      '';

  inherit (config.monad) boot ssh;

  bootKeys = lib.optionalString boot.enable ''
    if [[ ! -d keys ]]; then
      rm --recursive --force -- keys.new
      mkdir --mode=0700 keys.new keys.new/gnupg
      printf 'keydir: %s\nguid: %s\nfiles_db: %s\nbundles_db: %s\n' "$state/keys.new/keys" \
        "$state/keys.new/GUID" "$state/keys.new/files.json" "$state/keys.new/bundles.json" >sbctl.conf
      if ! {
        sbctl --config sbctl.conf create-keys &&
          gpg --homedir keys.new/gnupg --batch --passphrase "" \
            --quick-gen-key "monadOS boot" rsa4096 sign never &&
          gpg --homedir keys.new/gnupg --batch --yes --export --output keys.new/grub.pub &&
          gpgconf --homedir keys.new/gnupg --kill all &&
          rm --force -- keys.new/gnupg/S.*
      } >keys.log 2>&1; then
        printf 'The keys of ${hostName} could not be made. Log: %s\n' "$state/keys.log" >&2
        exit 1
      fi
      mv -- keys.new keys
    fi
  '';

  passphraseCopy =
    lib.optionalString (!isServer)
      "--pre-format-files ${pkgs.writeText "vm-passphrase" passphrase} ${lib.escapeShellArg disks.main.content.partitions.system.content.passwordFile}";

  bootKeysCopy = lib.optionalString boot.enable "--post-format-files \"$state/keys\" ${lib.escapeShellArg boot.keys}";

  sshKey = lib.optionalString ssh.enable ''
    if [[ ! -f ssh_host_key.pub ]]; then
      rm --force -- ssh_host_key
      ssh-keygen -q -t ed25519 -N "" -C "" -f ssh_host_key
    fi
  '';

  sshKeyCopy = lib.optionalString ssh.enable "--post-format-files \"$state/ssh_host_key\" ${lib.escapeShellArg ssh.hostKey}";

  notice =
    "Password of ${
      lib.concatStringsSep ", " (
        lib.optional (!isServer && !isVirtual) "the disks" ++ lib.attrNames accounts
      )
    }: ${password}"
    + lib.optionalString isVirtual ". Passphrase of the disk: ${passphrase}";

  diskNames = import ./vm-names.nix {
    disk = disks;
    inherit lib;
  };

  guest = extendModules {
    modules = [
      {
        _file = toString ./vm.nix;
        imports = lib.optional (!isVirtual) (modulesPath + "/profiles/qemu-guest.nix");
        disko = {
          testMode = true;
          memSize = 4096;
          devices.disk = lib.mkIf (!isServer) (
            lib.mapAttrs (_: _: { imageSize = "1T"; }) disks
          );
          imageBuilder = {
            imageFormat = "qcow2";
            extraPostVM = ''
              mv efivars.fd "$out"
            '';
            qemu = "${lib.getExe pkgs.qemu_kvm} -machine accel=kvm -cpu max -smp 4";
          };
        };
        boot.initrd.services.udev.rules = lib.mkIf (!isServer) diskNames;
        services.udev.extraRules = diskNames;
      }
    ]
    ++ lib.optional isServer (import ./vm-server.nix { inherit config lib; });
  };
in
{
  system.build.vm = pkgs.writeShellApplication {
    name = "run-${hostName}-vm";
    passthru = { inherit guest; };
    runtimeInputs = [
      pkgs.coreutils
      pkgs.gnupg
      pkgs.openssh
      pkgs.qemu_kvm
      pkgs.sbctl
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

      ${bootKeys}
      ${sshKey}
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
        } ${passphraseCopy} ${bootKeysCopy} ${sshKeyCopy} >install.log 2>&1; then
          printf 'The install of ${hostName} failed. Log: %s\n' "$state/install.log" >&2
          exit 1
        fi

        printf '%s' "$installer" >installed
      fi

      exec {lock}>&-

      printf '%s\n' ${lib.escapeShellArg notice} >&2

      exec qemu-system-x86_64 \
        -machine q35,accel=kvm \
        -cpu max \
        -smp 4 \
        -m 4G \
        -snapshot \
        -drive if=pflash,format=raw,unit=0,readonly=on,file=${pkgs.OVMF.firmware} \
        -drive if=pflash,format=raw,unit=1,file=efivars.fd \
        ${
          lib.concatMapStringsSep " " drive (
            lib.attrNames guest.config.disko.devices.disk
          )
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
