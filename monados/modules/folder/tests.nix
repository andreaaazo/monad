# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  cloudHost,
  evaluate,
  keyed,
  lib,
  machine,
  onEachRole,
  serverHost,
  ...
}:
let
  inherit ((machine { }).config)
    environment
    monad
    programs
    services
    systemd
    ;

  among = (machine { settings.monad.folder.others = true; }).config;

  told = builtins.fromJSON (
    builtins.unsafeDiscardStringContext environment.etc."monad-folder.json".text
  );

  devices = import ./devices.nix { inherit lib; };

  readsOf = text: {
    meets = devices.meetsAnother "lap" { "desk.json" = text; };
    signs = devices.signersOf { "desk.json" = text; };
  };

  none = {
    meets = false;
    signs = [ ];
  };

  key = lib.head signers;

  opens = "age1pq1" + lib.strings.replicate 1960 "q";

  desk = ''
    {
      "meets": "ZGVzayBkZXNrIGRlc2sgZGVzayBkZXNrIGRlc2sgZGU=",
      "opens": "${opens}",
      "person": "alice",
      "signs": "${key}",
      "version": 1
    }
  '';

  signers =
    map
      (
        letter:
        "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI${lib.strings.replicate 43 letter}"
      )
      [
        "A"
        "B"
      ];

  server = settings: {
    host = serverHost { };
    person = keyed;
    settings = lib.recursiveUpdate {
      monad.folder = { inherit signers; };
    } settings;
  };

  carries =
    config:
    let
      inherit (config.monad.nix) part;
      inherit (config.services) openssh;
      account = config.users.users.monad-folder or null;
    in
    {
      allows = openssh.settings.AllowUsers;
      inherit (part) contents;
      enters =
        if account == null then
          null
        else
          {
            inherit (account) group isSystemUser;
            inherit (account.openssh.authorizedKeys) keyFiles keys;
          };
      files = config.systemd.tmpfiles.settings.monad-folder or null;
      kept = lib.elem "/var/lib/monad-folder" config.monad.persistence.directories;
      rules = lib.removePrefix (lib.head (lib.splitString "Match User" openssh.extraConfig)) openssh.extraConfig;
    };

  admits =
    config:
    map
      (
        rule:
        lib.concatMapStringsSep " " (
          word: if lib.hasPrefix "/nix/store/" word then baseNameOf word else word
        ) (lib.splitString " " (lib.head (lib.splitString " # " rule)))
      )
      (
        lib.filter (line: line != "" && !lib.hasPrefix "#" line) (
          lib.splitString "\n" config.security.pam.services.monad-folder.text or ""
        )
      );

  off = option: { settings.monad.${option}.enable = lib.mkForce false; };

  withoutStore =
    text:
    lib.concatStringsSep " " (
      map (
        word:
        let
          end = builtins.match "([-+]*)/nix/store/[^/]+/bin/(.+)" word;
        in
        if end == null then word else lib.concatStrings end
      ) (lib.splitString " " text)
    );

  confined = {
    CapabilityBoundingSet = [ "" ];
    LockPersonality = true;
    NoNewPrivileges = true;
    PrivateDevices = true;
    PrivateTmp = true;
    ProtectClock = true;
    ProtectControlGroups = true;
    ProtectHome = true;
    ProtectHostname = true;
    ProtectKernelLogs = true;
    ProtectKernelModules = true;
    ProtectKernelTunables = true;
    ProtectSystem = "strict";
    RestrictNamespaces = true;
    RestrictRealtime = true;
    RestrictSUIDSGID = true;
    SystemCallArchitectures = "native";
    SystemCallFilter = [ "@system-service" ];
    User = "alice";
  };

  hidden = [
    "/dev/pts"
    "/dev/shm"
    "/var/log"
    "-/media"
    "-/mnt"
    "-/run/log"
    "-/run/media"
    "-/run/secrets.d"
  ];
