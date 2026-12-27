// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Draws each style of one view by the words of the schema alone. The size of a rem is read from the
// schema, never written here. Arguments: the folder of Armorer as a URL, a medium, the scale of the
// text of the reader, and the image to write.
import QtQuick
import QtQuick.Window

Window {
  id: win

  readonly property var args: Qt.application.arguments.slice(-4)
  readonly property string dir: args[0]
  readonly property real scale: Number(args[2])
  property var tokens: ({})
  property real rem: NaN

  function read(path) {
    const ask = new XMLHttpRequest()
    ask.open("GET", dir + path, false)
    ask.send()
    return JSON.parse(ask.responseText)
  }

  width: 2000; height: 3600; visible: true

  FontLoader { source: win.dir + "/fonts/inter/InterVariable.woff2" }
  FontLoader { source: win.dir + "/fonts/barlow/Barlow-Medium.woff2" }
  FontLoader { source: win.dir + "/fonts/jetbrains-mono/JetBrainsMono[wght].ttf" }
  FontLoader { source: win.dir + "/fonts/literata/Literata[opsz,wght].woff2" }

  component Styled: Item {
    id: box

    required property string name
    readonly property var style: win.tokens[name]
    readonly property var px: length => length.value * (length.unit === "rem" ? win.rem * win.scale : 1)
    readonly property real size: px(style.fontSize)
    readonly property real line: style.lineHeight * size
    readonly property bool isTrimmed: style.trim === "cap alphabetic"
    // The baseline of the first line, from the top of the box.
    readonly property real base: isTrimmed ? metrics.capitalHeight
      : (line - metrics.ascent - metrics.descent) / 2 + metrics.ascent

    height: isTrimmed ? metrics.capitalHeight + line : 2 * line

    FontMetrics { id: metrics; font: text.font }
    Text {
      id: text

      y: box.base - baselineOffset
      text: "Hamburg 0123 != 1111\nsecond"
      color: win.tokens[box.style.ink].hex
      font.family: box.style.fontFamily[0]
      font.pixelSize: box.size
      font.weight: box.style.fontWeight
      font.variableAxes: ({ wght: box.style.fontWeight, opsz: box.size })
      font.letterSpacing: box.px(box.style.letterSpacing)
      font.features: Object.assign({},
        box.style.figures === "tabular" ? { tnum: 1 } : box.style.figures === "proportional" ? { pnum: 1 } : {},
        box.style.ligatures === "none" ? { liga: 0, calt: 0 } : {})
      lineHeightMode: Text.FixedHeight
      lineHeight: box.line
    }
    function say() {
      console.log(["Q", win.args[1], name, text.contentWidth.toFixed(1), line.toFixed(1), base.toFixed(1),
        text.fontInfo.family].join(" "))
    }
  }
  Component { id: made; Styled {} }
  Rectangle { id: page; anchors.fill: parent }

  Component.onCompleted: {
    const unit = read("/tokens/armorer.views.schema.json").definitions.length.properties.unit
    rem = Number(/^rem: (\d+) px times the scale/.exec(unit.description)[1])
    const view = read("/tokens/generated/armorer.views.json").views.find(v =>
      v.input.context === "product" && v.input.medium === args[1] && v.input.theme === "light")
    tokens = view.tokens
    page.color = tokens["color.surface.page"].hex
    let y = 16
    for (const name of Object.keys(tokens).filter(n => n.startsWith("type."))) {
      const box = made.createObject(page, { name: name, x: 16, y: y })
      box.say()
      y += box.height + 24
    }
  }
  Timer {
    interval: 400; running: true
    onTriggered: page.grabToImage(image => { image.saveToFile(win.args[3]); Qt.exit(0) })
  }
}
