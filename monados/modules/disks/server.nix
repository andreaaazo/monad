# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  pkgs,
  ...
}:
let
  inherit (config.monad.disks) server;

  inherit (import ./legs.nix { inherit config lib; })
    active
    diskName
    disks
    fast
    formatting
    inSet
    isPartner
    keys
    leg
    md
    members
    metadata
    mounts
    numbers
    onBtrfs
    opened
    opening
    paired
    part
    partition
    partners
    slower
    spares
    startPartition
    stickSize
    ;

  persist = config.monad.persistence.root;

  inherit (config.monad.nix) repository;

  inherit (import ./report.nix { inherit config lib; }) aes;

  inherit
    (import ./shared.nix {
      inherit lib aes;
      reader = config.monad.disks.readable;
    })
    bootSize
    esp
    hardened
    btrfs
    luks
    readable
    recovery
    root
    subvolumes
    ;

  system = import ./system.nix { inherit persist repository; };

  integritysetup = lib.getExe' pkgs.cryptsetup "integritysetup";

  installKey = set: "/tmp/${set}.key";

  stick = "/dev/disk/by-partuuid/${server.stick}";

  kind = lib.findFirst (disk: !slower disk) null active;

  slowest = legs: lib.findFirst (disk: disk.type == "hdd") (lib.head legs) legs;

  carrier = set: lib.last (lib.sort (a: b: diskName a < diskName b) (inSet set));

  progress = ''"\(.device): \(100 * (.device_bytes | tonumber) / (.device_size | tonumber) | floor)% written, \((.eta_ms | tonumber) / 60000 | ceil) minutes left"'';

  open = set: disk: ''
    ${integritysetup} ${opening set disk}
  '';

  every = set: lib.concatMapStringsSep " " (opened set) members.${set};

  reopen = set: disk: ''
    [ -e ${opened set disk} ] || ${open set disk}
  '';

  format =
    set: disk:
    let
      held = partition (part set disk) disk;
    in
    ''
      ${readable held}
      signature=$(head -c 7 ${held})
      if [ "$signature" = integrt ]; then
        ${reopen set disk}
        mdadm --examine ${opened set disk} > /dev/null || {
          echo "${held}: a format cut halfway, or blocks that do not read, so it was not formatted. If it may hold data, check its cable and its port, then try again. To give up all that every disk holds, destroy the layout and format it again." >&2
          exit 1
        }
      else
        ${integritysetup} ${formatting held} --progress-json --progress-frequency 30 > >(${lib.getExe pkgs.jq} --raw-output --unbuffered '${progress}')
        ${open set disk}
      fi
    '';

  member = set: disk: {
    type = "mdraid";
    name = set;
    device = opened set disk;
    preCreateHook = format set disk;
  };

  joins =
    disk:
    lib.optional (disk.set != "fast") "system"
    ++ lib.optional (isPartner disk) "fast";

  avoid = set: disk: ''
    member=/sys/class/block/$(basename "$(realpath /dev/md/${set})")/md/dev-$(basename "$(realpath ${opened set disk})")
    ${lib.optionalString (slower disk) ''echo writemostly > "$member/state"''}
  '';

  spare = set: disk: ''
    ${readable (opened set disk)}
    mdadm --examine ${opened set disk} > /dev/null 2>&1 || mdadm /dev/md/${set} --add-spare ${opened set disk}
    ${avoid set disk}
  '';

  mirror = set: disk: ''
    ${spare set disk}
    mdadm --grow /dev/md/${set} --raid-devices=2
    timeout 30 sh -c 'until [ "$(cat "$1")" != none ]; do sleep 0.1; done' sh "$member/slot"
  '';

  array = set: content: {
    type = "mdadm";
    level = 1;
    extraArgs = [
      "--assume-clean"
      "--bitmap=internal"
    ];
    preCreateHook = ''
      if [ ! -e /dev/md/${set} ]; then
        ${readable (every set)}
        if { ${
          lib.concatMapStringsSep " || " (
            disk: "mdadm --examine ${opened set disk}"
          ) members.${set}
        }; } > /dev/null 2>&1; then
          mdadm --assemble /dev/md/${set} ${every set}
        fi
      fi
    '';
    postCreateHook =
      lib.concatMapStrings (mirror set) partners
      + lib.optionalString (set == "system") (lib.concatMapStrings (spare set) spares)
      + lib.concatMapStrings (avoid set) (lib.filter slower fast);
    preMountHook = lib.concatMapStrings (reopen set) members.${set};
    inherit content;
  };

  recoverable = ''
    [ -e ${recovery} ] || [ -n "''${MONAD_RECOVERY_KEPT+x}" ] || (set +x && umask 077 && head -c 4096 /dev/urandom | tr -dc cbdefghijklnrtuv | head -c 64 | fold -w 8 | paste -s -d - | tr -d '\n' > ${recovery}.new && mv ${recovery}.new ${recovery})
    grep -Eqx '([cbdefghijklnrtuv]{8}-){7}[cbdefghijklnrtuv]{8}' ${recovery}
  '';

  keyed =
    {
      name,
      set,
      disk,
      content,
      extraOpenArgs ? [ ],
      prepare ? "",
    }:
    let
      base = luks {
        inherit name disk content;
        battery = false;
        prepare = prepare + ''
          [ -e ${installKey set} ] || (umask 077 && dd if=/dev/urandom of=${installKey set} bs=64 count=1 status=none)
          ${recoverable}
        '';
      };
    in
    base
    // {
      settings = base.settings // {
        keyFile = installKey set;
      };
      initrdUnlock = false;
      enrollRecovery = false;
      additionalKeyFiles = [ recovery ];
      inherit extraOpenArgs;
    };

  room = 64 * 1024;

  withRoom = set: ''
    if ! cryptsetup isLuks /dev/md/${set}; then
      array=/sys/class/block/$(basename "$(realpath /dev/md/${set})")/md
      held=$(cat "$array/component_size")
      size=$held
      for leg in ${lib.concatMapStringsSep " " (opened set) fast}; do
        leg=$(basename "$(realpath "$leg")")
        fits=$((($(cat "/sys/class/block/$leg/size") - $(cat "$array/dev-$leg/offset")) / 2 - ${toString room}))
        [ "$size" -le "$fits" ] || size=$fits
      done
      [ "$size" = "$held" ] || mdadm --grow /dev/md/${set} --size="$size"
    fi
  '';

  overMirror = lib.optional (
    paired && aes && kind.type != "ssd"
  ) "--perf-no_read_workqueue";

  systemdWaits = 90;

  slowestOpening = 15;

  everyOpening =
    slowestOpening * (lib.count onBtrfs disks + (if md then 1 else 0));

  filesystem = set: extraArgs: {
    type = "btrfs";
    extraArgs = [
      "--csum"
      "xxhash"
      "-L"
      set
    ]
    ++ extraArgs;
    postMountHook = ''
      [ ! -e ${installKey set} ] || install -D -m 0400 ${installKey set} ${config.disko.rootMountPoint}${keys.${set}}
    '';
    subvolumes."@${set}" = {
      mountpoint = mounts.${set};
      mountOptions =
        btrfs (if set == "fast" then kind else slowest (inSet set)) false
        ++ hardened
        ++ [ "nofail" ]
        ++ (
          if set == "fast" && md then
            [
              "x-systemd.device-timeout=${toString (lib.max 180 everyOpening)}"
              "x-systemd.requires=systemd-cryptsetup@fast.service"
            ]
          else
            lib.optional (
              everyOpening > systemdWaits
            ) "x-systemd.device-timeout=${toString everyOpening}"
            ++ map (disk: "x-systemd.after=unlock-${leg disk}.service") (inSet set)
        );
    };
  };

  systemLuks =
    let
      base = luks {
        name = "system";
        disk = kind;
        battery = false;
        prepare = withRoom "system" + recoverable;
        content = root // {
          subvolumes = subvolumes kind system;
        };
      };
    in
    base
    // {
      settings = base.settings // {
        keyFile = stick;
        keyFileSize = stickSize;
        keyFileTimeout = 10;
        crypttabExtraOpts = [
          "tries=0"
          "x-systemd.device-timeout=150"
        ];
      };
      extraOpenArgs = overMirror;
      enrollRecovery = false;
      additionalKeyFiles = [ recovery ];
      postCreateHook = ''
        if [ -z "''${MONAD_RECOVERY_KEPT+x}" ]; then
          (set +x && echo "Recovery passphrase of every disk of this server, kept apart from the stick: $(cat ${recovery})")
          [ -n "''${IN_DISKO_TEST+x}" ] || read -r -p "Press Enter once the recovery passphrase is kept safe."
        fi
      '';
    };

  dataContent =
    disk:
    if disk.set == "none" then
      null
    else if !onBtrfs disk then
      member "fast" disk
    else
      let
        legs = inSet disk.set;
      in
      keyed {
        name = leg disk;
        inherit (disk) set;
        inherit disk;
        content =
          if disk == carrier disk.set then
            filesystem disk.set (
              [
                "-d"
                "raid1"
                "-m"
                (metadata disk.set)
              ]
              ++ map (other: "/dev/mapper/${leg other}") (lib.tail legs)
            )
            // {
              device = "/dev/mapper/${leg (lib.head legs)}";
              preCreateHook = readable (
                lib.concatMapStringsSep " " (other: "/dev/mapper/${leg other}") legs
              );
            }
          else
            null;
      };