in
{
  testKeepsTheHistoryOfAWorkstationAlone = {
    expr = onEachRole (config: config.monad.folder.enable);
    expected = {
      cloud = false;
      server = false;
      workstation = true;
    };
  };

  testCarriesTheFolderSealedOnEachServer = {
    expr = onEachRole (
      config:
      config.monad.folder.carry
      && lib.any (
        package: lib.getName package == "monad-files"
      ) config.environment.systemPackages
    );
    expected = {
      cloud = true;
      server = true;
      workstation = false;
    };
  };

  testReadsTheFileThatEachProgramWritesOfADevice = {
    expr = lib.mapAttrs (_: readsOf) {
      inherit desk;
      deskOnOneLine = lib.replaceStrings [ "\n  " "\n" ] [ " " " " ] desk;
      own = builtins.toJSON {
        signs = key;
        version = 1;
      };
      server = ''
        {
          "address": "2001:db8::7",
          "identity": "${key}",
          "version": 1
        }
      '';
      stick = ''
        {
          "version": 1,
          "opens": "${opens}",
          "key": "${lib.strings.replicate 64 "a"}",
          "lists": ""
        }
      '';
    };
    expected = {
      desk = {
        meets = true;
        signs = [ key ];
      };
      deskOnOneLine = {
        meets = true;
        signs = [ key ];
      };
      own = {
        meets = false;
        signs = [ key ];
      };
      server = none;
      stick = none;
    };
  };

  testReadsADeviceByWhatItsFieldsHold =
    let
      texts = lib.genAttrs [
        "\"address\": \"\""
        "\"later\": \"address\""
        "\"later\":1"
      ] (more: "{\"meets\":\"key\",\"signs\":\"${key}\",${more},\"version\":1}");
    in
    {
      expr = lib.mapAttrs (_: readsOf) texts;
      expected = lib.mapAttrs (_: _: {
        meets = true;
        signs = [ key ];
      }) texts;
    };

  testReadsNoDeviceWhoseFileHasAnotherForm =
    let
      deviceWith = more: "{ \"meets\": \"key\", \"signs\": \"${key}\", ${more} }";
      texts = {
        comment = deviceWith "/* a word */ \"version\": 1";
        cut = lib.removeSuffix "}\n" desk;
        empty = "";
        escapedName = deviceWith "\"v\\u0065rsion\": 1";
        escapedValue = deviceWith "\"person\": \"\\u0061lice\"";
        list = "{ \"version\": [ ${deviceWith "\"version\": 1"} ] }";
        long = desk + lib.strings.replicate (8192 - lib.stringLength desk) " ";
        nested = "{ \"version\": ${deviceWith "\"version\": 1"} }";
        two = desk + desk;
        twice = deviceWith "\"person\": \"alice\", \"person\":  \"bob\"";
        twiceAndEmpty = deviceWith "\"person\": \"alice\", \"version\": 1, \"person\": \"\"";
        twiceOnNewLine = deviceWith "\"person\": \"alice\",\n\"person\":\n\"bob\"";
      };
    in
    {
      expr = lib.mapAttrs (_: readsOf) texts;
      expected = lib.mapAttrs (_: _: none) texts;
    };

  testLetsTheDevicesLeaveFilesAndNothingElse = {
    expr = {
      alone =
        carries
          (machine (server {
            monad.folder.signers = [ ];
          })).config;
      among = carries (machine (server { })).config;
    };
    expected = {
      alone = {
        allows = [ "alice" ];
        contents = { };
        enters = null;
        files = null;
        kept = false;
        rules = "";
      };
      among = {
        allows = [
          "monad-folder"
          "alice"
        ];
        contents = {
          "devices/0.json" = "{\"signs\":\"${lib.head signers}\",\"version\":1}";
          "devices/1.json" = "{\"signs\":\"${lib.last signers}\",\"version\":1}";
        };
        enters = {
          group = "monad-folder";
          isSystemUser = true;
          keyFiles = [ ];
          keys = map (key: "restrict ${key}") (signers ++ [ keyed.sshKeys.laptop ]);
        };
        files = {
          "/var/lib/monad-folder".d = {
            age = "-";
            argument = "";
            group = "root";
            mode = "0755";
            type = "d";
            user = "root";
          };
          "/var/lib/monad-folder/sealed".d = {
            age = "-";
            argument = "";
            group = "monad-folder";
            mode = "0700";
            type = "d";
            user = "monad-folder";
          };
        };
        kept = true;
        rules = ''
          Match User monad-folder
            ChrootDirectory /var/lib/monad-folder
            DisableForwarding yes
            ForceCommand internal-sftp -d /sealed -p close,fstat,fsync,limits,lstat,open,opendir,posix-rename,read,readdir,realpath,remove,stat,write
            PAMServiceName monad-folder
            PermitTTY no
          Match all
        '';
      };
    };
  };

  testAdmitsADeviceWithNoManagerAndNoGreeting = {
    expr =
      lib.mapAttrs
        (
          _: host:
          admits
            (machine (
              host
              // {
                person = keyed;
                settings.monad.folder = { inherit signers; };
              }
            )).config
        )
        {
          cloud = {
            host = cloudHost { };
            virtualisation = "kvm";
          };
          server.host = serverHost { };
          workstation = { };
        };
    expected = rec {
      cloud = server;
      server = [
        "account required pam_unix.so"
        "auth required pam_deny.so"
        "password sufficient pam_unix.so nullok"
        "session required pam_unix.so"
        "session required pam_loginuid.so"
        "session optional pam_systemd.so class=background-light"
      ];
      workstation = [ ];
    };
  };

  testRefusesAKeyThatIsNoDevice = {
    expr =
      (machine (server {
        monad.folder.signers = [ "age1pq1qqqq" ];
      })).config.monad.folder.signers;
    expectedError.msg = "monad.folder.signers.*' is not of type";
  };

  testAsksForTheSftpThatTheDevicesEnterBy = {
    expr = evaluate (server {
      services.openssh.allowSFTP = false;
    });
    expectedError.msg = "monad.folder carries the folder for the devices that enter by SFTP on port 22";
  };

  testAsksForWhatKeepsTheCopies = {
    expr =
      let
        inherit
          ((machine (server {
            monad.persistence.enable = lib.mkForce false;
          })).config
          )
          assertions
          ;
      in
      lib.any (
        { assertion, message }:
        !assertion
        && lib.hasPrefix "monad.folder loses at each start what the devices left here" message
      ) assertions;
    expected = true;
  };

  testCarriesNoFolderThatItReads = {
    expr = evaluate { settings.monad.folder.carry = true; };
    expectedError.msg = "monad.folder keeps the folder whole on this machine";
  };

  testVisitsTheServersWithNoPortAndNoRoot = {
    expr =
      let
        service = systemd.services.monad-folder-carry;
      in
      {
        inherit (service)
          after
          requires
          restartIfChanged
          startLimitIntervalSec
          ;
        config = service.serviceConfig // {
          ExecStart = withoutStore service.serviceConfig.ExecStart;
        };
        mounts = service.unitConfig.RequiresMountsFor;
      };
    expected = {
      after = [ "monad-folder-key.service" ];
      config = confined // {
        BindReadOnlyPaths = [ "/persist/monad" ];
        ExecStart = "-monad-folder /etc/monad-folder.json carry";
        InaccessiblePaths = hidden;
        KillMode = "mixed";
        MemoryDenyWriteExecute = true;
        MemoryMax = "2G";
        OOMPolicy = "continue";
        OpenFile = "/persist/keys/folder_age:opens:read-only,graceful";
        ReadWritePaths = [ "/run/monad-folder" ];
        RestrictAddressFamilies = [
          "AF_INET"
          "AF_INET6"
          "AF_NETLINK"
          "AF_UNIX"
        ];
        StateDirectory = "monad-folder";
        StateDirectoryMode = "0700";
        PrivatePIDs = true;
        TemporaryFileSystem = "/persist:ro";
        TimeoutStartSec = "10min";
        Type = "oneshot";
      };
      mounts = [
        "/var/lib/monad-folder"
        "/persist/monad"
      ];
      requires = [ "monad-folder-key.service" ];
      restartIfChanged = false;
      startLimitIntervalSec = 0;
    };
  };

  testTellsTheProgramWhereEverythingIs = {
    expr = removeAttrs told [ "lib" ];
    expected = {
      agent = "/run/monad-folder-key/agent";
      cache = "/var/cache/monad-folder";
      carry = {
        account = "monad-folder";
        port = 22;
      };
      enter = {
        confined = [
          "--property=BindPaths=/persist/monad"
          "--property=CacheDirectory=monad-folder"
          "--property=CacheDirectoryMode=0700"
          "--property=CapabilityBoundingSet="
          "--property=InaccessiblePaths=/dev/pts"
          "--property=InaccessiblePaths=/dev/shm"
          "--property=InaccessiblePaths=/var/log"
          "--property=InaccessiblePaths=-/media"
          "--property=InaccessiblePaths=-/mnt"
          "--property=InaccessiblePaths=-/run/log"
          "--property=InaccessiblePaths=-/run/media"
          "--property=InaccessiblePaths=-/run/secrets.d"
          "--property=KillMode=mixed"
          "--property=LockPersonality=yes"
          "--property=MemoryMax=2G"
          "--property=NoNewPrivileges=yes"
          "--property=OOMPolicy=continue"
          "--property=PrivateDevices=yes"
          "--property=PrivatePIDs=yes"
          "--property=PrivateTmp=yes"
          "--property=ProtectClock=yes"
          "--property=ProtectControlGroups=yes"
          "--property=ProtectHome=yes"
          "--property=ProtectHostname=yes"
          "--property=ProtectKernelLogs=yes"
          "--property=ProtectKernelModules=yes"
          "--property=ProtectKernelTunables=yes"
          "--property=ProtectSystem=strict"
          "--property=ReadWritePaths=/persist/monad"
          "--property=RestrictAddressFamilies=AF_INET"
          "--property=RestrictAddressFamilies=AF_INET6"
          "--property=RestrictAddressFamilies=AF_NETLINK"
          "--property=RestrictAddressFamilies=AF_UNIX"
          "--property=RestrictNamespaces=yes"
          "--property=RestrictRealtime=yes"
          "--property=RestrictSUIDSGID=yes"
          "--property=RuntimeDirectory=monad-folder"
          "--property=RuntimeDirectoryPreserve=yes"
          "--property=StateDirectory=monad-folder"
          "--property=StateDirectoryMode=0700"
          "--property=SystemCallArchitectures=native"
          "--property=SystemCallFilter=@system-service"
          "--property=TemporaryFileSystem=/persist:ro"
          "--property=User=alice"
        ];
        door = {
          heard = "monad-folder-guests";
          interface = "monad-folder-in";
          open = "monad-folder-door";
          port = 51821;
          table = "inet nixos-fw";
        };
        held = "/run/monad-folder-let-in";
        key = "/persist/keys/folder_wireguard";
        wire = {
          interface = "monad-folder";
          network = "fd6d:6f6e:6164::/64";
          port = 51820;
        };
      };
      folder = "/persist/monad";
      host = "example";
      kept = "/nix/var/nix/profiles/system";
      meet = null;
      meets = "/run/monad-folder-meets/key";
      opens = "/run/monad-folder-opens/key";
      person = "alice";
      run = "/run/monad-folder";
      state = "/var/lib/monad-folder";
    };
  };

  testKeepsTheHistoryThroughAReboot = {
    expr = lib.elem monad.folder.state monad.persistence.directories;
    expected = true;
  };

  testLooksAsThePersonAndWritesInTwoFolders = {
    expr =
      let
        service = systemd.services.monad-folder;
      in
      {
        inherit (service)
          after
          requires
          restartIfChanged
          startLimitIntervalSec
          ;
        config =
          service.serviceConfig
          // lib.genAttrs [ "ExecStart" "ExecStopPost" ] (
            name: withoutStore service.serviceConfig.${name}
          );
        mounts = service.unitConfig.RequiresMountsFor;
      };
    expected = {
      after = [
        "monad-folder-opens.service"
        "monad-folder-key.service"
        "monad-folder-meets.service"
      ];
      requires = [ "monad-folder-key.service" ];
      restartIfChanged = false;
      startLimitIntervalSec = 0;
      config = confined // {
        BindPaths = [ "/persist/monad" ];
        CPUSchedulingPolicy = "idle";
        CacheDirectory = "monad-folder";
        CacheDirectoryMode = "0700";
        ExecStart = "-monad-folder /etc/monad-folder.json look";
        ExecStopPost = "-monad-folder /etc/monad-folder.json stopped";
        IOSchedulingClass = "idle";
        InaccessiblePaths = hidden;
        KillMode = "mixed";
        MemoryMax = "2G";
        OOMPolicy = "continue";
        ReadWritePaths = [ "/persist/monad" ];
        RestrictAddressFamilies = [
          "AF_INET"
          "AF_INET6"
          "AF_NETLINK"
          "AF_UNIX"
        ];
        RuntimeDirectory = "monad-folder";
        RuntimeDirectoryPreserve = true;
        StateDirectory = "monad-folder";
        StateDirectoryMode = "0700";
        PrivatePIDs = true;
        TemporaryFileSystem = "/persist:ro";
        TimeoutStartSec = "10min";
        Type = "oneshot";
      };
      mounts = [
        "/var/lib/monad-folder"
        "/persist/monad"
      ];
    };
  };

  testSaysInEachNewTerminalWhatWaits = {
    expr = lib.hasInfix "/var/lib/monad-folder/notices.txt" programs.bash.interactiveShellInit;
    expected = true;
  };

  testLooksEachMinuteAndAfterASwitchOrAnAnswer = {
    expr = {
      path = { inherit (systemd.paths.monad-folder) pathConfig wantedBy; };
      timer = { inherit (systemd.timers.monad-folder) timerConfig wantedBy; };
    };
    expected = {
      path = {
        pathConfig.PathChanged = [
          "/nix/var/nix/profiles"
          "/var/lib/monad-folder/answer.json"
        ];
        wantedBy = [ "paths.target" ];
      };
      timer = {
        timerConfig = {
          AccuracySec = "10s";
          OnActiveSec = "0";
          OnUnitInactiveSec = "1min";
        };
        wantedBy = [ "timers.target" ];
      };
    };
  };

  testCopiesTheFolderOnAKnownStickWhenItIsPluggedIn = {
    expr =
      let
        service = systemd.services."monad-folder-stick@";
        steps = service.serviceConfig;
      in
      {
        inherit (service)
          after
          bindsTo
          restartIfChanged
          startLimitIntervalSec
          ;
        config = steps // {
          ExecCondition = withoutStore steps.ExecCondition;
          ExecStart = withoutStore steps.ExecStart;
          ExecStartPost = map withoutStore steps.ExecStartPost;
          ExecStartPre = withoutStore steps.ExecStartPre;
          ExecStopPost = withoutStore steps.ExecStopPost;
        };
        home = service.environment.HOME;
        mounts = service.unitConfig.RequiresMountsFor;
        rule = lib.filter (lib.hasInfix "monad-folder") (
          lib.splitString "\n" services.udev.extraRules
        );
      };
    expected = {
      after = [ "dev-%i.device" ];
      bindsTo = [ "dev-%i.device" ];
      restartIfChanged = false;
      startLimitIntervalSec = 0;
      config = removeAttrs confined [ "PrivateDevices" ] // {
        BindPaths = [ "/persist/monad" ];
        CacheDirectory = "monad-folder";
        CacheDirectoryMode = "0700";
        DeviceAllow = [ "/dev/%I rw" ];
        DevicePolicy = "closed";
        ExecCondition = "monad-folder-stick known /dev/%I";
        ExecStart = "-monad-folder-stick copies /run/media/monad-folder-stick-%i %n";
        ExecStartPost = [
          "-+systemd-umount /run/media/monad-folder-stick-%i"
          "-monad-folder-stick ends /dev/%I"
        ];
        ExecStartPre = "-+systemd-mount --quiet --collect --fsck=no --owner=alice --options=nosuid,nodev,noexec,umask=0077 /dev/%I /run/media/monad-folder-stick-%i";
        ExecStopPost = "-+systemd-umount /run/media/monad-folder-stick-%i";
        InaccessiblePaths = lib.remove "-/run/media" hidden;
        MemoryMax = "2G";
        OOMPolicy = "continue";
        ReadWritePaths = [
          "/persist/monad"
          "-/run/media/monad-folder-stick-%i"
        ];
        RemainAfterExit = true;
        RestrictAddressFamilies = [
          "AF_INET"
          "AF_INET6"
          "AF_NETLINK"
          "AF_UNIX"
        ];
        RuntimeDirectory = "monad-folder-stick/%i";
        RuntimeDirectoryMode = "0700";
        PrivatePIDs = true;
        TemporaryFileSystem = "/persist:ro";
        Type = "oneshot";
        WorkingDirectory = "/persist/monad";
      };
      home = "/var/cache/monad-folder";
      mounts = [
        "/var/lib/monad-folder"
        "/persist/monad"
      ];
      rule = [
        ''ACTION=="add", SUBSYSTEM=="block", ENV{ID_BUS}=="usb", ENV{ID_FS_TYPE}=="vfat|exfat", TAG+="systemd", ENV{SYSTEMD_WANTS}+="monad-folder-stick@%k.service"''
      ];
    };
  };

  testHoldsTheKeyWhereNoProgramOfThePersonReadsIt = {
    expr =
      let
        service = systemd.services.monad-folder-key;
      in
      {
        config =
          service.serviceConfig
          // lib.genAttrs [ "ExecStart" "ExecStartPost" "ExecStartPre" ] (
            name: withoutStore service.serviceConfig.${name}
          );
        environment = service.environment.SSH_AUTH_SOCK;
        inherit (service)
          after
          requires
          restartIfChanged
          startLimitIntervalSec
          ;
        unitConfig = removeAttrs service.unitConfig [
          "After"
          "Description"
          "Requires"
          "StartLimitIntervalSec"
        ];
        socket = {
          inherit (systemd.sockets.monad-folder-key)
            socketConfig
            startLimitIntervalSec
            wantedBy
            ;
          unneeded = systemd.sockets.monad-folder-key.unitConfig.StopWhenUnneeded;
        };
      };
    expected = {
      after = [ "monad-folder-key.socket" ];
      requires = [ "monad-folder-key.socket" ];
      config = confined // {
        ExecStart = "ssh-agent -D";
        ExecStartPost = "-+ssh-add -q /persist/keys/folder_ed25519";
        ExecStartPre = "-+monad-folder-key /persist/keys/folder_ed25519";
        MemoryDenyWriteExecute = true;
        PrivateNetwork = true;
        RestrictAddressFamilies = "AF_UNIX";
        StandardOutput = "null";
        SuccessExitStatus = "2 SIGKILL";
      };
      environment = "/run/monad-folder-key/agent";
      restartIfChanged = false;
      startLimitIntervalSec = 0;
      unitConfig = {
        RequiresMountsFor = [ "/persist/keys/folder_ed25519" ];
        StopWhenUnneeded = true;
      };
      socket = {
        socketConfig = {
          DirectoryMode = "0755";
          ListenStream = "/run/monad-folder-key/agent";
          RemoveOnStop = true;
          SocketMode = "0600";
          SocketUser = "alice";
          TriggerLimitIntervalSec = 0;
        };
        startLimitIntervalSec = 0;
        unneeded = true;
        wantedBy = [ ];
      };
    };
  };

  testOpensItsPortOnlyWithAnotherDevice =
    let
      opens = config: {
        inherit (config.networking.firewall)
          allowedTCPPorts
          allowedUDPPorts
          extraInputRules
          ;
        behind = lib.mapAttrs (
          _: card: card.allowedTCPPorts
        ) config.networking.firewall.interfaces;
        listens =
          lib.mapAttrs
            (_: socket: {
              inherit (socket) before socketConfig startLimitIntervalSec;
              waitedByEachService = socket.unitConfig.DefaultDependencies or true;
            })
            (
              lib.filterAttrs (
                _: socket:
                lib.hasInfix "51820" "${toString (socket.socketConfig.ListenStream or "")}"
              ) config.systemd.sockets
            );
      };
      closed = {
        allowedTCPPorts = [ ];
        allowedUDPPorts = [ ];
        behind = { };
        extraInputRules = "ip6 saddr fe80::/10 udp dport @monad-folder-door udp length 100 @th,64,32 0x02000000 socket wildcard 1 accept";
        listens = { };
      };
    in
    {
      expr = {
        alone = opens (machine { }).config;
        among = opens among;
      };
      expected = {
        alone = closed;
        among = closed // {
          behind.monad-folder = [ 51820 ];
          extraInputRules = ''
            ip6 saddr fe80::/10 udp dport 51820 socket wildcard 1 accept
            ip6 saddr fe80::/10 udp dport @monad-folder-door udp length 100 @th,64,32 0x02000000 socket wildcard 1 accept'';
          listens.monad-folder-hear = {
            before = [ "shutdown.target" ];
            socketConfig = {
              Accept = true;
              BindIPv6Only = "ipv6-only";
              BindToDevice = "monad-folder";
              ListenStream = "[::]:51820";
              MaxConnections = 8;
              TriggerLimitIntervalSec = 0;
            };
            startLimitIntervalSec = 0;
            waitedByEachService = false;
          };
        };
      };
    };

  testCountsWhoAnswersAtADoorThatShutsByItself = {
    expr =
      let
        inherit ((machine { }).config) networking;
      in
      lib.hasPrefix ''
        set monad-folder-door {
          type inet_service
          flags timeout
        }

        set monad-folder-guests {
          type ipv6_addr
          size 64
          flags dynamic, timeout
          timeout 1m
        }

        chain monad-folder-guests {
          type filter hook input priority filter - 1; policy accept;
          ip6 saddr fe80::/10 udp dport @monad-folder-door udp length 100 @th,64,32 0x02000000 add @monad-folder-guests { ip6 saddr }
        }
      '' networking.nftables.tables.nixos-fw.content;
    expected = true;
  };

  testGivesTheServersTheProgramsOfTheirUpdate = {
    expr = lib.subtractLists (map lib.getName environment.systemPackages) [
      "nh"
      "nix"
      "openssh"
    ];
    expected = [ ];
  };

  testGivesTheOwnerTheCommand = {
    expr =
      map (command: withoutStore (lib.last (lib.splitString "\nexec " command.text)))
        (
          lib.filter (
            package: lib.getName package == "monad-folder"
          ) environment.systemPackages
        );
    expected = [ "monad-folder /etc/monad-folder.json \"$@\"\n\n" ];
  };

  testTellsTheProgramHowToMeet = {
    expr =
      let
        inherit
          (builtins.fromJSON (
            builtins.unsafeDiscardStringContext
              among.environment.etc."monad-folder.json".text
          ))
          meet
          ;
      in
      meet // { gives = withoutStore meet.gives; };
    expected = {
      called = "/run/monad-folder-call/called.json";
      gives = "monad-folder /etc/monad-folder.json give";
      wire = {
        interface = "monad-folder";
        network = "fd6d:6f6e:6164::/64";
        port = 51820;
      };
    };
  };

  testMakesTheKeyThatTheOthersMeetWhereRootAloneWrites = {
    expr =
      let
        service = systemd.services.monad-folder-meets;
      in
      {
        inherit (service) restartIfChanged startLimitIntervalSec;
        config = service.serviceConfig // {
          ExecStart = withoutStore service.serviceConfig.ExecStart;
        };
        unit = lib.getAttrs [
          "ConditionPathExists"
          "RequiresMountsFor"
        ] service.unitConfig;
      };
    expected = {
      config = removeAttrs confined [ "User" ] // {
        ExecStart = "-monad-folder-meets /persist/keys/folder_wireguard";
        MemoryDenyWriteExecute = true;
        PrivateNetwork = true;
        ReadWritePaths = [ "/persist" ];
        RestrictAddressFamilies = "none";
        RuntimeDirectory = "monad-folder-meets";
        RuntimeDirectoryPreserve = true;
        Type = "oneshot";
      };
      restartIfChanged = false;
      startLimitIntervalSec = 0;
      unit = {
        ConditionPathExists = "!/run/monad-folder-meets/key";
        RequiresMountsFor = [ "/persist/keys/folder_wireguard" ];
      };
    };
  };

  testMeetsTheOthersWithTheLeastThatEachPartNeeds = {
    expr =
      lib.mapAttrs
        (_: service: {
          inherit (service)
            requires
            restartIfChanged
            startLimitIntervalSec
            wants
            ;
          after = lib.filter (lib.hasPrefix "monad-") service.after;
          config = service.serviceConfig // {
            ExecStart = withoutStore service.serviceConfig.ExecStart;
          };
          unit = lib.filterAttrs (
            name: _:
            lib.elem name [
              "CollectMode"
              "ConditionPathExists"
              "RequiresMountsFor"
            ]
          ) service.unitConfig;
        })
        (
          lib.getAttrs [
            "monad-folder-call"
            "monad-folder-hear@"
            "monad-folder-opens"
            "monad-folder-visit"
          ] among.systemd.services
        );
    expected =
      let
        common =
          removeAttrs confined [
            "CapabilityBoundingSet"
            "User"
          ]
          // {
            MemoryDenyWriteExecute = true;
          };
        person = common // {
          BindReadOnlyPaths = [ "/persist/monad" ];
          CapabilityBoundingSet = [ "" ];
          InaccessiblePaths = hidden;
          MemoryMax = "1G";
          OOMPolicy = "continue";
          ReadWritePaths = [ "/run/monad-folder" ];
          StateDirectory = "monad-folder";
          StateDirectoryMode = "0700";
          PrivatePIDs = true;
          TemporaryFileSystem = "/persist:ro";
          User = "alice";
        };
        plain = {
          after = [ ];
          requires = [ ];
          restartIfChanged = false;
          startLimitIntervalSec = 0;
          wants = [ ];
        };
      in
      {
        monad-folder-call = plain // {
          config = common // {
            AmbientCapabilities = [ "CAP_NET_ADMIN" ];
            CapabilityBoundingSet = [ "CAP_NET_ADMIN" ];
            ExecStart = "-monad-folder /etc/monad-folder.json call";
            LoadCredential = "key:/persist/keys/folder_wireguard";
            RestrictAddressFamilies = [
              "AF_INET6"
              "AF_NETLINK"
              "AF_UNIX"
            ];
            RuntimeDirectory = "monad-folder-call";
            RuntimeDirectoryPreserve = true;
            TimeoutStartSec = "5min";
            Type = "oneshot";
            User = "monad-folder-call";
          };
          unit.ConditionPathExists = "/persist/keys/folder_wireguard";
        };
        "monad-folder-hear@" = plain // {
          after = [ "monad-folder-key.service" ];
          config = person // {
            ExecStart = "-monad-folder /etc/monad-folder.json hear";
            PrivateNetwork = true;
            RestrictAddressFamilies = [
              "AF_INET6"
              "AF_UNIX"
            ];
            RuntimeDirectory = "monad-folder-hear/%i";
            RuntimeDirectoryMode = "0700";
            RuntimeMaxSec = "1h";
            StandardError = "journal";
            StandardInput = "socket";
          };
          requires = [ "monad-folder-key.service" ];
          unit.CollectMode = "inactive-or-failed";
        };
        monad-folder-opens = plain // {
          config = common // {
            CapabilityBoundingSet = [ "" ];
            ExecStart = "-monad-folder-opens /persist/keys/folder_age";
            PrivateNetwork = true;
            ReadWritePaths = [ "/persist" ];
            RestrictAddressFamilies = "none";
            RuntimeDirectory = "monad-folder-opens";
            RuntimeDirectoryPreserve = true;
            Type = "oneshot";
          };
          unit = {
            ConditionPathExists = "!/run/monad-folder-opens/key";
            RequiresMountsFor = [ "/persist/keys/folder_age" ];
          };
        };
        monad-folder-visit = plain // {
          after = [
            "monad-folder-call.service"
            "monad-folder-hear.socket"
            "monad-folder-key.service"
          ];
          config = person // {
            ExecStart = "-monad-folder /etc/monad-folder.json visit";
            IPAddressAllow = "fd6d:6f6e:6164::/64";
            IPAddressDeny = "any";
            LimitFSIZE = "256M";
            RestrictAddressFamilies = [
              "AF_INET6"
              "AF_NETLINK"
              "AF_UNIX"
            ];
            TimeoutStartSec = "10min";
            Type = "oneshot";
          };
          unit.RequiresMountsFor = [
            "/var/lib/monad-folder"
            "/persist/monad"
          ];
          wants = [
            "monad-folder-call.service"
            "monad-folder-hear.socket"
            "monad-folder-key.service"
          ];
        };
      };
  };

  testVisitsWhenALookAsksAndLooksAtWhatAVisitBrought = {
    expr = lib.mapAttrs (_: path: { inherit (path) pathConfig wantedBy; }) (
      lib.filterAttrs (
        name: _: lib.hasPrefix "monad-folder-" name
      ) among.systemd.paths
    );
    expected = {
      monad-folder-carry = {
        pathConfig.PathExists = "/run/monad-folder/carry.json";
        wantedBy = [ "paths.target" ];
      };
      monad-folder-news = {
        pathConfig = {
          PathChanged = "/var/lib/monad-folder/history/refs/devices";
          Unit = "monad-folder.service";
        };
        wantedBy = [ "paths.target" ];
      };
      monad-folder-visit = {
        pathConfig.PathExists = "/run/monad-folder/meeting.json";
        wantedBy = [ "paths.target" ];
      };
    };
  };

  testWritesAPersonAsNixWithTheLibraryItShips = {
    expr = import ./program/internal/data/write.nix {
      inherit (told) lib;
      value = builtins.toJSON {
        git.author = "Al \${x} \"q\"";
        keyboards = { };
        placeholder = true;
        sshKeys."the desk" = "ssh-ed25519 AAAA";
      };
    };
    expected = ''
      {
        git = {
          author = "Al \''${x} \"q\"";
        };
        keyboards = { };
        placeholder = true;
        sshKeys = {
          "the desk" = "ssh-ed25519 AAAA";
        };
      }
    '';
  };

  testAsksForTheRulesOfNftables = {
    expr = evaluate { settings.networking.nftables.enable = lib.mkForce false; };
    expectedError.msg = "monad.folder opens its ports to the machines of a link alone";
  };

  testAsksForTheFirewall = {
    expr = evaluate { settings.networking.firewall.enable = lib.mkForce false; };
    expectedError.msg = "monad.folder opens its ports to the machines of a link alone";
  };

  testAsksForTheFolderWhole = {
    expr = evaluate { settings.monad.nix.folder = lib.mkForce false; };
    expectedError.msg = "monad.folder keeps the history of monad.nix.repository, which holds no whole folder here";
  };

  testAsksForWhatSurvivesAReboot = {
    expr =
      let
        inherit ((machine (off "persistence")).config) assertions;
      in
      lib.any (
        { assertion, message }:
        !assertion
        && lib.hasPrefix "monad.folder loses its history and its key at each start" message
      ) assertions;
    expected = true;
  };

  testAsksForThePerson = {
    expr = evaluate (off "users");
    expectedError.msg = "monad.folder works as the person of monad.users";
  };

  testThePathOfTheProgramHoldsWhatItRuns = {
    expr =
      map (path: lib.getName (lib.substring 33 (-1) (baseNameOf (dirOf path))))
        (
          lib.splitString ":" (
            lib.last (
              lib.splitString " " (
                lib.trim (
                  builtins.unsafeDiscardStringContext
                    ((machine { }).pkgs.callPackage ./program { }).postInstall
                )
              )
            )
          )
        );
    expected = [
      "age-without-plugins"
      "git-minimal"
      "iproute2"
      "nftables"
      "nix"
      "openssh"
      "systemd"
      "util-linux"
      "wireguard-tools"
    ];
  };
}
