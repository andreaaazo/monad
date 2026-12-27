// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

import QtQuick
import QtQuick.Window
Window {
  id: win
  width: 1200; height: 1300; visible: true
  property string dir: Qt.application.arguments[Qt.application.arguments.length - 2]
  readonly property string output: Qt.application.arguments[Qt.application.arguments.length - 1]
  property var tokens: ({})
  property bool byRules: true
  FontLoader { id: iv; source: win.dir + "/fonts/inter/InterVariable.woff2" }
  FontLoader { id: bl; source: win.dir + "/fonts/barlow/Barlow-Medium.woff2" }
  FontLoader { id: jb; source: win.dir + "/fonts/jetbrains-mono/JetBrainsMono[wght].ttf" }
  FontLoader { id: lt; source: win.dir + "/fonts/literata/Literata[opsz,wght].woff2" }
  component Styled: Text {
    required property string name
    readonly property var style: win.tokens[name]
    readonly property var px: l => l.unit === "rem" ? l.value * 16 : l.value
    text: "Hamburg 0123 != 1111\nsecond"
    textFormat: Text.PlainText
    color: win.tokens[style.ink].hex
    font.family: style.fontFamily[0]
    font.pixelSize: px(style.fontSize)
    font.weight: style.fontWeight
    font.letterSpacing: px(style.letterSpacing)
    font.variableAxes: win.byRules ? ({ "wght": style.fontWeight, "opsz": px(style.fontSize) }) : ({})
    font.features: Object.assign({}, style.figures === "tabular" ? { "tnum": 1 } : style.figures === "proportional" ? { "pnum": 1 } : {}, style.ligatures === "none" ? { "liga": 0, "calt": 0 } : {})
    lineHeightMode: win.byRules ? Text.FixedHeight : Text.ProportionalHeight
    lineHeight: win.byRules ? style.lineHeight * px(style.fontSize) : style.lineHeight
  }
  Component { id: made; Styled {} }
  Rectangle { id: page; anchors.fill: parent }
  Component.onCompleted: {
    const ask = new XMLHttpRequest()
    ask.open("GET", win.dir + "/tokens/generated/armorer.views.json", false); ask.send()
    const view = JSON.parse(ask.responseText).views.find(v => v.input.context === "product" && v.input.medium === "wide" && v.input.theme === "light")
    tokens = view.tokens; page.color = tokens["color.surface.page"].hex
    let y = 16
    for (const name of Object.keys(tokens).filter(n => n.startsWith("type."))) {
      const t = made.createObject(page, { name: name, x: 16, y: y })
      byRules = false; const w = t.contentWidth, h = t.contentHeight / 2; byRules = true
      console.log(["Q", name, t.contentWidth.toFixed(1), (t.contentHeight / 2).toFixed(1), t.fontInfo.family, "plain", w.toFixed(1), h.toFixed(1)].join(" "))
      y += t.height
    }
  }
  Timer { interval: 500; running: true; onTriggered: page.grabToImage(r => { r.saveToFile(win.output); Qt.exit(0) }) }
}
