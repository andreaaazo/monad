# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed each written fault in a scratch copy, run every unit test, and put each file back.

python3 run_written.py COPY LIST RESULTS SECONDS [ID...]

One at a time, since a fault edits the files that the tests read. LIST is one of the files
written*.py, by its name with no ending. It stops after SECONDS, and starts again where it stopped.
"""

import importlib, json, os, shutil, subprocess, sys, time

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from run import judge, panics  # noqa: E402
from written import DROP  # noqa: E402

copy, listed, results, budget = (
    sys.argv[1],
    sys.argv[2],
    sys.argv[3],
    float(sys.argv[4]),
)
FAULTS = [
    f
    for f in importlib.import_module(listed).FAULTS
    if len(sys.argv) < 6 or f[0] in sys.argv[5:]
]
module = os.path.join(copy, "armorer")
GENERATED = [
    f"tokens/generated/{name}"
    for name in ("neutral.tokens.json", "armorer.css", "armorer.views.json")
]
TOOL = ["nice", "-n", "19", "mise", "exec", "--", "go"]


def keep(kept, name):
    path = os.path.join(module, name)
    if path not in kept:
        kept[path] = open(path, "rb").read() if os.path.exists(path) else None
    return path


def apply(kept, edit):
    kind, name = edit[0], edit[1]
    path = keep(kept, edit[2] if kind == "copy" else name)
    if kind in ("text", "all", "first"):
        content = open(path, encoding="utf-8").read()
        count = content.count(edit[2])
        assert count == 1 or kind != "text" and count > 0, (
            name,
            count,
            edit[2][:60],
        )
        with open(path, "w", encoding="utf-8") as file:
            file.write(
                content.replace(edit[2], edit[3], 1 if kind == "first" else -1)
            )
    elif kind == "json":
        whole = json.load(open(path, encoding="utf-8"))
        node = whole
        for part in edit[2][:-1]:
            node = node[part]
        if edit[3] is DROP:
            del node[edit[2][-1]]
        else:
            node[edit[2][-1]] = edit[3]
        with open(path, "w", encoding="utf-8") as file:
            json.dump(whole, file, indent=2, ensure_ascii=False)
            file.write("\n")
    elif kind == "new":
        with open(path, "w", encoding="utf-8") as file:
            file.write(edit[2])
    elif kind == "byte":
        content = bytearray(kept[path])
        content[len(content) // 2] ^= 1
        open(path, "wb").write(content)
    elif kind == "gone":
        os.remove(path)
    elif kind == "copy":
        shutil.copyfile(os.path.join(module, name), path)


def run(fault):
    name, aim, change, regen, edits = fault
    kept, note = {}, ""
    start = time.time()
    try:
        for edit in edits:
            apply(kept, edit)
        if regen:
            for generated in GENERATED:
                path = keep(kept, generated)
                made = subprocess.run(
                    [
                        *TOOL,
                        "run",
                        "./cmd/generate",
                        "tokens",
                        generated.removeprefix("tokens/"),
                    ],
                    cwd=module,
                    capture_output=True,
                )
                if made.returncode:
                    note = (
                        "task generate refuses: "
                        + made.stderr.decode()[:240].strip()
                    )
                    break
                open(path, "wb").write(made.stdout)
        ran = subprocess.run(
            [
                *TOOL,
                "test",
                "-count=1",
                "-vet=off",
                "-json",
                "-timeout",
                "60s",
                "./...",
            ],
            cwd=module,
            capture_output=True,
            text=True,
        )
    finally:
        for path, content in kept.items():
            if content is None:
                os.path.exists(path) and os.remove(path)
            else:
                open(path, "wb").write(content)
    built, failed, stopped = judge(ran.stdout)
    verdict = "caught" if failed or stopped or note else "survived"
    if not built:
        verdict = "does not build"
    return {
        "id": name,
        "aim": aim,
        "change": change,
        "verdict": verdict,
        "refused": note,
        "failed": failed,
        "stopped": stopped,
        "panics": panics(ran.stdout),
        "seconds": round(time.time() - start, 1),
    }


if __name__ == "__main__":
    began = time.time()
    done = (
        {json.loads(line)["id"] for line in open(results)}
        if os.path.exists(results)
        else set()
    )
    with open(results, "a") as file:
        for fault in FAULTS:
            if fault[0] in done:
                continue
            if time.time() - began > budget:
                break
            file.write(json.dumps(run(fault)) + "\n")
            file.flush()
    print(
        sum(1 for _ in open(results)),
        "of",
        len(FAULTS),
        "in",
        round(time.time() - began),
        "s",
    )