in
{
  config =
    lib.mkIf (config.monad.disks.enable && options.monad.disks.server.isDefined)
      {
        disko.devices = {
          disk = lib.listToAttrs (
            map (
              disk:
              lib.nameValuePair (diskName disk) {
                type = "disk";
                inherit (disk) device;
                preCreateHook = readable (
                  lib.concatMapStringsSep " " (other: other.device) disks
                );
                postCreateHook = lib.concatMapStrings (set: format set disk) (joins disk);
                content = {
                  type = "gpt";
                  partitions = {
                    esp = {
                      label = "esp-${disk.n}";
                      priority = numbers.esp;
                      device = partition "esp" disk;
                      size = "${toString bootSize}M";
                      type = "EF00";
                      content = esp (startPartition disk) [ "nofail" ];
                    };
                    system = {
                      label = "system-${disk.n}";
                      priority = numbers.system;
                      device = partition "system" disk;
                      size = "${toString server.systemSize}M";
                      content = if disk.set == "fast" then member "system" disk else null;
                    };
                    data = {
                      label = "data-${disk.n}";
                      priority = numbers.data;
                      device = partition "data" disk;
                      end =
                        if isPartner disk then
                          "-${toString server.partner.size}M"
                        else if fast == [ disk ] then
                          "-64M"
                        else
                          "-0";
                      content = dataContent disk;
                    };
                  }
                  // lib.optionalAttrs (isPartner disk) {
                    partner = {
                      label = "partner-${disk.n}";
                      priority = numbers.partner;
                      device = partition "partner" disk;
                      size = "100%";
                    };
                  };
                };
              }
            ) disks
          );

          mdadm = {
            system = array "system" systemLuks;
          }
          // lib.optionalAttrs md {
            fast = array "fast" (keyed {
              name = "fast";
              set = "fast";
              disk = kind;
              content = filesystem "fast" [ ];
              extraOpenArgs = overMirror;
              prepare = withRoom "fast";
            });
          };
        };
      };
}
