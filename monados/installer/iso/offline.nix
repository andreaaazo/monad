# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  reference,
  server,
  sources,
  ...
}:
let
  inherit (reference) config pkgs;

  inherit (config.home-manager.users.${config.monad.users.name}) home;

  installed =
    package:
    map (output: package.${output}) (
      package.meta.outputsToInstall or [ package.outputName ]
    );

  systemOf =
    { config, ... }:
    [
      config.system.build.diskoScript
      config.system.build.toplevel
    ]
    ++ lib.concatMap installed config.environment.systemPackages
    ++ lib.concatMap (
      content: lib.optional (content.source != null) content.source
    ) (lib.attrValues config.boot.initrd.systemd.contents);

  contents =
    lib.concatMap systemOf [
      reference
      server
    ]
    ++ map (built: built.inputDerivation) (
      home.checks
      ++ lib.filter lib.isDerivation (
        lib.catAttrs "source" (
          lib.filter (file: file.enable) (lib.attrValues home.file)
        )
      )
    );
in
{
  isoImage.storeContents =
    contents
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
      pkgs.makeBinaryWrapper
      pkgs.makeShellWrapper
      pkgs.microcode-amd
      pkgs.microcode-intel
      pkgs.shellcheck-minimal
      pkgs.stdenvNoCC
      pkgs.zram-generator
    ];

  nix.settings = {
    substitute = true;
    substituters = [ ];
  };
}
