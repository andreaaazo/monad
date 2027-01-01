<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Installer

> [!WARNING]
> Your machines and people live in a folder of your own PC: never bring a real one into this public
> repository, not even by the `--force` that Git suggests.

Installs any workstation or server at home of monados, new or not, without a network. It refuses, before it touches a
disk, a server in the cloud, which [your PC installs](#install-a-server-in-the-cloud), and a host whose `host.nix`, or
the `person.nix` of its person, says `placeholder`: its data are invented. It lacks the programs of a workstation
in VirtualBox, Hyper-V or Parallels: do not install one from it. These steps are for the ISO of the same
version: read them on the branch
[`stable`](https://github.com/andreaaazo/monad/blob/stable/monados/installer/README.md), or on the tag of a
[release](https://github.com/andreaaazo/monad/releases).

The built-in camera of a laptop on Intel's IPU6, as in many from Tiger Lake to Meteor Lake, may not work:
monadOS does not set it up.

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

   Keep no private key there, and no password, as in a note: every account of the PC can read a copy of the folder.

   Then take the newest release, then build its ISO, which takes long and ends in `~/monados-iso/iso/`. For
   another release, or a fork, first change the address in `flake.nix`:

   ```bash
   nix --extra-experimental-features 'nix-command flakes' flake update --flake path:.
   ```

   If the PC goes off meanwhile, and Nix then says `Could not parse`, delete `flake.lock`, and type it again.

   ```bash
   nix --extra-experimental-features 'nix-command flakes' build --out-link ~/monados-iso 'path:.#iso'
   ```

   It holds your people; what each of your machines chose of sound, Bluetooth, desktop, keyboard, Wi-Fi and time zone,
   and whether it has a battery; the address and SSH identity of each server; the names and public keys of your PCs and
   sticks. Who finds it reads all that, and enters nowhere with it. To install again a machine of the folder, or to
   repair a server, build `iso-<name of the host>` in place of `iso`: it holds the files of that one too.
2. Write it on a USB stick larger than the ISO, which is erased. `ls /dev/disk/by-id/usb-*` lists the
   sticks: take the name with no `-part`, and type
   `sudo dd if=$HOME/monados-iso/iso/<file>.iso of=/dev/disk/by-id/usb-<name> bs=4M conv=nocreat,fsync`.

   The installation erases each disk that you give it, whole: first copy your files elsewhere, `~/.ssh` too. When the PC
   to install is the one with your folder, [copy the folder](#copy-your-folder-to-a-stick) to another stick: this one
   lacks your other machines and your secrets. Step 3 of [Start Again on a New PC](#start-again-on-a-new-pc) then brings
   them back.

   Keep the stick: the repairs below start from it. For them, when Secure Boot is on, turn it off in the firmware, with
   its keys untouched, and on again once you are done.
3. To have Secure Boot on, before you start from the stick:
   - to install over a monadOS that had it on, first [take its keys out](#take-the-keys-of-monados-out-of-the-firmware):
     with them there, the installer stops;
   - if Windows is on the PC, keep its BitLocker recovery key at hand: Windows may then ask for it;
   - in the settings of the firmware, delete the Platform Key (PK) alone, or choose
     "Setup Mode". Never clear all the keys: Windows and the cards need them.

   Otherwise turn Secure Boot off there: with it on, the firmware refuses the stick.

   A PC with no UEFI in those settings starts by BIOS, and has no Secure Boot: leave this step out. A workstation starts
   by UEFI alone.
4. Start the machine from the stick. It types as a US keyboard: for yours first type `loadkeys it`, or `de`, `fr`, `es`.
   Then run `installer install <name of the host>`. It adds the keys of the machine to those of the firmware. When the
   firmware takes none, it asks whether to leave Secure Boot off. On a workstation it suggests a passphrase before it
   erases the disks, the same for both if there are two: type it, or another of 15 letters and digits or more. Then each
   disk shows a recovery key, which opens it too: write both on paper.

   If it is cut short, start without the stick. If the new monadOS starts, it is whole: for Secure Boot, run
   `installer enroll <name of the host>` from the stick. If the system from before starts, its disks were not erased
   yet; if nothing starts, what they held is lost. In both cases run the same command from the stick again.
5. Restart without the stick, and run `bootctl status`: near its top it says whether Secure Boot is enabled. If it is
   not, and the installer said that the firmware now holds the keys of this machine, turn it on in the settings of the
   firmware. Otherwise leave it off, or monadOS does not start:
   [add the keys](#the-firmware-lacks-the-keys-of-the-machine) first.
6. On a server, move the stick of the key to the end of a USB cable, fixed where it stays behind when
   someone takes the server: whoever has both reads every file. Then restart once near its screen: it
   asks nothing.

At each restart a workstation empties your home, but for `~/.ssh`. Keep your files in `/persist/data`, when you gave a
disk to your data, or in `/persist/bulk/data` when it is the second one. Otherwise make a folder for them, once:

```bash
sudo install --directory --owner=$USER --mode=0700 /persist/files
```

Your folder is `/persist/monad`, and the workstation is made from it: `nh os switch` takes what you
changed there, `nh os switch --update` the newest release too. The folder keeps its history: a change for
this PC enters it once `nh os switch` keeps it, one for another machine after a minute. In it
`git log --oneline` lists the changes, each after its `<change>`, and `git log` names the machine that
made it. To go back, type `git restore --source=<change> .`, then `nh os switch`.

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

From then on a change goes to the other within three minutes.

With a server in the folder the two need not be on together. Each leaves its folder on the server, sealed so that nobody
there reads it, and takes that of the other, soon after its start. A server lets in only the workstations that it knew
at its last update: once a new one is in, do [Update a Server](../README.md#update-a-server) for each.

A person lives once in `people/<name>/`, for all their machines, and `<name>` is their login
name. For their next machine build a new ISO: it offers what their other machines chose, as the
keyboard; an older one asks who they are again. To change the name before the first install,
rename `people/<old>` in your folder, and write the new one as `user` in each of their
`hosts/<host>/host.nix`. An installed machine refuses a new name, with which nobody could log
in: put the old one back in both places. If one that `nh os boot` made starts all the same,
restart into an older one. Only a new install takes the new name.

## Copy Your Folder to a Stick

The day the PC is lost, this copy gives the next one all your machines and people. Make the first by hand. From then on
a PC with monadOS makes it again by itself each time you plug the stick in, and a new terminal says when to take it out:
do it after each machine that you install or mend, and after each key that you change.

Take a USB stick with FAT or exFAT that you keep away from the PC. On a PC with monadOS mount it by hand, with what
`ls /dev/disk/by-id/usb-*-part1` shows in place of `<name>`. Then `<stick>` is `/mnt`:

```bash
sudo mount --mkdir --options uid=$(id -u),umask=077,nosuid,nodev,noexec <name> /mnt
```

In your folder, with where the stick is mounted in place of `<stick>`, as `/run/media/you/KEYS`, in quotes if it has a
space:

```bash
nix --extra-experimental-features 'nix-command flakes' run path:.#copy -- <stick>
```

The first time it gives the stick a key of its own, and asks for the passphrase that guards it. Press Enter: it shows
ten words. Write them on paper: nobody can recover them. Type them when it asks once more. Later copies ask nothing,
unless the folder and the stick name two keys: then nothing is written before the passphrase. Before you pull out a
stick mounted by hand, type `sudo umount /mnt`.

Your second key goes on the same stick, once you entered a server with it. First give it the same words, by
`ssh-keygen -p -f ~/.ssh/server-second`, then move `server-second` and `server-second.pub` there.

### If That Stick Is Lost

Who finds it can try passphrases, and with the right one read your folder and enter your servers:

1. With a server, make a new second key, as step 4 of [Before the Day](#before-the-day) says, and write it in
   `person.nix` beside the old one, under another name. On monadOS then type `nh os switch`.
2. On monadOS type `sudo monad-folder put-out <stick>`, with its name in `devices/`. Answer with the old second key when
   it asks which one the stick held, and do what it says. On another PC delete its file there and the old key, restart
   each server as step 5 of [Start Again on a New PC](#start-again-on-a-new-pc) says, with the two commands that follow the
   day of its version there, then do step 7 of [that section](#start-again-on-a-new-pc), as if someone had the PC.
3. Copy the folder to another stick, with new words, and move the new key there once it entered each server. If your key
   of the secrets was on the lost one, see step 2 of "First, in both cases", in
   [A Server Is Stolen](#a-server-is-stolen-or-someone-got-into-it).

## Install a Server

These steps replace those of [Install](#install), and call them by number. Read them to the end before you start.
**No way back** marks what nobody can undo.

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
   - three USB sticks: one for the ISO and one that stays with the server for good, of two brands or models, both
     erased, and one that you keep away from the PC;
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
5. In your folder, which the first two commands of [Install](#install) make, type `mkdir --parents people/<you>`, with
   `<you>` in small letters, digits, `-` and `_`, a letter first. Write the first two words of `server.pub` and of
   `server-second.pub` in `people/<you>/person.nix`. When the file is new, put a `{` before these lines, and a `}`
   after:

   ```nix
   sshKeys = {
     first = "ssh-ed25519 AAAA...";
     second = "ssh-ed25519 AAAA...";
   };
   ```

   They let nobody in: the files without `.pub` do, and never leave your hands.
6. Do steps 1 and 2 of [Install](#install). An ISO built before step 5 finds nobody who can enter, and stops. The stick
   is ready when `dd` says how many bytes it wrote, and no error.
7. With the server unplugged, take out of it every disk that will not be its own: one that ever held monadOS could start
   in place of the server. Before you add one later, erase it on another machine.
8. In the settings of its firmware choose the start by UEFI, when it is there, the start by itself when the
   power comes back, and the right date and time. Then do step 3 of [Install](#install). It is well when
   you pull the power cord, plug it in again, and the server turns on by itself.
9. In the settings of your router, no port leads to the server.

### The Day

1. Connect the network cable, the screen, the keyboard, the disks of the server and both sticks. Start
   from the stick of the ISO, and type `loadkeys it`, or `de`, `fr`, `es`, for your keyboard: the
   stick types as a US one. Then run `installer prepare <name of the host>`. You choose the name, in
   small letters, digits and hyphens: one that no folder in `hosts/` on your PC has, unless you install
   that server again. It touches no disk, and says at once what the server lacks:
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
5. Leave the server on until the screen says `Done`: it takes from minutes to hours. If it is cut short, do what step 4
   of [Install](#install) says; the stick to take out there is the one of the ISO. If it ends with other words, they say
   what to do.

   By BIOS, before you start it without that stick, put its disks before any USB stick in the start order. If nothing
   starts, first run `installer repair <name of the host>` from the stick of the ISO, which erases nothing: only if that
   fails begin again.
6. Take a photo of that screen, and read on the photo the identity, `SHA256:` and 43 characters. Take
   out the stick of the ISO, leave the other one, and run `reboot`: if nothing answers for a minute,
   turn the server off with its button, and on again. It is well when the server starts by itself,
   and its screen shows an address and the same identity.

   By BIOS, open the settings of the PC as it starts again. In the start order put before any USB stick the
   disks that the photo names, in its order: with the stick of the key first nothing starts.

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

   It goes on the stick of your folder at step 10.
4. On the server, type these one at a time:

   | Type                 | It is well when you read                                                                       |
   | -------------------- | ---------------------------------------------------------------------------------------------- |
   | `systemctl --failed` | `0 loaded units listed.`                                                                       |
   | `chronyc tracking`   | `Leap status     : Normal`. If not, after some minutes too, your network blocks the time       |
   | `bootctl status`     | `Secure Boot: enabled`. If not, see step 5 of [Install](#install). By BIOS, leave it out       |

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
   not, put no file on the server until you know why: to install again costs nothing only today.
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

   It prints, at rest and then under load, the time in each state of rest, the deepest last, the speed and the watts. It
   is well when, at rest, the last state is deeper than `C1` and `C1E` and has 90% or more, and under load the speed is
   at least the base one that the maker gives. With no deeper state, look for "C-states" in the settings of the
   firmware. Otherwise go on. When the watts are below zero, read again.
7. Do step 6 of [Install](#install): the stick goes to the end of its cable. The first server that you ever install has more
   to say: [measure it](first-servers.md#at-home) here, before you go on.
8. Pull the power cord, and plug it in again. It is well when, some minutes later, you enter, and the
   first lines say `disks: whole`.
9. With two disks or more, try the loss of one: a single disk, once, and never with your files there. A power cut may
   later part the two: the server then copies one again by itself, or the first lines say how to choose the one to keep.
   Turn the server off with `sudo systemctl poweroff`, take the disk out, and turn it on: you enter, and the first lines
   say `not whole` and which disk is missing. Turn it off again, put the same disk back, turn it on, and wait for
   `disks: whole`. By BIOS, leave a SATA disk in, and each time look at the start order first: the stick of the key may
   have come before the disks.
10. [Bring the files of the server into your folder](#bring-the-files-of-a-server-into-your-folder): every update is
    made from them. Then [copy the folder](#copy-your-folder-to-a-stick) to the
    stick of the second key.
11. Make one update, by [Update a Server](../README.md#update-a-server). It is over when you enter, and
    no line ends with `type:`. The server is ready for your files.

### From Then On

- Until a copy of your files is elsewhere, and gave you one back, keep nothing on the server that is
  nowhere else.
- Once a week, and after each power cut, enter and read the first lines: nothing else tells you of a fault. It is well
  when they say `disks: whole` and `services, clock, space: no fault`.
- When they name the clock, leave the server on for an hour, with its network: it finds the time by itself. If
  they still do, and the time they show is wrong, type `sudo date --set 'YYYY-MM-DD HH:MM'` with the time of now
  in it, in the zone that they show. Then, in any case, `sudo systemctl restart chronyd`, and enter again after
  a minute: if they still name it, your network blocks the time.
- Once a month do step 4 of [After](#after-before-any-file-of-yours) again.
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
- The disk stays divided to start by BIOS and by UEFI: another way means to install again. Made larger, it never gets
  smaller again.
- It never calls you: that a service failed, that the disk is nearly full or that it waits for its passphrase, you see
  only when you enter, or cannot.
- Everyone on the Internet reaches its port 22. Only your keys enter, but many attackers at once can leave
  you the console alone.
- You update it, the day a release comes. An update that goes back takes back the programs, not your data.
- Nobody has tried a real provider yet: only virtual machines made like theirs.

You need no ISO, but a PC with an Intel or AMD processor, Linux and [Nix](https://nixos.org/download), and a USB stick
that you keep away from it. The server is a virtual one of any provider, on x86_64, with 40 GB of disk, a start by UEFI
or BIOS, and its addresses by DHCP or static. Take 4 GB of memory: 2 GB are the least, and nobody has tried the update
to a whole new NixOS on them. The page of the provider must have a console and a rescue system. A server with a second
card that leads to the Internet is refused. In each command, put your own words in place of these:

| Word        | What it is                                                                                            |
| ----------- | ----------------------------------------------------------------------------------------------------- |
| `<person>`  | your name on the server: a folder of `people/`, in small letters, digits, `-` and `_`, a letter first |
| `<host>`    | the name of the server. A new one gets its folder in `hosts/` by itself                               |
| `<address>` | the IP address of the server, on the page of the provider                                             |

Where the provider lets in another user than `root`, as `ubuntu`, type `ubuntu@<address>` in `cloud reach`.

1. Ask a second factor for your account at the provider, as an app that shows codes. Find where its page
   lists who entered the account, and what they did.
2. Make the folder of your machines. It goes into no public repository, and holds no private key and no password, as
   step 1 of [Install](#install) says. If you have it already, as `/persist/monad` on a PC with monadOS, enter it, and
   go on from the two SSH keys below:

   ```bash
   mkdir ~/machines && cd ~/machines
   ```

   ```bash
   nix --extra-experimental-features 'nix-command flakes' flake init --template 'github:andreaaazo/monad/stable?dir=monados'
   ```

   Make two SSH keys, as step 4 of [Before the Day](#before-the-day) says: only the kind `ed25519` enters. With the
   second you still enter the day the PC is lost: it stays on the PC until you have
   [tried it](#try-it-before-any-file-of-yours). Type `mkdir --parents people/<person>`, and write in
   `people/<person>/person.nix` the first two words of the `.pub` file of each:

   ```nix
   { sshKeys.laptop = "ssh-ed25519 AAAA..."; }
   ```

   The second goes beside it, as `sshKeys.second`. If the file is there already, add only the keys to it.
3. Create the server only now, with your SSH key alone and no password, and open its console: until step 5 ends, whoever
   else enters its Linux can change what starts there. If you doubt a server, delete it and create another.
4. On the PC, in the folder of your machines, take the newest release of monadOS, which your other machines get at their
   next update:

   ```bash
   nix --extra-experimental-features 'nix-command flakes' flake update --flake path:.
   ```

   If the PC goes off meanwhile, do what step 1 of [Install](#install) says of it.

   Then get the command. It holds until you close the terminal:

   ```bash
   nix --extra-experimental-features 'nix-command flakes' shell path:.#cloud
   ```

   When your key has a passphrase, or a name of its own as `~/.ssh/server`, run `ssh-add <its file>`
   too: the command finds no other. If it finds no agent, type `eval "$(ssh-agent)"` before it.

5. Start a small monadOS in the memory of the server. No disk is touched. It first builds that system, which takes long
   the first time and shows nothing, then asks for the identity that the console of the server shows: a line with
   `SHA256:` and `(ED25519)`, printed at its first start. When it is gone, start the rescue system on the page of the
   provider, and log in on its console by the password that the page or the console shows, or, where the console shows a
   menu, choose its shell. There run `ssh-keygen -l -f /etc/ssh/ssh_host_ed25519_key.pub`, which prints the line: the
   command below then works on the rescue system.

   Next it says whether the server is enough. After `static` and `gateway` it shows the addresses that the
   server will keep, or `none` with DHCP; after `leaves`, what the network gives and the server will not
   use; after `asks`, what it will still take from DHCP or the routers. Compare them with the page of the
   provider, and stop by Ctrl+C if they differ, or if DHCP gives there an address that `asks` does not
   name: the server would never renew it. Then, or if the Linux of the provider does not let it start,
   start the rescue system there, and type it again:

   ```bash
   cloud reach <person> <address>
   ```

6. Install. It asks what is missing, and builds the system on the PC. Then it shows the passphrase:
   write it on paper, and use it for nothing else. **No way back**: it is never shown again, and
   nothing else opens the disk. Read the last screen, then type the name of the server, you and nobody
   else. **No way back**: what the disk under `ERASED` held is gone. Ctrl+C stops it, and says what
   the disk holds:

   ```bash
   cloud install <host> <address>
   ```

7. The server restarts, and shows a menu: leave it. When its console asks for the passphrase and
   writes nothing more, type the 64 letters, with no space. Nobody sees them, and a wrong one asks
   again. Letters typed at the menu open a line `grub>`: press Escape, then Enter. If the console
   shows the rescue system, turn that off on the page first, and restart.
8. If your key has a name of its own, write it in `~/.ssh/config`:

   ```text
   Host <address>
     IdentityFile ~/.ssh/server
   ```

   Then enter the server. Answer `yes` only if you see the identity that step 6 gave. If `ssh` warns that the
   identification has changed, run `ssh-keygen -R <address>` first:

   ```bash
   ssh <person>@<address>
   ```

9. Leave the server, and [copy your folder](#copy-your-folder-to-a-stick) to the USB stick that you keep away from the
   PC: with the PC lost nothing else mends this server.
10. If you like, and the provider has a firewall on its page, let port 22 in only from the networks you
    use, and let out all that the server starts, which its updates need. From another network, or once
    your own gets a new address, `ssh` does not enter until you add that address on the page of the
    provider. Do it before an update, or the server goes back to the version before.

If the installation stops, it says what to type. If the PC goes off, restart the server from the page of the provider.
When its console asks for a passphrase, the server is installed: the last one shown before you typed its name opens it,
and you go on from step 7. Otherwise start the rescue system there, and begin again from step 4.

### Try It, before Any File of Yours

1. Enter from the PC with the second key alone:

   ```bash
   ssh -F none -o IdentitiesOnly=yes -i ~/.ssh/server-second <person>@<address>
   ```

   It is well when the first lines say `services, clock, space: no fault`, some minutes after the start. If
   one names a fault, do what it says before you go on. Then leave, and move the second key to the same
   stick as [the folder](#copy-your-folder-to-a-stick).
2. Try the way back once. On the page of the provider start the rescue system with your first key, open its console, and
   do step 5 again, in a new terminal after step 4: it is well when it ends with a command that enters the small
   monadOS. Then turn the rescue system off on that page, restart the server, type the 64 letters, and enter. The first
   one that you ever rent has more to say: [measure it](first-servers.md#in-the-cloud) here, before you go on.
3. Make one update, by [Update a Server](../README.md#update-a-server). It is over when you enter, and no
   line ends with `type:`. The server is ready for your files.

### From Then On in the Cloud

- Once a week enter, and read the first lines. When they name the clock, do what [From Then On](#from-then-on) says of
  it; when its disk had errors, [this](#the-disk-of-a-server-in-the-cloud-had-errors).
- When it does not answer, open its console. If it asks for the passphrase after a restart that is not
  yours, type nothing, and first read [this](#a-server-in-the-cloud-restarted-and-not-by-you).
- The day a release comes, do [Update a Server](../README.md#update-a-server).
- When it hangs, restart it from the page of the provider, and write down the day.

## The Disk of a Server in the Cloud Had Errors

1. Enter the server, and type the command that its first lines say. It reads the whole disk. When it ends well, the line
   is gone at the next login.
2. When it ends in an error, `sudo journalctl --grep='BTRFS.*path'` names the files that are lost, not all when they are many.
   Each path starts in the subvolume whose number is its `root`: `sudo btrfs subvolume list /` says which one. `@root`
   is `/`, `@nix` is `/nix`, `@persist` is `/persist`, and any other a folder below `/persist`.
3. A file below `/nix/store` comes back by `sudo nix-store --repair-path /nix/store/<name>`. Put any other back from a copy of
   yours, or delete it: there is no second one here.
4. Do step 1 again, until it ends well. When errors come back, the disk of the provider is failing: move what you need to
   another machine, and install the server again.

## Give a Server in the Cloud a Larger Disk

1. Enter the server. `lsblk` names its disk, as `sda` or `vda`. A restart cut as the disk grew may have left one of its
   two tables of partitions broken: the server would then find nothing on a larger disk. Write both again, with nothing
   changed in them:

   ```bash
   sudo sfdisk --no-reread --relocate gpt-bak-std /dev/<disk>
   ```

   Last, it says that the kernel still uses the old table: go on.

2. Turn the server off with `sudo systemctl poweroff`. On the page of the provider take a copy of the
   disk, as a snapshot. Then make the disk larger. **No way back**: it never gets smaller again.
3. Start the server there, and type its passphrase. It uses all the space at once:
   `df --human-readable /` shows the new size.
4. Delete the copy: whoever learns the passphrase opens it.

## A Machine with Secure Boot On Does Not Start

1. On a workstation, press an arrow key in the two seconds of its menu, open `NixOS - All configurations`, and choose
   the version before the newest. If it starts, go back to a change that worked, as [Install](#install) says of
   `git restore`.
2. Otherwise turn Secure Boot off in the settings of the firmware, with no change to its keys. If monadOS then starts,
   the firmware may lack the keys of the machine: [add them](#the-firmware-lacks-the-keys-of-the-machine).
3. If it does not, unplug any other disk with monadOS. A server goes on
   [here](#give-a-server-a-new-ssh-key-or-mend-one-that-does-not-start). On a workstation type the commands of
   [the next section](#the-pc-does-not-find-its-disk) for the main disk, with the name that `host.nix` has for it and
   without `nano`: they write again the version of your folder.
4. If a workstation still does not start, take your files out before you install it again. From the stick type
   `cryptsetup open /dev/disk/by-partlabel/disk-main-system system`, then
   `mount --mkdir --options ro,subvol=/ /dev/mapper/system /mnt`. They are in `/mnt/@persist`, or beside it, as
   `/mnt/@data`, and your folder is `/mnt/@monad`. For those of a second disk write `disk-bulk-bulk`, `bulk` and `/bulk`
   in place of `disk-main-system`, `system` and `/mnt`.

## The PC Does Not Find Its Disk

A disk moved into a USB case, or out of one, changes its name, and the screen says which one is missing. Connect it the
same way as before, and restart. If you cannot, give monadOS the new name, the one of `ls /dev/disk/by-id` with the
model and the serial number:

- of the data disk: on monadOS, write it as `device` in
  `/persist/monad/hosts/<name of the host>/host.nix`, run `nh os boot`, and restart. If the name is
  right, the disk is damaged: `journalctl --boot --priority err` says how;
- of the main disk: turn Secure Boot off in the settings of the firmware, with no change to its keys, plug in a network
  cable, start from the stick, and run what follows, which erases nothing.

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

Once monadOS starts, turn Secure Boot on again, if it was on. The next update takes the name from there.

## The Firmware Lacks the Keys of the Machine

You left Secure Boot off, the installer could not add them, or an update of the firmware put its own back. Do step 3 of
[Install](#install) again, start from the stick, run `installer enroll <name of the host>`, which asks for the
passphrase of the disk, on a server the recovery one, and erases nothing, and restart. Turn Secure Boot on then, if it
is still off.

## Update a Server without Your PC

For the day the PC is lost or broken, and no other has your folder: the server works out the new version from the files
that it keeps in `/etc/monad`. If the new version fails, it goes back alone to the one before. With the copy of your
folder and a PC with Linux at hand, do [Start Again on a New PC](#start-again-on-a-new-pc) in place of these steps.

If another PC of yours with monadOS has the folder, do step 1, then type there `sudo monad-folder put-out <lost PC>`,
and do what it says: it takes the lost PC out of the folder, of your secrets and of each server.

You need your second key, and a computer with Linux or macOS that you trust: it can read the password that you type.
With no key left, see below, for a server [at home](#give-a-server-a-new-ssh-key-or-mend-one-that-does-not-start) or
[in the cloud](#give-a-server-in-the-cloud-a-new-ssh-key-or-mend-one-that-does-not-start). The words in `<>` are those
of [Update a Server](../README.md#update-a-server).

1. If someone may have the PC, first do step 1 of [Start Again on a New PC](#start-again-on-a-new-pc), and restart the
   server as step 5 of [that section](#start-again-on-a-new-pc) says.
2. Copy the second key to the computer, and enter. Answer `yes` only if the screen of the server shows the
   same identity:

   ```bash
   install -m 600 <file of the second key> ~/server-second
   ```

   ```bash
   ssh -F none -o IdentitiesOnly=yes -i ~/server-second <person>@<address>
   ```

3. To begin again, also after a power cut, start from here. If someone may have the PC, first let no device leave files on
   the server, until it starts again. If the first says `No such file`, go on:

   ```bash
   sudo chmod g+w /var/lib/monad-folder
   ```

   ```bash
   sudo pkill --signal KILL --uid monad-folder || true
   ```

   Then make there a folder of the files that it is made of:

   ```bash
   cp --recursive --no-preserve=mode --no-target-directory /etc/monad ~/monad
   ```

   ```bash
   cd ~/monad
   ```

4. If someone may have the PC, take its keys out. The server lets each of your devices leave files there, and knows them
   by a number alone, so all go; an update from a PC with your folder lets in again those that are in it:

   ```bash
   rm --recursive --force devices
   ```

   The next command shows the name of each SSH key. Type the one after it with the name of the lost key in place of
   `<lost>`, and once more for each other name that has the same key:

   ```bash
   cat people/<person>/person.nix
   ```

   ```bash
   sed --in-place '/ <lost> = /d' people/<person>/person.nix
   ```

   Type `cat` again: the lost key alone is gone. Until step 9 ends, it may still enter.
5. Try the newest version. It takes some minutes; you see what changes, and type your password:

   ```bash
   nh os test --update path:.
   ```

6. Within ten minutes leave, enter again, and say yes: the server takes it only from who entered after the test:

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

9. If someone may have the PC, take away the version before, which still lets the lost key in. **No way back**: until
   the next update the server has nothing to go back to, so first see that all of it works:

   ```bash
   sudo monad-boot retire
   ```

   ```bash
   sudo nix-env --profile /nix/var/nix/profiles/system --delete-generations old
   ```

   The first names the disks that start only this version. One that it leaves out follows once the server starts with it,
   unless `systemctl --failed` names its `monad-boot-align`. Any other disk that was ever in the server may still let the
   lost key in: never start the server from it.

10. Leave, and take the key off the computer:

    ```bash
    exit
    ```

    ```bash
    rm ~/server-second
    ```

If someone may have the PC, your folder still lets it in, and so does the next update from a PC: before that one, take it
out of the folder, by [Start Again on a New PC](#start-again-on-a-new-pc).

If something else happens, the table of [Update a Server](../README.md#when-something-goes-wrong) says what
it means: where it says step 4 or 5, type step 5 or 6 of here, and where it says the first step or brings
`flake.lock` back, step 3. Once you have your next PC, go on below.

## Start Again on a New PC

For the day the PC with your folder is lost. The new one is a PC with an Intel or AMD processor, Linux and
[Nix](https://nixos.org/download), and you need the stick with the [copy](#copy-your-folder-to-a-stick) of the folder
and the second key. The words in `<>` are those of [Update a Server](../README.md#update-a-server), and `<stick>` is
where the stick is mounted, [by hand](#copy-your-folder-to-a-stick) on a PC with monadOS.

With no copy, step 2 wants the first two commands of [Install](#install), and of step 3 you only lend the second key:
step 5 brings the files of each server.

If another PC of yours with monadOS has the folder, do step 1 alone. Then type there `sudo monad-folder put-out <lost PC>`,
install the new one, and [let it in](#install) by `sudo monad-folder let-in`.

1. If someone may have the PC, first close its sessions, keys and tokens in your settings of GitHub, when the repository
   in `flake.nix` is yours, and on the page of the provider of a server in the cloud, with a new password there: with
   them they can change what your servers install and start. Change the password of your Wi-Fi too, which the PC knows.
   Until step 7 ends on a server, the lost key may still enter it.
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

   Do this once, before you change anything here: over a folder in use it brings back each machine and device that you
   took out. It takes the newest copy of the stick that a device of yours signed, and says which device changed it last,
   and on which day: keep that day for step 5. If a server has a newer folder, it asks whether someone else has a PC of
   yours, or may have had one since a day that it names. If one was stolen, or you do not know, press Enter: what changed
   since then is not taken, and no change of a stranger comes back. Only after a `no` it takes the one of the server; if
   it then gives a command for `flake.lock`, type it before anything else. If the copy lacks a change that your machines
   kept before the stick was last in, a newer copy was taken off the stick. When two copies changed apart it names both:
   type it again with the one that you want in place of `<stick>`, or, for one of a server, with the device that changed
   it after `<stick>`.

   A stick last copied on a PC without monadOS says nothing of who made its copies. The command then stops, and you open
   the newest one as it is, where `<date>` is all that follows `machines-` in its name: of those of one day, the newest
   has the day alone. If `tar` says `This does not look like a tar archive`, the passphrase was wrong: type it again:

   ```bash
   nix --extra-experimental-features 'nix-command flakes' run --inputs-from 'github:andreaaazo/monad/stable?dir=monados' nixpkgs#age -- --decrypt --identity <stick>/machines.key.age <stick>/machines-<date>.age | tar --extract --skip-old-files --exclude='.monad-folder-*'
   ```

   If the lost PC had monadOS, take it out, with its name in place of `<PC>`. Skip this if the PC in front of you has
   monadOS and the same name:

   ```bash
   rm --force 'devices/<PC>.json'
   ```

   On a PC with monadOS, then say that what came back is yours. Until then nothing leaves this folder, and no new copy
   holds it:

   ```bash
   git add --force --all . && git commit --message 'my folder is back'
   ```

4. Make an SSH key of this PC. If it asks whether to overwrite a file, answer `n`: the key that is there serves:

   ```bash
   ssh-keygen -t ed25519
   ```

5. The copy may be older than a server, and still let in a key that you took out since. So do this for each server that
   answers, but never for one that someone got into, and last for the one that you updated last. If someone may have the PC,
   first restart the server: what the lost key left in the home there goes with the restart. `/persist/monad` stays: take
   from it only what the commands below bring. At home turn it off and on by its button. In the cloud, on the page of the
   provider, let port 22 in from your network alone, then restart it there, and type the passphrase on its console.

   See the day of the version that it runs. Answer `yes` only if its screen, or its console, shows the same identity:

   ```bash
   ssh <person>@<address> 'find /nix/var/nix/profiles -lname "$(readlink /run/current-system)" -printf "%TF\n" | sort | tail -n 1'
   ```

   If someone may have the PC, enter the server, and type the first two commands of step 3 of
   [the section above](#update-a-server-without-your-pc): no device leaves files there until it starts again.

   If it is not before the day of the copy, which step 3 said, or the name of the copy if you used `age`, or if it prints
   no day, [bring the files of the server](#bring-the-files-of-a-server-into-your-folder) over those of the copy. If the
   copy is newer, go on without this: its changes reach the server with the next update.

   Read which keys enter the server:

   ```bash
   ssh <person>@<address> cat /etc/monad/people/<person>/person.nix
   ```

   In your own `people/<person>/person.nix` write under `sshKeys` the one of this PC, the first two words of
   `~/.ssh/id_ed25519.pub`, and of the others only those that you still have: one that is in the copy alone, or on the
   server alone, may be one that you took out. Leave the rest of the file as it is.

   Then enter the server, and write in `hosts/<host>/key.pub` the line that this prints:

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
8. If step 3 left changes out, read them first, as it said: after the next copy the stick no longer leads to them. Take the
   second key off this PC, and [copy the folder](#copy-your-folder-to-a-stick) to the stick again. It asks the
   passphrase, since your devices are others now: type the same words again. Only once it speaks of no edit that waits,
   delete the older copy:

   ```bash
   ssh-add -d ~/server-second; rm ~/server-second
   ```

## Bring the Files of a Server into Your Folder

Every update of a server is made from the files of its host. Type these in your folder, on the PC, with the server on.

If you have just installed it, for the first time or again, or your folder has no `devices/<host>.json`, first bring where
the server is, and the public half of its key:

```bash
ssh <person>@<address> monad-files | tar --extract --wildcards --to-command='install -D --mode=644 --backup=numbered /dev/stdin "$TAR_FILENAME"' devices/<host>.json hosts/<host>/key.pub
```

Before you use the folder, let Nix read what `devices/<host>.json` now holds. If it answers anything but
`[ "address" "identity" "version" ]`, delete the file:

```bash
nix --extra-experimental-features nix-command eval --impure --expr 'builtins.attrNames (builtins.fromJSON (builtins.readFile ./devices/<host>.json))'
```

Then bring the files that its last version is made of:

```bash
ssh <person>@<address> tar --create --directory=/etc/monad hosts/<host> | tar --extract --wildcards --to-command='install -D --mode=644 --backup=numbered /dev/stdin "$TAR_FILENAME"' 'hosts/<host>/*'
```

Each file that they replace stays beside, with `.~1~` at the end of its name, then `.~2~`: the lowest is the one that
you had. When you see in it a change that the server never got, put it back. Then delete them all.

If they are of another machine with the same name, delete the new files, put those back, and install the new server
again with a name that no folder in `hosts/` has.

## If It Was Not Lost

For a PC that went out by mistake, or by the word of someone who had another PC of yours: then put that one out first. Do
the rest on a PC that is still in:

1. In the folder, `/persist/monad`, type the line that each new terminal says. It brings back the PC and its machine.
2. Read `git show <state>:people/<person>/person.nix`, where `<state>` is what follows `--source=` in that line. If your
   `person.nix` lacks the SSH key of the PC, write it there again, under `sshKeys`.
3. If the PC read secrets, seal them for it again: `nix run path:.#secrets -- sync <copy of the key>`.
4. Type `nh os switch`, then do [Update a Server](../README.md#update-a-server) for each: from then on it lets the PC in.

## Give a Server a New SSH Key, or Mend One That Does Not Start

For a lost PC, a lost password or a start that fails. No disk is erased. When another key still enters, a lost PC wants
only [a new start](#start-again-on-a-new-pc).

1. On a PC, in your folder, if the PC is lost taken back from its copy by steps 1 to 3 of
   [Start Again on a New PC](#start-again-on-a-new-pc): in `people/<you>/person.nix`, take the lost key out of `sshKeys`
   and write the new one, made by `ssh-keygen -t ed25519`. With no copy, make the folder by the first two commands of
   [Install](#install), and write that file as step 5 of [Before the Day](#before-the-day) says, under your name on the
   server.
2. Do steps 1 and 2 of [Install](#install), with `iso-<name of the host>` in place of `iso`. When the folder has no such
   host, or a copy of it older than its last update, leave `iso`: the installer takes the files of the host from its
   disks. The stick of the key stays in its place.
3. Connect every disk of the server that still works, turn Secure Boot off as step 2 of
   [Install](#install) says for a repair, start from the stick of the ISO, and run
   `installer repair <name of the host>`, with the recovery passphrase at hand. Before it writes, it
   lists which keys enter and which no more. If one of those that enter is not yours any more, as after an old copy of
   your folder, stop, and begin again from step 1. A device of your folder is a PC of `devices/`: if one is not yours any
   more, stop too, and take it out first, by step 6 of [Start Again on a New PC](#start-again-on-a-new-pc).
4. Turn Secure Boot on again, if it was on, and restart. If the new key has a name of its own, write it in
   `~/.ssh/config`, in place of the lost one. If you left `iso`, or the last words of step 3 say so,
   [bring the files of the server into your folder](#bring-the-files-of-a-server-into-your-folder).

   If they said so, and people of your folder have secrets, seal them for the key that came, with a copy of the key of
   their owner, then do [Update a Server](../README.md#update-a-server):

   ```bash
   nix --extra-experimental-features 'nix-command flakes' run path:.#secrets -- sync <copy>
   ```

   Then [copy the folder](#copy-your-folder-to-a-stick) again. After a lost PC, go on from step 4 of
   [Start Again on a New PC](#start-again-on-a-new-pc) for your other servers.

## Give a Server in the Cloud a New SSH Key, or Mend One That Does Not Start

For a lost PC, a forgotten password, a start that fails, or a static address that the provider changed,
as when you make a server from a copy of its disk. No disk is erased. You need the passphrase of the
disk. When another key still enters, a lost PC wants only [a new start](#start-again-on-a-new-pc). If
someone may have been `root` on the server, do not mend it, which keeps what they left there: delete
it, and install another.

When a start fails, first read [this](#a-server-in-the-cloud-restarted-and-not-by-you), and come back only
if it says that nobody used your account. Then restart the server on the page of the provider, and choose
the older version in the menu that its console shows. If it shows not even a menu, do
[these steps](#a-server-in-the-cloud-shows-not-even-a-menu) in place of the ones below.

1. On a PC, in the folder of your machines, if the PC is lost taken back from its copy by steps 1 to 3 of
   [Start Again on a New PC](#start-again-on-a-new-pc): in `people/<person>/person.nix`, take the lost key out of
   `sshKeys` and write the new one, made by `ssh-keygen -t ed25519`; when that has a name of its own, run
   `ssh-add <its file>`. With no copy, make the folder and that file by step 2 of
   [Install a Server in the Cloud](#install-a-server-in-the-cloud). If the folder has no `hosts/<host>`, take it from
   the disk after step 2, as the end of this section says.
2. When a key is lost, first do step 1 of [Start Again on a New PC](#start-again-on-a-new-pc), then take the key out on
   the page of the provider, give the new one, and let port 22 in from your network alone, where that page has a
   firewall. Then, in any case, start the rescue system of the server there, and open its console. When you still have
   the key with which the server was made, and nobody else has it, go on to step 3.

   The rescue system may let in the lost key, and not the new one: whoever has the lost one could change there what step
   3 starts, and read the passphrase. So at once write the new key there, in place of every other. Answer `yes` only if
   you see the identity of that console, read as step 5 of
   [Install a Server in the Cloud](#install-a-server-in-the-cloud) says, and type the password that the page or the
   console shows:

   ```bash
   cat <new key>.pub | ssh -o UserKnownHostsFile=/dev/null -o PubkeyAuthentication=no root@<address> 'install -D -m 600 /dev/stdin /root/.ssh/authorized_keys'
   ```

   On that console see who entered. It is well when there is one line, your own of a moment ago. With another
   one, start the rescue system anew, and begin this step again:

   ```bash
   journalctl --boot --grep=Accepted
   ```

   With no firewall, someone who has the key may still have been faster, and have hidden it. If you fear
   that, delete the server, and install another.

3. Do step 4 of [Install a Server in the Cloud](#install-a-server-in-the-cloud), then start the small monadOS in the
   memory of the server. It asks for the identity that the console shows, now that of the rescue system:

   ```bash
   cloud reach <person> <address>
   ```

4. Mend it. It asks for the passphrase of the disk and for a new password, and lists which keys enter and which no more.
   If one of those that enter is not yours any more, as after an old copy of your folder, stop, and begin again from
   step 1. A device of your folder is a PC of `devices/`: if one is not yours any more, stop too, and take it out first,
   by step 6 of [Start Again on a New PC](#start-again-on-a-new-pc). When the addresses of the server are not what
   `cloud reach` found, it asks which to leave. It writes only after you type `repair`:

   ```bash
   cloud mend <host> <address>
   ```

5. Do what its last words say. If the new key has a name of its own, write it in `~/.ssh/config` before you
   enter, in place of the lost one.
6. On the page of the provider, delete every copy of the disk made before step 4: one put back lets
   the lost key in again. After a lost PC, go on from step 4 of
   [Start Again on a New PC](#start-again-on-a-new-pc) for your other servers.

If the rescue system lets no other start in its place, `cloud reach` says so. There, open the disk by
hand, and copy your files out: those of the people are in `/mnt/@home`, those of the services in
`/mnt/@persist` and `/mnt/@fast`. Type the 64 letters with no space:

```bash
cryptsetup open /dev/disk/by-partlabel/monad-part2 system
```

```bash
mount --mkdir -o ro,subvol=/ /dev/mapper/system /mnt
```

The files that the server is made of are there too, for a folder that lacks them or is older. Type this in the rescue
system:

```bash
mount --mkdir -o ro,subvol=@nix /dev/mapper/system /old/nix
```

The disk may also hold an update that did not stay. This prints the last version that was written for good, a name in
`/nix/store`: write it in place of `<version>` below, both times. If that is the one that does not start, write the other that
`readlink /old/nix/var/nix/gcroots/monad-boot/*-[ab]` prints. If it prints nothing, stop here: nothing says which one starts.

```bash
(cd /old/nix/var/nix/gcroots/monad-boot && readlink $(ls -v | grep newest) | grep -Fx "$(readlink *-[ab])" | tail -n 1)
```

Then this on the PC, in the folder of your machines. Answer `yes` only if it shows the identity of that console. What it
replaces stays beside, with `.~1~` at the end of its name:

```bash
ssh -o UserKnownHostsFile=/dev/null root@<address> 'chroot /old <version>/sw/bin/tar --create --dereference --exclude="*.?id" --exclude="*.mode" --directory=<version>/etc/monad hosts/<host>' | tar --extract --wildcards --to-command='install -D --mode=644 --backup=numbered /dev/stdin "$TAR_FILENAME"' 'hosts/<host>/*'
```

Before `cloud reach`, close the disk in the rescue system:

```bash
umount /mnt /old/nix; cryptsetup close system
```

## A Server in the Cloud Shows Not Even a Menu

**Only steps 2 and 3 were tried, and on a virtual machine alone.** When no file is on the server alone, delete it and install
another: it is quicker.

The menu is of GRUB, the program that starts first. When an update brought one that does not start there, the server
needs the one before, until a release has another:

1. First read [this](#a-server-in-the-cloud-restarted-and-not-by-you), and go on only if it says that
   nobody used your account.
2. On a PC, make a second folder for this server alone, which you need until step 5. With monadOS, whose restart would
   empty `~/older`, first type `sudo install --directory --owner=$USER --mode=0700 /persist/older`, and write
   `/persist/older` in place of it:

   ```bash
   cp --recursive --no-target-directory <folder> ~/older && cd ~/older
   ```

   On the page of the [releases](https://github.com/andreaaazo/monad/releases) each `<tag>` holds its day, as
   `monados-20261231` and what follows. Take the newest one from before the last two updates of this server, and when in
   doubt an older one: a newer one has the GRUB that does not start. Write it in the second folder:

   ```bash
   nix --extra-experimental-features 'nix-command flakes' flake lock --override-input monad 'github:andreaaazo/monad/<tag>?dir=monados' path:.
   ```

   If the PC goes off meanwhile, begin this step again. Never update another machine from this folder: it would go back
   to older programs.
3. In the second folder, do steps 2 to 4 of
   [the section above](#give-a-server-in-the-cloud-a-new-ssh-key-or-mend-one-that-does-not-start), with your SSH key as
   it is. At step 4 of the installation leave out `flake update`, which would take the newest release again. Of the last
   words of `cloud mend`, do the first two points alone.
4. From now on the server has older programs: let port 22 in only from the networks you use, as step 10 of
   [Install a Server in the Cloud](#install-a-server-in-the-cloud) says. Do not update it from your own folder while the
   GRUB there is the one that does not start. In your own folder write down what this prints today:

   ```bash
   nix --extra-experimental-features 'nix-command flakes' eval --raw 'path:.#nixosConfigurations.<host>.pkgs.grub2.version'
   ```

5. When an update of your own folder makes it print something else, do
   [Update a Server](../README.md#update-a-server) from there, to its end. The server writes the new GRUB only then:
   restart it once more, with its console open. If it shows the menu, it is back with your other machines: delete the
   second folder. If it does not, begin again from step 3, with that same folder.

## A Server in the Cloud Restarted, and Not by You

Type nothing on its console yet: whoever changed what it starts would read the passphrase. But a
server also restarts after a fault, or for the work of the provider. If it does not start at
all, do the same, and where these steps say to type the passphrase, go back to the section you
came from.

1. On a PC you trust, open the page of the provider, and read who entered your account, from which address, and what was
   done with the server, back to the day you last typed the passphrase. A fault leaves nothing there. When you did each
   thing yourself, or the provider says that it did, nobody used your account: type the passphrase, and stop here.
2. Otherwise, also when the list is missing or too short, first put out whoever may be there. Change the
   password of the account, and of the mail it writes to. Make the second factor again, close every
   session, and delete every API token, and each member and SSH key that is not yours. Then ask the
   provider for what the list lacks. If all of it is yours after all, type the passphrase, and stop.
3. When a line is not yours, never type the passphrase on that server again. Take your files from the
   copy you keep elsewhere.
4. Delete the server and every copy of its disk, then install another, which gets a new passphrase.

Without a copy elsewhere, your files are on that disk alone. After step 2, and before step 4, you can
take them out. Start the rescue system anew, also when it runs already, with your SSH key alone, and
enter it only if its identity is the one on the console. Then open the disk by hand, as the end of
[this section](#give-a-server-in-the-cloud-a-new-ssh-key-or-mend-one-that-does-not-start) says.
Choose if the files are worth it: whoever is still in your account can read the 64 letters as you
type, there or on the console, and open every copy of the disk, also one they took before.

If you had already typed the passphrase, they may have read all that the server held: do
[A Server Is Stolen, or Someone Got Into It](#a-server-is-stolen-or-someone-got-into-it).

## The Key Stick of a Server Breaks or Is Lost

The server tries its stick each month. When the stick does not open it, or is not there, the first
lines you read as you enter say `stick: not whole`. One that was only pulled out goes back in.

Without a stick that opens it, the server asks for the recovery passphrase on its own screen at each
start: type it. If it stops before it asks, pull the stick out, and start it again.

1. Pull the old stick out, and plug another USB stick in its place, which is erased.
2. On the server, find its name with `ls /dev/disk/by-id/usb-*`, the one with no `-part`, and run
   `sudo monad-disks stick <name>`, with the recovery passphrase at hand.
3. Last, it shows how many older keys still open the server. Type `close`, above all when the old
   stick was lost. **No way back**: only the new stick and the recovery passphrase then open the
   disks in use. If you did not type it, run the same command again.
4. Leave the new stick there, and restart once near the screen of the server: it asks nothing.
5. Destroy the old stick: it may still open a spare disk, and one that was out of the server when you
   typed `close`. If you never typed it, it opens them all.

## A Server Is Stolen, or Someone Got Into It

Whoever has a server with its stick of the key, or was `root` on it, may have read all it held: your
files, your password, its secrets, its identity. Disks alone tell nothing, unless a stick that opens
them, an older one too, or the recovery passphrase is gone as well.

First, in both cases:

1. If you still have the server, pull its network cable out, hold its button until it is off, and type
   nothing on it. In the cloud, turn it off on the page of the provider.
2. If they may have come by your PC, do all these steps on another one, from step 1 of
   [Start Again on a New PC](#start-again-on-a-new-pc). If it opened your key of the secrets, that one is lost too: in
   the folder of your machines, see
   `nix --extra-experimental-features 'nix-command flakes' run path:.#secrets -- sync --help`.
3. Make what the server held worthless where it comes from: a token at its service, your password
   wherever else you use it, as on [your other machines](#when-somebody-saw-a-password-or-a-passphrase).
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

If someone got into a server in the cloud, never run `cloud mend`, which keeps what they may have left there. Do steps 2
and 3 of [A Server in the Cloud Restarted, and Not by You](#a-server-in-the-cloud-restarted-and-not-by-you), take your
files out as the end of that section says if they are nowhere else, delete the server and every copy of its disk, then
do what is above for one that was stolen.

If someone got into a server at home, never run `installer repair`, which keeps it too. Until step 4 ends, start the
server from the stick of the ISO alone: its disks still start their system.

1. Do steps 1 and 2 of [Give a Server a New SSH Key](#give-a-server-a-new-ssh-key-or-mend-one-that-does-not-start). Take
   no file from the server: those of your folder are the good ones.
2. In the settings of the firmware, restore the factory keys, also when Secure Boot is off: who was
   `root` can turn it off, and add keys. Then delete the Platform Key (PK) alone, as step 3 of
   [Install](#install) says.
3. Start from the stick, and run `installer open`, with the recovery passphrase at hand. Copy out the
   files you need: documents, never a program or a script. Then unplug the disk that you copied them to.
4. Run `installer install <name of the host>`, which erases the disks, with a new password. Do what its
   last screen says, in the folder of step 1.
5. Only then write the new value of each secret in its file, and update the server. Then
   [copy your folder](#copy-your-folder-to-a-stick) again, and delete the older copies.

## When Somebody Saw a Password or a Passphrase

A machine has two: the password, for its screen and for `sudo`, and the passphrase of its disks. Change the
one that they saw, on each machine where you use it. If they may have used it already, a new one does not put them
out: for a server first read [this](#a-server-is-stolen-or-someone-got-into-it); from a workstation
copy your files out, and [install it](#install) again.

On a workstation do all of it on a text console, by Ctrl+Alt+F2, where you log in: its keys type as at each start, which
in the desktop they may not. Ctrl+Alt+F1 brings the desktop back.

### Somebody Saw My Password

You need the old password. If you forgot it, a server takes a new one
[at home](#give-a-server-a-new-ssh-key-or-mend-one-that-does-not-start) or
[in the cloud](#give-a-server-in-the-cloud-a-new-ssh-key-or-mend-one-that-does-not-start) in
another way. Start a workstation from the stick of the ISO, with Secure Boot off, and load the layout of its
keys, as `loadkeys it` does. Type `cryptsetup open /dev/disk/by-partlabel/disk-main-system system`, then
`mount --mkdir --options subvol=@persist /dev/mapper/system /mnt`. Do steps 2 to 4 in `/mnt/passwords`, and restart.

1. For a server, enter it from your PC by `ssh <person>@<address>`. `<person>` is your login name on that machine. Become
   `root`, by the old password, and leave this terminal open until the last step: while it is, no mistake shuts you out:

   ```bash
   sudo -i
   ```

2. Enter the folder of the passwords. What you write there from now on is for `root` alone:

   ```bash
   cd /persist/passwords && umask 077
   ```

3. Write the new password beside the old one. You do not see it as you type. For a server in the cloud take 15
   characters or more, which nothing here checks: its console is a page of the Internet, where nothing stops who guesses.
   On its own screen a server types as a US keyboard: of yours, only the keys of `bcdefghijklnrtuv` are surely the same:

   ```bash
   mkpasswd -m yescrypt > .new
   ```

4. Type it again. Only the same one takes the place of the old. If the last line is not `written`, go back to step 3:

   ```bash
   mkpasswd -S "$(cut -d$ -f1-4 .new)" | grep -qxFf .new && sync .new && mv .new <person> && sync . && echo written
   ```

5. Until now the machine takes the old one. Make it take the new, with no restart:

   ```bash
   systemctl restart userborn
   ```

6. Try it in a second terminal: on a workstation press Ctrl+Alt+F3, and log in; enter a server again. Then type this,
   which takes the new one and says nothing more. If it is refused, go back to step 3, in the first terminal:

   ```bash
   sudo -k true
   ```

7. Only now type `exit` in both, until they close.

If the machine goes off or the connection falls before the end, one of the two passwords works, never none: begin again
from step 1 with it.

### Somebody Saw the Passphrase of the Disks

It is the one that a workstation asks at each start, and that a server at home asks when its stick is gone. A copy made
before of a disk opens with the old one for ever, and an SSD may keep a trace that who takes it apart can read. So for a
server in the cloud, whose disk others can copy, do not change it: copy your files out,
[install another](#install-a-server-in-the-cloud), then delete the old one with each copy of its disk.

1. Write the new one on paper. For a workstation use letters with no accent, digits and spaces alone, since a start may not
   take the other keys: 15 letters and digits or more, or the first 20 letters of what this prints, without the hyphens.
   For a server take it whole, as its programs want that form:

   ```bash
   head -c 4096 /dev/urandom | tr -dc cbdefghijklnrtuv | head -c 64 | fold -w 8 | paste -sd -
   ```

2. List the disks that it opens. Each line is a `<disk>` of the next steps, and one that you leave out still opens with the
   old one. So does one that is out: do all this again once it is back:

   ```bash
   sudo blkid -t TYPE=crypto_LUKS -o device
   ```

3. See that you have another way in, for the slip that nobody finds. On a server `monad-disks status` says `stick: whole`; if
   not, first make [another](#the-key-stick-of-a-server-breaks-or-is-lost). On a workstation each disk
   has a recovery key: type it from its paper, with the hyphens. It is well when it ends with `Command successful.`

   ```bash
   sudo cryptsetup -v open --test-passphrase -T 1 <disk>
   ```

   If it is not, or if they saw that paper, this makes a new one, by the passphrase, and the old one opens the disk no
   more. Write it on paper, and try it as above. Do not go on without one that opens:

   ```bash
   sudo systemd-cryptenroll --wipe-slot=recovery --recovery-key <disk>
   ```

4. For each disk type the old one, which is the passphrase that they saw and never the recovery key, then the new one
   twice: on a server paste it from step 1. A power cut leaves a disk that one of the two opens:

   ```bash
   sudo cryptsetup -v luksChangeKey <disk>
   ```

5. For each disk try both by the first command of step 3. The new one, from your paper, ends with `Command successful.` If
   not, do step 4 again with what you typed there as the old one; if you do not know it, `sudo cryptsetup luksAddKey <disk>`
   takes the recovery key, then the new one. The old one says `No key available`: if it opens, do step 4 again with it,
   then make a new recovery key as in step 3.

6. Type `exit`, or close the terminal: it may still show what is on your paper. The stick of a server still opens it. On
   its own screen a server types as a US keyboard: the hyphen is the key after the 0.

## Read the Files of a Server That Does Not Start

Start its PC, or another one with its disks, from the stick, and run `installer open`: it asks for
the recovery passphrase, writes nothing on those disks, and says how to copy files to a USB disk.

## Take the Keys of monadOS Out of the Firmware

Have the BitLocker recovery key at hand. monadOS then starts with Secure Boot off only.

1. On monadOS, with the network on, run
   `sudo nix run nixpkgs#sbctl -- reset --partial db --cert-files /persist/keys/sbctl/keys/db/db.pem`, then
   `sudo nix run nixpkgs#sbctl -- reset --partial KEK --cert-files /persist/keys/sbctl/keys/KEK/KEK.pem`. The keys of the maker and of
   Microsoft stay, the KEK 2023 that the installer may have added too.
2. Run `cmp --ignore-initial=4 /sys/firmware/efi/efivars/db{,Default}-*`. If it prints
   nothing, restore the factory keys in the settings of the firmware: the PK of the maker
   comes back. Otherwise leave them: Windows may need a key that they lack.
