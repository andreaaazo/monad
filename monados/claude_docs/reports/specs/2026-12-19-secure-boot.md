<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Spec of Secure Boot, 2026-12-19

- Budget: 1700 words (the user decided, 2026-12-19)
- Skill: /pm-definisci
- Commit: a2a46b1

## Summary

- Problem: monadOS starts only with Secure Boot off; Windows on the same PC needs it on.
- Scope: first monadOS and Windows with Secure Boot on, on the owner's ASUS; an ISO that
  starts on a PC as shipped comes next.
- Riskiest assumption: every PC offers a written way to start monadOS with Secure Boot
  on, harming neither Windows nor its hardware.
- Level: full: a one-way door, a lasting change to what a PC starts.

## Problem

Secure Boot: the firmware starts only programs signed by a key it trusts; a PC as shipped
trusts Microsoft's keys and its maker's.

- Users: the owner, on the ASUS first; then anyone who downloads the ISO (interview).
- Today: the release says to start the ISO "with Secure Boot off"
  (`scripts/release/publish:108`); the pinned nixpkgs signs neither GRUB nor the ISO
  (`23bf3288`, verified); one design of GRUB with Secure Boot refused Windows (`boot.md`).
- Pain: Windows wants it on (interview); Battlefield 6 does not start without it (EA,
  verified). How often the person switches is unknown: the project keeps no usage data.
- The ASUS: Secure Boot on, Windows on another disk, Ubuntu through a first stage signed
  by Microsoft (`mokutil`, `efibootmgr`, `sbverify`, verified).
- Others: Ubuntu's first stage is signed by Microsoft, only for a legal organization
  (shim-review, verified); NixOS turns Secure Boot on only with keys of the owner (NixOS
  wiki, `limine.nix`, verified); Ventoy borrows a signed first stage and enrolls a key
  once per PC (ventoy.net, verified).
- Interview: why, "Windows wants it on" and "none in particular"; extra steps, "any, if
  written"; in a conflict, Secure Boot, the Windows entry, then the look (ADR 0024); who,
  "everyone".

## Press release and FAQ

**monadOS runs with Secure Boot on.** Whoever keeps Windows beside monadOS no longer
opens the firmware to switch. Install by the steps of the release, each written with what
the screen shows; from then on, updates and rollbacks start with Secure Boot on. "I play
on Windows and work on monadOS, and never open the firmware," says the owner.

- Must I change my firmware? Only where a written step says so, while installing; another
  undoes it.
- Will Windows start? Yes; with BitLocker, have its recovery key.
- What if my PC cannot? The installer says so before it erases anything.
- Internal: it costs a CI test of a PC as shipped; it risks a PC that no longer starts;
  it leaves out zero steps, as Ubuntu; it stops telling people to turn Secure Boot off.

## Goals and non-goals

- G1: monadOS installs and starts with Secure Boot on, through updates and rollbacks.
- G2: Windows keeps Secure Boot on, and stays a choice of monadOS's menu.
- G3: no PC is left worse.
- G4: the menu keeps its look.

| Non-goal | Why |
| --- | --- |
| Stop an attacker at the PC | not asked; `/security-analizza` |
| Zero steps, as Ubuntu | needs a legal organization |
| Trusting only the owner's keys | can brick a PC's cards |

## Success metrics

| Metric | Target | Guardrail | Measured by | Read |
| --- | --- | --- | --- | --- |
| Starts enforced | 100% of runs | `bench:boot` +1 s (proposed) | R12 (not measured) | each merge |
| Windows reports it on | Battlefield 6 starts | one BitLocker prompt | the owner | first ASUS install |
| PCs installed by the steps | every PC tried | each shows its firmware | ASUS, R12 | each release |

No data comes from other people's PCs (principle 16).

## Requirements

- R1, must, G1: given monadOS installed and Secure Boot on, it starts to the passphrase,
  and the firmware reports Secure Boot enforced.
- R2, must, G1: after an update, and from any generation of the menu, R1 holds with no
  step by the person.
