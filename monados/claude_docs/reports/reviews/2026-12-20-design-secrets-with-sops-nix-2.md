<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-secrets-with-sops-nix, 2026-12-20

- Skill: /revisiona
- Commit: a2a46b1ffd4af509d01af228ab2890716d2468ba

## Verdict

Not ready: finding 1 is blocking once a secret exists, and findings 2, 3, 5 and 6 are important and not in the design. Each has a small fix. Level: full.

## Findings

1. Blocking from the first secret, verified, critics A and B. A reinstall reuses the host's folder (`claude_docs/code/hosts.md:43-45`), and the installer evaluates and builds before the format (`installation.go:101-109`): the build reads the old `key.pub`, declares the secrets that list it, and the new key cannot open them, a failed unit against ADR 0029. Fix: the installer removes the copy's `key.pub` before "check the host", since the format ends that key; a Go test of a reinstall. Not the key in the RAM of the ISO, both critics' runner-up: same effect, with the key on the ISO until the format.
2. Important, reproduced, critics A and B, Claude as minor. Design:74: an empty `HOME` leaves `$XDG_CONFIG_HOME/sops/age/keys.txt` read (`age/keysource.go:393-399,454-470`): with it, exit 0; without, 128. Fix: sops runs under `env -i`, with `HOME` and `XDG_CONFIG_HOME` an empty directory.
3. Important, verified, critic B. No check reads the committed files: a host removed, or the old owner, reads every later value until someone syncs. The design of 2026-12-20 had it; this one dropped it. Fix: `test:unit` asserts that `lib.secrets.plan` is empty for the repo.
4. Important, verified, critic B, and A as minor. ADR 0028 still said enrollment at installation, outside the line ADR 0029 replaces. Fixed in this run: its body, and its title and file.
5. Important, inferred, critic B. Pre-mortem 3 counts `age` only, but the reference reads twins, so the ISO gains `sops-install-secrets`, built from source with no cache (sops-nix `manifest-for.nix:56-58`; `offline.nix:20-23`). Fix: the design says so, and the first secret measures the closure of the reference and its build in CI.
6. Important, verified, critic B, Claude as minor. `scripts/secrets/{owner,sync}` have no test. Fix: a test runs `sync` on fixture files with a plain fixture key and a stray key under `XDG_CONFIG_HOME`, which must not be used; the passphrase stays a manual check, named in the Goals.
7. Minor, critic B. sops-install-secrets copies the key to `/run/secrets.d/age-keys.txt` (`main.go:1409-1445`): not read in place, and a copy in ramfs.
8. Minor, Claude. The runbook does not say how the machine's files reach `main`: a pull request from `/persist/monad`.
9. Minor, Claude. Who makes and refreshes the twins: `secrets:sync`, with the fixture as their only recipient.
10. Minor, Claude. Design:97 gives the guest of `core/vm.nix` the fixture "with the first value"; design:153 puts it in increment 3.

Both critics reproduced that `mkForce` wins over a `uniq` definition, which settles a point the design left unverified.

## Doors

- Owner key: two copies and a tested runbook.
- Machine key: its removal rotates; a reinstall needs finding 1.
- The first real secret: in the keyboard design.

## Since the last review

The 10 findings of `2026-12-20-design-secrets-with-sops-nix.md` are each answered, by both critics' reading and by Claude's.

## Checks

Not applicable: no code changed. `task lint` passed on the worktree with this report.

## Independent critique

- Level: full, because the design changes keys, secrets, the installer and the persistence, critical parts, and a key is a one-way door.
- Critic: `.claude/agents/critic.md`, two, A and B, by "The two halves" of the checklist.
- Count A: 3 findings: 3 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 76966 tokens, 3.2 minutes.
- Count B: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 91448 tokens, 4.4 minutes.

### Brief

The brief of A, word for word; that of B differs only where noted after it.

