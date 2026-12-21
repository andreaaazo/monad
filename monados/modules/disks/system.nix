# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ persist, repository }: {
  "@root" = {
    mountpoint = "/";
    hardened = true;
    noexec = false;
  };
  "@nix" = {
    mountpoint = "/nix";
    hardened = true;
    noexec = false;
  };
  "@persist" = {
    mountpoint = persist;
    hardened = true;
    noexec = true;
  };
  "@home" = {
    mountpoint = "${persist}/home";
    hardened = true;
    noexec = false;
  };
  "@monad" = {
    mountpoint = repository;
    hardened = true;
    noexec = false;
  };
  "@cache" = {
    mountpoint = "${persist}/cache";
    hardened = false;
    noexec = false;
  };
  "@snapshots" = {
    mountpoint = "/.snapshots";
    hardened = true;
    noexec = true;
  };
}
