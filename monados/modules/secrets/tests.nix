# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  lib,
  machine,
  ...
}:
let
  sops = settings: (machine { inherit settings; }).config.sops;
in
{
  testReadsTheKeyUnderThePersistenceRoot = {
    expr = (sops { }).age.keyFile;
    expected = "/persist/keys/age.txt";
  };

  testRefusesAnotherKeyPath = {
    expr = (sops { monad.secrets.keyFile = "/elsewhere/age.txt"; }).age.keyFile;
    expectedError.msg = "The option `monad.secrets.keyFile' is read-only";
  };

  testTakesNoSshKeyWithOpenssh = {
    expr =
      let
        keys = sops { services.openssh.enable = true; };
      in
      {
        age = keys.age.sshKeyPaths;
        gnupg = keys.gnupg.sshKeyPaths;
      };
    expected = {
      age = [ ];
      gnupg = [ ];
    };
  };

  testNeverMakesAMissingKey = {
    expr = (sops { sops.age.generateKey = lib.mkDefault true; }).age.generateKey;
    expected = false;
  };

  testNeedsPersistence = {
    expr = evaluate { settings.monad.persistence.enable = lib.mkForce false; };
    expectedError.msg = "monad.secrets reads its key under monad.persistence.root";
  };

  testNeedsTheSystemdUnitOfSops = {
    expr = evaluate { settings.services.userborn.enable = lib.mkForce false; };
    expectedError.msg = "monad.secrets needs sops-nix to install the secrets from its systemd unit";
  };

  testRefusesTheActivationScriptOfSops = {
    expr = evaluate { settings.sops.useSystemdActivation = false; };
    expectedError.msg = "monad.secrets needs sops-nix to install the secrets from its systemd unit";
  };
}
