<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Installer

> [!WARNING]
> Your machines and people live in a folder of your own PC: never bring a real one into this public
> repository, not even by the `--force` that Git suggests.

Installs any workstation or server at home of monados, new or not, without a network. It
refuses, before it touches a disk, a server in the cloud, which
[your PC installs](#install-a-server-in-the-cloud), and a host whose `host.nix`, or the
`person.nix` of its person, says `placeholder`: its data are invented. These steps are for the
ISO of the same version: read them on the branch
[`stable`](https://github.com/andreaaazo/monad/blob/stable/monados/installer/README.md), or on
the tag of a release. A [release](https://github.com/andreaaazo/monad/releases) without
this page holds its ISO, and its own steps in its notes.

## Install

1. On a PC with Linux on x86_64 and [Nix](https://nixos.org/download), open a terminal in your folder, the one
   with `flake.nix`: it holds your machines and your people, and on a workstation of monadOS it is
   `/persist/monad`. The first time, make it:

   ```bash
   mkdir ~/machines && cd ~/machines
   ```

   ```bash
   nix --extra-experimental-features 'nix-command flakes' flake init --template 'github:andreaaazo/monad/stable?dir=monados'
   ```

   Then take the newest release, then build its ISO, which takes long and ends in `~/monados-iso/iso/`. For
   another release, or a fork, first change the address in `flake.nix`:

   ```bash
   nix --extra-experimental-features 'nix-command flakes' flake update --flake path:.
   ```

   If the PC goes off meanwhile, and Nix then says `Could not parse`,
   [take `flake.lock` back](../README.md#when-something-goes-wrong).

   ```bash
   nix --extra-experimental-features 'nix-command flakes' build --out-link ~/monados-iso 'path:.#iso'
   ```

   It holds your people, and of your machines only what each one chose of sound, Bluetooth, desktop, keyboard,
   Wi-Fi and time zone, and whether it has a battery. To install again a machine of the folder, or to repair a server, build
   `iso-<name of the host>` in place of `iso`: it holds the files of that one too.
2. Write it on a USB stick larger than the ISO, which is erased:
   `sudo dd if=$HOME/monados-iso/iso/<file>.iso of=/dev/disk/by-id/usb-<name> bs=4M conv=nocreat,fsync`.
   When the PC to install is the one with your folder, first [copy the folder](#copy-your-folder-to-a-stick) to
   another stick: this one lacks your other machines and your secrets, and the installation erases them. Once
   monadOS starts, step 3 of [Start Again on a New PC](#start-again-on-a-new-pc) brings them back.
   Keep the stick: the repairs below start from it. For them, turn Secure Boot off in the firmware,
   with its keys untouched, and on again once you are done: with it on, the firmware refuses the stick.
3. To have Secure Boot on, before you start from the stick:
   - if Windows is on the PC, keep its BitLocker recovery key at hand: Windows may
     ask for it once a key of the firmware changes;
   - in the settings of the firmware, delete the Platform Key (PK) alone, or choose
     "Setup Mode". Never clear all the keys: Windows and the cards need them.

   Otherwise turn Secure Boot off there: with it on, the firmware refuses the stick.

   A PC with no UEFI in those settings starts by BIOS, and has no Secure Boot: leave this step out. It can
   only be a server, as a workstation starts by UEFI alone.
4. Start the machine from the stick, and run `installer install <name of the host>`.
   It adds the keys of the machine to those of the firmware. When the firmware takes
   none, it says so before it erases a disk, and asks whether to leave Secure Boot off.
   If it is cut short, start without the stick. If the new monadOS starts, it is whole: for
   Secure Boot, run `installer enroll <name of the host>` from the stick. If the system from
   before starts, its disks were not erased yet; if nothing starts, what they held is lost. In
   both cases start from the stick again and run the same command: it begins from the first
   question.
5. Restart, and run `sudo sbctl status`: it says whether Secure Boot is on. If it is not,
   turn it on in the settings of the firmware.
6. On a server, move the stick of the key to the end of a USB cable, fixed where it stays behind when
   someone takes the server: whoever has both reads every file. Then restart once near its screen: it
   asks nothing.

A workstation keeps your folder in `/persist/monad`, and is made from it: `nh os switch` takes what you
changed there, `nh os switch --update` the newest release too. The folder keeps its history: a change for
this PC enters it once `nh os switch` keeps it, one for another machine after a minute. Open a terminal in
`/persist/monad`: `git log --oneline` lists the changes, each after its `<change>`, and the machine that made each is
in `git log`. To go back, type `git restore --source=<change> .` there, then `nh os switch`.

Two workstations keep that folder alike by themselves, on the same network or by one cable between them, once
the older lets the newer in. Build the ISO of the newer on the older, in `/persist/monad`, and install it. Put both on the
same network, and two minutes after the first start of the newer type on the older:

```bash
sudo monad-folder let-in
```

It shows the name of the newer and `SHA256:` with 43 characters. A new terminal of the newer shows them too: type `yes`
only if they are the same. If the command ends with `nh os switch`, type that on the older:

```bash
nh os switch
```

From then on a change goes to the other within two minutes: one for the PC where you write it once its `nh os switch`
is done.

With a server in the folder, at home or in the cloud, the two need not be on together. Each leaves its folder on the
server, sealed so that nobody there reads it, and takes that of the other, soon after its start. You type nothing for
it. A server lets in only the workstations that it knew at its last update: once a new one is in, do
[Update a Server](../README.md#update-a-server) for each.

A person lives once in `people/<name>/`, for all their machines, and `<name>` is their login
name. For their next machine build a new ISO: it offers what their other machines chose, as the
sound, the keyboard and the time zone, to take at once; an older one asks who they are again. To
change the name before the first install, rename `people/<old>` in your folder, and
write the new one as `user` in each of their `hosts/<host>/host.nix`. An
installed machine refuses to switch to a new name, with which nobody could log in: put the
old one back in both places. A version that `nh os boot` made still gets into the boot menu:
if it starts, restart into an older one. Only a new install takes the new name.

To bring a change into `stable`, first merge it into `main`, and wait, an hour or two, until CI and monadOS
are green there, in the tab "Actions". In `andreaaazo/monad` only the workflow monadOS Release moves `stable`:
by itself each week, or when you start it in that tab.

The machines of a fork update from its own `stable`, which it may lack and which nothing there moves. Turn on
its workflows once, in the same tab; then run `git push origin main:stable`. With no PC, on the site of GitHub
delete its branch `stable`, and make it again from `main`.

## Copy Your Folder to a Stick

The day the PC is lost, this copy gives the next one all your machines and people: with it alone you install a machine
again, or mend a server in the cloud. Make the first by hand. From then on a PC with monadOS makes it again by itself each
time you plug the stick in, if the stick has FAT or exFAT: do it after each machine that you install or mend, and after each
key that you change. Each command on your machines says when `hosts/`, `people/` or `flake.nix` changed after the last copy.

Take a USB stick that you keep away from the PC, as the one of your second key. In your folder, with where the stick is
mounted in place of `<stick>`, as `/run/media/you/KEYS`, in quotes if it has a space:

```bash
nix --extra-experimental-features 'nix-command flakes' run path:.#copy -- <stick>
```

The first time it gives the stick a key of its own, and asks for the passphrase that guards it: twice, then once more to
open it. Take the one of your second key, or write a new one on paper: whoever has the stick and guesses it reads what
your machines are made of, and nobody can recover it. Later copies ask nothing. If it finds a private key in the folder it
stops: move that out, since every user of the PC could read it. It ends with the name of the copy, which starts with
`machines-` and the day, and says what to do with each other copy that it finds, and with an edit that waits.

When you plug the stick in, wait until a new terminal says to take it out.

## Install a Server

These steps take the place of the ones above, and call them by number. Read them to the end before
you start. **No way back** marks what nobody can undo.

### Before the Day

1. Know what you accept, and stop here if one is too much:
   - the disks that you give to the server, and the stick that stays with it, are erased whole. From then
     on only that stick and a passphrase on your paper open the disks: lose both, and every file is gone;
   - whoever takes the server together with the stick of its key reads every file;
   - with two disks or more, one that dies loses nothing. A file deleted by mistake, a fire or a theft
     is lost, until you keep a copy elsewhere;
   - it never calls you: you read that a disk died when you enter. It updates only when you do it, and
     after some faults it stays off until you go there;
   - it is slower than a plain NixOS, and two equal disks hold what one does. For what, it is under
     `monad.host.role.server` in [`docs/options.md`](../docs/options.md); how much, in the pages on its
     [disks](../docs/benchmarks/disks-server.md), its [network](../docs/benchmarks/network.md) and its
     [rest](../docs/benchmarks/server.md): each shows one run, not the worst.
2. Copy elsewhere every file of the disks that you give to the server. Unplug those disks, and open
   some files from the copy.
3. Put together:
   - the server: a PC with an Intel or AMD processor that starts by UEFI or BIOS, with 2 threads, 4 GB of
     memory, a network card with its cable, and two disks or more, of 40 GB at least;
   - for a PC with no UEFI, two of those disks that are SATA, and not "4Kn": BIOS starts from no NVMe, eMMC
     or SD card. With one alone, once it dies the server does not start again in that PC;
   - a screen and a keyboard for the day, and a USB cable that carries a stick away from the server;
   - two USB sticks, both erased: one for the ISO, one that stays with the server for good;
   - paper, a pen, and your phone for a photo.
4. On your PC make two SSH keys, for your servers alone, each with a passphrase. If a command asks
   whether to overwrite a file, answer `n`, and give another name:

   ```bash
   ssh-keygen -t ed25519 -f ~/.ssh/server
   ```

   ```bash
   ssh-keygen -t ed25519 -f ~/.ssh/server-second
   ```

   Each shows the number of its key, `SHA256:` and 43 characters: write both on the paper.
5. In your folder, which the first two commands of "Install" make, write the first two words of `server.pub`
   and of `server-second.pub` in `people/<you>/person.nix`, with `<you>` in small letters, digits, `-` and
   `_`, a letter first. When the file is new, put a `{` before these lines, and a `}` after:

   ```nix
   sshKeys = {
     first = "ssh-ed25519 AAAA...";
     second = "ssh-ed25519 AAAA...";
   };
   ```

   They let nobody in: the files without `.pub` do, and never leave your hands.
6. Do steps 1 and 2 of "Install". An ISO built before step 5 finds nobody who can enter, and
   stops. The stick is ready when `dd` says how many bytes it wrote, and no error.
7. With the server unplugged, take out of it every disk that will not be its own, above all one that
   ever held monadOS: it could start in place of the server. Before you add one later, erase it on
   another machine.
8. In the settings of its firmware choose the start by UEFI, when it is there, the start by itself when the
   power comes back, and the right date and time. Then do step 3 of "Install". It is well when you pull the
   power cord, plug it in again, and the server turns on by itself.
9. In the settings of your router, no port leads to the server.

### The Day

1. Connect the network cable, the screen, the keyboard, the disks of the server and both sticks. Start
   from the stick of the ISO, and run `installer prepare <name of the host>`. You choose the name, in
   small letters, digits and hyphens. It touches no disk, and says at once what the server lacks:
   - it shows the numbers of your two keys: they are those of the paper;
   - it says how the disks work together: another way, later, means to install again.

   It ends with `<name of the host> is ready`. Until step 4 you can turn the server off, and begin
   again another day.
2. Run `installer install <name of the host>`. It asks for the stick that stays, for the keyboard you
   type on, and twice for a password, which `sudo` and the screen of the server will want. Then it shows
   the recovery passphrase, eight groups of eight letters: write it on the paper, and type back the two
   groups that it asks. **No way back**: it is never shown again, and once the stick breaks nothing else
   opens the disks. If you begin again, it shows another: the good one is of the run where you type `erase`.
   Keep the paper away from the server.
3. Read the last screen line by line, by the serial number of each disk. In doubt press Enter: it
   stops, and nothing has changed.
   - Under `ERASED, with every file on it` is every disk of the server, and none that you did not copy.
   - Under `BECOMES THE KEY, erased too` is the stick that stays.
   - Under `NOT TOUCHED` is the rest.
4. Type `erase`, you and nobody else. **No way back**: what those disks and that stick held is gone.
5. Leave the server on until the screen says `Done`: it takes from minutes to hours, as the last screen
   said, and a line says how far it is. If it is cut short, do what step 4 of "Install" says; the stick
   to take out there is the one of the ISO. If it ends with other words, they say what to do.

   By BIOS, before you start it without that stick, put its disks before any USB stick in the start order of
   the PC. If nothing starts, first run `installer repair <name of the host>` from the stick of the ISO, which
   erases nothing: only if that fails begin again.
6. Take a photo of that screen, and read on the photo the identity, `SHA256:` and 43 characters. Take
   out the stick of the ISO, leave the other one, and run `reboot`. It is well when the server starts by
   itself, and its screen shows an address and the same identity.

   By BIOS, open the settings of the PC as it starts again. In the start order put before any USB stick the
   disks that the photo names, in its order: a PC that tries the stick of the key first starts nothing.

### After, before Any File of Yours

1. In the settings of your router, keep the address of the server for its MAC: its screen shows both.
   On your PC write them in `~/.ssh/config`, which tells `ssh` and `nh` the key:

   ```text
   Host <address>
     IdentityFile ~/.ssh/server
   ```

2. Enter from the PC. Answer `yes` only if it shows the identity of the photo:

   ```bash
   ssh <you>@<address>
   ```

   The first lines say `disks: whole`. If they say `not whole`, do what they say, or wait while a disk
   is copied, for hours at most, and enter again: go on only then.
3. Leave, and enter with the second key alone:

   ```bash
   ssh -F none -o IdentitiesOnly=yes -i ~/.ssh/server-second <you>@<address>
   ```

   Then move `server-second` and `server-second.pub` to a USB stick that you keep away from the PC: with
   it you still enter the day the PC is lost.
4. On the server, type these one at a time:

   | Type                 | It is well when you read                                                                |
   | -------------------- | --------------------------------------------------------------------------------------- |
   | `systemctl --failed` | `0 loaded units listed.`                                                                |
   | `chronyc tracking`   | `Leap status     : Normal`. If not, after some minutes too, your network blocks the time |
   | `sudo sbctl status`  | `Secure Boot:` and `Enabled`. If not, see step 5 of "Install". By BIOS, leave it out    |

5. Read how fast the disks are. First type `lsblk --output PARTLABEL,ROTA | grep system-`: `0` is an SSD,
   `1` a hard disk. When `system-0` has a `1`, put in its place below one with a `0`; with none, go to
   step 6. The reading takes two minutes and the network, and writes nothing:

   ```bash
   for disk in /dev/disk/by-partlabel/system-0 /dev/md/system; do
     sudo nix run nixpkgs#fio -- --readonly --filename=$disk --rw=randread --direct=1 \
       --ioengine=io_uring --size=1G --time_based --runtime=20 --name=4k --bs=4k \
       --iodepth=1 --name=128k --stonewall --bs=128k --iodepth=2 | grep READ
   done
   ```

   It prints four lines, `READ: bw=`: two of one disk as it is, then two of the disks as the server uses
   them. It is well when the third is at least 45% of the first, and the fourth 60% of the second. If
   not, put no file on the server until you know why: to write the disks in another way means to install
   again, which costs nothing only today.
6. Read how the processor rests and works, with nothing else running. It takes a minute:

   ```bash
   (
     look() {
       echo "$1"
       sudo awk '
         function read(file, value) { getline value <file; close(file); return value }
         BEGIN {
           for (i = 1; i < ARGC; i++) before[i] = read(ARGV[i])
           system("sleep 20")
           for (i = 1; i < ARGC; i++) {
             grown = read(ARGV[i]) - before[i]
             sub(/[^\/]*$/, "name", ARGV[i])
             name = read(ARGV[i])
             if (name ~ /^package/) watts += grown / 20e6
             if (ARGV[i] ~ /cpuidle/) {
               if (rest[name] == "") names[++states] = name
               rest[name] += grown
             }
           }
           while ((getline <"/proc/cpuinfo") > 0) if (/^cpu MHz/) { speed += $NF; threads++ }
           for (i = 1; i <= states; i++) printf "  %s %.0f%%\n", names[i], rest[names[i]] / threads / 20e4
           printf "  %.0f MHz\n", speed / threads
           if (watts) printf "  %.0f W\n", watts
         }
       ' /sys/devices/system/cpu/cpu[0-9]*/cpuidle/state*/time \
         /sys/class/powercap/intel-rapl:[0-9]/energy_uj
     }
     look 'At rest:'
     for ((i = $(nproc); i > 0; i--)); do timeout 25 sha256sum /dev/zero & done
     look 'Under load:'
   )
   ```

   It prints, at rest and then under load, the part of the time in each state of rest, from the lightest
   to the deepest, the speed and the watts. It is well when, at rest, the last state is deeper than `C1` and
   `C1E` and has 90% or more, and under load the speed is at least the base one that the maker gives. With no
   deeper state, look for "C-states" in the settings of the firmware. Otherwise keep the lines and go on:
   nothing has to be installed again. A processor with no line of watts does not count them; when they are
   below zero, read again.
7. Do step 6 of "Install": the stick goes to the end of its cable.
8. Pull the power cord, and plug it in again. It is well when, some minutes later, you enter, and the
   first lines say `disks: whole`.
9. With two disks or more, try the loss of one: a single disk, once, and never with your files there.
   From then on a power cut may part the two: the server then copies one again by itself, or the first lines say
   how to choose the one to keep. Turn the server off with `sudo systemctl poweroff`, take the disk out, and
   turn it on: you enter, and the first lines say `not whole` and which disk is missing. Turn it off again, put
   the same disk back, turn it on, and wait for `disks: whole`. By BIOS, leave a SATA disk in, and each time look
   at the start order first: the stick of the key may have come before the disks.
10. Bring the files of the server into your folder, as the numbered steps of the photo say: every update is
    made from them. Then [copy the folder](#copy-your-folder-to-a-stick) to the stick of the second key.
11. Make one update, by [Update a Server](../README.md#update-a-server). It is over when you enter, and
    no line ends with `type:`. The server is ready for your files.

### From Then On

- Until a copy of your files is elsewhere, and gave you one back, keep nothing on the server that is
  nowhere else.
- Once a week, and after each power cut, enter and read the first lines: nothing else tells you that a
  disk died or is nearly full, that a service failed, or that the clock is wrong. It is well when they
  say `disks: whole` and `services, clock, space: no fault`.
- When they name the clock, leave the server on for an hour, with its network: it finds the time by itself. If
  they still do, and the time they show is wrong, type `sudo date --set 'YYYY-MM-DD HH:MM'` with the time of now
  in it. Then, in any case, `sudo systemctl restart chronyd`, and enter again after a minute: if they still name
  it, your network blocks the time.
- Once a month do step 4 of "After" again.
- When BIOS starts the server, put a new disk in while it runs. If you cannot, first put another disk of
  the server first in the start order: an empty one there stops the start.
- If it hangs, and neither the network nor its keyboard wakes it, turn it off and on by its button, and
  write down the day: one hang is the reason to give it a timer that restarts it.

## Install a Server in the Cloud

Read these steps to the end before you start. **No way back** marks what nobody can undo. Know what
you accept, and stop here if one is too much:

- After each restart, also one that the provider makes, the server answers nobody until you type the
  64 letters of its passphrase on its console, on the page of the provider.
- The provider, and whoever enters your account there, can read the memory of a server that is on, and
  change what it starts.
- Whoever learns the passphrase opens every copy ever made of the disk. A new passphrase does not
  help the old copies.
- The server has one disk. If the provider loses it, or you lose the passphrase, every file on it is
  gone: keep nothing there that is nowhere else.
- The provider takes its price until you delete the server.
- The disk stays divided as the installation does it, to start by BIOS and by UEFI: another way means to
  install again. Made larger, it never gets smaller again.
- It never calls you: that something failed, or that it waits for its passphrase, you see only when you
  enter, or cannot.
- Everyone on the Internet reaches its port 22. Only your keys enter, but many attackers at once can leave
  you the console alone.
- You update it, the day a release comes. An update that goes back takes back the programs, not your data.
- Nobody has tried a real provider yet: only virtual machines made like theirs.

You need no ISO, but a PC with an Intel or AMD processor, Linux and [Nix](https://nixos.org/download), your
SSH key on it, and a USB stick that you keep away from it. The server is a virtual one of any provider,
on x86_64, with 40 GB of disk, a start by UEFI or BIOS, one network card, and its addresses by DHCP or
static. Take 4 GB of memory: 2 GB are the least, and nobody has tried the update to a whole new NixOS on
them. The page of the provider must have a console and a rescue system: a cut installation, a lost key and
a start that fails are mended from there. A server with a second card that leads to the Internet is
refused. In each command, put your own words in place of these:

| Word        | What it is                                                                                            |
| ----------- | ----------------------------------------------------------------------------------------------------- |
| `<person>`  | your name on the server: a folder of `people/`, in small letters, digits, `-` and `_`, a letter first |
| `<host>`    | the name of the server. A new one gets its folder in `hosts/` by itself                               |
| `<address>` | the IP address of the server, on the page of the provider                                             |

1. Ask a second factor for your account at the provider, as an app that shows codes. Find where its page
   lists who entered the account, and what they did.
2. Make the folder of your machines, one for all of them. It stays on your PC, and goes into no public
   repository: it names your keys, and what each machine is made of. Keep no private key in it: every
   user of the PC can read what Nix takes from there. If you have it already, enter it, and go on from
   the file below:

   ```bash
   mkdir ~/machines && cd ~/machines
   ```

   ```bash
   nix --extra-experimental-features 'nix-command flakes' flake init --template 'github:andreaaazo/monad/stable?dir=monados'
   ```

   In it, make the file `people/<person>/person.nix`, with the public half of your SSH key:

   ```nix
   { sshKeys.laptop = "ssh-ed25519 AAAA..."; }
   ```

   If the file is there already, add only that key to it. Write a second one too, as
   `sshKeys.second`, made as step 4 of [Before the Day](#before-the-day) says: with it you still enter the
   day the PC is lost. It stays on the PC until you have [tried it](#try-it-before-any-file-of-yours).
3. Create the server only now, with your SSH key alone and no password, and open its console. Until
   step 5 ends, whoever has another key or a password of its Linux can change what starts there. If you
   doubt a server, delete it and create another: never mend it.
4. On the PC, open a terminal in the folder of your machines. Take the newest release of monadOS, which
   your other machines get at their next update:

   ```bash
   nix --extra-experimental-features 'nix-command flakes' flake update --flake path:.
   ```

   If the PC goes off meanwhile, and Nix then says `Could not parse`,
   [take `flake.lock` back](../README.md#when-something-goes-wrong).

   Then get the command. It holds until you close the terminal:

   ```bash
   nix --extra-experimental-features 'nix-command flakes' shell path:.#cloud
   ```

   When your key has a passphrase, or a name of its own as `~/.ssh/server`, run `ssh-add <its file>`
   too: the command finds no other. If it finds no agent, type `eval "$(ssh-agent)"` before it.

5. Start a small monadOS in the memory of the server. No disk is touched. It first asks for the
   identity that the console of the server shows: a line with `SHA256:` and `(ED25519)`, printed at its
   first start. When it is gone, start the rescue system on the page of the provider, and log in on its
   console by the password that the page or the console shows, or, where the console shows a menu, choose
   its shell. There run `ssh-keygen -l -f /etc/ssh/ssh_host_ed25519_key.pub`, which prints the line: the
   command below then works on the rescue system.

   Next it says whether the server is enough. After `static` and `gateway` it shows the addresses that the
   server will keep, or `none` with DHCP; after `leaves`, what the network gives and the server will not
   use; after `asks`, what it will still take from DHCP or the routers. Compare them with the page of the
   provider, and stop by Ctrl+C if they differ, or if DHCP gives there an address that `asks` does not
   name: the server would never renew it. Then, or if the Linux of the provider does not let it start,
   start the rescue system on the page of the provider, and type it again:

   ```bash
   cloud reach <person> <address>
   ```

6. Install. It asks what is missing, and builds the system on the PC. Then it shows the passphrase:
   write it on paper, and use it for nothing else. **No way back**: it is never shown again, and
   nothing else opens the disk. Read the last screen, then type the name of the server, you and nobody
   else. **No way back**: what the disk under `ERASED` held is gone, and the disk stays divided to start
   by BIOS and by UEFI. A long step says each minute that it goes on; Ctrl+C stops it, and says what the
   disk holds:

   ```bash
   cloud install <host> <address>
   ```

7. The server restarts, and shows a menu: leave it. When its console asks for the passphrase and
   writes nothing more, type the 64 letters, with no space. Nobody sees them, and a wrong one asks
   again. Letters typed at the menu open a line `grub>`: press Escape, then Enter. If the console
   shows the rescue system, turn that off on the page first, and restart.
8. If your key has a name of its own, write it in `~/.ssh/config`, which tells it to `ssh` and to each
   update: what `ssh-add` did ends with your session:

   ```text
   Host <address>
     IdentityFile ~/.ssh/server
   ```

   Then enter the server. Answer `yes` only if you see the identity that step 6 gave, which the console of
   the server shows too. If `ssh` warns that the identification has changed, run
   `ssh-keygen -R <address>` first:

   ```bash
   ssh <person>@<address>
   ```

9. Leave the server, and [copy your folder](#copy-your-folder-to-a-stick) to a USB stick that you keep away
   from the PC: every update is made from the folder, and with the PC lost nothing else mends this server.
10. If you like, and the provider has a firewall on its page, let port 22 in only from the networks you
    use, and let out all that the server starts, which its updates need. A scan of the Internet then
    finds nothing. From another network, or once your own gets a new address, `ssh` does not enter until
    you add that address on the page of the provider. Do it before an update: without your yes, the
    server goes back to the version before.

If the installation stops, it says what the disk holds, and what to type. If the PC goes off, it cannot
say so: restart the server from the page of the provider. When its console asks for a passphrase, the
server is installed: the last one shown before you typed its name opens it, and you go on from step 7.
Otherwise start the rescue system there, and begin again from step 4.

### Try It, before Any File of Yours

1. Enter from the PC with the second key alone:

   ```bash
   ssh -F none -o IdentitiesOnly=yes -i ~/.ssh/server-second <person>@<address>
   ```

   It is well when the first lines say `services, clock, space: no fault`, some minutes after the start. If
   one names a fault, do what it says before you go on. Then leave, and move `server-second` and
   `server-second.pub` to that same stick.
2. Try the way back once, while there is nothing to lose. On the page of the provider start the rescue
   system with your first key, open its console, and do step 5 again, in a new terminal after step 4: it is
   well when it ends with a command that enters the small monadOS. Then turn the rescue system off on that
   page, restart the server, type the 64 letters, and enter.
3. Make one update, by [Update a Server](../README.md#update-a-server). It is over when you enter, and no
   line ends with `type:`. The server is ready for your files.

### From Then On in the Cloud

- Once a week enter, and read the first lines: nothing else tells you that a service failed, that the disk
  is nearly full or that the clock is wrong. When they name the clock, do what
  [From Then On](#from-then-on) says of it.
- When it does not answer, open its console. If it asks for the passphrase after a restart that is not
  yours, type nothing, and first read [this](#a-server-in-the-cloud-restarted-and-not-by-you).
- The day a release comes, do [Update a Server](../README.md#update-a-server): here a hole is open to the
  whole Internet, not only to the devices of your home.
- When it hangs, restart it from the page of the provider, and write down the day.

## Give a Server in the Cloud a Larger Disk

1. Enter the server. `lsblk` names its disk, as `sda` or `vda`. Its table of partitions is written
   twice. A restart cut while the disk grew the last time can have left one of the two broken, and the
   server would then find nothing on a larger disk. Write both again, with nothing changed in them:

   ```bash
   sudo sfdisk --no-reread --relocate gpt-bak-std /dev/<disk>
   ```

   It ends by saying that the kernel still uses the old table: go on.

2. Turn the server off with `sudo systemctl poweroff`. On the page of the provider take a copy of the
   disk, as a snapshot. Then make the disk larger. **No way back**: it never gets smaller again.
3. Start the server there, and type its passphrase. It uses all the space at once:
   `df --human-readable /` shows the new size.
4. Delete the copy: whoever learns the passphrase opens it.

## A Machine with Secure Boot On Does Not Start

Turn Secure Boot off in the settings of the firmware, with no change to its keys. If
monadOS then starts, the firmware may lack the keys of the machine: see below. Otherwise
unplug any other disk with monadOS, start from the stick, which types as a US keyboard
(`loadkeys it`, for example, changes it), and open the disk:
`cryptsetup open /dev/disk/by-partlabel/disk-main-system system`, then
`mount --mkdir --options subvol=@persist /dev/mapper/system /mnt`. Then turn Secure Boot
on again.

## The PC Does Not Find Its Disk

monadOS opens each disk by the name in `host.nix`. A disk moved into a USB case, or out of
one, changes its name, and the screen says which one is missing. Connect it the same way as
before, and restart. If you cannot, give monadOS the new name, the one of
`ls /dev/disk/by-id` with the model and the serial number:

- of the data disk: on monadOS, write it as `device` in
  `/persist/monad/hosts/<name of the host>/host.nix`, run `nh os boot`, and restart. If the name is
  right, the disk is damaged: `journalctl --boot --priority err` says how;
- of the main disk: turn Secure Boot off in the settings of the firmware, with no change to
  its keys, plug in a network cable, start from the stick, which types as a US keyboard
  (`loadkeys it`, for example, changes it), and run what follows, which erases nothing.

```bash
disk=/dev/disk/by-id/<new name of the disk>
cryptsetup open $disk-part2 system
mount --mkdir --options subvol=@root /dev/mapper/system /mnt
mount --mkdir --options subvol=@nix /dev/mapper/system /mnt/nix
mount --mkdir --options subvol=@persist /dev/mapper/system /mnt/persist
mount --mkdir --options subvol=@monad /dev/mapper/system /mnt/persist/monad
mount --mkdir $disk-part1 /mnt/boot
nano /mnt/persist/monad/hosts/<name of the host>/host.nix
nixos-install --no-root-password --no-channel-copy \
  --option substituters https://cache.nixos.org \
  --flake 'path:/mnt/persist/monad#<name of the host>'
```

Once monadOS starts, turn Secure Boot on again. The next update takes the name from there.

## The Firmware Lacks the Keys of the Machine

The installer could not add them, or an update of the firmware put its own back. Do step 3
of "Install" again, start from the stick, run `installer enroll <name of the host>`, which
asks for the passphrase of the disk, on a server the recovery one, and erases nothing, and restart.

## Update a Server without Your PC

For the day the PC is lost or broken, and no other has your folder: the server works out the new version by itself, from
the files that it is made of, which it keeps in `/etc/monad`. If the new version fails, it goes back alone to the one
before. With the copy of your folder and a PC with Linux at hand, do
[Start Again on a New PC](#start-again-on-a-new-pc) in place of these steps.

If another PC of yours with monadOS has the folder, do step 1, then type there `sudo monad-folder put-out <lost PC>`, and do
what it says: it takes the lost PC out of the folder, of your secrets and of each server. You need nothing else of this.

You need your second key, and a computer with Linux or macOS that you trust: who holds it can read what
you type, the password of the server too. With no key left, see below, for a server
[at home](#give-a-server-a-new-ssh-key-or-mend-one-that-does-not-start) or
[in the cloud](#give-a-server-in-the-cloud-a-new-ssh-key-or-mend-one-that-does-not-start). The words in `<>` are those of
[Update a Server](../README.md#update-a-server).

1. If someone may have the PC, and the repository in `flake.nix` is yours, first close the sessions, the keys and the
   tokens of that PC in your settings of GitHub: with them they can change what your servers install.
2. Copy the second key to the computer, and enter. Answer `yes` only if the screen of the server shows the
   same identity:

   ```bash
   install -m 600 <file of the second key> ~/server-second
   ```

   ```bash
   ssh -F none -o IdentitiesOnly=yes -i ~/server-second <person>@<address>
   ```

3. On the server, make a folder of the files that it is made of. To begin again, also after a power cut, start from
   here:

   ```bash
   cp --recursive --no-preserve=mode --no-target-directory /etc/monad ~/monad
   ```

   ```bash
   cd ~/monad
   ```

4. If someone may have the PC, take its key out. The first command shows the name of each key, to write in place of
   `<lost>` in the second:

   ```bash
   cat people/<person>/person.nix
   ```

   ```bash
   sed --in-place '/ <lost> = /d' people/<person>/person.nix
   ```

   Type the first again: the lost key is gone, and the second one is still there. Until step 9 ends, the lost key may
   still enter.
5. Try the newest version. The server fetches what it needs to work it out, for some minutes; you see what changes, and
   type your password. Near the end it says that `nh os switch` comes next:

   ```bash
   nh os test --update path:.
   ```

6. Within ten minutes leave, enter again, and say yes: the server takes it only from who entered after the
   test. It ends with the command that restarts it:

   ```bash
   exit
   ```

   ```bash
   ssh -F none -o IdentitiesOnly=yes -i ~/server-second <person>@<address>
   ```

   ```bash
   cd ~/monad
   ```

   ```bash
   nh os switch path:.
   ```

7. Restart it. First look at the start of the line: it names the server, or the command restarts the
   computer:

   ```bash
   sudo systemctl reboot
   ```

8. Within ten minutes of its return enter again, and type the command of the greeting. It answers that the
   version is written for good:

   ```bash
   ssh -F none -o IdentitiesOnly=yes -i ~/server-second <person>@<address>
   ```

   ```bash
   sudo monad-boot confirm <version>
   ```

9. If someone may have the PC, take away the version before: it still lets the lost key in, and starts again
   when someone chooses it, or when this one fails. **No way back**: until the next update the server has
   nothing to go back to, so first see that all of it works:

   ```bash
   sudo monad-boot retire
   ```

   ```bash
   sudo nix-env --profile /nix/var/nix/profiles/system --delete-generations old
   ```

10. Leave, and take the key off the computer. The folder `~/monad` went with the restart: `/etc/monad` holds the files of
    the new version:

    ```bash
    exit
    ```

    ```bash
    rm ~/server-second
    ```

If something else happens, the table of [Update a Server](../README.md#when-something-goes-wrong) says what
it means: where it sends you to step 5 on the PC, type step 6 of here, and where it takes `flake.lock` back, step 3. Once
you have your next PC, go on below.

## Start Again on a New PC

For the day the PC with your folder is lost. The new one is a PC with an Intel or AMD processor, Linux and
[Nix](https://nixos.org/download), and you need the stick with the [copy](#copy-your-folder-to-a-stick) of the folder
and the second key. The words in `<>` are those of [Update a Server](../README.md#update-a-server), and `<stick>` is where
the stick is mounted.

If another PC of yours with monadOS has the folder, do step 1 alone. Then type there `sudo monad-folder put-out <lost PC>`,
install the new one, and [let it in](#install) by `sudo monad-folder let-in`.

1. If someone may have the PC, and the repository in `flake.nix` is yours, first close the sessions, the keys and the
   tokens of that PC in your settings of GitHub: with them they can change what your servers install. Until step 7 ends
   on a server, the lost key may still enter it.
2. Make the folder. On a PC with monadOS it is there: enter `/persist/monad` in place of this:

   ```bash
   mkdir ~/machines && cd ~/machines
   ```

3. If you have a server, the newest folder may be there, sealed for the stick too. Lend the second key to this PC first.
   If the second command finds no agent, type `eval "$(ssh-agent)"` before it. Without this key the copy of the stick is
   taken all the same:

   ```bash
   install -m 600 <stick>/server-second ~/server-second
   ```

   ```bash
   ssh-add ~/server-second
   ```

   Then take your folder back, by the passphrase of the stick. What the new folder already holds stays as it is:

   ```bash
   nix --extra-experimental-features 'nix-command flakes' run 'github:andreaaazo/monad/stable?dir=monados#restore' -- <stick>
   ```

   It takes the newest copy of the stick that a device of yours signed, and says which device changed it last, and on
   which day: keep that day for step 5. If a server has a newer folder, it asks whether someone else may have had a PC of
   yours since a day that it names. If one was stolen, or you do not know, press Enter: what changed since then is not taken, and no
   change of a stranger comes back. Only after a `no` it takes the one of the server; if it then gives a command for
   `flake.lock`, type it before anything else. If the copy lacks a change that your machines kept before the stick was
   last in, someone took the newer one away. When two copies changed apart it names both: type it again with the one that
   you want in place of `<stick>`, or, for one of a server, with the device that changed it after `<stick>`. Do this once,
   before you change anything here: over a folder in use it brings back each machine and device that you took out.

   A stick last copied on a PC without monadOS says nothing of who made its copies. The command then stops, and you open the
   newest one as it is, where `<date>` is all that follows `machines-` in its name: of those of one day, the newest has the
   day alone. After a wrong passphrase `tar` says `This does not look like a tar archive`, and nothing is written: type it
   again:

   ```bash
   nix --extra-experimental-features 'nix-command flakes' run nixpkgs#age -- --decrypt --identity <stick>/machines.key.age <stick>/machines-<date>.age | tar --extract --skip-old-files --exclude='.monad-folder-*'
   ```

   On a PC with monadOS, take the lost PC out, with its name in place of `<PC>`. If this one has the same name, skip it:

   ```bash
   rm --force 'devices/<PC>.json'
   ```

   Then say that what came back is yours. Until then nothing leaves this folder, and no new copy holds it:

   ```bash
   git add --force --all . && git commit --message 'my folder is back'
   ```

4. Make an SSH key of this PC. The servers know the second key alone until they get this one. If it asks whether to
   overwrite a file, answer `n`: the key that is there serves:

   ```bash
   ssh-keygen -t ed25519
   ```

5. The copy may be older than a server, and still let in a key that you took out since. So do this for each server that
   answers, but never for one that someone got into, and last for the one that you updated last. See the day of its last
   version. Answer `yes` only if its screen, or its console, shows the same identity:

   ```bash
   ssh <person>@<address> stat --format=%y /nix/var/nix/profiles/system
   ```

   If it is not before the day of the copy, which step 3 said, or the name of the copy if you used `age`, bring the files of
   the server over those of the copy. Each one that they replace stays beside, with `.~1~` at the end of its name, then
   `.~2~`: the lowest is the one of the copy. If the copy is newer, go on without this: its changes reach the server with
   the next update.

   ```bash
   ssh <person>@<address> tar --create --mode=u+w --directory=/etc/monad flake.lock hosts people | tar --extract --backup=numbered --exclude=person.nix flake.lock hosts people
   ```

   A server that updated itself without the PC has a new day and its old files: when you see in a `.~1~` a change that it
   never got, put it back. Then delete them all.

   Read which keys enter the server:

   ```bash
   ssh <person>@<address> cat /etc/monad/people/<person>/person.nix
   ```

   In your own `people/<person>/person.nix` write under `sshKeys` the one of this PC, the first two words of
   `~/.ssh/id_ed25519.pub`, and of the others only those that you still have: one that is in the copy alone, or on the
   server alone, may be one that you took out. Leave the rest of the file as it is, since the server knows only its keys.

   Then enter the server, and write in `hosts/<host>/key.pub` the line that this prints. A server that was never
   updated does not carry it:

   ```bash
   sudo nix shell nixpkgs#age --command age-keygen -y /persist/keys/age.txt
   ```

6. If someone may have the PC, and it ran monadOS, it still reads your secrets. On a PC with monadOS type
   `sudo monad-folder put-out <lost PC>`, and do what it says. On another PC do by hand steps 1 and 2 of "If it was
   stolen", in [A Server Is Stolen](#a-server-is-stolen-or-someone-got-into-it), with the name of the PC in place of the
   one of the server. For the key of your secrets take its other copy, the one that was not on the PC.
7. Do [Update a Server](../README.md#update-a-server) for each. If someone may have the PC, then take away the version
   before, by the two commands that follow **No way back** in [the section above](#update-a-server-without-your-pc). For a
   server that no key of yours enters, see below.
8. Take the second key off this PC, and [copy the folder](#copy-your-folder-to-a-stick) to the stick again. It asks the
   passphrase, since your devices are others now. As long as it speaks of an edit that is not in the copy, do what a new
   terminal says of it, or wait two minutes if it says nothing, and copy again. Only then delete the older copy:

   ```bash
   ssh-add -d ~/server-second; rm ~/server-second
   ```

## If It Was Not Lost

For a PC that went out by mistake, or by the word of someone who had another PC of yours: then put that one out first. Do
the rest on a PC that is still in:

1. In the folder, `/persist/monad`, type the line that each new terminal says. It brings back the PC and its machine.
2. Read `git show <state>:people/<person>/person.nix`, where `<state>` is what follows `--source=` in that line. If your
   `person.nix` lacks the SSH key of the PC, write it there again, under `sshKeys`.
3. If the PC read secrets, seal them for it again: `nix run path:.#secrets -- sync <copy of the key>`.
4. Type `nh os switch`, then do [Update a Server](../README.md#update-a-server) for each: from then on it lets the PC in.

## Give a Server a New SSH Key, or Mend One That Does Not Start

For a lost PC, a lost password or a start that fails. No disk is erased, and the files stay. When another
key still enters, a lost PC wants only [a new start](#start-again-on-a-new-pc).

1. On a PC, in your folder, [taken back from its copy](#start-again-on-a-new-pc) if the PC is lost: in
   `people/<you>/person.nix`, take the lost key out of `sshKeys` and write the new one, made by
   `ssh-keygen -t ed25519`. With no copy, make the folder by the first two commands of "Install", and write that file as
   step 5 of [Before the Day](#before-the-day) says, under your name on the server.
2. Do steps 1 and 2 of "Install", with `iso-<name of the host>` in place of `iso`. When the folder has no such host, as
   with no copy, leave `iso`: the installer takes the files of the host from its disks. The stick of the key stays in its
   place.
3. Connect every disk of the server that still works, turn Secure Boot off as "Install" says for a
   repair, start from the stick of the ISO, and run
   `installer repair <name of the host>`, with the recovery passphrase at hand. Before it writes, it
   lists which keys enter and which no more. A folder taken back from an old copy may still hold a key that you
   had taken out: if one of those that enter is not yours any more, stop, and begin again from step 1. A device of your
   folder is one of `devices/`: if a PC there is not yours any more, stop too, and take it out first, by step 6 of
   [a new start](#start-again-on-a-new-pc).
4. Turn Secure Boot on again, and restart. If the new key has a name of its own, write it in `~/.ssh/config`,
   in place of the lost one. Then [copy your folder](#copy-your-folder-to-a-stick) again.

## Give a Server in the Cloud a New SSH Key, or Mend One That Does Not Start

For a lost PC, a forgotten password, a start that fails, or a static address that the provider changed,
as when you make a server from a copy of its disk. No disk is erased, and the files stay. You
need the passphrase of the disk: without it nobody opens it. When another key still enters, a lost PC
wants only [a new start](#start-again-on-a-new-pc). If someone may have been `root` on the server,
do not mend it, which keeps what they left there: delete it, and install another.

When a start fails, first read [this](#a-server-in-the-cloud-restarted-and-not-by-you), and come back only
if it says that nobody used your account: whoever broke the start waits for the passphrase, which step 4
asks too. Then restart the server on the page of the provider, and choose the older version in the menu
that its console shows. If it shows not even a menu, do
[these steps](#a-server-in-the-cloud-shows-not-even-a-menu) in place of the ones below.

1. On a PC, in the folder of your machines, [taken back from its copy](#start-again-on-a-new-pc) if the PC is lost: in
   `people/<person>/person.nix`, take the lost key out of `sshKeys` and write the new one, made by
   `ssh-keygen -t ed25519`; when that has a name of its own, run `ssh-add <its file>`. With no copy, make the folder and
   that file by step 2 of "Install a Server in the Cloud". If the folder has no `hosts/<host>`, take it from the disk
   after step 2, as the end of this section says.
2. When a key is lost, first take it out on the page of the provider, give the new one, and let port 22 in
   from your network alone, where that page has a firewall. Then, in any case, start the rescue system of the
   server there, and open its console. When you still have the key with which the server was made, and nobody
   else has it, go on to step 3.

   The rescue system may let in the keys with which the server was made, the lost one too, and not the new
   one: whoever has the lost key could change there what step 3 starts, and read the passphrase. So at once
   write the new key there, in place of every other. Answer `yes` only if you see the identity of that
   console, read as step 5 of "Install a Server in the Cloud" says, and type the password that the page or
   the console shows:

   ```bash
   cat <new key>.pub | ssh -o UserKnownHostsFile=/dev/null -o PubkeyAuthentication=no root@<address> 'install -D -m 600 /dev/stdin /root/.ssh/authorized_keys'
   ```

   On that console see who entered. It is well when there is one line, your own of a moment ago. With another
   one, start the rescue system anew, and begin this step again:

   ```bash
   journalctl --boot --grep=Accepted
   ```

   With no firewall, someone who has the key may still have been faster, and have hidden it. If you fear
   that, do not mend the server: delete it, and install another.

3. Do step 4 of "Install a Server in the Cloud", then start the small monadOS in the memory of the
   server. It asks for the identity that the console shows, now that of the rescue system:

   ```bash
   cloud reach <person> <address>
   ```

4. Mend it. It asks for the passphrase of the disk and for a new password, and lists which keys enter
   and which no more. If one of those that enter is not yours any more, as after an old copy of your folder, stop, and
   begin again from step 1. A device of your folder is one of `devices/`: if a PC there is not yours any more, stop too,
   and take it out first, by step 6 of [a new start](#start-again-on-a-new-pc). When the static
   addresses of the server, or what it asks DHCP and the routers for, are not what `cloud reach` found, it asks which to leave. It writes only after you type `repair`:

   ```bash
   cloud mend <host> <address>
   ```

5. Do what its last words say. If the new key has a name of its own, write it in `~/.ssh/config` before you
   enter, in place of the lost one.
6. On the page of the provider, delete every copy of the disk made before step 4: one put back lets
   the lost key in again. If you ever need one, mend the server again after it.

If the rescue system lets no other start in its place, `cloud reach` says so. There, open the disk by
hand, and copy your files out: those of the people are in `/mnt/@home`, those of the services in
`/mnt/@persist` and `/mnt/@fast`. Type the 64 letters with no space:

```bash
cryptsetup open /dev/disk/by-partlabel/monad-part2 system
```

```bash
mount --mkdir -o ro,subvol=/ /dev/mapper/system /mnt
```

The files that the server is made of are on that disk too, for a folder that lacks them or is older. With the disk open,
type this in the rescue system:

```bash
mount --mkdir -o ro,subvol=@nix /dev/mapper/system /old/nix
```

Then this on the PC, in the folder of your machines. Answer `yes` only if it shows the identity of that console. Each file
that it replaces stays beside, with `.~1~` at the end of its name:

```bash
ssh -o UserKnownHostsFile=/dev/null root@<address> 'chroot /old /nix/var/nix/profiles/system/sw/bin/tar --create --dereference --mode=u+w --exclude="*.?id" --exclude="*.mode" --directory=/nix/var/nix/profiles/system/etc/monad hosts people' | tar --extract --backup=numbered --exclude=person.nix hosts people
```

Before `cloud reach`, close the disk in the rescue system:

```bash
umount /mnt /old/nix; cryptsetup close system
```

## A Server in the Cloud Shows Not Even a Menu

**Only steps 2 and 3 were tried, and on a virtual machine alone.** When no file is on the server alone, delete it and install
another: it is quicker.

The menu is of GRUB, the program that starts first. An update can bring one that does not start on the
machines of your provider. The server then needs the one before, until a release has another:

1. First read [this](#a-server-in-the-cloud-restarted-and-not-by-you), and go on only if it says that
   nobody used your account: whoever broke the start waits for the passphrase, which step 3 asks.
2. On a PC, make a second folder for this server alone:

   ```bash
   cp --recursive --no-target-directory <folder> ~/older && cd ~/older
   ```

   On the page of the [releases](https://github.com/andreaaazo/monad/releases) each `<tag>` holds its day, as
   `monados-20261231` and what follows. Take the newest one from before the last two updates of this server, and when in
   doubt an older one: with a newer one the next step finds the GRUB that does not start, and leaves it. Write it in the
   second folder:

   ```bash
   nix --extra-experimental-features 'nix-command flakes' flake lock --override-input monad 'github:andreaaazo/monad/<tag>?dir=monados' path:.
   ```

   If the PC goes off meanwhile, begin this step again. Never update another machine from this folder: it would go back to
   older programs, and to the holes closed since.
3. In the second folder, do steps 2 to 4 of
   [the section above](#give-a-server-in-the-cloud-a-new-ssh-key-or-mend-one-that-does-not-start), with your SSH key as
   it is. Where they send you to step 4 of the installation, leave out `flake update`, which would take the newest
   release again. Of the last words of `cloud mend`, do the first two points alone.
4. From now on the server has older programs, and a port open to the Internet. Let port 22 in only from
   the networks you use, as step 10 of "Install a Server in the Cloud" says. Do not update it from your own folder while
   the GRUB there is the one that does not start. In your own folder this names it. Write down what it prints today:

   ```bash
   nix --extra-experimental-features 'nix-command flakes' eval --raw 'path:.#nixosConfigurations.<host>.pkgs.grub2.version'
   ```

5. When an update of your own folder makes it print something else, do
   [Update a Server](../README.md#update-a-server) from there, to its end. The server writes the new GRUB only then:
   restart it once more, with its console open. If it shows the menu, it is back with your other machines: delete the
   second folder. If it does not, begin again from step 3, with that same folder.

## A Server in the Cloud Restarted, and Not by You

Type nothing on its console yet: whoever changed what it starts would read the passphrase. But a
server also restarts alone after a fault, and the provider restarts it for its own work. If the server
does not start at all, do the same, and where these steps say to type the passphrase, go back to the
section you came from.

1. On a PC you trust, open the page of the provider, and read the list of who entered your account, from
   which address, and of what was done with the server, back to the day you last typed the passphrase. A
   fault leaves nothing there. When you did each thing yourself, at that time, or the provider says that
   it did, nobody used your account: type the passphrase, and stop here.
2. Otherwise, also when the list is missing or too short, first put out whoever may be there. Change the
   password of the account, and of the mail it writes to. Make the second factor again, close every
   session, and delete every API token, and each member and SSH key that is not yours. Then ask the
   provider for what the list lacks. If all of it is yours after all, type the passphrase, and stop
   here.
3. When a line is not yours, never type the passphrase on that server again. Take your files from the
   copy you keep elsewhere.
4. Delete the server and every copy of its disk, then install another, which gets a new passphrase.

Without a copy elsewhere, your files are on that disk alone. After step 2, and before step 4, you can
take them out. Start the rescue system anew, also when it runs already, with your SSH key alone, and
enter it only if its identity is the one on the console. Then open the disk by hand, as the end of
[this section](#give-a-server-in-the-cloud-a-new-ssh-key-or-mend-one-that-does-not-start) says. You
risk all your files: whoever is still in your account can read the 64 letters as you type, and open
every copy of the disk, also one they took before. The same holds when nobody can tell you who was
there, and you type them on the console. Choose if the files are worth it.

If you had already typed the passphrase, they may have read all that the server held. Do step 2, then,
of [A Server Is Stolen](#a-server-is-stolen-or-someone-got-into-it), steps 2 to 4 of "First, in both
cases", and all of "If it was stolen".

## The Key Stick of a Server Breaks or Is Lost

The server tries its stick each month. When the stick does not open it, or is not there, the first
lines you read as you enter say `stick: not whole`, before a restart needs it. One that was only
pulled out goes back in, and nothing else is needed.

Without a stick that opens it, the server asks for the recovery passphrase on its own screen at each
start: type it. If it stops before it asks, pull the stick out, and start it again.

1. Pull the old stick out, and plug another USB stick in its place, which is erased.
2. On the server, find its name with `ls /dev/disk/by-id/usb-*`, the one that does not end with
   `-part` and a number, and run `sudo monad-disks stick <name>`, with the recovery passphrase at
   hand.
3. Last, it shows how many older keys still open the server. Type `close`, above all when the old
   stick was lost. **No way back**: no older stick, nor a copy of one, opens the disks in use any
   more, and only the new one and the recovery passphrase do. If you did not type it, run the same
   command again.
4. Leave the new stick there, and restart once near the screen of the server: it asks nothing.
5. Destroy the old stick: it may still open a spare disk, and one that was out of the server when you
   typed `close`. If you never typed it, it opens them all.

## A Server Is Stolen, or Someone Got Into It

Whoever has a server with its stick of the key, or was `root` on it, may have read all it held: your
files, your password, its secrets, its identity, the keys that sign its start. Disks alone tell nothing,
unless a stick that opens them, an older one too, or the recovery passphrase is gone as well.

First, in both cases:

1. If you still have the server, pull its network cable out, hold its button until it is off, and type
   nothing on it.
2. If they may have come by your PC, do all these steps on another one, [started again](#start-again-on-a-new-pc). If
   the repository in `flake.nix` is yours, close the sessions, the keys and the tokens of that PC in your settings of
   GitHub: with them they can change what the server installs.
   If it opened your key of the secrets, that one is lost too: in the folder of your machines, see
   `nix --extra-experimental-features 'nix-command flakes' run path:.#secrets -- sync --help`.
3. Make what the server held worthless where it comes from: a token at its service, your password
   wherever else you use it.
4. On each PC that entered the server, forget its identity, which they can now show as theirs:
   `ssh-keygen -R <address>`.

If it was stolen:

1. On a PC with monadOS type `sudo monad-folder put-out <name of the host>`: the server is no longer in your folder, nor a
   reader of your secrets. On another PC move `hosts/<name of the host>` and `devices/<name of the host>.json` out of the
   folder of your machines, and run there
   `nix --extra-experimental-features 'nix-command flakes' run path:.#secrets -- sync <copy>`, with a copy of your key of
   the secrets.
2. Only then write the new value of each secret in its file, and update each machine that reads it. The
   server still opens the old values, in the files it holds.
3. Install another server, with a new password. If the old one comes back, do not start it: go on below.

If someone got into it, never run `installer repair` or `cloud mend`, which keep what they may have left there. Until
step 4 ends, start the server from the stick of the ISO alone: its disks still start their system.

1. Do steps 1 and 2 of "Give a Server a New SSH Key, or Mend One That Does Not Start". Take no file from the server:
   those of your folder are the good ones.
2. In the settings of the firmware, restore the factory keys, also when Secure Boot is off: who was
   `root` can turn it off, and add keys. Then do step 3 of "Install" again.
3. Start from the stick, and run `installer open`, with the recovery passphrase at hand. Copy out the
   files you need: documents, never a program or a script. Then unplug the disk that you copied them to.
4. Run `installer install <name of the host>`, which erases the disks, with a new password. Do what its
   last screen says, in the folder of step 1, which has your new SSH key.
5. Only then write the new value of each secret in its file, and update the server. Then
   [copy your folder](#copy-your-folder-to-a-stick) again, and delete the older copies.

## Read the Files of a Server That Does Not Start

Start its PC, or another one with its disks, from the stick, and run `installer open`: it asks for
the recovery passphrase, writes nothing on those disks, and says how to copy files to a USB disk.

## Take the Keys of monadOS Out of the Firmware

Have the BitLocker recovery key at hand. monadOS then starts with Secure Boot off only.

1. On monadOS, run
   `sudo sbctl reset --partial db --cert-files /persist/keys/sbctl/keys/db/db.pem`, then
   `sudo sbctl reset --partial KEK --cert-files /persist/keys/sbctl/keys/KEK/KEK.pem`.
   The keys of the maker and of Microsoft stay, and so does the KEK 2023 of Microsoft
   that the installer added where it was missing.
2. Run `cmp --ignore-initial=4 /sys/firmware/efi/efivars/db{,Default}-*`. If it prints
   nothing, restore the factory keys in the settings of the firmware: the PK of the maker
   comes back. Otherwise leave them: Windows may need a key that they lack.
