# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }:
let
  read = file: builtins.readFile (../. + "/${file}");

  joined =
    text:
    lib.concatStringsSep " " (
      lib.filter (word: word != "") (
        lib.splitString " " (lib.replaceStrings [ "\n" ] [ " " ] text)
      )
    );

  cutAt =
    mark: text:
    let
      parts = lib.tail (builtins.split mark text);
    in
    lib.listToAttrs (
      lib.zipListsWith lib.nameValuePair (lib.concatLists (
        lib.filter lib.isList parts
      )) (lib.filter lib.isString parts)
    );

  sectionsOf = page: cutAt "\n##+ ([^\n]*)\n" (read page);

  guide = "installer/README.md";

  sections = sectionsOf guide;

  listUnder =
    name:
    let
      after = lib.drop 1 (lib.splitString "\n\n${name}:\n\n" (read guide));
    in
    lib.head (builtins.split "\n\n[A-Z]" (lib.concatStrings (lib.take 1 after)));

  stepsOf =
    name: cutAt "\n([0-9]+)\\. " "\n${sections.${name} or (listUnder name)}";

  anchorOf = title: lib.replaceStrings [ " " "," ] [ "-" "" ] (lib.toLower title);

  titleOf =
    called:
    lib.findFirst (
      title:
      title == called || lib.hasPrefix "${called}," title || anchorOf title == called
    ) called (lib.attrNames sections);

  stepsCalledIn =
    text:
    lib.concatMap
      (
        call:
        let
          group = lib.elemAt call;
          first = lib.toInt (group 0);
          last = if group 3 == null then first else lib.toInt (group 3);
        in
        map (step: {
          name = titleOf (if group 5 == null then group 6 else group 5);
          step = toString step;
        }) (lib.range first last)
      )
      (
        lib.filter lib.isList (
          builtins.split "steps? ([0-9]+)( (and|to) ([0-9]+))? of (\"([^\"]*)\"|\\[[^]]*]\\(#([^)]*)\\))" (
            joined text
          )
        )
      );

  means = {
    "A Server in the Cloud Restarted, and Not by You" = {
      "2" = "whoever may be there";
      "3" = "never type the passphrase";
    };
    "After, before Any File of Yours" = {
      "4" = "`systemctl --failed`";
      "6" = "how the processor rests";
      "7" = "first-servers.md#at-home";
      "9" = "try the loss of one";
    };
    "Before the Day" = {
      "4" = "~/.ssh/server-second";
      "5" = "`people/<you>/person.nix`";
    };
    "First, in both cases"."2" = "key of the secrets";
    "Give a Server a New SSH Key, or Mend One That Does Not Start" = {
      "1" = "`people/<you>/person.nix`";
      "2" = "`iso-<name of the host>`";
    };
    "Give a Server in the Cloud a New SSH Key, or Mend One That Does Not Start" = {
      "2" = "rescue system";
      "3" = "cloud reach <person> <address>";
      "4" = "cloud mend <host> <address>";
    };
    "If it was stolen" = {
      "1" = "put-out <name of the host>`";
      "2" = "new value of each secret";
    };
    Install = {
      "1" = "'path:.#iso'";
      "2" = "`sudo dd if=";
      "3" = "Setup Mode";
      "4" = "`installer install <name of the host>`";
      "5" = "`sudo sbctl status`";
      "6" = "stick of the key";
    };
    "Install a Server in the Cloud" = {
      "2" = "`people/<person>/person.nix`";
      "4" = "path:.#cloud";
      "5" = "cloud reach <person> <address>";
      "7" = "64 letters";
      "10" = "port 22";
    };
    "Start Again on a New PC" = {
      "1" = "your settings of GitHub";
      "2" = "mkdir ~/machines";
      "3" = "#restore' -- <stick>";
      "4" = "ssh-keygen -t ed25519";
      "5" = "first restart the server";
      "6" = "`sudo monad-folder put-out <lost PC>`";
      "7" = "Do [Update a Server]";
    };
    "Try It, before Any File of Yours" = {
      "2" = "first-servers.md#in-the-cloud";
      "3" = "Make one update";
    };
    "Update a Server without Your PC"."3" = "sudo chmod g+w /var/lib/monad-folder";
  };