- R3, must, G1: given a PC as shipped with Secure Boot on, a person who follows only the
  written steps ends with monadOS installed, Secure Boot on, and R1.
- R4, must, G3: once installed, the PC's firmware, cards and other systems still start;
  the steps ask for the BitLocker key before any step that may need it.
- R5, must, G3: given a firmware that cannot, the installer says so and what to do before
  any erase, and goes on with Secure Boot off only on a yes.
- R6, must, G3: a PC with Secure Boot off or absent installs and starts as today.
- R7, must, G2: Windows, on any disk, chosen in the firmware's menu, starts and reports
  Secure Boot on.
- R8, should, G2: the same from monadOS's menu.
- R9, must, G1: with Secure Boot on, what works today works: the three makers of graphics,
  hibernation, the passphrase and its splash, the "Firmware" entry.
- R10, must, G3: the ISO, by the written steps, opens the disks of a PC with Secure Boot
  on that does not start.
- R11, should, G1: on a PC as shipped with Secure Boot on, the ISO reaches the installer
  after one confirmation at most, with no setting of the firmware changed.
- R12, must, G1: at each merge, a machine whose firmware holds only the keys of a PC as
  shipped, Secure Boot enforced, is installed by the written steps, updated, rolled back,
  and starts each time; then R15 runs on it.
- R13, must, G1: no secret that makes a PC start a system is in the repo, the ISO, or
  readable by every user (principle 16; `/security-analizza`).
- R14, could, G4: the menu keeps its theme.
- R15, must, G3: a written step brings a PC back to what it started before monadOS;
  Microsoft's and the maker's keys stay in every case (To decide 1).
- R8 and R14 yield to R1 only when `/progetta` shows no design holds both (ADR 0024).
- Qualities: the ISO under 2 GiB, the limit of a GitHub release (`installer.md`).

## Scope

Drivers: Agnostic, any PC; Resilient, no PC left unable to start; Reversible (principle
17); Essential (principle 10). ADR 0024 is a constraint.

| Option | Agnostic | Resilient | Reversible |
| --- | --- | --- | --- |
| Status quo | games refuse (verified) | unchanged | nothing to undo |
| A: R11 a should | PCs with a written way (assumption) | if R4 holds | door 1, R15 |
| B: R11 a must | not with the third-party CA off (Ventoy), nor without CA 2023 (inferred) | others can revoke (inferred) | doors 1, 2 |

- Chosen: A, on the ASUS first: the least that tests the riskiest assumption. It loses
  to B on Agnostic, accepted since any written step is.
- Runner-up: B serves people who never open their firmware; it wins if a design meets R11
  at the cost of A.
- Door 1, one-way: installing leaves a change in what the PC will start that no rollback
  or removal undoes; on every PC installed it can stop the start, the cards or Windows.
  Taken on a written step that undoes it (R15).
- Door 2: a third party's revocation stops every PC at once.

## Conflicts

- C1: `boot.md` rejects lanzaboote because "the boot loader is GRUB", and `README.md`
  said the Windows entry needs GRUB; ADR 0024 puts the look last.
- C2: the open point of `boot.md`, Secure Boot or Windows: settled by R7 and R8.
- C3: `scripts/release/publish:108` against R3: rewritten by the change.
- C4: principle 16, the smallest trust: R4 keeps Microsoft's keys; `/security-analizza`.

## Risks

- The anti-cheat refuses the changed PC: metric 2.
- A firmware refuses the change, or drops it at an update: R12, the ASUS.
- NVIDIA's driver or hibernation refused with Secure Boot on (not verified): R9.
- Assumptions, riskiest first: every PC offers a way (R12, the ASUS); Windows and its
  anti-cheat accept it (`Confirm-SecureBootUEFI`, Battlefield 6); updates need no step
  (R12); switches are frequent (the owner counts one week).
- Kill criteria, by 2027-03-31 (proposed), at the first ASUS install: stop if Windows no
  longer reports Secure Boot on, a PC tried cannot show its firmware, or an update needs a
  step. The status quo stays.
