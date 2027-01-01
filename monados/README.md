<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

<h1 align="center">
   monadOS
   <br>
   <h4 align="center">
Personal NixOS infrastructure by Andrea Zorzi.
   </h4>
</h1>

<p align="center">
  <a href="#introduction">Introduction</a> •
  <a href="#update-a-server">Update a Server</a>
</p>

---

## Introduction

### Design Characteristics

These characteristics define the decision framework used for the design of the
repo. They define the practical constraints used to evaluate every change in
every configuration.

```csv
Fast,Extreme,Minimal,Up-to-date,New,Essential,Indispensable,Private,Protected,Secure,Cutting-edge,Agnostic,Modular,Bloat-free,Declarative,Reproducible,Deterministic,Immutable,Resilient,Reversible,Optimized,Lightweight,Transparent,Verifiable,Rigorous,Rational,Orthogonal
```

### It Asks Only What It Cannot Know

monadOS reads by itself what a machine can tell: its processor, its memory, its
graphics card, its disks. It asks only what no machine can know, and tunes
itself with the answer: faster, more precise, lighter.

A disk shows its size, never what you will keep on it. So on a workstation
monadOS asks, and treats each content in its own way:

| What you keep on it                | What changes                                                     |
| ---------------------------------- | ---------------------------------------------------------------- |
| Virtual machines and databases     | A write changes the file in place, so an image does not scatter  |
| Games, media, archives and backups | No compression, so the processor has nothing to unpack           |
| Local AI models                    | Compressed on a SATA or USB SSD, left as they are on other disks |

For virtual machines the proof is a number: the
[benchmark of the disks](docs/benchmarks/disks.md) counts the pieces an image
breaks into, before and after. A new option is measured on its most common
cases, so that none comes in and then proves useless.

### Tools

- `flake` oriented
- `flakes-parts` to handle flakes
- HomeLab binary cache to get the custom CachyOS kernel
- `cachix` to get build cache
- `disko` for disks
- `home-manager` to handle user configurations
- `impermanence` to handle ephfimer root
- `sops-nix` to handle secrets

#### Operating System

##### Specs

###### Tailored Build

- For a workstation only: a server names no processor.
- Target Architecture: Specific `gcc.arch` and `gcc.tune` for CPU (e.g.,
  `alderlake`).
- Global Optimization: Use `impureUseNativeOptimizations` to force
  hardware-specific instructions, `-O3`, and `-march=native` flags.

###### Kernel & CPU

- Custom Kernel: Use the CachyOS kernel built by the HomeLab, for ultra-low
  latency and the BORE scheduler.
- Process Tuning: `ananicy-cpp` rules for automatic CPU scheduling and process priority assignment.
- Microcode: Enable `hardware.cpu.intel.updateMicrocode` for the latest hardware fixes.
- Kernel Params: Inject `intel_pstate=active` to let Intel optimally manage C-States.

###### Graphics & NVIDIA

- Base Driver: Set `services.xserver.videoDrivers` to `"nvidia"`.
- Open-Source Modules: Enable `hardware.nvidia.open` (crucial for eliminating
  Wayland glitches).
- Beta Driver: Use `config.boot.kernelPackages.nvidiaPackages.beta` for the
  latest features.
- Power Management: Set `enable` to false, and `finegrained` to true only on a
  notebook with a GTX 16, MX450, MX550 or T series card beside an Intel or AMD
  one, so that the idle card turns off.
- Bloat-Free: Set `nvidiaSettings` to false to remove the outdated X11 GUI
  control panel.
- Modprobe Tweaks: Add `NVreg_UsePageAttributeTable=1` (maximizes CPU-to-VRAM
  throughput) and `NVreg_EnablePCIeGen3=1` (forces max PCIe bus speed).
- Intel Hardware Acceleration: Add `intel-media-driver` to
  `hardware.graphics.extraPackages`.

###### Boot & Base System

- Instant Boot: Enable `boot.initrd.systemd.enable` to use systemd in initrd,
  bypassing slow Bash scripts.
- Zero Bloat: Strip all default NixOS packages and disable the legacy `xterm`.
- Secure Boot: install and run with Secure Boot on, through every update, on any
  UEFI PC that allows it, by the written steps of
  [`installer/README.md`](installer/README.md).
- Windows on the same PC keeps Secure Boot on, and stays a choice of the boot
  menu.

