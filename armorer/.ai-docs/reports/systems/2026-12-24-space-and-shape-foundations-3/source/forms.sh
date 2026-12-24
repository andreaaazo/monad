#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"
rm -rf v/forms v/form-seeds
node src/shoot.mjs trials/forms.json v/forms 9651 &
node src/shoot.mjs trials/form-seeds.json v/form-seeds 9652 &
wait
python3 src/formed.py trials/forms.json v/forms || true
python3 src/formed.py trials/form-seeds.json v/form-seeds planted