in
{
  testEachStepThatAnotherPartCallsByNumberIsWhereItWas = {
    expr =
      lib.mapAttrs
        (
          name: calls:
          lib.genAttrs (lib.catAttrs "step" calls) (
            step:
            let
              said = (stepsOf name).${step} or "there is no such step";
              word = means.${name}.${step} or "no word of it is in this test";
            in
            if lib.hasInfix word (joined said) then word else said
          )
        )
        (
          lib.groupBy (call: call.name) (
            lib.concatMap (file: stepsCalledIn (read file)) [
              guide
              "installer/first-servers.md"
              "installer/program/internal/installation/cloud_install.go"
            ]
          )
        );
    expected = means;
  };

  testEachPartOfTheStepsQuotesTheWordsOfItsScreens = {
    expr =
      lib.concatMap
        (
          row:
          let
            part = lib.elemAt row;
            section = (sectionsOf (part 0)).${part 1} or "";
          in
          lib.optional (
            !lib.hasInfix (part 3) (read (part 2))
          ) "${part 2} does not print: ${part 3}"
          ++ lib.optional (
            !lib.hasInfix (part 4) (joined section)
          ) "${part 0}, under ${part 1}, does not say: ${part 4}"
        )
        (
          lib.mapAttrsToListRecursive (place: quoted: place ++ [ quoted ]) {
            "README.md" = {
              "Update a Server"."modules/boot/mirror.sh" = {
                "%s is written for good" = "the version is written for good";
              };
              "When Something Goes Wrong" = {
                "modules/boot/program/cmd/monad-boot/main.go" = {
                  "so nobody has tried it" = "`nobody has tried it`";
                };
                "modules/boot/program/cmd/monad-boot/next.go" = {
                  "%s did not stay" = "a version did not stay";
                  "another machine, type:\\n  nh os switch" = "The greeting names `nh os switch`";
                  "another machine, type:\\n\"" = "No line of the greeting ends with `type:`";
                  "guard saw, type:\\n" = "No line of the greeting ends with `type:`";
                  "it is not the last version written" =
                    "The greeting says that an older version runs";
                  "keeps this one" =
                    "the `confirm` that the greeting names, which keeps this one";
                  "restart, type:\\n\"" = "No line of the greeting ends with `type:`";
                  "type:\\n  sudo systemctl reboot" =
                    "After `type:` the greeting names another command";
                };
                "modules/disks/greeting.nix" = {
                  "To look, run " = "A line of the greeting says `run` and a command";
                };
                "modules/health/greeting.nix" = {
                  "To look, run " = "A line of the greeting says `run` and a command";
                };
              };
            };
            ${guide} = {
              "A Server Is Stolen, or Someone Got Into It" = {
                "installer/program/cmd/installer/main.go" = {
                  "= \"open\"" = "`installer open`";
                };
              };
              "A Server in the Cloud Shows Not Even a Menu" = {
                "installer/program/internal/installation/cloud_mend.go" = {
                  "\n3. Keep this folder" = "the first two points";
                };
              };
              "After, before Any File of Yours" = {
                "modules/boot/program/cmd/monad-boot/next.go" = {
                  "another machine, type:\\n" = "no line ends with `type:`";
                };
              };
              "Give a Server in the Cloud a New SSH Key, or Mend One That Does Not Start" = {
                "installer/program/internal/installation/repair.go" = {
                  "Type repair to go on" = "you type `repair`";
                };
              };
              Install."installer/program/internal/installation/install.go" = {
                "leastPassword = 15" = "another of 15 letters and digits";
              };
              "Install a Server in the Cloud" = {
                "installer/program/internal/installation/order.go" = {
                  "\nERASED, " = "`ERASED`";
                  "Type %[2]s, the name of the server" = "type the name of the server";
                };
                "installer/program/internal/remote/identity.go" = {
                  "a line with SHA256: and (ED25519)" = "a line with `SHA256:` and `(ED25519)`";
                };
                "installer/program/internal/remote/network.go" = {
                  "\"asks     \"" = "`asks`";
                  "\"gateway  \"" = "`gateway`";
                  "\"leaves   \"" = "`leaves`";
                  "\"static   \"" = "`static`";
                  "\"static   none\"" = "`none`";
                };
              };
              "Read the Files of a Server That Does Not Start" = {
                "installer/program/cmd/installer/main.go" = {
                  "= \"open\"" = "`installer open`";
                };
              };
              "Somebody Saw the Passphrase of the Disks" = {
                "installer/program/internal/installation/install.go" = {
                  "leastPassword = 15" = "15 letters and digits or more";
                };
                "installer/program/internal/installation/passphrase.go" = {
                  "use letters with no accent, digits and spaces alone" =
                    "use letters with no accent, digits and spaces alone";
                };
              };
              "The Key Stick of a Server Breaks or Is Lost" = {
                "modules/disks/program/cmd/monad-disks/main.go" = {
                  "monad-disks stick <USB stick>" = "`sudo monad-disks stick <name>`";
                  "set.Name+\": not whole\"" = "`stick: not whole`";
                };
                "modules/disks/program/internal/sets/close.go" = {
                  "= \"close\"" = "Type `close`";
                };
                "modules/disks/program/internal/sets/stick.go" = {
                  "Name: \"stick\"" = "`stick: not whole`";
                };
              };
              "Try It, before Any File of Yours" = {
                "modules/boot/program/cmd/monad-boot/next.go" = {
                  "another machine, type:\\n" = "no line ends with `type:`";
                };
              };
            };
          }
        );
    expected = [ ];
  };
}
