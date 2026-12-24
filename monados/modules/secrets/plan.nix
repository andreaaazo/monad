# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  files,
  folders,
  hosts,
  lib,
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

  absent = lib.attrNames (
    lib.filterAttrs (
      _: host: !builtins.pathExists host.config.monad.host.recipient
    ) hosts
  );

  installed = removeAttrs hosts absent;

  keysOf = lib.mapAttrs' (
    name: host:
    lib.nameValuePair "host ${name}" (
      secretFiles.readKey host.config.monad.host.recipient
    )
  );

  ownerKeys = lib.mapAttrs (_: folder: secretFiles.readKey folder.owner) (
    lib.filterAttrs (_: folder: builtins.pathExists folder.owner) folders
  );

  owners = lib.mapAttrs' (
    key: names:
    lib.nameValuePair "the owner of ${lib.concatStringsSep " and " names}" key
  ) (lib.groupBy (name: ownerKeys.${name}) (lib.attrNames ownerKeys));

  keys = keysOf installed // owners;

  folderOf =
    file:
    lib.findFirst (name: lib.elem file folders.${name}.files) null (
      lib.attrNames folders
    );

  outside = lib.filter (file: folderOf file == null) real;

  unowned = lib.filter (
    name: folders.${name}.files != [ ] && !(ownerKeys ? ${name})
  ) (lib.attrNames folders);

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
      assertion = absent == [ ];
      message = "monad.secrets: no key.pub in the folder of ${lib.concatStringsSep ", " absent}: the installer writes it; commit it with the other files of the host.";
    }
    {
      assertion = outside == [ ];
      message = "monad.secrets: ${
        lib.concatMapStringsSep ", " relative outside
      } is in the folder of no host, so no owner.pub says who owns it: move it into the folder of a host that reads it.";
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
      message = "monad.secrets: ${lib.concatStringsSep ", " unknown} is named by a value and is not a *.sops.json file of monados.";
    }
  ]
  ++ map (name: {
    assertion = false;
    message = "monad.secrets: ${relative folders.${name}.owner} is not in Git: run git add on it, or, when it does not exist, copy the one of another host of yours, or make the key of the owner with task secrets:owner -- ${name} COPY COPY.";
  }) unowned
  ++ lib.concatMap (
    file:
    secretFiles.check file
    ++ [
      {
        assertion = !twice file;
        message = "monad.secrets: ${relative file} lists a key twice, which sops cannot undo: take the file back from Git, from before that.";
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
        file = relative folders.${name}.owner;
        key = ownerKeys.${name};
      };
      remove = lib.subtractLists (lib.attrValues wanted) listed;
    };
in
lib.throwIf (failed != [ ])
  (lib.concatMapStringsSep "\n" (check: check.message) failed)
  (
    lib.filterAttrs (_: change: change.add != { } || change.remove != [ ]) (
      lib.listToAttrs (
        map (file: lib.nameValuePair (relative file) (changes file)) real
      )
    )
  )
