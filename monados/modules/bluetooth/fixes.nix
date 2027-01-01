# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
  ...
}:
let
  fix =
    { commit, hash }:
    pkgs.fetchpatch {
      url = "https://github.com/bluez/bluez/commit/${commit}.patch";
      excludes = [ "tools/parser/*" ];
      inherit hash;
    };

  fixed = pkgs.bluez.overrideAttrs (old: {
    patches =
      old.patches
      ++ map fix [
        {
          commit = "985e643d78b09afc81d606bc0a08581fc05b1b15";
          hash = "sha256-Auv8JDGOmpf1sojLn6Gpsjm1gdYdktuSMnIVlRMKRfA=";
        }
        {
          commit = "ae6c543e892f1fc55d16584ce1ef02e1969352af";
          hash = "sha256-u0mu+y1IlhUPbFNYEffAfXPBnG0ln5bUV0ibpexVJjw=";
        }
        {
          commit = "308e3536688c0011e11b2d9bfdc94cb38e52c060";
          hash = "sha256-N+tnTJPUbDN8md7kUB7hCPotAkrt1+dgEJ/3XGC/tAo=";
        }
        {
          commit = "bd8989620ed6e80755f06cfdb18f5b4a3913493c";
          hash = "sha256-2phn9OVM8/ZnaH/UBJG9FKyANs9zcuKt8gC+9/qZXOE=";
        }
        {
          commit = "97521ab4dd79a38b2c30d8d664b4e11f86680e88";
          hash = "sha256-+NCEzE8LVQCJ/j11+vnz7BqZE3Zpr0X1232SCOLpqqw=";
        }
        {
          commit = "58088149872d014684a582fdb7ad01a5180c9bc5";
          hash = "sha256-UN/nZ34Us4AFH6XKHIPndSScnDdx7eU7rHKBH6oYYms=";
        }
        {
          commit = "381b5d0d208972586282116d333865ba93b8dec2";
          hash = "sha256-RAhUhdrxvgCXYdBtsAIC/bdaHUjVWzrYYcCt55Y1ADs=";
        }
        {
          commit = "73ccf6d83e6a1c65bd4971c6e35da16520f7d74e";
          hash = "sha256-kbpwgygMJtDrEYp4ji8/sNLtQDIp3dk6L18yy4MixhQ=";
        }
        {
          commit = "b21c216d580cf303681bfe9eab60a5414d8b6cc0";
          hash = "sha256-XauGj+hLM+9FF/OfvR2E22yH5FQu438akQPYaAThTlI=";
        }
        {
          commit = "f0ddbc7aaaf60f12871eacf05ad132e98e058a83";
          hash = "sha256-JgFPxf0vDUZy1aNpUxyjpeTUEYj/MfzQL+Ahn8nw7Ks=";
        }
        {
          commit = "6475b75e7e0e4f62b032e743df11a6f76836d564";
          hash = "sha256-h2QUQvj4CEiKX0+KbSpzVfRll4MPdtBGD8j2vopeonc=";
        }
      ];
  });
in
{
  config = lib.mkIf config.monad.bluetooth.enable {
    hardware.bluetooth.package = lib.mkIf (lib.versionOlder pkgs.bluez.version "5.88") fixed;
  };
}
