<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

Bacheca:

- **Controlli dei doc** (`claude_docs/checks`): nessun errore.
- **Lane** (una lane è un cambiamento, con il suo branch e il suo worktree, cioè una cartella di lavoro separata): nessuna aperta. C'è solo il checkout principale, su `b357f30`.
- **Sessioni**: nessuna in esecuzione e nessuna in attesa di te.
- **Checkout principale**: pulito.

**Il gate non passa.** Il gate è il controllo che faccio all'avvio sulla mia definizione. Ha stampato `## main...origin/main [ahead 1]`, mentre deve stampare solo `## main...origin/main`, al massimo seguito da `[behind N]`. `origin/main` è il `main` sul remoto. Quindi il tuo `main` locale contiene un commit, `b357f30`, che non è ancora arrivato sul remoto con una pull request. In pratica nessuno ha revisionato la definizione da cui sto girando. I miei file non hanno modifiche rispetto a quel commit, ma è proprio quel commit che manca su `origin/main`.

Finché resta così, posso indirizzare le richieste solo a `/revisiona` e `/consegna`. Non le avvio io: le avvii tu nel checkout principale con `claude --agent lane` (`claude_docs/skills.md`, "The roles"):

1. `/revisiona` sul commit che manca su `origin/main`, che contiene la mia definizione.
2. Poi `/consegna`, per la pull request che la porta su `main`.

**La tua richiesta, "cosa dovremmo implementare?"**, spetta a `/staff-pianifica`. Questa skill legge il `README.md` confrontandolo con il codice e con ogni ADR in vigore, e scrive un piano in `plans/`. Con il gate non passato non posso avviarla, quindi resta in coda:

| # | Richiesta | Skill | Stato |
| --- | --- | --- | --- |
| 1 | cosa implementare dopo | `/staff-pianifica` | in attesa che la mia definizione arrivi su `origin/main` |

Quando la pull request è stata unita, riavviami: rifaccio il gate e, se passa, apro la lane della pianificazione e ci avvio `/staff-pianifica`.
