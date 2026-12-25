# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Run one batch of Go faults, two at a time, each through an overlay: no file of the copy changes."""

import concurrent.futures, json, os, subprocess, sys, tempfile, time


def judge(output):
    failed, panicked, built = {}, [], True
    for line in output.splitlines():
        try:
            event = json.loads(line)
        except ValueError:
            continue
        if event["Action"] == "build-fail":
            built = False
        if event["Action"] == "fail":
            package = event.get("Package", "").split("armorer/")[-1]
            if "Test" in event:
                name = event["Test"].split("/")[0]
                failed.setdefault(package + "." + name, 0)
                failed[package + "." + name] += "/" in event["Test"]
            else:
                panicked.append(package)
    seen = {name.rsplit(".", 1)[0] for name in failed}
    return built, failed, [p for p in panicked if p not in seen]


def panics(output):
    """The tests in which a panic stopped a program, and hid the tests that had not ended."""
    found = set()
    for line in output.splitlines():
        try:
            event = json.loads(line)
        except ValueError:
            continue
        if event["Action"] == "output" and event["Output"].startswith(
            "panic: "
        ):
            found.add(
                event.get("Package", "").split("armorer/")[-1]
                + "."
                + event.get("Test", "?").split("/")[0]
            )
    return sorted(found)


if __name__ == "__main__":
    copy, listed, results, budget = (
        sys.argv[1],
        sys.argv[2],
        sys.argv[3],
        float(sys.argv[4]),
    )
    module = os.path.join(copy, "armorer")
    began = time.time()
    done = set()
    if os.path.exists(results):
        done = {json.loads(line)["id"] for line in open(results)}
    faults = [f for f in map(json.loads, open(listed)) if f["id"] not in done]

    def run(fault):
        if time.time() - began > budget:
            return None
        path = os.path.join(module, fault["file"])
        content = open(path, "rb").read()
        assert content[fault["start"] : fault["end"]].decode() == fault["old"]
        with tempfile.TemporaryDirectory() as folder:
            changed, overlay = (
                os.path.join(folder, "x.go"),
                os.path.join(folder, "overlay.json"),
            )
            with open(changed, "wb") as file:
                file.write(
                    content[: fault["start"]]
                    + fault["new"].encode()
                    + content[fault["end"] :]
                )
            with open(overlay, "w") as file:
                json.dump({"Replace": {path: changed}}, file)
            start = time.time()
            ran = subprocess.run(
                [
                    "nice",
                    "-n",
                    "19",
                    "mise",
                    "exec",
                    "--",
                    "go",
                    "test",
                    "-vet=off",
                    "-json",
                    "-p",
                    "4",
                    "-timeout",
                    "60s",
                    "-overlay",
                    overlay,
                    *sys.argv[5:],
                ],
                cwd=module,
                capture_output=True,
                text=True,
            )
        built, failed, stopped = judge(ran.stdout)
        verdict = "caught" if failed or stopped else "survived"
        if not built:
            verdict = "does not build"
        elif verdict == "survived" and ran.returncode != 0:
            verdict = "error: " + ran.stderr[-300:]
        return {
            **fault,
            "verdict": verdict,
            "failed": failed,
            "stopped": stopped,
            "panics": panics(ran.stdout),
            "seconds": round(time.time() - start, 1),
        }

    with (
        concurrent.futures.ThreadPoolExecutor(2) as pool,
        open(results, "a") as file,
    ):
        for result in pool.map(run, faults):
            if result:
                file.write(json.dumps(result) + "\n")
                file.flush()
    total = sum(1 for _ in open(results))
    print(
        total,
        "done of",
        sum(1 for _ in open(listed)),
        "in",
        round(time.time() - began),
        "s",
    )
