# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import fcntl
import json
import os
import subprocess


class Pipe:
    def __init__(self, browser, profile, *flags):
        theirs, ours = os.pipe()
        reply, answer = os.pipe()
        theirs, answer = (
            fcntl.fcntl(end, fcntl.F_DUPFD, 50) for end in (theirs, answer)
        )
        self.program = subprocess.Popen(
            [
                browser,
                "--no-sandbox",
                "--allow-file-access-from-files",
                "--remote-debugging-pipe",
                f"--user-data-dir={profile}",
                "--hide-scrollbars",
                "--font-render-hinting=none",
                *flags,
                "about:blank",
            ],
            preexec_fn=lambda: (os.dup2(theirs, 3), os.dup2(answer, 4)),
            close_fds=False,
            stderr=subprocess.DEVNULL,
        )
        self.ours, self.reply, self.count = ours, os.fdopen(reply, "rb"), 0

    def call(self, method, session=None, **given):
        self.count += 1
        message = {"id": self.count, "method": method, "params": given}
        if session:
            message["sessionId"] = session
        os.write(self.ours, json.dumps(message).encode() + b"\0")
        while True:
            said = b""
            while not said.endswith(b"\0"):
                said += self.reply.read(1)
            said = json.loads(said[:-1])
            if said.get("id") == self.count:
                if "error" in said:
                    raise RuntimeError(f"{method}: {said['error']['message']}")
                return said["result"]

    def close(self):
        self.program.terminate()
        self.program.wait()