###### Network

- TCP Congestion Control: Use Google's `bbr` algorithm.
- Extended Buffers (Gigabit+): Increase the maximum of `tcp_wmem` to
  `16777216` to saturate fiber connections when sending.

###### Filesystem, RAM & I/O

- ZRAM Swap: Enable `zstd` compression to completely avoid swapping to the
  physical disk.
- Mount Options (Extreme NVMe): Add `noatime`, `nodiratime`, and `discard=async`
  to `fileSystems."/"` to preserve SSD lifespan and minimize I/O overhead.
  In the cloud, no `discard`: a copy of the disk would tell which space is free.

###### Server disks

- Every server hardware, one disk or many, of any kind; a disk added joins.
- One dead disk loses nothing, and stops nothing while it runs.
- A corrupted block is never returned.
- The home server is back alone after a reboot; a disk taken out reads as noise.
- The most speed, then the most space, each measured.

###### Server

- Installed from the ISO by its owner; from then on, worked on from another machine.
- Only its owner gets in, by key; nothing else listens.
- Back alone after a power cut, from any of its disks.
- An update that shuts the owner out undoes itself.
- Nothing it does not use, and a service adds without changing the base.
- Any x86_64 machine by UEFI with 2 threads, 4 GB of memory and 40 GB of disk or
  more: the role names none of its parts, and one that changes does not stop it.
- All of its hardware under load, next to nothing at rest, each measured.

###### Cloud

- A machine of any provider with a screen console, on x86_64 with 2 GB of memory and
  40 GB of disk, by UEFI or BIOS, is a host with only its data: a new provider is no
  code.
- Installed from the owner's PC, with no ISO and no USB stick.
- From its first start one port answers the Internet, to the keys its host names.
- A copy of its disk alone opens none of its data: after a restart it waits for its
  owner, who unlocks it from the provider's console.

###### Audio

- Real-Time Priority: Enable `security.rtkit.enable` to grant maximum processing
  priority to audio daemons.
- Pipewire Stack: Enable `pipewire` alongside `alsa`, `pulse`, and the
  `wireplumber` session manager.

###### Hyprland

- Direct Scanout: Use `render { direct_scanout = true }` to allow fullscreen
  games/videos to bypass the compositor and communicate directly with the GPU.

##### Profiles

Three switchable profiles built with NixOS `specialisation`. Each profile also
selects its own kernel:

- Gaming: CachyOS kernel, tuned for games.
- Study: Stock Linux kernel with tweaks for ultra efficiency and maximum battery
  saving.
- Performance: CachyOS kernel, tuned for intensive workloads.

##### Status Bar

It features:

- Clock and timer (useful for work sessions)
- System resource monitor (CPU, RAM, Disk usage, GPU, Network speed)
- Music player integration (show current track, artist, ...)
- Monitor background processes and services
- Workspace management (see current workspace, and see only operatives
  workspaces with smth in it)
- Maybe buttons to select mode (gaming, work, ..., IDK?)
- Keyboards macros (e.g. Works. 2: Spotify, Works. 1 Kitty, eccc..)
- Notify unusued programs/apps for the last 7 days (better app management) ->
  expandable to automatic app deletion after 7 days of inactivity
- See current audio, video performance (quality, bits, ecc...)
- VPN to connect (e.g. automatic Cisco or profile to connect to ETH servers.),
  also custom free VPN to mask identity
- Current WPM of typing real time with some animations when the number goes higher. Maybe with also spellchecker (like Monkeytype). Maybe with delay so i can see the number when i stop typing
- Pomodoro timer with statistics (see Focus Timer), and automatic break screen saver and so on.

##### Bootloader

Automatic discovery on others NVME's on the bootloader, so we can select the OS
to boot from different NVME's. E.g. NVME1: Windows NVME2: Linux Let Linux
discover the other NVME too, so you can choose the boot point directly on Linux
and not on the BIOS Bootloader.

##### List of other things

- Automatic Claude/Codex in sandboxed environment directly in OS (see Omarchy)
- Automatic layout of each keyboard, USB or Bluetooth, by its name (e.g. Keyboard
  1 is US, Keyboard 2 is CH). Keyboard 2 writes in CH as soon as it connects.
- Minecraft installed with already custom server (that is in Homelab), mods, and
  everything already set up.
