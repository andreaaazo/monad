# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  files,
  hosts,
  lib,
  people,
  root,
}:
let
  secretFiles = import ./files.nix { inherit lib; };

  real = lib.filter (file: file != secretFiles.trial) files;

  relative = file: lib.removePrefix "${toString root}/" (toString file);

  named =
    host:
    lib.optionals host.config.monad.secrets.enable (
      map (value: toString value.file) (
        lib.attrValues host.config.monad.secrets.values
      )
    );

  unknown = lib.subtractLists (map toString files) (
    lib.unique (lib.concatMap named (lib.attrValues hosts))
  );

  absent = lib.filterAttrs (
    _: host: !builtins.pathExists host.config.monad.host.recipient
  ) hosts;

  installed = removeAttrs hosts (lib.attrNames absent);

  waiting = lib.filterAttrs (_: host: named host != [ ]) absent;

  waitingFor =
    file:
    lib.attrNames (
      lib.filterAttrs (_: host: lib.elem (toString file) (named host)) waiting
    );

  keysOf = lib.mapAttrs' (
    name: host:
    lib.nameValuePair "host ${name}" (
      secretFiles.readKey host.config.monad.host.recipient
    )
  );

  ownerKeys = lib.mapAttrs (_: person: secretFiles.readKey person.owner) (
    lib.filterAttrs (_: person: builtins.pathExists person.owner) people
  );

  owners = lib.mapAttrs' (name: lib.nameValuePair "person ${name}") ownerKeys;

  keys = keysOf installed // owners;

  folderOf =
    file:
    lib.findFirst (name: lib.elem file people.${name}.files) null (
      lib.attrNames people
    );

  outside = lib.filter (file: folderOf file == null) real;

  unowned = lib.filter (
    name: people.${name}.files != [ ] && !(ownerKeys ? ${name})
  ) (lib.attrNames people);

  shared = lib.filter (names: lib.length names > 1) (
    lib.attrValues (lib.groupBy (name: keys.${name}) (lib.attrNames keys))
  );

  wrong = lib.attrNames (
    lib.filterAttrs (
      _: key: !secretFiles.isKey key || key == secretFiles.trialKey
    ) keys
  );

  twice =
    file:
    let
      listed = secretFiles.recipients file;
    in
    lib.length listed != lib.length (lib.unique listed);

  assertions = [
    {
      assertion = outside == [ ];
      message = "monad.secrets: ${
        lib.concatMapStringsSep ", " relative outside
      } is in the folder of no person, so no owner.pub says who owns it: move it into the folder of its owner, in people/.";
    }
    {
      assertion = shared == [ ];
      message = "monad.secrets: one key is given to ${
        lib.concatMapStringsSep "; " (lib.concatStringsSep " and ") shared
      }: each has its own.";
    }
    {
      assertion = wrong == [ ];
      message = "monad.secrets: the key of ${lib.concatStringsSep ", " wrong} is not a post-quantum age key, age1pq1, or is the one of the VM test.";
    }
    {
      assertion = unknown == [ ];
      message = "monad.secrets: ${lib.concatStringsSep ", " unknown} is named by a value and is not a *.sops.json file of this folder.";
    }
  ]
  ++ map (name: {
    assertion = false;
    message = "monad.secrets: there is no ${relative people.${name}.owner}: take it back from your copy of this folder or, when this person never had a key, make one with nix run path:.#secrets -- owner ${name} COPY COPY.";
  }) unowned
  ++ lib.concatMap (
    file:
    secretFiles.check file
    ++ [
      {
        assertion = !twice file;
        message = "monad.secrets: ${relative file} lists a key twice, which sops cannot undo: take the file back from before that, from your copy of this folder or from /etc/monad of a machine that reads it.";
      }
    ]
  ) real;

  failed = lib.filter (check: !check.assertion) assertions;

  changes =
    file:
    let
      name = folderOf file;
      listed = secretFiles.recipients file;
      wanted =
        keysOf (
          lib.filterAttrs (_: host: lib.elem (toString file) (named host)) installed
        )
        // {
          "the owner" = ownerKeys.${name};
        };
    in
    {
      add = lib.filterAttrs (_: key: !lib.elem key listed) wanted;
      owner = {
        file = relative people.${name}.owner;
        key = ownerKeys.${name};
      };
      remove = lib.subtractLists (lib.attrValues wanted) listed;
    };

  unsure = lib.filter (
    file: waitingFor file != [ ] && (changes file).remove != [ ]
  ) real;
in
lib.throwIf (failed != [ ])
  (lib.concatMapStringsSep "\n" (check: check.message) failed)
  (
    lib.throwIf (unsure != [ ])
      (lib.concatMapStringsSep "\n" (
        file:
        "monad.secrets: ${relative file} lists a key of nobody here, which may be the one of ${lib.concatStringsSep ", " (waitingFor file)}, with no key.pub in its folder: bring that key.pub from the machine or, when it is not installed yet, take its value away until it is."
      ) unsure)
      (
        lib.warnIf (waiting != { })
          "monad.secrets: ${lib.concatStringsSep ", " (lib.attrNames waiting)} opens no secret yet, with no key.pub in its folder: the installer writes it on the machine; bring it here with the other files of the host, and run this again."
          (
            lib.filterAttrs (_: change: change.add != { } || change.remove != [ ]) (
              lib.listToAttrs (
                map (file: lib.nameValuePair (relative file) (changes file)) real
              )
            )
          )
      )
  )