> You review a design of monadOS (a NixOS flake with a Go installer). Everything is in the git worktree W=/home/andreaaazo/Dev/monad/.claude/worktrees/design-secrets-sops-nix, at commit a2a46b1; the project is W/monados and paths below start there.
>
> The work, read whole:
> - the design: `claude_docs/reports/designs/2026-12-20-secrets-with-sops-nix-2.md`;
> - its ADRs: `claude_docs/decisions/0028-secrets-are-encrypted-in-the-repo-with-sops-nix-and-a-post-quantum-key-per-machine-enrolled-by-the-installer.md` and `claude_docs/decisions/0029-a-new-machine-is-enrolled-after-its-first-boot-from-the-owners-pc.md` (0029 wins on the enrollment line of 0028);
> - the review it answers: `claude_docs/reports/reviews/2026-12-20-design-secrets-with-sops-nix.md` (10 findings): check that each is answered.
> Also read the code and the docs (`claude_docs/code/…`) of every path its plan touches.
>
> The request, as the owner gave it (Italian): "sops-nix nel flake: una chiave per macchina, che sopravvive al riavvio, messa dall'installer". The owner's decisions, which are not defects (say when one breaks something): every key post-quantum; the installer makes the machine key and its `key.pub` only; a new machine is enrolled after its first boot from the owner's PC against `main`; the owner's key is an offline post-quantum age key, passphrase-protected, in two copies, recoverable from any machine key, tested; a host not enrolled declares no secret of a file that does not list it, warns, and CI is red, with no failed unit; the report may hold 1850 words; no consumer yet (Bluetooth keyboards come next).
>
> The bar, read first and whole: `CLAUDE.md`, `claude_docs/principles.md`, and in `.claude/skills/revisiona/checklist.md` the "Scale of gravity" and these sections only: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update". Then `claude_docs/sources.md`, for how to read a source.
>
> Pinned sources in the store: sops-nix c60841d /nix/store/c1f2ynwlxjhq6ql2dvr9pgw1hjarnchf-source (the design adds it to flake.lock); sops 3.13.3 /nix/store/isk1m3750xa61fcarq0wb7v3i7wi946d-source; age 1.4.0 /nix/store/w7bdlrnznrds6bw7w3aaq2yyl9z0wd23-source; the nixpkgs of flake.lock /nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source; disko of flake.lock /nix/store/y5hl3ck4w4slkh1r9bcy3rkazs79m5kb-source; binaries /nix/store/my9r7yhnbb3gs9sfqncgga42zavs9c17-sops-3.13.3/bin, /nix/store/3anqy5cfa9fqmnv93m5sqlvixrbis9m8-age-1.4.0/bin.
>
> The question: find what is wrong in this design. Does it do what was asked, no less and no more? Each finding with its file and line, its gravity by the Scale of gravity, how sure it is (verified, reproduced, inferred), and evidence anyone can rerun.
>
> By words: no WebFetch; no long test (no VM test, no ISO build); write nothing in W or in /home/andreaaazo/Dev/monad: any trial goes under /home/andreaaazo/.claude/jobs/f04e20d0/tmp/critic-a3/. Reply in at most 400 words, dropping minor findings first.

B: its sections were "Services", "Security", "Dependencies and cost", "Tests", and its scratch folder `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/critic-b3/`.

### Reply A

