# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import sys
from pathlib import Path

HEAD = "| Solution | Page | Theme | Mode | Flag | Basis | Where | Value |"


def main(out):
    runs = [
        json.loads(path.read_text())
        for path in sorted((out / "raw").glob("*/*/*/measures.json"))
    ]
    (out / "measures.json").write_text(json.dumps(runs, sort_keys=True))
    rows = [HEAD, "| --- | --- | --- | --- | --- | --- | --- | --- |"]
    for run in runs:
        begin = [
            run["solution"],
            run["page"],
            run["theme"],
            f"{run['mode']}@{run['scale']:g}",
        ]
        rows += [
            "| "
            + " | ".join(
                begin
                + [
                    flag["flag"],
                    flag["basis"],
                    flag["where"].replace("|", "/"),
                    "" if flag["value"] is None else said(flag["value"]),
                ]
            )
            + " |"
            for flag in run["flags"]
        ]
    (out / "flags.md").write_text("\n".join(rows) + "\n")
    print(f"{len(runs)} runs, {len(rows) - 2} flags in {out}")


def said(value):
    if isinstance(value, list):
        return f"{len(value)}: " + ", ".join(map(str, value[:6]))
    if isinstance(value, dict):
        return ", ".join(f"{name} {size}" for name, size in value.items())
    return str(value)


main(Path(sys.argv[1]))
