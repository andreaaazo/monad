# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.monad.folder;

  inherit (import ./door.nix) account port;

  inherit (config.monad) nix persistence ssh;

  inherit (config.networking) hostName;

  place = "/var/lib/${account}";

  file = "devices/${hostName}.json";

  files = pkgs.writeShellApplication {
    name = "monad-files";
    runtimeInputs = [
      config.programs.ssh.package
      pkgs.coreutils
      pkgs.gnutar
      pkgs.jq
    ];
    text = ''
      if [[ -z ''${SSH_CONNECTION-} ]]; then
        echo "monad-files: error: type it from the PC with your folder, as: ssh ADDRESS monad-files | tar -x devices/${hostName}.json hosts/${hostName}" >&2
        exit 1
      fi
      read -r _ _ address _ <<<"$SSH_CONNECTION"
      if [[ ''${address,,} == fe80:* ]]; then
        echo "monad-files: error: $address holds on one cable alone: enter by another address of ${hostName}" >&2
        exit 1
      fi
      read -r _ identity < <(ssh-keyscan -q -t ed25519 -p ${toString port} 127.0.0.1) || {
        echo "monad-files: error: the SSH of ${hostName} does not tell its own key" >&2
        exit 1
      }
      cd -- ${nix.repository}
      mkdir --parents -- devices
      jq --null-input --arg address "$address" --arg identity "$identity" \
        '{$address, $identity, version: 1}' >${file}.new
      mv --no-target-directory -- ${file}.new ${file}
      tar --create --file=- -- ${file} hosts/${hostName}
    '';
  };
in
{
  config = lib.mkIf cfg.carry (
    lib.mkMerge [
      {
        assertions = [
          {
            assertion = !cfg.enable;
            message = "monad.folder keeps the folder whole on this machine, which then does not carry it sealed too: turn off monad.folder.carry, or monad.folder.enable.";
          }
        ];

        environment.systemPackages = [ files ];
      }
      (lib.mkIf (cfg.signers != [ ]) {
        assertions = [
          {
            assertion =
              config.services.openssh.enable
              && config.services.openssh.allowSFTP
              && lib.elem port config.services.openssh.ports;
            message = "monad.folder carries the folder for the devices that enter by SFTP on port ${toString port}: enable monad.ssh.";
          }
          {
            assertion = persistence.enable;
            message = "monad.folder loses at each start what the devices left here without monad.persistence: enable it.";
          }
        ];

        monad = {
          nix.part.contents = lib.listToAttrs (
            lib.imap0 (
              number: signs:
              lib.nameValuePair "devices/${toString number}.json" (
                builtins.toJSON {
                  inherit signs;
                  version = 1;
                }
              )
            ) cfg.signers
          );
          persistence.directories = [ place ];
        };

        security.pam.services.${account} = {
          setEnvironment = false;
          unixAuth = false;
        };

        services.openssh = {
          extraConfig = lib.mkAfter ''
            Match User ${account}
              ChrootDirectory ${place}
              DisableForwarding yes
              ForceCommand internal-sftp -d /sealed -p close,fstat,fsync,limits,lstat,open,opendir,posix-rename,read,readdir,realpath,remove,stat,write
              PAMServiceName ${account}
              PermitTTY no
            Match all
          '';
          settings.AllowUsers = [ account ];
        };

        systemd = {
          services.sshd.serviceConfig.OOMPolicy = "continue";

          tmpfiles.settings.monad-folder = {
            ${place}.d = {
              group = "root";
              mode = "0755";
              user = "root";
            };
            "${place}/sealed".d = {
              group = account;
              mode = "0700";
              user = account;
            };
          };
        };

        users = {
          groups.${account} = { };
          users.${account} = {
            description = "Who leaves the owner's folder here, sealed";
            group = account;
            isSystemUser = true;
            openssh.authorizedKeys.keys = map (key: "restrict ${key}") (
              cfg.signers ++ lib.attrValues ssh.keys
            );
          };
        };
      })
    ]
  );
}
