# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later

import functools
import http.server
import json
import pathlib
import sys
import threading

import gi

gi.require_version("Gtk", "3.0")
gi.require_version("WebKit2", "4.1")
from gi.repository import GLib, Gtk, WebKit2

SIZES = [[320, 568], [390, 844], [768, 1024], [1440, 900]]
text = int(sys.argv[1])
here = pathlib.Path(__file__).resolve().parent
armorer = here.parents[4]


class Quiet(http.server.SimpleHTTPRequestHandler):
    def log_message(self, format, *args):
        pass


server = http.server.ThreadingHTTPServer(
    ("127.0.0.1", 0), functools.partial(Quiet, directory=armorer)
)
threading.Thread(target=server.serve_forever, daemon=True).start()
view = WebKit2.WebView.new_with_context(WebKit2.WebContext.new_ephemeral())
view.get_settings().set_default_font_size(text)
window = Gtk.Window()
window.set_default_size(1500, 1100)
window.add(view)
window.show_all()
said = []


def answered(view, result):
    said.append(view.call_async_javascript_function_finish(result).to_string())
    Gtk.main_quit()


def loaded(view, event):
    if event == WebKit2.LoadEvent.FINISHED:
        view.call_async_javascript_function(
            f"return stillAt({json.dumps(SIZES)}, {text});",
            -1,
            None,
            None,
            None,
            None,
            answered,
        )


view.connect("load-changed", loaded)
page = here.relative_to(armorer) / "still.html"
view.load_uri(f"http://127.0.0.1:{server.server_address[1]}/{page}")
GLib.timeout_add_seconds(100, Gtk.main_quit)
Gtk.main()
if not said:
    sys.exit("WebKit gave no answer")
report = json.loads(said[0])
print(report["engine"])
print(f"{len(report['views'])} views, {len(report['faults'])} faults")
print("\n".join(report["faults"]))
sys.exit(1 if report["faults"] else 0)
