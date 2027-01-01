# SPDX-FileCopyrightText: 2027 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  lighter,
  pkgs,
  ...
}:
let
  inherit (pkgs) mesa;

  llvm = lib.getLib mesa.llvmPackages.libllvm;

  libraries = pkgs.runCommandLocal "${llvm.name}-${llvm.outputName}" { } ''
    if ! stat -- ${llvm}/lib/*.a >/dev/null 2>&1; then
      echo "LLVM no longer ships its static archives with its library: take the copy out of modules/graphics/unused.nix." >&2
      exit 1
    fi
    mkdir --parents "$out/lib"
    cp --no-dereference -- ${llvm}/lib/libLLVM*.so* "$out/lib"
  '';

  notOfAPc = [
    "asahi"
    "broadcom"
    "dzn"
    "freedreno"
    "panfrost"
    "powervr_mesa"
  ];
in
{
  config = lib.mkIf config.monad.graphics.enable {
    hardware.graphics.package = lighter {
      package = mesa;
      replaced.llvm = {
        old = llvm;
        new = libraries;
      };
      removed = [
        "lib/libteflon.so"
      ]
      ++ lib.concatMap (driver: [
        "lib/libvulkan_${driver}.so"
        "share/vulkan/icd.d/${driver}_icd.x86_64.json"
      ]) notOfAPc;
    };
  };
}
