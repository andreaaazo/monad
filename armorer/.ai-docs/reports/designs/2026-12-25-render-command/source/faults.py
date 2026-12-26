# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed one fault at a time in a scratch copy of armorer/, and name the first test that fails.

python3 -I faults.py ARMORER [NUMBER...]: the copy has the three diffs applied. Each run of the
tests has a limit of 4 GB and of two minutes, since a fault may make a page that never ends,
and opens two browsers at most.
"""

import os
import pathlib
import re
import subprocess
import sys

B = "internal/browser/browser.go"
M = "cmd/render/main.go"
H = "pages/roles.html"
J = "pages/roles.js"
FAULTS = [
    (B, '"--host-resolver-rules=MAP * ~NOTFOUND",\n', ""),
    (B, '"--force-webrtc-ip-handling-policy=disable_non_proxied_udp",\n', ""),
    (B, '"--allow-file-access-from-files",\n', ""),
    (B, '"--disable-lazy-loading",\n', ""),
    (B, '"--disable-lcd-text",\n', ""),
    (B, '"--font-render-hinting=none",\n', ""),
    (B, '"--hide-scrollbars",\n', ""),
    (B, '"--no-sandbox",\n', ""),
    (B, '"--blink-settings="+settings,\n', ""),
    (B, '"--user-data-dir="+filepath.Join(folder, "profile"),\n', ""),
    (
        B,
        '"DBUS_SESSION_BUS_ADDRESS=unix:path="+filepath.Join(folder, "bus"),\n',
        "",
    ),
    (B, '"XDG_RUNTIME_DIR="+folder,\n', ""),
    (B, "command.WaitDelay = time.Second\n", "_ = time.Second\n"),
    (B, "paperHeight         = 297", "paperHeight         = 279"),
    (B, "paperWidth          = 210", "paperWidth          = 216"),
    (
        B,
        '\t\troot.style.display = "none";\n\t\troot.getBoundingClientRect();\n',
        "",
    ),
    (
        B,
        "display = display;\n\t\troot.getBoundingClientRect();\n",
        "display = display;\n",
    ),
    (B, "document.fonts.ready.then(() => {})", "0"),
    (B, 'told.Entry.Level == "error"', 'told.Entry.Level == "none"'),
    (
        B,
        'received.Method == "Runtime.exceptionThrown"',
        'received.Method == "none"',
    ),
    (
        B,
        'received.Method == "Inspector.targetCrashed"',
        'received.Method == "none"',
    ),
    (B, "said = string(exception.Exception.Value)", "said = exception.Text"),
    (B, 'if exception.URL != "" {', 'if exception.URL == "none" {'),
    (B, 'if opened.ErrorText != "" {', 'if opened.ErrorText == "none" {'),
    (B, "case len(browser.faults) > 0:", "case len(browser.faults) > 99:"),
    (
        B,
        "case evaluated.ExceptionDetails != nil:",
        "case false && evaluated.ExceptionDetails != nil:",
    ),
    (B, "if !used.IsCustomFont && ", 'if used.FamilyName == "none" && '),
    (B, 'Selector: "*"', 'Selector: "body"'),
    (B, 'given{"source": browser.before}', 'given{"source": ""}'),
    (B, "budget             = 10_000", "budget             = 1_000"),
    (B, "tasksBeforeItMoves = 9_999", "tasksBeforeItMoves = 0"),
    (B, '"pauseIfNetworkFetchesPending"', '"advance"'),
    (B, 'given{"media": medium}', 'given{"media": "screen"}'),
    (B, "browser.settled = false", "_ = browser.settled"),
    (B, 'document.fonts.status === "loading"', "false"),
    (
        B,
        '"captureBeyondViewport": true, "clip": measured.Content,',
        '"captureBeyondViewport": false,',
    ),
    (B, '"preferCSSPageSize": true,', '"preferCSSPageSize": false,'),
    (
        B,
        '"preferCSSPageSize": true,',
        '"preferCSSPageSize": true, "printBackground": true,',
    ),
    (B, 'told.Name == "load"', 'told.Name == "init"'),
    (M, "height  = 900", "height  = 800"),
    (
        M,
        'inLight = "preferredColorScheme=1"',
        'inLight = "preferredColorScheme=0"',
    ),
    (
        M,
        'settings: "preferredColorScheme=0"',
        'settings: "preferredColorScheme=1"',
    ),
    (M, ",inForcedColors=true", ""),
    (M, ", before: toBrand", ""),
    (M, "document.getAnimations().forEach((motion) => motion.finish());", ""),
    (M, "if (closed) throw", "if (!document) throw"),
    (M, 'throw "it cannot decode " + image.currentSrc;', ""),
    (M, "return errBlank", "_ = errBlank\n\n\treturn nil"),
    (M, 'err = opened.Settle("screen")', "err = nil"),
    (M, 'err := opened.Settle("print")', "err := error(nil)"),
    (
        M,
        "err = checkFonts(opened)\n\t}\n\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\n\tpicture",
        "err = nil\n\t}\n\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\n\tpicture",
    ),
    (
        M,
        "err = checkFonts(opened)\n\t}\n\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\n\treturn",
        "err = nil\n\t}\n\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\n\treturn",
    ),
    (
        M,
        "return opened.Print()",
        'err = opened.Evaluate("delete document.documentElement.dataset.context", nil)\n'
        "\tif err != nil {\n\t\treturn nil, err\n\t}\n\n\treturn opened.Print()",
    ),
    (M, "[]int{320, 390, 1440}", "[]int{320, 390, 1280}"),
    (M, "[]int{1, 2}", "[]int{1, 3}"),
    (M, "if len(fonts) > 0 {", "if len(fonts) > 99 {"),
    (M, "if len(entries) > 0 {", "if len(entries) > 99 {"),
    (M, "if len(arguments) < 2 {", "if len(arguments) < 1 {"),
    (
        M,
        "os.O_CREATE|os.O_EXCL|os.O_WRONLY",
        "os.O_CREATE|os.O_TRUNC|os.O_WRONLY",
    ),
    (M, "\t\tif fault != nil {\n", "\t\tif fault != nil && false {\n"),
    (M, "os.RemoveAll(folder))", "nil)"),
    (
        M,
        "context.WithTimeout(ctx, limit)",
        "context.WithTimeout(context.Background(), limit)",
    ),
    (M, "limit   = time.Minute", "limit   = time.Hour"),
    (M, "syscall.SIGTERM)", "syscall.SIGHUP)"),
    (M, "folderMode = 0o750", "folderMode = 0o700"),
    (M, "imageMode  = 0o600", "imageMode  = 0o644"),
    (
        H,
        'url("../fonts/inter/InterVariable.woff2");',
        'url("../fonts/inter/Gone.woff2");',
    ),
    (H, "button, input, select { font: inherit; }", ""),
    (J, '"../README.md"', '"../CHANGELOG.md"'),
    (J, '"../README.md"', '"../GONE.md"'),
    (
        J,
        "  item.append(sample, role);\n",
        '  if (role !== "mark-ring") item.append(sample, role);\n',
    ),
    (J, "  item.append(sample, role);\n", "  item.append(role);\n"),
    (J, "`var(--color-${role})`", "`var(--color-mark-node)`"),
]
CAP = "systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice -n 15"
TEST = "mise exec -- go test -failfast -p 1 -parallel 1 -count=1 -timeout=60s"
ALL = "./internal/browser", "./cmd/render", "./tokens -run Browser|Bench"
BENCH = "./tokens -run Bench", "./cmd/render -run Every"
PACKAGES = {B: ALL, M: ALL[1:2], H: BENCH, J: BENCH}


def seed(tree: pathlib.Path, name: str, old: str, new: str) -> str:
    """Give the first test that fails with one text changed."""
    file = tree / name
    whole = file.read_text(encoding="utf-8")
    if old not in whole:
        sys.exit(f"{name} does not hold {old!r}")
    file.write_text(whole.replace(old, new, 1), encoding="utf-8")
    try:
        for package in PACKAGES[name]:
            run = subprocess.run(
                [*CAP.split(), *TEST.split(), *package.split()],
                cwd=tree,
                env={**os.environ, "GOMAXPROCS": "2"},
                capture_output=True,
                text=True,
                check=False,
            )
            if run.returncode:
                said = r"test timed out|build failed|(?<=^--- FAIL: )\w+"
                return ", ".join(
                    re.findall(said, run.stdout, re.MULTILINE)
                ) or str(run.returncode)
    finally:
        file.write_text(whole, encoding="utf-8")
    return "survives"


root = pathlib.Path(sys.argv[1])
picked = [int(number) for number in sys.argv[2:]] or range(len(FAULTS))
for number in picked:
    path, before, after = FAULTS[number]
    line = f"{before.strip()} -> {after.strip() or 'nothing'}"
    print(
        number,
        path,
        " ".join(line.split()),
        seed(root, path, before, after),
        sep=" | ",
        flush=True,
    )
