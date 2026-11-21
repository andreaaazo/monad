<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

<h1 align="center">
   <img src="https://github.com/andreaaazo/monad/blob/main/assets/logo/lockup-horizontal/png/monad_lockup-h_full-colour_on-paper_4096.png" width="200px">
   <br>
   <br>
    Monad
   <br>
   <h4 align="center">
Personal Platform. This is the way.
   </h4>
</h1>

<p align="center">
  <a href="#introduction">Introduction</a>
</p>

---

## Introduction

### Purpose

Monad is a personal and centralized platform for daily-use, built to last for life. It is designed to keep every device aligned through a single deterministic source of
truth. It eliminates personal configuration drift by making each system
explicit, reviewable, reproducible, and reversible, allowing new and existing
machines to converge on the same coherent environment and behaviour. It completely avoids
vendor lock-in and most important keeping personal data totally isolated in a
dedicated ecosystem, self-hosted, separated from third-party infrastructure and
the public internet.

It features:

- Personal Nix Operating System for all types of machines
- Homelab server
- Front-end server
- iOS App for Cooking
- iOS App for Workout

### Design Characteristics

These characteristics define the decisions taken for the configuration of the platform. They are used to evaluate every decision making.

```csv
Fast,Extreme,Minimal,Up-to-date,New,Essential,Indispensable,Private,Protected,Secure,Cutting-edge,Agnostic,Modular,Bloat-free,Declarative,Reproducible,Deterministic,Immutable,Resilient,Reversible,Optimized,Lightweight,Transparent,Verifiable,Rigorous,Rational,Orthogonal
```

### Project Structure

At first glance this repo might seem over-engineered, but every abstraction is
entirely intentional, engineered for ultra-scalability. It is purposefully
architected to be a rock-solid, completely framework agnostic, and
scalable project for last for decades. It guarantees an architecture that
remains effortlessly modifiable, intuitive to use and ready for the future. It follows a modular monolith structure in vertical slices.

Every module inside the repo:

- tools/checks
- tools/monad-yamlfmt
- tools/commits

**Taskfile (a.k.a., Task)**:
Exposes the public command interface for developers at module and project levels.

**mise-en-place (a.k.a., Mise)**:
Installs and manages pinned versions of development tools.

**cz-git**:
Interactive prompts for developers to write consistent commit messages.

**Renovate**:
To manage dependencies versions upgrade.

## HomeLab

### Introduction

To keep data synched between machines, and reach total machine agnosticism, we
need a server to save the state. We can use some UGREEN NAS or Synology NAS but they
are "proprietary" with a lot of lock-in drawbacks:

- Expensive respect to the hardware
- Proprietary software and apps with complete lock-in (no Nextcloud, no Docker,
  no customizability)

Another solution is a TrueNAS or another Open-Source NAS software. This is
a better solution than the previous one, but still is software-dependent.

The way is to create a NixOS configuration for a custom-built HomeLab, with the
same (if even better) features than every other previous solution. It respects
persistence between machines, and makes it easier to migrate to another HomeLab
in the future. The only drawback is the configuration itself.

### Features

The HomeLab features:

- Nextcloud Backend - File sharing and media storage
- Docker - Running/Saving containers
- Syncthing - File synchronization
- Minecraft Server with a lot of mods in it.
- Obsidian Server to handle real-time synchronization (synchting?)
- Calendar
- Jenkins to run self-made CI/CD
- ForgeIO to host custom Git repos
- Bitwarden to store passwords
- Local AI to handle Obsidian autocompletion AI
- Backend server for Workout app
- PDFMathTranslate-next for STEM PDF local translation, maybe with local AI
  model Hy-MT2-7B Q8_0 or 30B model? (Ollama integration possible)

> Syncthing stores every file on all the machines, so we have the same file
> across all the machines. Be aware that big files need to go directly in the
> server

## Workout App

App to log gym and swimming workouts.

### Features

It features:

- History graph of every exercise
- Every single exercise with video/foto like Hevy
- Log based on RPE, machine brand, reps, rest time
- Self hosted data on homelab
- Every machine placement (e.g. seat position)
- Machine serial number with correct calculation of weights (e.g. 2:1 ratio cable).
- Kg/lbs conversion
- Previous kg session with weight overload, and previous reps done respect to the target
- Isolation exercises respect to multiarticular exercises
- Add default weight (e.g. bar 20kg, smith machine bar 11.3kg)
- Show the difference weight from last session exercise to this session exercise

## Operating System

### Configuration

#### Tailored Build

- Target Architecture: Specific `gcc.arch` and `gcc.tune` for CPU (e.g.,
  `alderlake`).
- Global Optimization: Use `impureUseNativeOptimizations` to force
  hardware-specific instructions, `-O3`, and `-march=native` flags.

#### Kernel & CPU

- Custom Kernel: Use `linuxPackages_cachyos` for ultra-low latency and the BORE
  scheduler.
- Microcode: Enable `hardware.cpu.intel.updateMicrocode` for the latest hardware
  fixes.
- Kernel Params: Inject `intel_pstate=active` to let Intel optimally manage
  C-States.

#### Graphics & NVIDIA

- Base Driver: Set `services.xserver.videoDrivers` to `"nvidia"`.
- Open-Source Modules: Enable `hardware.nvidia.open` (crucial for eliminating
  Wayland glitches).
- Beta Driver: Use `config.boot.kernelPackages.nvidiaPackages.beta` for the
  latest features.
- Power Management Disabled: Set `enable` and `finegrained` to false to prevent
  GPU wake-up latency.
- Bloat-Free: Set `nvidiaSettings` to false to remove the outdated X11 GUI
  control panel.
- Modprobe Tweaks: Add `NVreg_UsePageAttributeTable=1` (maximizes CPU-to-VRAM
  throughput) and `NVreg_EnablePCIeGen3=1` (forces max PCIe bus speed).
- Intel Hardware Acceleration: Add `intel-media-driver` to
  `hardware.graphics.extraPackages`.

#### Boot & Base System

- Instant Boot: Enable `boot.initrd.systemd.enable` to use systemd in initrd,
  bypassing slow Bash scripts.
- Zero Bloat: Strip all default NixOS packages and disable the legacy `xterm`.

#### Network

- TCP Congestion Control: Use Google's `bbr` algorithm.
- Qdisc: Set the default queue discipline to `fq`.
- Extended Buffers (Gigabit+): Increase kernel parameters `rmem_max`,
  `wmem_max`, `tcp_rmem`, and `tcp_wmem` to `16777216` to instantly saturate
  fiber connections.

#### Filesystem, RAM & I/O

- ZRAM Swap: Enable `zstd` compression to completely avoid swapping to the
  physical disk.
- Mount Options (Extreme NVMe): Add `noatime`, `nodiratime`, and `discard=async`
  to `fileSystems."/"` to preserve SSD lifespan and minimize I/O overhead.
- Volatile Logs: Configure journald with `Storage=volatile` to keep logs
  exclusively in RAM.

#### Audio

- Real-Time Priority: Enable `security.rtkit.enable` to grant maximum processing
  priority to audio daemons.
- Pipewire Stack: Enable `pipewire` alongside `alsa`, `pulse`, and the
  `wireplumber` session manager.

#### Hyprland

- Direct Scanout: Use `render { direct_scanout = true }` to allow fullscreen
  games/videos to bypass the compositor and communicate directly with the GPU.

### Status Bar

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

### Bootloader

Automatic discovery on others NVME's on the bootloader, so we can select the OS
to boot from different NVME's. E.g. NVME1: Windows NVME2: Linux Let Linux
discover the other NVME too, so you can choose the boot point directly on Linux
and not on the BIOS Bootloader.

> This can be achieved only with GRUB Bootloader