- Cheat sheet for every program: hyprland, kitty, vim, minecraft, obsidian, zen
  browser, ... (eg. keybindings, how to initial set up)
- Face-recognition log in
- Bitwarden to store the passwords
- Automatic NPU CPU component detection and tell when utilize it, how to use it?
- Use custom webapps (like Omarchy) instead of using internet browser for
  Instagram, and so on...
- Theme switcher between custom theme and "Oil paintings theme" featuring
  (Friedrich Caspar: Incubo and Monaco solo)
- Automatic Keybind to stop input for cleaning
- Develop and maintain custom version of impermanence module from nix-community (2 years unmaintained). So we can fix the erorr in the PRs.
- Custom airdrop like LocalSend but native implementation for Apple devices.
- Custom Codec to get maximum possibile audio quality (integrated also with custom Dolby Atmos) for AirPods (expandable to all apple products).
- Game streaming like Steam: the server runs the videogame, and another machine
  sees the stream and plays it. Or run it directly on the machine (by choice).

##### Obsidian

Main core of note taking and eveything written centralized. Plugins needed:

- `PDF++` to handling better PDF
- `Templater` to automatically template the pages
- `Dataview` for metadata and linking. Absolute need.
- `Linter` to lint all the files in the vault (can be replaced with custom
  linter)
- `Tasks` for task managment and recurrent tasks (maybe)
- `Extended Code Highlight` for extensive code highlighting (e.g. nix)
- `Metadata Menu` for better metadata managment

###### Settings

Default settings for now.

###### Custom plugins

**AI Autocompletion**: We need a custom plugin to autocompletion with local
AI/paid AI to autocomplete phrases, or help during the writing.

**Spellcheck**: Custom plugin to manage spellchecking error with automatic
language detection, and propose substitutions (like Grammarly).

**Formatter and linter**: Custom plugin for formatting and linting the markdown.

**AI Integration**: Custom plugin to manage the vault with AI, suggestion of changes first needed to approve to change the text, if not approved text won't be modified. Workflows for eg. skills. Explanations recalling notes. Suggestion of connections between notes.

##### Audio Settings

The audio is took from the Dolby Audio of my proart (disabling dynamical modules
so that the system is LTI). We use a Sine-Sweep as our input (x(t)), and we
record the output (y(t)). Using the Theory of Signals we extrapolate the Impulse
response: y(t) = x(t) * h(t) -> Y(s) = X(s)H(s)

H(s) = Y(s)/X(s) (our impulse reponse)

Then in Linux we use `easyeffects` with the convolver (to do the operation
x(t) * h(t)) with our recorded impulse reponse `H(s)` to mimic byte-per-byte
Dolby Audio algorithm. Then we add the dynamic modules in `easyeffects` that we
disabled in Dolby Audio.

## Update a Server

A new version runs at once, but the server keeps it only after two yes from you: one while it
runs, one after a restart. Without them the server goes back alone to the version before. Only
the programs go back: your data stay as the new version left them.

