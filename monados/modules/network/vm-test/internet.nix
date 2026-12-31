# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  server,
  plainClocks ? _: [ ],
}:
let
  isIPv4 = address: !lib.hasInfix ":" address;

  trustedClocks = lib.importJSON ../clocks.json;

  asked =
    nodes:
    map (lib.splitString "#")
      nodes.${server}.services.resolved.settings.Resolve.DNS;

  at = prefixLength: address: { inherit address prefixLength; };
in
rec {
  clock = ''
    allow all
    local stratum 1
  '';

  clocks =
    nodes:
    let
      unlisted = lib.attrNames (
        lib.filterAttrs (_: addresses: addresses == [ ]) trustedClocks
      );
    in
    trustedClocks
    // lib.listToAttrs (
      lib.imap1 (number: name: {
        inherit name;
        value = [ "10.9.1.${toString number}" ];
      }) (unlisted ++ plainClocks nodes)
    );

  resolvers = nodes: map lib.head (asked nodes);

  certificates =
    { nodes, pkgs }:
    let
      names = map (name: "DNS:${name}") (
        lib.unique (map lib.last (asked nodes)) ++ lib.attrNames trustedClocks
      );
      dates = "-not_before 20200101000000Z -not_after 21000101000000Z";
    in
    pkgs.runCommand "certificates" { nativeBuildInputs = [ pkgs.openssl ]; } ''
      mkdir "$out"
      cd "$out"
      openssl ecparam -name prime256v1 -genkey -noout -out authority.key
      openssl ecparam -name prime256v1 -genkey -noout -out server.key
      openssl req -x509 ${dates} -key authority.key -subj /CN=authority \
        -addext basicConstraints=critical,CA:TRUE -out authority.pem
      openssl req -x509 ${dates} -key server.key -subj /CN=server \
        -CA authority.pem -CAkey authority.key \
        -addext basicConstraints=critical,CA:FALSE \
        -addext subjectAltName=${lib.concatStringsSep "," names} -out server.pem
      chmod a+r server.key
    '';

  node =
    { nodes, pkgs, ... }:
    let
      keys = certificates { inherit nodes pkgs; };
      far = lib.partition isIPv4 (
        resolvers nodes ++ lib.concatLists (lib.attrValues (clocks nodes))
      );
    in
    {
      networking = {
        firewall.enable = false;
        interfaces.eth1 = {
          ipv4.addresses = lib.mkForce ([ (at 24 "10.9.0.1") ] ++ map (at 32) far.right);
          ipv6.addresses = map (at 128) far.wrong;
        };
        useDHCP = false;
      };

      services = {
        chrony = {
          enable = true;
          enableNTS = false;
          extraConfig = ''
            ${clock}
            ntsservercert ${keys}/server.pem
            ntsserverkey ${keys}/server.key
          '';
          servers = [ ];
        };

        timesyncd.enable = false;

        unbound = {
          enable = true;
          resolveLocalQueries = false;
          settings.server = {
            access-control = [
              "0.0.0.0/0 allow"
              "::/0 allow"
            ];
            interface = [
              "0.0.0.0@53"
              "0.0.0.0@853"
              "::@53"
              "::@853"
            ];
            local-data = [
              ''"example. 5 A 10.9.0.1"''
            ]
            ++ lib.concatLists (
              lib.mapAttrsToList (
                name:
                map (
                  address: ''"${name}. 300 ${if isIPv4 address then "A" else "AAAA"} ${address}"''
                )
              ) (clocks nodes)
            );
            local-zone = [ "example. redirect" ];
            module-config = "iterator";
            tls-service-key = "${keys}/server.key";
            tls-service-pem = "${keys}/server.pem";
          };
        };
      };

      virtualisation = {
        graphics = false;
        restrictNetwork = true;
        vlans = [ 1 ];
      };
    };
}
