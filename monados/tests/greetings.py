# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import ctypes
import sys

PAM_SUCCESS = 0


class Message(ctypes.Structure):
    _fields_ = (("style", ctypes.c_int), ("text", ctypes.c_char_p))


class Response(ctypes.Structure):
    _fields_ = (("text", ctypes.c_void_p), ("code", ctypes.c_int))


Talk = ctypes.CFUNCTYPE(
    ctypes.c_int,
    ctypes.c_int,
    ctypes.POINTER(ctypes.POINTER(Message)),
    ctypes.POINTER(ctypes.POINTER(Response)),
    ctypes.c_void_p,
)


class Conversation(ctypes.Structure):
    _fields_ = (("talk", Talk), ("data", ctypes.c_void_p))


C = ctypes.CDLL(None)
C.calloc.restype = ctypes.c_void_p


def tell(
    count: int,
    messages: ctypes._Pointer[ctypes._Pointer[Message]],
    responses: ctypes._Pointer[ctypes._Pointer[Response]],
    _data: int | None,
) -> int:
    for each in range(count):
        sys.stdout.write(f"{messages[each][0].text.decode()}\n")
        sys.stdout.flush()
    size = ctypes.sizeof(Response)
    responses[0] = ctypes.cast(C.calloc(count, size), ctypes.POINTER(Response))
    return PAM_SUCCESS


def enter(library: str, folder: str, service: str) -> None:
    pam = ctypes.CDLL(library)
    handle = ctypes.c_void_p()
    talk = Conversation(Talk(tell), None)
    began = pam.pam_start_confdir(
        service.encode(),
        b"root",
        ctypes.byref(talk),
        folder.encode(),
        ctypes.byref(handle),
    )
    opened = pam.pam_open_session(handle, 0)
    closed = pam.pam_close_session(handle, 0)
    ended = pam.pam_end(handle, closed)
    if any((began, opened, closed, ended)):
        sys.exit(f"PAM refuses: {began}, {opened}, {closed}, {ended}")


if __name__ == "__main__":
    enter(*sys.argv[1:])
