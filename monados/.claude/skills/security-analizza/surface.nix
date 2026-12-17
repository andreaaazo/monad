# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

config:
let
  enabled =
    set: builtins.filter (name: set.${name}.enable) (builtins.attrNames set);
  normalUsers = builtins.filter (name: config.users.users.${name}.isNormalUser) (
    builtins.attrNames config.users.users
  );
in
{
  firewall = {
    inherit (config.networking.firewall)
      enable
      allowPing
      allowedTCPPorts
      allowedUDPPorts
      allowedTCPPortRanges
      allowedUDPPortRanges
      trustedInterfaces
      ;
  };
  openssh = config.services.openssh.enable;
  users = builtins.listToAttrs (
    map (name: {
      inherit name;
      value = config.users.users.${name}.extraGroups;
    }) normalUsers
  );
  inherit (config.users) mutableUsers;
  sudo = { inherit (config.security.sudo) enable wheelNeedsPassword; };
  sudoRs = config.security.sudo-rs.enable;
  wrappers = builtins.mapAttrs (_: wrapper: {
    inherit (wrapper) setuid setgid capabilities;
  }) config.security.wrappers;
  polkit = config.security.polkit.enable;
  apparmor = config.security.apparmor.enable;
  tpm2 = config.security.tpm2.enable;
  inherit (config.security) lockKernelModules protectKernelImage;
  inherit (config.boot) kernelParams;
  sysctl = config.boot.kernel.sysctl;
  bootloader = {
    grub = config.boot.loader.grub.enable;
    systemdBoot = { inherit (config.boot.loader.systemd-boot) enable editor; };
  };
  luks = builtins.attrNames config.boot.initrd.luks.devices;
  nix = {
    inherit (config.nix.settings)
      substituters
      trusted-public-keys
      trusted-users
      allowed-users
      ;
  };
  services = enabled config.systemd.services;
}
