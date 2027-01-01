# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  image,
  installer,
  lib,
  machineImage,
  pkgs,
  serverImage,
}:
let
  questions = installer.override { command = "questions"; };

  test = lib.fileset.toSource {
    root = ./.;
    fileset = lib.fileset.fileFilter (file: file.hasExt "py") ./.;
  };

  shared = lib.fileset.toSource {
    root = ../../tests;
    fileset = ../../tests/typed.py;
  };
in
pkgs.runCommand "test-installer-answers"
  {
    NIX_REMOTE = "dummy://";
    nativeBuildInputs = [
      installer
      pkgs.nix
      pkgs.python3
      questions
    ];
  }
  ''
    installer --help >$out
    if ! grep --extended-regexp --quiet '"code":"path:[^"]+-repository[?]dir=monados' ${image}; then
      echo 'the ISO carries a repository whose size has no limit' >&2
      exit 1
    fi
    PYTHONPATH=${shared} python3 -B ${test}/answers.py "$SHELL" ${lib.getExe questions} ${image} ${serverImage} ${machineImage} \
      ${../program/internal/installation/testdata/server.txt}
  ''
