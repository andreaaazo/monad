<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critic of the cover and of the sheet, word for word

The brief and the reply of the one critic. The verdicts are in the report beside this folder. The paths of the computer are written `<repo>` and `<scratch>`, a folder that is not kept; the reply calls `<scratch>` the folder that the brief calls `<scratch>/crit/critic`. Its `ba.png` is kept here as `covers-value-and-runs-before-after.png`.

### Brief

> Find what is wrong. Each finding with evidence anyone can rerun.
>
> The work: two pages that Armorer gives people to copy, as built at commit a3b9d51a: `docs/cover.html`, a cover for a shared link with one measured result, and `docs/sheet.html`, a sheet of A4 with two measured results. With them the rules that tell a reader how to fill them, `docs/cover.md` and `docs/sheet.md`. The request, as it came: "Judge the two pages drawn, the cover also at 600 and at 320 px of width as social networks show it, the sheet printed in black and white and in colour, with real data: a higher result, a lower one, one that is not clear."
>
> Repository, read only: <repo>/armorer (paths below are from there). Your scratch folder, the only place where you write: <scratch>/crit/critic
>
> The renders, in <scratch>/crit/renders. All hold real recorded results, placed by the rules of the two pages; theme and density are one each (the cover is always dark, the sheet always light), scale factor 1 unless said:
> - cover-{higher,lower,lower-a-loss,not-clear,not-clear-far-apart}-1200.png: the cover at its own size, 1200 x 630. `higher` is the picture of the page.
> - the same with -600 and -320: reduced to the width of a card in a feed on a desktop and in a narrow list or a phone. These two are the sizes of use.
> - covers-320-side-by-side.png: the five at 320.
> - sheet-higher-and-not-clear-794.png: the picture of the page, A4 at 96 dpi, 794 x 1123, as read on a screen at 100%.
> - sheet-lower-and-a-loss-794.png, sheet-not-clear-and-lower-794.png, sheet-a-loss-and-not-clear-794.png: other real results on the same sheet.
> - sheet-print-colour-150dpi.png and sheet-print-one-ink-150dpi.png: the PDF of the page drawn at 150 dpi, in colour and in grey. Size of use: a sheet of A4 in the hand, about 35 to 40 cm away.
> - sheet-print-one-ink-600dpi-screened-SIMULATED-crop.png: a detail at 600 dpi, left in grey, right with a simple 8 x 8 screen, as a printer with one ink makes greys. It is a simulation, not a print.
> Drawn by the pinned Chrome headless shell 159.0.8154.112 through the project's test package, pdftoppm and ImageMagick.
>
> Look at every render first and write your first look, three lines for each of the two pages, before you open any other file but your own instructions.
>
> Then the bar, each whole: CLAUDE.md; .ai-docs/crit.md; .ai-docs/craft.md; .ai-docs/agency.md; principles 19 to 21 of .ai-docs/principles.md; "Design characteristics" of README.md; .ai-docs/topics/design.md with its level references (the folder it names is on this machine: for the cover `type-cover-cloudflare`, `type-cover-github`, `type-cover-vercel-kernel`; for the sheet `type-arxiv-page`, `type-resolution-page`, `type-nature-page`); .ai-docs/topics/design/composition.md and data.md; the signed brief .ai-docs/reports/briefs/2026-12-23-composition-of-media.md; the checklist .claude/skills/revisiona/checklist.md. The brand source is a Figma file that you cannot open; what it says that matters here is in .ai-docs/topics/design.md. Never read ../assets/, and never open .ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives nor its seven cases.
>
> Only after your first look, the rationale: docs/cover.md, docs/sheet.md, docs/slide.md, docs/results.md, and the design, .ai-docs/reports/designs/2026-12-30-cover-and-sheet-to-copy.md. Do not open anything in .ai-docs/reports/crits/ until your findings are written; then use it only to say which of your findings were already judged there, and how. Another session changes docs/web.md: give no finding on that file.
>
> Judge what a person understands and in which order: the claim, what is compared, what each mark is, how sure it is, where it comes from. Judge each page as a form that someone else will copy with their own numbers: say what happens with other data. Check that what the pages say is true of the data in results/testdata/monados/.
>
> The choices of the design, and those marked "Decided by: user" in .ai-docs/decisions/ or "(the user decided)" in a doc, stand: name one only with new evidence that was not before who decided, say what is new, and give the file and the line of the choice. For every other finding say whether its fix would loosen such a choice.
>
> Rules: read only in the repository; no WebFetch, no download, no long test, nothing written in the working tree, no privileges raised. A trial of a fix is welcome in your scratch folder: copy docs/, fonts/ and tokens/generated/ there with the same shape and draw with the browser found under ~/.local/share/mise/installs/http-chrome-headless-shell/. Cap every such command: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 60 <command>`.
>
> Return your reply in the shape your instructions give, in English, whole: it goes into the report word for word. Write the paths of this machine as <repo> and <scratch>.

### Reply

> - **Given:** 23 renders, the two pages, their rules, the bar, the level references and the recorded data. **Not given:** a real print, a real social network, or anyone's verdict on these two pages. The Figma file could not be opened. No conclusion was suggested to me.
> - **A slip in the order:** I searched the crit of the slide (`.ai-docs/reports/crits/2026-12-30-docs-slide.md`) after I had tried my fixes, but before this table was written. Findings 1 to 6 were formed before that search. Finding 2 was already judged there, and its row says so.
> - **Tools:** Read, Bash, WebSearch (not used), SubagentHandback. The trials were drawn with the pinned headless shell, with the `NoSandbox` setting that `internal/browser/browser.go:71` uses.
>
> **First look, cover**
> 1. It says "97%" and shows a violet dot. Only the second column says of what: faster to upload, monados against NixOS.
> 2. It speaks to a developer scrolling a feed who already knows both names. The stepped drawing has two numbers and no names.
> 3. What makes it different is the thread from the number to the dot to the gap between real runs, on black, with nothing decorative.
>
> **First look, sheet**
> 1. It says "97% faster", then admits "Not clear" at the same size and with the same calm.
> 2. It speaks to a technical reader with time, who can check each run, the median, the zero, the conditions, the date and the source.
> 3. What makes it different is a doubt given the same rank as a win, with every run drawn.
>
> **In short:** both pages are true in their numbers and hold with a win, a loss and "not clear". The weak part is where the numbers come from. With other data the sheet gives a false date or a wrong study, and its link opens a page whose numbers move.
>
> | # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- | --- | --- |
> | 1 | **With two results from two studies, the sheet states a false source.** `docs/sheet.md:26` says "The source is said once", under the last result. The page asks for "one subject", never for one study. Whoever copies it prints a wrong date over a true number. **Fix:** each result ends its own label with its study and date, "Boot benchmark, 14 December 2026". The address is said once only when both share it. Tried: `<scratch>/sheet-trial.png`, all inside the margins, with `--finding` at 380 and 424 px. It loosens no choice of the user: the rule is of the design, and the brief asks each piece to say where its method is. **How it will be seen:** a sheet with the boot and a name lookup shows two dates. | important | concept | `sheet-lower-and-a-loss-794.png`, "Runs of 25 December 2026"; `sheet-not-clear-and-lower-794.png`, "Runs of 14 December 2026"; `sheet-a-loss-and-not-clear-794.png` | `head -c 60 results/testdata/monados/boot.jsonl` gives 2026-12-14, and the same on `network.jsonl` gives 2026-12-25. So the first sheet misdates the boot, and the second misdates the name. The third joins `disks` and `disks-server`: one date, but two studies and one address. The sheet as shipped is right, since both its results are of the network study | measured | a line of `docs/sheet.md` that allows only two results of one study and one run |
> | 2 | **The network conditions hide that the line is simulated.** "To a far server" and "far server" read as a real distance. The study used a simulated line of 500 Mbit/s and 100 ms, and names cross one of 20 ms. That 20 ms is most of the 22 ms compared under "Not clear". The gain also depends on that long line. `docs/results.md`, "Say it", asks for the words of the study. **Fix on the sheet:** "To a server across a simulated line, 500 Mbit/s and 100 ms, in a virtual machine." and "Right after another name, across a simulated line of 20 ms, in a virtual machine." Both fit in `<scratch>/sheet-trial.png`. **Fix on the cover:** "3 runs, 100 ms line, VM", 563 px of 614. **Already judged:** finding 1 of the slide crit, important, waiting for the user as its proposal A. **New here:** the short form proposed there, "simulated line", makes a row of 621 px, so the cover would lose "3 runs". The name lookup has the same fault. The words are in `results/monados.json`, confirmed by the user, so they need a yes. | important | concept | `cover-higher-1200.png`, second group of the label; `sheet-higher-and-not-clear-794.png`, both "The conditions" | `sed -n 1,20p ../monados/docs/benchmarks/network.md`; `../monados/modules/network/benchmark/cable.py:130` (20 ms) and `:136` (100 ms, 500mbit). Widths measured in the pinned browser, Inter 400 at 56 px, `<scratch>/t/docs/w.html` | measured; that a reader takes it for a real distance is inferred | a study that measured a real far server |
> | 3 | **The link of the source opens a page whose numbers change.** `docs/sheet.html` links to `blob/main/…/network.md`, a page rewritten at each run. This has already happened to other results drawn here. A printed sheet lasts longer than the page behind it, and a reader who checks finds other numbers and doubts the claim. **Fix:** link to the file at a commit, `blob/<commit>/…`, choosing one whose page has these numbers, and say so in item 5 of `docs/sheet.md` and item 6 of `docs/cover.md`. The visible words do not change. The slide has the same link. It loosens no choice. `docs/slide_test.go:222` expects `blob/main/`, so the tests that read the address change too. **How it will be seen:** open the link after the next run of the study and find 151 and 298. | important | execution | the link of `sheet-higher-and-not-clear-794.png`; the numbers of `sheet-a-loss-and-not-clear-794.png` and `cover-lower-1200.png` | The recorded laptop result is 435 against 706 MiB/s. `grep -n "Programs, written" ../monados/docs/benchmarks/disks.md`, line 36, now says 364 against 556. The boot is drawn as 7.50 s, and `boot.md` says 7.34. The network page still agrees today | measured | a rule that keeps each published page unchanged |
> | 4 | **When "how many runs" leaves the cover, nothing says what the marks are.** The cover of the name lookup never has the word "run". "0, lowest first" then has no subject, and the sample is missing: criterion 1 of the brief, "on how many", fails. The design counts 23 of 91 covers without the number. **Fix:** where the count leaves the label and the drawing has a free row over its zero, write "10 runs" on that row, right-aligned over "0, lowest first". Tried: `<scratch>/c-nc.png`, readable at 320 in `<scratch>/ba-320.png`. It loosens nothing: ADR 0110 says that the count "may give way", and ADR 0114, line 38, keeps its words at zero. **How it will be seen:** the 23 covers drawn again. How many have the free row is not counted. | important | composition | `cover-not-clear-1200.png`, `-600` and `-320`: label row 4, and the words at zero | Seen. "10 runs, after another name, VM" is 770 px wide for 614. The 23 are in the design, "The request, held up to the facts" | seen; the 23 are read, not recounted | a reader with no context who calls the small marks runs |
> | 5 | **A value can land beside the words at zero, and the two read as one caption.** "7.50" stands 30 px over "0, lowest first", in the same size. At 320 px the eye stacks them. Rule 3 of `docs/cover.md` puts it there because that side is about 2 px nearer to its level. **Fix:** add to rule 3: "where one side leaves less than 41 px, the height of a capital, to the words at zero, take the other". Tried: `<scratch>/c-lower.png`, the gap goes from 30 to 84 px, and 7.50 joins its runs. The side is a choice of the design, not of the user. The rule itself loosens a little: the value is no longer always on the nearer side. **Same cause, not cured by this:** on `cover-higher` the lone run of 90 Mbit/s stands about 30 px over the same words and looks like the key of a legend. | minor | composition | `cover-lower-600.png` and `-320.png`, lower left; `cover-higher-320.png`, the lone bar | Rows of ink in `cover-lower-1200.png`: 7.50 ends at y 480, the words start at 510. In the trial the value ends at 426. Distance to the level: (7.84 − 7.503) × 21.4 = 7.2 px over, (7.503 − 7.279) × 21.4 = 4.8 px under | measured | a render at 320 where the two are read apart |
> | 6 | **On a printed sheet the address stops at the top of a large repository.** Only a PDF opens the link. On paper one reads "github.com/andreaaazo/monad" and must guess which study. Item 5 of `docs/sheet.md` drops the name of the study first, and only then moves height between the results. The first label has about 180 px empty under it. **Fix:** turn the order round: first the last result takes height, then the name leaves. Tried in `<scratch>/sheet-trial.png`: "Network benchmark, 25 December 2026" fits, and the first drawing keeps 93% of its scale. The order for a sheet is in no user decision. The slide's order was set by the manager session, and stays. | minor | composition | `sheet-print-colour-150dpi.png`, last label; the white at the right of the first drawing | Seen. The scale goes from 1.01 to 0.94 px for one unit | seen | a sheet whose last label has no room even with the height moved |
> | 7 | **"22.55 ms, not 22.27" sounds like a correction, under a headline that says nothing is certain.** The names come before the two numbers, so the reader matches them by order. The cover does it better: "monados: 22.55 ms, NixOS: 22.27 ms". **Fix:** use the cover's form on a sheet, for "Not clear" at least. **Not tried**; the risk is one more row. These words wait for the user's confirmation (`.ai-docs/topics/design/data.md`, "Open points"), so this goes there and to `/copy-scrive`. | minor | execution | `sheet-higher-and-not-clear-794.png`, second label, rows 1 to 3 | Seen; the two forms are side by side in `cover-not-clear-1200.png` and the sheet | seen; the misreading is inferred | five readers who say which number is whose |
> | 8 | **With two levels very close, the two thin lines fuse on the cover.** They become one band of 5 px that runs to the tie. On this language thickness means "this holds", and here it appears under "Not clear". It is horizontal and in the colour of the structure, so it does not deceive for long. **Fix:** where the two lines touch, draw only the lower one from the last run to the tie. **Not tried.** It asks for an exception to the rule that a line joins each level to the tie. On the sheet the two lines stay apart by one pixel. | minor | execution | `cover-not-clear-1200.png`, x 345 to 478, y 338 to 342 | At x 450 five rows in a row, 338 to 342, have the colour of the line. One line is 3 px | measured | a rendering where both lines stay apart |
>
> **Already judged in earlier crits, still true here, not counted**
> - "Each line is a run" is not true of every line in the drawing. It is finding 5 of the slide crit, waits for the user as proposal B, and stands on the sheet twice.
> - "NixOS" in the sentence and "NixOS default" in the drawing: finding 10 there, no fix advised.
> - "To upload a file", when the study pushes traffic with `iperf3`: part of finding 1 there. The sheet repeats it.
>
> **Decided by the user, with no new evidence from me, so no finding**
> - The violet node is the same on a loss (`cover-lower-a-loss`).
> - The second result that holds has no node and no line from its claim, so a loss placed second is quieter (ADR 0066, "Consequences").
> - The cover's claim is a number alone, and its two values have no names in the drawing.
> - "Not clear" is smaller on a cover (ADR 0073).
>
> **Against the level references**
> - **Cover:** it goes past `type-cover-vercel-kernel` on proof, since both things are named and the conditions are there. It stays behind on the headline: that cover's large words say the whole finding, and here "97%" needs the second column.
> - **Sheet:** it goes past `type-resolution-page` and `type-arxiv-page`, with every run drawn and the proof at 12 pt. `type-nature-page` is still ahead on tracing a figure to its method, which is findings 1, 2 and 6.
>
> - **Character:** the one thread from the claim to the node to a thick line exactly as long as the claim; every run drawn; "Not clear" set as calmly as a win; one violet point. None of the fixes touches these. The fix that could harm is number 4: one more row makes the cover fuller, so use it only where the count has left the label.
> - **Runner-up:**
>   - **The address of the cover, `andreaaazo/monad`.** It names the project, not its owner, and takes 468 px where today's takes 573. The chosen one leads to a profile, where the reader must still pick a repository. It lost because it is no address to someone who does not know GitHub, which is fair for a piece that travels alone.
>   - **The sheet with one result a page.** It would have no false shared source and no missing node. It lost because the worse result could be left behind, and that reason still holds.
> - **Right as it is:**
>   - The upload and name-lookup values, runs and medians match `results/testdata/monados/`. So do the upload, boot and laptop-disk values, the 82 against 35 ms, and the 4.61 against 3.32 s.
>   - "No run of NixOS is as fast": its best is 154.4, and the slowest of monados is 297.3. "The runs of the two mix": 22.48 is over 22.34.
>   - A win, a loss, less-is-better and "Not clear" all keep their form. The step goes down as well as up.
>   - At 600 px everything on the cover is read at once. At 320 px every word is still legible in the renders, at 14.9 px. That is under the project's 18 px, which is set for a phone of 390 px.
>   - In grey nothing is lost: the node keeps its ring, and the step stays the heaviest mark. In the simulated screen the thin lines turn to dots but still join. A real print was not seen.
>   - The first letters stand on the margin: ink starts within 1 px of 50 on the sheets and of 56 on the covers.
>   - I suspected that the thin lines had two colours. They are one, (120, 131, 178), at each of the five places I read.
>   - The outlier of each group is drawn and not hidden, and the zero is real in every drawing.
>   - The title of the sheet names the subject and claims nothing.
>
> Contrast was not recomputed by me. Nothing was written in the working tree.
>
> Trials, all in `<scratch>` (`<scratch>/crit/critic`): `sheet-trial.png`, `c-lower.png`, `c-nc.png`, and before and after side by side in `ba.png` and `ba-320.png`. Their sources are in `<scratch>/t/docs/`.
