# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  lighter,
  pkgs,
  ...
}:
let
  cfg = config.monad.desktop;

  gtk = pkgs.xdg-desktop-portal-gtk;

  takes = lib.functionArgs gtk.override ? gnome-desktop;

  brings = map lib.getName (lib.remove null gtk.buildInputs);

  withoutWallpapers =
    lib.throwIfNot (takes && lib.elem "gnome-desktop" brings)
      "monad.desktop leaves gnome-desktop out of the GTK portal, and the one of this nixpkgs no longer takes it, or no longer builds with it: read what the portal brings now, then mend modules/desktop/portal.nix or delete it."
      (
        (gtk.override {
          gnome-desktop = null;
          xdg-desktop-portal = pkgs.xdg-desktop-portal.whole;
        }).overrideAttrs
          (old: {
            mesonFlags = old.mesonFlags or [ ] ++ [ "-Dwallpaper=disabled" ];
          })
      );
in
{
  config = lib.mkIf (cfg.enable && cfg.compositor == "hyprland") {
    nixpkgs.overlays = [
      (_: prev: {
        xdg-desktop-portal = lighter {
          package = prev.xdg-desktop-portal;
          unused = [
            prev.flatpak
            prev.geoclue2
            prev.ostree
            prev.umockdev.out
          ];
        };
      })
    ];

    xdg.portal.extraPortals = lib.mkForce [
      config.programs.hyprland.portalPackage
      withoutWallpapers
    ];
  };
}
