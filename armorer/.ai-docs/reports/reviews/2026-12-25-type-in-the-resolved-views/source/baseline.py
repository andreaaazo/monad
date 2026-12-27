# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software baseline.py <the folder armorer> <an empty folder>

Draws an H of each style of a wide window with two parts of Qt, Text of QML and QTextDocument, in a
line of a fixed height, and reads from the pixels where it stands. Beside them, where README.md puts
it: the ascent of the font plus half of what the line has over its ascent and descent together.
"""

import json
import pathlib
import subprocess
import sys

from PyQt6.QtGui import (
    QColor, QFont, QFontDatabase, QFontMetricsF, QGuiApplication, QImage, QPainter, QTextBlockFormat, QTextCursor,
    QTextDocument,
)  # fmt: skip

FOLDER, SCRATCH = (
    pathlib.Path(argument).resolve() for argument in sys.argv[1:3]
)
TOP, WIDE = 100, 400
FILES = ("barlow/Barlow-Medium.woff2", "inter/InterVariable.woff2", "jetbrains-mono/JetBrainsMono[wght].ttf",
         "literata/Literata[opsz,wght].woff2")  # fmt: skip


def stands(image):
    """The first row under the letter, from the top of its box."""
    rows = [
        y for y in range(image.height()) if any(image.pixelColor(x, y).value() < 100 for x in range(0, 400, 2))
    ]  # fmt: skip
    return rows[-1] + 1 - TOP


def in_document(font, line):
    image = QImage(400, 500, QImage.Format.Format_RGB32)
    image.fill(QColor("white"))
    document = QTextDocument("H")
    document.setDocumentMargin(0)
    document.setDefaultFont(font)
    block = QTextBlockFormat()
    block.setLineHeight(
        line, QTextBlockFormat.LineHeightTypes.FixedHeight.value
    )
    QTextCursor(document).setBlockFormat(block)
    painter = QPainter(image)
    painter.translate(10, TOP)
    document.drawContents(painter)
    painter.end()
    return stands(image)


def in_qml(styles):
    """One window with every style, a letter each WIDE pixels."""
    address = {
        file: f"file://{FOLDER}/fonts/{file}".replace("[", "%5B").replace(
            "]", "%5D"
        )
        for file in FILES
    }
    parts = [f'FontLoader {{ source: "{address[file]}" }}' for file in FILES]
    parts.append(
        f'Rectangle {{ id: page; color: "white"; width: {WIDE * len(styles)}; height: 500'
    )
    for index, (family, size, weight, line) in enumerate(styles):
        parts.append(
            f'Text {{ x: {10 + WIDE * index}; y: {TOP}; text: "H"; font.family: "{family}"; font.pixelSize: {size}; '
            f"font.weight: {weight}; lineHeightMode: Text.FixedHeight; lineHeight: {line} }}"
        )
    parts.append("}")
    parts.append(
        "Timer { interval: 600; running: true; onTriggered: page.grabToImage(image => {"
    )
    parts.append(f'image.saveToFile("{SCRATCH}/qml.png"); Qt.quit() }}) }}')
    page = SCRATCH / "page.qml"
    page.write_text(
        "import QtQuick\nWindow { visible: true; width: 6000; height: 500\n"
        + "\n".join(parts)
        + "\n}\n"
    )
    subprocess.run(["qml6", page], check=True, timeout=60)
    image = QImage(str(SCRATCH / "qml.png"))
    return [
        stands(image.copy(WIDE * index, 0, WIDE, 500))
        for index in range(len(styles))
    ]


def main():
    app = QGuiApplication(sys.argv[:1])
    for file in FILES:
        QFontDatabase.addApplicationFont(str(FOLDER / "fonts" / file))
    views = json.loads(
        (FOLDER / "tokens/generated/armorer.views.json").read_text()
    )["views"]
    choice = {"context": "evidence", "medium": "wide", "theme": "light"}
    tokens = next(view["tokens"] for view in views if view["input"] == choice)
    names = sorted(name for name in tokens if name.startswith("type."))
    styles = []
    for name in names:
        size = tokens[name]["fontSize"]["value"] * 16
        styles.append((
            tokens[name]["fontFamily"][0], round(size), tokens[name]["fontWeight"], size * tokens[name]["lineHeight"],
        ))  # fmt: skip
    for name, (family, size, weight, line), qml in zip(
        names, styles, in_qml(styles), strict=True
    ):
        font = QFont(family)
        font.setPixelSize(size)
        font.setWeight(QFont.Weight(weight))
        metrics = QFontMetricsF(font)
        ascent, both = metrics.ascent(), metrics.ascent() + metrics.descent()
        print(f"{name}: line {line:.0f}, README.md {ascent + (line - both) / 2:.1f} | QML {qml}, ascent {ascent:.1f} | "
              f"QTextDocument {in_document(font, line)}, four fifths {line * 4 / 5:.1f}")  # fmt: skip
    del app


main()
