# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  nixpkgs.overlays = [
    (_: prev: {
      squashfs-tools = prev.squashfs-tools.overrideAttrs (old: {
        patches = lib.unique (
          old.patches
          ++ lib.optionals (lib.versionOlder old.version "4.7.6") [
            (prev.fetchpatch {
              url = "https://github.com/plougher/squashfs-tools/commit/c96f0ecd47aabedd489dc0f8241894c8d068ce4f.patch";
              hash = "sha256-Wu6FrTuScKfNVOHuqCzCFTeMD7wG6/aHE/0LAD/zpF0=";
            })
            (prev.fetchpatch {
              url = "https://github.com/plougher/squashfs-tools/commit/58f659e105c6f42343805b9204ecd6657c482dc2.patch";
              hash = "sha256-6ljPhBUgPVEkYS21vyOp2hAOsHF92qMsMAvNYaGrBeo=";
            })
          ]
        );
      });
    })
  ];
}
