# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  lib,
  machine,
  ...
}:
let
  from = change: {
    settings.nixpkgs.overlays = lib.mkBefore [
      (_: prev: { xdg-desktop-portal-gtk = change prev; })
    ];
  };
in
{
  testTurnsOffWhatNixosAddsToEveryDesktop = {
    expr =
      let
        inherit ((machine { }).config) fonts programs services;
      in
      {
        autostart = services.xserver.desktopManager.runXdgAutostartIfNone;
        fonts = fonts.enableDefaultPackages;
        speech = services.speechd.enable;
        xwayland = programs.xwayland.enable;
      };
    expected = {
      autostart = false;
      fonts = false;
      speech = false;
      xwayland = false;
    };
  };

  testNeedsTheLoginOfThePerson = {
    expr = evaluate { settings.monad.home.enable = lib.mkForce false; };
    expectedError.msg = "monad.desktop starts with the login of the person, which monad.home sets: enable monad.home";
  };

  testBuildsThePortalWithoutTheWallpapers = {
    expr =
      let
        flagged = from (
          prev:
          prev.xdg-desktop-portal-gtk.overrideAttrs { mesonFlags = [ "-Dwerror=true" ]; }
        );

        portals =
          changes:
          map
            (portal: {
              flags = portal.mesonFlags;
              gnome = lib.elem "gnome-desktop" (
                map lib.getName (lib.remove null portal.buildInputs)
              );
            })
            (
              lib.filter (portal: portal.pname == "xdg-desktop-portal-gtk")
                (machine changes).config.xdg.portal.extraPortals
            );
      in
      {
        now = portals { };
        withFlags = portals flagged;
      };
    expected = {
      now = [
        {
          flags = [ "-Dwallpaper=disabled" ];
          gnome = false;
        }
      ];
      withFlags = [
        {
          flags = [
            "-Dwerror=true"
            "-Dwallpaper=disabled"
          ];
          gnome = false;
        }
      ];
    };
  };

  testLeavesOutOfThePortalWhatItNeverUses = {
    expr =
      let
        system = machine { };
        inherit (system.pkgs) xdg-desktop-portal;
        gtk = lib.findFirst (
          portal: lib.getName portal == "xdg-desktop-portal-gtk"
        ) null system.config.xdg.portal.extraPortals;
      in
      {
        gtkIsBuiltOnTheWholeOne = lib.elem xdg-desktop-portal.whole.outPath (
          map toString gtk.buildInputs
        );
        leftOut =
          lib.filter (name: lib.hasInfix "-${name}-" xdg-desktop-portal.buildCommand)
            [
              "flatpak"
              "geoclue"
              "ostree"
              "pipewire"
              "umockdev"
            ];
      };
    expected = {
      gtkIsBuiltOnTheWholeOne = true;
      leftOut = [
        "flatpak"
        "geoclue"
        "ostree"
        "umockdev"
      ];
    };
  };

  testKeepsThePortalsThatNixosBrings = {
    expr =
      let
        portals =
          settings:
          lib.sort lib.lessThan (
            map lib.getName (machine { inherit settings; }).config.xdg.portal.extraPortals
          );
      in
      {
        ours = portals { };
        theirs = portals {
          monad.desktop.enable = lib.mkForce false;
          programs.hyprland.enable = true;
        };
      };
    expected =
      let
        both = [
          "xdg-desktop-portal-gtk"
          "xdg-desktop-portal-hyprland"
        ];
      in
      {
        ours = both;
        theirs = both;
      };
  };

  testRefusesAPortalThatNoLongerTakesGnomeDesktop = {
    expr = evaluate (
      from (
        prev:
        lib.makeOverridable (
          { gnome-settings-daemon }:
          prev.hello.overrideAttrs {
            buildInputs = [ prev.gnome-desktop ];
            passthru = { inherit gnome-settings-daemon; };
          }
        ) { inherit (prev) gnome-settings-daemon; }
      )
    );
    expectedError.msg = "the one of this nixpkgs no longer takes it";
  };

  testRefusesAPortalThatNoLongerBuildsWithGnomeDesktop = {
    expr = evaluate (
      from (
        prev:
        lib.makeOverridable (
          { gnome-desktop, gtk4 }:
          prev.hello.overrideAttrs {
            buildInputs = [ gtk4 ];
            passthru = { inherit gnome-desktop; };
          }
        ) { inherit (prev) gnome-desktop gtk4; }
      )
    );
    expectedError.msg = "or no longer builds with it: read what the portal brings now";
  };
}