The server does not say that a new version waits, and one may close a hole that a device of your
home could use. Let GitHub tell you: on the page of
[andreaaazo/monad](https://github.com/andreaaazo/monad), open "Watch". "All Activity" is enough.
With "Custom", tick "Releases", and leave the rest as it is. A mail comes only if your
[settings](https://github.com/settings/notifications) send one for what you watch: update soon
after it.

You need a server that is on, a PC with an Intel or AMD processor, Linux and
[Nix](https://nixos.org/download), and on the PC the folder of your machines and a key that
enters the server. In each command, put your own words in place of these:

| Word        | What it is                                                                                                                 |
| ----------- | -------------------------------------------------------------------------------------------------------------------------- |
| `<folder>`  | the folder of your machines, the one with `flake.nix`: `/persist/monad` on a PC with monadOS, or as `~/machines` elsewhere |
| `<host>`    | the name of the server: its folder in `hosts/`                                                                             |
| `<person>`  | your name on the server                                                                                                    |
| `<address>` | the address of the server in your network, as your router lists it                                                         |

Open a terminal on the PC, and type one command at a time.

1. Enter the folder. The next commands work only from there:

   ```bash
   cd <folder>
   ```

2. On a PC without monadOS, get `nh`, the program that updates. This holds until you close the
   terminal:

   ```bash
   export NIX_CONFIG='extra-experimental-features = nix-command flakes'
   ```

   ```bash
   nix shell 'path:.#nixosConfigurations.<host>.pkgs.nh'
   ```

3. Only for a PC that never entered this server: the next command shows an identity, `SHA256:` and
   43 characters, and asks whether to go on. Answer `yes` only if the screen of the server shows
   the same one.

4. Try the newest version. The command writes in `flake.lock` which one it is, for all your
   machines, and takes what you changed in the folder too. You see what changes, then you type your
   password of the server. Near the end the server says that the version runs, and that
   `nh os switch` comes next:

   ```bash
   nh os test --update path:. --hostname <host> --build-host <person>@<address> --target-host <person>@<address>
   ```

5. Say yes, within ten minutes, with nothing changed in the folder: the server refuses a version
   that it did not try. The command ends with the one that restarts the server, which is not for the PC:

   ```bash
   nh os switch path:. --hostname <host> --build-host <person>@<address> --target-host <person>@<address>
   ```

6. Enter the server. It greets you with the next command, now and each time that one is left:

   ```bash
   ssh <person>@<address>
   ```

7. Restart it, when it can stop for some minutes. A server in the cloud then waits, as after each
   start, for the passphrase of its disk, on its console on the page of the provider: the ten minutes of
   step 8 count from there. First look at the start of the line: it names the server, or the command
   restarts your PC:

   ```bash
   sudo systemctl reboot
   ```

8. Within ten minutes of its return, enter again, and type the command of the greeting, which
   holds the `<version>`:

   ```bash
   ssh <person>@<address>
   ```

   ```bash
   sudo monad-boot confirm <version>
   ```

   It answers that the version is written for good. The update is over.

A server in the cloud goes back with no restart. Its button is on the page of the provider.

### When Something Goes Wrong

| What you see                                                              | What it means, and what to do                                                                                                                                                                                                                                                                                                                                 |
| ------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| The PC goes off, or the network falls                                     | The server needs no PC to go back. Enter it, and read the greeting, as below.                                                                                                                                                                                                                                                                                 |
| Your PC is lost, or broken                                                | With the copy of your folder and another PC, [start again there](installer/README.md#start-again-on-a-new-pc). Until then enter with your second key from any computer: [the server updates itself](installer/README.md#update-a-server-without-your-pc).                                                                                                     |
| After a power cut the PC says `file is not a database` or `file is empty` | Nix lost what it had just written. On the PC type `rm -rf ~/.cache/nix`, then `sudo -i nix-collect-garbage --option keep-derivations false`, and start again from the first step.                                                                                                                                                                             |
| After a power cut the PC says `Could not parse` and names `flake.lock`    | The file is empty. In the folder type `rm flake.lock`, then start again from the first step, which writes it with the newest version.                                                                                                                                                                                                                         |
| The first command that uses Nix on the server says nothing for a while    | After a power cut the server first deletes what no version uses, which the cut may have left half written: some seconds, some minutes with a hard disk or a disk that is out. Wait: it goes on by itself.                                                                                                                                                     |
| The greeting names `nix-leftovers.service`                                | After a power cut a version is not whole, or a disk is out. The server works, but deletes nothing, and its disk fills. Type the `systemctl status` of the greeting: for a disk, connect it, and restart. Else go to [A Version That Is Not Whole](#a-version-that-is-not-whole).                                                                              |
| The greeting names `nh os switch`                                         | The new version runs, and waits for your first yes: leave the server, and type step 5 on the PC, whole; in a new terminal, steps 1 and 2 first. Never those three words alone: on a PC with monadOS they update the PC.                                                                                                                                       |
| The greeting says that a version did not stay                             | A part of it failed, or your yes came late: the server runs the one before. The command of the greeting shows why. To try again, start from the first step, which takes the newest version. To send only what you changed in the folder, on the version that works, bring `flake.lock` back to it. Type on the server `nixos-version --configuration-revision`. On a PC with monadOS where it prints the same, type in the folder `git restore flake.lock`. Else find on the page of the [releases](https://github.com/andreaaazo/monad/releases) the `<tag>` that ends with the first 12 letters of the answer, and type in the folder `nix --extra-experimental-features 'nix-command flakes' flake lock --override-input monad 'github:andreaaazo/monad/<tag>?dir=monados' path:.`. A fork has no releases: write there its address and, once the list of its commits shows it, the whole answer as `<tag>`. Then do the steps, with no `--update` in step 4. |
| After `type:` the greeting names another command with `sudo`              | It is the next step: type it on the server.                                                                                                                                                                                                                                                                                                                   |
| The greeting says that an older version runs                              | The newer one did not start, or this one was chosen in the menu. The next restart starts the newer one again: if it does not work, type the `confirm` that the greeting names, which keeps this one.                                                                                                                                                          |
| No line of the greeting ends with `type:`                                 | Nothing is left to do. If the update was not over, start again from the first step.                                                                                                                                                                                                                                                                           |
| A line of the greeting says `run` and a command                           | It is not of the update: a disk, a service or the clock has a fault, and the command shows or mends it.                                                                                                                                                                                                                                                       |
| A command ends with an error                                              | Its last lines say why. Enter the server, and do what the greeting says: the server refuses a version that broke a part of it, names that part, and goes back alone.                                                                                                                                                                                          |
| Step 5 ends in an error that says `nobody has tried it`                   | The folder changed after step 4, or the ten minutes passed and the server went back: type step 4 again, then step 5.                                                                                                                                                                                                                                          |
| The server restarts by itself                                             | At home, ten minutes passed without your yes, and it goes back: start again from the first step. In the cloud it goes back with no restart: type nothing on its console, and read [this](installer/README.md#a-server-in-the-cloud-restarted-and-not-by-you).                                                                                                 |
| The server does not answer after step 4                                   | The new version shuts you out. Wait: after ten minutes the server goes back by itself to the one before.                                                                                                                                                                                                                                                      |
| The server does not answer after the restart                              | In the cloud, look at its console: it may wait for the passphrase. Else wait an hour: a version that does not work gives way to the one before. Still nothing: turn the server off and on by its button, and it starts the one before.                                                                                                                        |

### A Version That Is Not Whole

On the server, `systemctl status nix-leftovers` names it; where a line ends with `>`, press the right arrow. Go in this
order:

1. Only if it says that the database of Nix does not read: on the server type
   `sudo mv /nix/var/nix/db /nix/var/nix/db-broken`, and no other command of Nix, which would take the system for
   something to delete. Then write the system again while the server is off:
   [at home](installer/README.md#give-a-server-a-new-ssh-key-or-mend-one-that-does-not-start), or
   [in the cloud](installer/README.md#give-a-server-in-the-cloud-a-new-ssh-key-or-mend-one-that-does-not-start). Go on
   from step 4, and at the end type `sudo rm -r /nix/var/nix/db-broken`.
2. On the PC follow [Update a Server](#update-a-server) to its end, with no `--update` in step 4. The version that runs
   comes back or, when your folder changed since, a new one takes its place.
3. On the server type `sudo nix-store --verify --check-contents --repair`, then `sudo systemctl reboot`.
4. Enter again. If the greeting still names `nix-leftovers.service`, look at the names again. Nothing brings back an older
   version: for each `system-<n>-link` type
   `sudo nix-env --profile /nix/var/nix/profiles/system --delete-generations <n>`, then restart. One in `monad-boot` goes
   with your next update: do it soon, since until then the server has no version to go back to.

## When Somebody Saw a Password or a Passphrase

A machine has two: the password, for its screen and for `sudo`, and the passphrase of its disks. Change the
one that they saw, on each machine where you use it. If they may have used it already, a new one does not put them
out: for a server first read [this](installer/README.md#a-server-is-stolen-or-someone-got-into-it); from a workstation
copy your files out, and [install it](installer/README.md#install) again.

On a workstation do all of it on a text console, by Ctrl+Alt+F2, where you log in: its keys type as at each start, which
in the desktop they may not. Ctrl+Alt+F1 brings the desktop back.

### Somebody Saw My Password

You need the old password. If you forgot it, a server takes a new one
[at home](installer/README.md#give-a-server-a-new-ssh-key-or-mend-one-that-does-not-start) or
[in the cloud](installer/README.md#give-a-server-in-the-cloud-a-new-ssh-key-or-mend-one-that-does-not-start) in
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
[install another](installer/README.md#install-a-server-in-the-cloud), then delete the old one with each copy of its disk.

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
   not, first make [another](installer/README.md#the-key-stick-of-a-server-breaks-or-is-lost). On a workstation each disk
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
