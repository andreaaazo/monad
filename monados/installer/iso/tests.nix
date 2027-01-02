# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  inMemory,
  inputs,
  isoOf,
  keyed,
  lib,
  machine,
  nixosSystem,
  offline,
  packages,
  ...
}:
let
  inherit (offline) reference server;

  iso = nixosSystem {
    modules = [
      ./.
      {
        _file = toString ./tests.nix;
        _module.args = {
          inherit (packages) installer;
          inherit server;
        };
        nixpkgs.hostPlatform = "x86_64-linux";
      }
    ];
  };

  contents =
    (import ./offline.nix {
      inherit lib reference server;
      sources = [ ];
    }).isoImage.storeContents;

  carries = content: lib.elem "${content}" (map toString contents);

  carriedInputs = lib.filter (
    content:
    lib.isDerivation content && lib.hasPrefix "inputDerivation" content.name
  ) contents;

  namedIn =
    value:
    lib.concatLists (
      lib.mapAttrsToList (
        recipe:
        {
          outputs ? [ ],
          ...
        }:
        map (output: "${recipe}^${output}") outputs
      ) (builtins.getContext (builtins.toJSON value))
    );

  programOf =
    revision: reference:
    import ./program.nix {
      inherit lib reference revision;
      inherit (iso) config pkgs;
      choices = { };
      data = "/data";
      inherit (packages) installer;
      repository = "/repository";
      inherit (iso._module.args) schema;
    };

  program = programOf null;

  writtenBy =
    program:
    builtins.fromJSON (
      builtins.unsafeDiscardStringContext
        program.environment.etc."installer.json".text
    );

  written = writtenBy (program (machine { }));

  carriedOf =
    folder: hosts:
    let
      data = toString (
        import ./data.nix {
          inherit folder hosts lib;
          secrets = [ ];
        }
      );
    in
    map (file: lib.removePrefix "${data}/" (toString file)) (
      lib.filesystem.listFilesRecursive data
    );

  taking =
    packages:
    let
      machine = {
        config = {
          boot.initrd.systemd.contents = { };
          environment.systemPackages = packages;
          system = {
            build = {
              diskoScript = null;
              initialRamdisk.overrideAttrs = _: { inputDerivation = null; };
              toplevel = null;
            };
            path.inputDerivation = null;
          };
        };
        extendModules = _: machine;
      };
    in
    machine;

  startless =
    machine:
    machine.extendModules {
      modules = [
        { system.build.initialRamdisk = lib.mkForce iso.pkgs.emptyDirectory; }
      ];
    };

  sectionOf =
    title:
    lib.head (
      lib.splitString "\n## " (
        lib.last (lib.splitString "\n## ${title}\n" (builtins.readFile ../README.md))
      )
    );

  readBy =
    struct:
    let
      source = builtins.readFile ../program/internal/installation/image.go;
      after = lib.last (lib.splitString "\ntype ${struct} struct {\n" source);
    in
    lib.sort lib.lessThan (
      lib.concatLists (
        lib.filter lib.isList (
          builtins.split "json:\"([^\",]+)" (lib.head (lib.splitString "\n}\n" after))
        )
      )
    );

  pathsOf =
    path: field:
    if field ? fields then
      lib.concatLists (
        lib.mapAttrsToList (name: pathsOf (path ++ [ name ])) field.fields
      )
    else
      [ path ];
