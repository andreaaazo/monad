---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: lane
description: A lane of monados, run only as the main session of `claude --agent lane` in a worktree, so that the setting agent does not make it a coordinator. Never launch it as a subagent.
hooks:
  Stop:
    - hooks:
        - type: command
          command: "${CLAUDE_PROJECT_DIR}/.claude/hooks/lane-stop"
          args: []
---
