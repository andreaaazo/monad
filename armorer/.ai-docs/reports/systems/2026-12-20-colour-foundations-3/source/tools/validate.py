# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import pathlib
import sys

import jsonschema

schemas = pathlib.Path(sys.argv[1])
tokens = pathlib.Path(sys.argv[2])
fmt = json.loads((schemas / "schema-format.json").read_text())
res = json.loads((schemas / "schema-resolver.json").read_text())
count = 0
for f in sorted(tokens.rglob("*.tokens.json")):
    jsonschema.validate(json.loads(f.read_text()), fmt)
    count += 1
jsonschema.validate(
    json.loads((tokens / "armorer.resolver.json").read_text()), res
)
jsonschema.validate(
    json.loads((tokens / "contrast.json").read_text()),
    json.loads((tokens / "contrast.schema.json").read_text()),
)
print(f"{count} token files, the resolver and contrast.json valid")
