# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  image,
  installer,
  lib,
  pkgs,
  serverImage,
}:
let
  questions = (installer.override { command = "questions"; }).overrideAttrs {
    doCheck = false;
  };

  test = lib.fileset.toSource {
    root = ./.;
    fileset = lib.fileset.unions [
      ./answers.py
      ./steps.py
    ];
  };
in
pkgs.runCommand "test-installer-answers"
  {
    nativeBuildInputs = [
      installer
      pkgs.python3
      questions
    ];
  }
  ''
    installer --help >$out
    python3 -B ${test}/answers.py "$SHELL" ${lib.getExe questions} ${image} ${serverImage}
  ''
