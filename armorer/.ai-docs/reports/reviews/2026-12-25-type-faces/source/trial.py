# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import base64
import functools
import http.server
import json
import os
import pathlib
import shutil
import subprocess
import sys
import threading
import time

FONTS, HERE = (pathlib.Path(given).resolve() for given in sys.argv[1:3])
SHELL = shutil.which("chrome-headless-shell")
FILES = (
    "barlow/Barlow-Medium.woff2",
    "inter/InterVariable.woff2",
    "jetbrains-mono/JetBrainsMono[wght].ttf",
    "literata/Literata[opsz,wght].woff2",
)
STYLES = {
    "name": (500, 138, 140, "Barlow", "sans-serif", "7.34 s"),
    "title": (500, 58, 64, "Barlow", "sans-serif", "Half the time"),
    "heading": (500, 24, 28, "Barlow", "sans-serif", "Half the time"),
    "body": (400, 18, 28, "Inter", "sans-serif", "Eight runs of each"),
    "label": (500, 18, 28, "Inter", "sans-serif", "Eight runs of each"),
    "strong": (600, 18, 28, "Inter", "sans-serif", "Eight runs of each"),
    "code": (400, 18, 28, "JetBrains Mono", "monospace", "nixos-rebuild"),
    "voice": (400, 24, 36, "Literata", "serif", "An opinion"),
}
CHECK = """(async () => {
  const faces = ["500 1em Barlow", "1em Inter", '1em "JetBrains Mono"', "1em Literata"];
  const found = await Promise.all(faces.map((face) => document.fonts.load(face)));
  if (found.some((face) => face.length === 0)) throw new Error("no fonts/fonts.css");
  return "goes on";
})().catch((fault) => `stops, ${fault.name}`)"""
USUAL = (
    "document.fonts.ready.then(() => 'ready resolves, check() says '"
    " + document.fonts.check('18px Inter'))"
)
BASES = """[...document.querySelectorAll("p")].map((line) => {
  const mark = line.querySelector("i").getBoundingClientRect();
  return `${line.id} ${(mark.bottom - line.getBoundingClientRect().top).toFixed(1)}`;
}).join(", ")"""


class Handler(http.server.SimpleHTTPRequestHandler):
    def __init__(self, *given, sent, late, **named):
        self.sent, self.late = sent, late
        super().__init__(*given, **named)

    def end_headers(self):
        for name, value in self.sent.items():
            self.send_header(name, value)
        super().end_headers()

    def do_GET(self):
        if self.path.endswith(("woff2", "ttf")):
            time.sleep(self.late)
        super().do_GET()

    def log_message(self, *given):
        return


class Server(http.server.ThreadingHTTPServer):
    def handle_error(self, *given):
        return


def serve(folder, sent=None, late=0):
    handler = functools.partial(
        Handler, directory=folder, sent=sent or {}, late=late
    )
    server = Server(("127.0.0.1", 0), handler)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    return f"http://127.0.0.1:{server.server_address[1]}"


