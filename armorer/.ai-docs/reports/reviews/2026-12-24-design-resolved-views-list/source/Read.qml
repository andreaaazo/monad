// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// QML_XHR_ALLOW_FILE_READ=1 QT_QPA_PLATFORM=offscreen qml6 Read.qml -- file:///<path of armorer.views.json>
import QtQuick
QtObject {
  function find(views, input) {
    const held = views.filter(view => Object.keys(view.input).length === Object.keys(input).length
      && Object.keys(input).every(name => view.input[name] === input[name]));
    if (held.length !== 1) throw new Error(held.length + " views for " + JSON.stringify(input));
    return held[0].tokens;
  }
  Component.onCompleted: {
    const request = new XMLHttpRequest();
    request.open("GET", Qt.application.arguments[Qt.application.arguments.length - 1], false);
    request.send();
    const views = JSON.parse(request.responseText).views;
    let taken = 0, wrong = 0;
    for (const theme of ["dark", "light"]) for (const context of ["brand", "evidence", "product"]) for (const medium of ["sheet", "wide"]) {
      const tokens = find(views, {theme: theme, context: context, medium: medium});
      for (const name in tokens) { const c = Qt.color(tokens[name].hex); (c.toString().toUpperCase() === tokens[name].hex) ? taken++ : wrong++; }
    }
    console.log("views", views.length, "colors taken", taken, "wrong", wrong,
      find(views, {theme: "dark", context: "product", medium: "wide"})["color.state.error"].hex,
      find(views, {theme: "light", context: "product", medium: "sheet"})["color.state.error"].hex);
    try { find(views, {theme: "dark", context: "product"}); console.log("two members: found") } catch (error) { console.log("two members:", error.message) }
    Qt.exit(0);
  }
}
