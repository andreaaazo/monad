# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

CLOCK = "/sys/devices/system/clocksource/clocksource0/current_clocksource"
TRUE_CLOCK = f"echo tsc >{CLOCK}; grep --quiet --line-regexp tsc {CLOCK}"