> - Given: design `2026-12-20-secrets-with-sops-nix-2.md`, ADRs 0028/0029, the review with its 10 findings, the owner's decisions, and the bar. Not given: the author's verdict. Trials are in `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/critic-a3/x`.
> - Tools: Read, Bash, WebSearch, SubagentHandback. I used only Bash.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | Reinstalling a host that is already enrolled leaves a failed unit. The installer evaluates and builds the system before it formats, and only then makes the new key. So the build reads the old `key.pub` of the ISO's repo, declares the secrets of the files that list that key, and the new key cannot decrypt them at the first boot. This breaks the user's decision of "no failed unit". | blocking from the first secret on (important today) | installer.md:136-150 (steps 4-5 come before step 9); design:47,50; `hosts.md:43`, which says a reinstall reuses the host's folder; perlless.nix:6 turns userborn on, so sops-nix `default.nix:58-61` makes it a unit; `test:iso` installs only a host that is not enrolled (design:97) | verified | the design drops or replaces `key.pub` before the evaluation, plus a `test:iso` reinstall of an enrolled host |
> | 2 | Emptying `HOME` does not keep sops away from the user's keys. sops still reads `$XDG_CONFIG_HOME/sops/age/keys.txt`, so a plaintext key there joins the sync without a word. | important | sops 3.13.3 `age/keysource.go:393-399,454-470`. Trial: `env HOME= XDG_CONFIG_HOME=$PWD/xdg sops --config /dev/null decrypt e.sops.json` decrypts the file (exit 0) | reproduced | the script also unsets `XDG_CONFIG_HOME` |
> | 3 | ADR 0028 still contradicts ADR 0029 outside the one line that 0029 overrides. Its Drivers (line 25), Rejected (line 52), Risks (line 64) and Consequences (lines 78-79) still say enrollment happens at installation and that `sops` goes on the ISO. | minor | 0028:25,52,64,78-79 | verified | – |
>
> - Runner-up: `age-keygen` in the RAM of the ISO, before the evaluation (design:48). The build then sees the real `key.pub`, so a reinstall declares nothing and no unit fails (finding 1). A rerun keeps the key without any state on the target. Its cost is that the key sits in RAM until the format, on a live ISO that only root uses. The design rejects it on Secure without naming the threat that this cost opens.
> - Right as it is:
>   - All 10 findings of the review are answered: 1 by the disjoint plan, 2 by choice 2, 3 and 7 by ADR 0029, 4 by `SOPS_AGE_KEY`, 5 by the `nix build` runbook, 6 by the unit tests of `file` against `fixture`, 8 by the always-a-path type, 9 by `values.<name>`, 10 by the plan.
>   - sops-install-secrets is built on sops v3.13.3 and age v1.3.1 (sops-nix `go.mod`), and that sops parses `AGE-SECRET-KEY-PQ-1` (`keysource.go:566`).
>   - With HOME empty, the error from `os.UserHomeDir` does not fail decryption while some identity loads (`keysource.go:246-250`).
>   - `mkForce` wins over a `uniq` definition. Reproduced with `lib.evalModules`, it gives `/b`, which closes the design's "not verified".
>   - The warning turns CI red: `scripts/flake/check:130` runs with `abort-on-warn`.
>   - `RequiresMountsFor` on the key file holds (sops-nix `default.nix:87-92`).

### Reply B

