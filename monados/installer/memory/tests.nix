# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alice,
  inMemory,
  inputs,
  keyed,
  lib,
  onEachRole,
  packages,
  ...
}:
let
  key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHBsYWNlaG9sZGVyOiBub2JvZHkgaGFzIHRoaXMga2V5";

  start = data: (inMemory "alice" { people.monad.people = data; }).config;

  config = start {
    alice = keyed;
    luke = alice // {
      sshKeys.laptop = key;
    };
  };
in
{
  testHoldsASystemForEachPersonHere = {
    expr = lib.attrNames (inputs.self.lib.machines ../../.).lib.inMemory;
    expected = [
      "luke"
      "vader"
    ];
  };

  testLetsInTheOwnerAloneByKeyAlone = {
    expr = {
      inherit (config.services.openssh)
        authorizedKeysInHomedir
        generateHostKeys
        hostKeys
        startWhenNeeded
        ;
      inherit (config.services.openssh.settings)
        AllowUsers
        ClientAliveCountMax
        ClientAliveInterval
        KbdInteractiveAuthentication
        PasswordAuthentication
        PermitRootLogin
        ;
      inherit (config.systemd.generators) systemd-ssh-generator;
      keys = config.users.users.root.openssh.authorizedKeys;
      firewall = {
        inherit (config.networking.firewall)
          allowedTCPPortRanges
          allowedTCPPorts
          allowedUDPPortRanges
          allowedUDPPorts
          enable
          ;
      };
      root = {
        inherit (config.users.users.root)
          hashedPassword
          hashedPasswordFile
          initialHashedPassword
          initialPassword
          password
          ;
      };
    };
    expected = {
      AllowUsers = [ "root" ];
      ClientAliveCountMax = 3;
      ClientAliveInterval = 15;
      KbdInteractiveAuthentication = false;
      PasswordAuthentication = false;
      PermitRootLogin = "prohibit-password";
      authorizedKeysInHomedir = false;
      generateHostKeys = false;
      hostKeys = [
        {
          path = "/run/credentials/@system/ssh.identity";
          type = "ed25519";
        }
      ];
      keys = {
        keyFiles = [ ];
        keys = [ "${keyed.sshKeys.laptop} laptop" ];
      };
      firewall = {
        allowedTCPPortRanges = [ ];
        allowedTCPPorts = [ 22 ];
        allowedUDPPortRanges = [ ];
        allowedUDPPorts = [ ];
        enable = true;
      };
      root = {
        hashedPassword = null;
        hashedPasswordFile = null;
        initialHashedPassword = null;
        initialPassword = null;
        password = null;
      };
      startWhenNeeded = false;
      systemd-ssh-generator = "/dev/null";
    };
  };

  testHoldsNoDiskOfAnOldCache = {
    expr = lib.elem "bcache-tools" (
      map lib.getName (
        config.services.udev.packages ++ config.boot.initrd.services.udev.packages
      )
    );
    expected = false;
  };

  testRefusesAnOwnerWithNoKey = {
    expr = (start { inherit alice; }).system.build.memory.drvPath;
    expectedError.msg = "Nobody could enter the system in memory: alice has no key";
  };

  testRefusesAnInventedOwner = {
    expr =
      (start {
        alice = keyed // {
          placeholder = true;
        };
      }).system.build.memory.drvPath;
    expectedError.msg = "The data of alice are invented";
  };

  testTheCommandBringsItsPrograms = {
    expr = lib.filter (program: lib.hasInfix "-${program}-" packages.cloud.text) [
      "cpio"
      "git-minimal"
      "nixfmt"
      "openssh"
    ];
    expected = [
      "cpio"
      "openssh"
    ];
  };

  testTheCommandKnowsTheCodeByAFileOfIt = {
    expr = map (file: builtins.pathExists (../../. + "/${file}")) (
      builtins.match ".*redactFile *= \"([^\"]*)\".*" (
        builtins.readFile ../program/internal/installation/prepare.go
      )
    );
    expected = [ true ];
  };

  testTheCommandKnowsItsQuestions = {
    expr = lib.hasInfix "\nMONADOS_QUESTIONS=" packages.cloud.text;
    expected = true;
  };

  testTheCommandGivesTheServerItsProgram = {
    expr = lib.hasInfix "\nMONADOS_SERVER=${builtins.unsafeDiscardStringContext packages.cloud-server.outPath}\n" packages.cloud.text;
    expected = true;
  };

  testTakesNothingUnsignedByItsSettingsNorThoseOfTheServer = {
    expr =
      map
        ({ nix, ... }: {
          inherit (nix) extraOptions;
          settings = lib.filterAttrs (
            name: _:
            name == "require-sigs"
            || lib.hasInfix "substitut" name
            || lib.hasInfix "trusted-public-keys" name
          ) nix.settings;
        })
        [
          config
          (onEachRole (config: config)).cloud
        ];
    expected = lib.replicate 2 {
      extraOptions = "";
      settings = {
        require-sigs = true;
        substituters = [ "https://cache.nixos.org/" ];
        trusted-public-keys = [
          "cache.nixos.org-1:6NCHdD59X431o0gWypbMrAURkbJ16ZPMQFGspcDShjY="
        ];
        trusted-substituters = [ ];
      };
    };
  };

  testTheServerGetsOfGnupgWhatItsInstallerCallsAlone = {
    expr = lib.concatLists (
      lib.filter lib.isList (
        builtins.split "-(gnupg[^/]*)/bin" packages.cloud-server.text
      )
    );
    expected = [ "gnupg-programs" ];
  };

  testTheServerGetsWhatTheSystemInMemoryLacks = {
    expr =
      lib.all (program: lib.hasInfix "-${program}-" packages.cloud-server.text)
        [
          "age-without-plugins"
          "btrfs-progs"
          "cryptsetup"
          "mdadm"
          "mkpasswd"
          "sbctl"
        ];
    expected = true;
  };

  testHoldsTheProgramsThatReadTheHardware = {
    expr = lib.subtractLists (map lib.getName config.environment.systemPackages) [
      "lvm2"
      "nixos-facter"
      "systemd"
      "util-linux"
    ];
    expected = [ ];
  };

  testLetsTheCopiesOfThePcComeCompressed = {
    expr = config.services.openssh.settings.Compression or null;
    expected = null;
  };

  testStartsFromAnInitrdWithoutTpmNorDrivers = {
    expr = {
      inherit (config.boot.initrd) availableKernelModules kernelModules;
      tpm2 = config.boot.initrd.systemd.tpm2.enable;
    };
    expected = {
      availableKernelModules = [
        "autofs"
        "efivarfs"
        "erofs"
        "loop"
        "overlay"
        "squashfs"
      ];
      kernelModules = [
        "loop"
        "overlay"
      ];
      tpm2 = false;
    };
  };

  testTakesTheStaticAddressesThatTheCommandCarries = {
    expr = {
      inherit (config.services.resolved) enable;
      inherit (config.services.resolved.settings.Resolve) FallbackDNS;
      inherit (config.systemd.services.systemd-network-generator) wantedBy;
      hasIP = lib.elem "iproute2" (map lib.getName config.environment.systemPackages);
      hasUnit = lib.elem "systemd-network-generator.service" config.systemd.additionalUpstreamSystemUnits;
    };
    expected = {
      FallbackDNS = [
        "9.9.9.9"
        "2620:fe::fe"
      ];
      enable = true;
      hasIP = true;
      hasUnit = true;
      wantedBy = [ "sysinit.target" ];
    };
  };

  testReadsTheBackupOfAHalfWrittenTable = {
    expr = lib.elem "gpt" config.boot.kernelParams;
    expected = true;
  };

  testSpeaksOnTheScreenAndOnTheSerialLine = {
    expr = builtins.filter (
      parameter: builtins.match "console=.*" parameter != null
    ) config.boot.kernelParams;
    expected = [
      "console=ttyS0"
      "console=tty0"
    ];
  };
}
