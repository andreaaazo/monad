# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib }:
let
  metadata = [
    "age"
    "lastmodified"
    "mac"
    "unencrypted_suffix"
    "version"
  ];

  trial = ./vm-test/trial.sops.json;

  read = file: builtins.fromJSON (builtins.readFile file);

  isKey = key: builtins.match "age1pq1[0-9a-z]+" key != null;

  mostOfKey = 4096;

  heldIn =
    file:
    let
      text = builtins.readFile file;
    in
    if lib.stringLength text > mostOfKey then "" else lib.trim text;

  holdsKey = file: builtins.pathExists file && isKey (heldIn file);

  checkKey = file: {
    assertion = isKey (heldIn file);
    message = "monad.secrets: ${toString file} is not one line with one public post-quantum age key, age1pq1: write there what age-keygen -y prints of the key it stands for.";
  };

  readKey =
    file:
    let
      check = checkKey file;
    in
    lib.throwIfNot check.assertion check.message (heldIn file);

  trialKey = readKey ./vm-test/key.pub;

  recipients = file: map (entry: entry.recipient) ((read file).sops.age or [ ]);
in
{
  inherit
    checkKey
    holdsKey
    read
    readKey
    recipients
    trial
    trialKey
    ;

  check =
    file:
    let
      content = read file;
      beyond = lib.subtractLists metadata (lib.attrNames (content.sops or { }));
    in
    [
      {
        assertion = lib.all (
          value: lib.isString value && lib.hasPrefix "ENC[AES256_GCM," value
        ) (lib.attrValues (removeAttrs content [ "sops" ]));
        message = "monad.secrets: ${toString file} holds a value that sops did not encrypt: encrypt it with sops.";
      }
      {
        assertion = lib.all isKey (recipients file);
        message = "monad.secrets: ${toString file} lists a key that is not a post-quantum age key, age1pq1: make one with age-keygen.";
      }
      {
        assertion = beyond == [ ];
        message = "monad.secrets: ${toString file} lists a reader beyond the age keys: ${lib.concatStringsSep ", " beyond}; remove it with sops.";
      }
      {
        assertion = file == trial || !lib.elem trialKey (recipients file);
        message = "monad.secrets: ${toString file} lists the key of the VM test, whose private half is in the repo: remove it with sops.";
      }
    ];
}
