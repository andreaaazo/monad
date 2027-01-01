# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  machine,
  onEachRole,
  packages,
  workstation,
  ...
}:
let
  inherit (machine { }) config options;

  asked = import ./schema.nix { inherit lib; };

  askedElsewhere = import ./schema.nix {
    inherit lib;
    elsewhere = [ "server" ];
  };

  plan = import ./internal/installation/nix/plan.nix;

  host = (asked options.monad.host.type).fields;

  person = asked options.monad.people.type.nestedTypes.elemType;

  inherit (host.role.fields.workstation.fields) disks hibernation;

  inherit (host) user;

  inherit (person.fields) git;

  write =
    value:
    import ./internal/installation/nix/write.nix {
      host = builtins.toJSON value;
      nixpkgs = (machine { }).pkgs.path;
    };

  answers = {
    "" = 1;
    "1x" = true;
    "a name of two" = null;
    "in" = "a keyword";
    a-dash = -3;
    lines = "first\n\n  second\n";
    nested = [
      { none = [ ]; }
      [ ]
      { }
    ];
    numbers = [
      1
      2.5
    ];
    one = [ "one" ];
    signs = "a \"quoted\" \\ \${x} $\${y} ''z ''\${w}\n\ta tab, é, $";
  };

  kinds =
    field:
    [ field.kind ] ++ lib.concatMap kinds (lib.attrValues (field.fields or { }));

  numbers = lib.types.enum [
    "one"
    "two"
  ];

  read = lib.importJSON ./internal/schema/testdata/questions.json;

  find =
    kind: path: field:
    lib.optional (field.kind == kind) (lib.concatStringsSep "." path)
    ++ lib.concatLists (
      lib.mapAttrsToList (name: find kind (path ++ [ name ])) (field.fields or { })
    );

  among = values: lib.sort lib.lessThan (lib.unique values);

  together =
    found: lib.optionals (!lib.elem [ ] found) (among (lib.concatLists found));

  takenFrom =
    text: pattern:
    among (lib.concatLists (lib.filter lib.isList (builtins.split pattern text)));

  typedIn =
    file: takenFrom (builtins.readFile (./internal/installation + "/${file}"));

  ownedBy = file: takenFrom (builtins.readFile (../../modules + "/${file}"));

  sealedBy =
    name:
    takenFrom (
      lib.head (
        lib.splitString "\n}\n" (
          lib.last (
            lib.splitString "\n${name}() {\n" (builtins.readFile ../../modules/boot/seal.sh)
          )
        )
      )
    );

  typedTwice = {
    aDiskOutOfDoubt = {
      holds = [ "65" ];
      installer = typedIn "opened.go" "leftInDoubt += ([0-9]+)";
      owner = ownedBy "disks/program/cmd/monad-arrays/main.go" "exitDoubt += ([0-9]+)";
    };
    filesOfGrub = {
      holds = [
        "EFI/BOOT/BOOTX64.EFI"
        "EFI/monados/grubx64.efi"
        "EFI/monados/inputs"
        "grub/grub.cfg"
        "monados/boot.cfg"
      ];
      installer = together [
        (typedIn "starts.go" ''"([A-Za-z]+/[^"]+[.][A-Za-z]+)"'')
        (typedIn "starts.go" ''grubInputs += "([^"]+)"'')
      ];
      owner = together [
        (ownedBy "boot/seal.sh" ''[$][{]esp}/([A-Za-z0-9/]+[.][A-Za-z]+)"'')
        (ownedBy "boot/seal.sh" "stamp=[$][{]esp}/([^ ]+)")
      ];
    };
    filesOfASlot = {
      holds = [
        "grub.cfg"
        "initrd"
        "kernel"
        "parameters"
      ];
      installer = typedIn "starts.go" ''slot ?[+] ?"([^"]+)"'';
      owner = sealedBy "write_slot" ''[$][{]folder}/([a-z][^"]*)"'';
    };
    filesOfTheKeys = {
      holds = [
        "GUID"
        "bundles.json"
        "files.json"
        "gnupg"
        "grub.pub"
        "keys"
      ];
      installer = together [
        (typedIn "enroll.go" ''Join[(]folder, "([A-Z]+|[a-z]+[.]json)"'')
        (typedIn "enroll.go" ''keysFolder += "([^"]+)"'')
        (typedIn "install.go" ''Join[(]folder, "([^"]+)"'')
        (typedIn "install.go" ''grubKey += "([^"]+)"'')
      ];
      owner = together [
        (ownedBy "boot/keys.nix" ''[$][{]cfg[.]keys}/([^"]+)"'')
        (ownedBy "boot/seal.sh" "gnupg=[$][{]keys}/([^\n]+)")
        (ownedBy "boot/seal.sh" ''--pubkey="[$][{]keys}/([^"]+)"'')
      ];
    };
    newestDisks = {
      holds = [ "--newest" ];
      installer = typedIn "opened.go" ''newestFlag += "([^"]+)"'';
      owner = ownedBy "disks/program/cmd/monad-arrays/main.go" ''newest += "([^"]+)"'';
    };
    numberOfAMapper = {
      holds = [ "-" ];
      installer = typedIn "causes.go" ''HasSuffix[(]name, "([^"]+)"[+]strconv[.]Itoa[(]position[)][)]'';
      owner = ownedBy "disks/legs.nix" ''"integrity-[$][{]set}([^$]*)[$][{]disk[.]n}";'';
    };
    numberOfARoot = {
      holds = [ "-" ];
      installer = typedIn "repair.go" ''disk, _, _ := strings[.]Cut[(]filepath[.]Base[(]link[)], "([^"]+)"[)]'';
      owner = ownedBy "boot/mirror.sh" ''"[$][{]toplevel}" "[$][{]roots}/[$][{]n}([^$]*)[$][{]slot}"'';
    };
    passphraseKept = {
      holds = [ "MONAD_RECOVERY_KEPT" ];
      installer = typedIn "install.go" ''"(MONAD_[A-Z_]+)=1"'';
      owner = ownedBy "disks/server.nix" "[{](MONAD_[A-Z_]+)[+]x}";
    };
    passphrases = {
      holds = [
        "([cbdefghijklnrtuv]{8}-){7}[cbdefghijklnrtuv]{8}"
        "[cbdefghijklnrtuv]{64}"
      ];
      installer =
        let
          of = name: lib.head (typedIn "passphrase.go" "\t${name} += \"?([a-z0-9]+)");
          letters = of "letters";
          size = of "groupSize";
          groups = lib.toInt (of "groups");
        in
        [
          "([${letters}]{${size}}-){${toString (groups - 1)}}[${letters}]{${size}}"
          "[${letters}]{${toString (groups * lib.toInt size)}}"
        ];
      owner = together [
        (ownedBy "disks/server.nix" "grep -Eqx '([^']+)'")
        (ownedBy "disks/virtual.nix" "grep -Eqxz '([^']+)'")
      ];
    };
    roots = {
      holds = [ "nix/var/nix/gcroots/monad-boot" ];
      installer = typedIn "repair.go" ''oldRoots += "([^"]+)"'';
      owner = ownedBy "boot/mirror.sh" "\nroots=/([^\n]+)";
    };
    slots = {
      holds = [ "a b" ];
      installer = [
        (lib.concatStringsSep " " (typedIn "starts.go" ''"monados/([a-z]+)/"''))
      ];
      owner = sealedBy "renewed_slot" "for slot in ([^;]+);";
    };
    stickSize = {
      holds = [ "4096" ];
      installer = together [
        (typedIn "stick.go" "keySize += ([0-9]+)")
        (typedIn "stick.go" ''"bs=([0-9]+)"'')
      ];
      owner = ownedBy "disks/legs.nix" "stickSize = ([0-9]+);";
    };
    stickTable = {
      holds = [ ''label: gpt\nsize=1MiB, uuid=%s, name=monad-key\n'' ];
      installer = typedIn "stick.go" ''stickTable += "([^"]+)"'';
      owner = ownedBy "disks/program/internal/sets/stick.go" ''stickTable += "([^"]+)"'';
    };
    stickWrites = {
      holds = [
        "--wipe-partitions=always"
        "--wipe=always"
        "conv=nocreat,fsync"
        "iflag=direct"
        "iflag=fullblock"
      ];
      installer = together [
        (typedIn "stick.go" ''"(--wipe[^"]+|conv=[^"]+|iflag=[^"]+)"'')
        (typedIn "opened.go" ''pastTheCache += "([^"]+)"'')
      ];
      owner = ownedBy "disks/program/internal/sets/stick.go" ''"(--wipe[^"]+|conv=[^"]+|iflag=[^"]+)"'';
    };
    versionOfASlot = {
      holds = [ "toplevel=" ];
      installer = typedIn "starts.go" ''"([a-z]+=)"'';
      owner = sealedBy "write_slot" ''"([a-z]+=)[$][{]toplevel}"'';
    };
  };