- First user: the owner, on the ASUS, where it hurts.

## Proposed spec for README.md

Under "###### Boot & Base System", and the line "This can be achieved only with GRUB
Bootloader" of "##### Bootloader" dropped:

```markdown
- Secure Boot: install and run with Secure Boot on, through every update, on any
  UEFI PC that allows it, by the written steps of the release.
- Windows on the same PC keeps Secure Boot on, and stays a choice of the boot
  menu.
```

Answer: added, with the line on GRUB dropped (the user decided, 2026-12-19).

## To decide

1. Door 1: may installing leave a lasting change in what a PC will start? Recommendation:
   yes. Answer: "No", then, told its consequence, "yes, if a written step undoes
   it": R15.
2. R11 and door 2: must the ISO start on a PC as shipped? Recommendation: should. Answer:
   should.
3. The text for `README.md`. Answer: added.
4. The budget of this report. Answer: 1700 words.

## Independent critique

- Level: full, because the spec opens a product one-way door and reaches `modules/boot/`
  and `installer/`, critical parts of `claude_docs/overview.md`.
- Critic: `.claude/agents/critic.md`.
- Plan: its four scopes are designs, not scopes of product; its first, a borrowed first
  stage that keeps GRUB, Windows and the factory keys, is option B, which it chose.
  Changed: R8 and R14 yield only when no design holds them with R1. Cost: 80,713
  tokens, 4 minutes.
- Count: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal.
  Cost: 43,791 tokens, 1 minute.

### Brief

