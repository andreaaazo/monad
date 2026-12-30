# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import importlib
import sys
from pathlib import Path
from typing import Any

sys.path.append(str(Path(__file__).resolve().parents[3] / "benchmarks"))
limits = importlib.import_module("limits")
losses = importlib.import_module("losses")
server = importlib.import_module("server")

MINUS = "\N{MINUS SIGN}"
LAYOUTS = {
    "one": {"name": "One disk"},
    "plain": {"name": "Plain NixOS"},
    "ours": {"name": "monados"},
}
RUN: dict[str, float] = dict.fromkeys(limits.ALL_MEASURES, 100.0)
OURS: dict[str, float] = {**RUN, "programs space": 50.0}
XEON = limits.GRANITE_RAPIDS
EMERALD = limits.EMERALD_RAPIDS
UNSEEN = "19-1"
EPYC = limits.MILAN


def table(*columns: str) -> dict[str, Any]:
    return {
        "title": "Two NVMe",
        "columns": columns or ("one.fast", "plain.fast", "ours.fast"),
    }


def judged_losses(
    key: str, plain: float, ours: float, title: str, processor: str
) -> list[tuple[str, bool]]:
    runs = {
        f"{name}.fast": [{key: value}] * 3
        for name, value in (
            ("one", plain),
            ("plain", plain),
            ("ours", ours),
        )
    }
    named = {**table(), "title": title}
    found = server.measures_of(named, LAYOUTS, runs)
    listed: list[tuple[str, bool]] = losses.losses(named, found, processor)
    return listed


def judged(
    key: str,
    plain: float,
    ours: float,
    title: str = "Three HDDs, the large data",
    processor: str = EPYC,
) -> list[bool]:
    listed = judged_losses(key, plain, ours, title, processor)
    return [past for _, past in listed]