class Browser:
    def __init__(self):
        to_read, self.write = os.pipe()
        self.read, to_write = os.pipe()

        def join():
            os.dup2(to_read, 13)
            os.dup2(to_write, 14)
            os.dup2(13, 3)
            os.dup2(14, 4)

        self.program = subprocess.Popen(
            [
                SHELL,
                "--no-sandbox",
                "--remote-debugging-pipe",
                f"--user-data-dir={HERE / 'profile'}",
            ],
            preexec_fn=join,
            close_fds=False,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
        )
        self.sent, self.kept = 0, b""

    def call(self, method, session=None, **given):
        self.sent += 1
        asked = {"id": self.sent, "method": method, "params": given}
        if session:
            asked["sessionId"] = session
        os.write(self.write, json.dumps(asked).encode() + b"\0")
        while True:
            while b"\0" not in self.kept:
                self.kept += os.read(self.read, 65536)
            answer, self.kept = self.kept.split(b"\0", 1)
            answer = json.loads(answer)
            if answer.get("id") == self.sent:
                return answer["result"]

    def ask(self, page, code):
        return self.call(
            "Runtime.evaluate",
            page,
            expression=code,
            awaitPromise=True,
            returnByValue=True,
        )["result"].get("value")

    def open(self, address):
        made = self.call("Target.createTarget", url="about:blank")
        page = self.call(
            "Target.attachToTarget", targetId=made["targetId"], flatten=True
        )["sessionId"]
        for part in ("Page", "DOM", "CSS"):
            self.call(f"{part}.enable", page)
        self.call("Page.navigate", page, url=address)
        while not self.ask(page, "!!document.querySelector('#voice')"):
            time.sleep(0.05)
        return page

    def drawn(self, page):
        root = self.call("DOM.getDocument", page)["root"]["nodeId"]
        for style in STYLES:
            node = self.call(
                "DOM.querySelector", page, nodeId=root, selector=f"#{style}"
            )["nodeId"]
            fonts = self.call("CSS.getPlatformFontsForNode", page, nodeId=node)
            yield (
                style
                + " "
                + "+".join(
                    font["postScriptName"]
                    + (", web" if font["isCustomFont"] else ", machine")
                    for font in fonts["fonts"]
                )
            )


def site(name, without=(), sheet="fonts/fonts.css"):
    folder = HERE / name
    shutil.copytree(
        FONTS, folder / "fonts", ignore=shutil.ignore_patterns("*.go")
    )
    for file in without:
        (folder / "fonts" / file).unlink()
    lines = "".join(
        f"<p id={style} style='font: {weight} {size}px/{line}px"
        f' "{face}", "{face} fallback", {kind}\'><i></i>{words}</p>'
        for style, (weight, size, line, face, kind, words) in STYLES.items()
    )
    (folder / "index.html").write_text(
        '<!doctype html><html lang="en"><meta charset="utf-8">'
        f'<link rel="stylesheet" href="{sheet}">'
        "<style>p { margin: 0 } i { display: inline-block }</style>"
        f"<body>{lines}"
    )
    return folder


def main():
    shutil.rmtree(HERE, ignore_errors=True)
    HERE.mkdir(parents=True)
    browser = Browser()
    apart = site("apart", sheet="fonts.css")
    shutil.move(apart / "fonts/fonts.css", apart / "fonts.css")
    policy = "default-src 'none'; style-src 'self' 'unsafe-inline'"
    cases = {
        "every file": serve(site("whole")),
        "every file, from the disk": (HERE / "whole/index.html").as_uri(),
        "no file of a font": serve(site("none", without=FILES)),
        "a wrong address of the sheet": serve(site("wrong", sheet="no.css")),
        "the sheet apart from its folders": serve(apart),
        "a policy with no font-src": serve(
            HERE / "whole", {"Content-Security-Policy": policy}
        ),
        "another origin, no header": serve(
            site("other", sheet=f"{serve(HERE / 'whole')}/fonts/fonts.css")
        ),
    }
    for file in FILES:
        name = file.split("/")[0]
        cases[f"without {name}"] = serve(site(name, without=(file,)))
    for name, address in cases.items():
        page = browser.open(address)
        usual, check = browser.ask(page, USUAL), browser.ask(page, CHECK)
        print(f"{name}\n  {usual}; the check {check}")
        print("  " + "; ".join(browser.drawn(page)))
    page = browser.open(serve(HERE / "whole", late=2))
    time.sleep(0.5)
    for when in ("before the files arrive", "after"):
        print(f"{when}\n  base of the letters, px: {browser.ask(page, BASES)}")
        picture = browser.call("Page.captureScreenshot", page)["data"]
        (HERE / f"{when}.png").write_bytes(base64.b64decode(picture))
        browser.ask(page, "document.fonts.ready.then(() => 1)")
        time.sleep(0.5)
    browser.program.terminate()


if __name__ == "__main__":
    main()
