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

  key = "age1pq1trial";

  encrypted = "ENC[AES256_GCM,data:trial,type:str]";

  file =
    {
      names ? [ "trial" ],
      recipients ? [ key ],
      value ? encrypted,
      readers ? { },
    }:
    builtins.toFile "values.sops.json" (
      builtins.toJSON (
        lib.genAttrs names (_: value)
        // {
          sops = {
            age = map (recipient: {
              inherit recipient;
              enc = "trial";
            }) recipients;
          }
          // readers;
        }
      )
    );

  reading = recipient: values: {
    monad.secrets = {
      recipient = lib.mkForce recipient;
      values.trial = {
        file = values;
        user = "alice";
      };
    };
  };

  warned =
    settings:
    lib.filter (lib.hasPrefix "monad.secrets.values.trial:")
      (machine { inherit settings; }).config.warnings;
in
{
  testDeclaresTheValuesOfAFileThatListsTheKey = {
    expr = lib.mapAttrs (_: secret: {
      inherit (secret)
        format
        mode
        owner
        path
        ;
    }) (sops (reading (builtins.toFile "key.pub" "${key}\n") (file { }))).secrets;
    expected.trial = {
      format = "json";
      mode = "0400";
      owner = "alice";
      path = "/run/secrets/trial";
    };
  };

  testDeclaresNothingAndWarnsOnlyForAnotherKey = {
    expr =
      map
        (
          recipient:
          let
            settings = reading recipient (file { });
          in
          {
            declared = lib.attrNames (sops settings).secrets;
            warned = lib.length (warned settings);
          }
        )
        [
          null
          ./absent/key.pub
          (builtins.toFile "key.pub" "age1pq1triaL\n")
        ];
    expected = [
      {
        declared = [ ];
        warned = 0;
      }
      {
        declared = [ ];
        warned = 0;
      }
      {
        declared = [ ];
        warned = 1;
      }
    ];
  };

  testChecksTheKeyBeforeTheSecretsAndASwitch = {
    expr =
      let
        inherit
          (machine {
            settings = reading (builtins.toFile "key.pub" "${key}\n") (file { });
          })
          config
          pkgs
          ;
        check = lib.getExe (
          import ./check.nix {
            declared = key;
            keyFile = "/persist/keys/age.txt";
            inherit lib pkgs;
          }
        );
      in
      {
        unit =
          config.systemd.services.sops-install-secrets.serviceConfig.ExecCondition
          == check;
        switch = config.system.preSwitchChecks.secrets == "${check} --switch";
      };
    expected = {
      unit = true;
      switch = true;
    };
  };

  testChecksNothingWithoutAValue = {
    expr =
      let
        inherit ((machine { settings = reading null (file { }); })) config;
      in
      {
        unit = config.systemd.services ? sops-install-secrets;
        switch = config.system.preSwitchChecks ? secrets;
      };
    expected = {
      unit = false;
      switch = false;
    };
  };

  testReadsTheFileOfTheVmTest = {
    expr = evaluate {
      settings = reading ./vm-test/key.pub ./vm-test/trial.sops.json;
    };
    expected = "derivation";
  };

  testRefusesANameThatNoValueGives = {
    expr = evaluate {
      settings = reading null (file {
        names = [
          "other"
          "trial"
        ];
      });
    };
    expectedError.msg = "holds other, trial, but the values that name it are trial";
  };

  testRefusesAValueItsFileDoesNotHold = {
    expr = evaluate {
      settings = reading null (file {
        names = [ ];
      });
    };
    expectedError.msg = "holds no value, but the values that name it are trial";
  };

  testRefusesAReaderBeyondAge = {
    expr = evaluate {
      settings = reading null (file {
        readers.pgp = [
          {
            fp = "TRIAL";
            enc = "trial";
          }
        ];
      });
    };
    expectedError.msg = "lists a reader beyond the age keys: pgp";
  };

  testRefusesTheKeyOfTheVmTestInAKeyGroup = {
    expr = evaluate {
      settings = reading null (file {
        readers.key_groups = [
          {
            age = [
              {
                recipient = lib.trim (builtins.readFile ./vm-test/key.pub);
                enc = "trial";
              }
            ];
          }
        ];
      });
    };
    expectedError.msg = "lists a reader beyond the age keys: key_groups";
  };

  testRefusesAUserTheMachineLacks = {
    expr = evaluate {
      settings = lib.recursiveUpdate (reading null (file { })) {
        monad.secrets.values.trial.user = "alic";
      };
    };
    expectedError.msg = "monad.secrets.values.trial: alic is not an account of this machine";
  };

  testRefusesAValueNamedSops = {
    expr = evaluate {
      settings = {
        monad.secrets.values.sops = {
          file = file { };
          user = "alice";
        };
      };
    };
    expectedError.msg = "monad.secrets.values.sops: sops names the metadata of a file";
  };

  testPassesTheKeyOfTheHost = {
    expr =
      (machine { settings.monad.host.recipient = lib.mkForce ./vm-test/key.pub; })
      .config.monad.secrets.recipient;
    expected = ./vm-test/key.pub;
  };

  testNeedsTheKeyFromTheRole = {
    expr =
      (lib.evalModules {
        modules = [
          {
            options.recipient = lib.mkOption {
              type = (machine { }).options.monad.secrets.recipient.type;
            };
          }
        ];
      }).config.recipient;
    expectedError.msg = "The option `recipient' was accessed but has no value defined";
  };

  testRefusesAValueSopsDidNotEncrypt = {
    expr = evaluate {
      settings = reading null (file {
        value = "ENC[AES256_GCM:data:trial,type:str]";
      });
    };
    expectedError.msg = "holds a value that sops did not encrypt";
  };

  testRefusesAKeyThatIsNotPostQuantum = {
    expr = evaluate {
      settings = reading null (file {
        recipients = [ "age1pqxtrial" ];
      });
    };
    expectedError.msg = "lists a key that is not a post-quantum age key";
  };

  testRefusesTheKeyOfTheVmTestInAnotherFile = {
    expr = evaluate {
      settings = reading null (file {
        recipients = [ (lib.trim (builtins.readFile ./vm-test/key.pub)) ];
      });
    };
    expectedError.msg = "lists the key of the VM test";
  };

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
