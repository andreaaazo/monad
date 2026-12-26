# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import importlib.util
import pathlib
import re
import shutil
import sys
import time

TRIAL = (
    pathlib.Path(__file__).resolve().parents[2]
    / "2026-12-25-type-faces/source/trial.py"
)
FOUND = importlib.util.spec_from_file_location("trial", TRIAL)
trial = importlib.util.module_from_spec(FOUND)
FOUND.loader.exec_module(trial)

README = (trial.FONTS.parent / "README.md").read_text()
BLOCKS = re.findall(r"```js\n(.*?)```", README, re.DOTALL)
WAIT = 1.5


def site(name, **given):
    folder = trial.site(name, **given)
    page = folder / "index.html"
    page.write_text(
        page.read_text() + "<script>addEventListener('unhandledrejection',"
        "({ reason }) => { document.title = `stops, ${reason}` });"
        "addEventListener('error', ({ message }) => {"
        " document.title = `stops, ${message}` });</script>"
        f'<script type="module">\n{BLOCKS[0]}'
        "document.title = 'goes on';\n</script>"
    )
    return folder


def pasted():
    folder = site("pasted")
    page = folder / "index.html"
    link = '<link rel="stylesheet" href="fonts/fonts.css">'
    sheet = (folder / "fonts/fonts.css").read_text()
    page.write_text(page.read_text().replace(link, f"<style>{sheet}</style>"))
    return folder


def main():
    if len(BLOCKS) != 1:
        sys.exit(f"README.md has {len(BLOCKS)} blocks of JavaScript, not one")
    shutil.rmtree(trial.HERE, ignore_errors=True)
    trial.HERE.mkdir(parents=True)
    whole = site("whole")
    apart = site("apart", sheet="fonts.css")
    shutil.move(apart / "fonts/fonts.css", apart / "fonts.css")
    away = trial.serve(whole)
    allowed = trial.serve(whole, {"Access-Control-Allow-Origin": "*"})
    policy = "default-src 'none'; script-src 'unsafe-inline'; style-src 'self' 'unsafe-inline'"
    swapped = site("swapped")
    shutil.copy(
        swapped / "fonts" / trial.FILES[3], swapped / "fonts" / trial.FILES[1]
    )
    cases = {
        "every file": (trial.serve(whole), True),
        "every file, from the disk": (
            (whole / "index.html").as_uri(),
            True,
        ),
        "every file, a second late": (trial.serve(whole, late=1), True),
        "another origin, with the header": (
            trial.serve(site("sent", sheet=f"{allowed}/fonts/fonts.css")),
            True,
        ),
        "another origin, no header": (
            trial.serve(site("other", sheet=f"{away}/fonts/fonts.css")),
            False,
        ),
        "a policy with no font-src": (
            trial.serve(whole, {"Content-Security-Policy": policy}),
            False,
        ),
        "a policy with font-src": (
            trial.serve(
                whole,
                {"Content-Security-Policy": f"{policy}; font-src 'self'"},
            ),
            True,
        ),
        "the sheet pasted in the page": (trial.serve(pasted()), False),
        "the sheet apart from its folders": (trial.serve(apart), False),
        "a wrong address of the sheet": (
            trial.serve(site("wrong", sheet="no.css")),
            False,
        ),
        "no file of a font": (
            trial.serve(site("none", without=trial.FILES)),
            False,
        ),
        "Literata in the place of Inter": (trial.serve(swapped), True),
    }
    for file in trial.FILES:
        name = file.split("/")[0]
        folder = site(name, without=(file,))
        cases[f"without {name}"] = (trial.serve(folder), False)
    browser = trial.Browser()
    wrong = 0
    for name, (address, goes) in cases.items():
        page = browser.open(address)
        end = time.monotonic() + WAIT
        while not (said := browser.ask(page, "document.title")):
            if time.monotonic() > end:
                said = "says nothing"
                break
            time.sleep(0.05)
        verdict = "as told" if (said == "goes on") == goes else "NOT AS TOLD"
        wrong += verdict != "as told"
        drawn = [
            line
            for line in browser.drawn(page)
            if line.split()[0] in ("title", "body", "code", "voice")
        ]
        print(f"{verdict}: {name}: {said}\n  {'; '.join(drawn)}")
    browser.program.terminate()
    print(f"{len(cases)} cases, {wrong} not as README.md tells")
    sys.exit(wrong > 0)


if __name__ == "__main__":
    main()