in
{
  testTypesWhatTheBootAndTheDisksOwnAsTheyDo = {
    expr = lib.mapAttrs (_: fact: removeAttrs fact [ "holds" ]) typedTwice;
    expected = lib.mapAttrs (_: fact: {
      installer = fact.holds;
      owner = fact.holds;
    }) typedTwice;
  };

  testAsksOnlyWhatAHostFileMaySay = {
    expr = lib.attrNames host;
    expected = [
      "role"
      "stateVersion"
      "timeZone"
      "user"
    ];
  };

  testKnowsEveryRole = {
    expr = lib.attrNames host.role.fields;
    expected = [
      "cloud"
      "server"
      "workstation"
    ];
  };

  testAsksOnThePCWhatAHostFileMaySay = {
    expr = { inherit (packages.cloud.questions) person schema; };
    expected = {
      inherit person;
      schema = asked options.monad.host.type;
    };
  };

  testAsksAPersonOnlyWhoTheyAre = {
    expr = lib.attrNames person.fields;
    expected = [
      "git"
      "keyboards"
      "sshKeys"
    ];
  };

  testAsksWhoThePersonIsAndWhoUsesTheHost = {
    expr = lib.mapAttrs (_: field: removeAttrs field [ "description" ]) {
      inherit (git.fields) author email;
      inherit user;
    };
    expected = {
      author = {
        kind = "text";
        pattern = "[^[:cntrl:][:space:]<>]+( [^[:cntrl:][:space:]<>]+)*";
      };
      email = {
        kind = "text";
        pattern = "[^[:cntrl:][:space:]<>@]+@[^[:cntrl:][:space:]<>@]+";
      };
      user = {
        kind = "text";
        pattern = "[a-z_][a-z0-9_-]{0,30}";
      };
    };
  };

  testLeavesTheKeyboardsAndTheKeysUnasked = {
    expr = {
      host = find "table" [ ] (asked options.monad.host.type);
      person = find "table" [ ] person;
    };
    expected = {
      host = [ ];
      person = [
        "keyboards"
        "sshKeys"
      ];
    };
  };

  testLeavesToTheProgramOnlyTheDisksOfAServer = {
    expr = find "worked" [ ] (asked options.monad.host.type);
    expected = [
      "role.server.disks.disks"
      "role.server.disks.partner.size"
      "role.server.disks.systemSize"
    ];
  };

  testLetsThePersonLeaveOutTheSecondDisk = {
    expr = {
      bulk = disks.fields.bulk.optional;
      main = disks.fields.main ? optional;
    };
    expected = {
      bulk = true;
      main = false;
    };
  };

  testAsksForAtLeastOneKindOnTheSecondDisk = {
    expr = lib.mapAttrs (_: disk: disk.fields.holds.required) disks.fields;
    expected = {
      bulk = true;
      main = false;
    };
  };

  testOffersTheValuesOfTheSchema = {
    expr = disks.fields.main.fields.type.values;
    expected = [
      "nvme"
      "ssd"
      "hdd"
    ];
  };

  testExplainsEverySetting = {
    expr = lib.mapAttrs (_: field: field.description) {
      inherit (git.fields) author email;
      inherit hibernation;
    };
    expected = lib.mapAttrs (_: option: option.description) {
      inherit (options.monad.disks) hibernation;
      inherit (options.monad.home.git) author email;
    };
  };

  testWritesAHostAsNix = {
    expr = write {
      role.cloud.disk = "/dev/sda";
      stateVersion = "26.11";
      user = "alice";
    };
    expected = ''
      {
        role = {
          cloud = {
            disk = "/dev/sda";
          };
        };
        stateVersion = "26.11";
        user = "alice";
      }
    '';
  };

  testWritesWhatReadsBackTheSame = {
    expr = import (builtins.toFile "host.nix" (write answers));
    expected = answers;
  };

  testWritesWhatTheTestOfTheProgramReads = {
    expr = askedElsewhere (
      lib.types.submodule {
        options =
          lib.mapAttrs
            (
              name: type:
              lib.mkOption {
                inherit type;
                description = "The ${name}.";
              }
            )
            {
              choice = numbers;
              group = lib.types.submodule {
                options.inside = lib.mkOption { type = lib.types.str; };
              };
              list = lib.types.listOf numbers;
              optional = lib.types.nullOr lib.types.str;
              required = lib.types.nonEmptyListOf numbers;
              switch = lib.types.bool;
              table = lib.types.attrsOf lib.types.str;
              text = lib.types.strMatching "[a-z]+";
              variant = lib.types.attrTag {
                one = lib.mkOption { type = lib.types.submodule { }; };
                server = lib.mkOption { type = lib.types.int; };
              };
              worked = lib.types.ints.positive;
            };
      }
    );
    expected = read;
  };

  testWritesNoKindThatTheTestOfTheProgramDoesNotRead = {
    expr = lib.subtractLists (kinds read) (
      kinds (asked options.monad.host.type) ++ kinds person
    );
    expected = [ ];
  };

  testRefusesATypeItCannotAskFor = {
    expr = asked lib.types.int;
    expectedError = {
      type = "ThrownError";
      msg = "The installer does not know how to ask for";
    };
  };

  testPutsTheLogAtTheRootOfThePersistence = {
    expr = (plan config).log;
    expected = "/persist/installer.log";
  };

  testWritesTheKeyWhereTheSecretsReadIt = {
    expr = { inherit ((plan config)) key persistence; };
    expected = {
      key = "/persist/keys/age.txt";
      persistence = "/persist";
    };
  };

  testPlansEveryRoleAndTheMainDiskOfAWorkstationAlone = {
    expr = onEachRole (
      config:
      let
        planned = plan config;
      in
      builtins.deepSeq (removeAttrs planned [ "system" ]) {
        inherit (planned) mainDisk reserved;
      }
    );
    expected = {
      cloud = {
        mainDisk = null;
        reserved = null;
      };
      server = {
        mainDisk = null;
        reserved = null;
      };
      workstation = {
        mainDisk = "/dev/disk/by-id/nvme-example";
        reserved = 4096;
      };
    };
  };

  testPlansWhereEachFormatReadsItsPassphrase = {
    expr = onEachRole (config: (plan config).recovery);
    expected = {
      cloud = "/tmp/recovery";
      server = "/tmp/recovery";
      workstation = "/tmp/recovery";
    };
  };

  testPlansWhereEachServerKeepsItsIdentity = {
    expr = removeAttrs (onEachRole (config: (plan config).identity)) [
      "workstation"
    ];
    expected = lib.genAttrs [ "cloud" "server" ] (
      _: "/persist/keys/ssh_host_ed25519_key"
    );
  };

  testPlansWhatAServerNeedsWhateverItsDisks = {
    expr =
      let
        laptop = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI${lib.strings.replicate 43 "A"}";
        written = import ../../tests/server.nix;
        first = lib.head written.role.server.disks.disks;
        partner = {
          device = "/dev/disk/by-id/ata-partner";
          set = "none";
          type = "hdd";
        };
        planned =
          changes:
          let
            host = lib.recursiveUpdate written { role.server.disks = changes; };
            built =
              (machine {
                inherit host;
                settings.monad.ssh.keys = { inherit laptop; };
              }).config;
            planned = plan built;
            inherit (planned) server;
          in
          server
          // {
            inherit (planned)
              disks
              enter
              identity
              locked
              recovery
              ;
            layout = server.layout == host.role.server.disks;
            mounts = map (mount: "${mount.device} ${mount.path}") planned.mounts;
            inherit (lib.head planned.mounts) options;
            readable = planned.readable == lib.getExe built.monad.disks.readable;
          };
      in
      {
        alone = planned {
          disks = [ first ];
          fastStack = "md";
        };
        partnered = planned {
          disks = [
            first
            partner
          ];
          fastStack = "md";
          partner = {
            inherit (partner) device;
            size = 65536;
          };
        };
        twins = planned { };
        workstation = (plan config).server;
      };
    expected =
      let
        starts = lib.imap0 (
          n: disk: "/dev/disk/by-id/${disk}-part1 /boot/esp-${toString n}"
        );
        planned = arrays: disks: {
          inherit arrays;
          disks = map (disk: "/dev/disk/by-id/${disk}") disks;
          enter.laptop = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI${lib.strings.replicate 43 "A"}";
          identity = "/persist/keys/ssh_host_ed25519_key";
          layout = true;
          locked = null;
          mounts = [
            "/dev/mapper/system /"
            "/dev/mapper/system /.snapshots"
          ]
          ++ starts disks
          ++ map (path: "/dev/mapper/system ${path}") [
            "/nix"
            "/persist"
            "/persist/cache"
            "/persist/home"
            "/persist/monad"
          ];
          options = "x-initrd.mount,noatime,compress=zstd:1,nosuid,nodev,subvol=@root";
          readable = true;
          recovery = "/tmp/recovery";
        };
      in
      {
        alone = planned [ "/dev/md/fast" "/dev/md/system" ] [ "nvme-a" ];
        partnered =
          planned
            [ "/dev/md/fast" "/dev/md/system" ]
            [ "nvme-a" "ata-partner" ];
        twins = planned [ "/dev/md/system" ] [ "nvme-a" "nvme-b" ];
        workstation = null;
      };
  };

  testPlansTheDevicesThatReachTheCopiesOnAServer = {
    expr =
      let
        device = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI${lib.strings.replicate 43 "B"}";
        planned =
          host: settings:
          let
            built =
              (machine {
                host = import host;
                settings.monad.folder = {
                  signers = [ device ];
                }
                // settings;
              }).config;
            account = built.users.users.monad-folder or null;
          in
          {
            inherit ((plan built)) signers;
            startsWith = lib.optionals (account != null) (
              lib.unique (
                map (
                  line: lib.head (lib.splitString "ssh-" line)
                ) account.openssh.authorizedKeys.keys
              )
            );
          };
      in
      {
        cloud = planned ../../tests/cloud.nix { };
        closed = planned ../../tests/server.nix { carry = lib.mkForce false; };
        server = planned ../../tests/server.nix { };
        workstation = planned ../../tests/host.nix { };
      };
    expected =
      let
        carries = {
          signers = [
            "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI${lib.strings.replicate 43 "B"}"
          ];
          startsWith = [ "restrict " ];
        };
        none = {
          signers = [ ];
          startsWith = [ ];
        };
      in
      {
        cloud = carries;
        closed = none;
        server = carries;
        workstation = none;
      };
  };

  testPlansHowTheDiskOfACloudIsOpened = {
    expr = removeAttrs (onEachRole (
      config:
      let
        planned = plan config;
      in
      {
        inherit (planned) locked network password;
        enter = planned.enter != null && planned.enter == config.monad.ssh.keys;
        mounts = map (
          mount: "${mount.device} ${mount.path} ${mount.options}"
        ) planned.mounts;
      }
    )) [ "server" ];
    expected = {
      cloud = {
        enter = true;
        locked = {
          name = "system";
          start = "monad-part1";
          system = "monad-part2";
        };
        network = "/persist/etc/systemd/network/50-provider.network";
        password = "/persist/passwords/alice";
        mounts =
          let
            onSystem =
              path: subvolume: first: last:
              "/dev/mapper/system ${path} ${first}noatime,compress=zstd:1,ssd${last},subvol=@${subvolume}";
            early = "x-initrd.mount,";
            safe = ",nosuid,nodev";
          in
          [
            (onSystem "/" "root" "x-systemd.growfs,${early}" safe)
            (onSystem "/.snapshots" "snapshots" "" "${safe},noexec")
            "/dev/disk/by-partlabel/monad-part1 /boot fmask=0177,dmask=0077,noexec,nosuid,nodev,nosymfollow"
            (onSystem "/nix" "nix" early safe)
            (onSystem "/persist" "persist" early "${safe},noexec")
            (onSystem "/persist/cache" "cache" "" "")
            (onSystem "/persist/fast" "fast" "" safe)
            (onSystem "/persist/home" "home" early safe)
            (onSystem "/persist/monad" "monad" "" safe)
          ];
      };
      workstation = {
        enter = false;
        locked = null;
        mounts = [ ];
        network = null;
        password = "/persist/passwords/alice";
      };
    };
  };

  testKnowsEachDiskOfEachRoleByAPartition = {
    expr =
      let
        source = builtins.readFile ./internal/machine/machine.go;
        labels =
          name:
          lib.replaceStrings [ "\\d" ] [ "[0-9]" ] (
            lib.head (lib.match ".*\t${name} += `([^`]+)`\n.*" source)
          );
        known =
          config:
          let
            pattern = labels (
              if config.monad.host.role ? cloud then "cloudLabel" else "homeLabels"
            );
          in
          lib.mapAttrs (
            _: disk:
            lib.filter (label: lib.match pattern label != null) (
              lib.mapAttrsToList (_: part: part.label) disk.content.partitions
            )
          ) config.disko.devices.disk;
        pair = workstation {
          disks.bulk = {
            device = "/dev/disk/by-id/ata-example";
            holds = [ "data" ];
            type = "hdd";
          };
        };
      in
      onEachRole known // { workstation = known (machine { host = pair; }).config; };
    expected = {
      cloud.main = [ "monad-part2" ];
      server = {
        disk-0 = [ "system-0" ];
        disk-1 = [ "system-1" ];
      };
      workstation = {
        bulk = [ "disk-bulk-bulk" ];
        main = [ "disk-main-system" ];
      };
    };
  };

  testReadsBackEachPartitionThatStartsAMachine = {
    expr =
      onEachRole (config: {
        inherit ((plan config)) menu starts;
      })
      // {
        unsigned = {
          inherit
            (plan (machine { settings.monad.boot.enable = lib.mkForce false; }).config)
            keys
            menu
            starts
            ;
        };
      };
    expected = {
      cloud = {
        menu = false;
        starts = [ "/boot" ];
      };
      server = {
        menu = false;
        starts = [
          "/boot/esp-0"
          "/boot/esp-1"
        ];
      };
      unsigned = {
        keys = null;
        menu = false;
        starts = [ ];
      };
      workstation = {
        menu = true;
        starts = [ "/boot" ];
      };
    };
  };

  testBuildsTheInstallerWithGoAlone = {
    expr = import ../../tests/recipe.nix { inherit lib; } packages.installer;
    expected = [
      "bash"
      "default-builder.sh"
      "go"
      "source"
      "source-stdenv.sh"
      "stdenv-linux-no-cc"
    ];
  };
}
