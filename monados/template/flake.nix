# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  inputs.monad.url = "github:andreaaazo/monad/stable?dir=monados";

  outputs = { monad, ... }: monad.lib.machines ./.;
}
