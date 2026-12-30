# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  monad = {
    host = import ../../tests/cloud.nix // {
      name = "reference";
      facter = ../iso/reference.json;
      recipient = null;
    };
    people.alice = import ../../tests/person.nix // {
      sshKeys.laptop = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHBsYWNlaG9sZGVyOiBub2JvZHkgaGFzIHRoaXMga2V5";
    };
  };
}
