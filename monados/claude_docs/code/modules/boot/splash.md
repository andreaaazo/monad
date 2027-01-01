<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The splash

`modules/boot/splash.nix`: Plymouth, which asks for the passphrase of the disk on a workstation.

## How it works

- `UseSimpledrm=1`: without it Plymouth waits 8 seconds for the graphics driver, kept out of the initrd; the benchmark
  holds it.
- It writes with its FreeType plugin, so the initrd holds no Pango nor X11, @@MIB@@ MiB less (measured). `lighter` (ADR 0261)
  takes the Pango one out of the package, and Plymouth tries the other next (`ply-label.c` of 26.134.222). The package is the
  one of the running system too.
- That plugin finds its font by `fc-match`, which the initrd lacks, then only at `/usr/share/fonts/Plymouth.ttf`, and at
  `Plymouth-monospace.ttf` for the messages behind `Esc`, where upstream's own script for an initrd puts them
  (`plymouth-populate-initrd`). NixOS does not; its folder of fonts and its `fonts.conf`, which Pango alone read, are off.
- **With no font the prompt has no words, and nothing fails**: `vm-test/splash.nix` reads them on the screen.

## The test

- `boot-splash`, with a keyboard in `ch`: a disk that the initrd makes and locks, the words of the prompt read on the screen by
  Tesseract, a wrong passphrase, the words again, then the right one, and the machine starts.

## Benchmark

- `task bench:boot`: Plymouth as NixOS turns it on against the slice. It looks for any change of the screen, so a prompt with no
  words is no fault to it.
- The limit, over three starts: a median at least 6 seconds before the default's.

## Open points

- FreeType alone shapes no script that joins its letters, as Arabic: the prompt of systemd is in English.
- For nixpkgs: the font where the FreeType plugin looks for it.
