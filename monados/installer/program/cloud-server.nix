# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  btrfs-progs,
  cryptsetup,
  folder ? "/run/monados-cloud",
  installer,
  lib,
  mdadm,
  mkpasswd,
  sbctl,
  writeShellApplication,
}:
let
  program = (installer.override { command = "cloud-server"; }).overrideAttrs {
    subPackages = [ "cmd/cloud-server" ];
  };
in
writeShellApplication {
  name = "cloud-server";
  runtimeInputs = [
    installer.age
    installer.gnupg
    btrfs-progs
    cryptsetup
    mdadm
    mkpasswd
    sbctl
  ];
  text = ''
    exec {lock}>${folder}/lock
    if ! flock --nonblock "$lock"; then
      echo "What an earlier run started on the server still works: waiting for its end, a minute at most when its connection is lost." >&2
      flock "$lock"
    fi
    if [[ ''${1:-} == store ]]; then
      exec nix-daemon --extra-substituters "auto?trusted=1" "''${@:2}"
    fi
    exec ${lib.getExe program} "$@"
  '';
}
