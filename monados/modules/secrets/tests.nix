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
      host = {
        recipient = stored "key.pub" "${key}\n";
        user = "alice";
      };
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

  keyless =
    files:
    lib.recursiveUpdate (host "age1pq1none" files) {
      config.monad.host.recipient = ./absent/key.pub;
    };

  enrolled = sealed "enrolled" [
    "age1pq1lost"
    "age1pq1owner"
  ];

  owner = stored "owner.pub" "age1pq1owner\n";

  neighbour = stored "owner.pub" "age1pq1neighbour\n";

  person = owner: files: { inherit files owner; };

  plan =
    changes:
    import ./plan.nix (
      {
        files = lib.concatMap (person: person.files) (
          lib.attrValues (changes.people or { })
        );
        people = { };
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

  notOneKey = "monad.secrets: /nix/store/[a-z0-9]{32}-(key|owner)[.]pub is not one line with one public post-quantum age key, age1pq1: write there what age-keygen -y prints of the key it stands for[.]$";

  refusesAsKey = text: {
    expr = evaluate {
      settings.monad.host.recipient = lib.mkForce (builtins.toFile "key.pub" text);
    };
    expectedError.msg = "^\nFailed assertions:\n- ${notOneKey}";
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
          people = {
            alpha = person owner [
              exact
              oneOff
            ];
            beta = person neighbour [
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
        people.example = person owner [ secret ];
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
        people.alpha = person owner [ secret ];
        hosts.alpha = lib.recursiveUpdate (host "age1pq1alpha" [ secret ]) {
          config.monad.secrets.enable = false;
        };
      };
    expected = { };
  };

  testPlansNothingWithoutAFileNorAnOwner = {
    expr = plan {
      people.alpha = person ./absent/owner.pub [ ];
      hosts.alpha = host "age1pq1alpha" [ ];
    };
    expected = { };
  };

  testGivesASecretOnlyToTheHostOfThePersonThatReadsIt = {
    expr =
      let
        closed = sealed "closed" [
          "age1pq1home"
          "age1pq1owner"
        ];
        opened = sealed "opened" [
          "age1pq1cloud"
          "age1pq1home"
          "age1pq1owner"
        ];
        changes = plan {
          people.alice = person owner [
            closed
            opened
          ];
          hosts = {
            cloud = host "age1pq1cloud" [ ];
            home = host "age1pq1home" [
              closed
              opened
            ];
          };
        };
      in
      {
        closed = changes.${baseNameOf closed} or null;
        opened = { inherit (changes.${baseNameOf opened}) add remove; };
      };
    expected = {
      closed = null;
      opened = {
        add = { };
        remove = [ "age1pq1cloud" ];
      };
    };
  };

  testRefusesOneKeyForTwoPeople =
    refusal "one key is given to person alpha and person beta"
      {
        people = {
          alpha = person owner [ (sealed "values" [ "age1pq1owner" ]) ];
          beta = person owner [ ];
        };
      };

  testRefusesAFileBesideNoOwner =
    refusal
      "/beta/owner.pub: take it back from your copy of this folder or, when this person never had a key, make one with nix run path:.#secrets -- owner beta COPY COPY"
      {
        people = {
          alpha = person owner [ ];
          beta = person ./absent/beta/owner.pub [ (sealed "values" [ "age1pq1owner" ]) ];
        };
      };

  testRefusesAFileInTheFolderOfNoPerson =
    refusal
      "values.sops.json is in the folder of no person, so no owner.pub says who owns it: move it into the folder of its owner, in people/"
      {
        files = [ (sealed "values" [ "age1pq1owner" ]) ];
        people.alpha = person owner [ ];
      };

  testPlansTheOthersWhileAHostWaitsForItsKey = {
    expr =
      let
        shared = sealed "shared" [ "age1pq1owner" ];
        left = sealed "left" [
          "age1pq1gone"
          "age1pq1owner"
        ];
        changes = plan {
          people.alpha = person owner [
            left
            shared
          ];
          hosts = {
            beta = host "age1pq1beta" [ shared ];
            waiting = keyless [ shared ];
          };
        };
      in
      map (file: { inherit (changes.${baseNameOf file}) add remove; }) [
        left
        shared
      ];
    expected = [
      {
        add = { };
        remove = [ "age1pq1gone" ];
      }
      {
        add."host beta" = "age1pq1beta";
        remove = [ ];
      }
    ];
  };

  testNeverTakesOutAKeyThatMayBeOfAHostWithNone =
    refusal
      "lists a key of nobody here, which may be the one of lost, with no key.pub in its folder: bring that key.pub from the machine or, when it is not installed yet, take its value away until it is"
      {
        people.alpha = person owner [ enrolled ];
        hosts = {
          beta = host "age1pq1beta" [ ];
          lost = keyless [ enrolled ];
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
    refusal "one key is given to host alpha and person beta"
      {
        people.beta = person owner [ ];
        hosts.alpha = host "age1pq1owner" [ ];
      };

  testRefusesTwoKeysInTheKeyPubOfAHost = refusal "^${notOneKey}" {
    hosts.alpha = host "age1pq1alpha,age1pq1other" [ ];
  };

  testRefusesTwoLinesInTheKeyPubOfAHost = refusal "^${notOneKey}" {
    hosts.alpha = host "age1pq1alpha\nage1pq1other" [ ];
  };

  testRefusesAClassicKeyBesideTheOwnerInAFile =
    refusal "lists a key that is not a post-quantum age key"
      {
        people.alpha = person owner [
          (sealed "values" [
            "age1pq1owner"
            "age1classic"
          ])
        ];
      };

  testRefusesTwoKeysInOneReaderOfAFile =
    refusal "lists a key that is not a post-quantum age key"
      {
        people.alpha = person owner [
          (sealed "values" [ "age1pq1owner,age1pq1other" ])
        ];
      };

  testRefusesAValueInClearBesideAnEncryptedOne =
    refusal "holds a value that sops did not encrypt"
      {
        people.alpha = person owner [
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
    refusal
      "the key of host alpha is the one of the VM test, whose private half is in the repo"
      { hosts.alpha = host (lib.trim (builtins.readFile ./vm-test/key.pub)) [ ]; };

  testRefusesTheKeyOfTheVmTestInAnOwner =
    refusal
      "the key of person alpha is the one of the VM test, whose private half is in the repo"
      { people.alpha = person ./vm-test/key.pub [ ]; };

  testRefusesAnOwnerThatIsNotPostQuantum = refusal "^${notOneKey}" {
    people.alpha = person (stored "owner.pub" "age1pqowner\n") [ ];
  };

  testRefusesAFileOutsideTheFolder = refusal "is not a [*].sops.json file" {
    hosts.alpha = host "age1pq1alpha" [ (sealed "values" [ "age1pq1owner" ]) ];
  };

  testRefusesAKeyListedTwice =
    refusal
      "lists a key twice, which sops cannot undo: take the file back from before that, from your copy of this folder or from /etc/monad of a machine that reads it"
      {
        people.alpha = person owner [
          (sealed "values" [
            "age1pq1owner"
            "age1pq1owner"
          ])
        ];
      };

  testRefusesTheKeyOfTheVmTestInAFileNoHostReads =
    refusal "lists the key of the VM test"
      {
        people.alpha = person owner [
          (sealed "values" [
            "age1pq1owner"
            (lib.trim (builtins.readFile ./vm-test/key.pub))
          ])
        ];
      };

  testRefusesAKeyOfAMachineThatIsAnotherHalf = refusesAsKey "AGE-SECRET-KEY-PQ-1TRIAL\n";

  testRefusesAKeyOfAMachineOfMoreLines = refusesAsKey ''
    # public key: ${key}
    AGE-SECRET-KEY-PQ-1TRIAL
  '';

  testRefusesAnEmptyKeyOfAMachine = refusesAsKey "";

  testRefusesAKeyOfAMachineOfAnotherKind = refusesAsKey "age1trial\n";

  testRefusesAKeyOfAMachineThatIsTooLong = refusesAsKey (
    "age1pq1" + lib.strings.replicate 4089 "q" + "\n"
  );

  testTakesTheLongestKeyOfAMachine = {
    expr = evaluate {
      settings.monad.host.recipient = lib.mkForce (
        builtins.toFile "key.pub" ("age1pq1" + lib.strings.replicate 4088 "q" + "\n")
      );
    };
    expected = "derivation";
  };

  testRefusesACapitalInTheKeyOfAMachine = refusesAsKey "age1pq1triaL\n";

  testLeavesTheKeyThatDoesNotReadToItsOwnMachine = {
    expr =
      let
        good = stored "key.pub" "age1pq1alpha\n";
        cut = stored "key.pub" "age1p";
        secret = sealed "values" [
          "age1pq1owner"
          "age1pq1alpha"
        ];
        judged =
          owner: keys:
          import ./strangers.nix {
            inherit keys lib;
            people.alpha = person owner [ secret ];
            root = builtins.storeDir;
          } "no one is stopped";
      in
      [
        (judged owner [
          good
          cut
        ])
        (judged owner [
          cut
          good
        ])
        (judged (stored "owner.pub" "age1p") [ good ])
      ];
    expected = lib.replicate 3 "no one is stopped";
  };

  testTakesTheKeyOfAMachineThatReadsNoSecret = {
    expr = evaluate {
      settings.monad.host.recipient = lib.mkForce (builtins.toFile "key.pub" key);
    };
    expected = "derivation";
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
              lib.filter (lib.hasInfix "in your folder, on your PC, run nix run path:.#secrets -- sync COPY, with a copy of the key of the owner") (
                warned settings
              )
            );
          }
        )
        [
          null
          ./absent/key.pub
          (builtins.toFile "key.pub" "age1pq1triak\n")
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
