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

  resolvers =
    nodes:
    map (lib.splitString "#")
      nodes.${server}.services.resolved.settings.Resolve.DNS;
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
    lib.mapAttrs (_: lib.filter isIPv4) trustedClocks
    // lib.listToAttrs (
      lib.imap1 (number: name: {
        inherit name;
        value = [ "10.9.1.${toString number}" ];
      }) (unlisted ++ plainClocks nodes)
    );

  certificates =
    { nodes, pkgs }:
    let
      names = map (name: "DNS:${name}") (
        lib.unique (map lib.last (resolvers nodes)) ++ lib.attrNames trustedClocks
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
    in
    {
      networking = {
        firewall.enable = false;
        interfaces.eth1.ipv4.addresses = lib.mkForce (
          [
            {
              address = "10.9.0.1";
              prefixLength = 24;
            }
          ]
          ++
            map
              (address: {
                inherit address;
                prefixLength = 32;
              })
              (
                lib.filter isIPv4 (map lib.head (resolvers nodes))
                ++ lib.concatLists (lib.attrValues (clocks nodes))
              )
        );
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
            access-control = "0.0.0.0/0 allow";
            interface = [
              "0.0.0.0@53"
              "0.0.0.0@853"
            ];
            local-data = [
              ''"example. 5 A 10.9.0.1"''
            ]
            ++ lib.concatLists (
              lib.mapAttrsToList (name: map (address: ''"${name}. 300 A ${address}"'')) (
                clocks nodes
              )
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
