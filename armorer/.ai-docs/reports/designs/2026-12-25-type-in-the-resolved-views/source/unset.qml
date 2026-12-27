// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

import QtQuick
import QtQuick.Window
Window {
  id: win
  width: 560; height: 400; color: "white"; visible: true
  property string dir: Qt.application.arguments[Qt.application.arguments.length - 2]
  readonly property string output: Qt.application.arguments[Qt.application.arguments.length - 1]
  FontLoader { id: iv; source: win.dir + "/fonts/inter/InterVariable.woff2" }
  FontLoader { id: jb; source: win.dir + "/fonts/jetbrains-mono/JetBrainsMono[wght].ttf" }
  component Try: Text { textFormat: Text.PlainText; font.pixelSize: 36; color: "black" }
  Column {
    id: all
    anchors.fill: parent; anchors.margins: 16
    Try { font.family: iv.name; text: "Weight 400 Hamburgefonstiv" }
    Try { font.family: iv.name; font.weight: 600; text: "Weight 600 Hamburgefonstiv" }
    Try { font.family: iv.name; font.variableAxes: { "wght": 600 } text: "Axis 600 Hamburgefonstiv" }
    Try { font.family: iv.name; font.weight: 600; font.variableAxes: { "wght": 600 } text: "Both 600 Hamburgefonstiv" }
    Try { font.family: iv.name; font.variableAxes: { "wght": 600, "opsz": 32 } text: "Axis 600, optical 32 Hamburg" }
    Try { font.family: jb.name; text: "!= => -> www ==" }
    Try { font.family: jb.name; text: "!= => -> www =="; font.features: { "liga": 0 } }
    Try { font.family: jb.name; text: "!= => -> www =="; font.features: { "liga": 0, "calt": 0 } }
  }
  Timer { interval: 400; running: true; onTriggered: all.grabToImage(r => { r.saveToFile(win.output); Qt.exit(0) }) }
}