in
{
  testMakesTheMirrorsOfAServerAndStartsNoneItFinds = {
    expr =
      let
        inherit (iso.config) boot environment services;
        starts = text: lib.elem "AUTO -all" (lib.splitString "\n" text);
      in
      {
        rules = map (udev: lib.elem iso.pkgs.mdadm udev.packages) [
          services.udev
          boot.initrd.services.udev
        ];
        none = map starts [
          environment.etc."mdadm.conf".text
          boot.initrd.systemd.contents."/etc/mdadm.conf".text
        ];
      };
    expected = {
      rules = [
        true
        true
      ];
      none = [
        true
        true
      ];
    };
  };

  testIsCompressedWithoutTheRacesOfMksquashfs = {
    expr =
      map
        (
          { pkgs, ... }:
          let
            inherit (pkgs.squashfs-tools) patches version;
            names = map (patch: patch.name) patches;
          in
          lib.versionAtLeast version "4.7.6"
          || lib.all (fix: lib.elem "${fix}.patch" names) [
            "58f659e105c6f42343805b9204ecd6657c482dc2"
            "c96f0ecd47aabedd489dc0f8241894c8d068ce4f"
          ]
        )
        [
          iso
          (inMemory "alice" { alice.monad.people.alice = keyed; })
        ];
    expected = [
      true
      true
    ];
  };

  testOpensFastRatherThanSmall = {
    expr =
      let
        inherit
          (iso.config.system.build.image.override {
            squashfsContents = [ iso.pkgs.emptyFile ];
          })
          squashfsCommand
          ;
      in
      builtins.match ".* -comp ([^\\]*) \\\\.*" (
        builtins.unsafeDiscardStringContext squashfsCommand
      );
    expected = [ "zstd -Xcompression-level 6" ];
  };

  testAsksNoCacheForWhatItLacks = {
    expr = lib.filter (lib.hasInfix "substitute") (
      lib.splitString "\n" iso.config.environment.etc."nix/nix.conf".source.text
    );
    expected = [
      "substitute = true"
      "substituters = "
      "trusted-substituters = "
    ];
  };

  testCarriesWhatMakesEachFileAndCheckOfTheHome = {
    expr =
      let
        offline = import ./offline.nix {
          inherit lib;
          reference = machine {
            settings.home-manager.users.alice =
              { pkgs, ... }:
              let
                example = name: pkgs.runCommandLocal "example-${name}" { } "touch $out";
              in
              {
                home = {
                  checks = map example [
                    "check"
                    "other-check"
                  ];
                  file = {
                    example.source = example "file";
                    example-off.enable = false;
                  };
                };
                xdg.configFile.example.source = example "setting";
              };
          };
          server = taking [ ];
          sources = [ ];
        };
      in
      lib.sort lib.lessThan (
        lib.filter (lib.hasPrefix "inputDerivation-example-") (
          lib.catAttrs "name" (lib.filter lib.isDerivation offline.isoImage.storeContents)
        )
      );
    expected = [
      "inputDerivation-example-check"
      "inputDerivation-example-file"
      "inputDerivation-example-other-check"
      "inputDerivation-example-setting"
    ];
  };

  testCarriesTheWholeSystemOfEachRoleAndItsFormat = {
    expr =
      map
        (
          { config, pkgs, ... }@machine:
          let
            initrd = config.system.build.initialRamdisk;
            held = lib.concatMap (input: namedIn input.drvAttrs) (
              lib.filter (input: input.name == "inputDerivation-${initrd.name}") carriedInputs
            );
          in
          {
            role = lib.attrNames config.monad.host.role;
            built = carries initrd;
            format = carries config.system.build.diskoScript;
            initrdLacks = lib.subtractLists held (namedIn {
              inherit (initrd) compress nativeBuildInputs;
              inherit (pkgs) stdenvNoCC;
            });
            packages = lib.all (
              package: lib.any (output: carries package.${output}) package.outputs
            ) config.environment.systemPackages;
            path = carries config.system.path.inputDerivation;
            start = lib.all (content: content.source == null || carries content.source) (
              lib.attrValues config.boot.initrd.systemd.contents
            );
            system = carries (startless machine).config.system.build.toplevel;
          }
        )
        [
          reference
          server
        ];
    expected =
      map
        (role: {
          role = [ role ];
          built = false;
          format = true;
          initrdLacks = [ ];
          packages = true;
          path = true;
          start = true;
          system = true;
        })
        [
          "workstation"
          "server"
        ];
  };

  testCarriesNoCompilerAmongItsBuildTools = {
    expr =
      let
        inherit (reference) pkgs;
        tools = import ./closure.nix {
          inherit lib pkgs;
          sources = [ ];
        } [ ];
      in
      lib.intersectLists (map toString tools) (
        map toString [
          pkgs.makeBinaryWrapper
          pkgs.stdenv
          pkgs.stdenv.cc
        ]
      );
    expected = [ ];
  };

  testEachHostBuildsAnInitrdOfItsOwnSoNoneIsCarried = {
    expr =
      let
        named =
          name:
          (machine { settings.networking.hostName = lib.mkForce name; })
          .config.system.build.initialRamdisk.outPath;
      in
      named "attic" == named "web";
    expected = false;
  };

  testCarriesOfAPackageTheOutputThatTheSystemTakes = {
    expr =
      let
        inherit (iso.pkgs) libressl;
        namesIn =
          packages:
          let
            carried = map toString (
              import ./closure.nix {
                inherit lib;
                inherit (iso) pkgs;
                sources = [ ];
              } [ (taking packages) ]
            );
          in
          lib.filter (output: lib.elem "${libressl.${output}}" carried) libressl.outputs;
      in
      {
        chosen = namesIn [ libressl.nc ];
        whole = namesIn [ libressl ];
      };
    expected = {
      chosen = [ "nc" ];
      whole = [
        "bin"
        "man"
      ];
    };
  };

  testCarriesWhatBuildsTheCheckThatKeepsPerlOutOfAServer = {
    expr =
      let
        inherit (server) pkgs;
        tools = map toString (
          import ./closure.nix {
            inherit lib pkgs;
            sources = [ ];
          } [ ]
        );
        inherit (server.config.system.systemBuilderArgs.closureInfo) nativeBuildInputs;
      in
      map (tool: lib.elem "${lib.getDev tool}" tools) (
        lib.filter (tool: lib.getName tool == "jq") nativeBuildInputs
      );
    expected = [ true ];
  };

  testHoldsNoProgramOfGrubWhichNixpkgsStillBrings = {
    expr = {
      held = lib.filter (lib.hasInfix "grub") (
        map lib.getName iso.config.environment.systemPackages
      );
      brought = lib.any (
        { file, value }:
        lib.hasSuffix "/iso-image.nix" file && lib.elem iso.pkgs.grub2 value
      ) iso.options.environment.systemPackages.definitionsWithLocations;
    };
    expected = {
      held = [ ];
      brought = true;
    };
  };

  testCarriesNoInputsThatForgetWhatTheyName = {
    expr = map (input: input.name) (
      lib.filter (input: input.unsafeDiscardReferences.out or false) carriedInputs
    );
    expected = [ ];
  };

  testCarriesTheProgramThatWritesTheTextOfEtc = {
    expr =
      map
        (
          { config, pkgs, ... }:
          let
            etc = import "${inputs.nixpkgs}/nixos/modules/system/etc/etc.nix" {
              inherit config lib;
              pkgs = pkgs // {
                runCommandLocal = _: _: lib.id;
              };
            };
          in
          map (program: carries (lib.head program)) (
            lib.filter lib.isList (
              builtins.split "(${builtins.storeDir}/[^/ ]+)/bin/" etc.config.system.build.etcMetadataImage
            )
          )
        )
        [
          reference
          server
        ];
    expected = [
      [ true ]
      [ true ]
    ];
  };

  testShowsTheDisksOfEveryCardThatAServerKnows = {
    expr = {
      firmware = map (pack: pack.outPath) iso.config.hardware.firmware.paths;
      without = server.config.hardware.firmware.paths == [ ];
    };
    expected = {
      firmware = lib.filter (lib.hasInfix "linux-firmware") (
        map (pack: pack.outPath) reference.config.hardware.firmware.paths
      );
      without = false;
    };
  };

  testCarriesTheFolderWithThePeopleAndTheHostsAskedAlone = {
    expr = {
      everyone = carriedOf ../../. [ ];
      one = carriedOf ../../. [ "lando" ];
    };
    expected =
      let
        everyone = [
          ".gitignore"
          "flake.lock"
          "flake.nix"
          "people/luke/person.nix"
          "people/vader/person.nix"
        ];
      in
      {
        inherit everyone;
        one = [
          ".gitignore"
          "flake.lock"
          "flake.nix"
          "hosts/lando/facter.json"
          "hosts/lando/host.nix"
          "hosts/lando/key.pub"
          "people/luke/person.nix"
          "people/vader/person.nix"
        ];
      };
  };

  testRefusesAFolderWithoutItsLock = {
    expr = carriedOf ../../template [ ];
    expectedError.msg = "has no flake.lock: run in that folder: nix flake update --flake path:.";
  };

  testSaysWhereTheFolderAndTheCodeAre = {
    expr =
      map
        (revision: {
          inherit (writtenBy (programOf revision (machine { }))) code data revision;
        })
        [
          null
          "1234"
        ];
    expected = [
      {
        code = "path:/repository?dir=monados";
        data = "/data";
        revision = "";
      }
      {
        code = "path:/repository?dir=monados&rev=1234";
        data = "/data";
        revision = "1234";
      }
    ];
  };

  testCarriesTheReferencesAtTheCommitOfTheHostsItMakes = {
    expr =
      let
        iso = isoOf {
          choices = { };
          data = "/data";
        };
        inherit (iso._module) args;
      in
      map (machine: machine.config.system.configurationRevision) [
        args.reference
        args.server
      ];
    expected = lib.replicate 2 (inputs.self.rev or null);
  };

  testNamesTheStickItStartedFrom = {
    expr = written.volume;
    expected = iso.config.isoImage.volumeID;
  };

  testWritesEachNameThatTheProgramReadsAndNoOther = {
    expr = {
      image = lib.attrNames written;
      installed = lib.attrNames written.installed;
      mounts = lib.unique (map lib.attrNames written.installed.mounts);
    };
    expected = {
      image = readBy "Image";
      installed = readBy "Installed";
      mounts = [ (readBy "Mount") ];
    };
  };

  testLetsNobodyInByTheNetwork = {
    expr =
      let
        inherit (iso.config)
          boot
          networking
          services
          systemd
          ;
      in
      {
        firewall = {
          inherit (networking.firewall)
            allowedTCPPortRanges
            allowedTCPPorts
            allowedUDPPortRanges
            allowedUDPPorts
            enable
            extraInputRules
            interfaces
            trustedInterfaces
            ;
        };
        initrd = boot.initrd.network.enable;
        sockets = lib.attrNames systemd.sockets;
        sshd = services.openssh.enable;
      };
    expected = {
      firewall = {
        allowedTCPPortRanges = [ ];
        allowedTCPPorts = [ ];
        allowedUDPPortRanges = [ ];
        allowedUDPPorts = [ ];
        enable = true;
        extraInputRules = "";
        interfaces = { };
        trustedInterfaces = [ "lo" ];
      };
      initrd = false;
      sockets = [
        "nix-daemon"
        "systemd-journald-audit"
        "systemd-networkd"
        "systemd-networkd-varlink-metrics"
        "systemd-pcrextend"
      ];
      sshd = false;
    };
  };

  testStartsFromAUsbStickByBiosAndByUefi = {
    expr = {
      inherit (iso.config.system.build.image)
        bootable
        bootImage
        efiBootable
        efiBootImage
        usbBootable
        ;
    };
    expected = {
      bootable = true;
      bootImage = "/isolinux/isolinux.bin";
      efiBootable = true;
      efiBootImage = "boot/efi.img";
      usbBootable = true;
    };
  };

  testKeepsOfSyslinuxOnlyWhatBiosLoads = {
    expr =
      lib.replaceStrings
        (map builtins.unsafeDiscardStringContext [ "${server.pkgs.syslinux}" ])
        [ "nixpkgs" ]
        (builtins.unsafeDiscardStringContext iso.pkgs.syslinux.buildCommand);
    expected = ''
      mkdir --parents "$out/share"
      cp --recursive nixpkgs/share/syslinux "$out/share"
    '';
  };

  testCarriesTheKeyThatMicrosoftPublishes = {
    expr = builtins.hashFile "sha1" (
      import ./microsoft-kek.nix { inherit (iso) pkgs; }
    );
    expected = "459ab6fb5e284d272d5e3e6abc8ed663829d632b";
  };

  testKnowsWhichNamesExistForEachSettingThatTakesOne = {
    expr = map (lib.concatStringsSep ".") (
      lib.filter (path: written.folders ? ${lib.last path}) (
        pathsOf [ ] written.schema
      )
    );
    expected = [
      "role.workstation.keyboard.layout"
      "timeZone"
    ];
  };

  testOffersNoRoleThatAStickCannotInstall = {
    expr = lib.attrNames written.schema.fields.role.fields;
    expected = [
      "server"
      "workstation"
    ];
  };

  testAsksForThePersonApartFromTheHost = {
    expr = map (lib.concatStringsSep ".") (pathsOf [ ] written.person);
    expected = [
      "git.author"
      "git.email"
      "keyboards"
      "sshKeys"
    ];
  };

  testSaysOnWhichLayoutItTypes = {
    expr = written.keyMap;
    expected = "us";
  };

  testJudgesTheDisksOfAServerByTheProgramThatStartsIt = {
    expr = written.arrays;
    expected = builtins.unsafeDiscardStringContext server.config.boot.initrd.systemd.extraBin.monad-arrays;
  };

  testOpensAServerByTheNameAndTheMountsOfAWorkstation = {
    expr =
      let
        inherit (server.config) disko fileSystems;
      in
      {
        inherit (disko.devices.mdadm.system.content) name;
        mounts =
          map
            (path: {
              inherit path;
              inherit (fileSystems.${path}) device;
              options = lib.concatStringsSep "," fileSystems.${path}.options;
            })
            [
              "/nix"
              "/persist"
            ];
      };
    expected = { inherit (written.installed) mounts name; };
  };

  testSaysWhereAnInstalledMachineKeepsItsKeys = {
    expr = written.installed;
    expected = {
      key = "/persist/keys/age.txt";
      keys = "/persist/keys/sbctl";
      label = "disk-main-system";
      mounts = [
        {
          device = "/dev/mapper/system";
          options = "x-initrd.mount,noatime,compress=zstd:1,nosuid,nodev,subvol=@nix";
          path = "/nix";
        }
        {
          device = "/dev/mapper/system";
          options = "x-initrd.mount,noatime,compress=zstd:1,nosuid,nodev,noexec,subvol=@persist";
          path = "/persist";
        }
      ];
      name = "system";
    };
  };

  testTheStepsNameWhatAnInstalledMachineHas = {
    expr =
      let
        inherit (written.installed) keys label name;
        inherit (reference.config.disko.devices.disk.bulk.content.partitions) bulk;
        kept = lib.tail written.installed.mounts;
        lacks = title: lib.filter (words: !lib.hasInfix words (sectionOf title));
      in
      lacks "A Machine with Secure Boot On Does Not Start" (
        [
          "cryptsetup open /dev/disk/by-partlabel/${label} ${name}`"
          "mount --mkdir --options ro,subvol=/ ${(lib.head kept).device} /mnt`"
          "`${bulk.label}`"
          "`${bulk.content.name}`"
        ]
        ++ map (
          mount: "`/mnt/${lib.last (lib.splitString "subvol=" mount.options)}`"
        ) kept
      )
      ++ lacks "Take the Keys of monadOS Out of the Firmware" [
        "sbctl -- reset --partial db --cert-files ${keys}/keys/db/db.pem`"
        "sbctl -- reset --partial KEK --cert-files ${keys}/keys/KEK/KEK.pem`"
      ];
    expected = [ ];
  };

  testFiltersTheReportsWithNoFileOfTheRepository = {
    expr =
      lib.mapAttrs
        (
          _: image:
          import (builtins.toFile "redact.nix" image.redact) {
            report = builtins.toJSON {
              hardware.disk = [
                {
                  model = "Fast";
                  serial = "S7KHNJ0X000000X";
                }
              ];
            };
          }
        )
        {
          iso = written;
          pc = packages.cloud.questions;
        };
    expected =
      let
        filtered = {
          public.hardware.disk = [ { model = "Fast"; } ];
          unknown = [ ];
        };
      in
      {
        iso = filtered;
        pc = filtered;
      };
  };

  testTheFirstScreenSaysHowToTypeOnAnotherKeyboard = {
    expr = lib.head (
      lib.splitString "\n" (program null).services.getty.helpLine.content
    );
    expected = "This USB stick types as a \"us\" keyboard. For yours: loadkeys it, or de, fr, es";
  };

  testAMachineWithoutItsDiskNamesStepsThatTheStickHolds = {
    expr =
      let
        inherit (machine { }) config;
        inherit (config.disko.devices.disk) main;
        inherit (main.content.partitions) ESP system;
        said = lib.last config.boot.initrd.systemd.services.emergency.serviceConfig.ExecStartPre;
        stick = program (machine { });
        steps = builtins.readFile stick.environment.etc."installer.md".source;
        folder = "/mnt${config.monad.nix.repository}";
        named = lib.replaceStrings [ main.device ] [ "$disk" ];
        mount =
          path:
          let
            inherit (config.fileSystems.${path}) device options;
          in
          "mount --mkdir --options ${lib.last options} ${device} /mnt${lib.removeSuffix "/" path}\n";
      in
      {
        help = lib.hasInfix "less /etc/installer.md" stick.services.getty.helpLine.content;
        section = lib.all (lib.hasInfix "The PC Does Not Find Its Disk") [
          said.text
          steps
        ];
        steps = lib.hasInfix (lib.concatStrings [
          "\ncryptsetup open ${named system.device} ${system.content.name}\n"
          (lib.concatMapStrings mount [
            "/"
            "/nix"
            "/persist"
            "/persist/monad"
          ])
          "mount --mkdir ${named ESP.device} /mnt/boot\n"
          "nano ${folder}/hosts/<name of the host>/host.nix\n"
          "nixos-install --no-root-password --no-channel-copy \\\n"
          "  --option substituters https://cache.nixos.org \\\n"
          "  --flake 'path:${folder}#<name of the host>'\n"
        ]) steps;
      };
    expected = {
      help = true;
      section = true;
      steps = true;
    };
  };

  testTheStepsHoldTheCommandsOfTheIso = {
    expr =
      lib.filter (words: !lib.hasInfix words (builtins.readFile ../README.md))
        [
          "' flake init --template 'github:andreaaazo/monad/stable?dir=monados'\n"
          "' flake update --flake path:.\n"
          "' build --out-link ~/monados-iso 'path:.#iso'\n"
          "`sudo dd if=$HOME/monados-iso/iso/<file>.iso of=/dev/disk/by-id/usb-<name> bs=4M conv=nocreat,fsync`."
          "`iso-<name of the host>` in place of `iso`"
          "`installer install <name of the host>`."
          "`installer enroll <name of the host>`, which"
          "`installer repair <name of the host>`, with"
          "`cmp --ignore-initial=4 /sys/firmware/efi/efivars/db{,Default}-*`. If it prints"
        ];
    expected = [ ];
  };

  testTheStepsOfAServerSayWhatItsScreensSay = {
    expr =
      let
        steps = lib.replaceStrings [ "\n   " ] [ " " ] (builtins.readFile ../README.md);
        unlike =
          file:
          lib.filterAttrs (
            says: step:
            !(
              lib.hasInfix says (builtins.readFile (../.. + "/${file}"))
              && lib.hasInfix step steps
            )
          );
      in
      lib.filterAttrs (_: found: found != { }) (
        lib.mapAttrs unlike {
          "installer/program/internal/installation/bios.go" = {
            "A new disk goes in while the server runs" = "put a new disk in while it runs.";
            "in the start order, put before any USB stick:" =
              "In the start order put before any USB stick the disks that the photo names, in its order:";
          };
          "installer/program/internal/installation/install.go" = {
            "= \"erase\"" = "4. Type `erase`,";
          };
          "installer/program/internal/installation/installation.go" = {
            " is ready" = "It ends with `<name of the host> is ready`.";
          };
          "installer/program/internal/installation/server.go" = {
            "BECOMES THE KEY, erased too" = "Under `BECOMES THE KEY, erased too` is";
            "Done. The log of this installation" = "until the screen says `Done`:";
            "ERASED, with every file on it" = "Under `ERASED, with every file on it` is";
            "NOT TOUCHED" = "Under `NOT TOUCHED` is";
            "THE KEY, erased too" = "and the stick that stays with it, are erased whole.";
          };
          "modules/boot/mirror.sh" = {
            "%s is written for good" = "It answers that the version is written for good:";
          };
          "modules/disks/greeting.nix" = {
            "disks: whole" = "The first lines say `disks: whole`.";
            "not whole" = "If they say `not whole`,";
          };
          "installer/program/internal/remote/identity.go" = {
            "start\nthe rescue system on that page, log in on its console, by the password" =
              "start the rescue system on the page of the provider, and log in on its console by the password";
            "ssh-keygen -l -f /etc/ssh/ssh_host_ed25519_key.pub" =
              "There run `ssh-keygen -l -f /etc/ssh/ssh_host_ed25519_key.pub`, which prints the line";
          };
          "modules/folder/program/internal/restore/asks.go" = {
            "= \"no\"" = "Only after a `no` it takes the one of the server;";
            "flake update " =
              "if it then gives a command for `flake.lock`, type it before anything else.";
            "Does someone else have a PC of yours, or may they have had one since" =
              "whether someone else has a PC of yours, or may have had one since a day that it names.";
          };
          "modules/health/greeting.nix" = {
            "clock, space: no fault" =
              "It is well when the first lines say `services, clock, space: no fault`,";
            "services, clock, space: no fault" = "and `services, clock, space: no fault`.";
          };
        }
      );
    expected = { };
  };

  testTheStepsOfAServerNameItsKeysAndItsDisks = {
    expr =
      let
        inherit (server.config.disko) devices;
        inherit (devices.disk.disk-0.content.partitions) system;
        steps = sectionOf "Install a Server";
      in
      lib.filter (words: !lib.hasInfix words steps) [
        "`installer prepare <name of the host>`"
        "Run `installer install <name of the host>`"
        "ssh-keygen -t ed25519 -f ~/.ssh/server\n"
        "ssh-keygen -t ed25519 -f ~/.ssh/server-second\n"
        "     IdentityFile ~/.ssh/server\n"
        "ssh -F none -o IdentitiesOnly=yes -i ~/.ssh/server-second <you>@<address>\n"
        "`lsblk --output PARTLABEL,ROTA | grep ${lib.removeSuffix "0" system.label}`"
        "\n   sshKeys = {\n     first = \"ssh-ed25519 "
        ''
          ${"   "}for disk in /dev/disk/by-partlabel/${system.label} /dev/md/${devices.mdadm.system.name}; do
               sudo nix run nixpkgs#fio -- --readonly --filename=$disk --rw=randread --direct=1 \
                 --ioengine=io_uring --size=1G --time_based --runtime=20 --name=4k --bs=4k \
                 --iodepth=1 --name=128k --stonewall --bs=128k --iodepth=2 | grep READ
             done
        ''
      ];
    expected = [ ];
  };

  testTheStepsWithoutThePcAreTypedOnTheServer = {
    expr =
      let
        section = sectionOf "Update a Server without Your PC";
      in
      map (block: lib.trim (lib.head (lib.splitString "```" block))) (
        lib.tail (lib.splitString "```bash\n" section)
      );
    expected =
      let
        enter = "ssh -F none -o IdentitiesOnly=yes -i ~/server-second <person>@<address>";
      in
      [
        "install -m 600 <file of the second key> ~/server-second"
        enter
        "sudo chmod g+w /var/lib/monad-folder"
        "sudo pkill --signal KILL --uid monad-folder || true"
        "cp --recursive --no-preserve=mode --no-target-directory /etc/monad ~/monad"
        "cd ~/monad"
        "rm --recursive --force devices"
        "cat people/<person>/person.nix"
        "sed --in-place '/ <lost> = /d' people/<person>/person.nix"
        "nh os test --update path:."
        "exit"
        enter
        "cd ~/monad"
        "nh os switch path:."
        "sudo systemctl reboot"
        enter
        "sudo monad-boot confirm <version>"
        "sudo monad-boot retire"
        "sudo nix-env --profile /nix/var/nix/profiles/system --delete-generations old"
        "exit"
        "rm ~/server-second"
      ];
  };

  testHoldsTheProgramsThatARepairAsksOrTypes = {
    expr =
      let
        repair = import ./recovery.nix { inherit (iso) pkgs; };
      in
      {
        imported = lib.elem ./recovery.nix (import ./.).imports;
        install = repair.system.tools.nixos-install.enable;
        missing = lib.subtractLists repair.environment.systemPackages [
          iso.pkgs.btrfs-progs
          iso.pkgs.cryptsetup
          iso.pkgs.kbd
          iso.pkgs.less
          iso.pkgs.nano
        ];
        lvm = iso.config.services.lvm.enable;
        raid = iso.config.boot.swraid.enable;
      };
    expected = {
      imported = true;
      install = true;
      missing = [ ];
      lvm = true;
      raid = true;
    };
  };

  testHoldsNoDiskOfAnOldCache = {
    expr = lib.elem "bcache-tools" (
      map lib.getName (
        iso.config.services.udev.packages
        ++ iso.config.boot.initrd.services.udev.packages
      )
    );
    expected = false;
  };

  testCarriesNoFormatter = {
    expr = lib.elem "nixfmt" (
      map lib.getName (program null).environment.systemPackages
    );
    expected = false;
  };

  testCarriesOfGnupgWhatItCallsAlone = {
    expr = lib.filter (lib.hasPrefix "gnupg") (
      map lib.getName (program null).environment.systemPackages
    );
    expected = [ "gnupg-programs" ];
  };

  testCarriesTheProgramsThatMakeAndEnrollTheKeys = {
    expr = map lib.getName (
      lib.subtractLists (program null).environment.systemPackages [
        packages.installer.age
        packages.installer.gnupg
        iso.pkgs.sbctl
      ]
    );
    expected = [ ];
  };
}
