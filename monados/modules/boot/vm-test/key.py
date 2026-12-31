# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import sys

from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import (
    Encoding,
    NoEncryption,
    PrivateFormat,
)

SEED = b"the second key of the test alone"

key = Ed25519PrivateKey.from_private_bytes(SEED)
sys.stdout.buffer.write(
    key.private_bytes(Encoding.PEM, PrivateFormat.OpenSSH, NoEncryption())
)
