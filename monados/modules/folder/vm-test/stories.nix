# SPDX-FileCopyrightText: 2027 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

_:
let
  cores = 4;

  person = "alice";
in
{
  name = "folder-stories";

  globalTimeout = 20 * 60;

  qemu.forceAccel = true;

  nodes.machine = { pkgs, ... }: {
    boot.tmp.useTmpfs = true;
    environment.systemPackages = [
      (pkgs.callPackage ../program/stories.nix {
        age = pkgs.callPackage ../age.nix { };
      })
    ];
    users.users.${person}.isNormalUser = true;
    virtualisation = {
      inherit cores;
      memorySize = 4096;
    };
  };

  testScript = ''
    machine.succeed(
        "su --login ${person} --command '"
        "MONAD_STORIES=1-40 stories -test.parallel ${toString cores} -test.timeout 18m -test.v"
        ' -test.run "^(TestNoStoryLosesAWord|TestNoThiefStays)$"'
        "' >&2"
    )
  '';
}