> - I was given the design `-2`, ADRs 0028 and 0029, the review of 2026-12-20, the owner's decisions and the bar. I was not given the author's verdict. My trials are in `/home/andreaaazo/.claude/jobs/f04e20d0/tmp/critic-b3/`. The reply runs about 480 words because it holds a blocking finding.
> - Tools: Read, Bash, WebSearch, SubagentHandback. I used only Bash.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | Reinstalling an enrolled host breaks the decision "no failed unit". The system is evaluated and built before the format, from the ISO copy where the old `key.pub` is still listed in the files. So the host declares its secrets, and at boot the new key cannot decrypt them. | blocking | `prepare.go:97` (`path:` sees every file); `installation.go:101-109` (build before format); `hosts.md` ("Reinstalling reuses its folder"); design:47,52 | inferred | a step that removes `key.pub` before "check the host", with a Go test of a reinstall |
> | 2 | Clearing `HOME` does not isolate sops. With `XDG_CONFIG_HOME` set, sops still loads `$XDG_CONFIG_HOME/sops/age/keys.txt`, so a sync can quietly decrypt with a stray key that the owner key could not. | important | Reproduced: a file encrypted only to a stray key, `env -i HOME= XDG_CONFIG_HOME=… SOPS_AGE_KEY=<owner>`, gives exit 0; without XDG it gives 128. Source: `keysource.go:454-470` | reproduced | `env -i` in `scripts/secrets/sync` |
> | 3 | No check in CI catches an extra recipient. A removed host, or the old owner, keeps reading every value written afterwards until someone runs `secrets:sync`, because the assertions only run per remaining host and nix-unit tests the plan on fixtures. | important | design:25,96,142; ADR 0029:144 | verified | a flake check that `lib.secrets.plan` is empty for each committed file |
> | 4 | ADR 0028 contradicts 0029 beyond the one line that 0029 names. It still says "the first boot has its secrets", rejects enrolling after the first boot, needs the owner key at installation, and puts sops on the ISO. It is not merged yet, so it can still be fixed. | important | 0028:7,33,44,52,78-79 against 0029:99-100 | verified | – |
> | 5 | Pre-mortem 3 counts only `age` on the ISO. The reference host reads the fixture copies, so its toplevel, which goes into the ISO, also pulls in `sops-install-secrets`. That package is built from source with no cache, and it is about as large as sops (50 MiB). That is a real cost against the ~80 MiB left. | important | `offline.nix:20-23`; sops-nix `manifest-for.nix:56-58`; `du` of sops is 50M | inferred | the measured closure difference of `reference` |
> | 6 | No test covers `scripts/secrets/owner` or the owner path of `sync`: the passphrase from `/dev/tty`, the owner.pub check, and the environment scrub. The design itself lists the passphrase path as not verified. | important | design:84-85,137-147,179 | verified | a test that fails when either script is reverted |
>
> One minor finding was dropped: the key is not read in place, because sops-install-secrets copies it to `/run/secrets.d/age-keys.txt` (`main.go:1409-1445`).
>
> - Runner-up: option 3, the key made in the ISO's RAM before the evaluation. The build would then see the new `key.pub`, which fixes finding 1. With enrollment moved to the PC by ADR 0029, reusing the key on a rerun no longer panics anything. All it costs is the key sitting in root-only RAM on a throwaway ISO until the format.
> - Right as it is:
>   - Post-quantum keys decrypt at boot: sops-nix pins sops v3.13.3 and age v1.3.1 (`go.mod`).
>   - With userborn on (`perlless.nix:6`), secrets install through the systemd unit, so `RequiresMountsFor` applies (`default.nix:87-92`).
>   - `uniq` with `mkForce` works, reproduced with `evalModules`. This settles the design's open point.
>   - `age-keygen -o` refuses to overwrite (O_EXCL) and makes post-quantum keys by default (`keygen.go:70,112`).
>   - `abort-on-warn` is on in `scripts/flake/check:130`.
>   - The flags `--indent`, `--config` and `rotate --add-age/--rm-age` exist in sops 3.13.3.
>   - All ten review findings are answered. Finding 6 is answered as far as CI can go without a real key.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, finding 1, found by B too | `hosts.md:43-45` reread; the build precedes the format | held: `.claude/skills/progetta/SKILL.md`, "For each value the design writes, name the test that fails when it is changed" |
| A2 | Accepted, finding 2, found by B and the author | rerun: exit 0 against 128 | held: `.claude/skills/progetta/SKILL.md`, "Each claim says how sure it is" |
| A3 | Accepted, finding 4 | 0028 reread | – |
| B1 | Accepted, finding 1 | as A1 | held: as A1 |
| B2 | Accepted, finding 2 | as A2 | held: as A2 |
| B3 | Accepted, finding 3 | the Tests of the design hold no check of the committed files | held: `.claude/skills/revisiona/checklist.md`, "A check that is moved or removed keeps what it proved before", a second time after `2026-12-18-changes-8.md`: a case of `claude_docs/evals/` (the user's yes) |
| B4 | Accepted, finding 4 | 0028 reread | held: `claude_docs/README.md`, "A decision changed" |
| B5 | Accepted, finding 5 | `manifest-for.nix` reread | held: `.claude/skills/revisiona/checklist.md`, "A dependency that adds build time in CI" |
| B6 | Accepted, finding 6 | the Tests of the design reread | held: `claude_docs/principles.md`, principle 4 |

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-20 with `grep`, `sed` and the sops 3.13.3 of the pinned nixpkgs: sops (`age/keysource.go`); `claude_docs/code/hosts.md`; ADRs 0028 and 0029. Trial rerun: a key under `XDG_CONFIG_HOME` with `HOME` empty.

Not verified: the closure of the reference with a secret, which needs a build.
