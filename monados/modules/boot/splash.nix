# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  lighter,
  options,
  ...
}:
let
  cfg = config.monad.boot;

  inherit (config.boot.plymouth) font;
in
{
  config = lib.mkIf (cfg.enable && !options.monad.boot.server.isDefined) {
    boot = {
      initrd.systemd.contents = {
        "/etc/fonts/fonts.conf".enable = false;
        "/etc/plymouth/fonts".enable = false;
        "/usr/share/fonts/Plymouth-monospace.ttf".source = font;
        "/usr/share/fonts/Plymouth.ttf".source = font;
      };
      plymouth = {
        enable = true;
        extraConfig = "UseSimpledrm=1";
        package = lighter {
          package = options.boot.plymouth.package.default;
          removed = [ "lib/plymouth/label-pango.so" ];
        };
      };
    };
  };
}
