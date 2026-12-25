#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
# Runs a command as scripts/test does: the pinned Go and the pinned browser first, and no setting of mise. GO_BIN and CHROME_BIN are their folders.
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOENV=off GOFLAGS="" GOEXPERIMENT="" GOAMD64="" GOARCH="" GOOS="" GOFIPS140=""
export PATH="${CHROME_BIN:?the folder of chrome-headless-shell}:${GO_BIN:?the folder of the pinned go}:${PATH}"
exec "$@"