```text
Find what is wrong. Each finding with evidence anyone can rerun.

The work (two drafts, outside the repo, both to be written into `claude_docs/` of monadOS at /home/andreaaazo/Dev/monad/monados):
1. A product spec written by `/pm-definisci`: /home/andreaaazo/.claude/jobs/85673138/tmp/drafts/2026-12-19-secure-boot.md
2. An ADR recording a choice the user made in the interview of that spec: /home/andreaaazo/.claude/jobs/85673138/tmp/drafts/0024-secure-boot-then-the-windows-entry-then-the-look-of-grub.md

The request as the user gave it (Italian): "Secure Boot in monadOS: installare e usare il sistema con Secure Boot attivo, per la massima compatibilità con le macchine, possibilmente senza toccare il firmware come su Ubuntu. Da conciliare con GRUB scelto per l'aspetto, con l'entry di Windows e con le istruzioni della ISO che oggi chiedono Secure Boot spento." Earlier in the conversation: "Ora voglio implementare secure boot, quindi far si che quando si installa si puo installare con secure boot on, ed il sistema operativo funziona anche con secure boot on. Lo voglio perche dobbiamo avere massima compatibilita".

The answers of the interview (2026-12-19):
- Which case weighs today (multi-select among: Windows wants it on / firmware not to be touched / protected boot / none in particular): "Windows lo vuole attivo" and "Nessuno in particolare".
- How many extra steps per PC are acceptable (one per PC / zero like Ubuntu / any if written): "Qualsiasi, se scritto".
- Order if Secure Boot, the Windows entry in GRUB's menu and the look of GRUB cannot all hold: "SB, Windows, aspetto".
- Who installs monadOS with Secure Boot, and where first (only me, this ASUS first / only me, other machine / other people too): the user typed "tutti".

The evidence gathered (each rerunnable):
- The owner's PC (Ubuntu 26.04): `mokutil --sb-state` says enabled; `efibootmgr` shows Windows Boot Manager and Ubuntu on two different GPT partitions; `sbverify --list /boot/efi/EFI/ubuntu/shimx64.efi` shows a Microsoft UEFI CA 2011 signature, grubx64.efi a Canonical one; `mokutil --db` lists Microsoft UEFI CA 2011 and 2023, Option ROM UEFI CA 2023, Windows UEFI CA 2023, ASUSTeK.
- Pinned nixpkgs (rev 23bf3288 in flake.lock; store path via `nix --extra-experimental-features 'nix-command flakes' flake archive --json --dry-run path:.` from monados/): grub.nix has no Secure Boot option; limine.nix:286-335 has `secureBoot` with sbctl, Setup Mode, `--microsoft`; iso-image.nix signs nothing; `pkgs/by-name/sh/shim-unsigned` only.
- `gh api repos/rhboot/shim-review/readme` at dede186: since 27 June 2026 shims are signed only by Microsoft UEFI CA 2023; submitters give legal proof of an organization and an EV certificate.
- lanzaboote docs at 69c7f74 (`docs/how-to-guides/automatically-enroll-keys.md`, `docs/explanation/windows-dual-boot-bitlocker.md`): Microsoft keys enrolled by default; without them a soft brick is possible; BitLocker asks its recovery key after the change.
- Read with curl: wiki.nixos.org Secure_Boot (two ways: Lanzaboote and Limine; removing OEM keys may brick); ventoy.net/en/doc_secure.html (enroll once per computer; some PCs need "Allow Microsoft 3rd Part UEFI CA"; from 1.1.13 a new key for CA 2023); EA's Battlefield 6 page ("Secure Boot is a requirement to play Battlefield 6 on PC"); Microsoft support "Windows Secure Boot certificate expiration and CA updates" (UEFI CA 2011 expires 27 June 2026; Windows Production PCA 2011 19 October 2026).
- The forge (`gh issue list --repo andreaaazo/monad --search "secure boot"`): no issue.

The bar, read each whole before judging: `CLAUDE.md` of monados; `claude_docs/principles.md`; the design characteristics and the specs of `README.md`; `claude_docs/decisions/README.md` and the ADRs it lists for the areas `modules/boot` and `installer/program`; `.claude/skills/revisiona/checklist.md`; "Role and bar", "Boundaries" and "Precedence" of `.claude/skills/pm-definisci/SKILL.md`; `claude_docs/README.md` ("Writing", "Limits", "An argued choice"); `claude_docs/templates/adr.md`; and the facts the drafts lean on: `claude_docs/code/modules/boot.md`, `claude_docs/code/installer.md`, `scripts/release/publish`.

Questions, beyond "find what is wrong": Does the spec solve the problem it states, no less and no more? Is each requirement testable as written? Is any requirement a solution in disguise (the spec must say what and why, never how)? Is a user missing? Can a metric be gamed? Is any claim without its source, or marked more certain than its evidence? Does the ADR pass the bar of an ADR and the template?

By words: no WebFetch, no long test, nothing written in the working tree (/home/andreaaazo/Dev/monad); read only. Keep your reply within 400 words, blocking and important findings first.
```

### Reply

