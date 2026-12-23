# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import hashlib
import json
import sys
from concurrent.futures import ProcessPoolExecutor
from functools import partial
from pathlib import Path

import numpy as np
import uharfbuzz as hb
from fontTools.ttLib import TTFont
from PIL import Image, ImageDraw, ImageFont

EM = 600
BASE = 840
LETTERS = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
MAIN_SPECIMEN = "ÀàÈèÉéÌìÒòÙù0123456789.,:;?!'\"«»()[]{}-–—_/\\@#&%*+=<>€$£°"
TECHNICAL = "×÷±−≤≥≈≠µΩ→←√∞∑∆²³½′″•…“”‘’"
SENTENCES = {
    "figures": [
        "Asked after 7.34 s",
        "Three boots, one virtual machine, 2026-12-14",
        "7.34 s to the passphrase",
        "Linux 6.18.68, Plymouth 26.134.222",
    ],
    "title": [
        "Controlled Performance",
        "Reading a boot benchmark",
        "The passphrase is asked after a median of three boots",
        "What the measurement leaves out and why it matters",
    ],
    "serif": [
        "The time goes from the power on to the passphrase of the disk on the screen. "
        "Calling it the time to a usable desktop would change the claim: monados asks after 7.34 s, "
        "the NixOS default after 15 s, a median of 3 boots.",
    ],
}
FEATURES = ("tnum", "lnum", "onum", "zero", "case", "frac")


