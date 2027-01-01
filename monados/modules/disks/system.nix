# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ persist, repository }: {
  "@root" = {
    mountpoint = "/";
    noexec = false;
  };
  "@nix" = {
    mountpoint = "/nix";
    noexec = false;
  };
  "@persist" = {
    mountpoint = persist;
    noexec = true;
  };
  "@home" = {
    mountpoint = "${persist}/home";
    noexec = false;
  };
  "@monad" = {
    mountpoint = repository;
    noexec = false;
  };
}
