# SPDX-FileCopyrightText: 2027 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import sys
from pathlib import Path

import dbus
from dbus.mainloop.glib import DBusGMainLoop
from gi.repository import GLib

WAIT = 60
SHARED = 60
SCREEN = dbus.UInt32(1)
SESSION = "shared"
PORTAL = "org.freedesktop.portal"
PLACE = "/org/freedesktop/portal/desktop"


class Portal:
    def __init__(self) -> None:
        DBusGMainLoop(set_as_default=True)
        self.bus = dbus.SessionBus()
        self.loop = GLib.MainLoop()
        self.place = self.bus.get_object(f"{PORTAL}.Desktop", PLACE)
        self.asked = 0

    def wait(self, seconds: int) -> None:
        timer = GLib.timeout_add_seconds(seconds, self.loop.quit)
        self.loop.run()
        if GLib.main_context_default().find_source_by_id(timer):
            GLib.source_remove(timer)

    def ask(self, method: str, *words: object, **options: object) -> dict:
        self.asked += 1
        token = f"asked{self.asked}"
        sender = self.bus.get_unique_name()[1:].replace(".", "_")
        answers = []

        def hear(code: int, results: dict) -> None:
            answers.append((int(code), results))
            self.loop.quit()

        self.bus.add_signal_receiver(
            hear,
            "Response",
            f"{PORTAL}.Request",
            path=f"{PLACE}/request/{sender}/{token}",
        )
        options = dbus.Dictionary(
            {"handle_token": token} | options, signature="sv"
        )
        interface, name = method.split(".")
        asked = dbus.Interface(self.place, f"{PORTAL}.{interface}")
        getattr(asked, name)(*words, options)
        self.wait(WAIT)
        if not answers:
            sys.exit(f"{method} has no answer")
        code, results = answers[0]
        if code:
            sys.exit(f"{method} answers {code}")
        return results


def choose(portal: Portal) -> str:
    return portal.ask("FileChooser.OpenFile", "", "choose")["uris"][0]


def share(portal: Portal) -> str:
    session = dbus.ObjectPath(
        portal.ask("ScreenCast.CreateSession", session_handle_token=SESSION)[
            "session_handle"
        ]
    )
    portal.ask("ScreenCast.SelectSources", session, types=SCREEN)
    streams = portal.ask("ScreenCast.Start", session, "")["streams"]
    return str(int(streams[0][0]))


def main(what: str, where: str) -> None:
    portal = Portal()
    answer = {"choose": choose, "share": share}[what](portal)
    Path(where).write_text(answer, encoding="utf-8")
    portal.wait(SHARED if what == "share" else 1)


main(*sys.argv[1:])