class Face:
    def __init__(self, path, weight, size):
        self.path = path
        self.table = TTFont(path, lazy=True)
        self.location = self.locate(weight, size)
        self.pil = ImageFont.truetype(str(path), EM)
        if self.location:
            self.pil.set_variation_by_axes(list(self.location.values()))
        self.shaper = hb.Font(hb.Face(hb.Blob.from_file_path(str(path))))
        if self.location:
            self.shaper.set_variations(self.location)

    def locate(self, weight, size):
        if "fvar" not in self.table:
            return {}
        wanted = {"wght": weight, "opsz": size}
        return {
            axis.axisTag: min(
                max(wanted.get(axis.axisTag, axis.defaultValue), axis.minValue),
                axis.maxValue,
            )
            for axis in self.table["fvar"].axes
        }

    def ink(self, char):
        image = Image.new("L", (EM * 2, EM * 2), 0)
        ImageDraw.Draw(image).text(
            (EM // 2, BASE), char, font=self.pil, fill=255, anchor="ls"
        )
        return np.asarray(image) > 127

    def height(self, char):
        return (BASE - int(np.where(self.ink(char).any(1))[0].min())) / EM

    def advances(self, text, features=None):
        buffer = hb.Buffer()
        buffer.add_str(text)
        buffer.guess_segment_properties()
        hb.shape(self.shaper, buffer, features or {})
        return [
            position.x_advance / self.shaper.face.upem
            for position in buffer.glyph_positions
        ]

    def shape(self, char, unit):
        ink = self.ink(char)
        columns = np.where(ink.any(0))[0]
        crop = ink[
            BASE - EM : BASE + EM // 2, columns.min() : columns.max() + 1
        ]
        scale = 200 / (unit * EM)
        size = (
            max(1, round(crop.shape[1] * scale)),
            round(crop.shape[0] * scale),
        )
        scaled = Image.fromarray((crop * 255).astype("uint8")).resize(
            size, Image.Resampling.BILINEAR
        )
        return np.asarray(scaled) > 127, round(EM * scale)


def first_run(row):
    edges = np.diff(np.concatenate([[0], row.astype(int), [0]]))
    return int(np.where(edges == -1)[0][0] - np.where(edges == 1)[0][0])


def metrics(face):
    x_height, cap_height = face.height("x"), face.height("H")
    stem = first_run(face.ink("n")[BASE - int(x_height * EM * 0.4)]) / EM
    ring = face.ink("o")
    columns = np.where(ring.any(0))[0]
    side = first_run(ring[BASE - int(x_height * EM) // 2])
    top = first_run(ring[:, (columns.min() + columns.max() + 1) // 2])
    return {
        "x_height": round(x_height, 3),
        "cap_height": round(cap_height, 3),
        "stem": round(stem, 3),
        "stem_by_x_height": round(stem / x_height, 3),
        "stroke_contrast": round(side / top, 2),
        "px_for_x_height_9": round(9 / x_height, 1),
    }


def overlap(face, other):
    scores = []
    for char in LETTERS:
        unit = "x" if char.islower() else "H"
        (one, base_one), (two, base_two) = (
            item.shape(char, item.height(unit)) for item in (face, other)
        )
        base, width = max(base_one, base_two), max(one.shape[1], two.shape[1])
        height = max(one.shape[0], two.shape[0]) + abs(base_one - base_two)
        planes = []
        for plane, own in ((one, base_one), (two, base_two)):
            canvas = np.zeros((height, width), bool)
            left = (width - plane.shape[1]) // 2
            canvas[
                base - own : base - own + plane.shape[0],
                left : left + plane.shape[1],
            ] = plane
            planes.append(canvas)
        scores.append(
            (planes[0] & planes[1]).sum() / (planes[0] | planes[1]).sum()
        )
    return round(float(np.mean(scores)), 3)


def coverage(table, reference):
    points, wanted = set(table.getBestCmap()), set(reference.getBestCmap())
    blocks = {
        "latin": (0x21, 0x24F),
        "greek": (0x370, 0x3FF),
        "cyrillic": (0x400, 0x52F),
    }
    shares = {}
    for name, (low, high) in blocks.items():
        block = {point for point in wanted if low <= point <= high}
        shares[name] = (
            round(len(block & points) / len(block), 3) if block else None
        )
    return {
        "of_reference": shares,
        "missing_from_main_specimen": "".join(
            c for c in MAIN_SPECIMEN if ord(c) not in points
        ),
        "missing_technical": "".join(
            c for c in TECHNICAL if ord(c) not in points
        ),
    }


def line(face, name):
    return sum(sum(face.advances(text)) for text in SENTENCES[name])


def equal_figures(face, features):
    return (
        len(
            {
                round(advance, 4)
                for advance in face.advances(
                    "0123456789", {"kern": False, **features}
                )
            }
        )
        == 1
    )


def measure(root, references, entry):
    role = entry["role"]
    if role in ("body", "mono"):
        faces = {
            style: Face(root / file["path"], file["weight"], 16)
            for style, file in entry["files"].items()
        }
        return {
            "family": entry["family"],
            "role": role,
            "styles": {style: metrics(face) for style, face in faces.items()},
        }
    size = 48 if role == "title" else 18
    size = entry.get("optical_size", size)
    result = {"family": entry["family"], "role": role, "styles": {}}
    for style, file in entry["files"].items():
        if style == "italic":
            table = TTFont(root / file["path"], lazy=True)
            result["italic_angle"] = round(table["post"].italicAngle, 1)
            continue
        face = Face(root / file["path"], file["weight"], size)
        reference_file = references[role]["files"][style]
        reference = Face(
            root / reference_file["path"], reference_file["weight"], size
        )
        body = Face(root / references["body"]["files"]["bold"]["path"], 700, 14)
        widths = {
            name: round(line(face, name) / line(reference, name), 3)
            for name in (role, "figures")
        }
        result["styles"][style] = {
            "weight": file["weight"],
            **metrics(face),
            "width_by_reference": widths[role],
            "width_by_reference_with_figures": widths["figures"],
            "overlap_with_reference": overlap(face, reference),
        }
        if style == "bold":
            result["styles"][style]["overlap_with_inter_bold"] = overlap(
                face, body
            )
        records = (
            face.table["GSUB"].table.FeatureList.FeatureRecord
            if "GSUB" in face.table
            else []
        )
        tags = {record.FeatureTag for record in records}
        result["features"] = [tag for tag in FEATURES if tag in tags]
        result["figures"] = {
            "tabular_by_default": equal_figures(face, {}),
            "tabular_with_tnum": equal_figures(face, {"tnum": True}),
        }
        result["axes"] = (
            [axis.axisTag for axis in face.table["fvar"].axes]
            if "fvar" in face.table
            else []
        )
        result["glyphs"] = coverage(face.table, reference.table)
        result["version"] = face.table["name"].getDebugName(5)
    return result


def check_hashes(root, entries):
    for entry in entries:
        for file in entry["files"].values():
            digest = hashlib.sha256(
                (root / file["path"]).read_bytes()
            ).hexdigest()
            if digest != file["sha256"]:
                raise SystemExit(
                    f"measure.py: {file['path']}: SHA-256 is {digest}, fonts.json says {file['sha256']}"
                )


def main():
    if len(sys.argv) != 4:
        raise SystemExit(
            "usage: measure.py <folder of the fonts> <fonts.json> <output.json>"
        )
    root = Path(sys.argv[1])
    fonts = json.loads(Path(sys.argv[2]).read_text(encoding="utf-8"))
    entries = [*fonts["references"].values(), *fonts["candidates"]]
    check_hashes(root, entries)
    with ProcessPoolExecutor(12) as pool:
        results = list(
            pool.map(partial(measure, root, fonts["references"]), entries)
        )
    Path(sys.argv[3]).write_text(
        json.dumps(results, indent=2, ensure_ascii=False, sort_keys=True)
        + "\n",
        encoding="utf-8",
    )


if __name__ == "__main__":
    main()
