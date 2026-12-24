# The words of the signed route

### 1. Evidence: `evidence.html`, light and dark, 1440 × 900 (whole page and first view) and 390 × 844

- Name of the site: Monad. Navigation: Work, Notes, CV.
- Title: monados asks for the disk passphrase in half the time
- Byline (secondary): Andrea Zorzi, 14 December 2026
- Opening (may be Literata): An encrypted computer starts twice: once for the machine, and once for the person who types the passphrase. We measured the wait before the second one.
- Result: 7.34 s with monados, 15 s with the NixOS default. Median, from the power on to the passphrase on the screen. 3 boots each.
- Section "What was measured": The time goes from the power on to the passphrase of the disk on the screen. The machine is virtual, with UEFI and two processors, and its graphics card has its driver outside the initrd, as on a real machine. The first disk image to start, the initrd, therefore cannot use the card.
- Section "What this does not say": GRUB is not started: its menu waits for 2 s more. This is not the time to a usable desktop, and a real machine adds the time of its own firmware. Judgement (may be Literata): Read it as a comparison between two systems on one machine, not as the speed of yours.
- Section "Where monados is slower": Paragraph: A default is rarely wrong everywhere. By cable, the first name after a silence takes longer, and so does a clock that is one hour wrong. In exchange a false clock on the network is refused, and an upload to a far server is faster.
- Table, "Network by cable": columns Measure, NixOS default, monados.
  - Name looked up after 20 s of silence, median | 35 ms | 83 ms
  - Name looked up right after another, median | 22 ms | 23 ms
  - Clock one hour ahead, right after, median | 0.34 s | 5.26 s
  - False clock on the network refused | no | yes
  - Upload to a far server, median | 119 Mbit/s | 273 Mbit/s
  - Under it: Samples: 5 silences, 10 names in a row, 3 clocks, 3 uploads, 1 false clock.
- Section "Run it again": the command `task bench:boot` (code), and the versions: Linux 6.18.68, NixOS 27.05.20261215.0e38b80, Plymouth 26.134.222. Kept in the entry of 14 December 2026, commit `dca72a4411ff`.
- Link: Read the script of the benchmark
- Footer (secondary): Monad, AGPL-3.0-or-later

### 2. Brand: `brand.html`, dark, 1440 × 900 (first view and whole page) and 390 × 844

- Monad. Navigation: Work, Notes, CV.
- What rises: Controlled Performance
- Line: Complex ideas engineered with critical problem solving and precision into complete, verifiable and performant systems.
- Then the work: monados, "A NixOS system for one owner, whose speed is measured against the default of NixOS."; Armorer, "The design system of Monad: colour, type, layout and interaction decided once, and checked."; Boot benchmark, "Disk passphrase on the screen after 7.34 s, against 15 s with the NixOS default. Median of 3 boots each, in a virtual machine."

### 3. Product: `product.html`, light and dark, 1440 × 900, and 390 × 844 light

A list with its settings, at its worst: hover, focus on one row while another is chosen, a row that cannot load.

- Title of the screen: Benchmarks. Task: Choose the run to compare
- Rows: name, what it measures, date, commit:
  - Audio | Wait for the sound card after a silence | 14 December 2026 | `c1e4c3883542`
  - Boot (chosen) | Passphrase of the disk on the screen | 14 December 2026 | `dca72a4411ff`
  - Disks (focused by the keyboard) | Space, reading and writing, by kind of disk | 17 December 2026 | `9bd173202ea6`
  - Memory (cannot load) | Reads of a program larger than the memory | 19 December 2026 | "Not loaded: the file of this run was not found." Action: Try again
  - Network | Names, clocks and transfers, by cable and by Wi-Fi | 23 December 2026 | `9ed757370ff2`
- Settings: "Compare with": NixOS default (chosen), Entry before. "Show": Every measure (chosen), Differences of at least 10%. "Unit of time": Seconds (chosen), Milliseconds (disabled: Boot has only seconds).
- The chosen run, in the panel: Boot. 7.34 s monados, 15 s NixOS default. Median of 3 boots each.
- Actions: Compare the run (primary), Copy the result (secondary).

### 4. CV: `cv.html` to `cv.pdf`, A4, light, tagged

One page; a second only if the route proves it needs one. Everything read at 12 pt (16 CSS px). No contact, no school, no employer, no date of birth: the owner adds them. Where they go, one line in secondary text, 9 pt at least: "Experience, education and contacts are added by the owner."

- Andrea Zorzi. Line: Complex ideas engineered with critical problem solving and precision into complete, verifiable and performant systems.
- Selected work, from November 2026:
  - monados. A NixOS system for one owner, with an encrypted disk and a root that is empty again at each boot. Five benchmarks compare it with the defaults: audio, boot, disks, memory, network. Results: disk passphrase on the screen after 7.34 s, against 15 s (median, 3 boots each, virtual machine); upload to a far server by cable at 273 Mbit/s, against 119 Mbit/s (median, 3 uploads, simulated line); space of the programs on disk 209 MiB, against 400 MiB (median, 3 runs, virtual machine).
  - Armorer. The design system of Monad. Every colour pair is measured with APCA before it is used; 87 pairs of the page of the colours in use, 0 failing.
  - Monad. One public repository, under the AGPL-3.0-or-later. Each change passes the same checks: formats, lints, licences, locked tools and tests.
- Where monados is slower: Names looked up after 20 s of silence take 83 ms, against 35 ms. (median, 5 silences, simulated line)

### 5. Slide: `slide.html`, light, 1920 × 1080, seen at 1280 × 720

- Claim: The disk passphrase is on the screen in half the time
- 7.34 s monados, 15 s NixOS default. Median, 3 boots each.
- Virtual machine with UEFI. GRUB is not started: its menu waits for 2 s more.
- Foot: Monad, `task bench:boot`, 14 December 2026

### 6. Cover: `cover.html`, dark, 1200 × 630, seen at 390 wide

- monados asks for the disk passphrase in half the time. If the route needs it: 7.34 s, against 15 s. Every word at 56 px at least; Monad may be the only name.
