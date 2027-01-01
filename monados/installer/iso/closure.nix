# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  pkgs,
  sources,
}:
machines:
let
  installed =
    package:
    if package.outputSpecified or false then
      [ package ]
    else
      map (output: package.${output}) (
        package.meta.outputsToInstall or [ package.outputName ]
      );

  withoutItsStart =
    machine:
    machine.extendModules {
      modules = [
        {
          _file = toString ./closure.nix;
          system.build.initialRamdisk = lib.mkForce pkgs.emptyDirectory;
        }
      ];
    };

  keepingReferences =
    initrd:
    initrd.overrideAttrs {
      contentsJSON = "";
      unsafeDiscardReferences = { };
    };

  systemOf =
    machine:
    let
      inherit (withoutItsStart machine) config;
    in
    [
      config.system.build.diskoScript
      config.system.build.toplevel
      config.system.path.inputDerivation
      (keepingReferences machine.config.system.build.initialRamdisk).inputDerivation
    ]
    ++ lib.concatMap installed config.environment.systemPackages
    ++ lib.concatMap (
      content: lib.optional (content.source != null) content.source
    ) (lib.attrValues config.boot.initrd.systemd.contents);
in
lib.concatMap systemOf machines
++ sources
++ [
  pkgs.ckbcomp
  pkgs.composefs.dev
  pkgs.erofs-utils
  pkgs.jq.dev
  pkgs.kmod.dev
  pkgs.libcap-text-verifier
  pkgs.libredirect
  pkgs.libxslt.bin
  pkgs.lklWithFirewall.lib
  pkgs.lndir
  pkgs.makeShellWrapper
  pkgs.microcode-amd
  pkgs.microcode-intel
  pkgs.python3
  pkgs.shellcheck-minimal
  pkgs.zram-generator
]
