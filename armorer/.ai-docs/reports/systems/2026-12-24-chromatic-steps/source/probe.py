# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Asks the Go module of Armorer for the HEX, the gamut and the contrast of colors."""

import json, subprocess, os, pathlib

MOD = pathlib.Path(__file__).parent / "repo/armorer"
GO = os.environ.get("GO", "go")
ENV = dict(
    os.environ,
    GOTOOLCHAIN="local",
    GOFLAGS="",
    GOWORK="off",
    GOENV="off",
    GOEXPERIMENT="",
)


def probe(colors=None, pairs=None, limits=None):
    r = subprocess.run(
        [GO, "run", "./cmd/probe"],
        cwd=MOD,
        env=ENV,
        input=json.dumps(
            {
                "colors": colors or {},
                "pairs": pairs or [],
                "limits": limits or [],
            }
        ),
        text=True,
        capture_output=True,
    )
    if r.returncode:
        raise SystemExit(r.stderr)
    return json.loads(r.stdout)
