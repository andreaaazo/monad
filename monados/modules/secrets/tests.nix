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

  stored =
    name: text: builtins.unsafeDiscardStringContext (builtins.toFile name text);

  sealed =
    name: recipients:
    stored "${name}.sops.json" (
      builtins.readFile (file {
        inherit recipients;
      })
    );

  host = key: files: {
    config.monad = {
      host.recipient = stored "key.pub" "${key}\n";
      secrets = {
        enable = true;
        values = lib.listToAttrs (
          lib.imap0 (index: file: {
            name = "value${toString index}";
            value = { inherit file; };
          }) files
        );
      };
    };
  };

  owner = stored "owner.pub" "age1pq1owner\n";

  neighbour = stored "owner.pub" "age1pq1neighbour\n";

  folder = owner: files: { inherit files owner; };

  plan =
    changes:
    import ./plan.nix (
      {
        files = lib.concatMap (folder: folder.files) (
          lib.attrValues (changes.folders or { })
        );
        folders = { };
        hosts = { };
        inherit lib;
        root = builtins.storeDir;
      }
      // changes
    );

  refusal = message: changes: {
    expr = plan changes;
    expectedError.msg = message;
  };
in
{
  testPlansWhoEntersAndWhoLeavesEachFile = {
    expr =
      let
        exact = sealed "exact" [
          "age1pq1alpha"
          "age1pq1owner"
        ];
        oneOff = sealed "one-off" [
          "age1pq1alphb"
          "age1pq1owner"
        ];
        shared = sealed "shared" [
          "age1pq1gone"
          "age1pq1owner"
          "age1pq1alpha"
          "age1pq1neighbour"
        ];
        unread = sealed "unread" [
          "age1pq1beta"
          "age1pq1lost"
        ];
        changes = plan {
          files = [
            exact
            oneOff
            shared
            unread
            ./vm-test/trial.sops.json
          ];
          folders = {
            alpha = folder owner [
              exact
              oneOff
            ];
            beta = folder neighbour [
              shared
              unread
            ];
          };
          hosts = {
            alpha = host "age1pq1alpha" [
              exact
              oneOff
              shared
            ];
            beta = host "age1pq1beta" [ shared ];
          };
        };
        named = {
          inherit
            exact
            oneOff
            shared
            unread
            ;
        };
      in
      lib.mapAttrs (_: file: changes.${baseNameOf file} or null) named
      // {
        others = lib.attrNames (
          removeAttrs changes (map baseNameOf (lib.attrValues named))
        );
      };
    expected = {
      exact = null;
      oneOff = {
        add."host alpha" = "age1pq1alpha";
        owner = {
          file = baseNameOf owner;
          key = "age1pq1owner";
        };
        remove = [ "age1pq1alphb" ];
      };
      shared = {
        add."host beta" = "age1pq1beta";
        owner = {
          file = baseNameOf neighbour;
          key = "age1pq1neighbour";
        };
        remove = [
          "age1pq1gone"
          "age1pq1owner"
        ];
      };
      unread = {
        add."the owner" = "age1pq1neighbour";
        owner = {
          file = baseNameOf neighbour;
          key = "age1pq1neighbour";
        };
        remove = [
          "age1pq1beta"
          "age1pq1lost"
        ];
      };
      others = [ ];
    };
  };

  testPlansTheValuesOfAMachine = {
    expr =
      let
        secret = sealed "values" [ "age1pq1owner" ];
        recipient = stored "key.pub" "${key}\n";
      in
      lib.attrValues (plan {
        folders.example = folder owner [ secret ];
        hosts.example = machine {
          settings = lib.recursiveUpdate (reading recipient secret) {
            monad.host.recipient = lib.mkForce recipient;
          };
        };
      });
    expected = [
      {
        add."host example" = key;
        owner = {
          file = baseNameOf owner;
          key = "age1pq1owner";
        };
        remove = [ ];
      }
    ];
  };

  testPlansNoReaderWithTheSecretsOff = {
    expr =
      let
        secret = sealed "values" [ "age1pq1owner" ];
      in
      plan {
        folders.alpha = folder owner [ secret ];
        hosts.alpha = lib.recursiveUpdate (host "age1pq1alpha" [ secret ]) {
          config.monad.secrets.enable = false;
        };
      };
    expected = { };
  };

  testPlansNothingWithoutAFileNorAnOwner = {
    expr = plan {
      folders.alpha = folder ./absent/owner.pub [ ];
      hosts.alpha = host "age1pq1alpha" [ ];
    };
    expected = { };
  };

  testTakesOneOwnerForTwoHosts = {
    expr = plan {
      folders = {
        alpha = folder owner [ (sealed "values" [ "age1pq1owner" ]) ];
        beta = folder owner [ ];
      };
    };
    expected = { };
  };

  testRefusesAFileBesideNoOwner =
    refusal
      "/beta/owner.pub is not in Git: run git add on it, or, when it does not exist, copy the one of another host of yours, or make the key of the owner with task secrets:owner -- beta COPY COPY"
      {
        folders = {
          alpha = folder owner [ ];
          beta = folder ./absent/beta/owner.pub [ (sealed "values" [ "age1pq1owner" ]) ];
        };
      };

  testRefusesAFileInTheFolderOfNoHost =
    refusal "values.sops.json is in the folder of no host"
      {
        files = [ (sealed "values" [ "age1pq1owner" ]) ];
        folders.alpha = folder owner [ ];
      };

  testRefusesAHostWithoutItsKey = refusal "no key.pub in the folder of alpha" {
    hosts.alpha.config.monad = {
      host.recipient = ./absent/key.pub;
      secrets = {
        enable = true;
        values = { };
      };
    };
  };

  testRefusesOneKeyForTwoHosts =
    refusal "one key is given to host alpha and host beta"
      {
        hosts = {
          alpha = host "age1pq1alpha" [ ];
          beta = host "age1pq1alpha" [ ];
        };
      };

  testRefusesTheKeyOfTheOwnerInAHost =
    refusal "one key is given to host alpha and the owner of beta and gamma"
      {
        folders = {
          beta = folder owner [ ];
          gamma = folder owner [ ];
        };
        hosts.alpha = host "age1pq1owner" [ ];
      };

  testRefusesTwoKeysInTheKeyPubOfAHost =
    refusal "the key of host alpha is not a post-quantum age key"
      { hosts.alpha = host "age1pq1alpha,age1pq1other" [ ]; };

  testRefusesTwoLinesInTheKeyPubOfAHost =
    refusal "the key of host alpha is not a post-quantum age key"
      { hosts.alpha = host "age1pq1alpha\nage1pq1other" [ ]; };

  testRefusesAClassicKeyBesideTheOwnerInAFile =
    refusal "lists a key that is not a post-quantum age key"
      {
        folders.alpha = folder owner [
          (sealed "values" [
            "age1pq1owner"
            "age1classic"
          ])
        ];
      };

  testRefusesTwoKeysInOneReaderOfAFile =
    refusal "lists a key that is not a post-quantum age key"
      {
        folders.alpha = folder owner [
          (sealed "values" [ "age1pq1owner,age1pq1other" ])
        ];
      };

  testRefusesAValueInClearBesideAnEncryptedOne =
    refusal "holds a value that sops did not encrypt"
      {
        folders.alpha = folder owner [
          (stored "values.sops.json" (
            builtins.toJSON {
              shut = encrypted;
              open = "trial";
              sops.age = [ { recipient = "age1pq1owner"; } ];
            }
          ))
        ];
      };

  testRefusesTheKeyOfTheVmTestInAHost =
    refusal "the key of host alpha is not a post-quantum age key"
      { hosts.alpha = host (lib.trim (builtins.readFile ./vm-test/key.pub)) [ ]; };

  testRefusesAnOwnerThatIsNotPostQuantum =
    refusal "the key of the owner of alpha is not a post-quantum age key"
      { folders.alpha = folder (stored "owner.pub" "age1pqowner\n") [ ]; };

  testRefusesAFileOutsideTheRepo = refusal "is not a [*].sops.json file" {
    hosts.alpha = host "age1pq1alpha" [ (sealed "values" [ "age1pq1owner" ]) ];
  };

  testRefusesAKeyListedTwice = refusal "lists a key twice" {
    folders.alpha = folder owner [
      (sealed "values" [
        "age1pq1owner"
        "age1pq1owner"
      ])
    ];
  };

  testRefusesTheKeyOfTheVmTestInAFileNoHostReads =
    refusal "lists the key of the VM test"
      {
        folders.alpha = folder owner [
          (sealed "values" [
            "age1pq1owner"
            (lib.trim (builtins.readFile ./vm-test/key.pub))
          ])
        ];
      };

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
            warned = lib.length (
              lib.filter (lib.hasInfix "on the PC of the owner, run task secrets:sync -- COPY, with a copy of the key of the owner") (
                warned settings
              )
            );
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