```text
- Given: two drafts (the spec and ADR 0024), the request, the interview answers, the evidence and the bar. Not given: the author's verdict, which was not needed.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used only Bash, to read files.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The spec is at 2.4 times its budget, and no raised budget is written. | important | `wc -w` without the critique: 1931 words against 800 ("Limits") | verified | a written raise |
| 2 | The spec contradicts itself on firmware visits: the press release says "never open the firmware", R3 says "no step leaves SB off", but the FAQ and scope A allow a step that turns it off. | important | spec:54, 59, 105-106, 142 | verified | a single wording that covers all four |
| 3 | The spec states the how, not the need: "change a PC's trust", the doors, To decide 1 and R13's signing secret all assume owner keys. | important | spec:151, 199, 128; SKILL "What and why, never how" | verified | a shim/MOK design that touches no key, which the spec allows |
| 4 | ADR 0024 rests on a false conflict: the trial refused Windows only with owner keys and `check_signatures=enforce`. The owner's own PC runs Ubuntu's Microsoft-signed shim with GRUB and Secure Boot on, so all three may hold together. | important | `boot.md` "Secure Boot with GRUB"; ADR:39, 54; `/boot/grub/grub.cfg` unreadable | inferred | a root read of grub.cfg with no Windows entry |
| 5 | The ADR makes the README Bootloader spec a constraint, then lets it yield to Secure Boot. Its Essential driver ("the look serves no function") was written to fit the chosen order. | important | ADR:27-30, 43; README:144-151 | verified | none |
| 6 | Metric 1 can be gamed: R12 never requires a VM that holds only the keys of a PC as shipped, so a VM with monadOS's own keys passes. | important | spec:91, 126; only assumption 1 names such a VM (spec:175) | verified | an R12 that names those keys |
| 7 | The README text it proposes keeps "only with GRUB", which C1 says no longer holds. | important | spec:187-193; README:151 | verified | none |
| 8 | The expiry of Microsoft's 2011 CAs is cited, then never used in option B or the risks, though it bears on "everyone". | minor | spec:216 | verified | none |

- 3 minor findings dropped: R4 "any PC" cannot be tested; the ADR's risk proof is a review, so a hope; G3 cannot be measured without data.
- Runner-up (B, the ISO starts as shipped): "everyone" includes people who never enter their firmware. Shim plus MOK, as Ventoy and Ubuntu do, keeps GRUB, Windows and Microsoft's trust, and opens no door 1.
- Right as it is: the nixpkgs claims (grub.nix and iso-image.nix have no Secure Boot, limine.nix:286-335, shim-unsigned only); `publish:108`; ADR within 600 words and the template; the one-way door named and sent to the user; "Decided by: user" correct.

Files: /home/andreaaazo/.claude/jobs/85673138/tmp/drafts/2026-12-19-secure-boot.md, /home/andreaaazo/.claude/jobs/85673138/tmp/drafts/0024-secure-boot-then-the-windows-entry-then-the-look-of-grub.md, /home/andreaaazo/Dev/monad/monados/claude_docs/code/modules/boot.md, /home/andreaaazo/Dev/monad/monados/README.md
```

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | `wc -w`: cut; budget raised by the user | held: `claude_docs/README.md` |
| 2 | Accepted | one wording: steps while installing only | work: install mixed with daily use |
| 3 | Accepted | door 1 now "what a PC will start"; R13 kept for any design | held: `.claude/skills/pm-definisci/SKILL.md` |
| 4 | Accepted in part | the trial was one design (`boot.md`); a signed first stage keeping all three: not verified | work: the ADR overstated the trial |
| 5 | Accepted | ADR drivers rewritten: one driver, the order the user's | held: `claude_docs/templates/adr.md` |
| 6 | Accepted | R12 names a PC's factory keys; `OVMFFull` has `msVarsTemplate` | held: `.claude/skills/pm-definisci/SKILL.md` |
| 7 | Accepted | `README.md:151` dropped, on the user's yes | work: the proposal missed that line |
| 8 | Accepted | option B names CA 2023 | — |

### Rebuttal

None: no finding was rejected.

## Sources

- nixpkgs `23bf3288`, read with `nix flake archive` and `grep` on 2026-12-19:
  `nixos/modules/system/boot/loader/grub/grub.nix`, `.../limine/limine.nix:286-335`,
  `nixos/modules/installer/cd-dvd/iso-image.nix`, `pkgs/by-name/sh/shim-unsigned`,
  `pkgs/by-name/ov/OVMF/package.nix`.
- With `gh`, 2026-12-19: `rhboot/shim-review` README at `dede186`;
  `nix-community/lanzaboote` docs at `69c7f74`; the issues of `andreaaazo/monad`, none.
- With curl and Python's `html.parser`, 2026-12-19: wiki.nixos.org/wiki/Secure_Boot;
  ventoy.net/en/doc_secure.html; ea.com, Battlefield 6, "Secure Boot information";
  support.microsoft.com, "Windows Secure Boot certificate expiration and CA updates";
  the PR/FAQ in allthingsdistributed.com/2006/11/working_backwards.html and
  aboutamazon.com, "An insider look at Amazon's culture and processes".
- The owner's PC, 2026-12-19: `mokutil`, `efibootmgr`, `sbverify`, `modinfo`.
- Not verified: the signature of Ubuntu's kernel (root only); whether Ubuntu's GRUB lists
  Windows; whether an anti-cheat accepts keys of the owner; how often the owner switches.
